//go:build go1.27

package timezone_test

import (
	"encoding"
	jsonv2 "encoding/json/v2"
	"testing"

	"github.com/cesarsl/choros/timezone"
)

func TestTimezoneJSONv2(t *testing.T) {
	var (
		_ encoding.TextAppender  = timezone.ZoneID("")
		_ jsonv2.MarshalerTo     = timezone.ZoneID("")
		_ jsonv2.UnmarshalerFrom = (*timezone.ZoneID)(nil)
	)

	var z timezone.ZoneID
	if err := jsonv2.Unmarshal([]byte(`"America/Sao_Paulo"`), &z); err != nil || z != "America/Sao_Paulo" {
		t.Fatalf("json/v2 unmarshal = %q, err=%v", z, err)
	}
	out, err := jsonv2.Marshal(z)
	if err != nil || string(out) != `"America/Sao_Paulo"` {
		t.Fatalf("json/v2 marshal = %s, err=%v", out, err)
	}
	for _, raw := range []string{`"Mars/Olympus_Mons"`, `null`, `123`, `[]`} {
		var bad timezone.ZoneID
		if err := jsonv2.Unmarshal([]byte(raw), &bad); err == nil {
			t.Errorf("expected error for %s", raw)
		}
	}
}
