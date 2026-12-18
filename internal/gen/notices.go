package main

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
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

func checkHolidayNotices(year int) error {
	client := http.Client{Timeout: 30 * time.Second}
	// Check both the year of publication and the prior December.
	for _, y := range []int{year - 1, year} {
		url := fmt.Sprintf("https://www.gov.br/gestao/pt-br/acesso-a-informacao/institucional/atos-normativos/%d/%d-portarias", y, y)
		r, err := client.Get(url)
		if err != nil {
			return err
		}
		data, err := io.ReadAll(io.LimitReader(r.Body, 16<<20))
		r.Body.Close()
		if err != nil {
			return err
		}
		if r.StatusCode != http.StatusOK {
			return fmt.Errorf("%s: %s", url, r.Status)
		}
		notices, err := holidayNotices(data)
		if err != nil {
			return fmt.Errorf("%s: %w", url, err)
		}
		for _, notice := range notices {
			// Reviewed documents for the 2025 and 2026 calendars.
			if strings.HasSuffix(notice, "-626372590") || strings.HasSuffix(notice, "-678388627") || strings.HasSuffix(notice, "-740421653") {
				continue
			}
			fmt.Println("Review Brazilian holiday ordinance", notice)
		}
	}
	return nil
}
