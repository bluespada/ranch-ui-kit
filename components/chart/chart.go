// Package chart draws terminal charts as ranch elements.
package chart

import (
	"math"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit/components"
)

func styleOrDefault(style components.TextStyle) components.TextStyle {
	if style == (components.TextStyle{}) {
		return components.DefaultTextStyle()
	}
	return style
}

func clamp(value, low, high float64) float64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func minMax(values []float64) (float64, float64) {
	if len(values) == 0 {
		return 0, 1
	}
	low, high := values[0], values[0]
	for _, value := range values[1:] {
		low = math.Min(low, value)
		high = math.Max(high, value)
	}
	if high <= low {
		high = low + 1
	}
	return low, high
}

func emptyChart(style components.TextStyle) ranch.Element {
	return ranch.Text{Style: ranch.TextStyle{Color: style.Muted}, Child: "no data"}
}
