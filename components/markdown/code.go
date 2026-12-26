// This file is code blocks: the lines a fenced or indented block emits, and the mermaid
// block that is recorded rather than rendered.
package markdown

import (
	"strings"

	"github.com/yuin/goldmark/ast"
	gtext "github.com/yuin/goldmark/text"

	"github.com/bluespada/ranch-ui-kit/components/markdown/mermaid"
)

// emitIndentedCode renders a four-space indented code block verbatim
// with the code block color and background. The displayed lines are
// tab-expanded; the recorded body stays as written, which is what a
// copy of the block hands back.
func (e *emitter) emitIndentedCode(n *ast.CodeBlock) {
	var body []string
	for i := 0; i < n.Lines().Len(); i++ {
		body = append(body, codeLine(n.Lines().At(i), e.src))
	}
	from := len(e.lines)
	e.lines = append(e.lines, e.verbatimCode(body)...)
	e.recordBlock("", body, from)
}

// emitFencedCode renders a fenced code block. An explicit info
// language highlights through chroma; a bare or unknown fence renders
// verbatim with the code color. Fence markers and the info string
// stay hidden in both cases, like a code block. The displayed
// lines are tab-expanded so the indentation chroma's text tokens carry
// becomes real cells; the recorded body stays as written.
func (e *emitter) emitFencedCode(n *ast.FencedCodeBlock) {
	info := ""
	if n.Info != nil {
		info = strings.TrimSpace(string(n.Info.Segment.Value(e.src)))
	}
	lang := firstWord(info)
	var body []string
	for i := 0; i < n.Lines().Len(); i++ {
		body = append(body, codeLine(n.Lines().At(i), e.src))
	}
	if lang == mermaidBoxInfo {
		e.emitMermaid(body)
		return
	}
	display := expandTabsAll(body)
	highlighted, ok := e.highlight(lang, display, fenceClosed(n, e.src))
	if !ok {
		highlighted = e.verbatimCode(display)
	}
	from := len(e.lines)
	e.lines = append(e.lines, highlighted...)
	e.recordBlock(lang, body, from)
}

// fenceClosed reports whether a fence's closing marker has arrived. goldmark
// synthesizes a block end at end-of-input even for an unterminated fence, so the
// block is closed exactly when its source range extends past the last body line,
// which is where the closing fence sits. An open fence takes the incremental
// highlight path; a closed one is tokenized whole and cached.
func fenceClosed(n *ast.FencedCodeBlock, src []byte) bool {
	if n.Lines().Len() == 0 {
		return true
	}
	last := n.Lines().At(n.Lines().Len() - 1)
	// A body line's segment carries its own trailing newline, so its Stop offset is
	// exactly the start of the line below it, which is where the closing marker sits.
	// The marker ends the block on that one line: a body with anything else there is
	// still open, and a body whose end is the end of the source has no marker at all.
	if last.Stop >= len(src) {
		return false
	}
	body := strings.TrimLeft(string(src[last.Stop:lineEnd(src, last.Stop)]), " \t")
	return isFenceLine(body)
}

// lineEnd reports the index one past the next newline at or after i, or the end
// of src. It bounds the one line fenceClosed inspects.
func lineEnd(src []byte, i int) int {
	for j := i; j < len(src); j++ {
		if src[j] == '\n' {
			return j
		}
	}
	return len(src)
}

// recordBlock notes the rendered line range a code body produced. A body
// with no lines records nothing: there is nothing to copy.
func (e *emitter) recordBlock(info string, body []string, from int) {
	if to := len(e.lines); to > from {
		e.blocks = append(e.blocks, CodeBlock{Info: info, Body: strings.Join(body, "\n"), From: from, To: to})
	}
}

// verbatimCode paints a code body line by line with the code color,
// the path a bare or unknown fence takes.
func (e *emitter) verbatimCode(body []string) []styledLine {
	out := make([]styledLine, 0, len(body))
	for _, ln := range body {
		out = append(out, plainStyledLine(ExpandTabs(ln), e.resolved.codeBlock))
	}
	return out
}

// codeLine reads one source line of a code block with its trailing
// newline removed, so a code line is exactly one display line.
func codeLine(seg gtext.Segment, src []byte) string {
	return strings.TrimRight(string(seg.Value(src)), "\n")
}

// mermaidInfo is the language a copied diagram block reports, so a drag
// over the art hands back the source that drew it.
const mermaidInfo = "mermaid"

// emitMermaid draws a claimed mermaid fence. The diagram renderer owns
// the whole block: it draws Unicode art for a diagram it understands and
// keeps the source in a framed box otherwise, including the too-wide and
// over-cap cases. A blank body falls back to a code block.
func (e *emitter) emitMermaid(body []string) {
	art, ok := mermaid.Render(strings.Join(body, "\n"), e.resolved.diagram, e.width)
	if !ok {
		from := len(e.lines)
		e.lines = append(e.lines, e.verbatimCode(body)...)
		e.recordBlock("", body, from)
		return
	}
	from := len(e.lines)
	for _, ln := range art.Lines {
		e.lines = append(e.lines, styledLineFromMermaid(ln))
	}
	e.markFixed(from)
	e.recordBlock(mermaidInfo, body, from)
}

// styledLineFromMermaid turns one structured diagram line into the styled
// line the emitter stores.
func styledLineFromMermaid(runs []mermaid.Run) styledLine {
	if len(runs) == 0 {
		return styledLine{}
	}
	spans := make([]lineSpan, 0, len(runs))
	var plain strings.Builder
	for _, run := range runs {
		if run.Text == "" {
			continue
		}
		spans = append(spans, lineSpan{text: run.Text, style: styleRun{st: run.Style}})
		plain.WriteString(run.Text)
	}
	if len(spans) == 0 {
		return styledLine{}
	}
	if len(spans) == 1 {
		return styledLine{spans: spans, plain: spans[0].text}
	}
	return styledLine{spans: spans, plain: plain.String()}
}

// firstWord returns the first whitespace-delimited word of an info
// string, lowercased for language lookup.
func firstWord(info string) string {
	info = strings.TrimSpace(info)
	if info == "" {
		return ""
	}
	if i := strings.IndexAny(info, " \t"); i >= 0 {
		info = info[:i]
	}
	return strings.ToLower(info)
}
