package chart

import (
	"math"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit/components"
)

// Candle is one open, high, low, close value.
type Candle struct {
	Open  float64
	High  float64
	Low   float64
	Close float64
}

// Candlestick draws one candlestick per Candle.
type Candlestick struct {
	Candles []Candle
	Height  int
	Min     float64
	Max     float64
	Up      ranch.Color
	Down    ranch.Color
	Style   components.TextStyle
}

// Measure implements ranch.Element by measuring the chart.
func (c Candlestick) Measure(constraints ranch.Constraints) ranch.Size {
	return c.tree().Measure(constraints)
}

// Paint implements ranch.Element by painting the chart.
func (c Candlestick) Paint(p *ranch.Painter) {
	p.Child(c.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

func (c Candlestick) tree() ranch.Element {
	style := styleOrDefault(c.Style)
	if len(c.Candles) == 0 {
		return emptyChart(style)
	}
	height := c.Height
	if height <= 0 {
		height = 8
	}
	low, high := c.Min, c.Max
	if low == 0 && high == 0 {
		low = math.Inf(1)
		high = math.Inf(-1)
		for _, candle := range c.Candles {
			low = math.Min(low, candle.Low)
			high = math.Max(high, candle.High)
		}
	}
	if high <= low {
		high = low + 1
	}
	up := c.Up
	if up == ranch.ColorDefault {
		up = style.Bar
	}
	down := c.Down
	if down == ranch.ColorDefault {
		down = style.GlitchA
	}
	rowFor := func(value float64) int {
		return int(math.Round(clamp((value-low)/(high-low), 0, 1) * float64(height-1)))
	}
	rows := make([]ranch.Element, 0, height)
	for display := 0; display < height; display++ {
		fromBottom := height - 1 - display
		spans := make([]ranch.Span, 0, len(c.Candles)*2)
		for i, candle := range c.Candles {
			if i > 0 {
				spans = append(spans, ranch.Span{Text: " "})
			}
			glyph := " "
			color := style.Muted
			bodyLow := min(rowFor(candle.Open), rowFor(candle.Close))
			bodyHigh := max(rowFor(candle.Open), rowFor(candle.Close))
			inBody := fromBottom >= bodyLow && fromBottom <= bodyHigh
			if inBody {
				color = up
				glyph = "█"
				if candle.Close < candle.Open {
					color = down
					glyph = "▓"
				}
			}
			if !inBody && fromBottom >= rowFor(candle.Low) && fromBottom <= rowFor(candle.High) {
				color = up
				if candle.Close < candle.Open {
					color = down
				}
				glyph = "│"
			}
			spans = append(spans, ranch.Span{Text: glyph, Style: ranch.TextStyle{Color: color}})
		}
		rows = append(rows, ranch.Spans{Lines: [][]ranch.Span{spans}})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: rows,
	}
}
