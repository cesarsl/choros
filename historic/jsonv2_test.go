//go:build go1.27

package historic_test

import (
	"encoding"
	jsonv2 "encoding/json/v2"
	"testing"

	"github.com/tabularium-orbis/choros/historic"
)

func TestHistoricJSONv2(t *testing.T) {
	var (
		_ encoding.TextAppender  = historic.Code("")
		_ jsonv2.MarshalerTo     = historic.Code("")
		_ jsonv2.UnmarshalerFrom = (*historic.Code)(nil)
	)

	var c historic.Code
	if err := jsonv2.Unmarshal([]byte(`"suhh"`), &c); err != nil || c != "SUHH" {
		t.Fatalf("json/v2 unmarshal = %q, err=%v", c, err)
	}
	out, err := jsonv2.Marshal(c)
	if err != nil || string(out) != `"SUHH"` {
		t.Fatalf("json/v2 marshal = %s, err=%v", out, err)
	}
	for _, raw := range []string{`"XXXX"`, `null`, `123`, `{}`} {
		var bad historic.Code
		if err := jsonv2.Unmarshal([]byte(raw), &bad); err == nil {
			t.Errorf("expected error for %s", raw)
		}
	}
}
