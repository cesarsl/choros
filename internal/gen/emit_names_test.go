package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestEmitTableSortedAndQuoted(t *testing.T) {
	var buf bytes.Buffer
	emitTable(&buf, "byAnyName", "string", "choros.Alpha2", map[string]string{
		"zeta":       "ZZ",
		"alpha":      "AA",
		"say \"hi\"": "SH",
		"tab\there":  "TB",
	})
	got := buf.String()
	want := "var byAnyName = table[string, choros.Alpha2]{\n" +
		"\t{\"alpha\", \"AA\"},\n" +
		"\t{\"say \\\"hi\\\"\", \"SH\"},\n" +
		"\t{\"tab\\there\", \"TB\"},\n" +
		"\t{\"zeta\", \"ZZ\"},\n" +
		"}\n\n"
	if got != want {
		t.Fatalf("emitTable output mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestEmitLocaleTableSkipsEmptyLocales(t *testing.T) {
	byLocale := map[string]map[string]int{
		"en": {"b": 2, "a": 1},
		"de": {},
		// "fr" is absent entirely.
	}
	literal := func(v int) string { return strings.Repeat("x", v) }

	var buf bytes.Buffer
	emitLocaleTable(&buf, "tbl", "string", "string", []string{"de", "en", "fr"}, byLocale, literal)
	got := buf.String()

	if strings.Contains(got, `"de"`) || strings.Contains(got, `"fr"`) {
		t.Fatalf("empty or absent locale was emitted:\n%s", got)
	}
	want := "var tbl = localeTable[string, string]{\n" +
		"\t{\"en\", table[string, string]{\n" +
		"\t\t{\"a\", x},\n" +
		"\t\t{\"b\", xx},\n" +
		"\t}},\n" +
		"}\n\n"
	if got != want {
		t.Fatalf("emitLocaleTable output mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestEmitLocaleTableKeepsLocaleOrder(t *testing.T) {
	byLocale := map[string]map[string]string{
		"ja": {"JP": "Japan"},
		"ar": {"EG": "Egypt"},
	}
	var buf bytes.Buffer
	emitLocaleTable(&buf, "tbl", "string", "string", []string{"ja", "ar"}, byLocale, func(s string) string { return `"` + s + `"` })
	got := buf.String()
	if strings.Index(got, `{"ja"`) > strings.Index(got, `{"ar"`) {
		t.Fatalf("locales not emitted in the given order:\n%s", got)
	}
	if !strings.Contains(got, `{"JP", "Japan"},`) {
		t.Fatalf("literal function output missing:\n%s", got)
	}
}
