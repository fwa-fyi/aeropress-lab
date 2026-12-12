package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// roastBand is the recommended parameter window for one roast level.
// It is guidance, not a rule: the evaluation-driven suggestions can
// deliberately step outside it (they are marked as such in the report).
type roastBand struct {
	Name     string
	TempMin  float64
	TempMax  float64
	Grind    string
	TimeMin  int
	TimeMax  int
	RatioMin float64 // water grams per gram of coffee, 16 = 1:16
	RatioMax float64
	Hint     string
}

// roastBands covers the 1 (light) to 7 (heavy/dark) roast scale.
var roastBands = map[int]roastBand{
	1: {
		Name: "Light", TempMin: 94, TempMax: 96, Grind: "medium-fine to fine",
		TimeMin: 90, TimeMax: 120, RatioMin: 16, RatioMax: 17,
		Hint: "Light roasts are dense and slow to extract: push the water hot, grind fine and give it contact time.",
	},
	2: {
		Name: "Light-medium", TempMin: 92, TempMax: 95, Grind: "medium-fine",
		TimeMin: 80, TimeMax: 110, RatioMin: 15.5, RatioMax: 16.5,
		Hint: "Approaching medium: keep the heat up, but back off the grind if the cup turns ashy.",
	},
	3: {
		Name: "Medium-light", TempMin: 91, TempMax: 94, Grind: "medium-fine",
		TimeMin: 75, TimeMax: 100, RatioMin: 15, RatioMax: 16.5,
		Hint: "A versatile middle: hot water and a slightly finer grind usually show the most origin character.",
	},
	4: {
		Name: "Medium", TempMin: 88, TempMax: 92, Grind: "medium",
		TimeMin: 60, TimeMax: 90, RatioMin: 15, RatioMax: 16,
		Hint: "Medium roasts sit in the middle: balanced water, a medium grind and moderate contact are a safe base.",
	},
	5: {
		Name: "Medium-dark", TempMin: 85, TempMax: 89, Grind: "medium-coarse",
		TimeMin: 50, TimeMax: 80, RatioMin: 14.5, RatioMax: 15.5,
		Hint: "Darker beans extract easily: ease off the temperature and keep the brew short to avoid bitterness.",
	},
	6: {
		Name: "Dark", TempMin: 82, TempMax: 86, Grind: "coarse",
		TimeMin: 45, TimeMax: 70, RatioMin: 14, RatioMax: 15,
		Hint: "Dark roasts are brittle and extract fast: cooler water, coarser grind and short contact keep ash away.",
	},
	7: {
		Name: "Extra dark", TempMin: 79, TempMax: 83, Grind: "coarse",
		TimeMin: 30, TimeMax: 60, RatioMin: 13.5, RatioMax: 15,
		Hint: "Extra dark roasts give up their soluble material immediately: the coolest water and shortest brew of all.",
	},
}

// bandFor returns the band for a roast level, falling back to medium.
func bandFor(roast int) roastBand {
	if b, ok := roastBands[roast]; ok {
		return b
	}
	return roastBands[4]
}

// roastOptions builds the select entries for the recipe form: "1 – Light", ...
func roastOptions() []string {
	opts := make([]string, 7)
	for i := 1; i <= 7; i++ {
		opts[i-1] = fmt.Sprintf("%d – %s", i, roastBands[i].Name)
	}
	return opts
}

// sensoryAxes are the six scored senses (Overall is handled separately).
var sensoryAxes = []struct {
	Key   string
	Label string
}{
	{"acidity", "Acidity"},
	{"sweetness", "Sweetness"},
	{"bitterness", "Bitterness"},
	{"body", "Body"},
	{"aroma", "Aroma"},
	{"aftertaste", "Aftertaste"},
}

// Suggestion is one concrete tuning change for the next brew.
type Suggestion struct {
	Param    string // e.g. "Water temp"
	Current  string // e.g. "95°C"
	Target   string // e.g. "93°C" or "one step coarser"
	Reason   string
	Priority int // 1 = fix this first
}

// BandCheck compares one recipe parameter against its roast window.
type BandCheck struct {
	Param   string
	Current string
	Window  string
	OK      bool
}

// Analysis is the full tuning report for one recipe.
type Analysis struct {
	Recipe      Recipe
	Samples     int // evaluations taken into account (last up to 5)
	Averages    map[string]float64
	OverallAvg  float64
	Balance     int    // 0..100, how evenly the six senses are expressed
	Trend       string // improving | steady | declining | not enough data
	Verdict     string
	Band        roastBand
	BandChecks  []BandCheck
	Suggestions []Suggestion
}

