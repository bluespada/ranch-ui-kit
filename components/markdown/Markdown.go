// Package markdown renders agent output to styled terminal lines.
//
// The pipeline is fixed: normalize delimiters, parse, render lines,
// wrap to width, then apply links. The implementation uses goldmark,
// chroma, and ranch's own text primitives. Strikethrough is strict: only ~~text~~ strikes,
// single ~text~ stays literal so model output like ~**10%** never
// strikes.
package markdown

import (
	"fmt"
	"strings"

	"github.com/bluespada/ranch"
	"github.com/yuin/goldmark"

	"github.com/bluespada/ranch-ui-kit/components/markdown/lexer"
)

// MermaidMode selects how mermaid fences render. The default is
// streaming so a fence shows its framed box from the first chunk.
type MermaidMode string

// The three accepted mermaid modes. Any other value is a
// construction error naming the value, never a silent fallback.
const (
	MermaidOff       MermaidMode = "off"
	MermaidFinal     MermaidMode = "final"
	MermaidStreaming MermaidMode = "streaming"
)

// CodeBlock is one fenced or indented code block inside a rendered
// frame: the fence info string, the body exactly as written, and the
// rendered line range that carries it. Selection copies the body, so a
// wrapped or padded rendering never reaches the clipboard.
type CodeBlock struct {
	Info string
	Body string
	From int
	To   int
}

// Output is one render's result: the styled lines the operator sees,
// their plain text, and the code blocks behind them. Plain text is
// cached here because selection reads it on every drag, and stripping
// ANSI per frame would repeat work the renderer already did.
type Output struct {
	Lines  []string
	Plain  []string
	Blocks []CodeBlock
	// Spans holds the same lines as structured ranch spans, so a component
	// draws structured styles directly instead of parsing ANSI. Lines stays
	// as the parity projection for callers and tests that read the styled
	// string form.
	Spans [][]ranch.Span
	// Bound is the number of leading lines that lie before the frozen boundary, or
	// 0 when the render has no boundary to mark. It tells the frozen head how much
	// of the output is stable.
	Bound int
	// Stable is how many leading lines the next render at the same width reproduces
	// exactly, which is the frozen head's own line count. A caller decorating these
	// lines may reuse what it already built for them instead of decorating again, and
	// the claim is the same one this renderer already relies on to keep the head:
	// those lines are not re-parsed, so they cannot change.
	Stable int

	// Continued reports that this render extended the accumulated source instead of
	// restarting it. Stable promises the head of the *next* render, so a caller may only
	// act on the previous promise when this render carried the same document forward: a
	// reset makes every earlier promise void.
	Continued bool

	// Static marks the lines that are fixed structure rather than flowing text,
	// one flag per line: tables and mermaid diagrams. A stream effect leaves
	// these lines alone.
	Static []bool
	// Decor reports, per line, how many leading cells are decoration (list
	// markers, quote bars) instead of text. A stream effect leaves them alone.
	Decor []int
}

// appendOutput appends a tail frame onto out in place, shifting the
// tail's code block ranges onto the joined line numbering. The frozen head
// stays where it is and only the tail is re-rendered, so a delta never
// copies the stable prefix.
func appendOutput(out *Output, tail Output) {
	shift := len(out.Lines)
	for len(out.Static) < shift {
		out.Static = append(out.Static, false)
	}
	for len(out.Decor) < shift {
		out.Decor = append(out.Decor, 0)
	}
	out.Lines = append(out.Lines, tail.Lines...)
	out.Plain = append(out.Plain, tail.Plain...)
	out.Spans = append(out.Spans, tail.Spans...)
	out.Static = append(out.Static, tail.Static...)
	out.Decor = append(out.Decor, tail.Decor...)
	for _, b := range tail.Blocks {
		b.From += shift
		b.To += shift
		out.Blocks = append(out.Blocks, b)
	}
}

