package main

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit"
	"github.com/bluespada/ranch-ui-kit/themes"
	"github.com/bluespada/ranch/pkg/rentest"
)

func renderStream(t *testing.T) (*rentest.Handle, *App) {
	t.Helper()
	app := NewApp()
	provider, err := uikit.MaterialKit(app, uikit.Options{
		Themes:       themes.All(),
		DefaultTheme: "default",
	})
	if err != nil {
		t.Fatalf("MaterialKit() error = %v", err)
	}
	list := provider.Themes()
	app.names = make([]string, len(list))
	for i, theme := range list {
		app.names[i] = theme.Name()
	}
	h := rentest.Render(t, provider, rentest.Size{Width: 90, Height: 60})
	t.Cleanup(h.Close)
	return h, app
}

func TestMarkdownStreamRendersDocument(t *testing.T) {
	h, _ := renderStream(t)
	if !h.WaitText("markdown-stream") {
		t.Fatalf("screen = %q, want the header", h.Text())
	}
	if !h.WaitText("45 t/s") {
		t.Fatalf("screen = %q, want the starting speed label", h.Text())
	}
	// Space must reach the application through real key routing while the
	// stream animates, so the speed change happens live.
	h.Key(ranch.KeySpace)
	if !h.WaitFor(func() bool { return strings.Contains(h.Text(), "450 t/s") }) {
		t.Fatalf("screen = %q, want the speed to advance to 450 t/s after space", h.Text())
	}
}

func TestMarkdownStreamCyclesTheme(t *testing.T) {
	h, app := renderStream(t)
	if !h.WaitText("default (1/15)") {
		t.Fatalf("screen = %q, want the default theme label", h.Text())
	}
	app.OnKey(ranch.Key{Code: 't'})
	if !h.WaitText("tokyo-night (2/15)") {
		t.Fatalf("screen = %q, want the tokyo-night theme after t", h.Text())
	}
}

func TestMarkdownStreamCyclesAnimation(t *testing.T) {
	h, app := renderStream(t)
	if !h.WaitText("opacity") {
		t.Fatalf("screen = %q, want the opacity animation label", h.Text())
	}
	app.OnKey(ranch.Key{Code: ranch.KeyTab})
	if !h.WaitText("glitch") {
		t.Fatalf("screen = %q, want the glitch animation after tab", h.Text())
	}
}
