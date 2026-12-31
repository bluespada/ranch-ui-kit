package mermaid

import (
	"fmt"
	"strings"
	"testing"
)

// Probe 3: wrapLabel with maxLines <= 0. Sole in-repo caller passes the
// maxLines const (4), width is clamped inside wrapLabel but maxLines is not.
func TestProbeWrapLabelMaxLines(t *testing.T) {
	long := strings.Repeat("word ", 30)
	for _, ml := range []int{0, -1, -5} {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("BUG: wrapLabel(maxLines=%d) panicked: %v", ml, r)
				}
			}()
			got := wrapLabel(long, 10, ml)
			t.Logf("wrapLabel(maxLines=%d) -> %d lines %q", ml, len(got), got)
			if len(got) == 0 {
				t.Errorf("BUG: wrapLabel(maxLines=%d) returned no lines for non-empty label", ml)
			}
		}()
	}
	// Control: the const path.
	got := wrapLabel(long, 10, maxLines)
	fmt.Printf("control maxLines=%d -> %d lines\n", maxLines, len(got))
}
