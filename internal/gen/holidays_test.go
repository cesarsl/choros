package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHolidaySnapshots(t *testing.T) {
	for _, country := range []string{"BR", "FR", "GB", "US"} {
		data, err := os.ReadFile(filepath.Join("data", calendarFile(country)))
		if err != nil {
			t.Fatal(err)
		}
		events, err := decodeCalendar(country, data)
		if err != nil {
			t.Fatal(err)
		}
		normalized, err := encodeCalendar(events)
		if err != nil || !bytes.Equal(data, normalized) {
			t.Fatalf("%s: noncanonical snapshot", country)
		}
		duplicate, _ := encodeCalendar(append(events, events[0]))
		if _, err := decodeCalendar(country, duplicate); err == nil {
			t.Fatalf("%s accepted duplicate", country)
		}
		if _, err := decodeCalendar(country, data[:bytes.IndexByte(data, '\n')+1]); err == nil {
			t.Fatalf("%s accepted empty file", country)
		}
	}
}

func TestOPMAdapter(t *testing.T) {
	row := "<tr><td>Friday, December 31 <sup>*</sup></td><td>New Year&rsquo;s Day</td></tr>"
	table := "<table><caption>2028 Holiday Schedule</caption>" + row + strings.Repeat("<tr><td>Monday, January 17</td><td>Example</td></tr>", 10) + "</table>"
	events, err := parseOPM([]byte(table))
	if err != nil || len(events) != 11 || events[0].date != "2027-12-31" || !events[0].observed {
		t.Fatal(events, err)
	}
	if _, err := parseOPM([]byte("<table>2028 Holiday Schedule" + row + "</table>")); err == nil {
		t.Fatal("accepted truncated schedule")
	}
}

func TestJSONAdapters(t *testing.T) {
	fr, err := parseFrance([]byte(`{"2026-07-14":"14 juillet"}`))
	if err != nil || len(fr) != 1 || fr[0].name != "14 juillet" {
		t.Fatal(fr, err)
	}
	gb, err := parseBritain([]byte(`{"england-and-wales":{"events":[{"date":"2026-12-28","title":"Boxing Day","notes":"Substitute day"}]}}`))
	if err != nil || len(gb) != 1 || !gb[0].observed || len(expandBritain(gb)) != 2 {
		t.Fatal(gb, err)
	}
	if _, err := parseBrazil(nil, nil); err == nil {
		t.Fatal("accepted missing amendment")
	}
}

func TestRejectMalformedSnapshot(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("data", calendarFile("BR")))
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range [][2]string{
		{"2026-01-01", "2026-02-30"},
		{",MGI,", ",OPM,"},
		{",National,", ",Bank,"},
		{",,National,", ",scotland,National,"},
		{"2026-01-01", "2024-01-01"},
	} {
		bad := bytes.Replace(data, []byte(change[0]), []byte(change[1]), 1)
		if _, err := decodeCalendar("BR", bad); err == nil {
			t.Errorf("accepted change %q", change)
		}
	}
}

func TestBrazilAdapter(t *testing.T) {
	base := strings.Repeat("<p>I - 1º de janeiro, Exemplo (feriado nacional);</p>\n", 17) +
		"<p>XIII - 28 de outubro, Servidor (ponto facultativo);</p>\n" +
		"<p>XIX - 31 de dezembro, Véspera (ponto facultativo após as 13 horas).</p>"
	events, err := parseBrazil([]byte(base), []byte("28 de outubro para 30 de outubro de 2026"))
	if err != nil {
		t.Fatal(err)
	}
	if events[17].date != "2026-10-30" || !events[17].observed || events[18].note != "após as 13 horas" {
		t.Fatal(events[17:])
	}
}

func TestHolidayNotices(t *testing.T) {
	page := `<p><a href="https://www.in.gov.br/web/dou/-/portaria-mgi-n-123">Portaria</a></p>
 <p>Outro assunto</p><p>Feriados nacionais e ponto facultativo</p>
 <p><a href="https://www.in.gov.br/web/dou/-/portaria-mgi-n-456">Portaria</a></p>
 <p><span>Feriados nacionais e ponto facultativo</span></p>`
	urls, err := holidayNotices([]byte(page))
	if err != nil || len(urls) != 1 || !strings.HasSuffix(urls[0], "-456") {
		t.Fatal(urls, err)
	}
	if _, err := holidayNotices(nil); err == nil {
		t.Fatal("missing index")
	}
}

func TestRegionalRuleHelpers(t *testing.T) {
	wantBuss := map[int]string{
		2026: "2026-11-18",
		2027: "2027-11-17",
		2028: "2028-11-22",
		2029: "2029-11-21",
		2030: "2030-11-20",
	}
	for year, want := range wantBuss {
		if got := bussUndBettag(year); got != want {
			t.Errorf("bussUndBettag(%d) = %s, want %s", year, got, want)
		}
	}

	// 2026-08-11 is Tuesday -> shifts to Sunday 2026-08-16 (observed=true).
	scWeekday := santaCatarinaSunday(2026, time.August, 11, "Data Magna de Santa Catarina")
	if scWeekday.date != "2026-08-16" || !scWeekday.observed {
		t.Fatalf("unexpected weekday SC shift: %+v", scWeekday)
	}
	// 2029-08-11 is Saturday -> stays on 2029-08-11 (observed=false).
	scWeekend := santaCatarinaSunday(2029, time.August, 11, "Data Magna de Santa Catarina")
	if scWeekend.date != "2029-08-11" || scWeekend.observed {
		t.Fatalf("unexpected weekend SC shift: %+v", scWeekend)
	}

	// mergeRegional keeps the national holiday when a regional holiday falls on the same date.
	merged := mergeRegional(
		[]event{{date: "2026-04-21", name: "Tiradentes", kind: "National"}},
		[]event{{date: "2026-04-21", name: "Data Magna", kind: "Regional"}, {date: "2026-03-06", name: "Revolução", kind: "Regional"}},
	)
	if len(merged) != 2 || merged[0].date != "2026-03-06" || merged[1].name != "Tiradentes" {
		t.Fatalf("unexpected mergeRegional result: %+v", merged)
	}
}
