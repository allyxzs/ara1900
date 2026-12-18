package main

import (
	"fmt"
	"strings"
)

// GraficoSVG renders a deterministic bar chart of basket coverage per recipe.
func GraficoSVG(res MatchResult) string {
	h := 90 + len(res.Recipes)*54
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 %d" font-family="sans-serif">`, h)
	fmt.Fprintf(&b, `<rect width="760" height="%d" fill="#0b1220"/><text x="32" y="44" fill="#eef4fb" font-size="24" font-weight="bold">ARA 1900 · basket coverage per recipe</text>`, h)
	for i, r := range res.Recipes {
		y := 72 + i*54
		w := r.CoveragePct / 100 * 330
		color := "#f59e0b"
		if r.Cookable {
			color = "#22c55e"
		}
		fmt.Fprintf(&b, `<text x="32" y="%d" fill="#c8d6e4" font-size="15">%s</text>`, y+20, r.Name)
		fmt.Fprintf(&b, `<rect x="330" y="%d" width="%.1f" height="26" rx="13" fill="%s"/>`, y, w, color)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" fill="#eef4fb" font-size="16" font-weight="bold">%.0f%%</text>`, 342+w, y+20, r.CoveragePct)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
