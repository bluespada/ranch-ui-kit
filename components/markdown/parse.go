// This file is the parser: the goldmark configuration the renderer
// parses with. Parsing is single-shot per render. No cache is keyed by
// ever-growing prefixes, which churned on every delta and pinned every
// prefix string.
package markdown

import (
	"regexp"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gtext "github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// codeCacheMaxBytes caps the total retained size of highlighted
// fences. A fence entry costs roughly its plain text plus a span
// header per run, so the budget counts both; the entry count alone
// does not bound memory (one fence can hold thousands of lines).
// codeCacheMaxEntries is a secondary guard against many tiny fences.
const (
	codeCacheMaxBytes   = 4 << 20
	codeCacheMaxEntries = 256
)

// lexerCacheMax caps how many language lexers stay resident. The cap
// is generous relative to a normal transcript, and an eviction only
// costs one rediscovery.
const lexerCacheMax = 64

// neverMatch matches nothing. It stands in for the pattern that would find
// a bare host, so a host without a scheme is left as the plain words the
// writer typed.
var neverMatch = regexp.MustCompile("^$")

// buildParser wires goldmark with the GFM extensions this package
// supports: tables, task lists, and autolinks. Strikethrough comes
// from this package instead, because the strict double-tilde policy
// needs to know how many tildes matched, which goldmark's own
// strikethrough extension discards after parsing.
func (r *Renderer) buildParser() {
	r.parseMD = goldmark.New(
		goldmark.WithExtensions(
			extension.Table,
			extension.TaskList,
			// A bare host carries no scheme, so linking it would mean
			// guessing one. This renderer only links an address that
			// already names its scheme, and a bare host is left as the
			// words the writer typed.
			extension.NewLinkify(
				extension.WithLinkifyAllowedProtocols([]string{"http:", "https:"}),
				extension.WithLinkifyWWWRegexp(neverMatch),
			),
		),
		goldmark.WithParserOptions(
			parser.WithInlineParsers(
				util.Prioritized(newStrikeParser(), 500),
				util.Prioritized(newMathParser(), 501),
			),
		),
	)
}

// parse parses transformed text once and reports the document with
// the exact bytes it was parsed from, so the emitter slices inline
// text back out without a lookup. Theme and width changes never
// reach this function.
func (r *Renderer) parse(text string) (*ast.Document, []byte) {
	src := []byte(text)
	node := r.parseMD.Parser().Parse(gtext.NewReader(src))
	doc, _ := node.(*ast.Document)
	if doc == nil {
		doc = ast.NewDocument()
	}
	demoteSingleTildeStrikes(doc)
	mergeAdjacentText(doc)
	return doc, src
}
