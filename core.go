package main

import (
	"encoding/json"
	"fmt"
	"math"
)

// Routine is one day of habits plus the week of pregnancy.
type Routine struct {
	Week         float64 `json:"week"`
	SleepHours   float64 `json:"sleep_hours"`
	WaterGlasses float64 `json:"water_glasses"`
	WalkMinutes  float64 `json:"walk_minutes"`
	Meals        float64 `json:"meals"`
}

type Summary struct {
	Week             int      `json:"week"`
	Trimester        int      `json:"trimester"`
	Score            int      `json:"score"`
	WaterGoalGlasses int      `json:"water_goal_glasses"`
	Checklist        []string `json:"checklist"`
}

func demoRoutine() Routine {
	return Routine{Week: 24, SleepHours: 7.5, WaterGlasses: 6, WalkMinutes: 25, Meals: 3}
}

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func summarize(r Routine) (Summary, error) {
	if r.Week < 1 || r.Week > 42 || r.Week != math.Trunc(r.Week) {
		return Summary{}, fmt.Errorf("week must be an integer 1-42")
	}
	if r.SleepHours < 0 || r.SleepHours > 16 {
		return Summary{}, fmt.Errorf("sleep_hours must be 0-16")
	}
	if r.WaterGlasses < 0 || r.WaterGlasses > 20 {
		return Summary{}, fmt.Errorf("water_glasses must be 0-20")
	}
	if r.WalkMinutes < 0 || r.WalkMinutes > 300 {
		return Summary{}, fmt.Errorf("walk_minutes must be 0-300")
	}
	if r.Meals < 0 || r.Meals > 6 {
		return Summary{}, fmt.Errorf("meals must be 0-6")
	}
	score := int(math.Round(clamp01(r.SleepHours/8)*30 + clamp01(r.WaterGlasses/8)*25 +
		clamp01(r.WalkMinutes/30)*25 + clamp01(r.Meals/3)*20))
	trimester := 1
	if r.Week >= 28 {
		trimester = 3
	} else if r.Week >= 14 {
		trimester = 2
	}
	checklist := []string{"appointment", "rest"}
	if r.SleepHours < 7 {
		checklist = append([]string{"sleep"}, checklist...)
	}
	if r.WaterGlasses < 8 {
		checklist = append(checklist, "water")
	}
	if r.WalkMinutes < 20 {
		checklist = append(checklist, "walk")
	}
	if r.Meals < 3 {
		checklist = append(checklist, "meals")
	}
	return Summary{Week: int(r.Week), Trimester: trimester, Score: score,
		WaterGoalGlasses: 8, Checklist: checklist}, nil
}

func demoText(lang string) string {
	s, _ := summarize(demoRoutine())
	title := map[string]string{"en": "Pregnancy Companion", "pt": "Companheiro de Gestantes", "es": "Acompañante de Embarazo"}[lang]
	if title == "" {
		title = "Pregnancy Companion"
	}
	out := fmt.Sprintf("ARA 1160 — %s (demo, 2026-12-17)\n", title)
	out += fmt.Sprintf("week %d · trimester %d · routine score %d/100\n", s.Week, s.Trimester, s.Score)
	for _, c := range s.Checklist {
		out += "- checklist: " + c + "\n"
	}
	return out
}

func summaryJSON(s Summary) string {
	b, _ := json.Marshal(s)
	return string(b)
}
