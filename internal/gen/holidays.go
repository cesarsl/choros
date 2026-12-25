package main

import (
	"bytes"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

type calendarSource struct{ country, url, published string }

var calendarSources = map[string]calendarSource{
	"MGI":      {"BR", "https://www.gov.br/gestao/pt-br/assuntos/noticias/2025/dezembro/confira-o-calendario-oficial-de-feriados-nacionais-e-pontos-facultativos-em-2026/", "2025-12-30"},
	"MGI-Oct":  {"BR", "https://www.gov.br/gestao/pt-br/assuntos/noticias/2026/outubro/ponto-facultativo-do-dia-do-servidor-publico-sera-transferido-para-30-de-outubro", "2026-10-26"},
	"BOE-2026": {"ES", "https://www.boe.es/diario_boe/xml.php?id=BOE-A-2025-21667", "2025-10-28"},
	"BOE-2027": {"ES", "https://www.boe.es/diario_boe/xml.php?id=BOE-A-2026-21254", "2026-10-13"},
	"GOV.UK":   {"GB", "https://www.gov.uk/bank-holidays.json", ""},
	"DINUM":    {"FR", "https://calendrier.api.gouv.fr/jours-feries/metropole.json", ""},
	"CAO-JP":   {"JP", "https://www8.cao.go.jp/chosei/shukujitsu/syukujitsu.csv", ""},
	"MOM-2026": {"SG", "https://data.gov.sg/api/action/datastore_search?resource_id=d_149b61ad0a22f61c09dc80f2df5bbec8", ""},
	"MOM-2027": {"SG", "https://data.gov.sg/api/action/datastore_search?resource_id=d_0ba69fc6d56717ff0bf8083c6af3bb84", ""},
	"OPM":      {"US", "https://www.opm.gov/policy-data-oversight/pay-leave/federal-holidays/", ""},
}

type event struct {
	date, region, kind, name, note, source string
	observed                               bool
	status                                 string
}

type feedCalendarSpec struct {
	country, manifestSource string
	parse                   func(map[string][]byte) ([]event, error)
	expand                  func([]event) []event
}

var feedCalendars = []feedCalendarSpec{
	{country: "BR", manifestSource: "MGI", parse: func(data map[string][]byte) ([]event, error) { return parseBrazil(data["MGI"], data["MGI-Oct"]) }},
	{country: "ES", manifestSource: "BOE-2027", parse: func(data map[string][]byte) ([]event, error) {
		a, err := parseSpainBOE(data["BOE-2026"], 2026, "BOE-2026")
		if err != nil {
			return nil, err
		}
		b, err := parseSpainBOE(data["BOE-2027"], 2027, "BOE-2027")
		return append(a, b...), err
	}, expand: expandSpain},
	{country: "FR", manifestSource: "DINUM", parse: func(data map[string][]byte) ([]event, error) { return parseFrance(data["DINUM"]) }},
	{country: "GB", manifestSource: "GOV.UK", parse: func(data map[string][]byte) ([]event, error) { return parseBritain(data["GOV.UK"]) }, expand: expandBritain},
	{country: "JP", manifestSource: "CAO-JP", parse: func(data map[string][]byte) ([]event, error) { return parseJapan(data["CAO-JP"]) }},
	{country: "SG", manifestSource: "MOM-2027", parse: func(data map[string][]byte) ([]event, error) {
		var out []event
		for _, year := range []string{"2026", "2027"} {
			events, err := parseSingapore(data["MOM-"+year], year)
			if err != nil {
				return nil, err
			}
			out = append(out, events...)
		}
		return out, nil
	}},
	{country: "US", manifestSource: "OPM", parse: func(data map[string][]byte) ([]event, error) { return parseOPM(data["OPM"]) }},
}

// Singapore publishes the original and observed dates as separate records.
func parseSingapore(data []byte, year string) ([]event, error) {
	var feed struct {
		Success bool
		Result  struct {
			Total   int
			Records []struct{ Date, Holiday string }
		}
	}
	if err := json.Unmarshal(data, &feed); err != nil {
		return nil, err
	}
	records := feed.Result.Records
	if !feed.Success || len(records) != feed.Result.Total || len(records) != minimumDates("SG", year)[""] {
		return nil, fmt.Errorf("incomplete MOM schedule for %s", year)
	}
	var out []event
	regular := 0
	for _, row := range records {
		if !strings.HasPrefix(row.Date, year+"-") {
			return nil, fmt.Errorf("unexpected MOM date %q for %s", row.Date, year)
		}
		name, observed := strings.CutSuffix(row.Holiday, " (Observed)")
		if !observed {
			regular++
		}
		out = append(out, event{date: row.Date, kind: "National", name: name, source: "MOM-" + year, observed: observed})
	}
	if regular != 11 {
		return nil, fmt.Errorf("expected 11 gazetted holidays for %s, got %d", year, regular)
	}
	return out, nil
}

func parseFrance(data []byte) ([]event, error) {
	var dates map[string]string
	if err := json.Unmarshal(data, &dates); err != nil {
		return nil, err
	}
	var out []event
	for date, name := range dates {
		out = append(out, event{date: date, kind: "National", name: name, source: "DINUM"})
	}
	return out, nil
}

var divisions = map[string][]string{"england-and-wales": {"GB-ENG", "GB-WLS"}, "scotland": {"GB-SCT"}, "northern-ireland": {"GB-NIR"}}

func parseBritain(data []byte) ([]event, error) {
	var regions map[string]struct {
		Events []struct{ Date, Title, Notes string }
	}
	if err := json.Unmarshal(data, &regions); err != nil {
		return nil, err
	}
	var out []event
	for region, v := range regions {
		if _, ok := divisions[region]; !ok {
			return nil, fmt.Errorf("unexpected division %q", region)
		}
		for _, d := range v.Events {
			out = append(out, event{date: d.Date, region: region, kind: "Bank", name: d.Title, note: d.Notes, source: "GOV.UK", observed: strings.EqualFold(d.Notes, "Substitute day")})
		}
	}
	return out, nil
}

var tags = regexp.MustCompile("<[^>]+>")

func plainText(data []byte) string {
	return html.UnescapeString(tags.ReplaceAllString(string(data), ""))
}

func parseBrazil(base, amendment []byte) ([]event, error) {
	if !strings.Contains(plainText(amendment), "30 de outubro de 2026") || !strings.Contains(plainText(amendment), "28 de outubro") {
		return nil, fmt.Errorf("MGI October amendment changed")
	}
	months := strings.Fields("janeiro fevereiro março abril maio junho julho agosto setembro outubro novembro dezembro")
	row := regexp.MustCompile(`[IVX]+ - ([0-9]+)º? de ([a-zç]+)(?:, ([^()\n]+))? \((feriado nacional|ponto facultativo)([^)]*)\)`)
	var out []event
	for _, m := range row.FindAllStringSubmatch(plainText(base), -1) {
		day, _ := strconv.Atoi(m[1])
		month := slices.Index(months, m[2]) + 1
		e := event{date: fmt.Sprintf("2026-%02d-%02d", month, day), name: m[3], source: "MGI", kind: "National", note: strings.TrimSpace(m[5])}
		if m[4] == "ponto facultativo" {
			e.kind = "Optional"
		}
		if e.name == "" {
			e.name = m[4]
		}
		if e.date == "2026-10-28" {
			e.date = "2026-10-30"
			e.source = "MGI-Oct"
			e.observed = true
		}
		out = append(out, e)
	}
	if len(out) != 19 {
		return nil, fmt.Errorf("review MGI 2026 layout: found %d entries", len(out))
	}
	return out, nil
}

// OPM lists observed New Year's Day under the nominal year even when
// federal employees observe it on December 31 of the preceding year.
func parseOPM(data []byte) ([]event, error) {
	tables := regexp.MustCompile(`(?is)([0-9]{4})\s+Holiday Schedule.*?</table>`)
	rows := regexp.MustCompile(`(?is)<tr\b[^>]*>(.*?)</tr>`)
	cells := regexp.MustCompile(`(?is)<t[dh]\b[^>]*>(.*?)</t[dh]>`)
	var out []event
	for _, table := range tables.FindAllSubmatch(data, -1) {
		year, _ := strconv.Atoi(string(table[1]))
		if year < 2026 {
			continue
		}
		before := len(out)
		for _, row := range rows.FindAllSubmatch(table[0], -1) {
			c := cells.FindAllSubmatch(row[1], -1)
			if len(c) != 2 {
				continue
			}
			label := strings.Join(strings.Fields(plainText(c[0][1])), " ")
			name := strings.Join(strings.Fields(plainText(c[1][1])), " ")
			if label == "Date" || name == "Inauguration Day" {
				continue
			}
			label = strings.TrimRight(label, " *")
			date, err := time.Parse("Monday, January 2 2006", fmt.Sprintf("%s %d", label, year))
			if err != nil {
				return nil, err
			}
			if date.Month() == 12 && strings.HasPrefix(name, "New Year") {
				date = date.AddDate(-1, 0, 0)
			}
			if date.Year() < 2026 {
				continue
			}
			out = append(out, usEvent(date, name))
		}
		if len(out)-before < 11 {
			return nil, fmt.Errorf("incomplete OPM schedule for %d", year)
		}
	}
	return out, nil
}

func usEvent(date time.Time, name string) event {
	fixed := map[string]string{"New Year": "01-01", "Juneteenth": "06-19", "Independence Day": "07-04", "Veterans Day": "11-11", "Christmas Day": "12-25"}
	e := event{date: date.Format(time.DateOnly), name: name, kind: "Government", source: "OPM"}
	for prefix, day := range fixed {
		if strings.HasPrefix(name, prefix) {
			e.observed = date.Format("01-02") != day
		}
	}
	return e
}

var calendarHeader = []string{"date", "division", "type", "name", "note", "source", "observed"}

func encodeCalendar(events []event) ([]byte, error) {
	slices.SortFunc(events, func(a, b event) int { return strings.Compare(a.date+a.region, b.date+b.region) })
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write(calendarHeader); err != nil {
		return nil, err
	}
	for _, e := range events {
		if err := w.Write([]string{e.date, e.region, e.kind, e.name, e.note, e.source, strconv.FormatBool(e.observed)}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

var spanishBOEHeaders = map[string]string{
	"headerAndalucia":   "ES-AN",
	"headerAragon":      "ES-AR",
	"headerAsturias":    "ES-AS",
	"headerBaleares":    "ES-IB",
	"headerCanarias":    "ES-CN",
	"headerCantabria":   "ES-CB",
	"headerCastillaLM":  "ES-CM",
	"headerCastillaYL":  "ES-CL",
	"headerCataluna":    "ES-CT",
	"headerExtremadura": "ES-EX",
	"headerGalicia":     "ES-GA",
	"headerMadrid":      "ES-MD",
	"headerMurcia":      "ES-MC",
	"headerNavarra":     "ES-NC",
	"headerPaisVasco":   "ES-PV",
	"headerRioja":       "ES-RI",
	"headerValencia":    "ES-VC",
	"headerCeuta":       "ES-CE",
	"headerMelilla":     "ES-ML",
}

var spanishRegions = []string{
	"ES-AN", "ES-AR", "ES-AS", "ES-CB", "ES-CE", "ES-CL", "ES-CM", "ES-CN", "ES-CT",
	"ES-EX", "ES-GA", "ES-IB", "ES-MC", "ES-MD", "ES-ML", "ES-NC", "ES-PV", "ES-RI", "ES-VC",
}

var spanishMonths = map[string]time.Month{
	"Enero":      time.January,
	"Febrero":    time.February,
	"Marzo":      time.March,
	"Abril":      time.April,
	"Mayo":       time.May,
	"Junio":      time.June,
	"Julio":      time.July,
	"Agosto":     time.August,
	"Septiembre": time.September,
	"Octubre":    time.October,
	"Noviembre":  time.November,
	"Diciembre":  time.December,
}

type boeCell struct {
	Axis string `xml:"axis,attr"`
	ID   string `xml:"id,attr"`
	Body string `xml:",innerxml"`
}

type boeRow struct {
	TH []boeCell `xml:"th"`
	TD []boeCell `xml:"td"`
}

type boeDocument struct {
	Tables []struct {
		Head []boeRow `xml:"thead>tr"`
		Body []boeRow `xml:"tbody>tr"`
	} `xml:"texto>table"`
}

func parseSpainBOE(data []byte, year int, sourceID string) ([]event, error) {
	var doc boeDocument
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if len(doc.Tables) == 0 {
		return nil, fmt.Errorf("BOE %d: missing holiday table", year)
	}
	tbl := doc.Tables[0]
	var cols []string
	for _, r := range tbl.Head {
		for _, th := range r.TH {
			if th.Axis == "comunidad" {
				code, ok := spanishBOEHeaders[th.ID]
				if !ok {
					return nil, fmt.Errorf("BOE %d: unexpected column id %q", year, th.ID)
				}
				cols = append(cols, code)
			}
		}
	}
	if len(cols) != len(spanishRegions) {
		return nil, fmt.Errorf("BOE %d: got %d regions, want %d", year, len(cols), len(spanishRegions))
	}

	var out []event
	var month time.Month
	for _, r := range tbl.Body {
		if len(r.TD) == 0 {
			continue
		}
		first := strings.Join(strings.Fields(plainText([]byte(r.TD[0].Body))), " ")
		if r.TD[0].Axis == "mes" {
			m, ok := spanishMonths[first]
			if !ok {
				return nil, fmt.Errorf("BOE %d: unknown month %q", year, first)
			}
			month = m
			continue
		}
		if r.TD[0].Axis != "fecha" || month == 0 {
			continue
		}
		dayStr, name, ok := strings.Cut(first, " ")
		day, err := strconv.Atoi(dayStr)
		if !ok || err != nil || day < 1 || day > 31 {
			return nil, fmt.Errorf("BOE %d: invalid date label %q", year, first)
		}
		name = strings.TrimSuffix(strings.TrimSpace(name), ".")
		if len(r.TD)-1 != len(cols) {
			return nil, fmt.Errorf("BOE %d: row %q has %d cells, want %d", year, first, len(r.TD)-1, len(cols))
		}
		date := fmt.Sprintf("%04d-%02d-%02d", year, month, day)
		observed := strings.HasPrefix(name, "Lunes siguiente") ||
			strings.HasPrefix(name, "Día siguiente") ||
			strings.HasPrefix(name, "Sustitución")
		for i, td := range r.TD[1:] {
			mark := strings.Join(strings.Fields(plainText([]byte(td.Body))), "")
			if mark == "" {
				continue
			}
			var kind string
			switch mark {
			case "*", "**":
				kind = "National"
			case "***":
				kind = "Regional"
			default:
				return nil, fmt.Errorf("BOE %d: unexpected marker %q on %s (%s)", year, mark, date, cols[i])
			}
			out = append(out, event{
				date:     date,
				region:   cols[i],
				kind:     kind,
				name:     name,
				source:   sourceID,
				observed: observed,
			})
		}
	}
	return out, nil
}

// Shift_JIS byte sequences for official Japanese Cabinet Office holiday names.
// Keeping an explicit map avoids external encoding dependencies and fails fast
// if a newly enacted holiday introduces an unknown label.
var japanShiftJISNames = map[string]string{
	"8cb393fa":                 "元日",
	"90ac906c82cc93fa":         "成人の日",
	"8c9a8d918b4c944f82cc93fa": "建国記念の日",
	"93568d63926190b693fa":     "天皇誕生日",
	"8f7495aa82cc93fa":         "春分の日",
	"8fba986182cc93fa":         "昭和の日",
	"8c9b96408b4c944f93fa":     "憲法記念日",
	"82dd82c782e882cc93fa":     "みどりの日",
	"82b182c782e082cc93fa":     "こどもの日",
	"8a4382cc93fa":             "海の日",
	"8e5282cc93fa":             "山の日",
	"8c68985682cc93fa":         "敬老の日",
	"8f4895aa82cc93fa":         "秋分の日",
	"8358837c815b836382cc93fa": "スポーツの日",
	"95b689bb82cc93fa":         "文化の日",
	"8bce984a8ab48ed382cc93fa": "勤労感謝の日",
	"8b7893fa":                 "休日",
}

func decodeJapanHolidayName(raw []byte) (string, error) {
	trimmed := bytes.TrimSpace(raw)
	if name, ok := japanShiftJISNames[hex.EncodeToString(trimmed)]; ok {
		return name, nil
	}
	s := string(trimmed)
	for _, known := range japanShiftJISNames {
		if s == known {
			return s, nil
		}
	}
	return "", fmt.Errorf("unknown Japan holiday name bytes %x", trimmed)
}

// parseJapan parses the Cabinet Office syukujitsu.csv feed from 2021 onward,
// distinguishing Article 3(2) substitute holidays (振替休日, observed=true)
// from Article 3(3) Citizen's Holidays (国民の休日, sandwiched between two
// national holidays, observed=false).
func parseJapan(data []byte) ([]event, error) {
	lines := bytes.Split(data, []byte{'\n'})
	if len(lines) < 2 {
		return nil, fmt.Errorf("JP: empty Cabinet Office CSV")
	}
	type rawEntry struct {
		d    time.Time
		name string
	}
	var parsed []rawEntry
	nationalDates := map[string]bool{}
	for _, line := range lines[1:] {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		dateBytes, nameBytes, ok := bytes.Cut(line, []byte{','})
		if !ok {
			return nil, fmt.Errorf("JP: malformed CSV row %q", line)
		}
		d, err := time.Parse("2006/1/2", string(bytes.TrimSpace(dateBytes)))
		if err != nil {
			return nil, fmt.Errorf("JP: invalid date %q: %w", dateBytes, err)
		}
		if d.Year() < 2021 {
			continue
		}
		name, err := decodeJapanHolidayName(nameBytes)
		if err != nil {
			return nil, err
		}
		if name != "休日" {
			nationalDates[d.Format(time.DateOnly)] = true
		}
		parsed = append(parsed, rawEntry{d: d, name: name})
	}
	var out []event
	for _, item := range parsed {
		e := event{
			date:   item.d.Format(time.DateOnly),
			kind:   "National",
			name:   item.name,
			source: "CAO-JP",
		}
		if item.name == "休日" {
			prev := item.d.AddDate(0, 0, -1).Format(time.DateOnly)
			next := item.d.AddDate(0, 0, 1).Format(time.DateOnly)
			if nationalDates[prev] && nationalDates[next] {
				e.note = "国民の休日"
			} else {
				e.observed = true
				e.note = "振替休日"
			}
		}
		out = append(out, e)
	}
	return out, nil
}

// Check the minimum number of distinct dates, allowing one-off additions.
func minimumDates(country, year string) map[string]int {
	switch country {
	case "GB":
		return map[string]int{"england-and-wales": 8, "scotland": 9, "northern-ireland": 10}
	case "ES":
		mins := make(map[string]int, len(spanishRegions))
		for _, r := range spanishRegions {
			if r == "ES-CN" {
				// Canarias has 11 autonomous holidays plus 1 island-specific holiday.
				mins[r] = 11
			} else {
				mins[r] = 12
			}
		}
		return mins
	case "SG":
		if year == "2026" {
			return map[string]int{"": 14}
		}
		return map[string]int{"": 12}
	case "JP":
		return map[string]int{"": 16}
	case "BR":
		return map[string]int{"": 19}
	case "FR":
		// Ascension coincided with May 1 in 2008. DINUM keys by date.
		if year == "2008" {
			return map[string]int{"": 10}
		}
		return map[string]int{"": 11}
	default:
		// OPM can place New Year's Day in the preceding calendar year.
		return map[string]int{"": 10}
	}
}

func decodeCalendar(country string, data []byte) ([]event, error) {
	rows, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) < 2 || !slices.Equal(rows[0], calendarHeader) {
		return nil, fmt.Errorf("%s: missing calendar or invalid header", country)
	}
	seen := map[string]bool{}
	counts := map[string]map[string]int{}
	var events []event
	kinds := map[string][]string{
		"BR": {"Optional", "National"},
		"ES": {"National", "Regional"},
		"FR": {"National"},
		"GB": {"Bank"},
		"JP": {"National"},
		"SG": {"National"},
		"US": {"Government"},
	}
	for _, r := range rows[1:] {
		observed, err := strconv.ParseBool(r[6])
		e := event{date: r[0], region: r[1], kind: r[2], name: r[3], note: r[4], source: r[5], observed: observed}
		_, dateErr := time.Parse(time.DateOnly, e.date)
		_, division := divisions[e.region]
		validRegion := country == "GB" && division ||
			country == "ES" && slices.Contains(spanishRegions, e.region) ||
			country != "GB" && country != "ES" && e.region == ""
		if err != nil || dateErr != nil || !validRegion || strings.TrimSpace(e.name) == "" ||
			calendarSources[e.source].country != country || !slices.Contains(kinds[country], e.kind) || seen[e.date+e.region] {
			return nil, fmt.Errorf("%s: invalid or duplicate holiday %v", country, r)
		}
		seen[e.date+e.region] = true
		year := e.date[:4]
		if counts[year] == nil {
			counts[year] = map[string]int{}
		}
		counts[year][e.region]++
		events = append(events, e)
	}
	years := sortedMapKeys(counts)
	for i, year := range years {
		y, _ := strconv.Atoi(year)
		if i > 0 && strconv.Itoa(y-1) != years[i-1] {
			return nil, fmt.Errorf("%s: coverage gap before %s", country, year)
		}
		for region, minimum := range minimumDates(country, year) {
			if counts[year][region] < minimum {
				return nil, fmt.Errorf("incomplete %s %s %s", country, region, year)
			}
		}
	}
	return events, nil
}

func calendarFile(country string) string { return "holidays_" + strings.ToLower(country) + ".csv" }

// partialRefreshError reports countries that kept their previous calendar while
// the others were refreshed.
type partialRefreshError struct{ err error }

func (e *partialRefreshError) Error() string {
	return "holiday calendars not refreshed:\n" + e.err.Error()
}

func (e *partialRefreshError) Unwrap() error { return e.err }

// fetchCalendars refreshes each country on its own, so a failed source leaves only
// that country's previous calendar in place. It returns a partialRefreshError when
// some countries fail, and a plain error when none could be refreshed.
func fetchCalendars(dir string, client *http.Client) error {
	pages := make(map[string]pageRequest, len(calendarSources))
	for id, source := range calendarSources {
		pages[id] = pageRequest{url: source.url}
	}
	inputs := map[string][]byte{}
	failed := map[string][]error{}
	results := fetchPages(client, pages)
	for _, id := range sortedMapKeys(results) {
		if err := results[id].err; err != nil {
			country := calendarSources[id].country
			failed[country] = append(failed[country], fmt.Errorf("%s: %s: %w", country, id, err))
			continue
		}
		inputs[id] = results[id].data
	}
	pending := map[string][]byte{}
	var errs []error
	for _, spec := range feedCalendars {
		country := spec.country
		if len(failed[country]) > 0 {
			errs = append(errs, failed[country]...)
			continue
		}
		path := filepath.Join(dir, calendarFile(country))
		events, err := spec.parse(inputs)
		if err == nil {
			pending[path], err = refreshCalendar(path, country, events)
		}
		if err != nil {
			delete(pending, path)
			errs = append(errs, fmt.Errorf("%s: %w", country, err))
		}
	}
	if len(pending) == 0 {
		return errors.Join(errs...)
	}
	for path, data := range pending {
		if err := os.WriteFile(path, data, 0644); err != nil {
			return err
		}
	}
	if len(errs) > 0 {
		return &partialRefreshError{errors.Join(errs...)}
	}
	return nil
}

func refreshCalendar(path, country string, events []event) ([]byte, error) {
	if len(events) == 0 {
		return nil, fmt.Errorf("%s: empty refresh", country)
	}

	// Rolling feeds can drop old years. Keep complete historical years.
	old, err := os.ReadFile(path)
	if err == nil {
		previous, err := decodeCalendar(country, old)
		if err != nil {
			return nil, err
		}
		first, last := "9999", ""
		for _, e := range events {
			if len(e.date) != len(time.DateOnly) {
				return nil, fmt.Errorf("%s: invalid date %q", country, e.date)
			}
			first = min(first, e.date[:4])
			last = max(last, e.date[:4])
		}
		for _, e := range previous {
			if e.date[:4] > last {
				return nil, fmt.Errorf("%s: refresh would drop coverage after %s", country, last)
			}
			if e.date[:4] < first {
				events = append(events, e)
			}
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	data, err := encodeCalendar(events)
	if err != nil {
		return nil, err
	}
	if _, err := decodeCalendar(country, data); err != nil {
		return nil, err
	}
	return data, nil
}

// A UK-wide bank holiday must occur in all three published divisions.
func expandBritain(events []event) []event {
	counts := map[string]int{}
	for _, e := range events {
		counts[e.date]++
	}
	var out []event
	for _, e := range events {
		if counts[e.date] == len(divisions) && e.region == "england-and-wales" {
			common := e
			common.region = ""
			out = append(out, common)
		}
		for _, code := range divisions[e.region] {
			local := e
			local.region = code
			out = append(out, local)
		}
	}
	return out
}

// A Spain-wide national holiday must occur as a National holiday across all
// 19 autonomous communities and cities.
func expandSpain(events []event) []event {
	counts := map[string]int{}
	for _, e := range events {
		if e.kind == "National" {
			counts[e.date]++
		}
	}
	out := make([]event, 0, len(events)+16)
	seenNational := map[string]bool{}
	for _, e := range events {
		if e.kind == "National" && counts[e.date] == len(spanishRegions) && !seenNational[e.date] {
			seenNational[e.date] = true
			common := e
			common.region = ""
			out = append(out, common)
		}
		out = append(out, e)
	}
	return out
}

// addBrazilCalculatedFallback supplies the statutory national holidays for
// 2027 until the MGI publishes the ordinance. Official CSV data for a year
// always takes precedence.
func addBrazilCalculatedFallback(byArea map[string]map[int][]event) {
	if byArea["BR"] == nil {
		byArea["BR"] = map[int][]event{}
	}
	if _, ok := byArea["BR"][2027]; !ok {
		byArea["BR"][2027] = brazilNational(2027)
	}
}

func emitHolidays(root, dir string) error {
	var b bytes.Buffer
	emitHeader(&b, "holidays", "github.com/tabularium-orbis/choros/internal/table")
	b.WriteString("var sources = table.Table[string, Source]{\n")
	allSources := maps.Clone(calendarSources)
	maps.Copy(allSources, reviewedSources)
	for _, id := range sortedMapKeys(allSources) {
		s := allSources[id]
		fmt.Fprintf(&b, "{Key:%q, Value:Source{Country:%q, URL:%q, Published:%q}},\n", id, s.country, s.url, s.published)
	}
	b.WriteString("}\n\n// calendars is sorted by area, and each area by year.\nvar calendars = []areaCalendar{\n")
	byArea := map[string]map[int][]event{}
	for _, spec := range feedCalendars {
		country := spec.country
		data, err := os.ReadFile(filepath.Join(dir, calendarFile(country)))
		if err != nil {
			return err
		}
		events, err := decodeCalendar(country, data)
		if err != nil {
			return err
		}
		if spec.expand != nil {
			events = spec.expand(events)
		}
		for _, e := range events {
			area := country
			if e.region != "" {
				area = e.region
			}
			year, _ := strconv.Atoi(e.date[:4])
			if byArea[area] == nil {
				byArea[area] = map[int][]event{}
			}
			byArea[area][year] = append(byArea[area][year], e)
		}
	}
	addBrazilCalculatedFallback(byArea)
	maps.Copy(byArea, reviewedCalendars(byArea["BR"]))
	for _, area := range sortedMapKeys(byArea) {
		fmt.Fprintf(&b, "{%q, []yearEntries{\n", area)
		var years []int
		for year := range byArea[area] {
			years = append(years, year)
		}
		slices.Sort(years)
		for _, year := range years {
			fmt.Fprintf(&b, "{%d, []entry{\n", year)
			entries := byArea[area][year]
			slices.SortFunc(entries, func(a, b event) int { return strings.Compare(a.date, b.date) })
			for i, e := range entries {
				d, err := time.Parse(time.DateOnly, e.date)
				if err != nil || d.Year() != year || allSources[e.source].country != area[:2] || i > 0 && entries[i-1].date == e.date {
					return fmt.Errorf("invalid or duplicate holiday in %s %d: %+v", area, year, e)
				}
				status := e.status
				if status == "" {
					status = "Confirmed"
				}
				fmt.Fprintf(&b, "{%d,%d,%q,%s,%q,%q,%t,%s},\n", d.Month(), d.Day(), e.name, e.kind, e.note, e.source, e.observed, status)
			}
			b.WriteString("}},\n")
		}
		b.WriteString("}},\n")
	}
	b.WriteString("}\n")
	return writeFormattedGo(filepath.Join(root, "holidays", "data_gen.go"), b.Bytes())
}
