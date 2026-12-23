package names

// Generated catalogs use sorted slices instead of map literals. The compiler lays
// them out as static data, while map literals are rebuilt on the heap at startup.

// row is one catalog entry.
type row[K ~string, V any] struct {
	key   K
	value V
}

// table holds rows sorted by key, without duplicates.
type table[K ~string, V any] []row[K, V]

func (t table[K, V]) get(key K) (V, bool) {
	lo, hi := 0, len(t)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if t[mid].key < key {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(t) && t[lo].key == key {
		return t[lo].value, true
	}
	var zero V
	return zero, false
}

// countryName is a compact Entry. Few countries have a short or variant name, so
// those are stored out of line.
type countryName struct {
	name string
	alt  *altNames
}

type altNames struct {
	short, variant string
}

func (c countryName) entry() Entry {
	e := Entry{Name: c.name}
	if c.alt != nil {
		e.Short, e.Variant = c.alt.short, c.alt.variant
	}
	return e
}

type localeRows[K ~string, V any] struct {
	locale string
	rows   table[K, V]
}

// localeTable holds one table per bundled locale.
type localeTable[K ~string, V any] []localeRows[K, V]

func (t localeTable[K, V]) rows(loc string) table[K, V] {
	for i := range t {
		if t[i].locale == loc {
			return t[i].rows
		}
	}
	return nil
}

func (t localeTable[K, V]) get(loc string, key K) (V, bool) {
	return t.rows(loc).get(key)
}

// keyMap and localeMap give indexes built at run time the same lookups as the
// generated tables.
type keyMap[V any] map[string]V

func (m keyMap[V]) get(key string) (V, bool) {
	v, ok := m[key]
	return v, ok
}

type localeMap[V any] map[string]keyMap[V]

func (m localeMap[V]) get(loc, key string) (V, bool) {
	return m[loc].get(key)
}

type keyGetter[V any] interface {
	get(key string) (V, bool)
}

type localeGetter[V any] interface {
	get(loc, key string) (V, bool)
}
