package names

import (
	"github.com/tabularium-orbis/choros/internal/namedata"
	tbl "github.com/tabularium-orbis/choros/internal/table"
)

type table[K ~string, V any] = tbl.Table[K, V]
type localeTable[K ~string, V any] = tbl.LocaleTable[K, V]
type countryName = namedata.CountryName
type altNames = namedata.AltNames

type keyMap[V any] map[string]V

func (m keyMap[V]) get(key string) (V, bool) { v, ok := m[key]; return v, ok }
func (m keyMap[V]) Get(key string) (V, bool) { return m.get(key) }

type localeMap[V any] map[string]keyMap[V]

func (m localeMap[V]) Get(loc, key string) (V, bool) { return m[loc].get(key) }

type keyGetter[V any] interface{ Get(key string) (V, bool) }
type localeGetter[V any] interface {
	Get(loc, key string) (V, bool)
}