// truncateOutput drops everything at and after line n, keeping the
// code blocks that still lie entirely inside the kept prefix. A block
// straddling the cut is not stable yet, so the next render rebuilds it.
func truncateOutput(out *Output, n int) {
	if n < 0 {
		n = 0
	}
	if n > len(out.Lines) {
		n = len(out.Lines)
	}
	out.Lines = out.Lines[:n]
	out.Spans = out.Spans[:min(len(out.Spans), n)]
	if len(out.Plain) > n {
		out.Plain = out.Plain[:n]
	}
	if len(out.Static) > n {
		out.Static = out.Static[:n]
	}
	if len(out.Decor) > n {
		out.Decor = out.Decor[:n]
	}
	kept := out.Blocks[:0]
	for _, b := range out.Blocks {
		if b.To <= n {
			kept = append(kept, b)
		}
	}
	out.Blocks = kept
}

// Renderer renders markdown text into styled lines. It is
// loop-owned: one goroutine drives Push and Render, with no locks
// and no background work. It keeps one accumulated source, one
// reusable output buffer whose frozen head is truncated and
// re-extended per delta, and one checkpoint that says where the
// stable prefix ends.
type Renderer struct {
	style     StyleBag
	resolved  resolvedStyles
	width     int
	mermaid   MermaidMode
	osc8      bool
	lexers    lexer.Cache
	codeCache map[string][]styledLine
	// codeCacheBytes is the total retained size of codeCache entries,
	// counted in styledLine words (plain bytes + span headers + text).
	// The entry cap alone does not bound memory: one fence can hold
	// thousands of lines.
	codeCacheBytes int
	// fenceMemo memoizes the fence currently streaming so a delta highlights only
	// the lines it added. It is renderer state, not per-emitter, because a
	// streamed fence spans many renders.
	fenceMemo fenceMemo
	// norm is the streaming LaTeX delimiter normalizer. rawIn is the
	// raw source it has consumed and normed is the normalized form it
	// produced. The normalizer consumes each chunk as it arrives and keeps
	// the state between chunks, so a delta normalizes only its own bytes
	// instead of the whole document. The normalizer holds back a bounded
	// ambiguous suffix, so normed may lag the raw input by a few bytes
	// until more arrives.
	norm latexNormalizer
	// rawIn and normed accumulate the stream. They are builders because a delta appends a
	// few bytes to an answer that may already be tens of kilobytes: concatenating strings
	// copied the whole document on every delta, which made the cost of a frame grow with the
	// answer. Builder.String is a zero-copy view, and appending never rewrites the bytes a
	// string already returned, so a held view stays the text it was.
	rawIn  strings.Builder
	normed strings.Builder
	// softBreak keeps the author's newline inside a paragraph instead of collapsing it to a
	// space. The default collapses it, so prose flows and a hard-wrapped source line does
	// not become a display line. A caller that needs the source's own line shape, a user
	// message or a plan preview, turns it off.
	softBreak bool
	frozen    frozenState
	// source is the accumulated normalized stream, the buffer every
	// push extends. output is the single reusable frame: the frozen head
	// at the start, the tail appended after, truncated back to the frozen
	// line count on every render.
	source  string
	output  Output
	parseMD goldmark.Markdown
	// renderedSource and renderedWidth describe the frame output
	// currently holds. A render for the same source at the same
	// width is a no-op returning the cached frame, which makes a view
	// cheap and keeps a second View from paying for the tail twice.
	renderedSource string
	renderedWidth  int
	// parseCount counts tail parses, so a test can assert a second
	// view of the same text re-parses nothing.
	parseCount int
	// literalMarkup keeps raw HTML on screen as the author typed it, which is what a prompt needs:
	// an operator writing <div /> is describing markup, and a renderer that swallowed it left a blank
	// row. A reasoning body or an answer leaves it off, so a tag there never reaches the reader.
	literalMarkup bool
	// scratch is the reusable storage one render fills, so a streaming delta
	// reuses the emitter and wrap slices instead of allocating them again. Its
	// contents belong to the render in progress and are copied into output
	// before the next render resets them.
	scratch renderScratch
}

// renderScratch is the per-render reusable storage. Every slice is cleared with
// its capacity kept, like grok's MarkdownBuffers.
type renderScratch struct {
	emitter   emitter
	starts    []int
	wrapped   []styledLine
	preStatic []bool
	preDecor  []int
	static    []bool
	decor     []int
	blocks    []CodeBlock
	outLines  []string
	outPlain  []string
	outSpans  [][]ranch.Span
	// spanArena backs every published line's spans for one render.
	// Published spans are never written again (ranch store contract:
	// a published value is read-only), so the arena is reset only by
	// truncation at the next project, never mutated in place. One
	// allocation serves all lines instead of one per line.
	spanArena []ranch.Span
}

