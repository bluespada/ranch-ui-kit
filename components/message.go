package components

import (
	"fmt"
	"time"

	"github.com/bluespada/ranch"
)

const (
	prefixFrameCount = 24
	defaultPrefixMs  = 1200
)

// PrefixStyle selects the animation applied to a MessageContent prefix.
type PrefixStyle uint8

const (
	// PrefixCallOutCard frames the prefix in a rounded outline card whose
	// border color pulses.
	PrefixCallOutCard PrefixStyle = iota
	// PrefixPulsating fades the prefix between dim and full brightness.
	PrefixPulsating
	// PrefixColorMorph cycles the prefix color through the theme palette.
	PrefixColorMorph
	// PrefixShimmerWave sweeps a bright shimmer across the prefix.
	PrefixShimmerWave
	// PrefixDashedToSolidMorph fills the prefix from dashed to solid and back.
	PrefixDashedToSolidMorph
)

// MessageContent lays out one message row: prefix, content, suffix, and
// elapsed time, with the prefix animated by PrefixStyle on the frame clock.
// Content grows to fill the row and wraps; suffix and elapsed sit at the right
// edge.
type MessageContent struct {
	// PrefixStyle selects the prefix animation. Zero is PrefixCallOutCard.
	PrefixStyle PrefixStyle
	// Prefix is the element shown before the content. Its animation is
	// driven by PrefixStyle; nil draws no prefix.
	Prefix ranch.Element
	// Content is the message itself.
	Content ranch.Element
	// Suffix is the element shown after the content, such as a status or a
	// timestamp. Nil draws no suffix.
	Suffix ranch.Element
	// Elapsed is the time the message has been running when positive, drawn
	// after the suffix as a dim label such as "1.2s".
	Elapsed time.Duration
	// Style is the palette the prefix animation and the elapsed label paint
	// with. Zero uses DefaultTextStyle.
	Style TextStyle
	// DurationMs is the time one pass of the prefix animation takes. Zero
	// uses 1200.
	DurationMs int
	// Finished draws the prefix settled with no animation, so the frame clock
	// goes idle when the message is done.
	Finished bool
	// cache is shared by copies of this value (same pattern as the
	// animated prefix): it retains one offscreen capture for the
	// settled prefix so a settled Paint allocates only the painter
	// reset. Lazily created by settledTinted; a copied value that
	// changes Style or PrefixStyle must not reuse it, which the
	// key check in settledTinted enforces.
	cache    *tintedCache
	cacheKey messageCacheKey
}

// Measure implements ranch.Element by measuring the row.
func (m MessageContent) Measure(c ranch.Constraints) ranch.Size {
	return m.tree(c.MaxWidth, c).Measure(c)
}

// Paint implements ranch.Element by painting the row into its rect.
func (m MessageContent) Paint(p *ranch.Painter) {
	size := p.Size()
	c := ranch.Constraints{MaxWidth: size.Width, MaxHeight: size.Height, Env: p.Env()}
	p.Child(m.tree(size.Width, c), ranch.Rect{Width: size.Width, Height: size.Height})
}

// style returns the configured palette or the default one.
func (m MessageContent) style() TextStyle {
	if m.Style == (TextStyle{}) {
		return DefaultTextStyle()
	}
	return m.Style
}

// durationMs returns the configured animation duration or the default.
func (m MessageContent) durationMs() int {
	if m.DurationMs <= 0 {
		return defaultPrefixMs
	}
	return m.DurationMs
}

// tree builds the row: animated prefix, content, suffix, elapsed label. The
// content gets the width left over after the fixed siblings and the gaps set
// on its box, so its wrap height matches what Paint draws at any width. Rows
// align to the top so a prefix lines up with the first line of a multi-line
// message.
func (m MessageContent) tree(width int, c ranch.Constraints) ranch.Element {
	style := m.style()
	prefix := m.prefixElement(style)
	var elapsed ranch.Element
	if m.Elapsed > 0 {
		elapsed = ranch.Text{
			Style: ranch.TextStyle{Color: style.Foreground, Dim: true},
			Child: elapsedColumn(m.Elapsed),
		}
	}
	constraints := ranch.Constraints{MaxWidth: width, MaxHeight: c.MaxHeight, Env: c.Env}
	present := 0
	fixedWidth := 0
	if prefix != nil {
		present++
		fixedWidth += prefix.Measure(constraints).Width
	}
	if m.Suffix != nil {
		present++
		fixedWidth += m.Suffix.Measure(constraints).Width
	}
	if elapsed != nil {
		present++
		fixedWidth += elapsed.Measure(constraints).Width
	}
	if m.Content != nil {
		present++
	}
	const gap = 1
	children := make([]ranch.Element, 0, 4)
	if prefix != nil {
		children = append(children, prefix)
	}
	if m.Content != nil {
		contentStyle := ranch.BoxStyle{Flex: ranch.StyleFlexCol}
		if width > 0 {
			available := width - fixedWidth - gap*(present-1)
			contentStyle.Width = max(available, 1)
		}
		children = append(children, ranch.Box{
			Style:    contentStyle,
			Children: []ranch.Element{m.Content},
		})
	}
	if m.Suffix != nil {
		children = append(children, m.Suffix)
	}
	if elapsed != nil {
		children = append(children, elapsed)
	}
	return ranch.Box{
		Style: ranch.BoxStyle{
			Flex:  ranch.StyleFlexRow,
			Gap:   gap,
			Align: ranch.AlignStart,
		},
		Children: children,
	}
}

