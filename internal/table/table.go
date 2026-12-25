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

// LocaleRows associates a locale with its sorted key/value rows.
type LocaleRows[K ~string, V any] struct {
	Locale string
	Rows   Table[K, V]
}

// LocaleTable holds sorted tables for locales.
type LocaleTable[K ~string, V any] []LocaleRows[K, V]

// Rows returns the rows for loc, or nil when loc is absent.
func (t LocaleTable[K, V]) Rows(loc string) Table[K, V] {
	for i := range t {
		if t[i].Locale == loc {
			return t[i].Rows
		}
	}
	return nil
}

// Get returns the value for key in loc, if present.
func (t LocaleTable[K, V]) Get(loc string, key K) (V, bool) {
	return t.Rows(loc).Get(key)
}