// renderedBlock is one render pass before projection to Output: structured
// lines plus the block metadata the stream pipeline tracks.
type renderedBlock struct {
	lines  []styledLine
	blocks []CodeBlock
	bound  int
	static []bool
	decor  []int
}

// growStrings returns a slice of length n, reusing dst's storage when it has
// room. Stale strings are cleared so a reused scratch slice never pins them.
func growStrings(dst []string, n int) []string {
	if cap(dst) < n {
		return make([]string, n)
	}
	dst = dst[:n]
	clear(dst)
	return dst
}

// growSpans returns a slice of length n, reusing dst's storage when it has
// room. Stale entries are cleared so a reused scratch slice never pins them.
func growSpans(dst [][]ranch.Span, n int) [][]ranch.Span {
	if cap(dst) < n {
		return make([][]ranch.Span, n)
	}
	dst = dst[:n]
	clear(dst)
	return dst
}

// project turns structured lines into the Output contract: the plain text, the
// ranch spans the component draws, the SGR projection tests read, and the block
// metadata.
func (r *Renderer) project(br renderedBlock) Output {
	lines := growStrings(r.scratch.outLines, len(br.lines))
	plain := growStrings(r.scratch.outPlain, len(br.lines))
	spans := growSpans(r.scratch.outSpans, len(br.lines))
	// The frozen head already in r.output owns the arena prefix:
	// truncate only the stale tail's spans, never the head's, or
	// the tail would overwrite published lines. The head was
	// truncated to the boundary by renderCurrent before this call,
	// so its span count is the arena offset to append from.
	arena := r.scratch.spanArena
	start := 0
	for _, l := range r.output.Spans {
		start += len(l)
	}
	if start > len(arena) {
		start = 0
	}
	arena = arena[:start]
	for i, ln := range br.lines {
		lines[i] = ln.ansi()
		plain[i] = ln.plain
		arena, spans[i] = ln.appendRanchSpans(arena)
	}
	r.scratch.spanArena = arena
	r.scratch.outLines = lines
	r.scratch.outPlain = plain
	r.scratch.outSpans = spans
	return Output{
		Lines:  lines,
		Plain:  plain,
		Spans:  spans,
		Blocks: br.blocks,
		Bound:  br.bound,
		Static: br.static,
		Decor:  br.decor,
	}
}

// New builds a renderer with the resolved style bag, mermaid mode,
// and the construction-time OSC8 capability probe.
func New(style StyleBag, mermaid MermaidMode, osc8 bool) (*Renderer, error) {
	if !mermaid.Valid() {
		return nil, fmt.Errorf("markdown: unknown mermaid mode %q", string(mermaid))
	}
	r := &Renderer{
		style:    style,
		resolved: resolve(&style),
		mermaid:  mermaid,
		osc8:     osc8,

		codeCache: map[string][]styledLine{},
		width:     80,
	}
	// The normalizer's zero value is not its start state: atLineStart must be true so a
	// fence marker on the first line of the first chunk is recognized. Reset installs
	// that state, and a fresh renderer must begin where a reset one does.
	r.norm.reset()
	r.buildParser()
	return r, nil
}

// SetSoftBreak chooses how a soft line break inside a paragraph renders. False, the
// default, collapses it to a space, so a hard-wrapped source line flows into one
// paragraph. True keeps the author's newline, which is what a user message or a
// plan preview needs when each source line must stay its own display line. It returns
// the receiver so construction reads as one chain.
func (r *Renderer) SetSoftBreak(keep bool) *Renderer {
	r.softBreak = keep
	r.Invalidate()
	return r
}

// SetLiteralMarkup keeps raw HTML on screen as written instead of folding it to the text between its
// tags. It returns the receiver so construction reads as one chain, and it invalidates the frame
// because the setting decides what an already-parsed body shows.
func (r *Renderer) SetLiteralMarkup(literal bool) *Renderer {
	r.literalMarkup = literal
	r.Invalidate()
	return r
}

