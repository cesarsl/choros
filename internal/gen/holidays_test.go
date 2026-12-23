package main

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestHolidaySnapshots(t *testing.T) {
	for _, country := range []string{"BR", "ES", "FR", "GB", "JP", "SG", "US"} {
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

	// Canada date helpers: Victoria Day and Holidays Act July 1 Sunday rule (2029).
	if got := victoriaDay(2026); got != "2026-05-18" {
		t.Fatalf("victoriaDay(2026) = %s, want 2026-05-18", got)
	}
	if got := victoriaDay(2027); got != "2027-05-24" {
		t.Fatalf("victoriaDay(2027) = %s, want 2027-05-24", got)
	}
	if d, obs := canadaDayDate(2026); d != "2026-07-01" || obs {
		t.Fatalf("canadaDayDate(2026) = (%s, %v)", d, obs)
	}
	if d, obs := canadaDayDate(2029); d != "2029-07-02" || !obs {
		t.Fatalf("canadaDayDate(2029) = (%s, %v), want (2029-07-02, true)", d, obs)
	}
	if got := nthWeekday(2026, time.August, time.Monday, 3); got != "2026-08-17" {
		t.Fatalf("Yukon Discovery Day 2026 = %s, want 2026-08-17", got)
	}

	// New Zealand paired Mondayisation/Tuesdayisation.
	d1, o1, d2, o2 := nzMondayisePair(2027, time.December, 25)
	if d1 != "2027-12-27" || !o1 || d2 != "2027-12-28" || !o2 {
		t.Fatalf("nzMondayisePair(2027-12-25) = (%s,%v,%s,%v)", d1, o1, d2, o2)
	}
	d1, o1, d2, o2 = nzMondayisePair(2026, time.December, 25)
	if d1 != "2026-12-25" || o1 || d2 != "2026-12-28" || !o2 {
		t.Fatalf("nzMondayisePair(2026-12-25) = (%s,%v,%s,%v)", d1, o1, d2, o2)
	}

	// Orthodox Easter (Gregorian calendar) for 2026–2030.
	wantOrtho := map[int]string{
		2026: "2026-04-12",
		2027: "2027-05-02",
		2028: "2028-04-16",
		2029: "2029-04-08",
		2030: "2030-04-28",
	}
	for year, want := range wantOrtho {
		if got := orthodoxEasterSunday(year).Format(time.DateOnly); got != want {
			t.Errorf("orthodoxEasterSunday(%d) = %s, want %s", year, got, want)
		}
	}

	// Colombia Ley Emiliani shift (Monday stays, non-Monday shifts to following Monday).
	if d, obs := emilianiShift(time.Date(2026, time.July, 9, 0, 0, 0, 0, time.UTC)); d != "2026-07-13" || !obs {
		t.Fatalf("emilianiShift(2026-07-09) = (%s, %v), want (2026-07-13, true)", d, obs)
	}
	if d, obs := emilianiShift(time.Date(2026, time.October, 12, 0, 0, 0, 0, time.UTC)); d != "2026-10-12" || obs {
		t.Fatalf("emilianiShift(2026-10-12) = (%s, %v), want (2026-10-12, false)", d, obs)
	}

	// mergeSameDate merges coinciding names into note and sorts chronologically.
	deduped := mergeSameDate([]event{
		{date: "2026-06-01", name: "A doua zi de Rusalii"},
		{date: "2026-05-01", name: "Ziua Muncii"},
		{date: "2026-06-01", name: "Ziua Copilului"},
	})
	if len(deduped) != 2 || deduped[0].date != "2026-05-01" || deduped[1].note != "Ziua Copilului" {
		t.Fatalf("unexpected mergeSameDate result: %+v", deduped)
	}
}

func TestJapanAndSpainAdapters(t *testing.T) {
	// Shift_JIS & UTF-8 parsing, Article 3(2) substitute vs Article 3(3) Citizen's Holiday.
	jpCSV := "国民の祝日・休日月日,国民の祝日・休日名称\r\n" +
		"2020/1/1,元日\r\n" +
		"2026/5/3,\x8c\x9b\x96\x40\x8b\x4c\x94\x4f\x93\xfa\r\n" +
		"2026/5/4,みどりの日\r\n" +
		"2026/5/5,こどもの日\r\n" +
		"2026/5/6,\x8b\x78\x93\xfa\r\n" +
		"2026/9/21,敬老の日\r\n" +
		"2026/9/22,休日\r\n" +
		"2026/9/23,秋分の日\r\n"
	jp, err := parseJapan([]byte(jpCSV))
	if err != nil {
		t.Fatal(err)
	}
	if len(jp) != 7 {
		t.Fatalf("expected 7 JP events >= 2021, got %d", len(jp))
	}
	if jp[3].date != "2026-05-06" || !jp[3].observed || jp[3].note != "振替休日" {
		t.Fatalf("unexpected substitute holiday: %+v", jp[3])
	}
	if jp[5].date != "2026-09-22" || jp[5].observed || jp[5].note != "国民の休日" {
		t.Fatalf("unexpected Citizen's Holiday: %+v", jp[5])
	}
	if _, err := parseJapan([]byte("h,n\n2026/1/1,\xff\xfe\n")); err == nil {
		t.Fatal("accepted unknown Shift_JIS holiday name")
	}

	// Spain BOE XML parsing and expandSpain nationwide derivation.
	var ths, allNat, regOnly strings.Builder
	for _, id := range []string{
		"headerAndalucia", "headerAragon", "headerAsturias", "headerBaleares", "headerCanarias",
		"headerCantabria", "headerCastillaLM", "headerCastillaYL", "headerCataluna", "headerExtremadura",
		"headerGalicia", "headerMadrid", "headerMurcia", "headerNavarra", "headerPaisVasco",
		"headerRioja", "headerValencia", "headerCeuta", "headerMelilla",
	} {
		ths.WriteString(`<th axis="comunidad" id="` + id + `">` + id + `</th>`)
		allNat.WriteString(`<td><abbr>*</abbr></td>`)
		if id == "headerCataluna" {
			regOnly.WriteString(`<td><abbr>***</abbr></td>`)
		} else {
			regOnly.WriteString(`<td>&#160;</td>`)
		}
	}
	xmlDoc := `<documento><texto><table><thead><tr>` + ths.String() + `</tr></thead><tbody>` +
		`<tr><td axis="mes">Enero</td></tr>` +
		`<tr><td axis="fecha">1 Año Nuevo.</td>` + allNat.String() + `</tr>` +
		`<tr><td axis="mes">Septiembre</td></tr>` +
		`<tr><td axis="fecha">11 Fiesta Nacional de Cataluña.</td>` + regOnly.String() + `</tr>` +
		`<tr><td axis="mes">Noviembre</td></tr>` +
		`<tr><td axis="fecha">2 Día siguiente a Todos los Santos.</td>` + regOnly.String() + `</tr>` +
		`</tbody></table></texto></documento>`
	es, err := parseSpainBOE([]byte(xmlDoc), 2026, "BOE-2026")
	if err != nil {
		t.Fatal(err)
	}
	if len(es) != 21 {
		t.Fatalf("expected 21 regional ES events, got %d", len(es))
	}
	if !es[20].observed || es[20].kind != "Regional" || es[20].region != "ES-CT" {
		t.Fatalf("unexpected ES regional observed event: %+v", es[20])
	}
	expanded := expandSpain(es)
	if len(expanded) != 22 {
		t.Fatalf("expected 22 expanded ES events (1 national + 21 regional), got %d", len(expanded))
	}
}

func TestRefreshCalendar(t *testing.T) {
	path := filepath.Join("data", calendarFile("FR"))
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	events, err := decodeCalendar("FR", data)
	if err != nil {
		t.Fatal(err)
	}
	var recent, older []event
	lastYear := events[len(events)-1].date[:4]
	for _, e := range events {
		if e.date[:4] == lastYear {
			recent = append(recent, e)
		} else {
			older = append(older, e)
		}
	}
	got, err := refreshCalendar(path, "FR", recent)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, data) {
		t.Error("rolling feed changed historical coverage")
	}
	for _, tc := range []struct {
		events []event
		want   string
	}{
		{nil, "empty refresh"},
		{older, "drop coverage"},
		{[]event{{date: "bad"}}, "invalid date"},
		{recent[:1], "incomplete"},
	} {
		if _, err := refreshCalendar(path, "FR", tc.events); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("got %v, want %s", err, tc.want)
		}
	}
}