// prefixElement wraps the prefix in a PrefixStyle animation, or returns nil
// when the message has no prefix. With Finished set the prefix is drawn
// settled instead of animated.
func (m MessageContent) prefixElement(style TextStyle) ranch.Element {
	if m.Prefix == nil {
		return nil
	}
	if m.Finished {
		return (&m).settledPrefix(style)
	}
	if m.PrefixStyle == PrefixCallOutCard {
		children := make([]ranch.Element, prefixFrameCount)
		for i := range children {
			children[i] = m.callOutCard(style, float64(i)/prefixFrameCount)
		}
		return ranch.Animate{
			Children:   children,
			DurationMs: m.durationMs(),
			Transition: ranch.TransitionTween,
			Ease:       ranch.EaseLinear,
		}
	}
	children := make([]ranch.Element, prefixFrameCount)
	cache := &tintedCache{}
	for i := range children {
		children[i] = tinted{
			child:  m.Prefix,
			effect: m.PrefixStyle,
			phase:  float64(i) / prefixFrameCount,
			style:  style,
			cache:  cache,
		}
	}
	return ranch.Animate{
		Children:   children,
		DurationMs: m.durationMs(),
		Transition: ranch.TransitionTween,
		Ease:       ranch.EaseLinear,
	}
}

// messageCacheKey identifies the settled-prefix inputs a cached
// capture depends on. Element identity is compared by pointer via
// interface equality only for comparable dynamic types; a Prefix
// value that is not comparable falls back to no reuse (key zero
// never matches a stored non-zero key check in settledTinted).
type messageCacheKey struct {
	prefix   ranch.Element
	effect   PrefixStyle
	style    TextStyle
	duration int
}

func (m *MessageContent) settledCache(style TextStyle) *tintedCache {
	key := messageCacheKey{prefix: m.Prefix, effect: m.PrefixStyle, style: style, duration: m.durationMs()}
	if m.cache != nil && m.cacheKey == key {
		return m.cache
	}
	m.cache = &tintedCache{}
	m.cacheKey = key
	return m.cache
}

// settledPrefix draws the prefix in its finished state with no animation: the
// callout card at full accent, a dashed prefix filled to solid, and every other
// style in the plain foreground color.
func (m *MessageContent) settledPrefix(style TextStyle) ranch.Element {
	if m.PrefixStyle == PrefixCallOutCard {
		return m.callOutCard(style, 0.5)
	}
	return tinted{
		child:   m.Prefix,
		effect:  m.PrefixStyle,
		style:   style,
		settled: true,
		cache:   m.settledCache(style),
	}
}

// callOutCard draws the prefix in a rounded outline card whose border color
// pulses between half and full accent.
func (m MessageContent) callOutCard(style TextStyle, phase float64) ranch.Element {
	glow := 0.5 - 0.5*cos2Pi(phase)
	return ranch.Box{
		Style: ranch.BoxStyle{
			Border:  ranch.BorderOutline{Variant: ranch.BorderVariantRounded},
			Color:   blend(style.Background, style.Bar, 0.55+0.45*glow),
			Padding: ranch.Padding{Left: 1, Right: 1},
		},
		Children: []ranch.Element{m.Prefix},
	}
}

// elapsedWidth is the fixed column the elapsed label right-aligns in, so labels
// line up across rows and do not shift as a duration grows.
const elapsedWidth = 6

// elapsedColumn formats elapsed right-aligned in the fixed elapsed column.
func elapsedColumn(elapsed time.Duration) string {
	return fmt.Sprintf("%*s", elapsedWidth, formatElapsed(elapsed))
}

// formatElapsed formats a message duration: milliseconds under one second,
// tenths of a second under one minute, and minutes with seconds beyond that.
func formatElapsed(elapsed time.Duration) string {
	if elapsed < time.Second {
		return fmt.Sprintf("%dms", elapsed.Milliseconds())
	}
	if elapsed < time.Minute {
		return fmt.Sprintf("%.1fs", elapsed.Seconds())
	}
	minutes := int(elapsed / time.Minute)
	seconds := int((elapsed % time.Minute) / time.Second)
	return fmt.Sprintf("%dm%02ds", minutes, seconds)
}
