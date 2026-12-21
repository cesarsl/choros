//go:build go1.27

package consistency_test

import (
	"encoding/json/v2"
	"testing"
)

func TestIdentifierJSONv2(t *testing.T) {
	checkIdentifiers(t, func(dst identifier, s string) error {
		b, _ := json.Marshal(s)
		return json.Unmarshal(b, dst)
	})
}
