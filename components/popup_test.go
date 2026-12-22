package components

import (
	"strings"
	"testing"
	"time"

	"github.com/bluespada/ranch"
)

func TestDialogKeysMoveAndConfirm(t *testing.T) {
	selected := 0
	chosen := -1
	cancelled := false
	dialog := Dialog{
		Title:    "Reset form?",
		Message:  "This clears the form.",
		Actions:  []string{"Cancel", "Reset"},
		Selected: selected,
		OnChange: func(index int) { selected = index },
		OnSelect: func(index int) { chosen = index },
		OnCancel: func() { cancelled = true },
	}
	if !dialog.OnKey(ranch.Key{Code: ranch.KeyRight}) || selected != 1 {
		t.Fatalf("Right moved the selection to %d, want 1", selected)
	}
	if !dialog.OnKey(ranch.Key{Code: ranch.KeyLeft}) || selected != 0 {
		t.Fatalf("Left moved the selection to %d, want 0", selected)
	}
	dialog.Selected = 1
	if !dialog.OnKey(ranch.Key{Code: ranch.KeyEnter}) || chosen != 1 {
		t.Fatalf("Enter chose %d, want 1", chosen)
	}
	if !dialog.OnKey(ranch.Key{Code: ranch.KeyEsc}) || !cancelled {
		t.Fatal("Esc did not cancel the dialog")
	}
}

func TestDialogRendersActions(t *testing.T) {
	dialog := Dialog{
		Title:    "Reset form?",
		Message:  "This clears the form.",
		Actions:  []string{"Cancel", "Reset"},
		Selected: 1,
	}
	screen := renderElement(t, dialog)
	for _, want := range []string{"Reset form?", "This clears the form.", "Cancel", "Reset"} {
		if !strings.Contains(screen, want) {
			t.Fatalf("screen = %q, want %q", screen, want)
		}
	}
}

func TestToastProviderShowsAndHides(t *testing.T) {
	provider := NewToastProvider(ToastBottomRight, 80*time.Millisecond)
	child := ranch.Text{Child: "page"}
	provider.Show(Toast{Message: "Email saved", Glyph: "✓"})
	if screen := renderElement(t, provider.Wrap(child)); !strings.Contains(screen, "Email saved") {
		t.Fatalf("screen = %q, want the toast text over the child", screen)
	}
	time.Sleep(150 * time.Millisecond)
	if _, ok := provider.Wrap(child).(*Tick); ok {
		t.Fatal("Wrap returned a frame clock after the last toast expired")
	}
}
