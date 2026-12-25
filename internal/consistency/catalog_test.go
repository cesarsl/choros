package consistency_test

import (
	"encoding/json"
	"math"
	"reflect"
	"slices"
	"testing"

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
	"github.com/tabularium-orbis/choros/subdivision"
	"github.com/tabularium-orbis/choros/timezone"
	"github.com/tabularium-orbis/choros/travel"
)

func TestCountryReferences(t *testing.T) {
	for c := range choros.AllSeq() {
		if got, ok := choros.ByAlpha3(c.Alpha3); !ok || got.Alpha2 != c.Alpha2 {
			t.Errorf("%s: inconsistent alpha-3 lookup for %s", c.Alpha2, c.Alpha3)
		}
		if c.Numeric != "" {
			if got, ok := choros.ByNumeric(c.Numeric); !ok || got.Alpha2 != c.Alpha2 {
				t.Errorf("%s: inconsistent numeric lookup for %s", c.Alpha2, c.Numeric)
			}
		}
		for _, code := range c.Currencies {
			cur, ok := currency.ByCode(code)
			if !ok || !slices.Contains(cur.Countries, c.Alpha2) {
				t.Errorf("%s: inconsistent currency %s", c.Alpha2, code)
			}
		}
		for _, code := range c.Languages {
			lang, ok := locale.ByLanguage(code)
			if !ok || !slices.Contains(lang.Countries, c.Alpha2) {
				t.Errorf("%s: inconsistent language %s", c.Alpha2, code)
			}
		}
		p, ok := preferences.ByCountry(c.Alpha2)
		if !ok || (p.WeekendEnd-p.WeekendStart+7)%7 == 6 {
			t.Errorf("%s: missing preferences or no working days", c.Alpha2)
		}
		if nat, ok := names.NativeCountry(c.Alpha2); !ok || nat == "" {
			t.Errorf("%s: missing native country endonym", c.Alpha2)
		}
		if geo.IsLandlocked(c.Alpha2) && !geo.HasLandBorders(c.Alpha2) {
			t.Errorf("%s: landlocked country must have land borders", c.Alpha2)
		}
		for _, nb := range geo.Neighbors(c.Alpha2) {
			if !nb.IsValid() || !geo.SharesBorder(nb, c.Alpha2) {
				t.Errorf("%s: asymmetric or invalid border with %s", c.Alpha2, nb)
			}
		}
	}
}

func TestGovernmentWebsiteLanguageTags(t *testing.T) {
	for c := range choros.AllSeq() {
		for _, site := range c.GovernmentSites() {
			for _, raw := range site.Languages() {
				tag, err := locale.ParseBCP47(raw)
				if err != nil {
					t.Errorf("%s website %s: invalid language tag %q: %v", c.Alpha2, site.URL, raw, err)
					continue
				}
				if !tag.IsValid() || !locale.IsValidLanguage(tag.Language) {
					t.Errorf("%s website %s: invalid language in tag %q", c.Alpha2, site.URL, raw)
				}
			}
		}
	}
}

func TestTerritoryReferences(t *testing.T) {
	for z := range timezone.AllSeq() {
		for _, country := range z.Countries {
			if !country.IsValid() || !slices.ContainsFunc(timezone.ByCountry(country), func(other timezone.Zone) bool { return z.ID == other.ID }) {
				t.Errorf("%s: inconsistent country %s", z.ID, country)
			}
		}
	}
	for s := range subdivision.AllSeq() {
		if !s.Country.IsValid() {
			t.Errorf("%s: unknown country %s", s.Code, s.Country)
		}
		if s.Parent != "" {
			parent, ok := subdivision.ByCode(s.Parent)
			if !ok || parent.Country != s.Country {
				t.Errorf("%s: invalid parent %s", s.Code, s.Parent)
			}
		}
	}
	for m := range phone.AllSeq() {
		c, ok := choros.ByAlpha2(m.Country)
		if !ok {
			t.Errorf("phone: unknown country %s", m.Country)
			continue
		}
		if !slices.Contains(c.CallingCodes, m.CallingCode) {
			t.Errorf("phone %s: CallingCode %s missing from choros.Country.CallingCodes %v", m.Country, m.CallingCode, c.CallingCodes)
		}
	}
	for g := range group.AllSeq() {
		for _, m := range g.Members {
			if !m.IsValid() || !group.IsMember(m, g.Code) {
				t.Errorf("group %s: inconsistent member %s", g.Code, m)
			}
			if !slices.ContainsFunc(group.ByCountry(m), func(other group.Group) bool { return other.Code == g.Code }) {
				t.Errorf("group %s: missing from group.ByCountry(%s)", g.Code, m)
			}
		}
	}
	for h := range historic.AllSeq() {
		for _, succ := range h.Successors {
			if !succ.IsValid() {
				t.Errorf("historic %s: invalid successor %s", h.Code, succ)
			}
		}
	}
	for tr := range travel.AllSeq() {
		if !tr.Country.IsValid() {
			t.Errorf("travel: unknown country %s", tr.Country)
		}
	}
	for _, loc := range names.SupportedLocales() {
		if _, ok := names.Country(choros.BR, loc); !ok {
			t.Errorf("names: missing BR in locale %s", loc)
		}
		if _, ok := names.Currency(currency.USD, loc); !ok {
			t.Errorf("names: missing USD in locale %s", loc)
		}
		if _, ok := names.Language("en", loc); !ok {
			t.Errorf("names: missing en in locale %s", loc)
		}
		if _, ok := names.Script(locale.ScriptLatn, loc); !ok {
			t.Errorf("names: missing Latn in locale %s", loc)
		}
	}
	for c := range choros.AllSeq() {
		checkHolidayCalendar(t, holidays.ForCountry(c.Alpha2))
	}
	for s := range subdivision.AllSeq() {
		checkHolidayCalendar(t, holidays.ForSubdivision(s.Code))
	}
}

