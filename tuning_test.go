package main

import (
	"strings"
	"testing"
)

func cup(acid, sweet, bitter, body, overall int) Evaluation {
	return Evaluation{Acidity: acid, Sweetness: sweet, Bitterness: bitter,
		Body: body, Aroma: 5, Aftertaste: 4, Overall: overall}
}

func tuningRecipe() Recipe {
	return Recipe{Roast: 4, DoseG: 15, WaterG: 225, TempC: 90, BrewSec: 80, Grind: "medium", Filter: "Paper"}
}

func findSug(an Analysis, param string) (Suggestion, bool) {
	for _, s := range an.Suggestions {
		if s.Param == param {
			return s, true
		}
	}
	return Suggestion{}, false
}

func wantTarget(t *testing.T, an Analysis, param, target string, outside bool) {
	t.Helper()
	if s, ok := findSug(an, param); !ok || s.Target != target || s.OutsideWindow != outside {
		t.Errorf("%s: wanted %s (outside window: %v), got %+v", param, target, outside, s)
	}
}

func TestTasteRulesStayDirectional(t *testing.T) {
	t.Run("bitter below band", func(t *testing.T) {
		r := tuningRecipe()
		r.TempC, r.BrewSec = 84, 55
		r.Evals = []Evaluation{cup(3, 2, 6, 2, 3), cup(3, 3, 6, 3, 3)}
		an := analyze(r)
		wantTarget(t, an, "Water temp", "82°C", true)
		wantTarget(t, an, "Brew time", "47 s", true)
		wantTarget(t, an, "Grind size", "one step coarser", false)
		if len(an.Suggestions) != 3 || an.Suggestions[0].Param != "Water temp" {
			t.Fatalf("expected a first experiment and two alternatives: %+v", an.Suggestions)
		}
	})
	t.Run("sour above band", func(t *testing.T) {
		r := tuningRecipe()
		r.TempC, r.BrewSec = 94, 100
		r.Evals = []Evaluation{cup(6, 2, 3, 3, 3)}
		an := analyze(r)
		wantTarget(t, an, "Water temp", "96°C", true)
		wantTarget(t, an, "Brew time", "115 s", true)
		wantTarget(t, an, "Grind size", "one step finer", false)
	})
	t.Run("app bounds and unset grind", func(t *testing.T) {
		r := tuningRecipe()
		r.TempC, r.BrewSec, r.Grind = 100, 599, ""
		r.Evals = []Evaluation{cup(6, 3, 2, 4, 3)}
		an := analyze(r)
		wantTarget(t, an, "Brew time", "600 s", true)
		if len(an.Suggestions) != 1 {
			t.Errorf("expected only a valid non-zero change: %+v", an.Suggestions)
		}
		r.TempC, r.BrewSec = 60, 10
		r.Evals = []Evaluation{cup(3, 3, 6, 4, 3)}
		if got := analyze(r).Suggestions; len(got) != 0 {
			t.Errorf("expected no changes at the lower limits: %+v", got)
		}
	})
}

func TestTasteRulesUseCupAgreement(t *testing.T) {
	bitter := cup(3, 2, 6, 4, 3)
	sour := cup(6, 2, 3, 4, 3)
	harsh := cup(6, 2, 6, 4, 3)
	for _, tt := range []struct {
		name     string
		evals    []Evaluation
		guidance string
	}{
		{"mixed cups", []Evaluation{bitter, sour}, "don't agree"},
		{"same cup is sour and bitter", []Evaluation{harsh}, "don't point to a clear extraction direction"},
		{"one outlier", []Evaluation{bitter, cup(4, 4, 4, 4, 4), cup(4, 4, 4, 4, 4)}, "don't agree"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := tuningRecipe()
			r.Evals = tt.evals
			an := analyze(r)
			if len(an.Suggestions) != 0 || !strings.Contains(an.Guidance, tt.guidance) {
				t.Errorf("expected diagnostic caution, got %q and %+v", an.Guidance, an.Suggestions)
			}
		})
	}
	r := tuningRecipe()
	r.Evals = []Evaluation{sour, bitter, sour}
	wantTarget(t, analyze(r), "Water temp", "92°C", false)
}

func TestBodyAndFlatRules(t *testing.T) {
	r := tuningRecipe()
	r.Evals = []Evaluation{cup(4, 4, 4, 2, 4)}
	an := analyze(r)
	wantTarget(t, an, "Coffee dose", "15.8 g", true)
	if len(an.Suggestions) != 1 {
		t.Errorf("a thin cup should prompt a strength test: %+v", an.Suggestions)
	}
	r.Evals = []Evaluation{cup(3, 3, 3, 4, 4)}
	wantTarget(t, analyze(r), "Water temp", "92°C", false)
}

