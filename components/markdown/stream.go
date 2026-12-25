// This file is the streaming core: the truncate-and-append render path
// behind Push, PushAndRender, Finish, and RenderOutput.
package markdown

// renderCurrent renders the accumulated stream at width, reusing the
// frozen head and re-rendering only the tail. It truncates the reusable
// frame back to the frozen line count, renders the tail once, appends it,
// and advances the checkpoint the render itself reported. The frozen
// prefix is what makes a streamed document cost its tail instead of its
// whole length.
func (r *Renderer) renderCurrent(width int) Output {
	if width <= 0 {
		width = r.width
	}
	if width <= 0 {
		width = 80
	}
	r.width = width
	text := r.source
	// The frame already shows this exact source at this width: a view returns
	// the cached output without touching the parser.
	if text == r.renderedSource && width == r.renderedWidth {
		return r.output
	}
	if text == "" {
		r.output = Output{}
		r.frozen = frozenState{}
		r.renderedSource = ""
		r.renderedWidth = width
		return r.output
	}
	if r.frozen.Width != width {
		r.frozen = frozenState{}
		r.output = Output{}
	}
	tailStart := 0
	if r.frozen.valid(text, width) {
		tailStart = r.frozen.SourceBytes
		// Truncate back to the frozen line count. The stale tail is
		// everything past it; using len-tailLines instead would discard
		// frozen lines whenever the tail shrank to fewer lines than the
		// last render.
		truncateOutput(&r.output, r.frozen.frozenLines)
	} else {
		r.frozen = frozenState{}
		r.output = Output{}
	}

	tailText := tailAfter(text, tailStart)
	// The checkpoint is an offset in the untrimmed tail: findCheckpointText
	// counts the leading newline tailAfter would drop, so compute the bound
	// before trimming and shift it into trimmed coordinates. Trimming first
	// and binding second moved every bound one byte early and froze a block
	// whose separator was still live.
	rawBound := findCheckpointText(text[tailStart:])
	trimmed := tailStart + (len(text[tailStart:]) - len(tailText))
	tailBound := rawBound - (len(text[tailStart:]) - len(tailText))
	if tailBound < 0 {
		tailBound = 0
	}
	tail := r.renderBlock(tailText, width, tailBound)

	if tailStart > 0 && len(r.output.Lines) > 0 && len(tail.Lines) > 0 &&
		r.output.Lines[len(r.output.Lines)-1] != "" && tail.Lines[0] != "" && blankLineAt(text, tailStart) {
		r.output.Lines = append(r.output.Lines, "")
		r.output.Plain = append(r.output.Plain, "")
		r.output.Static = append(r.output.Static, false)
		r.output.Decor = append(r.output.Decor, 0)
	}
	appendOutput(&r.output, tail)
	// Bound reports the furthest stable line the frame knows: a fresh tail
	// bound wins when it exists, otherwise the frozen head keeps its count.
	if tail.Bound > 0 {
		r.output.Bound = len(r.output.Lines) - len(tail.Lines) + tail.Bound
	}

	if tailBound <= 0 || tail.Bound <= 0 {
		if tailBound > 0 {
			r.frozen = frozenState{}
		}
		r.renderedSource = text
		r.renderedWidth = width
		r.output.Stable = r.stableLines(width)
		return r.output
	}
	bound := tail.Bound
	for bound > 0 && tail.Lines[bound-1] == "" {
		bound--
	}
	frozenLines := len(r.output.Lines) - len(tail.Lines) + bound
	r.frozen = frozenState{
		SourceBytes: frozenBytesSafe(trimmed, tailBound),
		Width:       width,
		tailLines:   len(tail.Lines),
		frozenLines: frozenLines,
	}
	r.renderedSource = text
	r.renderedWidth = width
	r.output.Stable = r.stableLines(width)
	return r.output
}

// stableLines reports how many leading lines of the accumulated output the next render
// leaves alone. A frozen head belonging to another width describes a layout this one will
// not reproduce, so it claims nothing.
func (r *Renderer) stableLines(width int) int {
	if r.frozen.Width != width || r.frozen.SourceBytes <= 0 {
		return 0
	}
	return r.frozen.frozenLines
}

// renderBlock renders one piece of post-transform text as a document of its own,
// which is what a checkpoint boundary guarantees: every boundary is a top-level
// block end, so both sides parse independently and produce the lines they would
// inside the whole document.
//
// bound is the byte offset where the frozen boundary falls inside text, or 0 when
// this render has no boundary. The emitter marks the line count it covers, which is
// how the caller learns the frozen head's size without rendering the stable region
// a second time. The text is parsed exactly once per call. The checkpoint the
// emitter marks comes from that same pass.
//
// This is the ONLY render path. The streaming path and the one-shot path both run
// it, so they cannot disagree about output.
func (r *Renderer) renderBlock(text string, width int, bound int) Output {
	r.parseCount++
	if text == "" {
		return Output{}
	}
	if r.mermaid != MermaidOff && hasFenceOpener(text) {
		text = rewriteMermaidFences(text, r.mermaid)
	}
	doc, src := r.parse(text)
	rendered := r.renderLines(doc, src, width, bound)
	rendered = r.wrapLines(rendered, width)
	rendered = r.applyLinks(rendered)
	rendered.Plain = plainLines(rendered.Lines)
	return rendered
}

// frozenBytesSafe adds a tail-relative bound to its trimmed base. The
// sum is the absolute checkpoint.
func frozenBytesSafe(trimmed, tailBound int) int {
	if tailBound < 0 {
		tailBound = 0
	}
	return trimmed + tailBound
}
