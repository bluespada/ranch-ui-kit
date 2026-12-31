package components

import (
	"sync"
	"sync/atomic"
	"unicode/utf8"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit/components/markdown"
)

// MarkdownStyle is the palette and animation colors a Markdown block paints
// with. Zero colors leave the terminal's own colors in place.
type MarkdownStyle struct {
	// Palette is the markdown and syntax highlighting color set, normally
	// supplied by the active theme through UseColors().MarkdownStyle().
	Palette markdown.Palette
	// Background is the color the Opacity effect fades from.
	Background ranch.Color
	// GlitchA and GlitchB are the colors glitching runes alternate between.
	GlitchA ranch.Color
	GlitchB ranch.Color
}

// Markdown renders a markdown document as a column of ranch spans, with the
// same streaming effects as Text: text runes arrive at the stream rate, and
// the newest runes fade in or glitch until they settle. The document is
// rendered by the kit's markdown renderer (goldmark plus chroma), so headings,
// lists, quotes, tables, and highlighted code fences are styled by the
// palette.
//
// The document is parsed off the render goroutine: a worker owns one
// markdown.Renderer and publishes a prepared snapshot through a ranch.Store.
// Static, Frame, and Live read that snapshot and never parse inline, so a long
// document cannot block the frame loop. Like the other kit components, one
// component is owned by the render goroutine: build it once (a pointer), mutate
// its fields from that goroutine, and pass it to the elements that read it.
//
// Only text is animated: tables, mermaid diagrams, rules, list markers, and
// quote bars are fixed structure and appear whole when the stream reaches
// them. The three render methods cover the three ways a document is shown:
// Static for a settled document, Frame for a known document streamed on a
// clock the caller drives, and Live for a document that grows as chunks arrive
// from an external stream.
type Markdown struct {
	// Content is the markdown source.
	Content string
	// Style is the palette and animation colors.
	Style MarkdownStyle
	// Effect selects the animation on the newest runes. Zero is Opacity.
	Effect Effect
	// Window is how many runes at the head of the stream animate at once. Zero
	// uses 16.
	Window int
	// Mermaid selects how mermaid fences render. Zero uses
	// markdown.DefaultMermaidMode (streaming), which draws a diagram as a
	// framed box; markdown.MermaidOff leaves mermaid fences as plain code.
	Mermaid markdown.MermaidMode

	// doc is the latest prepared snapshot. The render path writes it and
	// readers read it through ranch.Use, so a new snapshot wakes the loop.
	doc *ranch.Store[*markdownDoc]
	// lastReq is the request the cached doc was rendered for.
	lastReq renderRequest
	// cache holds the frame scratch buffers, owned by the render goroutine.
	cache frameCache

	// req is the latest request the worker should render, held in a store so
	// the render goroutine hands it over without a lock.
	req *ranch.Store[renderRequest]
	// workerState is the renderer the worker reuses between requests, held in a
	// store so only the worker reads and writes it.
	workerState *ranch.Store[renderState]
	// sync is the renderer used when ensure renders inline on the render
	// goroutine, kept apart from workerState so the two paths never share one.
	sync renderState
	// pending reports whether a worker is running to render the latest request.
	pending atomic.Bool
	// drained reports that the last displayed doc had settled, so the next
	// content render may drop the renderer's incremental state afterwards.
	drained atomic.Bool
	// stream queues chunks pushed by native token streaming. Push appends from
	// any goroutine; the worker drains them into the reused renderer's Push, so
	// a token never rebuilds a full content string.
	stream     *ranch.Store[[]string]
	streamOnce sync.Once
}

// Release drops every retained snapshot, cache, and renderer buffer
// this component holds. Purely a memory operation, callable from
// any goroutine between frames: it clears the document and request
// stores and the frame cache, and releases both renderers. The next
// Static/Frame/Live re-renders from Content. A worker already in
// flight may still publish one snapshot after Release returns; the
// next Release, or the next content change, replaces it.
func (m *Markdown) Release() {
	m.cache = frameCache{}
	m.drained.Store(false)
	m.lastReq = renderRequest{}
	if m.doc != nil {
		m.doc.Set(nil)
	}
	if m.req != nil {
		m.req.Set(renderRequest{})
	}
	if m.workerState != nil {
		st := m.workerState.Get()
		if st.r != nil {
			st.r.Release()
		}
		m.workerState.Set(renderState{})
	}
	m.sync.r.Release()
}