// analyze combines the roast-window baseline with score-driven rules.
func analyze(r Recipe) Analysis {
	b := bandFor(r.Roast)
	an := Analysis{
		Recipe:     r,
		Band:       b,
		Averages:   map[string]float64{},
		BandChecks: bandChecks(r, b),
		Trend:      "not enough data",
		Verdict:    verdictFor(0, 0),
	}

	// --- baseline suggestions: work even without any evaluation ----------
	var sugs []Suggestion
	temp := fmt.Sprintf("%.0f°C", r.TempC)
	if r.TempC < b.TempMin {
		sugs = addSuggestion(sugs, Suggestion{
			Param: "Water temp", Current: temp,
			Target:   fmt.Sprintf("%.0f°C", b.TempMin),
			Reason:   fmt.Sprintf("water is below the %.0f–%.0f°C window for a %s roast", b.TempMin, b.TempMax, b.Name),
			Priority: 2,
		})
	} else if r.TempC > b.TempMax {
		sugs = addSuggestion(sugs, Suggestion{
			Param: "Water temp", Current: temp,
			Target:   fmt.Sprintf("%.0f°C", b.TempMax),
			Reason:   fmt.Sprintf("water is above the %.0f–%.0f°C window for a %s roast", b.TempMin, b.TempMax, b.Name),
			Priority: 2,
		})
	}
	if r.BrewSec < b.TimeMin {
		sugs = addSuggestion(sugs, Suggestion{
			Param: "Brew time", Current: fmt.Sprintf("%d s", r.BrewSec),
			Target:   fmt.Sprintf("%d s", b.TimeMin),
			Reason:   fmt.Sprintf("contact time is short for a %s roast (%d–%d s)", b.Name, b.TimeMin, b.TimeMax),
			Priority: 2,
		})
	} else if r.BrewSec > b.TimeMax {
		sugs = addSuggestion(sugs, Suggestion{
			Param: "Brew time", Current: fmt.Sprintf("%d s", r.BrewSec),
			Target:   fmt.Sprintf("%d s", b.TimeMax),
			Reason:   fmt.Sprintf("contact time exceeds the %d–%d s window for a %s roast", b.TimeMin, b.TimeMax, b.Name),
			Priority: 2,
		})
	}
	if ratio := r.Ratio(); ratio > 0 {
		switch {
		case ratio > b.RatioMax+0.05:
			sugs = addSuggestion(sugs, Suggestion{
				Param: "Dose ratio", Current: r.RatioLabel(),
				Target:   "1:" + fmtRatio(b.RatioMax),
				Reason:   fmt.Sprintf("the brew is weaker than the 1:%s–1:%s window for a %s roast", fmtRatio(b.RatioMin), fmtRatio(b.RatioMax), b.Name),
				Priority: 3,
			})
		case ratio < b.RatioMin-0.05:
			sugs = addSuggestion(sugs, Suggestion{
				Param: "Dose ratio", Current: r.RatioLabel(),
				Target:   "1:" + fmtRatio(b.RatioMin),
				Reason:   fmt.Sprintf("the brew is stronger than the 1:%s–1:%s window for a %s roast", fmtRatio(b.RatioMin), fmtRatio(b.RatioMax), b.Name),
				Priority: 3,
			})
		}
	}

	// --- score-driven suggestions: need at least one evaluation ---------
	n := len(r.Evals)
	samples := n
	if samples > 5 {
		samples = 5 // weight recent brews, ignore ancient history
	}
	start := n - samples
	if samples > 0 {
		sums := map[string]float64{}
		for _, e := range r.Evals[start:] {
			sums["acidity"] += float64(e.Acidity)
			sums["sweetness"] += float64(e.Sweetness)
			sums["bitterness"] += float64(e.Bitterness)
			sums["body"] += float64(e.Body)
			sums["aroma"] += float64(e.Aroma)
			sums["aftertaste"] += float64(e.Aftertaste)
			sums["overall"] += float64(e.Overall)
		}
		for k, v := range sums {
			an.Averages[k] = v / float64(samples)
		}
	}
	an.Samples = samples

	if samples > 0 {
		av := an.Averages
		acid, sweet, bitter := av["acidity"], av["sweetness"], av["bitterness"]
		body, after, overall := av["body"], av["aftertaste"], av["overall"]
		an.OverallAvg = overall
		an.Balance = balanceIndex(av)
		an.Trend = trendOf(r.Evals[start:])
		an.Verdict = verdictFor(overall, samples)

		// Symptom rules. Each rule proposes a set of parameter changes;
		// addSuggestion merges rules that touch the same parameter.
		over := bitter >= 4.5 && sweet <= 4.0
		under := acid >= 4.5 && sweet <= 4.0 && bitter < 4.5
		harsh := !over && acid >= 4.5 && bitter >= 4.5
		thin := body <= 3.5
		flat := !over && !under && !harsh && acid < 4.5 && sweet <= 3.5 && bitter <= 3.5

		if over {
			// Evaluation rules are clamped to the roast window so the report
			// never contradicts itself with two different targets.
			cool := math.Max(75, r.TempC-2)
			if cool > b.TempMax {
				cool = b.TempMax
			}
			short := int(math.Round(float64(r.BrewSec) * 0.85))
			if short > b.TimeMax {
				short = b.TimeMax
			}
			sugs = addSuggestion(sugs, Suggestion{
				Param: "Water temp", Current: temp, Target: fmt.Sprintf("%.0f°C", cool),
				Reason:   fmt.Sprintf("bitterness %.1f against sweetness %.1f reads as over-extraction — cool the water ~2°C", bitter, sweet),
				Priority: 1,
			})
			sugs = addSuggestion(sugs, Suggestion{
				Param: "Brew time", Current: fmt.Sprintf("%d s", r.BrewSec), Target: fmt.Sprintf("%d s", short),
				Reason:   "shorten contact by about 15% to stop the bitter compounds",
				Priority: 1,
			})
			sugs = addSuggestion(sugs, Suggestion{
				Param: "Grind size", Current: grindLabel(r), Target: "one step coarser",
				Reason:   "a coarser grind slows extraction and cleans up the finish",
				Priority: 1,
			})
			sugs = addSuggestion(sugs, Suggestion{
				Param: "Agitation", Current: agitationLabel(r), Target: "stir less",
				Reason:   "less turbulence keeps you from extracting the harsh parts",
				Priority: 2,
			})
		}
		if under {
			warm := math.Min(96, r.TempC+2)
			if warm < b.TempMin {
				warm = b.TempMin
			}
			longer := int(math.Round(float64(r.BrewSec) * 1.15))
			if longer < b.TimeMin {
				longer = b.TimeMin
			}
			sugs = addSuggestion(sugs, Suggestion{
				Param: "Water temp", Current: temp, Target: fmt.Sprintf("%.0f°C", warm),
				Reason:   fmt.Sprintf("acidity %.1f with low sweetness %.1f reads as under-extraction — raise the water ~2°C", acid, sweet),
				Priority: 1,
			})
			sugs = addSuggestion(sugs, Suggestion{
				Param: "Brew time", Current: fmt.Sprintf("%d s", r.BrewSec), Target: fmt.Sprintf("%d s", longer),
				Reason:   "extend contact by about 15% to finish the extraction",
				Priority: 1,
			})
			sugs = addSuggestion(sugs, Suggestion{
				Param: "Grind size", Current: grindLabel(r), Target: "one step finer",
				Reason:   "a finer grind gives the water more to work with",
				Priority: 1,
			})
			sugs = addSuggestion(sugs, Suggestion{
				Param: "Agitation", Current: agitationLabel(r), Target: "add one stir",
				Reason:   "one extra stir early on evens out an uneven extraction",
				Priority: 2,
			})
		}
		if harsh {
			cool := math.Max(75, r.TempC-1)
			if cool > b.TempMax {
				cool = b.TempMax
			}
			sugs = addSuggestion(sugs, Suggestion{
				Param: "Water temp", Current: temp, Target: fmt.Sprintf("%.0f°C", cool),
				Reason:   fmt.Sprintf("high acidity %.1f together with bitterness %.1f means a harsh cup — cool slightly and even out the pour", acid, bitter),
				Priority: 1,
			})
			sugs = addSuggestion(sugs, Suggestion{
				Param: "Grind size", Current: grindLabel(r), Target: "one step coarser",
				Reason:   "coarsening reduces the sharp, ashy edge",
				Priority: 1,
			})
		}
		if thin {
			sugs = addSuggestion(sugs, Suggestion{
				Param: "Grind size", Current: grindLabel(r), Target: "one step finer",
				Reason:   fmt.Sprintf("body %.1f is light — a finer grind builds viscosity", body),
				Priority: 2,
			})
			if ratio := r.Ratio(); ratio > b.RatioMax+0.05 {
				sugs = addSuggestion(sugs, Suggestion{
					Param: "Dose ratio", Current: r.RatioLabel(), Target: "1:" + fmtRatio(b.RatioMin),
					Reason:   "strengthen the ratio to give the cup more weight",
					Priority: 2,
				})
			} else if r.DoseG > 0 {
				sugs = addSuggestion(sugs, Suggestion{
					Param: "Dose ratio", Current: r.RatioLabel(), Target: fmt.Sprintf("%.0f g coffee", r.DoseG+1),
					Reason:   "add about 1 g of coffee (or cut the water) for more body",
					Priority: 3,
				})
			}
			if strings.EqualFold(r.Filter, "Paper") {
				sugs = addSuggestion(sugs, Suggestion{
					Param: "Filter", Current: r.Filter, Target: "metal or double paper",
					Reason:   "a metal or double filter lets more oils through and adds body",
					Priority: 3,
				})
			}
		}
		if flat {
			sugs = addSuggestion(sugs, Suggestion{
				Param: "Agitation", Current: agitationLabel(r), Target: "stir more",
				Reason:   fmt.Sprintf("the profile is flat (sweetness %.1f, bitterness %.1f, acidity %.1f) — more agitation wakes it up", sweet, bitter, acid),
				Priority: 2,
			})
			if r.TempC <= b.TempMax {
				warm := math.Min(96, r.TempC+1)
				if warm > b.TempMax {
					warm = b.TempMax
				}
				sugs = addSuggestion(sugs, Suggestion{
					Param: "Water temp", Current: temp, Target: fmt.Sprintf("%.0f°C", warm),
					Reason:   "a touch more heat will lift the dull notes",
					Priority: 3,
				})
			}
		}
		if after <= 3 && overall >= 4 {
			sugs = addSuggestion(sugs, Suggestion{
				Param: "Dose ratio", Current: r.RatioLabel(), Target: "a little stronger",
				Reason:   fmt.Sprintf("aftertaste %.1f is short — a slightly stronger ratio extends the finish", after),
				Priority: 3,
			})
		}
	}

	sort.SliceStable(sugs, func(i, j int) bool { return sugs[i].Priority < sugs[j].Priority })
	an.Suggestions = sugs
	return an
}

