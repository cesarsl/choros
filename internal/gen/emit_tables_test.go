package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestEmitSubdivisionsValidation(t *testing.T) {
	out := filepath.Join(t.TempDir(), "data_gen.go")
	cases := []struct {
		name    string
		subs    []genSubdivision
		wantErr string
	}{
		{
			name: "unsorted codes",
			subs: []genSubdivision{
				{Code: "BR-SP", Country: "BR", Name: "São Paulo"},
				{Code: "BR-RJ", Country: "BR", Name: "Rio de Janeiro"},
			},
			wantErr: "strictly sorted",
		},
		{
			name: "duplicate codes",
			subs: []genSubdivision{
				{Code: "BR-SP", Country: "BR", Name: "São Paulo"},
				{Code: "BR-SP", Country: "BR", Name: "São Paulo"},
			},
			wantErr: "strictly sorted",
		},
		{
			name: "non-contiguous country",
			subs: []genSubdivision{
				{Code: "AA-01", Country: "BR", Name: "One"},
				{Code: "BB-01", Country: "US", Name: "Two"},
				{Code: "CC-01", Country: "BR", Name: "Three"},
			},
			wantErr: "not contiguous",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := emitSubdivisions(out, tc.subs)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("emitSubdivisions() err = %v, want substring %q", err, tc.wantErr)
			}
		})
	}
}

func TestEmitLocaleValidation(t *testing.T) {
	out := filepath.Join(t.TempDir(), "data_gen.go")
	validLangs := []genLanguage{{Code: "en", Name: "English"}, {Code: "pt", Name: "Portuguese"}}
	validScripts := []genScript{{Code: "Arab", Name: "Arabic"}, {Code: "Latn", Name: "Latin"}}

	cases := []struct {
		name    string
		langs   []genLanguage
		aliases map[string]string
		scripts []genScript
		wantErr string
	}{
		{
			name:    "unsorted languages",
			langs:   []genLanguage{{Code: "pt", Name: "Portuguese"}, {Code: "en", Name: "English"}},
			scripts: validScripts,
			wantErr: "languages are not strictly sorted",
		},
		{
			name:    "alias collides with canonical code",
			langs:   validLangs,
			aliases: map[string]string{"pt": "en"},
			scripts: validScripts,
			wantErr: "collides with canonical",
		},
		{
			name:    "unsorted scripts",
			langs:   validLangs,
			scripts: []genScript{{Code: "Latn", Name: "Latin"}, {Code: "Arab", Name: "Arabic"}},
			wantErr: "scripts are not strictly sorted",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := emitLocale(out, tc.langs, tc.aliases, tc.scripts, nil, nil)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("emitLocale() err = %v, want substring %q", err, tc.wantErr)
			}
		})
	}
}