// Push appends one streamed token to the document and schedules a render of the
// growing source. It is safe from any goroutine: the chunk queue lives in a
// store, so the update wakes the frame loop and the worker pushes the chunk into
// the reused renderer off the loop. Use Push instead of assigning Content when
// the source arrives in chunks.
func (m *Markdown) Push(chunk string) {
	if chunk == "" {
		return
	}
	m.initStream()
	m.stream.Update(func(queue *[]string) { *queue = append(*queue, chunk) })
}

// initStream creates the chunk queue once.
func (m *Markdown) initStream() {
	m.streamOnce.Do(func() { m.stream = ranch.NewStore[[]string](nil) })
}

// takeChunks returns the queued chunks and empties the queue in one store
// update, so a concurrent Push never lands in a queue the worker is draining.
func (m *Markdown) takeChunks() []string {
	var taken []string
	m.stream.Update(func(queue *[]string) {
		taken = *queue
		*queue = nil
	})
	return taken
}

// renderState is the reused renderer and the mermaid mode it was built with. It
// keeps the frozen prefix and highlight caches, so a growing document renders
// only its tail.
type renderState struct {
	r       *markdown.Renderer
	mermaid markdown.MermaidMode
}

// renderRequest is one thing the component must render.
type renderRequest struct {
	content string
	style   MarkdownStyle
	mermaid markdown.MermaidMode
	width   int
	// streamVer is the chunk-queue version when the source streams natively
	// through Push. Zero means the whole Content string is the source.
	streamVer uint64
	// drop asks the renderer to release its incremental document state after
	// this render, because the displayed document had already settled.
	drop bool
}

// frameCache is the render goroutine's reusable frame storage, so a steady
// frame allocates nothing.
type frameCache struct {
	visible [][]ranch.Span
	// lines is the transformed cell scratch of each partially animated line,
	// indexed by line, reused across frames.
	lines [][]styledRune
	// src holds lazily flattened source cells per line, only for lines whose
	// stream effect has to transform runes; settled lines stay spans.
	src    [][]styledRune
	srcDoc *markdownDoc
	// settled holds the settled spans of a line once its stream window has
	// passed, so a steady frame stops transforming cells that already arrived.
	settledDoc   *markdownDoc
	settled      [][]ranch.Span
	settledReady []bool
	// elemDoc is the snapshot the cached element trees belong to, so a steady
	// frame returns the same tree instead of rebuilding its lines.
	elemDoc    *markdownDoc
	staticElem ranch.Element
	steadyElem ranch.Element
}

// streamAt returns the stream state at tMs for total animated runes.
func (m *Markdown) streamAt(tMs float64, speed, total int) stream {
	return stream{
		style:  m.textStyle(),
		effect: m.Effect,
		speed:  speed,
		window: m.window(),
		frame:  int(tMs) / DefaultFrameMs,
		tMs:    tMs,
		total:  total,
	}
}

// settledAt reports whether every rune of doc has arrived and left its settle
// window at tMs, so visibleCellsAt returns the same stable cells for any later
// time.
func (m *Markdown) settledAt(doc *markdownDoc, tMs float64, speed int) bool {
	if doc.totalAnim == 0 {
		return true
	}
	if speed <= 0 {
		return false
	}
	return tMs >= m.streamAt(tMs, speed, doc.totalAnim).streamEndMs()
}

// resetElements drops the cached element trees when doc changed, along with the
// per-doc scratch that would otherwise keep the previous snapshot alive.
func (m *Markdown) resetElements(doc *markdownDoc) {
	if m.cache.elemDoc == doc {
		return
	}
	m.cache.elemDoc = doc
	m.cache.staticElem = nil
	m.cache.steadyElem = nil
	if m.cache.settledDoc != doc {
		m.cache.settledDoc = nil
		clear(m.cache.settled)
		m.cache.settled = nil
		m.cache.settledReady = nil
	}
	if m.cache.srcDoc != doc {
		m.cache.srcDoc = nil
		for i := range m.cache.src {
			m.cache.src[i] = nil
		}
		m.cache.src = nil
	}
	for i := range m.cache.visible {
		m.cache.visible[i] = nil
	}
	m.cache.visible = m.cache.visible[:0]
	if len(m.cache.lines) > len(doc.spans) {
		clear(m.cache.lines[len(doc.spans):])
		m.cache.lines = m.cache.lines[:len(doc.spans)]
	}
}

