package components

import (
	"sync"
	"sync/atomic"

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
	// r is the reused renderer: it keeps the frozen prefix and highlight
	// caches across frames, so a growing document renders only its tail.
	r *markdown.Renderer
	// lastReq is the request the cached doc was rendered for.
	lastReq renderRequest
	// cache holds the frame scratch buffers, owned by the render goroutine.
	cache frameCache

	// req is the latest request the worker should render, guarded by reqMu.
	reqMu  sync.RWMutex
	req    renderRequest
	pending atomic.Bool
	// workerMermaid is the mermaid mode the worker renderer was built with.
	workerMermaid markdown.MermaidMode
	// renderMu guards the renderer shared by the worker and the sync path.
	renderMu sync.Mutex
}

// renderRequest is one thing the component must render.
type renderRequest struct {
	content string
	style   MarkdownStyle
	mermaid markdown.MermaidMode
	width   int
}

// frameCache is the render goroutine's reusable frame storage, so a steady
// frame allocates nothing.
type frameCache struct {
	visible [][]styledRune
	lines   [][]styledRune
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
	if m.doc != nil && m.lastReq.content == m.Content && m.lastReq.width > 0 {
		if doc := m.doc.Get(); doc != nil {
			return doc.totalAnim
		}
	}
	return renderCount(m.Content, m.Style, m.mermaidMode())
}

