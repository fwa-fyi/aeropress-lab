package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type fieldKind int

const (
	fieldText fieldKind = iota
	fieldNumber
	fieldSelect
)

// Field indexes inside formView.fields.
const (
	fName = iota
	fRoast
	fDose
	fWater
	fTemp
	fTime
	fGrind
	fGrindNumber
	fMethod
	fFilter
	fAgit
	fNotes
)

type formField struct {
	label   string
	kind    fieldKind
	input   textinput.Model
	options []string
	sel     int // for fieldSelect
	hint    string
}

func (f formField) display() string {
	if f.kind == fieldSelect {
		return f.options[f.sel]
	}
	v := f.input.Value()
	if v == "" {
		if f.input.Placeholder != "" {
			return styleHint.Render(f.input.Placeholder)
		}
		return styleHint.Render("–")
	}
	return v
}

// formView edits one recipe (new or existing).
type formView struct {
	app      *app
	title    string
	targetID string // empty = new recipe
	fields   []formField
	idx      int
	errMsg   string
	w, h     int
}

func newFormView(a *app, r *Recipe) *formView {
	f := &formView{app: a}
	if r != nil {
		f.title = fmt.Sprintf("Edit recipe: %s", r.Name)
		f.targetID = r.ID
	} else {
		f.title = "New recipe"
	}

	text := func(label, value, placeholder string) formField {
		ti := textinput.New()
		ti.Prompt = ""
		ti.CharLimit = 200
		ti.Placeholder = placeholder
		ti.SetValue(value)
		ti.PromptStyle = styleValue
		ti.TextStyle = styleValue
		ti.PlaceholderStyle = styleHint
		return formField{label: label, kind: fieldText, input: ti}
	}
	number := func(label, value, placeholder string) formField {
		f := text(label, value, placeholder)
		f.kind = fieldNumber
		return f
	}
	selectF := func(label, value string, options []string, hint string) formField {
		sel := 0
		for i, o := range options {
			if strings.EqualFold(strings.TrimSpace(o), strings.TrimSpace(value)) {
				sel = i
				break
			}
		}
		return formField{label: label, kind: fieldSelect, options: options, sel: sel, hint: hint}
	}

	num := func(v float64) string {
		if v == 0 {
			return ""
		}
		return strconv.FormatFloat(v, 'f', -1, 64)
	}

	roastSel := selectF("Roast level", strconv.Itoa(0), roastOptions(),
		"1 light · 4 medium · 7 heavy/dark")
	if r != nil && r.Roast >= 1 && r.Roast <= 7 {
		roastSel.sel = r.Roast - 1
	} else {
		roastSel.sel = 3 // default to medium
	}
	methodSel := selectF("Method", "Standard", []string{"Standard", "Inverted"}, "")
	filterSel := selectF("Filter", "Paper", []string{"Paper", "Double paper", "Metal"}, "")
	if r != nil {
		methodSel = selectF("Method", r.Method, []string{"Standard", "Inverted"}, "")
		filterSel = selectF("Filter", r.Filter, []string{"Paper", "Double paper", "Metal"}, "")
	}

	var grindNumber string
	if r != nil && r.GrindNumber != nil {
		grindNumber = strconv.Itoa(*r.GrindNumber)
	}

	f.fields = []formField{
		text("Name", value(r, func(r Recipe) string { return r.Name }), "Morning inverted"),
		roastSel,
		number("Coffee (g)", num(deref(r, func(r Recipe) float64 { return r.DoseG })), "15"),
		number("Water (g)", num(deref(r, func(r Recipe) float64 { return r.WaterG })), "220"),
		number("Temp (°C)", num(deref(r, func(r Recipe) float64 { return r.TempC })), "90"),
		number("Brew time (s)", derefInt(r, func(r Recipe) int { return r.BrewSec }), "90"),
		text("Grind", value(r, func(r Recipe) string { return r.Grind }), "medium-fine"),
		number("Grind setting", grindNumber, "optional"),
		methodSel,
		filterSel,
		text("Agitation", value(r, func(r Recipe) string { return r.Agitation }), "3 stirs after pour"),
		text("Notes", value(r, func(r Recipe) string { return r.Notes }), "what to remember"),
	}
	f.fields[0].input.Focus() // typing must work immediately
	return f
}

// small helpers so newFormView stays readable with a nil recipe
func value(r *Recipe, get func(Recipe) string) string {
	if r == nil {
		return ""
	}
	return get(*r)
}

func deref(r *Recipe, get func(Recipe) float64) float64 {
	if r == nil {
		return 0
	}
	return get(*r)
}

func derefInt(r *Recipe, get func(Recipe) int) string {
	if r == nil {
		return ""
	}
	return strconv.Itoa(get(*r))
}

func (f *formView) setSize(w, h int) {
	f.w, f.h = w, h
	width := w - 20
	if width < 10 {
		width = 10
	}
	for i := range f.fields {
		f.fields[i].input.Width = width
	}
}

func (f *formView) move(d int) tea.Cmd {
	old := &f.fields[f.idx]
	if old.kind != fieldSelect {
		old.input.Blur()
	}
	f.idx = clamp(f.idx+d, 0, len(f.fields)-1)
	cur := &f.fields[f.idx]
	if cur.kind == fieldSelect {
		return nil // select fields render their own options, no input to focus
	}
	return cur.input.Focus()
}

func (f *formView) cycle(dir int) {
	field := &f.fields[f.idx]
	n := len(field.options)
	if n == 0 {
		return
	}
	field.sel = (field.sel + dir + n) % n
}

