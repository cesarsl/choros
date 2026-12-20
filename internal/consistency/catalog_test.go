package consistency_test

import (
	"slices"
	"testing"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/address"
	"github.com/cesarsl/choros/currency"
	"github.com/cesarsl/choros/geo"
	"github.com/cesarsl/choros/group"
	"github.com/cesarsl/choros/historic"
	"github.com/cesarsl/choros/holidays"
	"github.com/cesarsl/choros/locale"
	"github.com/cesarsl/choros/names"
	"github.com/cesarsl/choros/phone"
	"github.com/cesarsl/choros/preferences"
	"github.com/cesarsl/choros/subdivision"
	"github.com/cesarsl/choros/timezone"
	"github.com/cesarsl/choros/travel"
)

func TestCountryReferences(t *testing.T) {
	for c := range choros.AllSeq() {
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
		if a, ok := address.ByCountry(c.Alpha2); ok && a.PostalCodePattern != p.PostalCodePattern {
			t.Errorf("%s: inconsistent postal patterns", c.Alpha2)
		}
		if nat, ok := names.NativeCountry(c.Alpha2); !ok || nat == "" {
			t.Errorf("%s: missing native country endonym", c.Alpha2)
		}
		if geo.IsLandlocked(c.Alpha2) && geo.IsIsland(c.Alpha2) {
			t.Errorf("%s: cannot be both landlocked and island", c.Alpha2)
		}
		for _, nb := range geo.Neighbors(c.Alpha2) {
			if !nb.IsValid() || !geo.SharesBorder(nb, c.Alpha2) {
				t.Errorf("%s: asymmetric or invalid border with %s", c.Alpha2, nb)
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
		if !m.Country.IsValid() {
			t.Errorf("phone: unknown country %s", m.Country)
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
