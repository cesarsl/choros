package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

// MGI lists an ordinance link followed by a paragraph describing its scope.
// Report new documents for review without treating a mention as a calendar.
func holidayNotices(data []byte) ([]string, error) {
	link := regexp.MustCompile(`(?i)href="(https://www\.in\.gov\.br/[a-zA-Z0-9./_-]*portaria-mgi-[a-zA-Z0-9./_-]+)"`)
	paragraphs := regexp.MustCompile(`(?is)<p\b[^>]*>.*?</p>`)
	var notices []string
	var previous string
	found := false
	for _, p := range paragraphs.FindAll(data, -1) {
		text := strings.ToLower(strings.Join(strings.Fields(plainText(p)), " "))
		if previous != "" && strings.Contains(text, "feriados nacionais") && strings.Contains(text, "ponto facultativo") {
			notices = append(notices, previous)
		}
		previous = ""
		if m := link.FindSubmatch(p); m != nil {
			previous = string(m[1])
			found = true
		}
	}
	if !found {
		return nil, fmt.Errorf("no MGI ordinance links found")
	}
	return notices, nil
}

// Compare against reviewed publications because coverage can extend further.
// Germany also has calculated dates beyond its latest Bundesbank schedule.
type scheduleIndex struct {
	publisher, url, prefix string
	year                   *regexp.Regexp
	sources                map[string]calendarSource
}

var scheduleIndexes = []scheduleIndex{
	{"Bundesbank", "https://www.bundesbank.de/en/tasks/payment-systems/target/common-components-of-target-services", "DE-",
		regexp.MustCompile(`Public holidays in Germany\s+(20[0-9]{2})\b`), reviewedSources},
	{"BOE", "https://www.boe.es/buscar/boe.php?campo%5B1%5D=TITULOS&dato%5B1%5D=relaci%C3%B3n+de+fiestas+laborales&sort_field%5B0%5D=FPU&sort_order%5B0%5D=desc&accion=Buscar", "BOE-",
		regexp.MustCompile(`(?i)relación de fiestas laborales para el año (20[0-9]{2})\b`), calendarSources},
	{"Singapore MOM", "https://data.gov.sg/collections/691/view", "MOM-",
		regexp.MustCompile(`Public Holidays for (20[0-9]{2})\b`), calendarSources},
}

func (idx scheduleIndex) check(data []byte, out io.Writer) error {
	var reviewed, latest int
	for id := range idx.sources {
		if suffix, ok := strings.CutPrefix(id, idx.prefix); ok {
			y, _ := strconv.Atoi(suffix)
			reviewed = max(reviewed, y)
		}
	}
	found := make(map[int]bool)
	for _, match := range idx.year.FindAllSubmatch(data, -1) {
		y, _ := strconv.Atoi(string(match[1]))
		found[y] = true
		latest = max(latest, y)
	}
	if reviewed == 0 {
		return fmt.Errorf("no reviewed schedules for %s", idx.prefix)
	}
	if latest < reviewed {
		return fmt.Errorf("expected schedule for %d or later", reviewed)
	}
	for y := reviewed + 1; y <= latest; y++ {
		if found[y] {
			fmt.Fprintf(out, "- Review %s holiday schedule for %d <%s>\n", idx.publisher, y, idx.url)
		}
	}
	return nil
}

func noticePage(client *http.Client, url string) ([]byte, error) {
	r, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP status %d", r.StatusCode)
	}
	const limit = 16 << 20
	data, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if len(data) > limit {
		return nil, errors.New("oversized holiday index")
	}
	return data, err
}

func checkHolidayNotices(client *http.Client, year int, out io.Writer) error {
	var errs []error
	// Check both the year of publication and the prior December.
	for _, y := range []int{year - 1, year} {
		url := fmt.Sprintf("https://www.gov.br/gestao/pt-br/acesso-a-informacao/institucional/atos-normativos/%d/%d-portarias", y, y)
		data, err := noticePage(client, url)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", url, err))
			continue
		}
		notices, err := holidayNotices(data)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", url, err))
			continue
		}
		for _, notice := range notices {
			// Reviewed documents for the 2025 and 2026 calendars.
			if strings.HasSuffix(notice, "-626372590") || strings.HasSuffix(notice, "-678388627") || strings.HasSuffix(notice, "-740421653") {
				continue
			}
			fmt.Fprintln(out, "- Review Brazilian holiday ordinance", notice)
		}
	}
	for _, idx := range scheduleIndexes {
		data, err := noticePage(client, idx.url)
		if err == nil {
			err = idx.check(data, out)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", idx.url, err))
		}
	}
	return errors.Join(errs...)
}
