package main

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/rentest"
)

// signIn renders the app and opens the dashboard with the given credentials.
func signIn(t *testing.T) (*rentest.Handle, *App) {
	t.Helper()
	provider, app, err := newApp()
	if err != nil {
		t.Fatalf("newApp() error = %v", err)
	}
	h := rentest.Render(t, provider, rentest.Size{Width: 120, Height: 40})
	t.Cleanup(h.Close)
	if !h.WaitText("Sign in to your senter workspace.") {
		t.Fatalf("screen = %q, want the login screen", h.Text())
	}
	h.Type("admin")
	h.Key(ranch.KeyTab)
	h.Type("secret")
	h.Key(ranch.KeyEnter)
	if !h.WaitText("Issues") {
		t.Fatalf("screen = %q, want the dashboard after sign in", h.Text())
	}
	return h, app
}

func TestDashboardLoginError(t *testing.T) {
	provider, _, err := newApp()
	if err != nil {
		t.Fatalf("newApp() error = %v", err)
	}
	h := rentest.Render(t, provider, rentest.Size{Width: 90, Height: 30})
	defer h.Close()
	if !h.WaitText("Show password") {
		t.Fatalf("screen = %q, want the login card", h.Text())
	}
	h.Key(ranch.KeyEnter)
	if !h.WaitText("Enter a username and password") {
		t.Fatalf("screen = %q, want the login error", h.Text())
	}
}

func TestDashboardPagesAndNavigation(t *testing.T) {
	h, _ := signIn(t)
	for _, want := range []string{"senter", "Issues", "Events", "Users affected", "WEB-7K2"} {
		if !h.WaitText(want) {
			t.Fatalf("screen = %q, want %q on the issues page", h.Text(), want)
		}
	}
	h.Key(ranch.KeyDown)
	if !h.WaitText("Slowest endpoints") {
		t.Fatalf("screen = %q, want the performance page after Down", h.Text())
	}
	h.Key(ranch.KeyDown)
	if !h.WaitText("Recent releases") {
		t.Fatalf("screen = %q, want the releases page after Down", h.Text())
	}
}

func TestDashboardIssueDialogAndResolve(t *testing.T) {
	h, app := signIn(t)
	if !h.WaitText("WEB-7K2") {
		t.Fatalf("screen = %q, want the issues table", h.Text())
	}
	h.Key(ranch.KeyTab)
	h.Key(ranch.KeyTab)
	if !h.WaitText("focus table") {
		t.Fatalf("screen = %q, want focus on the table", h.Text())
	}
	h.Key(ranch.KeyDown)
	h.Key(ranch.KeyEnter)
	if !h.WaitText("Resolve") {
		t.Fatalf("screen = %q, want the issue dialog", h.Text())
	}
	if !strings.Contains(h.Text(), "WEB-4A9") {
		t.Fatalf("screen = %q, want the selected issue in the dialog", h.Text())
	}
	before := h.Frames()
	h.Key(ranch.KeyRight)
	// Wait for the choice and the frame that repaints the dialog with it, so
	// the Enter key cannot land on the previous selection under load.
	if !h.WaitFor(func() bool {
		return app.state.Get().Choice == 1 && h.Frames() > before
	}) {
		t.Fatalf("choice did not move after Right; screen = %q", h.Text())
	}
	h.Key(ranch.KeyEnter)
	if !h.WaitText("Marked resolved: WEB-4A9") {
		t.Fatalf("screen = %q, want the resolve toast", h.Text())
	}
}

func TestDashboardRefreshAndLogout(t *testing.T) {
	h, _ := signIn(t)
	h.Key('r')
	if !h.WaitText("Refreshed 1 time(s)") {
		t.Fatalf("screen = %q, want the refresh toast", h.Text())
	}
	h.Key('l')
	if !h.WaitText("Sign in to your senter workspace.") {
		t.Fatalf("screen = %q, want the login screen after logout", h.Text())
	}
}

func TestDashboardIssuesPaging(t *testing.T) {
	provider, _, err := newApp()
	if err != nil {
		t.Fatalf("newApp() error = %v", err)
	}
	h := rentest.Render(t, provider, rentest.Size{Width: 120, Height: 48})
	t.Cleanup(h.Close)
	if !h.WaitText("Sign in to your senter workspace.") {
		t.Fatalf("screen = %q, want the login screen", h.Text())
	}
	h.Type("admin")
	h.Key(ranch.KeyTab)
	h.Type("secret")
	h.Key(ranch.KeyEnter)
	if !h.WaitText("1-4 of 6") {
		t.Fatalf("screen = %q, want the first page of issues", h.Text())
	}
	h.Key(ranch.KeyTab)
	h.Key(ranch.KeyTab)
	if !h.WaitText("focus table") {
		t.Fatalf("screen = %q, want focus on the table", h.Text())
	}
	h.Key(ranch.KeyRight)
	if !h.WaitText("5-6 of 6") {
		t.Fatalf("screen = %q, want the second page of issues", h.Text())
	}
	h.Key(ranch.KeyLeft)
	if !h.WaitText("1-4 of 6") {
		t.Fatalf("screen = %q, want the first page again", h.Text())
	}
}
