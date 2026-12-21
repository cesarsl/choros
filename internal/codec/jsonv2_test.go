//go:build go1.27

package codec_test

import (
	"bytes"
	"encoding/json/jsontext"
	"testing"

	"github.com/tabularium-orbis/choros/internal/codec"
)

func TestJSONv2StringCodec(t *testing.T) {
	var buf bytes.Buffer
	enc := jsontext.NewEncoder(&buf)
	if err := codec.MarshalStringTo(enc, "BR"); err != nil {
		t.Fatalf("MarshalStringTo: %v", err)
	}
	if got := bytes.TrimSpace(buf.Bytes()); string(got) != `"BR"` {
		t.Fatalf("encoded = %q, want \"BR\"", got)
	}

	dec := jsontext.NewDecoder(bytes.NewReader(buf.Bytes()))
	s, err := codec.UnmarshalStringFrom(dec)
	if err != nil || s != "BR" {
		t.Fatalf("UnmarshalStringFrom = %q, err=%v", s, err)
	}

	for _, raw := range []string{`123`, `null`, `true`, `["a"]`, `{"k":"v"}`} {
		d := jsontext.NewDecoder(bytes.NewBufferString(raw))
		if _, err := codec.UnmarshalStringFrom(d); err == nil {
			t.Errorf("expected error for non-string JSON %s", raw)
		}
	}
	if _, err := codec.UnmarshalStringFrom(jsontext.NewDecoder(bytes.NewBufferString(`{`))); err == nil {
		t.Fatal("expected error for truncated JSON")
	}
}
