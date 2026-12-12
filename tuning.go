package main

import (
	"fmt"
	"math"
	"strings"
)

// roastBand is a starting point, not a limit on taste-driven experiments.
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

func bandFor(roast int) roastBand {
	if b, ok := roastBands[roast]; ok {
		return b
	}
	return roastBands[4]
}

func roastOptions() []string {
	opts := make([]string, 7)
	for i := 1; i <= 7; i++ {
		opts[i-1] = fmt.Sprintf("%d – %s", i, roastBands[i].Name)
	}
	return opts
}

// sensoryAxes and Evaluation.scores share the order used in the rating form.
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

const (
	minTempC   = 60
	maxTempC   = 100
	minBrewSec = 10
	maxBrewSec = 600
)

func (e Evaluation) scores() [7]int {
	return [7]int{e.Acidity, e.Sweetness, e.Bitterness, e.Body, e.Aroma, e.Aftertaste, e.Overall}
}

func (e Evaluation) valid() bool {
	for _, s := range e.scores() {
		if s < 1 || s > 7 {
			return false
		}
	}
	return true
}

// Suggestion is one next-brew experiment, or an alternative to the first.
type Suggestion struct {
	Param, Current, Target, Reason string
	OutsideWindow                  bool
}

type BandCheck struct {
	Param, Current, Window string
	OK                     bool
	Unchecked              bool // a value hasn't been recorded
}

type Analysis struct {
	Recipe      Recipe
	Samples     int // up to five valid ratings for the current brew revision
	Earlier     int // ratings from earlier settings, still in recipe history
	Invalid     int // current ratings outside the 1–7 scale
	Averages    map[string]float64
	OverallAvg  float64
	Trend       string
	Verdict     string
	Guidance    string
	Band        roastBand
	BandChecks  []BandCheck
	Suggestions []Suggestion
}

func analyze(r Recipe) Analysis {
	b := bandFor(r.Roast)
	an := Analysis{
		Recipe: r, Band: b, BandChecks: bandChecks(r, b),
		Averages: make(map[string]float64), Trend: "not enough data", Verdict: verdictFor(0, 0),
	}
	// Ratings are appended in logging order. Walk backwards to select the
	// latest usable cups without changing the order of the stored history.
	var recent []Evaluation
	for i := len(r.Evals) - 1; i >= 0; i-- {
		e := r.Evals[i]
		switch {
		case e.BrewRevision != r.BrewRevision:
			an.Earlier++
		case !e.valid():
			an.Invalid++
		case len(recent) < 5:
			recent = append(recent, e)
		}
	}
	an.Samples = len(recent)
	if an.Samples == 0 {
		an.Guidance = "Brew and rate these settings to get taste-based advice. The roast window is only a starting point."
		an.Suggestions = baselineSuggestions(r, b)
		return an
	}

	var overall int
	for _, e := range recent {
		scores := e.scores()
		for i, ax := range sensoryAxes {
			an.Averages[ax.Key] += float64(scores[i])
		}
		overall += e.Overall
	}
	for k := range an.Averages {
		an.Averages[k] /= float64(an.Samples)
	}
	an.OverallAvg = float64(overall) / float64(an.Samples)
	an.Averages["overall"] = an.OverallAvg
	an.Trend = trendOf(recent)
	an.Verdict = verdictFor(an.OverallAvg, an.Samples)
	an.Guidance, an.Suggestions = tasteSuggestions(r, b, recent, an.OverallAvg)
	return an
}

