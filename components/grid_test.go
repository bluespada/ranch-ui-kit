package components

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
)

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
