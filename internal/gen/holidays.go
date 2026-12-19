package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"io"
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
	"MGI":     {"BR", "https://www.gov.br/gestao/pt-br/assuntos/noticias/2025/dezembro/confira-o-calendario-oficial-de-feriados-nacionais-e-pontos-facultativos-em-2026/", "2025-12-30"},
	"MGI-Oct": {"BR", "https://www.gov.br/gestao/pt-br/assuntos/noticias/2026/outubro/ponto-facultativo-do-dia-do-servidor-publico-sera-transferido-para-30-de-outubro", "2026-10-26"},
	"GOV.UK":  {"GB", "https://www.gov.uk/bank-holidays.json", ""},
	"DINUM":   {"FR", "https://calendrier.api.gouv.fr/jours-feries/metropole.json", ""},
	"OPM":     {"US", "https://www.opm.gov/policy-data-oversight/pay-leave/federal-holidays/", ""},
}

type event struct {
	date, region, kind, name, note, source string
	observed                               bool
	status                                 string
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

// Check the minimum number of distinct dates, allowing one-off additions.
func minimumDates(country, year string) map[string]int {
	switch country {
	case "GB":
		return map[string]int{"england-and-wales": 8, "scotland": 9, "northern-ireland": 10}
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
	kinds := map[string][]string{"BR": {"Optional", "National"}, "FR": {"National"}, "US": {"Government"}, "GB": {"Bank"}}
	for _, r := range rows[1:] {
		observed, err := strconv.ParseBool(r[6])
		e := event{date: r[0], region: r[1], kind: r[2], name: r[3], note: r[4], source: r[5], observed: observed}
		_, dateErr := time.Parse(time.DateOnly, e.date)
		_, division := divisions[e.region]
		validRegion := country == "GB" && division || country != "GB" && e.region == ""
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

func fetchCalendars(dir string) error {
	client := &http.Client{Timeout: 30 * time.Second}
	inputs := map[string][]byte{}
	for _, id := range sortedMapKeys(calendarSources) {
		resp, err := client.Get(calendarSources[id].url)
		if err != nil {
			return err
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, (8<<20)+1))
		resp.Body.Close()
		if err != nil {
			return err
		}
		if len(data) > 8<<20 {
			return fmt.Errorf("%s: oversized calendar response", id)
		}
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("%s: %s", id, resp.Status)
		}
		inputs[id] = data
	}
	adapters := map[string]func() ([]event, error){
		"GB": func() ([]event, error) { return parseBritain(inputs["GOV.UK"]) },
		"FR": func() ([]event, error) { return parseFrance(inputs["DINUM"]) },
		"BR": func() ([]event, error) { return parseBrazil(inputs["MGI"], inputs["MGI-Oct"]) },
		"US": func() ([]event, error) { return parseOPM(inputs["OPM"]) },
	}
	pending := map[string][]byte{}
	for country, parse := range adapters {
		events, err := parse()
		if err != nil {
			return fmt.Errorf("%s: %w", country, err)
		}
		if len(events) == 0 {
			return fmt.Errorf("%s: empty refresh", country)
		}
		path := filepath.Join(dir, calendarFile(country))
		// Rolling feeds can drop old years. Keep complete historical years.
		old, err := os.ReadFile(path)
		if err == nil {
			previous, err := decodeCalendar(country, old)
			if err != nil {
				return err
			}
			first, last := "9999", ""
			for _, e := range events {
				if len(e.date) != len(time.DateOnly) {
					return fmt.Errorf("%s: invalid date %q", country, e.date)
				}
				first = min(first, e.date[:4])
				last = max(last, e.date[:4])
			}
			for _, e := range previous {
				if e.date[:4] > last {
					return fmt.Errorf("%s: refresh would drop coverage after %s", country, last)
				}
				if e.date[:4] < first {
					events = append(events, e)
				}
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		data, err := encodeCalendar(events)
		if err != nil {
			return err
		}
		if _, err := decodeCalendar(country, data); err != nil {
			return err
		}
		pending[path] = data
	}
	for path, data := range pending {
		if err := os.WriteFile(path, data, 0644); err != nil {
			return err
		}
	}
	return nil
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

func emitHolidays(root, dir string) error {
	var b bytes.Buffer
	emitHeader(&b, "holidays")
	b.WriteString("var sources = map[string]Source{\n")
	allSources := maps.Clone(calendarSources)
	maps.Copy(allSources, reviewedSources)
	for _, id := range sortedMapKeys(allSources) {
		s := allSources[id]
		fmt.Fprintf(&b, "%q: {Country:%q, URL:%q, Published:%q},\n", id, s.country, s.url, s.published)
	}
	b.WriteString("}\n\nvar calendars = map[string]map[int][]entry{\n")
	byArea := map[string]map[int][]event{}
	for _, country := range []string{"BR", "FR", "GB", "US"} {
		data, err := os.ReadFile(filepath.Join(dir, calendarFile(country)))
		if err != nil {
			return err
		}
		events, err := decodeCalendar(country, data)
		if err != nil {
			return err
		}
		if country == "GB" {
			events = expandBritain(events)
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
	maps.Copy(byArea, reviewedCalendars(byArea["BR"]))
	for _, area := range sortedMapKeys(byArea) {
		fmt.Fprintf(&b, "%q:{\n", area)
		var years []int
		for year := range byArea[area] {
			years = append(years, year)
		}
		slices.Sort(years)
		for _, year := range years {
			fmt.Fprintf(&b, "%d:{\n", year)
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
			b.WriteString("},\n")
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n")
	return writeFormattedGo(filepath.Join(root, "holidays", "data_gen.go"), b.Bytes())
}
