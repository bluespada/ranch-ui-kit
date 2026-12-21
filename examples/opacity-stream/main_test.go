package main

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/rentest"
)

func TestStreamDrawsText(t *testing.T) {
	h := rentest.Render(t, NewApp(), rentest.Size{Width: 80, Height: 24})
	defer h.Close()
	if !h.WaitFor(func() bool {
		text := h.Text()
		return strings.Contains(text, "t/s") && strings.Contains(text, "Lorem ipsum")
	}) {
		t.Fatalf("screen = %q, want stream row and text", h.Text())
	}
}

func TestSpaceCyclesSpeed(t *testing.T) {
	app := NewApp()
	h := rentest.Render(t, app, rentest.Size{Width: 80, Height: 24})
	defer h.Close()
	if !h.WaitText("45 t/s") {
		t.Fatalf("screen = %q, want the 45 t/s speed", h.Text())
	}
	for _, want := range []string{"450 t/s", "1500 t/s", "45 t/s"} {
		app.OnKey(ranch.Key{Code: ranch.KeySpace})
		if !h.WaitText(want) {
			t.Fatalf("screen = %q, want %s", h.Text(), want)
		}
	}
}