// bandChecks compares the recipe parameters with the roast window.
func bandChecks(r Recipe, b roastBand) []BandCheck {
	checks := []BandCheck{
		{
			Param:   "Water temp",
			Current: fmt.Sprintf("%.0f°C", r.TempC),
			Window:  fmt.Sprintf("%.0f–%.0f°C", b.TempMin, b.TempMax),
			OK:      r.TempC >= b.TempMin && r.TempC <= b.TempMax,
		},
		{
			Param:   "Brew time",
			Current: fmt.Sprintf("%d s", r.BrewSec),
			Window:  fmt.Sprintf("%d–%d s", b.TimeMin, b.TimeMax),
			OK:      r.BrewSec >= b.TimeMin && r.BrewSec <= b.TimeMax,
		},
	}
	if ratio := r.Ratio(); ratio > 0 {
		checks = append(checks, BandCheck{
			Param:   "Dose ratio",
			Current: r.RatioLabel(),
			Window:  fmt.Sprintf("1:%s–1:%s", fmtRatio(b.RatioMin), fmtRatio(b.RatioMax)),
			OK:      ratio >= b.RatioMin-0.05 && ratio <= b.RatioMax+0.05,
		})
	}
	return checks
}

// addSuggestion appends s, merging it into an existing entry for the same
// parameter so the report never shows two conflicting changes for one dial.
func addSuggestion(list []Suggestion, s Suggestion) []Suggestion {
	for i := range list {
		if list[i].Param == s.Param {
			list[i].Reason += "; " + s.Reason
			if s.Priority <= list[i].Priority {
				list[i].Priority = s.Priority
				list[i].Target = s.Target
			}
			return list
		}
	}
	return append(list, s)
}

