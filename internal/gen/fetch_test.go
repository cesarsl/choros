package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func response(status int, body string, request *http.Request) *http.Response {
	return &http.Response{
		StatusCode: status,
		Status:     fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    request,
	}
}

func TestResolveGitRef(t *testing.T) {
	const sha = "0123456789abcdef0123456789abcdef01234567"
	calls := 0
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.String() != "https://example.test/commits/main" {
			t.Errorf("request URL = %q, want https://example.test/commits/main", r.URL.String())
		}
		if r.Header.Get("Accept") != "application/json" {
			t.Errorf("Accept = %q, want application/json", r.Header.Get("Accept"))
		}
		return response(http.StatusOK, fmt.Sprintf(`{"sha":%q,"commit":{"message":"update"},"parents":[]}`, sha), r), nil
	})}

	got, err := resolveGitRef(client, "https://example.test/commits", "main", "sha")
	if err != nil {
		t.Fatalf("resolveGitRef(main): %v", err)
	}
	if got != sha {
		t.Fatalf("resolveGitRef(main) = %q, want %q", got, sha)
	}

	got, err = resolveGitRef(client, "https://example.test/commits", strings.ToUpper(sha), "sha")
	if err != nil {
		t.Fatalf("resolveGitRef(SHA): %v", err)
	}
	if got != sha || calls != 1 {
		t.Fatalf("resolveGitRef(SHA) = %q after %d requests, want %q after 1", got, calls, sha)
	}
}

func TestResolveGitRefRetries(t *testing.T) {
	calls := 0
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls < 3 {
			return response(http.StatusServiceUnavailable, "", r), nil
		}
		return response(http.StatusOK, fmt.Sprintf(`{"sha":%q}`, defaultTZRef), r), nil
	})}
	got, err := resolveGitRef(client, "https://example.test/commits", "main", "sha")
	if err != nil || got != defaultTZRef || calls != 3 {
		t.Fatalf("resolved %q after %d requests: %v", got, calls, err)
	}
}

func TestFetchEachStopsAfterFailure(t *testing.T) {
	keys := []string{"a", "b", "c"}
	calls := 0 // One call at a time, so no lock is needed.
	_, err := fetchEach(keys, 1, func(key string) (string, error) {
		calls++
		return "", fmt.Errorf("%s failed", key)
	})
	if err == nil || calls != 1 {
		t.Fatalf("made %d calls, error %v", calls, err)
	}
}

func TestResolveGitRefGitLabCommitID(t *testing.T) {
	const sha = "fedcba9876543210fedcba9876543210fedcba98"
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "https://example.test/repository/commits/main" {
			t.Errorf("request URL = %q, want https://example.test/repository/commits/main", r.URL.String())
		}
		return response(http.StatusOK, fmt.Sprintf(`{"id":%q,"parent_ids":[],"stats":{"total":1}}`, sha), r), nil
	})}

	got, err := resolveGitRef(client, "https://example.test/repository/commits", "main", "id")
	if err != nil {
		t.Fatalf("resolveGitRef(GitLab): %v", err)
	}
	if got != sha {
		t.Fatalf("resolveGitRef(GitLab) = %q, want %q", got, sha)
	}
}

