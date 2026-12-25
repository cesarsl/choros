package main

import (
	"errors"
	"flag"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	retryDelays = []time.Duration{0, 0}
	os.Exit(m.Run())
}

func TestFetchPageRetries(t *testing.T) {
	timeout := errors.New("i/o timeout")
	for _, tc := range []struct {
		name     string
		statuses []int // 0 is a network error, -1 an interrupted body
		attempts int
		ok       bool
	}{
		{"first attempt", []int{200}, 1, true},
		{"after timeout", []int{0, 200}, 2, true},
		{"after server errors", []int{503, 429, 200}, 3, true},
		{"after interrupted body", []int{-1, 200}, 2, true},
		{"gives up", []int{0, 0, 0, 200}, 3, false},
		{"not found is final", []int{404, 200}, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			attempts := 0
			client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				body, _ := io.ReadAll(r.Body)
				if r.Method != http.MethodPost || string(body) != "q=x" {
					t.Errorf("attempt %d sent %s %q", attempts+1, r.Method, body)
				}
				status := tc.statuses[attempts]
				attempts++
				switch status {
				case 0:
					return nil, timeout
				case -1:
					resp := response(200, "", r)
					resp.Body = io.NopCloser(interruptedBody{})
					return resp, nil
				}
				return response(status, "page", r), nil
			})}
			data, err := fetchPage(client, pageRequest{url: "https://example.test", form: url.Values{"q": {"x"}}})
			if attempts != tc.attempts || (err == nil) != tc.ok || tc.ok && string(data) != "page" {
				t.Fatalf("got %q, %v after %d attempts", data, err, attempts)
			}
		})
	}
}

// britainFeed renders the current GB snapshot in the GOV.UK feed format.
func britainFeed(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, calendarFile("GB")))
	if err != nil {
		t.Fatal(err)
	}
	events, err := decodeCalendar("GB", data)
	if err != nil {
		t.Fatal(err)
	}
	byDivision := map[string][]string{}
	for _, e := range events {
		byDivision[e.region] = append(byDivision[e.region], `{"title":"`+e.name+` (test)","date":"`+e.date+`","notes":"","bunting":true}`)
	}
	var divs []string
	for _, d := range sortedMapKeys(byDivision) {
		divs = append(divs, `"`+d+`":{"division":"`+d+`","events":[`+strings.Join(byDivision[d], ",")+`]}`)
	}
	return "{" + strings.Join(divs, ",") + "}"
}

func TestPartialCalendarRefresh(t *testing.T) {
	root, dir := snapshotRoot(t)
	for _, pkg := range []string{
		"address", "currency", "geo", "group", "historic", "holidays", "locale", "names", "internal/namedata",
		"phone", "preferences", "search", "subdivision", "timezone", "travel",
	} {
		if err := os.Mkdir(filepath.Join(root, pkg), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	before := map[string]string{}
	for _, country := range []string{"BR", "ES", "FR", "GB", "JP", "SG", "US"} {
		data, err := os.ReadFile(filepath.Join(dir, calendarFile(country)))
		if err != nil {
			t.Fatal(err)
		}
		before[country] = string(data)
	}
	feed := britainFeed(t, dir)
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Host {
		case "www.gov.uk":
			return response(200, feed, r), nil
		case "www.boe.es":
			return nil, errors.New("i/o timeout")
		}
		return response(200, "unexpected layout", r), nil
	})}
	err := runCLI(flag.NewFlagSet("gen", flag.ContinueOnError), []string{"-root", root, "-fetch-holidays", "-verify"}, client)
	var partial *partialRefreshError
	if !errors.As(err, &partial) {
		t.Fatalf("got %v, want a partial refresh error", err)
	}
	for _, want := range []string{"ES: BOE-2026", "i/o timeout", "BR: ", "FR: ", "JP: ", "SG: ", "US: "} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %q: %v", want, err)
		}
	}
	if strings.Contains(err.Error(), "GB: ") {
		t.Errorf("GB reported as failed: %v", err)
	}
	for _, country := range sortedMapKeys(before) {
		data, err := os.ReadFile(filepath.Join(dir, calendarFile(country)))
		if err != nil {
			t.Fatal(err)
		}
		if changed := string(data) != before[country]; changed != (country == "GB") {
			t.Errorf("%s: changed = %v", country, changed)
		}
	}
	if err := verifyManifest(dir); err != nil {
		t.Error(err)
	}
}

func TestGazetteEditions(t *testing.T) {
	const result = `<a href='../jsp/visualiza/index.jsp?jornal=515&amp;pagina=59&amp;data=30/12/2025'> Diário Oficial da União - Seção 1 Edição nr 248 de 30/12/2025 - Pág. 59</a>`
	got, err := gazetteEditions([]byte(result))
	if want := []string{"Edição nr 248 de 30/12/2025 - Pág. 59"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %q, %v, want %q", got, err, want)
	}
	if got, err := gazetteEditions([]byte("<p>Nenhum item encontrado para a pesquisa solicitada.</p>")); err != nil || len(got) != 0 {
		t.Errorf("empty result: got %q, %v", got, err)
	}
	if _, err := gazetteEditions([]byte("<title>Request Rejected</title>")); err == nil {
		t.Error("accepted an unexpected page")
	}
}

// The search must cover the December before a calendar and the year itself.
func TestGazetteSearchYears(t *testing.T) {
	for year, want := range map[int][]string{
		2026: {"2027 in 2026"},
		2027: {"2027 in 2026", "2027 in 2027", "2028 in 2027"},
	} {
		queries := make(chan string, 8)
		client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.String() != gazetteSearch {
				return response(404, "", r), nil
			}
			if err := r.ParseForm(); err != nil {
				return nil, err
			}
			phrase := strings.Trim(r.Form.Get("edicao.txtPesquisa"), `"`)
			queries <- strings.TrimPrefix(phrase, "ponto facultativo no ano de ") + " in " + r.Form.Get("edicao.ano")
			return response(200, "Nenhum item encontrado", r), nil
		})}
		if err := checkHolidayNotices(client, year, io.Discard); err == nil {
			t.Error("unavailable indexes were not reported")
		}
		close(queries)
		var got []string
		for q := range queries {
			got = append(got, q)
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("%d: searched %q, want %q", year, got, want)
		}
	}
}

// Update brazilReviewedYear when an ordinance is added to holidays_br.csv.
func TestBrazilReviewedYear(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("data", calendarFile("BR")))
	if err != nil {
		t.Fatal(err)
	}
	events, err := decodeCalendar("BR", data)
	if err != nil {
		t.Fatal(err)
	}
	last := ""
	for _, e := range events {
		last = max(last, e.date[:4])
	}
	if want := time.Date(brazilReviewedYear, 1, 1, 0, 0, 0, 0, time.UTC).Format("2006"); last != want {
		t.Errorf("last BR calendar is %s, brazilReviewedYear is %s", last, want)
	}
}
