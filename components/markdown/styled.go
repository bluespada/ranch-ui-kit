// This file is the styled-string scan: what style and hyperlink are in force at a
// byte offset of a styled line.
//
// The inline pass writes escape sequences into the line it builds, so a line
// can end with an open style, an open hyperlink, or both. Cutting such a
// line leaves the escape open on one side and the text after the cut
// unstyled, which is what made a wrapped link lose its color and a link
// that spanned a break close on the wrong line.
package markdown

import (
	"strings"
)

// styleState is the style and the hyperlink in force at one point of a line.
type styleState struct {
	// sgr is the SGR sequence in force, and sgrOpen reports whether one is.
	sgr     string
	sgrOpen bool
	// osc is the OSC 8 hyperlink opener in force, and oscOpen reports
	// whether one is.
	osc     string
	oscOpen bool
}

// styledScan reports the state at increasing byte offsets of one styled line.
// The cuts in a line run left to right, so one forward cursor reads every
// byte once; rescanning from the start of the line at each cut costs time
// quadratic in the line length, which is what made one long unbroken
// paragraph expensive to stream.
type styledScan struct {
	line  string
	pos   int
	state styleState
}

// newStyledScan starts a scan of one styled line.
func newStyledScan(line string) *styledScan {
	return &styledScan{line: line}
}

// at advances to cut and reports the state in force there.
//
// A sequence counts once its terminator sits before cut, so a cut between
// two runs reports none. A sequence that ends exactly at the cut has not
// finished yet: the text after the cut is still inside it, and atText is
// the read that counts it.
func (s *styledScan) at(cut int) styleState {
	cut = min(cut, len(s.line))
	// The label names the loop, because a break inside the switch below ends
	// the switch and not the loop, and a cursor that does not move reads
	// the same bytes forever.
scan:
	for s.pos < cut {
		i := s.pos
		if s.line[i] != 0x1b || i+1 >= len(s.line) {
			s.pos++
			continue
		}
		switch s.line[i+1] {
		case '[':
			end := i + 2
			for end < len(s.line) && s.line[end] != 'm' {
				end++
			}
			if end >= len(s.line) {
				// No terminator anywhere ahead: this is not a style
				// sequence, so step past the escape byte and keep scanning.
				s.pos++
				continue
			}
			if end > cut {
				// The sequence runs past the cut, so it does not count
				// yet. Stop the scan here: the sequence belongs to the
				// text after the cut, and the caller reopens it from the
				// state it already holds.
				break scan
			}
			if sgrResets(s.line[i+2 : end]) {
				s.state.sgr, s.state.sgrOpen = "", false
			} else {
				s.state.sgr, s.state.sgrOpen = s.line[i:end+1], true
			}
			s.pos = end + 1
		case ']':
			end, uri := scanOSC(s.line, i)
			if end > cut {
				// The sequence runs past the cut, so it does not count
				// yet. Stop the scan here, for the same reason as the
				// style sequence above.
				break scan
			}
			if uri == "" {
				s.state.osc, s.state.oscOpen = "", false
			} else {
				s.state.osc, s.state.oscOpen = s.line[i:end], true
			}
			s.pos = end
		default:
			s.pos++
		}
	}
	return s.state
}

// atText reports the state in force at the start of the visible text that
// begins at cut.
//
// Unlike at, a sequence that ends exactly at cut counts, because the text
// after it is inside that sequence. This is what a slice of a styled string
// needs: the slice starts at the first visible byte, and the escapes that
// opened the style or the hyperlink sit just before it.
//
// The read is one byte past the cut, which is the byte the visible text
// starts at. A sequence that ends there has finished, so it counts.
func (s *styledScan) atText(cut int) styleState {
	return s.at(cut + 1)
}

// scanOSC returns the offset just past the OSC sequence starting at i, and
// the URI it carries. An OSC 8 sequence is terminated by BEL.
func scanOSC(line string, i int) (int, string) {
	j := i + 2
	for j < len(line) && line[j] != 0x07 {
		j++
	}
	if j >= len(line) {
		return len(line), ""
	}
	// The sequence is ESC ] 8 ; params ; URI BEL.
	body := line[i+2 : j]
	if !strings.HasPrefix(body, "8;") {
		return j + 1, ""
	}
	rest := body[2:]
	semi := strings.IndexByte(rest, ';')
	if semi < 0 {
		return j + 1, ""
	}
	return j + 1, rest[semi+1:]
}

// sgrResets reports an SGR parameter list that clears the style, which is the
// empty list, a plain reset, or the default foreground.
func sgrResets(params string) bool {
	switch params {
	case "", "0", "39":
		return true
	}
	return false
}

// closeStyle returns the sequences that close the state in force.
func (st styleState) closeStyle() string {
	var sb strings.Builder
	if st.oscOpen {
		sb.WriteString("]8;;")
	}
	if st.sgrOpen {
		sb.WriteString("[m")
	}
	return sb.String()
}

// reopenStyle returns the sequences that put the state back in force.
func (st styleState) reopenStyle() string {
	var sb strings.Builder
	if st.oscOpen {
		sb.WriteString(st.osc)
	}
	if st.sgrOpen {
		sb.WriteString(st.sgr)
	}
	return sb.String()
}