// SetTableStyle replaces how tables draw and invalidates the frame,
// because the glyph set and layout decide what an already-parsed table
// shows. A theme carries the same choice through Palette.Table.
func (r *Renderer) SetTableStyle(s TableStyle) *Renderer {
	r.style.table = s
	r.resolved = resolve(&r.style)
	r.Invalidate()
	return r
}

// fenceCost is the retained size of one cached fence in bytes:
// plain text plus span headers and their text.
func fenceCost(lines []styledLine) int {
	n := 0
	for _, ln := range lines {
		n += len(ln.plain)
		for _, sp := range ln.spans {
			n += len(sp.text) + 24
		}
	}
	return n
}

// putCode stores one highlighted fence under byte accounting. A
// fence larger than the whole budget is not stored: keeping it
// would evict everything else for one entry that a re-render of the
// same document would rarely hit again. When the budget would be
// exceeded, the cache clears as a whole rather than evicting
// entries one by one: map iteration order makes fine-grained
// eviction nondeterministic for style, and a transcript that fills
// the budget is not re-rendering the same fences anyway.
func (r *Renderer) putCode(key string, lines []styledLine) {
	cost := fenceCost(lines)
	if cost > codeCacheMaxBytes {
		return
	}
	if old, ok := r.codeCache[key]; ok {
		r.codeCacheBytes -= fenceCost(old)
	}
	if r.codeCacheBytes+cost > codeCacheMaxBytes || len(r.codeCache) >= codeCacheMaxEntries {
		clear(r.codeCache)
		r.codeCacheBytes = 0
	}
	r.codeCache[key] = lines
	r.codeCacheBytes += cost
}

// String names the mode so tests and errors can report it.
func (m MermaidMode) String() string {
	return string(m)
}

// Valid reports whether the mode is one of the three the
// renderer understands. A config resolver calls this before
// construction so a typo fails the run instead of silently
// picking a default.
func (m MermaidMode) Valid() bool {
	switch m {
	case MermaidOff, MermaidFinal, MermaidStreaming:
		return true
	}
	return false
}

func (r *Renderer) View(width int) []string {
	return r.Render(r.Source(), width)
}

// Invalidate drops the frozen prefix and the reusable frame, so the
// next render rebuilds from the accumulated source. A width or theme
// change calls it: both change the output a frozen prefix would have
// produced.
func (r *Renderer) Invalidate() {
	r.frozen = frozenState{}
	r.output = Output{}
	r.renderedSource = ""
	r.renderedWidth = -1
}

// ParseCount reports how many tail parses ran. A second view of the
// same text at the same width parses nothing, so the count pins the
// no-op path.
func (r *Renderer) ParseCount() int { return r.parseCount }

// Source reports the accumulated normalized stream, the text every
// push so far produced. Held-back normalizer bytes are not part of
// it until more input, or Finish, releases them.
func (r *Renderer) Source() string { return r.source }

// Push feeds one raw chunk into the stream without rendering, so a
// replay can batch many chunks and render once at the end. It appends
// now and renders later.
func (r *Renderer) Push(chunk string) {
	if chunk == "" {
		return
	}
	r.rawIn.WriteString(chunk)
	r.normed.WriteString(r.norm.push(chunk))
	// normed holds only the finalized output; the normalizer keeps its ambiguous suffix in
	// pending, which is not part of normed at all. So the accumulated source is normed
	// whole, and it lags the raw input by exactly the held-back bytes.
	r.source = r.normed.String()
}

// PushAndRender feeds one raw chunk and re-renders the tail, the
// path a live stream takes per delta.
func (r *Renderer) PushAndRender(chunk string, width int) Output {
	r.Push(chunk)
	return r.renderCurrent(width)
}

// Finish flushes the normalizer's held-back suffix and re-renders
// the whole stream once, so a finished document shows its complete
// text. A stream that ends on an ambiguous delimiter needs it:
// without the flush the tail would keep showing raw source.
func (r *Renderer) Finish(width int) Output {
	r.normed.WriteString(r.norm.flush())
	r.source = r.normed.String()
	r.frozen = frozenState{}
	r.output = Output{}
	// The flush may leave the source byte-identical to the frame already rendered, when
	// the normalizer held nothing back, so the no-op cache must be dropped too: otherwise
	// renderCurrent returns the frame this call just emptied.
	r.renderedSource = ""
	r.renderedWidth = -1
	return r.renderCurrent(width)
}