func checkHolidayCalendar(t *testing.T, cal holidays.Calendar) {
	t.Helper()
	years := cal.Coverage()
	if len(years) == 0 {
		return
	}
	sources := cal.Sources()
	if len(sources) == 0 {
		t.Errorf("holiday calendar (%s/%s): missing sources", cal.Country(), cal.Subdivision())
	}
	for _, year := range years {
		for _, h := range cal.Holidays(year) {
			if h.Country != cal.Country() || h.Subdivision != cal.Subdivision() || h.EnglishName() == "" {
				t.Errorf("inconsistent holiday entry %+v", h)
			}
			if !slices.ContainsFunc(sources, func(s holidays.Source) bool { return s.URL == h.Source }) {
				t.Errorf("holiday source %q missing from cal.Sources()", h.Source)
			}
		}
	}
}

func checkJSONRoundTrip[T any](t *testing.T, label string, items []T) {
	t.Helper()
	data, err := json.Marshal(items)
	if err != nil {
		t.Fatalf("%s: json.Marshal: %v", label, err)
	}
	var got []T
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("%s: json.Unmarshal: %v", label, err)
	}
	if !reflect.DeepEqual(got, items) {
		t.Fatalf("%s: JSON round-trip mismatch", label)
	}
}

func TestCatalogJSONRoundTrip(t *testing.T) {
	checkJSONRoundTrip(t, "choros.All", choros.All())
	checkJSONRoundTrip(t, "address.All", address.All())
	for _, f := range address.All() {
		if subs := address.Subdivisions(f.Country); len(subs) > 0 {
			checkJSONRoundTrip(t, "address.Subdivisions("+string(f.Country)+")", subs)
			for _, s := range subs {
				if s.Country != f.Country {
					t.Errorf("address.Subdivisions(%s): mismatched Country %q", f.Country, s.Country)
				}
				if s.Code != "" && (!s.Code.IsValid() || s.Code.Country() != f.Country) {
					t.Errorf("address.Subdivisions(%s): invalid code %q", f.Country, s.Code)
				}
			}
		}
	}
	checkJSONRoundTrip(t, "currency.All", currency.All())
	checkJSONRoundTrip(t, "group.All", group.All())
	checkJSONRoundTrip(t, "historic.All", historic.All())
	checkJSONRoundTrip(t, "locale.AllLanguages", locale.AllLanguages())
	checkJSONRoundTrip(t, "locale.AllScripts", locale.AllScripts())
	checkJSONRoundTrip(t, "phone.All", phone.All())
	checkJSONRoundTrip(t, "preferences.All", preferences.All())
	checkJSONRoundTrip(t, "subdivision.All", subdivision.All())
	checkJSONRoundTrip(t, "timezone.All", timezone.All())
	checkJSONRoundTrip(t, "travel.All", travel.All())

	for _, country := range holidays.SupportedCountries() {
		cal := holidays.ForCountry(country)
		checkJSONRoundTrip(t, "holidays.Sources("+string(country)+")", cal.Sources())
		for _, year := range cal.Coverage() {
			checkJSONRoundTrip(t, "holidays("+string(country)+")", cal.Holidays(year))
		}
	}
	for _, sub := range holidays.SupportedSubdivisions() {
		cal := holidays.ForSubdivision(sub)
		for _, year := range cal.Coverage() {
			checkJSONRoundTrip(t, "holidays("+string(sub)+")", cal.Holidays(year))
		}
	}
	for _, loc := range names.SupportedLocales() {
		if _, err := locale.ParseBCP47(loc); err != nil {
			t.Errorf("names.SupportedLocales() entry %q failed ParseBCP47: %v", loc, err)
		}
	}

	// phone.Parse round-trips formatted national numbers back to the expected country & E.164.
	for m := range phone.AllSeq() {
		if m.ExampleNumber == "" {
			continue
		}
		nat, ok := phone.FormatNational(m.Country, m.ExampleNumber)
		if !ok {
			t.Errorf("phone.FormatNational(%s, %q) failed", m.Country, m.ExampleNumber)
			continue
		}
		parsed, err := phone.Parse(nat, m.Country)
		wantE164 := "+" + string(m.CallingCode) + m.ExampleNumber
		if err != nil || parsed.E164 != wantE164 {
			t.Errorf("phone.Parse(FormatNational(%s, %q)=%q) = (%+v, %v), want %s",
				m.Country, m.ExampleNumber, nat, parsed, err, wantE164)
		}
	}

	// names.TimezoneCityByName round-trips every localized exemplar city to a valid zone.
	for z := range timezone.AllSeq() {
		if city, ok := names.TimezoneCity(z.ID, "en"); ok {
			if got, ok := names.TimezoneCityByName(city, "en"); !ok || !got.ID.IsValid() {
				t.Errorf("names.TimezoneCityByName(%q, en) for %s = (%+v, %v)", city, z.ID, got, ok)
			}
		}
		if win, ok := timezone.ToWindows(z.ID); ok {
			if back, ok := timezone.FromWindows(win); !ok || !back.IsValid() {
				t.Errorf("timezone.FromWindows(%q) for %s = (%q, %v)", win, z.ID, back, ok)
			}
		}
	}
}