func TestSingaporeAdapter(t *testing.T) {
	const feed = `{"success":true,"result":{"total":12,"records":[
		{"date":"2027-01-01","holiday":"New Year’s Day"},
		{"date":"2027-02-06","holiday":"Chinese New Year"},
		{"date":"2027-02-07","holiday":"Chinese New Year"},
		{"date":"2027-02-08","holiday":"Chinese New Year (Observed)"},
		{"date":"2027-03-10","holiday":"Hari Raya Puasa"},
		{"date":"2027-03-26","holiday":"Good Friday"},
		{"date":"2027-05-01","holiday":"Labour Day"},
		{"date":"2027-05-17","holiday":"Hari Raya Haji"},
		{"date":"2027-05-20","holiday":"Vesak Day"},
		{"date":"2027-08-09","holiday":"National Day"},
		{"date":"2027-10-28","holiday":"Deepavali"},
		{"date":"2027-12-25","holiday":"Christmas Day"}
	]}}`
	got, err := parseSingapore([]byte(feed), "2027")
	want := event{date: "2027-02-08", name: "Chinese New Year", kind: "National", source: "MOM-2027", observed: true}
	if err != nil || len(got) != 12 || got[2].observed || got[3] != want {
		t.Fatalf("parseSingapore: %v, %v", got, err)
	}
	for name, bad := range map[string]string{
		"invalid JSON":            "{",
		"failed request":          strings.Replace(feed, "true", "false", 1),
		"truncated":               strings.Replace(feed, `"total":12`, `"total":13`, 1),
		"wrong year":              strings.Replace(feed, "2027-", "2026-", 1),
		"missing observed marker": strings.Replace(feed, " (Observed)", "", 1),
	} {
		if _, err := parseSingapore([]byte(bad), "2027"); err == nil {
			t.Errorf("accepted invalid MOM feed (%s)", name)
		}
	}
}

