package main

import (
	"fmt"
	"math"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// ratioCalc scales one brew amount against the other using the ratio of the
// recipe, which is fixed: pick coffee or water as the amount you enter and
// the other one is worked out from it.
type ratioCalc struct {
	sel   int     // 0 = coffee, 1 = water: the amount being entered
	dose  float64 // grams of coffee
	water float64 // grams of water
	ratio float64 // grams of water per gram of coffee, fixed by the recipe
}

// input returns the amount the arrow keys edit.
func (c ratioCalc) input() float64 {
	if c.sel == 0 {
		return c.dose
	}
	return c.water
}

// setInput sets the entered amount and works the other one out from the
// fixed ratio.
func (c *ratioCalc) setInput(v float64) {
	if c.sel == 0 {
		c.dose = v
		if c.ratio > 0 {
			c.water = round1(v * c.ratio)
		}
	} else {
		c.water = v
		if c.ratio > 0 {
			c.dose = round1(v / c.ratio)
		}
	}
}

// stepFor is the increment of one of the two rows.
func (c ratioCalc) stepFor(sel int) float64 {
	if sel == 0 {
		return 0.5 // coffee
	}
	return 5 // water
}

// nudge moves the entered amount by step and recomputes the other one.
// The value never drops to or below zero.
func (c *ratioCalc) nudge(step float64) {
	v := round1(c.input() + step)
	if v <= 0 {
		return
	}
	c.setInput(v)
}

// calcRow is one line of the calculator: its value, where it came from and
// how it compares with the saved recipe.
type calcRow struct {
	label   string
	value   string
	input   bool // the amount the user is entering
	fixed   bool // the recipe's ratio, never editable
	sel     bool
	recipe  string // value stored in the recipe
	matches bool
}

// rows renders coffee, water and the fixed ratio in a fixed order, marking
// which of the two amounts is the one being entered.
func (c ratioCalc) rows(r Recipe) []calcRow {
	close := func(a, b float64) bool { return math.Abs(a-b) < 0.055 }
	return []calcRow{
		{
			label: "Coffee", value: fmtGrams(c.dose),
			input: c.sel == 0, sel: c.sel == 0,
			recipe: fmtGrams(r.DoseG), matches: close(c.dose, r.DoseG),
		},
		{
			label: "Water", value: fmtGrams(c.water),
			input: c.sel == 1, sel: c.sel == 1,
			recipe: fmtGrams(r.WaterG), matches: close(c.water, r.WaterG),
		},
		{
			label: "Ratio", value: calcRatioLabel(c.ratio),
			fixed:  true,
			recipe: r.RatioLabel(), matches: close(c.ratio, r.Ratio()),
		},
	}
}

// brewView shows one recipe as a brewing sheet with a live calculator for
// the coffee and water amounts.
type brewView struct {
	app   *app
	id    string // recipe being brewed, "" = nothing open
	calc  ratioCalc
	dirty bool // calculator edited away from the saved recipe
	w, h  int
}

func newBrewView(a *app) *brewView { return &brewView{app: a} }

// open shows the brew sheet for one recipe with a fresh calculator.
func (v *brewView) open(id string) {
	v.id = id
	v.calc = ratioCalc{sel: 0}
	v.load()
}

// load resets the calculator from the saved recipe, keeping the selected
// amount. The ratio always comes from the recipe and is never edited.
func (v *brewView) load() {
	v.dirty = false
	r := v.app.store.Find(v.id)
	if r == nil {
		v.id = ""
		return
	}
	v.calc.dose, v.calc.water, v.calc.ratio = r.DoseG, r.WaterG, r.Ratio()
}

// refresh re-reads the recipe; a calculator the user edited by hand keeps
// its numbers until it is applied (enter) or reset (r).
func (v *brewView) refresh() {
	if v.id == "" {
		return
	}
	if v.dirty {
		if v.app.store.Find(v.id) == nil {
			v.id = ""
		}
		return
	}
	v.load()
}

func (v *brewView) setSize(w, h int) { v.w, v.h = w, h }

// adjust moves the entered amount by one (or ten) steps of its own size.
func (v *brewView) adjust(dir float64) {
	before := v.calc.input()
	v.calc.nudge(dir * v.calc.stepFor(v.calc.sel))
	if v.calc.input() != before {
		v.dirty = true
	}
}

// apply writes the calculated coffee and water amounts back to the recipe.
// The ratio is untouched: both amounts stay tied to it.
func (v *brewView) apply() {
	r := v.app.store.Find(v.id)
	if r == nil {
		v.id = ""
		return
	}
	if !v.dirty {
		v.app.status = "Nothing to apply – the calculator matches the recipe"
		return
	}
	updated := *r
	updated.DoseG, updated.WaterG = v.calc.dose, v.calc.water
	updated.UpdatedAt = time.Now()
	if err := v.app.store.saveRecipe(updated); err != nil {
		v.app.status = "Save failed: " + err.Error()
		return
	}
	v.dirty = false
	v.app.status = fmt.Sprintf("Applied %s coffee · %s water (%s) to %q",
		fmtGrams(r.DoseG), fmtGrams(r.WaterG), r.RatioLabel(), r.Name)
	v.app.recipes.refresh()
	v.app.refreshSideViews()
}

func (v *brewView) Update(msg tea.Msg) tea.Cmd {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return nil
	}
	key := k.String()

	if v.id == "" {
		switch key {
		case "q":
			return tea.Quit
		case "esc":
			v.app.tab = tabRecipes
		}
		return nil
	}

	switch key {
	case "esc":
		v.app.tab = tabRecipes
		return nil
	case "q":
		return tea.Quit
	case "up":
		v.calc.sel = 0 // coffee
	case "down":
		v.calc.sel = 1 // water
	case "left":
		v.adjust(-1)
	case "right":
		v.adjust(1)
	case "shift+left":
		v.adjust(-10)
	case "shift+right":
		v.adjust(10)
	case "r":
		v.load()
		v.app.status = "Calculator reset to the saved recipe"
	case "enter":
		v.apply()
	case "v":
		return v.app.openEval(v.id)
	}
	return nil
}

