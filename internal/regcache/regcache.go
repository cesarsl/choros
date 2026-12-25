// Package regcache provides a concurrency-safe cache for compiled regular expressions.
package regcache

import (
	"regexp"
	"sync"
)

type cacheKey[K comparable] struct {
	key    K
	prefix bool
}

// Cache compiles and stores regular expressions keyed by K and match mode.
type Cache[K comparable] struct {
	m sync.Map
}

// MatchFull compiles "^(?:"+pattern+")$" once per key and reports whether s matches.
func (c *Cache[K]) MatchFull(key K, pattern, s string) bool {
	re, ok := c.get(cacheKey[K]{key: key}, "^(?:"+pattern+")$")
	return ok && re.MatchString(s)
}

// MatchPrefix compiles "^(?:"+pattern+")" once per key and reports whether s matches.
func (c *Cache[K]) MatchPrefix(key K, pattern, s string) bool {
	re, ok := c.CompilePrefix(key, pattern)
	return ok && re.MatchString(s)
}

// CompilePrefix compiles a start-anchored expression once per key and pattern.
func (c *Cache[K]) CompilePrefix(key K, pattern string) (*regexp.Regexp, bool) {
	return c.get(cacheKey[K]{key: key, prefix: true}, "^(?:"+pattern+")")
}

// CompileFull compiles a fully anchored expression once per key and pattern.
func (c *Cache[K]) CompileFull(key K, pattern string) (*regexp.Regexp, bool) {
	return c.get(cacheKey[K]{key: key}, "^(?:"+pattern+")$")
}

func (c *Cache[K]) get(key cacheKey[K], expr string) (*regexp.Regexp, bool) {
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
