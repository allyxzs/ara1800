package main

import (
	"fmt"
	"strings"
)

// GraficoSVG renders a deterministic bar chart of alternative total times.
func GraficoSVG(res PlanResult) string {
	var b strings.Builder
	max := 0.0
	for _, alt := range res.Alternatives {
		if alt.TotalMin > max {
			max = alt.TotalMin
		}
	}
	h := 90 + len(res.Alternatives)*54
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 %d" font-family="sans-serif">`, h)
	fmt.Fprintf(&b, `<rect width="760" height="%d" fill="#0b1220"/><text x="32" y="44" fill="#eef4fb" font-size="24" font-weight="bold">ARA 1800 · total minutes per alternative</text>`, h)
	for i, alt := range res.Alternatives {
		y := 72 + i*54
		w := alt.TotalMin / max * 430
		color := "#fbbf24"
		if alt.Transfers > 0 {
			color = "#f97316"
		}
		label := strings.Join(alt.Lines, " + ")
		if alt.Via != "" {
			label += " via " + alt.Via
		}
		fmt.Fprintf(&b, `<text x="32" y="%d" fill="#c8d6e4" font-size="16">%s</text>`, y+20, label)
		fmt.Fprintf(&b, `<rect x="250" y="%d" width="%.1f" height="26" rx="13" fill="%s"/>`, y, w, color)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" fill="#eef4fb" font-size="16" font-weight="bold">%.1f min</text>`, 262+w, y+20, alt.TotalMin)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
