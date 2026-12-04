package insights

import (
	"fmt"
	"html"
	"html/template"
	"math"
	"strings"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/trend"
)

const (
	chartWidth  = 720
	chartHeight = 240
	plotTop     = 24
	plotBottom  = 28
)

// chart is an SVG bar chart, drawn on the server from trend values.
type chart struct {
	Title string
	SVG   template.HTML
}

// newChart draws one bar per value: the month under it, the number over it.
func newChart(title string, values []trend.Value) chart {
	labels, numbers := trend.Series(values)

	peak := 1.0
	for _, n := range numbers {
		peak = math.Max(peak, n)
	}
	slot := float64(chartWidth) / float64(len(numbers))
	plot := float64(chartHeight - plotTop - plotBottom)

	var b strings.Builder
	fmt.Fprintf(&b, `<svg viewBox="0 0 %d %d" role="img" aria-label="%s"><title>%[3]s</title>`, chartWidth, chartHeight, html.EscapeString(title))
	for i, n := range numbers {
		height := plot * n / peak
		x := slot*float64(i) + slot*0.15
		y := float64(chartHeight-plotBottom) - height
		fmt.Fprintf(&b, `<rect class="bar" x="%.1f" y="%.1f" width="%.1f" height="%.1f"><title>%s: %.0f</title></rect>`,
			x, y, slot*0.7, height, html.EscapeString(labels[i]), n)
		fmt.Fprintf(&b, `<text class="value" x="%.1f" y="%.1f" text-anchor="middle">%.0f</text>`, x+slot*0.35, y-4, n)
		fmt.Fprintf(&b, `<text class="axis" x="%.1f" y="%d" text-anchor="middle">%s</text>`, x+slot*0.35, chartHeight-10, html.EscapeString(labels[i][len(labels[i])-2:]))
	}
	b.WriteString(`</svg>`)

	return chart{Title: title, SVG: template.HTML(b.String())}
}