func (f *formView) Update(msg tea.Msg) tea.Cmd {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		// cursor blink and other runtime messages belong to the active input
		field := &f.fields[f.idx]
		if field.kind == fieldSelect {
			return nil
		}
		var cmd tea.Cmd
		field.input, cmd = field.input.Update(msg)
		return cmd
	}
	key := k.String()
	field := &f.fields[f.idx]

	switch key {
	case "up", "shift+tab":
		return f.move(-1)
	case "down", "tab":
		return f.move(1)
	case "esc":
		f.app.form = nil
		f.app.tab = tabRecipes
		f.app.status = "Edit cancelled"
		return nil
	case "enter":
		if f.idx == len(f.fields)-1 {
			return f.save()
		}
		return f.move(1)
	case "left":
		if field.kind == fieldSelect {
			f.cycle(-1)
			return nil
		}
	case "right":
		if field.kind == fieldSelect {
			f.cycle(1)
			return nil
		}
	}
	if field.kind == fieldSelect {
		return nil // select fields only react to ←/→
	}
	var cmd tea.Cmd
	field.input, cmd = field.input.Update(msg)
	return cmd
}

// save validates the form, stores the recipe and returns to the list.
func (f *formView) save() tea.Cmd {
	fail := func(msg string) tea.Cmd {
		f.errMsg = msg
		return nil
	}
	f.errMsg = ""

	name := strings.TrimSpace(f.fields[fName].input.Value())
	if name == "" {
		return fail("Name is required")
	}
	roast := f.fields[fRoast].sel + 1

	dose, err := parseNumber(f.fields[fDose].input.Value())
	if err != nil || dose <= 0 {
		return fail("Coffee dose must be a positive number (grams)")
	}
	water, err := parseNumber(f.fields[fWater].input.Value())
	if err != nil || water <= 0 {
		return fail("Water amount must be a positive number (grams)")
	}
	temp, err := parseNumber(f.fields[fTemp].input.Value())
	if err != nil || temp < minTempC || temp > maxTempC {
		return fail(fmt.Sprintf("Temperature must be a number between %d and %d °C", minTempC, maxTempC))
	}
	brewSec, err := strconv.Atoi(strings.TrimSpace(f.fields[fTime].input.Value()))
	if err != nil || brewSec < minBrewSec || brewSec > maxBrewSec {
		return fail(fmt.Sprintf("Brew time must be %d–%d seconds", minBrewSec, maxBrewSec))
	}

	var grindNumber *int
	if input := strings.TrimSpace(f.fields[fGrindNumber].input.Value()); input != "" {
		click, err := strconv.Atoi(input)
		if err != nil || !grinder.Full.contains(click) {
			return fail(fmt.Sprintf("Grind setting must be a whole click in the %s range (%s)", grinder.Key, grinder.Full))
		}
		grindNumber = &click
	}

	now := time.Now()
	r := Recipe{
		ID:          f.targetID,
		Name:        name,
		Roast:       roast,
		DoseG:       dose,
		WaterG:      water,
		TempC:       temp,
		BrewSec:     brewSec,
		Grind:       strings.TrimSpace(f.fields[fGrind].input.Value()),
		GrindNumber: grindNumber,
		Method:      f.fields[fMethod].options[f.fields[fMethod].sel],
		Filter:      f.fields[fFilter].options[f.fields[fFilter].sel],
		Agitation:   strings.TrimSpace(f.fields[fAgit].input.Value()),
		Notes:       strings.TrimSpace(f.fields[fNotes].input.Value()),
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if old := f.app.store.Find(f.targetID); old != nil {
		r.CreatedAt = old.CreatedAt
		r.Evals = old.Evals
	} else {
		r.ID = newID()
	}
	if err := f.app.store.saveRecipe(r); err != nil {
		return fail(err.Error())
	}

	f.app.status = fmt.Sprintf("Saved %q", r.Name)
	f.app.form = nil
	f.app.tab = tabRecipes
	f.app.recipes.refresh()
	f.app.refreshSideViews()
	return nil
}

func parseNumber(s string) (float64, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err == nil && (math.IsNaN(v) || math.IsInf(v, 0)) {
		return 0, fmt.Errorf("not a finite number")
	}
	return v, err
}

func (f *formView) View() string {
	var sb strings.Builder
	sb.WriteString(styleSection.Render(f.title) + "\n\n")

	for i := range f.fields {
		field := &f.fields[i]
		selected := i == f.idx
		cursor := "  "
		line := ""
		if selected {
			cursor = "▸ "
			line = styleSelRow.Render(cursor) +
				styleLabel.Render(padRight(field.label, 14)) +
				styleSelValue.Render(field.display())
		} else {
			line = styleHint.Render(cursor) +
				styleLabel.Render(padRight(field.label, 14)) +
				styleValue.Render(field.display())
		}
		sb.WriteString(line + "\n")
		if selected {
			hint := field.hint
			switch i {
			case fGrind:
				hint = "e.g. very fine, fine, medium-fine, medium, medium-coarse, coarse"
			case fGrindNumber:
				hint = fmt.Sprintf("%s clicks: %s · optional", grinder.Key, grinder.Full)
				if mapped, ok := grinder.mappedRange(f.fields[fGrind].input.Value()); ok {
					hint += " · mapped: " + mapped.String()
				}
			}
			if hint != "" {
				sb.WriteString(styleHint.PaddingLeft(4).Render(wrapText(hint, f.app.contentW()-4)) + "\n")
			}
		}
	}
	if f.errMsg != "" {
		sb.WriteString("\n" + styleErr.Render("✗ "+f.errMsg) + "\n")
	}
	return sb.String()
}

func (f *formView) hint() string {
	return "↑↓/tab fields · ←→ options · enter next/save · esc cancel"
}
