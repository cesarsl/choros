//go:build ignore

// Run go run docs/travel-usage-audit.go [wikidata-results.json].
// See travel-plugs.md for the query. This report never edits the catalog.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"

	"github.com/tabularium-orbis/choros/travel"
)

// Some Wikidata items describe a family of standards spanning several
// designs. Preserve those as unresolved instead of guessing a letter.
var letters = map[string]string{
	"Q24288454": "A", "Q24288456": "B", "Q1378312": "C", "Q2335536": "E",
	"Q1123613": "F", "Q1528507": "G", "Q1266396": "H", "Q2335539": "I",
	"Q2335530": "J", "Q1502017": "K", "Q1520890": "L", "Q1653438": "N",
}

func wikidata(path string) map[string][]string {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	var result struct {
		Results struct {
			Bindings []map[string]struct{ Value string }
		}
	}
	if err := json.Unmarshal(data, &result); err != nil {
		log.Fatal(err)
	}
	out := make(map[string][]string)
	for _, row := range result.Results.Bindings {
		code, uri := row["code"].Value, row["plug"].Value
		id := uri[strings.LastIndex(uri, "/")+1:]
		if code == "" || id == "" {
			log.Fatal("expected code and plug bindings")
		}
		letter, ok := letters[id]
		if !ok {
			letter = "?" + id
		}
		out[code] = append(out[code], letter)
	}
	if len(out) == 0 {
		log.Fatal("empty Wikidata export")
	}
	return out
}

func main() {
	var reference map[string][]string
	if len(os.Args) > 2 {
		log.Fatal("expected at most one Wikidata export")
	}
	if len(os.Args) == 2 {
		reference = wikidata(os.Args[1])
	}
	var listed, documented, countries, complete, multi, multiListed, multiKnown, multiComplete int
	var matched, missing, unresolved, different int
	all := travel.All()
	for _, info := range all {
		var types, unknown []string
		for _, usage := range travel.PlugUsages(info.Country) {
			types = append(types, string(usage.Type))
			if usage.Status == travel.PlugUnknown {
				unknown = append(unknown, string(usage.Type))
			}
		}
		slices.Sort(types)
		known := len(types) - len(unknown)
		listed += len(types)
		documented += known
		if known > 0 {
			countries++
		}
		if len(unknown) == 0 {
			complete++
		}
		if len(types) > 1 {
			multi++
			multiListed += len(types)
			multiKnown += known
			if len(unknown) == 0 {
				multiComplete++
			}
		}
		comparison := ""
		if reference != nil {
			values := reference[string(info.Country)]
			slices.Sort(values)
			values = slices.Compact(values)
			switch {
			case len(values) == 0:
				missing++
			case strings.HasPrefix(values[0], "?"):
				unresolved++
			case slices.Equal(types, values):
				matched++
			default:
				different++
			}
			if !slices.Equal(types, values) {
				comparison = fmt.Sprintf("\twikidata=%v", values)
			}
		}
		if len(unknown) > 0 || comparison != "" {
			fmt.Printf("%s\tlisted=%v\tunknown=%v%s\n", info.Country, types, unknown, comparison)
		}
	}
	fmt.Printf("All destinations: %d, with evidence: %d, complete: %d\n", len(all), countries, complete)
	fmt.Printf("All entries: %d, documented: %d, unknown: %d\n", listed, documented, listed-documented)
	fmt.Printf("Multi-type destinations: %d, complete: %d, with gaps: %d\n", multi, multiComplete, multi-multiComplete)
	fmt.Printf("Multi-type entries: %d, documented: %d, unknown: %d\n", multiListed, multiKnown, multiListed-multiKnown)
	if reference != nil {
		fmt.Printf("Wikidata exact: %d, different: %d, unresolved: %d, missing: %d\n", matched, different, unresolved, missing)
	}
}
