package main

import (
	"testing"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/rentest"
)

func TestFormKitRendersAndTogglesControls(t *testing.T) {
	provider, _, err := newApp()
	if err != nil {
		t.Fatalf("newApp() error = %v", err)
	}
	h := rentest.Render(t, provider, rentest.Size{Width: 80, Height: 44})
	defer h.Close()
	if !h.WaitText("form-kit") {
		t.Fatalf("screen = %q, want the form-kit header", h.Text())
	}
	if !h.WaitText("☐  Subscribe") {
		t.Fatalf("screen = %q, want an unchecked Subscribe checkbox", h.Text())
	}
	if !h.WaitText("☑  Comfortable") {
		t.Fatalf("screen = %q, want the preset radio selection", h.Text())
	}
	if !h.WaitText("☒  Select all") {
		t.Fatalf("screen = %q, want the indeterminate Select all checkbox", h.Text())
	}
	if !h.WaitText("tab focus") || !h.WaitText("(underline)") {
		t.Fatalf("screen = %q, want the underline tab variant footer", h.Text())
	}
	// Tab moves focus from the tab bar to the email field, then to updates.
	h.Key(ranch.KeyTab)
	if !h.WaitText("focus email") {
		t.Fatalf("screen = %q, want focus on email", h.Text())
	}
	h.Key(ranch.KeyTab)
	if !h.WaitText("focus updates") {
		t.Fatalf("screen = %q, want focus on updates", h.Text())
	}
	h.Key(ranch.KeySpace)
	if !h.WaitText("☑  Subscribe") {
		t.Fatalf("screen = %q, want the checkbox checked after Space", h.Text())
	}
	h.Key(ranch.KeyTab)
	h.Key(ranch.KeySpace)
	if !h.WaitText("● Stream responses") {
		t.Fatalf("screen = %q, want the switch on after Space", h.Text())
	}
	h.Key('v')
	if !h.WaitText("(boxed)") {
		t.Fatalf("screen = %q, want v to switch the tab variant to boxed", h.Text())
	}
}

func TestFormKitEmailValidation(t *testing.T) {
	provider, _, err := newApp()
	if err != nil {
		t.Fatalf("newApp() error = %v", err)
	}
	h := rentest.Render(t, provider, rentest.Size{Width: 80, Height: 44})
	defer h.Close()
	if !h.WaitText("We only use it for receipts.") {
		t.Fatalf("screen = %q, want the email description", h.Text())
	}
	h.Key(ranch.KeyTab)
	if !h.WaitText("focus email") {
		t.Fatalf("screen = %q, want focus on email", h.Text())
	}
	h.Key(ranch.KeyEnter)
	if !h.WaitText("! enter a valid email address") {
		t.Fatalf("screen = %q, want the validation error", h.Text())
	}
	h.Type("me@example.com")
	h.Key(ranch.KeyEnter)
	if !h.WaitText("We only use it for receipts.") {
		t.Fatalf("screen = %q, want the error cleared after a valid address", h.Text())
	}
}

func TestFormKitShowcaseTab(t *testing.T) {
	provider, _, err := newApp()
	if err != nil {
		t.Fatalf("newApp() error = %v", err)
	}
	h := rentest.Render(t, provider, rentest.Size{Width: 110, Height: 44})
	defer h.Close()
	if !h.WaitText("Showcase") {
		t.Fatalf("screen = %q, want the Showcase tab", h.Text())
	}
	h.Key(ranch.KeyRight)
	h.Key(ranch.KeyRight)
	for _, want := range []string{"Spinner", "Badges", "Progress", "Collapsible", "Code", "Diff", "Tool call", "Empty state", "Panel"} {
		if !h.WaitText(want) {
			t.Fatalf("screen = %q, want the %s cell in the showcase grid", h.Text(), want)
		}
	}
}

func TestFormKitTreeTabNavigates(t *testing.T) {
	provider, _, err := newApp()
	if err != nil {
		t.Fatalf("newApp() error = %v", err)
	}
	h := rentest.Render(t, provider, rentest.Size{Width: 80, Height: 30})
	defer h.Close()
	if !h.WaitText("Form") {
		t.Fatalf("screen = %q, want the tab bar", h.Text())
	}
	h.Key(ranch.KeyRight)
	if !h.WaitText("Workspace") {
		t.Fatalf("screen = %q, want the tree tab after Right on the bar", h.Text())
	}
	h.Key(ranch.KeyTab)
	if !h.WaitText("focus tree") {
		t.Fatalf("screen = %q, want focus on the tree", h.Text())
	}
	if !h.WaitText("▾ examples") {
		t.Fatalf("screen = %q, want the examples node expanded", h.Text())
	}
	// theme-kit is selected; Left moves to its parent, Left again collapses.
	h.Key(ranch.KeyLeft)
	h.Key(ranch.KeyLeft)
	if !h.WaitText("▸ examples") {
		t.Fatalf("screen = %q, want the examples node collapsed", h.Text())
	}
}