// renderCount reports how many non-component runes content draws: the text
// runes that take stream time. It counts without rendering, so StreamMs never
// parses or blocks.
func renderCount(content string, _ MarkdownStyle, _ markdown.MermaidMode) int {
	runes := []rune(content)
	n := 0
	for i := 0; i < len(runes); i++ {
		if runes[i] == '\\' && i+1 < len(runes) {
			i++
			continue
		}
		if isComponentRune(runes[i]) {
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
	// Use records the dependency on the snapshot store so a worker that
	// publishes a new snapshot wakes the loop.
	cur := m.doc.Use()
	req := renderRequest{content: m.Content, style: m.Style, mermaid: m.mermaidMode(), width: width}
	if req == m.lastReq {
		return cur
	}
	m.lastReq = req
	m.reqMu.Lock()
	m.req = req
	m.reqMu.Unlock()
	if ranch.TerminalSize().Width > 0 {
		// Inside a frame: render off the loop so a long document never stalls
		// the TUI, and show the last snapshot until the worker publishes.
		if m.pending.Swap(true) {
			return cur
		}
		go m.worker()
		return cur
	}
	// Outside a frame (tests, StreamMs, headless callers) render inline.
	doc := m.renderSync(req)
	m.pending.Store(false)
	return doc
}

// renderSync renders req on the calling goroutine. It is the path outside a
// frame session, where there is no loop to protect.
func (m *Markdown) renderSync(req renderRequest) *markdownDoc {
	m.renderMu.Lock()
	defer m.renderMu.Unlock()
	b := markdown.StyleBagFromPalette(req.style.Palette)
	if m.r == nil || req.mermaid != m.workerMermaid {
		m.r, _ = markdown.New(b, req.mermaid, true)
	} else {
		m.r.SetStyle(b)
	}
	m.workerMermaid = req.mermaid
	out := m.r.RenderOutput(req.content, req.width)
	doc := buildDoc(out)
	m.doc.Set(&doc)
	return &doc
}

// worker renders the latest request until it matches the one it just
// published. It keeps one renderer, so a growing document reuses the frozen
// prefix, and runs off the render goroutine so a long document never blocks
// the loop. The store Set wakes the frame loop to draw the result.
func (m *Markdown) worker() {
	for {
		m.reqMu.RLock()
		req := m.req
		m.reqMu.RUnlock()
		if req.content != "" {
			m.renderSync(req)
		}
		if !m.pending.Swap(false) {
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
	return m.lines(doc.cells)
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
	return m.lines(m.visibleCellsAt(doc, float64(tMs), speed))
}

// Live returns the document at width for a live stream: every received rune
// is shown, and the newest text runes animate for sinceMs after the last
// chunk arrived.
func (m *Markdown) Live(width, sinceMs, speed int) ranch.Element {
	doc := m.ensure(width)
	if doc == nil {
		return m.empty()
	}
	return m.lines(m.visibleCellsAt(doc, float64(m.liveMs(doc, sinceMs, speed)), speed))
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

// lines returns styled cell lines as a column of ranch spans.
func (m *Markdown) lines(lines [][]styledRune) ranch.Element {
	children := make([]ranch.Element, 0, len(lines))
	for _, line := range lines {
		children = append(children, ranch.Spans{Lines: [][]ranch.Span{spansOf(line)}})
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

// visibleCellsAt returns the rendered lines visible after tMs of the stream at
// speed, in runes per second. Only text runes stream: a line appears when the
// stream reaches it, its component cells (table borders, bullets, bars,
// diagrams) draw whole, and its text runes reveal one by one, fading or
// glitching only in text lines (never in fixed structure).
func (m *Markdown) visibleCellsAt(doc *markdownDoc, tMs float64, speed int) [][]styledRune {
	if doc.totalAnim == 0 {
		return doc.cells
	}
	st := stream{
		style:  m.textStyle(),
		effect: m.Effect,
		speed:  speed,
		window: m.window(),
		frame:  int(tMs) / DefaultFrameMs,
		tMs:    tMs,
		total:  doc.totalAnim,
	}
	shown := min(st.shown(), doc.totalAnim)
	if shown <= 0 {
		return nil
	}
	out := m.cache.visible[:0]
	for i, line := range doc.cells {
		start := doc.textStart[i]
		count := doc.textCount[i]
		if count == 0 {
			// A line of components only: it draws whole once the text before
			// it has arrived.
			if start > shown {
				break
			}
			out = append(out, line)
			continue
		}
		vis := shown - start
		if vis <= 0 {
			break
		}
		vis = min(vis, count)
		animated := !doc.isStatic(i)
		var cells []styledRune
		if i < len(m.cache.lines) {
			cells = m.cache.lines[i]
		}
		if cap(cells) < len(line) {
			cells = make([]styledRune, len(line))
		} else {
			cells = cells[:len(line)]
		}
		ti := 0
		for k, cell := range line {
			if !doc.textMask[i][k] {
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
		out = append(out, cells)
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

// markdownDoc is one render of a document at one width: the styled cells plus
// the per-line tables the stream reads.
type markdownDoc struct {
	cells  [][]styledRune
	static []bool
	// textMask marks the text runes of each line: everything that is not a
	// component (border, bullet, bar, block, arrow) and not decoration.
	textMask [][]bool
	// textStart and textCount give, per line, the text-rune index the line
	// starts at and how many text runes it holds. Only text takes stream time.
	textStart []int
	textCount []int
	totalAnim int
	size      ranch.Size
}

// buildDoc converts one render into the styled cells plus the per-line tables
// the stream reads. It runs on the parse worker, never on the render goroutine.
func buildDoc(out markdown.Output) markdownDoc {
	lines := markdown.SpansLines(out.Lines)
	doc := markdownDoc{
		cells:     make([][]styledRune, len(lines)),
		static:    out.Static,
		textMask:  make([][]bool, len(lines)),
		textStart: make([]int, len(lines)),
		textCount: make([]int, len(lines)),
	}
	text := 0
	for i, line := range lines {
		doc.cells[i] = cellsOf(line)
		decor := 0
		if i < len(out.Decor) {
			decor = decorRunes(doc.cells[i], out.Decor[i])
		}
		doc.textMask[i] = make([]bool, len(doc.cells[i]))
		doc.textStart[i] = text
		for k, cell := range doc.cells[i] {
			if k < decor || isComponentRune(cell.r) {
				continue
			}
			doc.textMask[i][k] = true
			doc.textCount[i]++
		}
		text += doc.textCount[i]
	}
	doc.totalAnim = text
	doc.size = cellsSize(doc.cells)
	return doc
}

// isComponentRune reports whether r draws a component rather than text: box
// drawing, block elements, arrows, bullets, and layout spaces. A component's
// cells draw whole; they never stream.
func isComponentRune(r rune) bool {
	switch {
	case r == ' ' || r == '\t':
		return true
	case r >= 0x2500 && r <= 0x259f: // box drawing and block elements
		return true
	case r >= 0x2190 && r <= 0x21ff: // arrows
		return true
	case r == '•' || r == '·' || r == '‣' || r == '▪' || r == '▸' || r == '▾' || r == '▴':
		return true
	}
	return false
}

// isStatic reports whether the rendered line at index holds fixed structure
// (a table or a diagram) that the stream effect leaves alone.
func (d markdownDoc) isStatic(index int) bool {
	return index >= 0 && index < len(d.static) && d.static[index]
}

// decorRunes reports how many leading runes of line cover decorCells cells.
func decorRunes(line []styledRune, decorCells int) int {
	if decorCells <= 0 {
		return 0
	}
	w := 0
	for i, cell := range line {
		if w >= decorCells {
			return i
		}
		w += ranch.RuneWidth(cell.r)
	}
	return len(line)
}

// cellsSize reports the size of styled cell lines.
func cellsSize(lines [][]styledRune) ranch.Size {
	size := ranch.Size{Height: len(lines)}
	for _, line := range lines {
		size.Width = max(size.Width, lineWidth(line))
	}
	return size
}
