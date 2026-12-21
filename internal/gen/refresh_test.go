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
	body := "first"
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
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