// mermaidMode returns the configured mermaid mode or the default one.
func (m *Markdown) mermaidMode() markdown.MermaidMode {
	if m.Mermaid == "" {
		return markdown.DefaultMermaidMode
	}
	return m.Mermaid
}

func (m *Markdown) window() int {
	if m.Window <= 0 {
		return DefaultWindow
	}
	return m.Window
}

// streamMs reports how long the rendered document takes to arrive at speed,
// including the settle window of its last runes.
func (m *Markdown) streamMs(speed int) int {
	if speed <= 0 {
		return 0
	}
	return (m.renderedRunes() + m.window()) * 1000 / speed
}

// renderedRunes reports how many text runes the rendered document streams, the
// rendered runes that take stream time. The count comes from a render at a
// nominal width: wrapping changes line breaks but not the rune count.
func (m *Markdown) renderedRunes() int {
	if m.doc != nil && m.lastReq.width > 0 {
		if m.lastReq.streamVer > 0 || m.lastReq.content == m.Content {
			if doc := m.doc.Get(); doc != nil {
				return doc.totalAnim
			}
		}
	}
	if m.lastReq.streamVer > 0 {
		return 0
	}
	return renderCount(m.Content, m.Style, m.mermaidMode())
}

// renderCount reports how many non-component runes content draws: the text
// runes that take stream time. It counts without rendering, so StreamMs never
// parses or blocks.
func renderCount(content string, _ MarkdownStyle, _ markdown.MermaidMode) int {
	n := 0
	for i := 0; i < len(content); {
		r, size := utf8.DecodeRuneInString(content[i:])
		i += size
		if r == '\\' && i < len(content) {
			_, next := utf8.DecodeRuneInString(content[i:])
			i += next
			continue
		}
		if isComponentRune(r) {
			continue
		}
		n++
	}
	return n
}

// StreamMs reports how long the whole document takes to arrive at speed, in
// runes per second, including the settle window of its last runes. A caller
// that streams the document stops its clock at this time.
func (m *Markdown) StreamMs(speed int) int {
	return m.streamMs(speed)
}

// ensure returns the latest prepared snapshot for width. A request whose
// inputs changed is marked pending, the worker renders it off the render
// goroutine, and a published snapshot wakes the loop. The first frame after a
// change shows the last snapshot (or an empty doc) instead of blocking.
func (m *Markdown) ensure(width int) *markdownDoc {
	if m.doc == nil {
		m.doc = ranch.NewStore[*markdownDoc](nil)
	}
	// UseEqual records the snapshot pointer: a re-published identical
	// snapshot does not redraw, and no DeepEqual walk over spans runs
	// per store change (docs/state.md: selectors stay cheap).
	cur := ranch.UseEqual(m.doc, func(d **markdownDoc) *markdownDoc { return *d }, func(a, b *markdownDoc) bool { return a == b })
	m.initStream()
	// Use records the dependency on the chunk queue so a Push from any
	// goroutine wakes the loop to schedule the worker.
	m.stream.Use()
	req := renderRequest{content: m.Content, style: m.Style, mermaid: m.mermaidMode(), width: width, streamVer: m.stream.Version()}
	req.drop = m.drained.Swap(false)
	if req == m.lastReq {
		return cur
	}
	m.lastReq = req
	if m.req == nil {
		m.req = ranch.NewStore(renderRequest{})
	}
	m.req.Set(req)
	if m.workerState == nil {
		m.workerState = ranch.NewStore(renderState{})
	}
	if ranch.TerminalSize().Width > 0 {
		// Inside a frame: render off the loop so a long document never stalls
		// the TUI, and show the last snapshot until the worker publishes.
		if !m.pending.CompareAndSwap(false, true) {
			return cur
		}
		ranch.Go(m.worker)
		return cur
	}
	// Outside a frame (tests, StreamMs, headless callers) render inline.
	if req.streamVer > 0 {
		doc := m.streamDoc(&m.sync, req)
		m.doc.Set(&doc)
		return &doc
	}
	doc := renderDoc(&m.sync, req)
	m.doc.Set(&doc)
	return &doc
}

// configureRenderer readies state's renderer for req, reusing it when the
// mermaid mode is unchanged.
func configureRenderer(state *renderState, req renderRequest) {
	b := markdown.StyleBagFromPalette(req.style.Palette)
	if state.r == nil || req.mermaid != state.mermaid {
		state.r, _ = markdown.New(b, req.mermaid, true)
	} else {
		state.r.SetStyle(b)
	}
	state.mermaid = req.mermaid
}

