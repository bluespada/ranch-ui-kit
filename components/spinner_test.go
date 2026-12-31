package components

import (
	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/element"
	"testing"
)

func TestShouldMeasureSpinnerWithoutAllocatingWhenSteady(t *testing.T) {
	s := Spinner{Label: "running"}
	if got := testing.AllocsPerRun(10, func() { _ = s.Measure(ranch.Constraints{MaxWidth: 40}) }); got != 0 {
		t.Fatalf("allocs=%v want 0", got)
	}
}

func TestShouldMatchBoxMeasureForEverySpinnerWidth(t *testing.T) {
	cases := []Spinner{
		{},
		{Finished: true},
		{Label: "done", Finished: true},
		{Label: "a b c"},
		{Label: "running"},
		{Label: "word word word"},
		{Label: "你好世界"},
		{Label: "a\nb"},
		{Label: "ab\tcd"},
	}
	for _, s := range cases {
		for _, w := range []int{0, 1, 2, 3, 4, 5, 6, 9, 40} {
			want := s.tree().Measure(ranch.Constraints{MaxWidth: w})
			if got := s.Measure(ranch.Constraints{MaxWidth: w}); got != want {
				t.Fatalf("spinner=%+v width=%d got %v want %v", s, w, got, want)
			}
		}
		for _, h := range []int{1, 2} {
			want := s.tree().Measure(ranch.Constraints{MaxWidth: 40, MaxHeight: h})
			if got := s.Measure(ranch.Constraints{MaxWidth: 40, MaxHeight: h}); got != want {
				t.Fatalf("spinner=%+v height=%d got %v want %v", s, h, got, want)
			}
		}
	}
}

type captureCell struct {
	r  rune
	st ranch.Style
}

type captureFrame struct {
	w, h  int
	cells map[[2]int]captureCell
}

func (f *captureFrame) Set(x, y int, r rune, st ranch.Style) {
	f.cells[[2]int{x, y}] = captureCell{r: r, st: st}
}

func (f captureFrame) Size() ranch.Size { return ranch.Size{Width: f.w, Height: f.h} }

func paintCells(t *testing.T, elem ranch.Element, w, h int) map[[2]int]captureCell {
	t.Helper()
	frame := &captureFrame{w: w, h: h, cells: map[[2]int]captureCell{}}
	rect := ranch.Rect{Width: w, Height: h}
	p := element.NewPainterIn(frame, rect, benchEnv(w, h))
	elem.Paint(p)
	return frame.cells
}

func TestShouldPaintSpinnerCellsIdenticalToTree(t *testing.T) {
	cases := []Spinner{
		{},
		{Label: "running"},
		{Label: "done", Finished: true},
		{Label: "aa bb cc"},
		{Finished: true},
	}
	for _, s := range cases {
		for _, size := range [][2]int{{40, 2}, {5, 3}, {3, 2}, {2, 1}, {1, 1}} {
			want := paintCells(t, s.tree(), size[0], size[1])
			got := paintCells(t, s, size[0], size[1])
			if len(got) != len(want) {
				t.Fatalf("spinner=%+v size=%v got %v cells want %v", s, size, got, want)
			}
			for pos, cell := range want {
				if got[pos] != cell {
					t.Fatalf("spinner=%+v size=%v cell %v got %+v want %+v", s, size, pos, got[pos], cell)
				}
			}
		}
	}
}

func TestShouldPaintSpinnerWithFewAllocsWhenSteady(t *testing.T) {
	s := Spinner{Label: "running"}
	frame := &benchFrame{}
	painter := resetBenchPainter(nil, frame, 40, 1)
	s.Paint(painter)
	if got := testing.AllocsPerRun(10, func() {
		p := resetBenchPainter(painter, frame, 40, 1)
		s.Paint(p)
	}); got > 6 {
		t.Fatalf("running paint allocs=%v want <=6", got)
	}
}

func TestShouldPaintFinishedSpinnerWithFewAllocsWhenSteady(t *testing.T) {
	s := Spinner{Label: "done", Finished: true}
	frame := &benchFrame{}
	painter := resetBenchPainter(nil, frame, 40, 1)
	s.Paint(painter)
	if got := testing.AllocsPerRun(10, func() {
		p := resetBenchPainter(painter, frame, 40, 1)
		s.Paint(p)
	}); got > 2 {
		t.Fatalf("finished paint allocs=%v want <=2", got)
	}
}
