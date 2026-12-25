package lazy

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestMapGet(t *testing.T) {
	var m Map[string, int]
	var calls atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if got := m.Get("key", func() int { calls.Add(1); return 42 }); got != 42 {
				t.Errorf("Get() = %d, want 42", got)
			}
		}()
	}
	wg.Wait()
	if calls.Load() < 1 {
		t.Fatal("builder was not called")
	}
	if got := m.Get("key", func() int { t.Fatal("builder called for cached key"); return 0 }); got != 42 {
		t.Fatalf("cached Get() = %d", got)
	}
}
