package consistency_test

import (
	"slices"
	"testing"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/address"
	"github.com/cesarsl/choros/currency"
	"github.com/cesarsl/choros/holidays"
	"github.com/cesarsl/choros/locale"
	"github.com/cesarsl/choros/phone"
	"github.com/cesarsl/choros/preferences"
	"github.com/cesarsl/choros/subdivision"
	"github.com/cesarsl/choros/timezone"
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
