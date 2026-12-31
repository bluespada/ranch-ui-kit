package components

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
)

func TestMarkdownVisibleLinesSurvivesArenaGrowth(t *testing.T) {
	doc := &Markdown{Content: "short\n"}
	rendered := doc.ensure(60)
	if len(rendered.textMask[0]) != 1 {
		t.Fatalf("mask words = %d, want 1 for a short line", len(rendered.textMask[0]))
	}
	// Simulate the renderer overwriting the shared span arena: the
	// snapshot's line now decodes past the end of its bitset.
	rendered.spans[0] = []ranch.Span{{Text: strings.Repeat("x", 65)}}
	for tMs := 0; tMs <= 20*DefaultFrameMs; tMs += DefaultFrameMs {
		doc.visibleLinesAt(rendered, float64(tMs), 45)
	}
	doc.settledSpans(rendered, 0, doc.streamAt(0, 45, rendered.totalAnim), rendered.textStart[0])
}
