package mermaid

import (
	"strings"

	"github.com/bluespada/ranch/pkg/style"
)

// fallback draws a diagram that could not be rendered: the source in a
// rounded box labelled with the diagram type, plus a note under the box
// when the width was the reason.
func fallback(src string, styles Styles, maxWidth int, tooWide bool) Art {
	title := " mermaid: " + firstWordDiag(src) + " "
	limit := 0
	if maxWidth > 0 {
		limit = max(maxWidth-4, 8)
	}
	var body []string
	started := false
	for _, line := range strings.Split(src, "\n") {
		line = strings.TrimRight(line, " \t")
		if !started {
			if line == "" {
				continue
			}
			started = true
		}
		body = append(body, chunkLine(line, limit)...)
	}
	contentW := labelWidth(title)
	for _, line := range body {
		contentW = max(contentW, labelWidth(line))
	}
	inner := contentW + 2

	border := styles.Border
	titleStyle := styles.Title
	textStyle := styles.NodeText

	lines := make([][]Run, 0, len(body)+3)
	plain := make([]string, 0, len(body)+3)

	tail := strings.Repeat("─", max(inner-labelWidth(title), 0))
	top := appendRun(nil, border, "╭")
	top = appendRun(top, titleStyle, title)
	top = appendRun(top, border, tail+"╮")
	lines = append(lines, top)
	plain = append(plain, "╭"+title+tail+"╮")

	for _, line := range body {
		pad := strings.Repeat(" ", max(contentW-labelWidth(line), 0))
		row := appendRun(nil, border, "│ ")
		row = appendRun(row, textStyle, line)
		row = appendRun(row, border, pad+" │")
		lines = append(lines, row)
		plain = append(plain, "│ "+line+pad+" │")
	}

	bottom := "╰" + strings.Repeat("─", inner) + "╯"
	lines = append(lines, appendRun(nil, border, bottom))
	plain = append(plain, bottom)

	if tooWide {
		hint := border
		hint.Attrs |= style.Italic
		for _, chunk := range wrapWords(tooWideHint, maxWidth) {
			lines = append(lines, appendRun(nil, hint, chunk))
			plain = append(plain, chunk)
		}
	}
	return Art{Lines: lines, Plain: plain}
}

// chunkLine hard-splits one line to a limit, or returns it unchanged
// when there is no limit. A limit of zero or less means uncapped.
func chunkLine(line string, limit int) []string {
	if limit <= 0 || labelWidth(line) <= limit {
		return []string{line}
	}
	var out []string
	var cur strings.Builder
	curW := 0
	for _, r := range line {
		cw := max(charWidth(r), 1)
		if curW+cw > limit && cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
			curW = 0
		}
		cur.WriteRune(r)
		curW += cw
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

// wrapWords folds text to a limit on spaces, then hard-splits anything
// still too wide. A limit of zero or less returns the text unchanged.
func wrapWords(text string, limit int) []string {
	if limit <= 0 {
		return []string{text}
	}
	var lines []string
	var cur strings.Builder
	for _, word := range strings.Fields(text) {
		switch {
		case cur.Len() == 0:
			cur.WriteString(word)
		case labelWidth(cur.String())+1+labelWidth(word) <= limit:
			cur.WriteString(" ")
			cur.WriteString(word)
		default:
			lines = append(lines, cur.String())
			cur.Reset()
			cur.WriteString(word)
		}
	}
	if cur.Len() > 0 {
		lines = append(lines, cur.String())
	}
	var out []string
	for _, line := range lines {
		out = append(out, chunkLine(line, limit)...)
	}
	return out
}