// Reset empties the accumulated stream so one renderer can back the
// next live row. Highlight caches survive: the lexer set and the
// closed-fence memo describe languages, not this document.
func (r *Renderer) Reset() {
	r.source = ""
	r.output = Output{}
	r.frozen = frozenState{}
	r.renderedSource = ""
	r.renderedWidth = -1
	r.norm.reset()
	r.rawIn.Reset()
	r.normed.Reset()
}

func (r *Renderer) Render(text string, width int) []string {
	return r.RenderOutput(text, width).Lines
}

// RenderOutput renders text into styled lines plus the plain text and
// code blocks behind them. A caller that only displays the result wants
// Render; selection wants the plain text, and a copy of a code block
// wants the body as written. Text that extends the accumulated stream
// reuses the frozen head and re-renders only the tail; anything else
// restarts the stream from its first byte.
//
// A body that does not extend the accumulated stream is handed over whole, so the normalizer's
// held-back suffix is released before the render: an unterminated backtick run sits in that suffix
// because it may still be the opener of a longer one, and a caller that renders once never pushes
// again. An extending call keeps the hold, because a streaming caller classifies each delta and the
// held bytes are the construct a later one completes.
func (r *Renderer) RenderOutput(text string, width int) Output {
	rawIn := r.rawIn.String()
	if text == rawIn || text == r.source && rawIn == "" {
		out := r.renderCurrent(width)
		out.Continued = true
		return out
	}
	if rawIn != "" && strings.HasPrefix(text, rawIn) {
		r.Push(text[len(rawIn):])
		out := r.renderCurrent(width)
		out.Continued = true
		return out
	}
	if r.source != "" && strings.HasPrefix(text, r.source) && r.norm.pending == "" {
		r.Push(text[len(r.source):])
		out := r.renderCurrent(width)
		out.Continued = true
		return out
	}
	r.Reset()
	r.pushSettled(text)
	out := r.renderCurrent(width)
	out.Continued = false
	return out
}

// pushSettled feeds one whole body and releases the ambiguous suffix it left behind, which is what
// makes a render see the document it was handed rather than the part of it already classified.
func (r *Renderer) pushSettled(text string) {
	r.Push(text)
	r.normed.WriteString(r.norm.flush())
	r.source = r.normed.String()
}

// DefaultMermaidMode is the mode a fresh install renders with: a
// fence shows its framed box from the first chunk.
const DefaultMermaidMode = MermaidStreaming

// wrapLines folds each rendered line to the target display width.
// Measurement counts terminal cells through x/ansi, so ANSI escape
// codes never inflate the width and wide glyphs count their true
// cells. Wrapping preserves style and hyperlink scope across the
// break by keeping the line's leading indent and re-opening styles
// on the continuation line.
func (r *Renderer) wrapLines(br renderedBlock, width int) renderedBlock {
	if width <= 0 {
		width = r.width
	}
	if width <= 0 {
		return br
	}
	// starts[i] is the first wrapped line the source line i produced, so a
	// code block's line range moves with the wrapping instead of pointing at
	// the wrong lines once a long line splits.
	starts := growInts(r.scratch.starts, len(br.lines)+1)
	r.scratch.starts = starts
	wrapped := r.scratch.wrapped[:0]
	for i, ln := range br.lines {
		starts[i] = len(wrapped)
		if i < len(br.static) && br.static[i] {
			// Fixed structure (a table grid, a diagram) was built at this
			// width already. Folding it again splits border lines and
			// reflows cells on every delta, which is the flicker.
			wrapped = append(wrapped, ln)
			continue
		}
		wrapped = appendWrap(wrapped, ln, width)
	}
	starts[len(br.lines)] = len(wrapped)
	r.scratch.wrapped = wrapped
	static := growBools(r.scratch.static, len(wrapped))
	r.scratch.static = static
	decor := growInts(r.scratch.decor, len(wrapped))
	r.scratch.decor = decor
	for i := range br.static {
		if !br.static[i] {
			continue
		}
		for j := starts[i]; j < starts[i+1]; j++ {
			static[j] = true
		}
	}
	for i := range br.decor {
		if br.decor[i] > 0 && starts[i] < len(wrapped) {
			decor[starts[i]] = br.decor[i]
		}
	}
	blocks := r.scratch.blocks[:0]
	for _, b := range br.blocks {
		if b.From < 0 || b.To > len(br.lines) || b.From >= b.To {
			continue
		}
		b.From, b.To = starts[b.From], starts[b.To]
		if b.From < b.To {
			blocks = append(blocks, b)
		}
	}
	r.scratch.blocks = blocks
	// The boundary line count is remapped through the fold: the emitter marks it in
	// pre-wrap line units, but the truncate-and-append path indexes tail.Lines, which
	// holds wrapped rows. A boundary block that wraps to several rows would otherwise
	// undercount the stable prefix and drop its last rows on the next delta.
	bound := br.bound
	if bound > len(br.lines) {
		bound = len(br.lines)
	}
	return renderedBlock{lines: wrapped, blocks: blocks, bound: starts[bound], static: static, decor: decor}
}

