package codec_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/tabularium-orbis/choros/internal/codec"
)

func TestMarshalAndUnmarshalString(t *testing.T) {
	b, err := codec.MarshalString("BR")
	if err != nil || string(b) != `"BR"` {
		t.Fatalf("MarshalString = %q, err=%v", b, err)
	}
	s, err := codec.UnmarshalString(b)
	if err != nil || s != "BR" {
		t.Fatalf("UnmarshalString = %q, err=%v", s, err)
	}
	for _, raw := range []string{`123`, `{}`, `[]`, `true`, `invalid`} {
		if _, err := codec.UnmarshalString([]byte(raw)); err == nil {
			t.Errorf("expected error for %s", raw)
		}
	}
}

func TestScanString(t *testing.T) {
	var got string
	errBoom := errors.New("boom")
	unmarshal := func(b []byte) error {
		if string(b) == "bad" {
			return errBoom
		}
		got = string(b)
		return nil
	}

	if err := codec.ScanString("BR", "test.Type", unmarshal); err != nil || got != "BR" {
		t.Fatalf("ScanString(string) = %q, err=%v", got, err)
	}
	if err := codec.ScanString([]byte("US"), "test.Type", unmarshal); err != nil || got != "US" {
		t.Fatalf("ScanString([]byte) = %q, err=%v", got, err)
	}
	if err := codec.ScanString("bad", "test.Type", unmarshal); !errors.Is(err, errBoom) {
		t.Fatalf("ScanString(bad) err = %v, want errBoom", err)
	}
	if err := codec.ScanString(nil, "test.Type", unmarshal); err == nil || !strings.Contains(err.Error(), "NULL") {
		t.Fatalf("ScanString(nil) err = %v", err)
	}
	if err := codec.ScanString(42, "test.Type", unmarshal); err == nil || !strings.Contains(err.Error(), "int") {
		t.Fatalf("ScanString(int) err = %v", err)
	}
}
