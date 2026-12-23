package search

import (
	"testing"
	"unicode/utf8"

	"github.com/tabularium-orbis/choros/internal/textfold"
)

// Compare the filter against exhaustive ranking, including mask collisions,
// repeated letters, Unicode edits, word boundaries and adjacent transpositions.
func FuzzMatcher(f *testing.F) {
	for _, pair := range [][2]string{
		{"aaa", "aaaa"}, {"aaaa", "aaaa"}, {"brazli", "brazil"},
		{"brazyl", "brazil"}, {"brazl", "brazil"}, {"brrazil", "brazil"},
		{"São Paulo", "America/Sao_Paulo"}, {"paul", "sao paulo"},
		{"日本語学", "日本文学"}, {"abcd", "ġbcd"}, {"xy", "ab"},
		{"us", "russia"}, {"japan", "日本"}, {"", ""},
	} {
		f.Add(pair[0], pair[1])
	}
	f.Fuzz(func(t *testing.T, rawQuery, rawLabel string) {
		q, s := textfold.Words(rawQuery), textfold.Words(rawLabel)
		if q == "" || s == "" {
			return
		}
		var labels labelSet
		labels.add(rawLabel)
		m := newMatcher(q)
		want := rank(q, " "+q, s, utf8.RuneCountInString(q))
		if got := m.best(labels); got != want {
			t.Fatalf("query %q label %q: got %d, want %d", q, s, got, want)
		}
	})
}
