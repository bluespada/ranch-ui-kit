package components

import "testing"

func TestCellWidthPolicy(t *testing.T) {
	cases := []struct {
		r           rune
		narrow, wid int
	}{
		{'a', 1, 1},
		{'□', 1, 2}, // U+25A1 ambiguous
		{'▣', 1, 2}, // U+25A3 ambiguous
		{'☐', 1, 1}, // U+2610 narrow
		{'☑', 1, 1}, // U+2611 narrow
		{'☒', 1, 1}, // U+2612 narrow
		{'•', 1, 2}, // U+2022 ambiguous
		{'›', 1, 1}, // U+203A narrow
		{'日', 2, 2}, // East Asian wide
		{'\u0301', 0, 0},
	}
	for _, tc := range cases {
		if got := CellWidth(tc.r, AmbiguousNarrow); got != tc.narrow {
			t.Errorf("CellWidth(%q, AmbiguousNarrow) = %d, want %d", tc.r, got, tc.narrow)
		}
		if got := CellWidth(tc.r, AmbiguousWide); got != tc.wid {
			t.Errorf("CellWidth(%q, AmbiguousWide) = %d, want %d", tc.r, got, tc.wid)
		}
	}
}

func TestTextWidthAndPad(t *testing.T) {
	const label = "□ Compact"
	if got := TextWidth(label, AmbiguousNarrow); got != 9 {
		t.Errorf("TextWidth(%q, narrow) = %d, want 9", label, got)
	}
	if got := TextWidth(label, AmbiguousWide); got != 10 {
		t.Errorf("TextWidth(%q, wide) = %d, want 10", label, got)
	}
	proxy := WidthProxy{Policy: AmbiguousWide}
	if got := proxy.PadRight(label, 12); got != label+"  " {
		t.Errorf("PadRight(%q, 12) = %q, want two spaces", label, got)
	}
	if got := proxy.PadRight("ab", 1); got != "a" {
		t.Errorf("PadRight(ab, 1) = %q, want a", got)
	}
	if got := proxy.PadRight("□ Compact", 9); got != "□ Compac" {
		t.Errorf("PadRight(%q, 9) = %q, want truncation to 9 cells", label, got)
	}
}
