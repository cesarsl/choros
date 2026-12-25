package regcache_test

import (
	"testing"

	"github.com/tabularium-orbis/choros/internal/regcache"
)

func TestCache(t *testing.T) {
	var c regcache.Cache[string]
	if !c.MatchFull("digits", `\d{3}`, "123") || c.MatchFull("digits", `\d{3}`, "1234") {
		t.Fatal("unexpected MatchFull result")
	}
	if !c.MatchPrefix("lead", `809|829`, "8095550100") || c.MatchPrefix("lead", `809|829`, "2125550100") {
		t.Fatal("unexpected MatchPrefix result")
	}
	// Same key in MatchFull and MatchPrefix must not collide.
	if !c.MatchPrefix("digits", `\d{3}`, "1234") || c.MatchFull("digits", `\d{3}`, "1234") {
		t.Fatal("MatchFull and MatchPrefix collided on shared key")
	}
	if c.MatchFull("bad", `[`, "x") {
		t.Fatal("expected invalid pattern to return false")
	}
}

func TestCompilePrefix(t *testing.T) {
	var c regcache.Cache[string]
	re, ok := c.CompilePrefix("country", `0[1-9]`)
	if !ok || !re.MatchString("0123") || re.MatchString("x0123") {
		t.Fatal("CompilePrefix returned an invalid expression")
	}
	if _, ok := c.CompilePrefix("bad", `[`); ok {
		t.Fatal("invalid expression compiled")
	}
}
