// Package table provides allocation-free lookups in statically initialized sorted rows.
package table

// Row is one key/value entry in a sorted table.
type Row[K ~string, V any] struct {
	Key   K
	Value V
}

// Table is a sequence of rows sorted by Key, with no duplicate keys.
type Table[K ~string, V any] []Row[K, V]

// Get returns the value for key, if present.
func (t Table[K, V]) Get(key K) (V, bool) {
	lo, hi := 0, len(t)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if t[mid].Key < key {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(t) && t[lo].Key == key {
		return t[lo].Value, true
	}
	var zero V
	return zero, false
}
