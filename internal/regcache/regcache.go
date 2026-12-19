// Package regcache provides a concurrency-safe cache for compiled regular expressions.
package regcache

import (
	"regexp"
	"sync"
)

// Cache compiles and stores regular expressions keyed by K.
type Cache[K comparable] struct {
	m sync.Map
}

// MatchFull compiles "^(?:"+pattern+")$" once per key and reports whether s matches.
func (c *Cache[K]) MatchFull(key K, pattern, s string) bool {
	re, ok := c.get(key, "^(?:"+pattern+")$")
	return ok && re.MatchString(s)
}

// MatchPrefix compiles "^(?:"+pattern+")" once per key and reports whether s matches.
func (c *Cache[K]) MatchPrefix(key K, pattern, s string) bool {
	re, ok := c.get(key, "^(?:"+pattern+")")
	return ok && re.MatchString(s)
}

func (c *Cache[K]) get(key K, expr string) (*regexp.Regexp, bool) {
	if cached, ok := c.m.Load(key); ok {
		return cached.(*regexp.Regexp), true
	}
	compiled, err := regexp.Compile(expr)
	if err != nil {
		return nil, false
	}
	actual, _ := c.m.LoadOrStore(key, compiled)
	return actual.(*regexp.Regexp), true
}
