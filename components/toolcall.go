package components

import (
	"time"

	"github.com/bluespada/ranch"
)

// ToolCall draws one tool call row: a role gutter, the tool name and args, a
// status suffix, and the result line once the call completes.
type ToolCall struct {
	// Name is the tool name, drawn bold in the accent color.
	Name string
	// Args is the argument summary, drawn muted after the name.
	Args string
	// Result is the result line drawn under the call once it completes.
	Result string
	// Running draws the spinner and the running label instead of the done
	// suffix.
	Running bool
	// Elapsed is the call duration drawn after the status suffix.
	Elapsed time.Duration
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the row.
func (t ToolCall) Measure(c ranch.Constraints) ranch.Size {
	return t.tree().Measure(c)
}

// Paint implements ranch.Element by painting the row.
func (t ToolCall) Paint(p *ranch.Painter) {
	p.Child(t.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// tree builds the row: gutter, name, args, suffix, elapsed, and the result
// line under the header when done.
func (t ToolCall) tree() ranch.Element {
	style := styleOrDefault(t.Style)
	header := []ranch.Element{
		ranch.Text{Style: ranch.TextStyle{Color: style.Bar, Bold: true}, Child: "•"},
		ranch.Text{Style: ranch.TextStyle{Color: style.Bar, Bold: true}, Child: t.Name},
	}
	if t.Args != "" {
		header = append(header, ranch.Text{Style: ranch.TextStyle{Color: style.Muted}, Child: t.Args})
	}
	var suffix ranch.Element
	if t.Running {
		suffix = Spinner{Style: style, Label: "running"}
	} else {
		suffix = ranch.Text{Style: ranch.TextStyle{Color: style.GlitchB}, Child: "✓ done"}
	}
	header = append(header, suffix)
	if t.Elapsed > 0 {
		header = append(header, ranch.Text{
			Style: ranch.TextStyle{Color: style.Muted, Dim: true},
			Child: formatElapsed(t.Elapsed),
		})
	}
	rows := []ranch.Element{
		ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1, Align: ranch.AlignStart},
			Children: header,
		},
	}
	if !t.Running && t.Result != "" {
		rows = append(rows, ranch.Box{
			Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Padding: ranch.Padding{Left: 2}},
			Children: []ranch.Element{
				ranch.Text{Style: ranch.TextStyle{Color: style.Muted, Dim: true}, Child: "→ " + t.Result},
			},
		})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: rows,
	}
}
