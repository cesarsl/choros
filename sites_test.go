package choros_test

import (
	"encoding/csv"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
)

func readSites(t *testing.T, name string, fields int) [][]string {
	t.Helper()
	f, err := os.Open("internal/sites/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.FieldsPerRecord = fields
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 {
		t.Fatalf("empty %s", name)
	}
	return rows[1:]
}

func TestGovernmentSites(t *testing.T) {
	br, _ := choros.ByAlpha2(" br ")
	got := br.GovernmentSites()
	if len(got) != 1 || got[0].WikidataID != "Q155" {
		t.Fatalf("unexpected site for Brazil: %+v", got)
	}
	clear(got)
	if br.GovernmentSites()[0].WikidataID != "Q155" {
		t.Fatal("website data mutated by caller")
	}
	if (choros.Country{}).GovernmentSites() != nil {
		t.Fatal("unexpected website for an unknown country")
	}
	aq, _ := choros.ByAlpha2("AQ")
	if aq.GovernmentSites() != nil {
		t.Fatal("unexpected website for Antarctica")
	}
	kp, _ := choros.ByAlpha2("KP")
	if sites := kp.GovernmentSites(); len(sites) != 1 || sites[0].SecureTransport {
		t.Fatalf("HTTP site should not report secure transport: %+v", sites)
	}
}

func TestWebsiteLanguages(t *testing.T) {
	ca, _ := choros.ByAlpha2("CA")
	site := ca.GovernmentSites()[0]
	tags := site.Languages()
	if !slices.Equal(tags, []string{"en", "fr"}) {
		t.Fatalf("unexpected languages for Canada: %v", tags)
	}
	clear(tags)
	if !slices.Equal(site.Languages(), []string{"en", "fr"}) {
		t.Fatal("language data mutated by caller")
	}
	if (choros.Website{}).Languages() != nil {
		t.Fatal("unexpected languages for an unknown website")
	}
}

// Every published URL needs an approved decision and a review log entry.
// The ledgers may also hold approved alternatives that are not published.
func TestGovernmentWebsiteReview(t *testing.T) {
	type key struct{ code, url string }
	normalize := func(code, link string) key { return key{code, strings.TrimRight(link, "/")} }
	checkSource := func(k key, source string) {
		src, err := url.Parse(source)
		if err != nil || src.Scheme != "https" || src.Hostname() == "" || src.User != nil {
			t.Errorf("invalid source for %v", k)
		}
	}
	approved := map[key]bool{}
	for _, row := range readSites(t, "decisions.csv", 6) {
		k := normalize(row[0], row[1])
		if _, repeated := approved[k]; repeated {
			t.Errorf("repeated decision for %v", k)
		}
		approved[k] = row[2] == "approved"
		if _, err := time.Parse(time.DateOnly, row[3]); err != nil {
			t.Errorf("missing review date for %v", k)
		}
		checkSource(k, row[4])
	}
	logged := map[key]bool{}
	for _, row := range readSites(t, "review.csv", 6) {
		k := normalize(row[0], row[1])
		if _, decided := approved[k]; !decided || logged[k] {
			t.Errorf("repeated or undecided review for %v", k)
		}
		logged[k] = true
		if _, err := time.Parse(time.DateOnly, row[2]); err != nil || row[3] == "" {
			t.Errorf("missing availability check for %v", k)
		}
		if !slices.Contains([]string{"footer", "directory", "agency-page"}, row[4]) {
			t.Errorf("unknown evidence type %q for %v", row[4], k)
		}
		checkSource(k, row[5])
	}

	published := 0
	for _, country := range choros.All() {
		sites := country.GovernmentSites()
		if len(sites) > 1 {
			t.Errorf("several websites for %s", country.Alpha2)
		}
		for _, site := range sites {
			published++
			k := normalize(string(country.Alpha2), site.URL)
			if !approved[k] || !logged[k] {
				t.Errorf("published without an approved review: %v", k)
			}
			u, err := url.Parse(site.URL)
			if err != nil || u.Hostname() == "" || u.User != nil || site.Name == "" || site.WikidataID == "" ||
				(u.Scheme != "https" && u.Scheme != "http") || site.SecureTransport != (u.Scheme == "https") {
				t.Errorf("invalid website %+v", site)
			}
		}
	}
	if want := len(readSites(t, "national.csv", 4)) + len(readSites(t, "territories.csv", 4)); published != want {
		t.Errorf("published %d websites, selected %d", published, want)
	}
}
