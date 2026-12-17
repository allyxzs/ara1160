package main

import "fmt"

// chartSVG is deterministic: demo component scores as orbit bars.
func chartSVG() string {
	r := demoRoutine()
	parts := []struct {
		label string
		v     float64
		fill  string
	}{
		{"sleep", clamp01(r.SleepHours/8) * 100, "#a78bfa"},
		{"water", clamp01(r.WaterGlasses/8) * 100, "#818cf8"},
		{"walk", clamp01(r.WalkMinutes/30) * 100, "#f472b6"},
		{"meals", clamp01(r.Meals/3) * 100, "#f9a8d4"},
	}
	bars := ""
	for i, p := range parts {
		h := p.v / 100 * 220
		x := 90 + i*150
		y := 290 - h
		bars += fmt.Sprintf("<rect x=\"%d\" y=\"%.1f\" width=\"84\" height=\"%.1f\" rx=\"14\" fill=\"%s\"/>", x, y, h, p.fill)
		bars += fmt.Sprintf("<text x=\"%d\" y=\"%.1f\" fill=\"#fff\" font-size=\"17\" text-anchor=\"middle\">%.0f</text>", x+42, y-10, p.v)
		bars += fmt.Sprintf("<text x=\"%d\" y=\"320\" fill=\"#ddd6fe\" font-size=\"15\" text-anchor=\"middle\">%s</text>", x+42, p.label)
	}
	return "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 720 350\"><rect width=\"720\" height=\"350\" rx=\"24\" fill=\"#120a24\"/>" +
		"<text x=\"36\" y=\"44\" fill=\"#fff\" font-family=\"sans-serif\" font-size=\"24\" font-weight=\"700\">ARA 1160 · Pregnancy Companion</text>" +
		"<text x=\"36\" y=\"72\" fill=\"#c4b5fd\" font-family=\"sans-serif\" font-size=\"15\">routine components, demo week 24 (0-100)</text>" + bars + "</svg>\n"
}
