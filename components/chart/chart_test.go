package chart

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/rentest"
)

func renderChart(t *testing.T, element ranch.Element) string {
	t.Helper()
	h := rentest.Render(t, element, rentest.Size{Width: 80, Height: 20})
	defer h.Close()
	h.WaitFor(func() bool { return strings.TrimSpace(h.Text()) != "" })
	return h.Text()
}

func TestBarChartDrawsBarsAndLabels(t *testing.T) {
	screen := renderChart(t, BarChart{
		Bars:  []Bar{{Label: "alpha", Value: 10}, {Label: "beta", Value: 5}},
		Width: 10,
		Label: true,
	})
	for _, want := range []string{"alpha", "beta", "█", "░", "10", "5"} {
		if !strings.Contains(screen, want) {
			t.Fatalf("screen = %q, want %q", screen, want)
		}
	}
}

func TestCandlestickDrawsBodiesAndWicks(t *testing.T) {
	screen := renderChart(t, Candlestick{
		Candles: []Candle{
			{Open: 1, High: 3, Low: 0.5, Close: 2},
			{Open: 2, High: 2.5, Low: 1, Close: 1.2},
			{Open: 1.2, High: 4, Low: 1, Close: 3.5},
		},
		Height: 6,
	})
	if !strings.Contains(screen, "█") || !strings.Contains(screen, "│") {
		t.Fatalf("screen = %q, want candle bodies and wicks", screen)
	}
}

func TestColumnChartDrawsVerticalBars(t *testing.T) {
	screen := renderChart(t, ColumnChart{
		Columns: []Bar{{Label: "a", Value: 5}, {Label: "b", Value: 8}, {Label: "c", Value: 3}},
		Height:  5,
	})
	for _, want := range []string{"█", "▄", "a", "b", "c"} {
		if !strings.Contains(screen, want) {
			t.Fatalf("screen = %q, want %q", screen, want)
		}
	}
}

func TestDonutDrawsRingAndLegend(t *testing.T) {
	screen := renderChart(t, Donut{
		Slices: []Slice{{Label: "a", Value: 60}, {Label: "b", Value: 40}},
		Width:  12,
		Height: 6,
		Legend: true,
	})
	if strings.IndexFunc(screen, func(r rune) bool { return r >= 0x2800 && r <= 0x28FF }) < 0 {
		t.Fatalf("screen = %q, want braille ring cells", screen)
	}
	for _, want := range []string{"a", "b", "60%", "40%"} {
		if !strings.Contains(screen, want) {
			t.Fatalf("screen = %q, want %q", screen, want)
		}
	}
}

func TestChartsRenderNoData(t *testing.T) {
	for _, element := range []ranch.Element{
		BarChart{},
		ColumnChart{},
		Candlestick{},
		Donut{},
	} {
		if screen := renderChart(t, element); !strings.Contains(screen, "no data") {
			t.Fatalf("screen = %q, want no data", screen)
		}
	}
}
