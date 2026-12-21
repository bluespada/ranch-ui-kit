package components

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch/pkg/rentest"
)

func TestHintsDrawKeysAndLabels(t *testing.T) {
	hints := Hints{Items: []KeyHint{
		{Key: "space", Label: "theme"},
		{Key: "q", Label: "quit"},
	}}
	h := rentest.Render(t, hints, rentest.Size{Width: 40, Height: 3})
	defer h.Close()
	line := h.Lines()[0]
	for _, want := range []string{" space ", "theme", " q ", "quit"} {
		if !strings.Contains(line, want) {
			t.Fatalf("line = %q, want it to contain %q", line, want)
		}
	}
}

func TestHintsSkipsEmptyLabels(t *testing.T) {
	hints := Hints{Items: []KeyHint{{Key: "esc"}}}
	h := rentest.Render(t, hints, rentest.Size{Width: 20, Height: 3})
	defer h.Close()
	if got := strings.TrimRight(h.Lines()[0], " "); got != " esc" {
		t.Fatalf("line = %q, want just the key cap", got)
	}
}
