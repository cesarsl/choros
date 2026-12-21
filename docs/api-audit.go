//go:build ignore

// Run with go run docs/api-audit.go from the module root. This consumer
// prints observations instead of making today's discrepancies test fixtures.
package main

import (
	"encoding/json"
	"fmt"
	"iter"
	"maps"
	"math"
	"reflect"
	"slices"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/address"
	"github.com/tabularium-orbis/choros/currency"
	"github.com/tabularium-orbis/choros/geo"
	"github.com/tabularium-orbis/choros/group"
	"github.com/tabularium-orbis/choros/historic"
	"github.com/tabularium-orbis/choros/holidays"
	"github.com/tabularium-orbis/choros/locale"
	"github.com/tabularium-orbis/choros/names"
	"github.com/tabularium-orbis/choros/phone"
	"github.com/tabularium-orbis/choros/preferences"
	"github.com/tabularium-orbis/choros/search"
	"github.com/tabularium-orbis/choros/subdivision"
	"github.com/tabularium-orbis/choros/timezone"
	"github.com/tabularium-orbis/choros/travel"
)

func catalog[T any](name string, all []T, seq iter.Seq[T]) {
	if !reflect.DeepEqual(all, slices.Collect(seq)) {
		panic(name + " iterator mismatch")
	}
	for range seq {
		break
	}
	fmt.Printf("%s=%d ", name, len(all))
}

func main() {
	catalog("countries", choros.All(), choros.AllSeq())
	catalog("official", choros.Official(), choros.OfficialSeq())
	catalog("address", address.All(), address.AllSeq())
	catalog("currency", currency.All(), currency.AllSeq())
	catalog("landlocked", geo.Landlocked(), geo.LandlockedSeq())
	catalog("group", group.All(), group.AllSeq())
	catalog("historic", historic.All(), historic.AllSeq())
	catalog("languages", locale.AllLanguages(), locale.AllLanguagesSeq())
	catalog("scripts", locale.AllScripts(), locale.AllScriptsSeq())
	catalog("phone", phone.All(), phone.AllSeq())
	catalog("preferences", preferences.All(), preferences.AllSeq())
	catalog("subdivision", subdivision.All(), subdivision.AllSeq())
	catalog("timezone", timezone.All(), timezone.AllSeq())
	catalog("travel", travel.All(), travel.AllSeq())
	fmt.Println()
	regions()
	languages()
	phones()
	boundaries()
}

func regions() {
	descendants := map[choros.RegionCode]int{}
	for c := range choros.AllSeq() {
		seen := map[choros.RegionCode]bool{}
		for _, code := range []choros.RegionCode{c.Region, c.Subregion} {
			for code != "" && !seen[code] {
				seen[code] = true
				descendants[code]++
				region, ok := choros.RegionByCode(code)
				if !ok {
					panic(code)
				}
				code = region.Parent
			}
		}
	}
	for _, code := range slices.Sorted(maps.Keys(descendants)) {
		if got := len(choros.ByRegion(code)); got != descendants[code] {
			fmt.Printf("region %s: ByRegion=%d descendants=%d\n", code, got, descendants[code])
		}
	}
}