func TestResolveGitRefRejectsInvalidResponses(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
	}{
		{name: "http error", statusCode: http.StatusNotFound, body: `{"message":"not found"}`},
		{name: "invalid sha", statusCode: http.StatusOK, body: `{"sha":"main"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				return response(tt.statusCode, tt.body, r), nil
			})}
			if _, err := resolveGitRef(client, "https://example.test/commits", "main", "sha"); err == nil {
				t.Fatal("expected invalid resolution to fail")
			}
		})
	}
}

func TestResolveUpstreamRefs(t *testing.T) {
	refs := []string{defaultISOCodesRef, defaultCLDRRef, defaultLibphonenumberRef, defaultTZRef}
	paths := []string{
		"https://salsa.debian.org/api/v4/projects/iso-codes-team%2Fiso-codes/repository/commits/main",
		"https://api.github.com/repos/unicode-org/cldr-json/commits/main",
		"https://api.github.com/repos/google/libphonenumber/commits/master",
		"https://api.github.com/repos/eggert/tz/commits/main",
	}
	for failAt := -1; failAt < len(paths); failAt++ {
		calls := 0
		client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			i := calls
			calls++
			if i >= len(paths) || r.URL.String() != paths[i] {
				t.Fatalf("unexpected request %d: %s", i, r.URL)
			}
			if i == failAt {
				return response(404, "", r), nil
			}
			field := "sha"
			if i == 0 {
				field = "id"
			}
			return response(200, fmt.Sprintf(`{%q:%q,"parents":[]}`, field, refs[i]), r), nil
		})}
		iso, cldr, phone, tz, err := resolveUpstreamRefs(client, "main", "main", "master", "main")
		if failAt >= 0 {
			if err == nil || calls != failAt+1 {
				t.Fatalf("failure at %d: %d requests, err=%v", failAt, calls, err)
			}
			continue
		}
		if err != nil || iso != refs[0] || cldr != refs[1] || phone != refs[2] || tz != refs[3] {
			t.Fatalf("resolved %q %q %q %q: %v", iso, cldr, phone, tz, err)
		}
	}
}

func TestFetchAddressFormats(t *testing.T) {
	for _, tt := range []struct {
		name    string
		root    string
		status  int
		body    string
		wantErr bool
	}{
		{"complete", `{"countries":"BR~US"}`, 200, `{"fmt":"%N","sub_zips":"123"}`, false},
		{"rate limited", `{"countries":"BR~US"}`, 429, "", true},
		{"unavailable", `{"countries":"BR~US"}`, 503, "", true},
		{"missing country", `{"countries":"BR~US"}`, 404, "", true},
		{"malformed country", `{"countries":"BR~US"}`, 200, "{", true},
		{"empty index", `{}`, 200, "", true},
		{"bad index", `{`, 200, "", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "libaddressinput.json")
			if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
				t.Fatal(err)
			}
			client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				switch r.URL.String() {
				case addressBase:
					return response(200, tt.root, r), nil
				case addressBase + "/BR":
					return response(tt.status, tt.body, r), nil
				case addressBase + "/US", addressBase + "/ZZ":
					return response(200, `{"fmt":"%A"}`, r), nil
				default:
					return nil, fmt.Errorf("unexpected URL %s", r.URL)
				}
			})}
			err := fetchAddressFormats(dir, client)
			if (err != nil) != tt.wantErr {
				t.Fatalf("fetch error = %v, wantErr %v", err, tt.wantErr)
			}
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if tt.wantErr {
				if string(b) != "original" {
					t.Error("overwrote snapshot after failure")
				}
				return
			}
			var got map[string]rawAddressEntry
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal(err)
			}
			if len(got) != 3 || got["BR"].SubZips != "123" || got["US"].Format != "%A" || got["ZZ"].Format != "%A" {
				t.Fatalf("incomplete snapshot: %+v", got)
			}
		})
	}
}

func TestPartialManifestRevisions(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"cldr_language_names.json", "cldr_date_formats.json", "libaddressinput.json"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := writeManifest(dir, "iso", "original", "phone", "tz", buildUpstreamSources("iso", "original", "phone", "tz"), ""); err != nil {
		t.Fatal(err)
	}
	if err := updateManifest(dir, "new", ""); err != nil {
		t.Fatal(err)
	}
	const stamp = "2026-12-20T10:00:00Z"
	if err := updateManifest(dir, "", stamp); err != nil {
		t.Fatal(err)
	}
	if err := updateManifest(dir, "", ""); err != nil {
		t.Fatal(err)
	}
	m, err := readManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if m.CLDRRef != "original" || !strings.Contains(m.Files["cldr_date_formats.json"].URL, "/tree/original/") || !strings.Contains(m.Files["cldr_language_names.json"].URL, "/tree/new/") || m.Files["libaddressinput.json"].FetchedAt != stamp {
		t.Fatalf("lost provenance: %+v", m)
	}
}

func TestFetchDateFormats(t *testing.T) {
	dir := t.TempDir()
	status := http.StatusNotFound
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if strings.HasSuffix(r.URL.Path, "/en/ca-gregorian.json") {
			return response(200, `{"main":{"en":{"dates":{"calendars":{"gregorian":{"dateFormats":{"short":"M/d/yy"}}}}}}}`, r), nil
		}
		return response(status, "", r), nil
	})}
	if err := fetchDateFormats(dir, "test", client); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "cldr_date_formats.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var formats map[string]string
	if err := json.Unmarshal(b, &formats); err != nil {
		t.Fatal(err)
	}
	if len(formats) != 1 || formats["en"] != "M/d/yy" {
		t.Fatalf("unexpected formats: %v", formats)
	}
	status = http.StatusServiceUnavailable
	if err := fetchDateFormats(dir, "test", client); err == nil {
		t.Error("temporary server error treated as missing locale")
	}
}

func TestFetchEndonyms(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("data")); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, "cldr_endonyms.json")
	before, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	fixture := func(r *http.Request) *http.Response {
		loc := filepath.Base(filepath.Dir(r.URL.Path))
		kind := strings.TrimSuffix(filepath.Base(r.URL.Path), ".json")
		if !slices.Contains(supportedNameLocales, loc) {
			return response(404, "", r)
		}
		names := `{"BR":"Brazil","IS":"Iceland"}`
		if loc == "pt" {
			names = `{"BR":"Brasil"}`
		}
		if kind == "languages" {
			names = `{"pt":"Portuguese"}`
			if loc == "pt" {
				names = `{"pt":"português"}`
			}
		}
		body := fmt.Sprintf(`{"main":{%q:{"localeDisplayNames":{%q:%s}}}}`, loc, kind, names)
		return response(200, body, r)
	}
	for _, tc := range []struct {
		name, file string
		status     int
		body       string
	}{
		{"required locale", "territories", 404, ""},
		{"rate limit", "territories", 429, ""},
		{"server failure", "languages", 503, ""},
		{"invalid JSON", "territories", 200, "{"},
		{"missing locale", "languages", 200, `{"main":{}}`},
		{"missing names", "territories", 200, `{"main":{"pt":{"localeDisplayNames":{}}}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := "/pt/" + tc.file + ".json"
			client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if strings.HasSuffix(r.URL.Path, target) {
					return response(tc.status, tc.body, r), nil
				}
				return fixture(r), nil
			})}
			if err := fetchEndonyms(dir, "ref", client); err == nil || !strings.Contains(err.Error(), target) {
				t.Errorf("expected error identifying %s, got %v", target, err)
			}
			got, err := os.ReadFile(dest)
			if err != nil || string(got) != string(before) {
				t.Fatalf("failed refresh changed the snapshot: %v", err)
			}
		})
	}
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) { return fixture(r), nil })}
	if err := fetchEndonyms(dir, "ref", client); err != nil {
		t.Fatal(err)
	}
	var got rawEndonyms
	if err := readJSONFile(dest, &got); err != nil {
		t.Fatal(err)
	}
	if got.Countries["IS"] != "Iceland" || got.Countries["BR"] != "Brasil" || got.Languages["pt"] != "português" {
		t.Fatalf("unexpected fallback or native names: %+v", got)
	}
}
