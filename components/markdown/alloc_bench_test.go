package markdown

import (
	"strings"
	"testing"
)

const benchDelta = "Paragraph text that wraps a little at eighty cells for the benchmark.\n\n"

// BenchmarkStreamDelta measures one streamed delta against a growing document:
// the append plus the tail render that reuses the frozen head.
func BenchmarkStreamDelta(b *testing.B) {
	r, err := New(StyleBagFromPalette(Palette{}), MermaidOff, false)
	if err != nil {
		b.Fatal(err)
	}
	var doc strings.Builder
	for i := 0; i < 200; i++ {
		doc.WriteString(benchDelta)
	}
	doc.WriteString(benchDelta)
	r.RenderOutput(doc.String(), 80)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		doc.WriteString(benchDelta)
		_ = r.RenderOutput(doc.String(), 80)
	}
}
