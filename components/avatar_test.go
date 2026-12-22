package components

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/bluespada/ranch"
)

func TestAvatarDerivesInitials(t *testing.T) {
	screen := renderElement(t, Avatar{Name: "Ada Lovelace"})
	if !strings.Contains(screen, "AL") {
		t.Fatalf("screen = %q, want the derived initials AL", screen)
	}
}

func TestAvatarUsesExplicitInitials(t *testing.T) {
	screen := renderElement(t, Avatar{Name: "admin", Initials: "AD", Size: 4})
	if !strings.Contains(screen, "AD") {
		t.Fatalf("screen = %q, want the explicit initials AD", screen)
	}
}

func TestAvatarImageFillsTheSquare(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{R: 200, G: 120, B: 60, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode() error = %v", err)
	}
	avatar := Avatar{Source: ranch.ImageBytes(buf.Bytes()), Size: 2}
	if got := avatar.Measure(ranch.Constraints{}); got.Width != 4 || got.Height != 2 {
		t.Fatalf("Measure() = %dx%d, want 4x2", got.Width, got.Height)
	}
}