// renderDoc renders req with state and returns the prepared snapshot, reusing
// the renderer when the mermaid mode is unchanged.
func renderDoc(state *renderState, req renderRequest) markdownDoc {
	configureRenderer(state, req)
	doc := buildDoc(state.r.RenderOutput(req.content, req.width))
	if req.drop {
		state.r.Release()
	}
	return doc
}

// streamDoc drains the queued token chunks into the reused renderer and returns
// the prepared snapshot of the growing stream.
func (m *Markdown) streamDoc(state *renderState, req renderRequest) markdownDoc {
	configureRenderer(state, req)
	for _, chunk := range m.takeChunks() {
		state.r.Push(chunk)
	}
	return buildDoc(state.r.RenderOutput(state.r.Source(), req.width))
}

// worker renders the latest request off the render goroutine, so a long
// document never blocks the loop. It runs as a ranch.Go worker, so a panic in
// rendering stops the loop and comes back from Render. The worker touches only
// stores and its own renderer: the snapshot store wakes the frame loop, and the
// worker store keeps the renderer across requests for the frozen prefix and
// highlight caches. It exits once no newer request is pending, so it needs no
// cancel.
func (m *Markdown) worker() {
	for {
		req := m.req.Get()
		state := m.workerState.Get()
		rendered := false
		var doc markdownDoc
		if req.streamVer > 0 {
			if chunks := m.takeChunks(); len(chunks) > 0 {
				configureRenderer(&state, req)
				for _, chunk := range chunks {
					state.r.Push(chunk)
				}
				doc = buildDoc(state.r.RenderOutput(state.r.Source(), req.width))
				rendered = true
			}
		} else if req.content != "" {
			doc = renderDoc(&state, req)
			rendered = true
		}
		if rendered {
			m.workerState.Set(state)
			m.doc.Set(&doc)
		}
		m.pending.Store(false)
		if m.req.Get() == req {
			return
		}
		if !m.pending.CompareAndSwap(false, true) {
			return
		}
	}
}

// Static returns the settled document at width with no animation.
func (m *Markdown) Static(width int) ranch.Element {
	doc := m.ensure(width)
	if doc == nil {
		return m.empty()
	}
	m.resetElements(doc)
	m.drained.Store(true)
	if m.cache.staticElem != nil {
		return m.cache.staticElem
	}
	m.cache.staticElem = m.lines(doc.spans)
	return m.cache.staticElem
}

// Frame parses the document at width and returns it as a column of elements:
// one ranch.Spans element per rendered line, after tMs milliseconds of the
// stream at speed, in runes per second. Only the text runes that have arrived
// are in the column, so the block in a layout that grows with its content, an
// inline block especially, reserves no height for text not shown yet.
func (m *Markdown) Frame(width, tMs, speed int) ranch.Element {
	doc := m.ensure(width)
	if doc == nil {
		return m.empty()
	}
	m.resetElements(doc)
	if m.settledAt(doc, float64(tMs), speed) {
		m.drained.Store(true)
		if m.cache.steadyElem != nil {
			return m.cache.steadyElem
		}
		m.cache.steadyElem = m.lines(m.visibleLinesAt(doc, float64(tMs), speed))
		return m.cache.steadyElem
	}
	return m.lines(m.visibleLinesAt(doc, float64(tMs), speed))
}

// Live returns the document at width for a live stream: every received rune
// is shown, and the newest text runes animate for sinceMs after the last
// chunk arrived.
func (m *Markdown) Live(width, sinceMs, speed int) ranch.Element {
	doc := m.ensure(width)
	if doc == nil {
		return m.empty()
	}
	m.resetElements(doc)
	at := float64(m.liveMs(doc, sinceMs, speed))
	if m.settledAt(doc, at, speed) {
		m.drained.Store(true)
		if m.cache.steadyElem != nil {
			return m.cache.steadyElem
		}
		m.cache.steadyElem = m.lines(m.visibleLinesAt(doc, at, speed))
		return m.cache.steadyElem
	}
	return m.lines(m.visibleLinesAt(doc, at, speed))
}

// empty returns the placeholder drawn before the worker publishes its first
// snapshot.
func (m *Markdown) empty() ranch.Element {
	return ranch.Box{Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol}}
}

// liveMs reports the stream clock that puts the newest text rune at age
// sinceMs, so every rune has arrived and only the tail is still settling.
func (m *Markdown) liveMs(doc *markdownDoc, sinceMs, speed int) int {
	if speed <= 0 || doc.totalAnim == 0 {
		return 0
	}
	return max((doc.totalAnim-1)*1000/speed+max(sinceMs, 0), 0)
}