func languages() {
	var tested, missing, mismatched, failed, ignored int
	for lang := range locale.AllLanguagesSeq() {
		alias := choros.LanguageCode(lang.Alpha3)
		if alias == "" || alias == lang.Code || len(lang.Countries) == 0 {
			continue
		}
		resolved, ok := locale.ByLanguage(alias)
		if !ok || resolved.Code != lang.Code {
			panic(alias)
		}
		tested++
		if len(choros.ByLanguage(alias)) == 0 {
			missing++
		}
		matches := search.Languages(string(alias))
		if len(matches) == 0 || matches[0].Code != lang.Code {
			mismatched++
		}
		supported := []locale.Tag{{Language: lang.Code}}
		if _, ok := locale.MatchAcceptLanguage(string(alias), supported); !ok {
			failed++
		}
		if _, ok := locale.MatchAcceptLanguage(string(alias)+";q=0,*", supported); ok {
			ignored++
		}
	}
	fmt.Printf("aliases=%d empty country lookups=%d search mismatches=%d failed matches=%d ignored exclusions=%d\n", tested, missing, mismatched, failed, ignored)
	display, ok := names.Language("por", "en")
	fmt.Printf("names.Language(por, en)=%q ok=%v\n", display, ok)
	for _, raw := range []string{"de-1996-1996", "en-US-u-ca-gregory"} {
		tag, err := locale.ParseBCP47(raw)
		fmt.Printf("%s: valid=%v err=%v\n", raw, tag.IsValid(), err)
	}
	fmt.Println("quality parsing", locale.ParseAcceptLanguage("de;q=1e-2,en;q=0x1p0,fr;q=0.2222,pt;q"))
}

func phones() {
	all := phone.All()
	var examples, internationalMiss, pairs, formatMiss, rejected, changed int
	var nationalMiss []choros.Alpha2
	failures := map[choros.CallingCode]int{}
	for _, to := range all {
		if to.ExampleNumber == "" {
			continue
		}
		examples++
		want := "+" + string(to.CallingCode) + to.ExampleNumber
		display, ok := phone.FormatInternational(to.Country, to.ExampleNumber)
		parsed, err := phone.ParseE164(display)
		if !ok || err != nil || parsed.E164 != want {
			internationalMiss++
		}
		domestic, ok := phone.FormatNational(to.Country, to.ExampleNumber)
		parsed, err = phone.Parse(domestic, to.Country)
		if !ok || err != nil || parsed.E164 != want {
			nationalMiss = append(nationalMiss, to.Country)
		}
		for _, from := range all {
			if from.Country == to.Country || from.CallingCode != to.CallingCode {
				continue
			}
			pairs++
			dial, ok := phone.FormatDialing(from.Country, to.Country, to.ExampleNumber)
			if !ok {
				formatMiss++
				continue
			}
			got, err := phone.Parse(dial, from.Country)
			if err != nil {
				rejected++
				failures[from.CallingCode]++
			} else if got.E164 != want {
				changed++
			}
		}
	}
	fmt.Printf("examples=%d international failures=%d domestic failures=%v\n", examples, internationalMiss, nationalMiss)
	fmt.Printf("shared pairs=%d formatting failures=%d rejected=%d changed=%d rejections by prefix=%v\n", pairs, formatMiss, rejected, changed, failures)
	display, ok := phone.FormatInternational("DE", "21234567890123")
	fmt.Printf("DE display=%s ok=%v validates=%v\n", display, ok, phone.ValidateE164(display))
}

func boundaries() {
	invalid := choros.Coordinates{Latitude: math.NaN()}
	c, d := geo.Nearest(invalid)
	z, km := timezone.Nearest(invalid)
	fmt.Printf("NaN nearest country=%q (%g km) zone=%q (%g km)\n", c.Alpha2, d, z.ID, km)
	cal := holidays.ForCountry("BR")
	dates := cal.Coverage()
	t := time.Date(dates[len(dates)-1]+1, 1, 1, 0, 0, 0, 0, time.UTC)
	count, err := cal.BusinessDaysBetween(t, t.AddDate(0, 0, -1))
	fmt.Printf("reverse interval from %s: %d err=%v\n", t.Format(time.DateOnly), count, err)
	count, err = holidays.BusinessDaysBetween("BR", t, t)
	fmt.Printf("same-day uncovered interval: %d err=%v\n", count, err)
	data, err := json.Marshal(cal)
	if err != nil {
		panic(err)
	}
	var decoded holidays.Calendar
	err = json.Unmarshal(data, &decoded)
	fmt.Printf("calendar %s -> %s -> %q err=%v\n", cal, data, decoded, err)
}
