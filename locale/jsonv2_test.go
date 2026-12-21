//go:build go1.27

package locale_test

import (
	"encoding"
	jsonv2 "encoding/json/v2"
	"testing"

	"github.com/tabularium-orbis/choros/locale"
)

func TestTagJSONv2(t *testing.T) {
	var (
		_ encoding.TextAppender  = locale.Tag{}
		_ jsonv2.MarshalerTo     = locale.Tag{}
		_ jsonv2.UnmarshalerFrom = (*locale.Tag)(nil)
	)

	var tag locale.Tag
	if err := jsonv2.Unmarshal([]byte(`"pt_latn_br"`), &tag); err != nil || tag.String() != "pt-Latn-BR" {
		t.Fatalf("json/v2 unmarshal = %q, err=%v", tag.String(), err)
	}
	out, err := jsonv2.Marshal(tag)
	if err != nil || string(out) != `"pt-Latn-BR"` {
		t.Fatalf("json/v2 marshal = %s, err=%v", out, err)
	}
	for _, raw := range []string{`"en-XX"`, `""`, `null`, `123`, `[]`} {
		var bad locale.Tag
		if err := jsonv2.Unmarshal([]byte(raw), &bad); err == nil {
			t.Errorf("expected error for %s", raw)
		}
	}
}
