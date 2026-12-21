// Package lexer resolves a chroma lexer once per key and keeps it.
//
// It resolves the lexer that paints a code fence language or file name. A
// fence names a language and a transcript row names a file, and the two differ only in the lookup they consult,
// so the cache takes the lookup as an argument instead of being written twice with two bounds that drift.
package lexer

import (
	"github.com/alecthomas/chroma/v2"
)

// CacheMax bounds how many lexers stay resident. The bound is generous relative to one transcript, and an
// eviction only costs one rediscovery, so it is a memory ceiling rather than a policy.
const CacheMax = 64

// Lookup finds the lexer a key names, and reports nil when nothing claims it.
//
// It is the only thing a caller supplies: lexers.Get answers for a language name and lexers.Match answers for a
// file path, and both are lookups rather than caches. A nil result is a real answer, so it is cached too: an
// unknown language stays on the verbatim path instead of being rediscovered on every frame.
type Lookup func(key string) chroma.Lexer

// Cache is a bounded map of resolved lexers, keyed by whatever name the caller looks up.
//
// It is plain fields only, owned by the renderer that holds it: no lock and no goroutine, because one owner
// drives every render. A zero Cache is ready to use.
type Cache struct {
	entries map[string]chroma.Lexer
}

// Resolve returns the coalescing lexer for one key, discovering it through lookup the first time it is asked.
//
// The result is coalesced because a lexer that emits one token per character makes a painted line cost more
// escapes than it has colours. Coalescing here rather than at each call site is what makes a language name and a
// file name for the same language return the same cached lexer: both are resolved through this one function.
func (c *Cache) Resolve(key string, lookup Lookup) chroma.Lexer {
	if lexer, ok := c.entries[key]; ok {
		return lexer
	}
	if c.entries == nil {
		c.entries = make(map[string]chroma.Lexer)
	}
	if len(c.entries) >= CacheMax {
		for name := range c.entries {
			delete(c.entries, name)
			break
		}
	}
	var resolved chroma.Lexer
	if base := lookup(key); base != nil {
		resolved = chroma.Coalesce(base)
	}
	c.entries[key] = resolved
	return resolved
}

// Len reports how many entries the cache holds, which is what a bound test asserts against.
func (c *Cache) Len() int { return len(c.entries) }
