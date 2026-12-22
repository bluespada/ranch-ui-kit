package components

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
)

func TestCardDrawsHeaderBodyAndFooter(t *testing.T) {
	card := Card{
		Width: 30,
		Children: []ranch.Element{
			CardHeader{Title: "Issues", Meta: "3 unresolved"},
			CardBody{Content: ranch.Text{Child: "body line"}},
			CardFooter{Text: "footer", Meta: "now"},
		},
	}
	screen := renderElement(t, card)
	for _, want := range []string{"╭", "╮", "Issues", "3 unresolved", "body line", "footer", "now"} {
		if !strings.Contains(screen, want) {
			t.Fatalf("screen = %q, want %q", screen, want)
		}
	}
}

func TestCardSquareShapeUsesSquareCorners(t *testing.T) {
	card := Card{Shape: CardShapeSquare, Children: []ranch.Element{ranch.Text{Child: "x"}}}
	screen := renderElement(t, card)
	if !strings.Contains(screen, "┌") || strings.Contains(screen, "╭") {
		t.Fatalf("screen = %q, want square corners only", screen)
	}
}