// balanceIndex rewards an even spread across the six senses: 100 means all
// scores are equal, 0 means one sense completely dominates.
func balanceIndex(av map[string]float64) int {
	min, max := 7.0, 1.0
	for _, ax := range sensoryAxes {
		v := av[ax.Key]
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	return int(math.Round(100 * (1 - (max-min)/6)))
}

func trendOf(window []Evaluation) string {
	if len(window) < 2 {
		return "not enough data"
	}
	switch d := window[len(window)-1].Overall - window[0].Overall; {
	case d >= 1:
		return "improving ↑"
	case d <= -1:
		return "declining ↓"
	default:
		return "steady →"
	}
}

func verdictFor(avg float64, samples int) string {
	if samples == 0 {
		return "no evaluations yet"
	}
	switch {
	case avg >= 6:
		return "excellent – you nailed it"
	case avg >= 5:
		return "very good"
	case avg >= 4:
		return "good, with clear room to tune"
	case avg >= 3:
		return "needs work"
	default:
		return "revisit the fundamentals"
	}
}

func grindLabel(r Recipe) string {
	if strings.TrimSpace(r.Grind) == "" {
		return "unset"
	}
	return r.Grind
}

func agitationLabel(r Recipe) string {
	if strings.TrimSpace(r.Agitation) == "" {
		return "none noted"
	}
	return r.Agitation
}
