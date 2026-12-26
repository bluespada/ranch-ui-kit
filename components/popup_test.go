package components

import (
	"strings"
	"testing"
	"time"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/rentest"
)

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
	if _, ok := provider.Wrap(child).(toastLayer); ok {
		t.Fatal("Wrap kept the toast layer after the last toast expired")
	}
}

func TestToastShowsOverAFullHeightPage(t *testing.T) {
	provider := NewToastProvider(ToastBottomRight, time.Second)
	provider.Show(Toast{Message: "Saved"})
	screen := renderElement(t, provider.Wrap(ranch.Box{
		Style:    ranch.BoxStyle{Width: 40, Height: 8},
		Children: []ranch.Element{ranch.Text{Child: "page"}},
	}))
	if !strings.Contains(screen, "Saved") {
		t.Fatalf("screen = %q, want the toast over a full-height page", screen)
	}
}

type toastPageApp struct {
	provider *ToastProvider
}

func (a toastPageApp) Render() ranch.Element {
	return a.provider.Wrap(ranch.Box{
		Style:    ranch.BoxStyle{Width: 40, Height: 8},
		Children: []ranch.Element{ranch.Text{Child: "page"}},
	})
}

func TestToastWakesOverAFullHeightPage(t *testing.T) {
	provider := NewToastProvider(ToastBottomRight, time.Second)
	h := rentest.Render(t, toastPageApp{provider: provider}, rentest.Size{Width: 40, Height: 8})
	defer h.Close()
	if !h.WaitText("page") {
		t.Fatalf("screen = %q, want the page", h.Text())
	}
	provider.Show(Toast{Message: "Saved"})
	if !h.WaitText("Saved") {
		t.Fatalf("screen = %q, want the toast", h.Text())
	}
	time.Sleep(100 * time.Millisecond)
	before := h.Frames()
	time.Sleep(200 * time.Millisecond)
	if after := h.Frames(); after != before {
		t.Fatalf("frames grew from %d to %d, want the toast layer idle until expiry", before, after)
	}
}

type toastApp struct {
	provider *ToastProvider
}

func (a toastApp) Render() ranch.Element {
	return a.provider.Wrap(ranch.Text{Child: "page"})
}

func TestToastShowFromWorkerWakesFrame(t *testing.T) {
	provider := NewToastProvider(ToastBottomRight, time.Second)
	h := rentest.Render(t, toastApp{provider: provider}, rentest.Size{Width: 40, Height: 6})
	defer h.Close()
	if !h.WaitFor(func() bool { return strings.Contains(h.Text(), "page") }) {
		t.Fatalf("screen = %q, want the page", h.Text())
	}
	ranch.Go(func() { provider.Show(Toast{Message: "Email saved"}) })
	if !h.WaitFor(func() bool { return strings.Contains(h.Text(), "Email saved") }) {
		t.Fatalf("screen = %q, want the toast after Show from a worker", h.Text())
	}
}
