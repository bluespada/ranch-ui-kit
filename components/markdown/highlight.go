// This file is syntax highlighting: which lexer a fence language resolves to, the cache key
// a highlighted body is stored under, and the style group a token type maps to.
package markdown

import (
	"encoding/binary"
	"hash/fnv"
	"strconv"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// highlight tokenizes a code body for one explicitly named language.
// It reports ok=false for a bare or unknown language, which makes
// the caller fall back to a verbatim render. Content is never
// sniffed, so auto-detection cannot surprise the user.
// lexerFor resolves one language name to a coalescing lexer through the one cached resolver.
//
// Discovery is per-language, never per frame, and a name with no lexer is reported as absent rather than sniffed
// from content, which keeps an unknown language on the verbatim path. The cache itself lives in the lexer package
// so a fence's language name and a transcript row's file name resolve through the same implementation.
func (r *Renderer) lexerFor(lang string) chroma.Lexer {
	return r.lexers.Resolve(lang, lexers.Get)
}

// highlight tokenizes a code body for one explicitly named language. It reports
// ok=false for a bare or unknown language, which makes the caller fall back to a
// verbatim render. Content is never sniffed, so auto-detection cannot surprise
// the user.
//
// A body that is still streaming is the one expensive case: every delta carries
// the whole fence, so tokenizing it whole on each delta re-runs chroma over the
// lines already highlighted and costs time quadratic in the block length. The
// fenceMemo avoids that by highlighting only the lines a delta appended and
// reusing the rest. The moment the fence closes it is tokenized whole once and
// cached, so a finished block renders exactly as a one-shot render of the same
// source would.
func (e *emitter) highlight(lang string, body []string, closed bool) ([]styledLine, bool) {
	if lang == "" {
		return nil, false
	}
	lexer := e.lexers(lang)
	if lexer == nil {
		return nil, false
	}
	key := fenceKey(lang, body)
	if cached, ok := e.codes[key]; ok {
		if cached == nil {
			return nil, false
		}
		return cached, true
	}
	if !closed {
		if out, ok := e.open.append(lexer, e.resolved, lang, body); ok {
			return out, true
		}
	}
	out := tokenize(lexer, e.resolved, body)
	if out == nil {
		return nil, false
	}
	if closed {
		e.open.reset()
		if len(e.codes) >= codeCacheMax {
			clear(e.codes)
		}
		e.codes[key] = out
		return out, true
	}
	e.open.store(lang, body, out)
	return out, true
}

// fenceLookback is how many trailing lines of an open fence are re-tokenized on
// every delta.
//
// Chroma exposes no resumable lexer state, so a line's color can depend on a line
// above it: the body of a block comment or a multi-line string colors differently
// when tokenized on its own than when the lexer saw its opener. Re-tokenizing a
// bounded window of the tail keeps such a construct correct while it opened within
// the window, and the lines above the window are reused untouched. The cost per
// delta is the window plus the lines the delta added, so it stays bounded instead
// of growing with the block. A construct that opened further back than the window
// colors provisionally and settles when the fence closes, which re-tokenizes the
// whole body.
const fenceLookback = 32

// fenceMemo memoizes the highlighted output of the fence currently streaming, so
// a delta only pays for the lines it added. It holds at most one block, because
// only the trailing fence can still be open.
//
// Only complete lines are memoized: the last line of a body may still be growing,
// so it is re-tokenized on every delta. That keeps the cost per delta to the lines
// that actually changed while still coloring a line that a fragment extended.
type fenceMemo struct {
	lang   string
	stable []string
	out    []styledLine
}

// append highlights the lines body adds to the memoized fence and reports the
// joined output. It reports false when the memo does not describe a prefix of
// body, which is what a restarted fence, a changed language, or a rewritten body
// looks like; the caller then tokenizes the block whole.
func (o *fenceMemo) append(lexer chroma.Lexer, resolved resolvedStyles, lang string, body []string) ([]styledLine, bool) {
	if o.lang != lang || len(body) < len(o.stable) {
		return nil, false
	}
	keep := len(o.stable) - fenceLookback
	if keep < 0 {
		keep = 0
	}
	// Only the reused prefix has to match. The window below it is re-tokenized, so
	// a change inside the window is picked up rather than invalidating the memo.
	for i := 0; i < keep; i++ {
		if body[i] != o.stable[i] {
			return nil, false
		}
	}
	rest := tokenize(lexer, resolved, body[keep:])
	if rest == nil {
		return nil, false
	}
	out := make([]styledLine, 0, len(body))
	out = append(out, o.out[:keep]...)
	out = append(out, rest...)
	o.store(lang, body, out)
	return out, true
}

// store records a fence's highlighted lines, keeping the last line out of the
// memo because a later delta may extend it.
func (o *fenceMemo) store(lang string, body []string, out []styledLine) {
	if len(body) == 0 {
		o.reset()
		return
	}
	o.lang = lang
	o.stable = body[:len(body)-1]
	o.out = out[:len(body)-1]
}

// reset forgets the memoized fence, which a closed fence or a repaint does.
func (o *fenceMemo) reset() {
	o.lang = ""
	o.stable = nil
	o.out = nil
}

// tokenize runs one lexer over a body and renders each line with the syntax
// colors. It reports nil when the lexer fails, which leaves the caller on the
// verbatim path.
func tokenize(lexer chroma.Lexer, resolved resolvedStyles, body []string) []styledLine {
	if len(body) == 0 {
		return []styledLine{}
	}
	iterator, err := lexer.Tokenise(nil, strings.Join(body, "\n"))
	if err != nil {
		return nil
	}
	var out []styledLine
	var line lineBuilder
	flush := func() {
		out = append(out, line.line())
		line = lineBuilder{}
	}
	for _, tok := range iterator.Tokens() {
		style := resolved.syntax[SyntaxGroup(tok.Type.String())]
		parts := strings.Split(tok.Value, "\n")
		for i, part := range parts {
			if i > 0 {
				flush()
			}
			if part != "" {
				line.write(style, part)
			}
		}
	}
	flush()
	for len(out) < len(body) {
		out = append(out, styledLine{})
	}
	if len(out) > len(body) {
		out = out[:len(body)]
	}
	return out
}

// fenceKey identifies a fenced block by its language and body. A
// transcript repeats the same example often enough that this cache
// pays for itself, and it is dropped whenever the theme changes, so
// the key never needs to carry the colors. The body is hashed, not
// joined: the old Join paid O(body) allocation on every delta just to
// build the key, even on a memo hit.
func fenceKey(lang string, body []string) string {
	h := fnv.New64a()
	h.Write([]byte(lang))
	h.Write([]byte{0})
	var lb [8]byte
	binary.LittleEndian.PutUint64(lb[:], uint64(len(body)))
	h.Write(lb[:])
	for _, ln := range body {
		h.Write([]byte(ln))
		h.Write([]byte{0})
	}
	var hb [8]byte
	binary.LittleEndian.PutUint64(hb[:], h.Sum64())
	return lang + "\x00" + strconv.Itoa(len(body)) + "\x00" + string(hb[:])
}

// SyntaxGroup names the syntax group a chroma token type belongs to.
// It is exported because the tool previews paint code through their own
// rows and must agree with fenced blocks on which group a token takes,
// or one file would read in two different color schemes. An unmapped
// group falls back to the code block color so no raw escape reaches the
// screen.
func SyntaxGroup(tokenType string) string {
	switch {
	case strings.HasPrefix(tokenType, "Comment"):
		return "comment"
	case strings.HasPrefix(tokenType, "KeywordType"):
		return "type"
	case strings.HasPrefix(tokenType, "Keyword"):
		return "keyword"
	case strings.HasPrefix(tokenType, "NameFunction"), strings.HasPrefix(tokenType, "NameClass"):
		return "function"
	case strings.HasPrefix(tokenType, "NameVariable"), strings.HasPrefix(tokenType, "NameBuiltin"):
		return "variable"
	case strings.HasPrefix(tokenType, "LiteralString"), strings.HasPrefix(tokenType, "String"):
		return "string"
	case strings.HasPrefix(tokenType, "LiteralNumber"), strings.HasPrefix(tokenType, "Number"):
		return "number"
	case strings.HasPrefix(tokenType, "NameTag"), strings.HasPrefix(tokenType, "NameAttribute"),
		strings.HasPrefix(tokenType, "NameDecorator"), strings.HasPrefix(tokenType, "NameProperty"),
		strings.HasPrefix(tokenType, "NameConstant"), strings.HasPrefix(tokenType, "NameNamespace"),
		strings.HasPrefix(tokenType, "NameOther"):
		return "type"
	case strings.HasPrefix(tokenType, "NameOperator"), strings.HasPrefix(tokenType, "Operator"):
		return "operator"
	case strings.HasPrefix(tokenType, "Punctuation"):
		return "punctuation"
	}
	return "code"
}
