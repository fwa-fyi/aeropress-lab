package main

import (
	"strings"
	"testing"
	"time"
)

func eval(over, sweet, acid, bitter, body, after, overall int) Evaluation {
	return Evaluation{
		Date: time.Now(), Acidity: acid, Sweetness: sweet, Bitterness: bitter,
		Body: body, Aroma: 5, Aftertaste: after, Overall: overall,
	}
}

func findSug(an Analysis, param string) (Suggestion, bool) {
	for _, s := range an.Suggestions {
		if s.Param == param {
			return s, true
		}
	}
	return Suggestion{}, false
}

// A bitter cup with low sweetness must be read as over-extraction.
func TestOverExtractionRules(t *testing.T) {
	r := Recipe{
		Name: "bitter", Roast: 4, DoseG: 15, WaterG: 225, TempC: 92, BrewSec: 80,
		Grind: "medium", Method: "Standard", Filter: "Paper",
		Evals: []Evaluation{
			eval(4, 2, 4, 6, 4, 4, 3),
			eval(4, 3, 4, 6, 4, 4, 3),
		},
	}
	an := analyze(r)

	if s, ok := findSug(an, "Water temp"); !ok {
		t.Fatal("expected a water temperature suggestion")
	} else if !strings.Contains(s.Target, "90") {
		t.Errorf("expected cooling to 90°C, got %q", s.Target)
	}
	if s, ok := findSug(an, "Grind size"); !ok || !strings.Contains(s.Target, "coarser") {
		t.Errorf("expected a coarser grind suggestion, got %+v", s)
	}
	if s, ok := findSug(an, "Brew time"); !ok {
		t.Fatal("expected a brew time suggestion")
	} else if !strings.Contains(s.Target, "68") { // 80 * 0.85
		t.Errorf("expected ~68 s, got %q", s.Target)
	}
	// exactly one suggestion per parameter
	seen := map[string]bool{}
	for _, s := range an.Suggestions {
		if seen[s.Param] {
			t.Errorf("duplicate suggestion for %s", s.Param)
		}
		seen[s.Param] = true
	}
	// high priority rules come first
	if an.Suggestions[0].Priority != 1 {
		t.Errorf("first suggestion should be priority 1, got %d", an.Suggestions[0].Priority)
	}
}

// Sour with low sweetness must be read as under-extraction.
func TestUnderExtractionRules(t *testing.T) {
	r := Recipe{
		Name: "sour", Roast: 2, DoseG: 15, WaterG: 240, TempC: 92, BrewSec: 60,
		Grind: "medium", Evals: []Evaluation{
			eval(4, 2, 6, 2, 3, 3, 3),
			eval(4, 2, 6, 3, 3, 3, 3),
		},
	}
	an := analyze(r)

	if s, ok := findSug(an, "Water temp"); !ok {
		t.Fatal("expected a water temperature suggestion")
	} else if !strings.Contains(s.Target, "94") {
		t.Errorf("expected warming to 94°C, got %q", s.Target)
	}
	if s, ok := findSug(an, "Grind size"); !ok || !strings.Contains(s.Target, "finer") {
		t.Errorf("expected a finer grind suggestion, got %+v", s)
	}
	if s, ok := findSug(an, "Brew time"); !ok {
		t.Fatal("expected a brew time suggestion")
	} else if !strings.Contains(s.Target, "80") { // clamped to band min for light-medium
		t.Errorf("expected 80 s (band minimum), got %q", s.Target)
	}
}