func baselineSuggestions(r Recipe, b roastBand) []Suggestion {
	var sugs []Suggestion
	if target := math.Max(b.TempMin, math.Min(b.TempMax, r.TempC)); target != r.TempC && tempLabel(target) != tempLabel(r.TempC) {
		sugs = append(sugs, Suggestion{Param: "Water temp", Current: tempLabel(r.TempC), Target: tempLabel(target), Reason: "Try the nearest edge of the roast window before judging this cup."})
	}
	if target := clamp(r.BrewSec, b.TimeMin, b.TimeMax); target != r.BrewSec {
		sugs = append(sugs, Suggestion{Param: "Brew time", Current: timeLabel(r.BrewSec), Target: timeLabel(target), Reason: "Try the nearest edge of the suggested contact-time window."})
	}
	if ratio := r.Ratio(); ratio > 0 && !ratioInBand(ratio, b) {
		target := math.Max(b.RatioMin, math.Min(b.RatioMax, ratio))
		sugs = append(sugs, Suggestion{Param: "Dose ratio", Current: r.RatioLabel(), Target: "1:" + fmtRatio(target), Reason: "Use the nearest edge of the suggested strength window; keep the coffee dose fixed and adjust the water."})
	}
	if window, ok := grinder.mappedRange(b.Grind); ok && r.GrindNumber != nil && !window.contains(*r.GrindNumber) {
		target := clamp(*r.GrindNumber, window.From, window.To)
		sugs = append(sugs, Suggestion{
			Param: "Grind size", Current: grindLabel(r), Target: fmt.Sprint(target),
			Reason: "Try the nearest edge of the mapped roast grind window before judging this cup.",
		})
	}
	return sugs
}

type symptom int

const (
	noSignal symptom = iota
	bitterCup
	sourCup
	harshCup
)

func extractionSignal(e Evaluation) symptom {
	// Strong acidity and bitterness together are ambiguous, even if the cup
	// isn't sweet. Don't prescribe more or less extraction based on that alone.
	switch {
	case e.Acidity >= 5 && e.Bitterness >= 5:
		return harshCup
	case e.Bitterness >= 5 && e.Sweetness <= 4:
		return bitterCup
	case e.Acidity >= 5 && e.Sweetness <= 4:
		return sourCup
	default:
		return noSignal
	}
}

func tasteSuggestions(r Recipe, b roastBand, recent []Evaluation, overall float64) (string, []Suggestion) {
	if overall >= 6 {
		return "You liked these settings. Keep them as a reference, even if they sit outside the roast window.", nil
	}
	var votes [harshCup + 1]int
	var thin, flat int
	for _, e := range recent {
		votes[extractionSignal(e)]++
		if e.Body <= 3 {
			thin++
		}
		if e.Acidity <= 3 && e.Sweetness <= 3 && e.Bitterness <= 3 {
			flat++
		}
	}
	half := len(recent) / 2
	switch {
	case votes[harshCup] > half:
		return "High acidity and bitterness together don't point to a clear extraction direction. Repeat these settings with a consistent pour, stir and press before changing a dial.", nil
	case votes[bitterCup] > half:
		return extractionExperiment(r, b, "Bitterness with low sweetness can indicate too much extraction.", -1)
	case votes[sourCup] > half:
		return extractionExperiment(r, b, "High acidity with low sweetness can indicate too little extraction.", 1)
	case votes[noSignal] != len(recent):
		return "Recent cups don't agree on an extraction pattern. Repeat these settings before tuning.", nil
	case thin > half && r.Ratio() > 0:
		dose := math.Round((r.DoseG+r.DoseG*0.05)*10) / 10
		if dose > r.DoseG && !math.IsInf(dose, 0) {
			return "Light body can be a strength issue rather than an extraction issue.", []Suggestion{{
				Param: "Coffee dose", Current: fmtGrams(r.DoseG), Target: fmtGrams(dose),
				Reason:        "Keep the water amount fixed and use about 5% more coffee to test a stronger cup.",
				OutsideWindow: !ratioInBand(r.WaterG/dose, b),
			}}
		}
	case flat > half:
		return extractionExperiment(r, b, "The cup reads as flat. A small increase in extraction may help.", 1)
	}
	return "No clear tuning signal. Repeat these settings or describe what you'd like to change in the tasting notes for your next comparison.", nil
}

