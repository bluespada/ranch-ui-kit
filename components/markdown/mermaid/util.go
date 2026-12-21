package mermaid

// abs returns the absolute value of n.
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// ceilDiv divides a by b, rounding up. The callers pass a positive b.
func ceilDiv(a, b int) int {
	if a <= 0 {
		return 0
	}
	return (a + b - 1) / b
}

// reverseInts reverses a slice in place.
func reverseInts(xs []int) {
	for i, j := 0, len(xs)-1; i < j; i, j = i+1, j-1 {
		xs[i], xs[j] = xs[j], xs[i]
	}
}

// roundToInt rounds a coordinate to the nearest whole cell, away from
// zero on a half, and never below zero.
func roundToInt(v float64) int {
	if v <= 0 {
		return 0
	}
	return int(v + 0.5)
}

// trackSlot is one span's assigned track.
type trackSlot struct {
	idx  int
	slot int
}

// keyedItem is one node with the barycenter key it sorts by.
type keyedItem struct {
	key float64
	v   int
}

// itoa renders a small non-negative int for tests and diagnostics.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf []byte
	for n > 0 {
		buf = append([]byte{byte('0' + n%10)}, buf...)
		n /= 10
	}
	return string(buf)
}
