package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func snapshotRoot(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "internal", "gen", "data")
	if err := os.CopyFS(dir, os.DirFS("data")); err != nil {
		t.Fatal(err)
	}
	sitesDir := filepath.Join(root, "internal", "sites")
	if err := os.MkdirAll(sitesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"decisions.csv", "review.csv", "national.csv", "territories.csv", "languages.csv"} {
		data, err := os.ReadFile(filepath.Join("..", "sites", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(sitesDir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root, dir
}

func TestCLDRRefresh(t *testing.T) {
	_, dir := snapshotRoot(t)
	for _, tc := range []struct {
		file, body, key, want string
		fetch                 func(string, string, *http.Client) error
	}{
		{"currency_names", `{"numbers":{"currencies":{"USD":{"displayName":"Dollar","symbol":"$"},"BADX":{"displayName":"skip"}}}}`, "USD", "Dollar", fetchCurrencyNames},
		{"language_names", `{"localeDisplayNames":{"languages":{"en":"English","eng":"skip"}}}`, "en", "English", fetchLanguageNames},
		{"script_names", `{"localeDisplayNames":{"scripts":{"Latn":"Latin","BadX":"skip"}}}`, "Latn", "Latin", fetchScriptNames},
		{"timezone_cities", `{"dates":{"timeZoneNames":{"zone":{"Asia":{"Calcutta":{"exemplarCity":"Kolkata"}}}}}}`, "Asia/Kolkata", "Kolkata", fetchTimezoneCities},
	} {
		t.Run(tc.file, func(t *testing.T) {
			body := tc.body
			client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				loc := filepath.Base(filepath.Dir(r.URL.Path))
				return response(200, fmt.Sprintf(`{"main":{%q:%s}}`, loc, body), r), nil
			})}
			if err := tc.fetch(dir, "test", client); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "cldr_"+tc.file+".json")
			var got map[string]map[string]string
			if err := readJSONFile(path, &got); err != nil {
				t.Fatal(err)
			}
			for _, loc := range supportedNameLocales {
				if len(got[loc]) != 1 || got[loc][tc.key] != tc.want {
					t.Fatalf("%s: %v", loc, got[loc])
				}
			}
			if tc.file == "currency_names" {
				body = strings.Replace(tc.body, `"symbol":"$"`, `"symbol":"USD"`, 1)
				if err := tc.fetch(dir, "test", client); err == nil || !strings.Contains(err.Error(), "currency symbols") {
					t.Fatalf("expected missing currency symbols error, got %v", err)
				}
				var symbols map[string]map[string]string
				if err := readJSONFile(filepath.Join(dir, "cldr_currency_symbols.json"), &symbols); err != nil || symbols["en"]["USD"] != "$" {
					t.Fatalf("currency symbols changed after failed refresh: %v", err)
				}
			}
			body = "{}"
			if err := tc.fetch(dir, "test", client); err == nil {
				t.Error("accepted empty locale")
			}
			after := map[string]map[string]string{}
			if err := readJSONFile(path, &after); err != nil || after["en"][tc.key] != tc.want {
				t.Errorf("lost previous snapshot: %v", err)
			}
		})
	}
}

func TestFormatRefresh(t *testing.T) {
	dir := t.TempDir()
	body := `{"main":{"en":{"numbers":{"defaultNumberingSystem":"latn","symbols-numberSystem-latn":{"decimal":".","group":","},"currencyFormats-numberSystem-latn":{"standard":"¤0"}}}}}`
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if !strings.Contains(r.URL.Path, "/en/") || body == "" {
			return response(404, "", r), nil
		}
		return response(200, body, r), nil
	})}
	if err := fetchNumberFormats(dir, "test", client); err != nil {
		t.Fatal(err)
	}
	var formats map[string]numberSymbols
	if err := readJSONFile(filepath.Join(dir, "cldr_number_formats.json"), &formats); err != nil {
		t.Fatal(err)
	}
	if len(formats) != 1 || formats["en"] != (numberSymbols{Decimal: ".", Group: ",", System: "latn", CurrencyPattern: "¤0"}) {
		t.Fatal(formats)
	}
	for _, body = range []string{"", "{}", "{"} {
		if err := fetchNumberFormats(dir, "test", client); err == nil {
			t.Errorf("accepted numbers %q", body)
		}
		if err := fetchDateFormats(dir, "test", client); err == nil {
			t.Errorf("accepted dates %q", body)
		}
	}
}

type interruptedBody struct{}

func (interruptedBody) Read(p []byte) (int, error) { return copy(p, "partial"), io.ErrUnexpectedEOF }

func TestCLIRefreshFailures(t *testing.T) {
	root, dir := snapshotRoot(t)
	for _, tc := range []struct{ arg, want string }{
		{"-fetch-holidays", "503"}, {"-fetch-names", "503"}, {"-fetch", "unexpected EOF"},
	} {
		t.Run(tc.arg, func(t *testing.T) {
			client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if tc.arg == "-fetch" {
					resp := response(200, "", r)
					resp.Body = io.NopCloser(interruptedBody{})
					return resp, nil
				}
				return response(503, "", r), nil
			})}
			err := runCLI(flag.NewFlagSet("gen", flag.ContinueOnError), []string{"-root", root, tc.arg}, client)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %s", err, tc.want)
			}
			if err := verifyManifest(dir); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestDownloadSnapshot(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "snapshot")
	body, busy := "first", true
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if busy {
			busy = false
			return response(503, "", r), nil
		}
		return response(200, body, r), nil
	})}
	for _, tc := range []struct{ input, want string }{
		{"first", "first"}, {"", "first"}, {"replacement", "replacement"},
	} {
		body = tc.input
		err := downloadSnapshot(client, "https://example.org/data", dest)
		if (err != nil) != (body == "") {
			t.Fatalf("download %q: %v", body, err)
		}
		got, err := os.ReadFile(dest)
		if err != nil || string(got) != tc.want {
			t.Fatalf("got %q, %v, want %q", got, err, tc.want)
		}
	}
}

