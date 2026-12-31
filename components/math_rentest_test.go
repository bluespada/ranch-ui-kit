package components

import (
	"github.com/bluespada/ranch-ui-kit/components/markdown"
	"github.com/bluespada/ranch/pkg/rentest"
	"strings"
	"testing"
)

func TestShouldRenderMathEnvironmentsWhenPaintedViaRentest(t *testing.T) {
	doc := &Markdown{Content: "$$\\begin{pmatrix} 1 & 22 \\\\ 333 & 4 \\end{pmatrix}$$"}
	_ = markdown.MermaidOff
	h := rentest.Render(t, doc.Static(40), rentest.Size{Width: 40, Height: 6})
	defer h.Close()
	text := h.Text()
	if !strings.Contains(text, "⎛1") || !strings.Contains(text, "⎝333") {
		t.Fatalf("screen=%q want anchored pmatrix rows", text)
	}
}
func TestShouldRenderTextModeHyphenWhenPaintedViaRentest(t *testing.T) {
	doc := &Markdown{Content: "$\\text{x-ray}$ and $a - b$"}
	h := rentest.Render(t, doc.Static(40), rentest.Size{Width: 40, Height: 4})
	defer h.Close()
	text := h.Text()
	if !strings.Contains(text, "x-ray") {
		t.Fatalf("screen=%q want hyphen preserved in text mode", text)
	}
	if !strings.Contains(text, "a − b") {
		t.Fatalf("screen=%q want minus in math mode", text)
	}
}
func TestShouldRenderSpecialAlphabetWhenPaintedViaRentest(t *testing.T) {
	doc := &Markdown{Content: "$\\mathbb{R}^n \\mathfrak{g}$"}
	h := rentest.Render(t, doc.Static(40), rentest.Size{Width: 40, Height: 4})
	defer h.Close()
	text := h.Text()
	if !strings.Contains(text, "ℝⁿ") || !strings.Contains(text, "𝔤") {
		t.Fatalf("screen=%q want special alphabet codepoints", text)
	}
}
