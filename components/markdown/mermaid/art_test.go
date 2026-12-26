package mermaid

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
)

func TestRenderReturnsStructuredStyledRuns(t *testing.T) {
	border := ranch.Style{Fg: ranch.ColorHex("FF0000")}
	node := ranch.Style{Fg: ranch.ColorHex("00FF00")}
	art, ok := Render("flowchart LR\n    A[Input] --> B[Parse]\n", Styles{Border: border, NodeText: node}, 80)
	if !ok {
		t.Fatal("Render() ok = false, want a diagram")
	}
	if len(art.Lines) == 0 {
		t.Fatal("Render() returned no lines")
	}
	if len(art.Lines) != len(art.Plain) {
		t.Fatalf("lines = %d, plain = %d, want equal counts", len(art.Lines), len(art.Plain))
	}
	var sawBorder, sawNode bool
	for i, line := range art.Lines {
		var plain strings.Builder
		for _, run := range line {
			if strings.Contains(run.Text, "\x1b") {
				t.Fatalf("run text %q carries an escape sequence", run.Text)
			}
			plain.WriteString(run.Text)
			if run.Style.Fg == border.Fg {
				sawBorder = true
			}
			if run.Style.Fg == node.Fg {
				sawNode = true
			}
		}
		if plain.String() != art.Plain[i] {
			t.Fatalf("line %d runs = %q, plain = %q", i, plain.String(), art.Plain[i])
		}
	}
	if !sawBorder {
		t.Fatalf("lines = %q, want a border-styled run", art.Plain)
	}
	if !sawNode {
		t.Fatalf("lines = %q, want a node-text-styled run", art.Plain)
	}
}

func TestRenderFallbackReturnsStructuredRuns(t *testing.T) {
	border := ranch.Style{Fg: ranch.ColorHex("FF0000")}
	art, ok := Render("sequenceDiagram\n    Alice->>Bob: hi\n    loop too many", Styles{Border: border}, 4)
	if !ok {
		t.Fatal("Render() ok = false, want fallback art")
	}
	var sawBorder bool
	for _, line := range art.Lines {
		for _, run := range line {
			if run.Style.Fg == border.Fg {
				sawBorder = true
			}
		}
	}
	if !sawBorder {
		t.Fatalf("lines = %q, want a border-styled run", art.Plain)
	}
}
