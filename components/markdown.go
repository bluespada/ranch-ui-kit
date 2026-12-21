package components

import (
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
}

// mermaidMode returns the configured mermaid mode or the default one.
func (m Markdown) mermaidMode() markdown.MermaidMode {
	if m.Mermaid == "" {
		return markdown.DefaultMermaidMode
	}
	return m.Mermaid
}

func (m Markdown) window() int {
	if m.Window <= 0 {
		return DefaultWindow
	}
	return m.Window
}

// streamMs reports how long the rendered document takes to arrive at speed,
// including the settle window of its last runes.
func (m Markdown) streamMs(speed int) int {
	if speed <= 0 {
		return 0
	}
	return (m.renderedRunes() + m.window()) * 1000 / speed
}

// renderedRunes reports how many text runes the rendered document streams, the
// rendered runes that take stream time. The count comes from a render at a
// nominal width: wrapping changes line breaks but not the rune count.
func (m Markdown) renderedRunes() int {
	return renderMarkdown(m.Content, m.Style, m.mermaidMode(), 80).totalAnim
}

// StreamMs reports how long the whole document takes to arrive at speed, in
// runes per second, including the settle window of its last runes. A caller
// that streams the document stops its clock at this time.
func (m Markdown) StreamMs(speed int) int {
	return m.streamMs(speed)
}

// Static returns the settled document at width with no animation.
func (m Markdown) Static(width int) ranch.Element {
	doc := renderMarkdown(m.Content, m.Style, m.mermaidMode(), width)
	return m.lines(doc.cells)
}

// Frame parses the document at width and returns it as a column of elements:
// one ranch.Spans element per rendered line, after tMs milliseconds of the
// stream at speed, in runes per second. Only the text runes that have arrived
// are in the column, so the block in a layout that grows with its content, an
// inline block especially, reserves no height for text not shown yet.
func (m Markdown) Frame(width, tMs, speed int) ranch.Element {
	doc := renderMarkdown(m.Content, m.Style, m.mermaidMode(), width)
	return m.lines(m.visibleCellsAt(doc, float64(tMs), speed))
}

// Live returns the document at width for a live stream: every received rune
// is shown, and the newest text runes animate for sinceMs after the last
// chunk arrived. It is the frame a chat view uses when Content grows as an
// external stream appends chunks, so only the newly arrived text fades or
// glitches while the text already received stays settled. sinceMs is the time
// since the last chunk arrived, on the caller's clock, and speed is the stream
// rate in runes per second the animation is paced at; measuring the chunk
// arrival rate and passing it here makes the animation follow the stream.
func (m Markdown) Live(width, sinceMs, speed int) ranch.Element {
	doc := renderMarkdown(m.Content, m.Style, m.mermaidMode(), width)
	return m.lines(m.visibleCellsAt(doc, float64(m.liveMs(doc, sinceMs, speed)), speed))
}

// liveMs reports the stream clock that puts the newest text rune at age
// sinceMs, so every rune has arrived and only the tail is still settling.
func (m Markdown) liveMs(doc markdownDoc, sinceMs, speed int) int {
	if speed <= 0 || doc.totalAnim == 0 {
		return 0
	}
	return max((doc.totalAnim-1)*1000/speed+max(sinceMs, 0), 0)
}

// lines returns styled cell lines as a column of ranch spans.
func (m Markdown) lines(lines [][]styledRune) ranch.Element {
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
func (m Markdown) textStyle() TextStyle {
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
func (m Markdown) visibleCellsAt(doc markdownDoc, tMs float64, speed int) [][]styledRune {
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
	out := make([][]styledRune, 0, len(doc.cells))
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
		cells := make([]styledRune, len(line))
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
		if vis < count {
			break
		}
	}
	return out
}

// effectCell applies the shared stream effect to rune j, keeping the rune's
// markdown style as its settled look.
func (m Markdown) effectCell(st stream, j int, cell styledRune) styledRune {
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

// renderMarkdown renders content at width and derives the per-line tables the
// stream reads. It renders fresh on every call: the renderer is fast and ranch
// drives frames on its own clock, so there is no cache to keep in step with
// the content, the style, or the width.
func renderMarkdown(content string, style MarkdownStyle, mermaid markdown.MermaidMode, width int) markdownDoc {
	r, err := markdown.New(markdown.StyleBagFromPalette(style.Palette), mermaid, true)
	if err != nil {
		return markdownDoc{}
	}
	out := r.RenderOutput(content, width)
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
