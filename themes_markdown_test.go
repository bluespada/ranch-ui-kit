package uikit

import (
	"testing"

	"github.com/bluespada/ranch"
)

func TestSchemeMarkdownTokensOverrideFallbacks(t *testing.T) {
	scheme := Scheme{
		Name: "test",
		Vars: Vars{
			"grey":    Ramp{1100: "#1A1B26"},
			"primary": Ramp{400: "#7AA2F7"},
			"gold":    Ramp{400: "#FFC400"},
		},
		Colors: map[string]string{
			ColorBackground:    "$grey.1100",
			ColorAccent:        "$primary.400",
			ColorHeading:       "$gold.400",
			ColorSyntaxKeyword: "$gold.400",
		},
	}
	resolved, err := scheme.Resolve()
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	md := resolved.Colors().Markdown
	if want := ranch.ColorHex("FFC400"); md.Headings[0] != want {
		t.Errorf("headings = %v, want %v", md.Headings[0], want)
	}
	if want := ranch.ColorHex("FFC400"); md.Syntax.Keyword != want {
		t.Errorf("syntax keyword = %v, want %v", md.Syntax.Keyword, want)
	}
	if want := ranch.ColorHex("7AA2F7"); md.Link != want {
		t.Errorf("link = %v, want the accent fallback %v", md.Link, want)
	}
}
