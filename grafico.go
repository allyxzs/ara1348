package main

import (
	"fmt"
	"html"
	"strings"
)

// ChartSVG renders the deterministic demo hub-score chart.
func ChartSVG() string {
	r := Demo()
	rowH, top, width := 34, 64, 860
	height := top + len(r.Items)*rowH + 28
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 %d %d\" role=\"img\" aria-label=\"ARA 1348 hub scores\">\n", width, height)
	fmt.Fprintf(&b, "<rect width=\"%d\" height=\"%d\" rx=\"18\" fill=\"#071426\"/>\n", width, height)
	b.WriteString("<text x=\"24\" y=\"38\" fill=\"#f4f1ea\" font-size=\"22\" font-weight=\"bold\">ARA 1348 · Theatre Explorer — hub score (demo)</text>\n")
	for i, it := range r.Items {
		y := top + i*rowH
		bw := int(it.Score / 100 * 420)
		fill := "#60a5fa"
		if it.Label == "isolated" {
			fill = "#3d5a80"
		}
		fmt.Fprintf(&b, "<text x=\"24\" y=\"%d\" fill=\"#dbeafe\" font-size=\"14\">%s</text><rect x=\"380\" y=\"%d\" width=\"%d\" height=\"18\" rx=\"9\" fill=\"%s\"/><text x=\"%d\" y=\"%d\" fill=\"#22d3ee\" font-size=\"14\" font-weight=\"bold\">%.2f</text>\n",
			y+16, html.EscapeString(it.Title), y, bw, fill, 392+bw, y+15, it.Score)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
