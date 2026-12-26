package components

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/element"
)

// benchFrame is a headless cell grid for benchmarks: it accepts every write and
// reports a fixed size, so a benchmark measures the element, not a terminal.
type benchFrame struct {
	width, height int
}

// Set implements ranch.Frame.
func (f benchFrame) Set(x, y int, r rune, st ranch.Style) {}

// Size implements ranch.Frame.
func (f benchFrame) Size() ranch.Size {
	return ranch.Size{Width: f.width, Height: f.height}
}

// benchEnv is the geometry a benchmark element measures and paints in.
func benchEnv(width, height int) ranch.Env {
	size := ranch.Size{Width: width, Height: height}
	return ranch.Env{Terminal: size, Element: size}
}

// resetBenchPainter returns a painter over frame, reusing the previous
// painter's child storage like the runtime does between frames.
func resetBenchPainter(p *element.Painter, frame *benchFrame, width, height int) *element.Painter {
	frame.width, frame.height = width, height
	rect := ranch.Rect{Width: width, Height: height}
	return element.ResetPainter(p, frame, rect, benchEnv(width, height))
}

// BenchmarkTintedPaint measures one animation frame of a prefix effect,
// including its offscreen capture and per-cell transform, with the frame
// painter reused the way the runtime reuses it between frames.
func BenchmarkTintedPaint(b *testing.B) {
	effect := tinted{
		child:  ranch.Text{Child: "P"},
		effect: PrefixShimmerWave,
		phase:  0.5,
		style:  DefaultTextStyle(),
		cache:  &tintedCache{},
	}
	frame := &benchFrame{}
	painter := resetBenchPainter(nil, frame, 1, 1)
	effect.Paint(painter) // warm the capture cache and painter arena
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		painter = resetBenchPainter(painter, frame, 1, 1)
		effect.Paint(painter)
	}
}

// BenchmarkWordWrapWarmPaint measures painting a wrapped run whose Measure
// already warmed the shared wrap cache, the steady per-frame path.
func BenchmarkWordWrapWarmPaint(b *testing.B) {
	cells := cellsOf([]ranch.Span{{Text: strings.Repeat("word ", 40)}})
	wrap := wordWrap{cells: cells, cache: &wrapCache{}}
	wrap.Measure(ranch.Constraints{MaxWidth: 40})
	frame := &benchFrame{}
	painter := resetBenchPainter(nil, frame, 40, 10)
	wrap.Paint(painter)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		painter = resetBenchPainter(painter, frame, 40, 10)
		wrap.Paint(painter)
	}
}

// BenchmarkWordWrapColdPaint measures painting a wrapped run with no warm
// cache, the path a fresh wordWrap takes on every Paint.
func BenchmarkWordWrapColdPaint(b *testing.B) {
	cells := cellsOf([]ranch.Span{{Text: strings.Repeat("word ", 40)}})
	wrap := wordWrap{cells: cells}
	frame := &benchFrame{}
	painter := resetBenchPainter(nil, frame, 40, 10)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		painter = resetBenchPainter(painter, frame, 40, 10)
		wrap.Paint(painter)
	}
}

// BenchmarkWordWrapColdWrap measures the wrap pass itself, once per width.
func BenchmarkWordWrapColdWrap(b *testing.B) {
	cells := cellsOf([]ranch.Span{{Text: strings.Repeat("word ", 40)}})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = wrapCells(cells, 40)
	}
}

// BenchmarkTextFrame measures building one streamed Text frame.
func BenchmarkTextFrame(b *testing.B) {
	text := Text{Content: strings.Repeat("word ", 40)}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = text.Frame(500, 45)
	}
}

// BenchmarkMarkdownFrame measures one steady streamed markdown frame after the
// document is prepared and settled.
func BenchmarkMarkdownFrame(b *testing.B) {
	doc := &Markdown{Content: cacheSample}
	_ = doc.Static(60)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = doc.Frame(60, 100000, 450)
	}
}

// BenchmarkSpinnerMeasure measures building a spinner row for layout.
func BenchmarkSpinnerMeasure(b *testing.B) {
	spinner := Spinner{Label: "running"}
	constraints := ranch.Constraints{MaxWidth: 40}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = spinner.Measure(constraints)
	}
}
