package phone_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/phone"
)

func TestParseWithExtension(t *testing.T) {
	const us = "+16502530000"
	valid := []struct {
		raw, e164, ext string
	}{
		{"(650) 253-0000", us, ""},
		{"(650) 253-0000 ext. 123", us, "123"},
		{"(650) 253-0000, EXT 123", us, "123"},
		{"650-253-0000x007", us, "007"},
		{"+1 650 253 0000 Extension 5", us, "5"},
		{"+16502530000;ext=123", us, "123"},
		{"011 55 11 96123-4567 x12", "+5511961234567", "12"},
		{"6502530000 x" + strings.Repeat("1", 20), us, strings.Repeat("1", 20)},
		{"tel:+1-650-253-0000", us, ""},
		{"TEL:+1(650)253.0000;EXT=1-2-3", us, "123"},
		{"tel:+16502530000;foo=bar;isub=9", us, ""},
	}
	for _, tt := range valid {
		n, ext, err := phone.ParseWithExtension(tt.raw, choros.US)
		if err != nil || n.E164 != tt.e164 || ext != tt.ext {
			t.Errorf("%q = %q, %q, %v", tt.raw, n.E164, ext, err)
		}
	}
	for _, raw := range []string{
		"", "x123", "ext 123", "650-253-0000 ext", "650-253-0000 x1 x2", "650-253-0000 x12a",
		"650-253-0000 #123", "650-253-0000,123", "6502530000 x" + strings.Repeat("1", 21),
		"650-253-0000 exten\u017fion 5",
		"tel:", "tel:6502530000", "tel:6502530000;phone-context=+1", "tel:+1 650 253 0000",
		"tel:+16502530000;ext=", "tel:+16502530000;ext=1 2", "tel:+16502530000;ext=a", "tel:+16502530000;",
		"tel:+16502530000;ext=1;ext=2", "tel:+16502530000;ext=1;isub=2", "tel:+16502530000;m-x=1",
		"tel:+16502530000;phone-context=+1", "tel:%2B16502530000",
	} {
		if n, ext, err := phone.ParseWithExtension(raw, choros.US); !errors.Is(err, phone.ErrInvalidNumber) || n != (phone.Number{}) || ext != "" {
			t.Errorf("%q = %v, %q, %v, want ErrInvalidNumber", raw, n, ext, err)
		}
	}
	if _, err := phone.Parse("(650) 253-0000 ext. 123", choros.US); err == nil {
		t.Error("Parse accepted an extension")
	}
}

func TestRFC3966(t *testing.T) {
	n, err := phone.ParseE164("+16502530000")
	if err != nil {
		t.Fatal(err)
	}
	for ext, want := range map[string]string{
		"": "tel:+16502530000", "007": "tel:+16502530000;ext=007",
		"1-2": "", "a": "", "\u0661": "", strings.Repeat("1", 21): "",
	} {
		if got, ok := n.RFC3966(ext); got != want || ok != (want != "") {
			t.Errorf("RFC3966(%q) = %q, %v", ext, got, ok)
		}
	}
	for _, e164 := range []string{"", "+", "+123", "16502530000", "+1650;x=1", "+1234567890123456"} {
		if got, ok := (phone.Number{E164: e164}).RFC3966(""); ok {
			t.Errorf("E164 %q gave %q", e164, got)
		}
	}
}

func FuzzParseWithExtension(f *testing.F) {
	for _, s := range []string{"650-253-0000 ext. 12", "tel:+16502530000;ext=1", "+5511961234567", "x", "tel:+1;="} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		n, ext, err := phone.ParseWithExtension(raw, choros.US)
		if err != nil {
			if !errors.Is(err, phone.ErrInvalidNumber) {
				t.Fatalf("unexpected error %v", err)
			}
			return
		}
		uri, ok := n.RFC3966(ext)
		if !ok {
			t.Fatalf("no URI for %q, %q", n.E164, ext)
		}
		again, ext2, err := phone.ParseWithExtension(uri, choros.US)
		if err != nil || again.E164 != n.E164 || ext2 != ext {
			t.Fatalf("%q -> %q -> %q, %q, %v", raw, uri, again.E164, ext2, err)
		}
	})
}