// growInts returns a zeroed slice of length n, reusing dst's storage when it
// has room.
func growInts(dst []int, n int) []int {
	if cap(dst) < n {
		return make([]int, n)
	}
	dst = dst[:n]
	clear(dst)
	return dst
}

// growBools returns a zeroed slice of length n, reusing dst's storage when it
// has room.
func growBools(dst []bool, n int) []bool {
	if cap(dst) < n {
		return make([]bool, n)
	}
	dst = dst[:n]
	clear(dst)
	return dst
}

// SetStyle replaces the resolved style bag and repaints every
// render. A theme change goes through it rather than rebuilding the
// renderer, because the highlight caches survive a repaint and are
// the expensive state to keep. The frozen head cannot survive: it
// holds lines painted in the old colors.
func (r *Renderer) SetStyle(style StyleBag) {
	r.style = style
	r.resolved = resolve(&style)
	clear(r.codeCache)
	r.codeCacheBytes = 0
	r.fenceMemo.reset()
	r.Invalidate()
}

// CacheBytes reports the source bytes the caches currently hold, which is what a
// leak test asserts stays bounded across a long stream. The reusable frame plus
// the accumulated source are bounded by the document, never by the delta count.
func (r *Renderer) CacheBytes() int {
	return len(r.source) + r.rawIn.Len() + r.normed.Len() + r.codeCacheBytes
}

// Release drops every retained buffer and cache: scratch capacities,
// the span arena, the code cache, and the open-fence memo. The
// renderer stays usable; the next render re-allocates what it needs.
// Reset keeps caches for a following stream in the same renderer;
// Release is the end-of-life counterpart, called when a document is
// done and the renderer will be reused for an unrelated one (or never).
// No lock is taken: the renderer is loop-owned, one goroutine drives it.
func (r *Renderer) Release() {
	r.scratch.emitter.lines = nil
	r.scratch.emitter.spanBuf = nil
	r.scratch.emitter.blocks = nil
	r.scratch.emitter.attrs = nil
	r.scratch.emitter.fixed = nil
	r.scratch.emitter.decor = nil
	r.scratch.starts = nil
	r.scratch.wrapped = nil
	r.scratch.preStatic = nil
	r.scratch.preDecor = nil
	r.scratch.static = nil
	r.scratch.decor = nil
	r.scratch.blocks = nil
	r.scratch.outLines = nil
	r.scratch.outPlain = nil
	r.scratch.outSpans = nil
	r.scratch.spanArena = nil
	clear(r.codeCache)
	r.codeCacheBytes = 0
	r.fenceMemo.reset()
	r.norm.reset()
	r.rawIn.Reset()
	r.normed.Reset()
	r.Reset()
}

// FinishStream flushes the normalizer's held-back suffix without rendering, so a
// caller that renders later sees the whole document. A surface whose body is
// already complete when it is handed over pushes once and calls this: without it
// a body ending on an ambiguous delimiter, such as a closing emphasis run, keeps
// its tail as raw source until more input arrives, and there is no more input.
//
// It is Finish without the frame: the caller decides the width and the moment.
func (r *Renderer) FinishStream() {
	if r == nil {
		return
	}
	r.normed.WriteString(r.norm.flush())
	r.source = r.normed.String()
}
