// Package lazy provides statically initialized caches for catalog indexes.
package lazy

import "sync"

// Value defers Build until the first Get. A package-level Value with a
// function literal initializer needs no init call, so the linker can omit
// unused indexes and their input tables. Do not copy a Value after first use.
type Value[T any] struct {
	Build func() T
	once  sync.Once
	value T
}

func (v *Value[T]) Get() T {
	v.once.Do(func() { v.value = v.Build() })
	return v.value
}
