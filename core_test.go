package main

import "testing"

func TestDemoScoreAndTrimester(t *testing.T) {
	s, err := summarize(demoRoutine())
	if err != nil {
		t.Fatal(err)
	}
	if s.Week != 24 || s.Trimester != 2 || s.Score != 88 {
		t.Fatalf("unexpected summary %+v", s)
	}
	if len(s.Checklist) == 0 {
		t.Fatal("empty checklist")
	}
}

func TestTrimesters(t *testing.T) {
	for week, want := range map[float64]int{6: 1, 14: 2, 28: 3, 40: 3} {
		r := demoRoutine()
		r.Week = week
		s, _ := summarize(r)
		if s.Trimester != want {
			t.Fatalf("week %v trimester %d want %d", week, s.Trimester, want)
		}
	}
}

func TestValidation(t *testing.T) {
	r := demoRoutine()
	r.Week = 43
	if _, err := summarize(r); err == nil {
		t.Fatal("week 43 should fail")
	}
	r = demoRoutine()
	r.SleepHours = 20
	if _, err := summarize(r); err == nil {
		t.Fatal("sleep 20 should fail")
	}
}

func TestChartDeterministic(t *testing.T) {
	if chartSVG() != chartSVG() {
		t.Fatal("chart not deterministic")
	}
}
