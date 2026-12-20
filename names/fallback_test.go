package names

import (
	"fmt"
	"slices"
	"testing"
)

func TestBoundedFallbackChains(t *testing.T) {
	for _, tag := range supportedLocales {
		if got, want := fallbackChain(tag), buildFallbackChain(tag); !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", tag, got, want)
		}
	}
	for i := range 1000 {
		tag := fmt.Sprintf("zh_TW_x_%d", i)
		if !slices.Contains(fallbackChain(tag), "zh-Hant") {
			t.Fatalf("missing script fallback for %s", tag)
		}
	}
	if got := len(supportedChains.Get()); got != len(supportedLocales) {
		t.Fatalf("cached %d chains, want %d", got, len(supportedLocales))
	}
}