func TestFailedRefreshDiscardsEarlierDownloads(t *testing.T) {
	root, dir := snapshotRoot(t)
	requests := 0
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requests++
		if requests == 1 {
			return response(200, "replacement", r), nil
		}
		return response(503, "", r), nil
	})}
	err := runCLI(flag.NewFlagSet("gen", flag.ContinueOnError), []string{"-root", root, "-fetch"}, client)
	if requests != 2+len(retryDelays) || err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("requests=%d, error=%v", requests, err)
	}
	if err := verifyManifest(dir); err != nil {
		t.Fatal(err)
	}
	checkRefreshCleanup(t, root)
}

func TestRefreshGenerationFailure(t *testing.T) {
	root, dir := snapshotRoot(t)
	// Holidays are emitted last, after other packages and the new manifest.
	manifest := filepath.Join(dir, manifestFilename)
	original, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, calendarFile("US")), []byte("bad header"), 0644); err != nil {
		t.Fatal(err)
	}
	err = runCLI(flag.NewFlagSet("gen", flag.ContinueOnError), []string{"-root", root, "-write-manifest", "-verify"}, nil)
	if err == nil || !strings.Contains(err.Error(), "US: missing calendar") {
		t.Fatalf("unexpected error: %v", err)
	}
	got, err := os.ReadFile(manifest)
	if err != nil || string(got) != string(original) {
		t.Fatalf("manifest changed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "codes_gen.go")); !os.IsNotExist(err) {
		t.Fatalf("unexpected generated file: %v", err)
	}
	checkRefreshCleanup(t, root)
}

func TestPublishRefreshRollback(t *testing.T) {
	root, stage := t.TempDir(), t.TempDir()
	for _, file := range []string{"a", "b", "c"} {
		if err := os.WriteFile(filepath.Join(stage, file), []byte("new"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "a"), []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "c"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := publishRefresh(root, stage); err == nil || !strings.Contains(err.Error(), "non-regular") {
		t.Fatalf("unexpected error: %v", err)
	}
	if b, err := os.ReadFile(filepath.Join(root, "a")); err != nil || string(b) != "old" {
		t.Fatalf("original not restored: %q, %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(root, "b")); !os.IsNotExist(err) {
		t.Fatalf("new file not removed: %v", err)
	}
	checkRefreshCleanup(t, root)
}

func TestPublishRefreshCommitsChangedFiles(t *testing.T) {
	root, stage := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(stage, "existing.txt"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stage, "created.txt"), []byte("created"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "existing.txt"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := publishRefresh(root, stage); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{"existing.txt": "new", "created.txt": "created"} {
		got, err := os.ReadFile(filepath.Join(root, path))
		if err != nil || string(got) != want {
			t.Errorf("%s = %q, %v; want %q", path, got, err, want)
		}
	}
	checkRefreshCleanup(t, root)
}

func TestRecoverInterruptedRefresh(t *testing.T) {
	root := t.TempDir()
	backup, err := os.MkdirTemp(root, ".choros-backup-*")
	if err != nil {
		t.Fatal(err)
	}
	backupName := filepath.Base(backup)
	originalDir := filepath.Join(backup, "originals")
	if err := os.MkdirAll(originalDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string]string{"existing.txt": "old", "gap.txt": "gap-old"} {
		if err := os.WriteFile(filepath.Join(originalDir, path), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Model interruption after one existing file was replaced, another was
	// moved aside, and a new file was published.
	for path, body := range map[string]string{"existing.txt": "new", "created.txt": "created"} {
		if err := os.WriteFile(filepath.Join(root, path), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	journal := refreshJournal{Backup: backupName, Files: []refreshEntry{
		{Path: "existing.txt", HadOriginal: true},
		{Path: "gap.txt", HadOriginal: true},
		{Path: "created.txt", HadOriginal: false},
	}}
	if err := createRefreshJournal(root, journal); err != nil {
		t.Fatal(err)
	}
	if err := recoverRefresh(root); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, "existing.txt"))
	if err != nil || string(got) != "old" {
		t.Fatalf("restored existing file = %q, %v; want old", got, err)
	}
	got, err = os.ReadFile(filepath.Join(root, "gap.txt"))
	if err != nil || string(got) != "gap-old" {
		t.Fatalf("restored moved file = %q, %v; want gap-old", got, err)
	}
	if _, err := os.Stat(filepath.Join(root, "created.txt")); !os.IsNotExist(err) {
		t.Fatalf("created file remains after recovery: %v", err)
	}
	checkRefreshCleanup(t, root)
	if err := recoverRefresh(root); err != nil {
		t.Fatalf("second recovery: %v", err)
	}
}

func TestRecoverRefreshCleansPreJournalArtifacts(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{".choros-backup-stale", ".choros-refresh-stale", ".choros-journal-stale"} {
		path := filepath.Join(root, name)
		if err := os.Mkdir(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := recoverRefresh(root); err != nil {
		t.Fatal(err)
	}
	checkRefreshCleanup(t, root)
}

func checkRefreshCleanup(t *testing.T, root string) {
	t.Helper()
	if files, err := filepath.Glob(filepath.Join(root, ".choros-*")); err != nil || len(files) > 0 {
		t.Fatalf("refresh leftovers: %v, %v", files, err)
	}
}
