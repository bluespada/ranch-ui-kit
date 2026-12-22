package components

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
)

func TestGridAdaptsColumnCountToWidth(t *testing.T) {
	cells := make([]ranch.Element, 4)
	for i := range cells {
		cells[i] = ranch.Text{Child: "cell"}
	}
	grid := Grid{Children: cells, Columns: 4, MinWidth: 20, Gap: 2}
	if got := grid.Measure(ranch.Constraints{MaxWidth: 90}); got.Height != 1 {
		t.Fatalf("height at 90 = %d, want one row of four", got.Height)
	}
	if got := grid.Measure(ranch.Constraints{MaxWidth: 60}); got.Height != 2 {
		t.Fatalf("height at 60 = %d, want two rows of two", got.Height)
	}
	if got := grid.Measure(ranch.Constraints{MaxWidth: 30}); got.Height != 4 {
		t.Fatalf("height at 30 = %d, want four rows of one", got.Height)
	}
}

func TestGridPaintsEveryCell(t *testing.T) {
	cells := []ranch.Element{
		ranch.Text{Child: "one"},
		ranch.Text{Child: "two"},
		ranch.Text{Child: "three"},
	}
	screen := renderElement(t, Grid{Children: cells, Columns: 3, MinWidth: 8, Gap: 1})
	for _, want := range []string{"one", "two", "three"} {
		if !strings.Contains(screen, want) {
			t.Fatalf("screen = %q, want %q", screen, want)
		}
	}
}
