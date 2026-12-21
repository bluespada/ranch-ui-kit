package main

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/rentest"
)

func TestSpaceCyclesThemes(t *testing.T) {
	provider, app, err := newApp()
	if err != nil {
		t.Fatalf("newApp() error = %v", err)
	}
	h := rentest.Render(t, provider, rentest.Size{Width: 80, Height: 24})
	defer h.Close()
	if !h.WaitText("default (1/16)") {
		t.Fatalf("screen = %q, want the default theme", h.Text())
	}
	if !strings.Contains(h.Text(), "cupertino") {
		t.Fatalf("screen = %q, want the cupertino transition", h.Text())
	}
	app.OnKey(ranch.Key{Code: ranch.KeySpace})
	if !h.WaitText("tokyo-night (2/16)") {
		t.Fatalf("screen = %q, want the tokyo-night theme", h.Text())
	}
	app.OnKey(ranch.Key{Code: ranch.KeySpace})
	if !h.WaitText("catppuccin-mocha (3/16)") {
		t.Fatalf("screen = %q, want the catppuccin-mocha theme", h.Text())
	}
	for i := 0; i < 13; i++ {
		app.OnKey(ranch.Key{Code: ranch.KeySpace})
	}
	if !h.WaitText("daylight (16/16)") {
		t.Fatalf("screen = %q, want the daylight theme last", h.Text())
	}
	app.OnKey(ranch.Key{Code: ranch.KeySpace})
	if !h.WaitText("default (1/16)") {
		t.Fatalf("screen = %q, want space to wrap to the default theme", h.Text())
	}
}