// A dark-roast recipe brewed with light-roast parameters must be flagged
// even without any evaluations.
func TestRoastWindowBaseline(t *testing.T) {
	r := Recipe{
		Name: "too hot", Roast: 7, DoseG: 15, WaterG: 210, TempC: 95, BrewSec: 120,
	}
	an := analyze(r)

	for _, c := range an.BandChecks {
		if (c.Param == "Water temp" || c.Param == "Brew time") && c.OK {
			t.Errorf("expected %s to fall outside the extra-dark window", c.Param)
		}
	}
	s, ok := findSug(an, "Water temp")
	if !ok {
		t.Fatal("expected a temperature suggestion without evaluations")
	}
	if s.Target != "83°C" {
		t.Errorf("expected cooling to the band maximum 83°C, got %q", s.Target)
	}
	// evaluation-driven rules must clamp to the window as well
	if an.Verdict != "no evaluations yet" {
		t.Errorf("unexpected verdict %q", an.Verdict)
	}
}

// The evaluation rule for brew time and the window rule must merge into one
// suggestion whose target stays inside the window.
func TestSuggestionsMergeInsideWindow(t *testing.T) {
	r := Recipe{
		Name: "long dark", Roast: 6, DoseG: 16, WaterG: 224, TempC: 95, BrewSec: 120,
		Evals: []Evaluation{
			eval(4, 2, 3, 6, 4, 4, 3),
		},
	}
	an := analyze(r)

	timeSugs := 0
	for _, s := range an.Suggestions {
		if s.Param == "Brew time" {
			timeSugs++
		}
	}
	if timeSugs != 1 {
		t.Fatalf("expected exactly one brew time suggestion, got %d", timeSugs)
	}
	s, _ := findSug(an, "Brew time")
	// 120 * 0.85 = 102, but the dark-roast window ends at 70 s
	if s.Target != "70 s" {
		t.Errorf("expected the target clamped to the window (70 s), got %q", s.Target)
	}
	if !strings.Contains(s.Reason, "45–70 s window") || !strings.Contains(s.Reason, "shorten contact") {
		t.Errorf("expected both reasons to be merged, got %q", s.Reason)
	}
}

func TestBalanceAndTrend(t *testing.T) {
	even := map[string]float64{"acidity": 4, "sweetness": 4, "bitterness": 4,
		"body": 4, "aroma": 4, "aftertaste": 4}
	if b := balanceIndex(even); b != 100 {
		t.Errorf("even scores should give balance 100, got %d", b)
	}
	spiky := map[string]float64{"acidity": 7, "sweetness": 1, "bitterness": 4,
		"body": 4, "aroma": 4, "aftertaste": 4}
	if b := balanceIndex(spiky); b != 0 {
		t.Errorf("max spread should give balance 0, got %d", b)
	}

	r := Recipe{Roast: 4, DoseG: 15, WaterG: 225, Evals: []Evaluation{
		eval(4, 4, 4, 4, 4, 4, 3),
		eval(4, 4, 4, 4, 4, 4, 5),
	}}
	if got := analyze(r).Trend; got != "improving ↑" {
		t.Errorf("expected improving trend, got %q", got)
	}
	if got := analyze(Recipe{Roast: 4, DoseG: 15, WaterG: 225}).Trend; got != "not enough data" {
		t.Errorf("empty history should not be a trend, got %q", got)
	}
}

// A healthy recipe inside its window with good scores needs no changes.
func TestHealthyRecipeHasNoSuggestions(t *testing.T) {
	r := Recipe{
		Name: "good", Roast: 4, DoseG: 15, WaterG: 225, TempC: 90, BrewSec: 75,
		Grind: "medium", Method: "Standard", Filter: "Paper",
		Evals: []Evaluation{
			eval(5, 5, 4, 5, 5, 5, 6),
			eval(5, 5, 4, 5, 5, 5, 6),
		},
	}
	an := analyze(r)
	if len(an.Suggestions) != 0 {
		for _, s := range an.Suggestions {
			t.Errorf("unexpected suggestion: %+v", s)
		}
	}
	if an.Verdict != "excellent – you nailed it" {
		t.Errorf("unexpected verdict %q", an.Verdict)
	}
	if an.Samples != 2 {
		t.Errorf("expected 2 samples, got %d", an.Samples)
	}
}
