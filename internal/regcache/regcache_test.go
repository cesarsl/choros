package regcache_test

import (
	"testing"

	"github.com/cesarsl/choros/internal/regcache"
)

func TestCache(t *testing.T) {
	var c regcache.Cache[string]
	if !c.MatchFull("digits", `\d{3}`, "123") || c.MatchFull("digits", `\d{3}`, "1234") {
		t.Fatal("unexpected MatchFull result")
	}
	if !c.MatchPrefix("lead", `809|829`, "8095550100") || c.MatchPrefix("lead", `809|829`, "2125550100") {
		t.Fatal("unexpected MatchPrefix result")
	}
	if c.MatchFull("bad", `[`, "x") {
		t.Fatal("expected invalid pattern to return false")
	}
}