func extractionExperiment(r Recipe, b roastBand, guidance string, direction int) (string, []Suggestion) {
	var sugs []Suggestion
	add := func(param, current, target, reason string, outside bool) {
		if current != target {
			sugs = append(sugs, Suggestion{param, current, target, reason, outside})
		}
	}
	if r.TempC >= minTempC && r.TempC <= maxTempC {
		target := math.Max(minTempC, math.Min(maxTempC, r.TempC+float64(2*direction)))
		add("Water temp", tempLabel(r.TempC), tempLabel(target), "Change only the water temperature to test the extraction direction.", target < b.TempMin || target > b.TempMax)
	}
	if r.BrewSec >= minBrewSec && r.BrewSec <= maxBrewSec {
		step := max(1, int(math.Round(float64(r.BrewSec)*0.15)))
		target := clamp(r.BrewSec+direction*step, minBrewSec, maxBrewSec)
		add("Brew time", timeLabel(r.BrewSec), timeLabel(target), "Try a different contact time while keeping temperature and grind fixed.", target < b.TimeMin || target > b.TimeMax)
	}
	step := "one step finer"
	if direction < 0 {
		step = "one step coarser"
	}
	if r.GrindNumber != nil {
		current := *r.GrindNumber
		if grinder.Full.contains(current) && (direction > 0 && current > grinder.Full.From || direction < 0 && current < grinder.Full.To) {
			target := current - direction // lower clicks are finer
			window, mapped := grinder.mappedRange(b.Grind)
			add("Grind size", grindLabel(r), fmt.Sprint(target), "Go "+step+" and keep contact time fixed.", mapped && !window.contains(target))
		}
	} else if grindDescription(r.Grind) != "" {
		add("Grind size", grindLabel(r), step, "Keep contact time fixed. Record the actual click to get a numeric target next time.", false)
	}
	if len(sugs) == 0 {
		guidance += " No usable adjustment is available in that direction."
		if r.GrindNumber == nil {
			guidance += " Record the grind setting to make it a usable comparison."
		}
	}
	return guidance, sugs
}

func ratioInBand(ratio float64, b roastBand) bool {
	return ratio >= b.RatioMin-0.05 && ratio <= b.RatioMax+0.05
}

func tempLabel(temp float64) string { return fmtRatio(temp) + "°C" }
func timeLabel(seconds int) string  { return fmt.Sprintf("%d s", seconds) }

func bandChecks(r Recipe, b roastBand) []BandCheck {
	checks := []BandCheck{
		{Param: "Water temp", Current: tempLabel(r.TempC), Window: fmt.Sprintf("%.0f–%.0f°C", b.TempMin, b.TempMax), OK: r.TempC >= b.TempMin && r.TempC <= b.TempMax},
		{Param: "Brew time", Current: timeLabel(r.BrewSec), Window: fmt.Sprintf("%d–%d s", b.TimeMin, b.TimeMax), OK: r.BrewSec >= b.TimeMin && r.BrewSec <= b.TimeMax},
	}
	if ratio := r.Ratio(); ratio > 0 {
		checks = append(checks, BandCheck{Param: "Dose ratio", Current: r.RatioLabel(), Window: "1:" + fmtRatio(b.RatioMin) + "–1:" + fmtRatio(b.RatioMax), OK: ratioInBand(ratio, b)})
	}
	if window, ok := grinder.mappedRange(b.Grind); ok {
		checks = append(checks, BandCheck{
			Param: "Grind size", Current: grindNumberLabel(r.GrindNumber), Window: fmt.Sprintf("%s (%s)", b.Grind, window),
			OK: r.GrindNumber != nil && window.contains(*r.GrindNumber), Unchecked: r.GrindNumber == nil,
		})
	}
	return checks
}

// trendOf uses the fitted change across all the recent cups (newest first),
// requiring a full point of change before calling it improving or declining.
func trendOf(recent []Evaluation) string {
	if len(recent) < 2 {
		return "not enough data"
	}
	span := float64(len(recent) - 1)
	var cross, variance float64
	for i, e := range recent {
		x := span/2 - float64(i)
		cross += x * float64(e.Overall)
		variance += x * x
	}
	switch change := cross / variance * span; {
	case change >= 1:
		return "improving ↑"
	case change <= -1:
		return "declining ↓"
	default:
		return "steady →"
	}
}

func verdictFor(avg float64, samples int) string {
	if samples == 0 {
		return "no usable ratings for these settings"
	}
	switch {
	case avg >= 6:
		return "excellent – you nailed it"
	case avg >= 5:
		return "very good"
	case avg >= 4:
		return "good, with room to tune"
	case avg >= 3:
		return "needs work"
	default:
		return "revisit the fundamentals"
	}
}

func agitationLabel(r Recipe) string {
	if strings.TrimSpace(r.Agitation) == "" {
		return "none noted"
	}
	return r.Agitation
}
