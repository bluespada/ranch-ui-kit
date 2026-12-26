package chart

import (
	"testing"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/element"
)

// benchFrame is a headless cell grid for benchmarks: it accepts every write and
// reports a fixed size.
type benchFrame struct {
	width, height int
}

// Set implements ranch.Frame.
func (f benchFrame) Set(x, y int, r rune, st ranch.Style) {}

// Size implements ranch.Frame.
func (f benchFrame) Size() ranch.Size {
	return ranch.Size{Width: f.width, Height: f.height}
}

// BenchmarkDonutPaint measures one painted donut frame, including its per-pixel
// braille grid.
func BenchmarkDonutPaint(b *testing.B) {
	donut := Donut{
		Width:  12,
		Height: 6,
		Slices: []Slice{
			{Label: "a", Value: 3},
			{Label: "b", Value: 1},
		},
	}
	frame := &benchFrame{width: 12, height: 6}
	painter := ranch.NewPainter(frame, ranch.Rect{Width: 12, Height: 6})
	env := ranch.Env{Terminal: ranch.Size{Width: 12, Height: 6}, Element: ranch.Size{Width: 12, Height: 6}}
	donut.Paint(painter)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		painter = element.ResetPainter(painter, frame, ranch.Rect{Width: 12, Height: 6}, env)
		donut.Paint(painter)
	}
}
