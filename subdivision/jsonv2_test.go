//go:build go1.27

package subdivision_test

import (
	"encoding"
	jsonv2 "encoding/json/v2"
	"testing"

	"github.com/tabularium-orbis/choros/subdivision"
)

func TestSubdivisionJSONv2(t *testing.T) {
	var (
		_ encoding.TextAppender  = subdivision.Code("")
		_ jsonv2.MarshalerTo     = subdivision.Code("")
		_ jsonv2.UnmarshalerFrom = (*subdivision.Code)(nil)
	)

	var c subdivision.Code
	if err := jsonv2.Unmarshal([]byte(`"br-sp"`), &c); err != nil || c != "BR-SP" {
		t.Fatalf("json/v2 unmarshal = %q, err=%v", c, err)
	}
	out, err := jsonv2.Marshal(c)
	if err != nil || string(out) != `"BR-SP"` {
		t.Fatalf("json/v2 marshal = %s, err=%v", out, err)
	}
	for _, raw := range []string{`"XX-99"`, `null`, `123`, `[]`} {
		var bad subdivision.Code
		if err := jsonv2.Unmarshal([]byte(raw), &bad); err == nil {
			t.Errorf("expected error for %s", raw)
		}
	}
}
