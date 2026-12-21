//go:build go1.27

package choros_test

import (
	"encoding"
	jsonv2 "encoding/json/v2"
	"testing"

	"github.com/tabularium-orbis/choros"
)

func TestJSONv2MarshalingAndValidation(t *testing.T) {
	// Compile-time interface assertions for Go 1.24+ TextAppender and Go 1.27 json/v2.
	var (
		_ encoding.TextAppender  = choros.Alpha2("")
		_ jsonv2.MarshalerTo     = choros.Alpha2("")
		_ jsonv2.UnmarshalerFrom = (*choros.Alpha2)(nil)
		_ encoding.TextAppender  = choros.Alpha3("")
		_ jsonv2.MarshalerTo     = choros.Alpha3("")
		_ jsonv2.UnmarshalerFrom = (*choros.Alpha3)(nil)
		_ encoding.TextAppender  = choros.Numeric("")
		_ jsonv2.MarshalerTo     = choros.Numeric("")
		_ jsonv2.UnmarshalerFrom = (*choros.Numeric)(nil)
		_ encoding.TextAppender  = choros.RegionCode("")
		_ jsonv2.MarshalerTo     = choros.RegionCode("")
		_ jsonv2.UnmarshalerFrom = (*choros.RegionCode)(nil)
		_ encoding.TextAppender  = choros.CallingCode("")
		_ jsonv2.MarshalerTo     = choros.CallingCode("")
		_ jsonv2.UnmarshalerFrom = (*choros.CallingCode)(nil)
		_ encoding.TextAppender  = choros.CurrencyCode("")
		_ jsonv2.MarshalerTo     = choros.CurrencyCode("")
		_ jsonv2.UnmarshalerFrom = (*choros.CurrencyCode)(nil)
		_ encoding.TextAppender  = choros.LanguageCode("")
		_ jsonv2.MarshalerTo     = choros.LanguageCode("")
		_ jsonv2.UnmarshalerFrom = (*choros.LanguageCode)(nil)
		_ encoding.TextAppender  = choros.ScriptCode("")
		_ jsonv2.MarshalerTo     = choros.ScriptCode("")
		_ jsonv2.UnmarshalerFrom = (*choros.ScriptCode)(nil)
	)

	type payload struct {
		A2   choros.Alpha2            `json:"a2"`
		A3   choros.Alpha3            `json:"a3"`
		Num  choros.Numeric           `json:"num"`
		Reg  choros.RegionCode        `json:"reg"`
		CC   choros.CallingCode       `json:"cc"`
		Cur  choros.CurrencyCode      `json:"cur"`
		Lng  choros.LanguageCode      `json:"lng"`
		Scr  choros.ScriptCode        `json:"scr"`
		Opt  *choros.Alpha2           `json:"opt"`
		ByCC map[choros.Alpha2]string `json:"by_cc"`
	}

	in := `{"a2":"br","a3":"bra","num":"076","reg":"005","cc":"+55","cur":"brl","lng":"PT","scr":"latn","opt":null,"by_cc":{"us":"United States"}}`
	var p payload
	if err := jsonv2.Unmarshal([]byte(in), &p); err != nil {
		t.Fatalf("json/v2 unmarshal error: %v", err)
	}
	if p.A2 != "BR" || p.A3 != "BRA" || p.Num != "076" || p.Reg != "005" || p.CC != "55" || p.Cur != "BRL" || p.Lng != "pt" || p.Scr != "Latn" {
		t.Fatalf("unexpected normalized values: %+v", p)
	}
	if p.Opt != nil {
		t.Fatalf("expected nil Opt pointer, got %v", *p.Opt)
	}
	if p.ByCC["US"] != "United States" {
		t.Fatalf("unexpected map key normalization: %+v", p.ByCC)
	}

	out, err := jsonv2.Marshal(p)
	if err != nil {
		t.Fatalf("json/v2 marshal error: %v", err)
	}
	var roundTrip payload
	if err := jsonv2.Unmarshal(out, &roundTrip); err != nil {
		t.Fatalf("json/v2 round-trip unmarshal error: %v (raw=%s)", err, out)
	}
	if roundTrip.A2 != "BR" || roundTrip.Scr != "Latn" || roundTrip.ByCC["US"] != "United States" {
		t.Fatalf("unexpected round-trip payload: %+v", roundTrip)
	}

	invalidPayloads := []string{
		`{"a2":"XX"}`,
		`{"a2":null}`,
		`{"a2":123}`,
		`{"a2":["BR"]}`,
		`{"a2":{"code":"BR"}}`,
		`{"a3":"ZZZ"}`,
		`{"num":"76"}`,
		`{"reg":"999"}`,
		`{"cc":"999999"}`,
		`{"cur":"US"}`,
		`{"lng":"english"}`,
		`{"scr":"Latin"}`,
	}
	for _, raw := range invalidPayloads {
		var bad payload
		if err := jsonv2.Unmarshal([]byte(raw), &bad); err == nil {
			t.Errorf("expected json/v2 error for invalid JSON %s, got nil", raw)
		}
	}
}

func FuzzUnmarshalJSONv2(f *testing.F) {
	for _, seed := range []string{
		`"BR"`, `"br"`, `"BRA"`, `"076"`, `"005"`, `"+55"`, `"BRL"`, `"pt"`, `"Latn"`,
		`"XX"`, `"76"`, `""`, `123`, `null`, `[]`, `{}`, `"🇧🇷"`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		b := []byte(raw)
		var a2 choros.Alpha2
		if err := jsonv2.Unmarshal(b, &a2); err == nil && !a2.IsValid() {
			t.Fatalf("unmarshaled invalid Alpha2: %q", a2)
		}
		var a3 choros.Alpha3
		if err := jsonv2.Unmarshal(b, &a3); err == nil && !a3.IsValid() {
			t.Fatalf("unmarshaled invalid Alpha3: %q", a3)
		}
		var num choros.Numeric
		if err := jsonv2.Unmarshal(b, &num); err == nil && !num.IsValid() {
			t.Fatalf("unmarshaled invalid Numeric: %q", num)
		}
		var reg choros.RegionCode
		if err := jsonv2.Unmarshal(b, &reg); err == nil && !reg.IsValid() {
			t.Fatalf("unmarshaled invalid RegionCode: %q", reg)
		}
		var cc choros.CallingCode
		if err := jsonv2.Unmarshal(b, &cc); err == nil && !cc.IsValid() {
			t.Fatalf("unmarshaled invalid CallingCode: %q", cc)
		}
		var cur choros.CurrencyCode
		if err := jsonv2.Unmarshal(b, &cur); err == nil && !cur.IsValidFormat() {
			t.Fatalf("unmarshaled invalid CurrencyCode: %q", cur)
		}
		var lng choros.LanguageCode
		if err := jsonv2.Unmarshal(b, &lng); err == nil && !lng.IsValidFormat() {
			t.Fatalf("unmarshaled invalid LanguageCode: %q", lng)
		}
		var scr choros.ScriptCode
		if err := jsonv2.Unmarshal(b, &scr); err == nil && !scr.IsValidFormat() {
			t.Fatalf("unmarshaled invalid ScriptCode: %q", scr)
		}
	})
}