func (v *brewView) View() string {
	if v.id == "" {
		return styleHint.Render("No recipe open – go to the Recipes tab and press b to brew one.")
	}
	r := v.app.store.Find(v.id)
	if r == nil {
		v.id = ""
		return styleHint.Render("That recipe is gone – go to the Recipes tab and press b.")
	}
	return brewScreen(*r, v.calc, v.w)
}

func (v *brewView) hint() string {
	if v.id == "" {
		return "esc back · tab switch · q quit"
	}
	return "↑↓ coffee/water · ←→ adjust · enter apply · r reset · v rate · esc back"
}

// brewScreen renders the brewing sheet plus the amount calculator.
func brewScreen(r Recipe, c ratioCalc, w int) string {
	b := bandFor(r.Roast)
	var sb strings.Builder

	sb.WriteString(styleSection.Render("Brew: "+r.Name) + "\n")
	meta := fmt.Sprintf("%s roast (level %d) · %s · %s filter · %s · %d s · %s",
		b.Name, r.Roast, r.Method, r.Filter, tempLabel(r.TempC), r.BrewSec, grindLabel(r))
	sb.WriteString(styleHint.Render(wrapText(meta, w-2)) + "\n\n")

	sb.WriteString(styleSection.Render("Recipe as saved") + "\n")
	rows := [][2]string{
		{"Coffee", fmtGrams(r.DoseG)},
		{"Water", fmtGrams(r.WaterG) + "  (" + r.RatioLabel() + ")"},
		{"Temperature", fmt.Sprintf("%s   (window %.0f–%.0f°C)", tempLabel(r.TempC), b.TempMin, b.TempMax)},
		{"Brew time", fmt.Sprintf("%d s    (window %d–%d s)", r.BrewSec, b.TimeMin, b.TimeMax)},
		{"Grind", grindLabel(r)},
		{"Agitation", agitationLabel(r)},
	}
	for _, row := range rows {
		sb.WriteString("  " + styleLabel.Render(padRight(row[0], 13)) + styleValue.Render(row[1]) + "\n")
	}

	sb.WriteString("\n" + styleSection.Render("Coffee & water calculator") + "\n")
	howTo := "the recipe ratio " + calcRatioLabel(c.ratio) + " is fixed – set the coffee or the water amount and the other one follows"
	for _, ln := range strings.Split(wrapText(howTo, w-4), "\n") {
		sb.WriteString("  " + styleHint.Render(ln) + "\n")
	}
	for _, row := range c.rows(r) {
		sb.WriteString("  " + brewRowLine(row) + "\n")
	}
	sb.WriteString("\n  " + windowLine(b, c.ratio) + "\n")

	if strings.TrimSpace(r.Notes) != "" {
		sb.WriteString("\n" + styleSection.Render("Notes") + "\n")
		for _, ln := range strings.Split(wrapText(r.Notes, w-4), "\n") {
			sb.WriteString("  " + styleValue.Render(ln) + "\n")
		}
	}
	return sb.String()
}

// brewRowLine renders one calculator row: marker, label, value, role and –
// when the calculator was edited – the value stored in the recipe.
func brewRowLine(row calcRow) string {
	marker := "  "
	if row.sel {
		marker = styleSelRow.Render("▸") + " "
	}
	label := padRight(row.label, 8)
	value := padRight(row.value, 11)

	role := styleHint.Render("(computed)")
	switch {
	case row.fixed:
		role = styleHint.Render("(recipe ratio)")
	case row.input:
		role = styleHint.Render("(input)")
	}

	var line string
	if row.sel {
		line = marker + styleSelRow.Render(label) + styleSelValue.Render(value) + " " + role
	} else {
		line = marker + styleValue.Render(label) + styleValue.Render(value) + " " + role
	}
	if !row.matches {
		line += "  " + styleHint.Render("recipe "+row.recipe)
	}
	return line
}

// windowLine compares the recipe's ratio with the roast window.
func windowLine(b roastBand, ratio float64) string {
	window := fmt.Sprintf("1:%s–1:%s", fmtRatio(b.RatioMin), fmtRatio(b.RatioMax))
	if ratio <= 0 {
		return styleHint.Render("this recipe has no ratio yet – set a coffee dose and a water amount")
	}
	label := "1:" + fmtRatio(ratio)
	if !ratioInBand(ratio, b) {
		return styleBad.Render(fmt.Sprintf("%s is outside the %s window (%s)", label, b.Name, window))
	}
	return styleGood.Render(fmt.Sprintf("%s sits inside the %s window (%s)", label, b.Name, window))
}

// fmtGrams formats a weight without a trailing ".0": 16.0 -> "16 g".
func fmtGrams(v float64) string {
	if v <= 0 {
		return "–"
	}
	return fmtRatio(v) + " g"
}

// calcRatioLabel renders a ratio as "1:14.7" (or "–" when there is none).
func calcRatioLabel(ratio float64) string {
	if ratio <= 0 {
		return "–"
	}
	return "1:" + fmtRatio(ratio)
}

// round1 keeps the arrow-key arithmetic free of floating point noise.
func round1(v float64) float64 { return math.Round(v*10) / 10 }
