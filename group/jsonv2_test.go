//go:build go1.27

package group_test

import (
	jsonv2 "encoding/json/v2"
	"testing"

	"github.com/tabularium-orbis/choros/group"
)

func TestGroupJSONv2(t *testing.T) {
	var (
		_ jsonv2.MarshalerTo     = group.Code("")
		_ jsonv2.UnmarshalerFrom = (*group.Code)(nil)
	)
	var gc group.Code
	if err := jsonv2.Unmarshal([]byte(`"eu"`), &gc); err != nil || gc != "EU" {
		t.Fatalf("json/v2 unmarshal = %q, err=%v", gc, err)
	}
	out, err := jsonv2.Marshal(gc)
	if err != nil || string(out) != `"EU"` {
		t.Fatalf("json/v2 marshal = %s, err=%v", out, err)
	}
	for _, raw := range []string{`"NOPE"`, `null`, `123`, `[]`} {
		var bad group.Code
		if err := jsonv2.Unmarshal([]byte(raw), &bad); err == nil {
			t.Errorf("expected error for %s", raw)
		}
	}
}
