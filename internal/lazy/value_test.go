package lazy

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestConcurrentGet(t *testing.T) {
	var builds atomic.Int32
	cache := Value[int]{Build: func() int { return int(builds.Add(1)) }}
	if builds.Load() != 0 {
		t.Fatal("built before first Get")
	}
	var wg sync.WaitGroup
	for range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if got := cache.Get(); got != 1 {
				t.Errorf("got build %d", got)
			}
		}()
	}
	wg.Wait()
	if builds.Load() != 1 {
		t.Fatal("unexpected build count")
	}
}
