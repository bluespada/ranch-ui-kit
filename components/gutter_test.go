package components

import (
	"testing"

	"github.com/bluespada/ranch"
)

func TestRoleGlyphsAreSingleCell(t *testing.T) {
	for _, glyph := range []string{"›", "•"} {
		if w := ranch.StringWidth(glyph); w != 1 {
			t.Errorf("role glyph %q width = %d, want 1", glyph, w)
		}
	}
}

func TestGutterBuildsRoleGlyph(t *testing.T) {
	accent := ranch.ColorHex("7AA2F7")
	gutter := Gutter{Glyph: "›", Color: accent}
	text := gutter.text()
	if text.Child != "›" {
		t.Errorf("Gutter glyph = %q, want ›", text.Child)
	}
	if text.Style.Color != accent || !text.Style.Bold {
		t.Errorf("Gutter style = %+v, want bold accent", text.Style)
	}
	if size := gutter.Measure(ranch.Constraints{MaxWidth: 10}); size.Width != 1 {
		t.Errorf("Gutter width = %d, want 1", size.Width)
	}
}
