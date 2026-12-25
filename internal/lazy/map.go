// Package lazy provides statically initialized caches for catalog indexes.
package lazy

import "sync"

// Map stores values built on demand for comparable keys. Builders may run
// concurrently for a cold key; all callers receive the single stored value.
type Map[K comparable, V any] struct{ values sync.Map }

func (m *Map[K, V]) Get(key K, build func() V) V {
	if value, ok := m.values.Load(key); ok {
		v, _ := value.(V)
		return v
	}
	value := build()
	actual, _ := m.values.LoadOrStore(key, value)
	v, _ := actual.(V)
	return v
}