// lines returns span lines as a column of ranch spans.
func (m *Markdown) lines(lines [][]ranch.Span) ranch.Element {
	children := make([]ranch.Element, 0, len(lines))
	for _, line := range lines {
		children = append(children, ranch.Spans{Lines: [][]ranch.Span{line}})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: children,
	}
}

// textStyle maps the markdown palette onto the effect palette Text uses.
func (m *Markdown) textStyle() TextStyle {
	return TextStyle{
		Foreground: m.Style.Palette.Text,
		Muted:      m.Style.Palette.Muted,
		Background: m.Style.Background,
		GlitchA:    m.Style.GlitchA,
		GlitchB:    m.Style.GlitchB,
	}
}

// visibleLinesAt returns the rendered span lines visible after tMs of the
// stream at speed, in runes per second. Only text runes stream: a line appears
// when the stream reaches it, its component cells (table borders, bullets,
// bars, diagrams) draw whole, and its text runes reveal one by one, fading or
// glitching only in text lines (never in fixed structure). Lines that are not
// transforming reuse the snapshot spans untouched.
func (m *Markdown) visibleLinesAt(doc *markdownDoc, tMs float64, speed int) [][]ranch.Span {
	if doc.totalAnim == 0 {
		return doc.spans
	}
	st := m.streamAt(tMs, speed, doc.totalAnim)
	shown := min(st.shown(), doc.totalAnim)
	if shown <= 0 {
		return nil
	}
	out := m.cache.visible[:0]
	for i, spans := range doc.spans {
		start := doc.textStart[i]
		count := doc.textCount[i]
		if count == 0 {
			// A line of components only: it draws whole once the text before
			// it has arrived.
			if start > shown {
				break
			}
			out = append(out, spans)
			continue
		}
		vis := shown - start
		if vis <= 0 {
			break
		}
		vis = min(vis, count)
		animated := !doc.isStatic(i)
		if vis == count {
			if !animated {
				out = append(out, spans)
				continue
			}
			if st.tMs >= st.arrivalMs(start+count-1)+st.windowMs() {
				out = append(out, m.settledSpans(doc, i, st, start))
				continue
			}
		}
		src := m.sourceCells(doc, i)
		var cells []styledRune
		if i < len(m.cache.lines) {
			cells = m.cache.lines[i]
		}
		if cap(cells) < len(src) {
			cells = make([]styledRune, len(src))
		} else {
			cells = cells[:len(src)]
		}
		mask := doc.textMask[i]
		ti := 0
		for k, cell := range src {
			if k>>6 < len(mask) && mask[k>>6]&(1<<(k&63)) == 0 {
				cells[k] = cell
				continue
			}
			if ti >= vis {
				cells[k] = styledRune{r: ' '}
				continue
			}
			if animated {
				cell = m.effectCell(st, start+ti, cell)
			}
			cells[k] = cell
			ti++
		}
		out = append(out, spansOf(cells))
		for len(m.cache.lines) <= i {
			m.cache.lines = append(m.cache.lines, nil)
		}
		m.cache.lines[i] = cells
		if vis < count {
			break
		}
	}
	m.cache.visible = out
	return out
}

// sourceCells returns the flattened source cells of line i, decoded once per
// snapshot only when the stream effect has to transform the line.
func (m *Markdown) sourceCells(doc *markdownDoc, i int) []styledRune {
	if m.cache.srcDoc != doc {
		m.cache.srcDoc = doc
		m.cache.src = make([][]styledRune, len(doc.spans))
	}
	if cells := m.cache.src[i]; cells != nil {
		return cells
	}
	cells := cellsOf(doc.spans[i])
	if cells == nil {
		cells = []styledRune{}
	}
	m.cache.src[i] = cells
	return cells
}

// settledSpans returns the fully arrived, fully settled spans of line i. It
// caches the result per snapshot, so later frames reuse the line instead of
// transforming every rune again.
func (m *Markdown) settledSpans(doc *markdownDoc, i int, st stream, start int) []ranch.Span {
	if m.cache.settledDoc != doc {
		m.cache.settledDoc = doc
		m.cache.settled = make([][]ranch.Span, len(doc.spans))
		m.cache.settledReady = make([]bool, len(doc.spans))
	}
	if m.cache.settledReady[i] {
		return m.cache.settled[i]
	}
	src := m.sourceCells(doc, i)
	cells := make([]styledRune, len(src))
	settled := st
	settled.tMs = st.streamEndMs()
	mask := doc.textMask[i]
	ti := 0
	for k, cell := range src {
		if k>>6 < len(mask) && mask[k>>6]&(1<<(k&63)) != 0 {
			cell = m.effectCell(settled, start+ti, cell)
			ti++
		}
		cells[k] = cell
	}
	m.cache.settled[i] = spansOf(cells)
	m.cache.settledReady[i] = true
	return m.cache.settled[i]
}

