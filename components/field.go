package components

import "github.com/bluespada/ranch"

// Field labels one form control and shows its hint or error. It is a layout
// element: put the control in Child and the label, description, and error text
// are drawn above and below it.
type Field struct {
	// Label is the bold field name above the control.
	Label string
	// Required appends a required marker after the label.
	Required bool
	// Description is the muted hint under the control.
	Description string
	// Error is the validation message under the control. When set it replaces
	// the description and draws in the error color.
	Error string
	// Child is the control itself, such as an Input, Checkbox, or Select.
	Child ranch.Element
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the column.
func (f Field) Measure(constraints ranch.Constraints) ranch.Size {
	return f.tree().Measure(constraints)
}

// Paint implements ranch.Element by painting the column.
func (f Field) Paint(p *ranch.Painter) {
	p.Child(f.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// tree builds the label, control, and message rows.
func (f Field) tree() ranch.Element {
	style := styleOrDefault(f.Style)
	children := make([]ranch.Element, 0, 3)
	if f.Label != "" {
		label := make([]ranch.Element, 0, 2)
		label = append(label, ranch.Text{
			Style: ranch.TextStyle{Color: style.Foreground, Bold: true},
			Child: f.Label,
		})
		if f.Required {
			label = append(label, ranch.Text{
				Style: ranch.TextStyle{Color: style.GlitchA, Bold: true},
				Child: "*",
			})
		}
		children = append(children, ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
			Children: label,
		})
	}
	if f.Child != nil {
		children = append(children, f.Child)
	}
	if f.Error != "" {
		children = append(children, ranch.Text{
			Style: ranch.TextStyle{Color: style.GlitchA},
			Child: "! " + f.Error,
		})
		return ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
			Children: children,
		}
	}
	if f.Description != "" {
		children = append(children, ranch.Text{
			Style: ranch.TextStyle{Color: style.Muted},
			Child: f.Description,
		})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: children,
	}
}
