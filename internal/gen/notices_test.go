package main

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestScheduleIndexes(t *testing.T) {
	fixtures := map[string]string{
		"DE-":  "<div>Public holidays in Germany 2028</div>",
		"BOE-": "<p>Resolución por la que se publica la relación de fiestas laborales para el año 2028.</p>",
		"MOM-": "<p>Public Holidays for 2028</p>",
	}
	for _, idx := range scheduleIndexes {
		t.Run(idx.publisher, func(t *testing.T) {
			upcoming := fixtures[idx.prefix]
			current := strings.ReplaceAll(upcoming, "2028", "2027")
			idx.sources = map[string]calendarSource{idx.prefix + "2027": {}, "DE-BMI": {}}
			var out strings.Builder
			if err := idx.check([]byte(current), &out); err != nil || out.Len() != 0 {
				t.Fatalf("reviewed schedule: %q, %v", out.String(), err)
			}
			later := strings.ReplaceAll(upcoming, "2028", "2030")
			if err := idx.check([]byte(later+upcoming+current+upcoming), &out); err != nil {
				t.Fatal(err)
			}
			if strings.Count(out.String(), "2028") != 1 || !strings.Contains(out.String(), "2030") || strings.Contains(out.String(), "2029") || strings.Count(out.String(), idx.url) != 2 {
				t.Fatalf("expected one linked notice per new year, got %q", out.String())
			}
			for _, page := range []string{"Copyright 2029", strings.ReplaceAll(current, "2027", "2026")} {
				if err := idx.check([]byte(page), io.Discard); err == nil {
					t.Errorf("accepted missing or stale index %q", page)
				}
			}
		})
	}
}

func TestHolidayNoticePartialFailure(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Host {
		case "www.gov.br":
			if strings.Contains(r.URL.Path, "/2025/") {
				return response(503, "", r), nil
			}
			return response(200, `<p><a href="https://www.in.gov.br/web/dou/-/portaria-mgi-n-678388627">Reviewed</a></p>
				<p>Feriados nacionais e ponto facultativo</p>
				<p><a href="https://www.in.gov.br/web/dou/-/portaria-mgi-n-123">New</a></p>
				<p>Feriados nacionais e ponto facultativo</p>`, r), nil
		case "www.bundesbank.de":
			return response(200, "Public holidays in Germany 2099", r), nil
		case "www.boe.es":
			return response(200, "unexpected layout", r), nil
		case "data.gov.sg":
			return response(200, "Public Holidays for 2099", r), nil
		case "pesquisa.in.gov.br":
			return response(200, "Edição nr 248 de 30/12/2026 - Pág. 59", r), nil
		default:
			t.Fatalf("unexpected URL %s", r.URL)
			return nil, nil
		}
	})}
	var out strings.Builder
	err := checkHolidayNotices(client, 2026, &out)
	if err == nil || !strings.Contains(err.Error(), "503") || !strings.Contains(err.Error(), "www.boe.es") {
		t.Fatalf("expected both index errors, got %v", err)
	}
	got := out.String()
	if strings.Contains(got, "678388627") || !strings.Contains(got, "portaria-mgi-n-123") || !strings.Contains(got, "for 2027 in the official gazette: Edição nr 248") || strings.Count(got, "2099") != 2 {
		t.Fatalf("unexpected notices %q", got)
	}
}