// effectCell applies the shared stream effect to rune j, keeping the rune's
// markdown style as its settled look.
func (m *Markdown) effectCell(st stream, j int, cell styledRune) styledRune {
	base := cell.style.Color
	if base == ranch.ColorDefault {
		base = m.Style.Palette.Text
	}
	cell.r, cell.style.Color = st.glyph(j, cell.r, base)
	return cell
}

// markdownDoc is one render of a document at one width: the rendered span
// lines plus the per-line tables the stream reads. Cells are decoded only for
// lines the stream effect transforms, so a settled document stays spans.
type markdownDoc struct {
	spans  [][]ranch.Span
	static []bool
	// textMask marks the text runes of each line as a bitset: everything that
	// is not a component (border, bullet, bar, block, arrow) and not decoration.
	textMask [][]uint64
	// textStart and textCount give, per line, the text-rune index the line
	// starts at and how many text runes it holds. Only text takes stream time.
	textStart []int
	textCount []int
	totalAnim int
}

// buildDoc converts one render into the span lines plus the per-line tables the
// stream reads. It runs on the parse worker, never on the render goroutine. The
// outer slices are copied because the renderer reuses its scratch slices. The
// per-line spans are copied into one arena: each line's slice still aliases
// the renderer's reusable span arena, which the next render overwrites, so
// a snapshot must own its Span structs.
func buildDoc(out markdown.Output) markdownDoc {
	n := len(out.Spans)
	total := 0
	for _, spans := range out.Spans {
		total += len(spans)
	}
	arena := make([]ranch.Span, 0, total)
	lines := make([][]ranch.Span, n)
	for i, spans := range out.Spans {
		start := len(arena)
		arena = append(arena, spans...)
		lines[i] = arena[start:len(arena):len(arena)]
	}
	doc := markdownDoc{
		spans:     lines,
		static:    append([]bool(nil), out.Static...),
		textMask:  make([][]uint64, n),
		textStart: make([]int, n),
		textCount: make([]int, n),
	}
	text := 0
	for i, spans := range doc.spans {
		decor := 0
		if i < len(out.Decor) {
			decor = out.Decor[i]
		}
		doc.textStart[i] = text
		doc.textMask[i], doc.textCount[i] = lineTextMask(spans, decor)
		text += doc.textCount[i]
	}
	doc.totalAnim = text
	return doc
}

// lineTextMask builds the text-rune bitset of one span line and reports how
// many text runes it holds. The leading decorCells cells and component runes
// are not text.
func lineTextMask(spans []ranch.Span, decorCells int) ([]uint64, int) {
	runes := 0
	for _, span := range spans {
		runes += utf8.RuneCountInString(span.Text)
	}
	mask := make([]uint64, (runes+63)/64)
	text := 0
	at, width := 0, 0
	for _, span := range spans {
		for _, r := range span.Text {
			if decorCells > 0 && width < decorCells {
				width += ranch.RuneWidth(r)
				at++
				continue
			}
			if !isComponentRune(r) {
				mask[at>>6] |= 1 << (at & 63)
				text++
			}
			at++
		}
	}
	return mask, text
}

// isComponentRune reports whether r draws a component rather than text: box
// drawing, block elements, arrows, bullets, and layout spaces. A component's
// cells draw whole; they never stream.
func isComponentRune(r rune) bool {
	if r == ' ' || r == '\t' {
		return true
	}
	if r >= 0x2500 && r <= 0x259f { // box drawing and block elements
		return true
	}
	if r >= 0x2190 && r <= 0x21ff { // arrows
		return true
	}
	if r == '•' || r == '·' || r == '‣' || r == '▪' || r == '▸' || r == '▾' || r == '▴' {
		return true
	}
	return false
}

// isStatic reports whether the rendered line at index holds fixed structure
// (a table or a diagram) that the stream effect leaves alone.
func (d markdownDoc) isStatic(index int) bool {
	return index >= 0 && index < len(d.static) && d.static[index]
}
