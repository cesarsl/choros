//go:build ignore

// Run go run docs/travel-audit.go "/path/to/World plugs.html" from the module root.
// This offline review tool reads the saved IEC country cards without executing
// scripts or modifying the catalog.
package main

import (
	"fmt"
	"log"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/tabularium-orbis/choros/travel"
)

type profile struct {
	volts, hertz []int
	plugs        []string
}

var (
	card   = regexp.MustCompile(`<div\s+class="[^"]*\bcountry-item\b[^"]*"[^>]*data-action-id="([A-Z]{2})"[^>]*>`)
	supply = regexp.MustCompile(`([0-9]+)\s*(V|Hz)\b`)
	plug   = regexp.MustCompile(`<span[^>]*data-action-id="[0-9]+"[^>]*>\s*([A-O])\s*</span>`)
)

func parse(html string) map[string]profile {
	cards := card.FindAllStringSubmatchIndex(html, -1)
	if len(cards) == 0 || len(cards) != strings.Count(html, "country-item\"") {
		log.Fatal("unexpected IEC country card markup")
	}
	out := make(map[string]profile)
	for i, m := range cards {
		code := html[m[2]:m[3]]
		end := len(html)
		if i+1 < len(cards) {
			end = cards[i+1][0]
		}
		body := html[m[1]:end]
		_, body, _ = strings.Cut(body, "</h4>")
		_, body, _ = strings.Cut(body, "</div>")
		body, _, _ = strings.Cut(body, "</div>")
		var p profile
		for _, v := range supply.FindAllStringSubmatch(body, -1) {
			n, err := strconv.Atoi(v[1])
			if err != nil || n == 0 {
				log.Fatalf("invalid supply for %s", code)
			}
			if v[2] == "V" {
				p.volts = append(p.volts, n)
			} else {
				p.hertz = append(p.hertz, n)
			}
		}
		for _, v := range plug.FindAllStringSubmatch(body, -1) {
			p.plugs = append(p.plugs, v[1])
		}
		if _, dup := out[code]; dup || len(p.volts) == 0 || len(p.hertz) == 0 || len(p.plugs) == 0 || len(p.plugs) != strings.Count(body, "<span") {
			log.Fatalf("incomplete or duplicate IEC card for %s: %v", code, p)
		}
		out[code] = p
	}
	return out
}

func compare[T int | string](code, field string, local, source []T) int {
	slices.Sort(local)
	slices.Sort(source)
	local, source = slices.Compact(local), slices.Compact(source)
	if slices.Equal(local, source) {
		return 0
	}
	fmt.Printf("| %s | %s | %v | %v |\n", code, field, local, source)
	return 1
}

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 {
		log.Fatal("supply the saved IEC HTML file")
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	iec := parse(string(data))
	var missing []string
	var volts, hz, plugs, shared int
	fmt.Println("| Code | Field | Choros | IEC |")
	fmt.Println("| --- | --- | --- | --- |")
	for _, info := range travel.All() {
		code := string(info.Country)
		ref, ok := iec[code]
		if !ok {
			missing = append(missing, code)
			continue
		}
		shared++
		delete(iec, code)
		var p profile
		for _, v := range travel.ElectricalStandards(info.Country) {
			p.volts = append(p.volts, v.Voltage)
			p.hertz = append(p.hertz, v.Frequency)
		}
		for _, v := range info.PlugTypes {
			p.plugs = append(p.plugs, string(v))
		}
		volts += compare(code, "V", p.volts, ref.volts)
		hz += compare(code, "Hz", p.hertz, ref.hertz)
		plugs += compare(code, "Plugs", p.plugs, ref.plugs)
	}
	fmt.Printf("\nShared codes %d. Differences in voltage %d, frequency %d, plugs %d.\n\n", shared, volts, hz, plugs)
	fmt.Printf("Only in Choros %v. Only in IEC %v.\n", missing, slices.Sorted(maps.Keys(iec)))
}