func TestRoastWindowIsAStartingPoint(t *testing.T) {
	r := Recipe{Roast: 7, DoseG: 15, WaterG: 240, TempC: 95, BrewSec: 120}
	an := analyze(r)
	wantTarget(t, an, "Water temp", "83°C", false)
	wantTarget(t, an, "Brew time", "60 s", false)
	wantTarget(t, an, "Dose ratio", "1:15", false)
	for _, c := range an.BandChecks {
		if c.OK {
			t.Errorf("unexpected in-window check for %s", c.Param)
		}
	}
	r.Evals = []Evaluation{cup(5, 5, 5, 5, 6), cup(4, 5, 5, 5, 7)}
	an = analyze(r)
	if len(an.Suggestions) != 0 || an.Verdict != "excellent – you nailed it" || an.BandChecks[0].OK {
		t.Errorf("excellent cups should be kept even outside the band: %+v", an)
	}
}

func TestAnalyzeUsesFiveRecentValidCupsFromCurrentSettings(t *testing.T) {
	r := tuningRecipe()
	r.BrewRevision = 1
	r.Evals = append(r.Evals, cup(7, 7, 7, 7, 7)) // earlier revision
	for _, overall := range []int{1, 3, 4, 5, 6, 7, 8} {
		e := cup(4, 4, 4, 4, overall)
		e.BrewRevision = 1
		r.Evals = append(r.Evals, e)
	}
	an := analyze(r)
	if an.Samples != 5 || an.Earlier != 1 || an.Invalid != 1 || an.OverallAvg != 5 || an.Averages["acidity"] != 4 {
		t.Fatalf("unexpected current sample: %+v", an)
	}
	if an.Trend != "improving ↑" {
		t.Errorf("expected improving trend, got %q", an.Trend)
	}
	if got := renderAnalysis(an, 100); !strings.Contains(got, "1 evaluation from earlier settings") || !strings.Contains(got, "Skipped 1 evaluation") {
		t.Errorf("report should explain exclusions: %s", got)
	}
}

func TestNumericGrindTuning(t *testing.T) {
	sour := cup(6, 2, 3, 4, 3)
	bitter := cup(3, 2, 6, 4, 3)
	for _, tt := range []struct {
		name    string
		click   int
		evals   []Evaluation
		target  string
		outside bool
	}{
		{"inside the roast window needs no baseline change", 72, nil, "", false},
		{"baseline coarser", 65, nil, "70", false},
		{"baseline finer", 90, nil, "80", false},
		{"sour makes the grind finer", 72, []Evaluation{sour}, "71", false},
		{"bitter makes the grind coarser", 72, []Evaluation{bitter}, "73", false},
		{"taste can leave the roast window", 70, []Evaluation{sour}, "69", true},
		{"taste can leave the AeroPress range", 100, []Evaluation{bitter}, "101", true},
		{"finest physical setting", 0, []Evaluation{sour}, "", false},
		{"coarsest physical setting", 125, []Evaluation{bitter}, "", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := tuningRecipe()
			r.GrindNumber, r.Evals = &tt.click, tt.evals
			an := analyze(r)
			if tt.target != "" {
				wantTarget(t, an, "Grind size", tt.target, tt.outside)
			} else if s, ok := findSug(an, "Grind size"); ok {
				t.Errorf("unexpected grind suggestion: %+v", s)
			}
		})
	}
}

func TestGrindWindowInReport(t *testing.T) {
	r := tuningRecipe()
	r.Grind = "medium-fine" // recipe text and roast guidance need not agree
	click := 72
	r.GrindNumber = &click
	report := renderAnalysis(analyze(r), 80)
	for _, want := range []string{"medium-fine | 60-70 | 72", "✓ Grind size", "window medium (70-80)"} {
		if !strings.Contains(report, want) {
			t.Errorf("missing %q in report:\n%s", want, report)
		}
	}
	r.GrindNumber = nil
	if report := renderAnalysis(analyze(r), 80); !strings.Contains(report, "– Grind size") {
		t.Errorf("an unrecorded setting should not be flagged as outside the window:\n%s", report)
	}
}

func TestTrendUsesIntermediateCups(t *testing.T) {
	for _, tt := range []struct {
		scores []int // newest first
		want   string
	}{
		{[]int{5, 1, 4, 7, 3}, "steady →"},
		{[]int{2, 3, 4, 5}, "declining ↓"},
		{[]int{5, 4}, "improving ↑"},
		{[]int{4}, "not enough data"},
	} {
		var recent []Evaluation
		for _, score := range tt.scores {
			recent = append(recent, Evaluation{Overall: score})
		}
		if got := trendOf(recent); got != tt.want {
			t.Errorf("%v: got %q, want %q", tt.scores, got, tt.want)
		}
	}
}
