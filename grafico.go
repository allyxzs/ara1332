package main

import (
	"fmt"
	"html"
	"strings"
)

// ChartSVG renders completeness bars per catalog card, deterministic byte-for-byte.
func ChartSVG(s Summary) string {
	colors := map[string]string{"complete": "#60a5fa", "review": "#fbbf24", "incomplete": "#f87171"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 520" role="img" aria-label="Metadata completeness by catalog card">` + "\n")
	b.WriteString(`<rect width="880" height="520" fill="#071426"/><text x="40" y="46" font-family="monospace" font-size="23" font-weight="700" fill="#eaf2ff">ARA 1332 — Completeness by index card (%)</text>` + "\n")
	// scale 0..100% -> x 330..760
	for _, th := range []int{60, 90} {
		x := 330 + float64(th)/100*430
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="66" x2="%.1f" y2="472" stroke="#93c5fd" stroke-dasharray="5 5" opacity="0.55"/><text x="%.1f" y="496" font-family="monospace" font-size="13" fill="#93c5fd">%d%%</text>`+"\n", x, x, x-14, th))
	}
	for i, c := range s.Cards {
		y := 80 + i*50
		w := float64(c.Completeness) / 100 * 430
		label := c.CallNumber
		if c.DuplicateOf != "" {
			label += " (dup)"
		}
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="15" fill="#c7dcf7">%s</text>`, y+21, html.EscapeString(label)))
		b.WriteString(fmt.Sprintf(`<rect x="330" y="%d" width="430" height="30" rx="8" fill="#ffffff" opacity="0.08"/>`, y))
		b.WriteString(fmt.Sprintf(`<rect x="330" y="%d" width="%.1f" height="30" rx="8" fill="%s"/>`, y, w, colors[c.Status]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="15" font-weight="700" fill="#ffffff">%d%%</text>`+"\n", 342+w, y+21, c.Completeness))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