func TestBrazilCalculatedFallback(t *testing.T) {
	fallback := map[string]map[int][]event{}
	addBrazilCalculatedFallback(fallback)
	got := fallback["BR"][2027]
	if len(got) != 10 || len(fallback["BR"]) != 1 {
		t.Fatalf("BR fallback years/events: %v, %d events", slices.Collect(maps.Keys(fallback["BR"])), len(got))
	}
	for _, e := range got {
		if e.kind != "National" || e.status != "Calculated" || e.observed || e.region != "" || e.note != "" {
			t.Fatalf("unexpected fallback event %+v", e)
		}
		if _, ok := reviewedSources[e.source]; !ok || reviewedSources[e.source].country != "BR" {
			t.Fatalf("fallback event %+v lacks a BR reviewed source", e)
		}
	}
	states := reviewedCalendars(fallback["BR"])
	if len(states["BR-SP"][2027]) == 0 || len(states["BR-SP"][2028]) != 0 {
		t.Fatalf("state inheritance: %+v", states["BR-SP"])
	}

	// Official 2027 data must win over the calculated fallback.
	official := event{date: "2027-01-01", kind: "National", name: "Official", source: "MGI"}
	present := map[string]map[int][]event{"BR": {2027: {official}}}
	addBrazilCalculatedFallback(present)
	if list := present["BR"][2027]; len(list) != 1 || list[0] != official {
		t.Fatalf("fallback overwrote official 2027 data: %+v", list)
	}
}