func TestRegionDescendants(t *testing.T) {
	want := make(map[choros.RegionCode][]choros.Alpha2)
	for c := range choros.AllSeq() {
		seen := make(map[choros.RegionCode]bool)
		for _, code := range []choros.RegionCode{c.Region, c.Subregion} {
			for code != "" && !seen[code] {
				seen[code] = true
				want[code] = append(want[code], c.Alpha2)
				r, ok := choros.RegionByCode(code)
				if !ok {
					t.Fatalf("%s: unknown region %s", c.Alpha2, code)
				}
				code = r.Parent
			}
		}
	}
	for code, countries := range want {
		var got []choros.Alpha2
		for _, c := range choros.ByRegion(code) {
			got = append(got, c.Alpha2)
		}
		if !slices.Equal(got, countries) {
			t.Errorf("ByRegion(%s): got %d countries, want %d in alpha-2 order", code, len(got), len(countries))
		}
	}
}

func TestLanguageCountryAliases(t *testing.T) {
	for l := range locale.AllLanguagesSeq() {
		if l.Alpha3 == "" || l.Alpha3 == string(l.Code) {
			continue
		}
		var countries []choros.Alpha2
		for _, c := range choros.ByLanguage(choros.LanguageCode(l.Alpha3)) {
			countries = append(countries, c.Alpha2)
		}
		if !slices.Equal(countries, l.Countries) {
			t.Errorf("ByLanguage(%s) = %v, want %v", l.Alpha3, countries, l.Countries)
		}
	}
	if !reflect.DeepEqual(choros.ByLanguage(" GER "), choros.ByLanguage("de")) {
		t.Error("bibliographic language alias failed")
	}
}

func TestInvalidNearest(t *testing.T) {
	for _, c := range []choros.Coordinates{{Latitude: math.NaN()}, {Longitude: math.Inf(-1)}, {Latitude: 91}, {Longitude: -181}} {
		if got, d := geo.Nearest(c); got.Alpha2 != "" || d != 0 {
			t.Errorf("geo.Nearest(%v) = %s %v", c, got.Alpha2, d)
		}
		if got, d := timezone.Nearest(c); got.ID != "" || d != 0 {
			t.Errorf("timezone.Nearest(%v) = %s %v", c, got.ID, d)
		}
	}
}
