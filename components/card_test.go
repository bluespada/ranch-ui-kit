package components

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
)

func TestCardSquareShapeUsesSquareCorners(t *testing.T) {
	card := Card{Shape: CardShapeSquare, Children: []ranch.Element{ranch.Text{Child: "x"}}}
	screen := renderElement(t, card)
	if !strings.Contains(screen, "┌") || strings.Contains(screen, "╭") {
		t.Fatalf("screen = %q, want square corners only", screen)
	}
}
