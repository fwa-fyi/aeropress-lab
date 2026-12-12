package main

import (
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func keyMsg(t tea.KeyType) tea.KeyMsg {
	return tea.KeyMsg{Type: t}
}

func typeKeys(s string) []tea.KeyMsg {
	keys := make([]tea.KeyMsg, 0, len(s))
	for _, r := range s {
		keys = append(keys, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	return keys
}

// driver sends key messages straight into the model and renders after every
// step so any view panic fails loudly.
type driver struct {
	t *testing.T
	a *app
}

func (d *driver) send(keys ...tea.KeyMsg) {
	d.t.Helper()
	for _, k := range keys {
		_, _ = d.a.Update(k) // commands such as tea.Quit are not executed here
		_ = d.a.View()
	}
}

func (d *driver) text(s string) { d.send(typeKeys(s)...) }

// tabsTo cycles through the tab strip until the wanted tab is active, so the
// test does not depend on the order of the tabs.
func (d *driver) tabsTo(tab int) {
	d.t.Helper()
	for i := 0; i < len(tabNames) && d.a.tab != tab; i++ {
		d.send(keyMsg(tea.KeyTab))
	}
	if d.a.tab != tab {
		d.t.Fatalf("could not reach tab %d, stuck on %d", tab, d.a.tab)
	}
}

// TestEndToEnd walks through the whole app: create a recipe, rate a brew,
// open the tuning report and delete a recipe.
func TestEndToEnd(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "ui.json"))
	a := newApp(store)
	a.width, a.height = 100, 40
	a.layout()
	d := &driver{t: t, a: a}
	sampleID := store.Recipes[0].ID

	// --- create a recipe through the Editor tab -----------------------
	d.tabsTo(tabEditor) // opens a blank form
	if a.form == nil {
		t.Fatal("Editor tab should open a blank form")
	}
	d.text("Smoke Brew")
	d.send(keyMsg(tea.KeyEnter)) // Name -> Roast
	d.send(keyMsg(tea.KeyEnter)) // Roast -> Coffee
	d.text("16")
	d.send(keyMsg(tea.KeyEnter)) // -> Water
	d.text("220")
	d.send(keyMsg(tea.KeyEnter)) // -> Temp
	d.text("90")
	d.send(keyMsg(tea.KeyEnter)) // -> Brew time
	d.text("90")
	d.send(keyMsg(tea.KeyEnter)) // -> Grind
	d.text("medium")
	d.send(keyMsg(tea.KeyEnter)) // -> Grind setting
	d.text("72")
	for range len(a.form.fields) - fGrindNumber {
		d.send(keyMsg(tea.KeyEnter)) // -> Method, Filter, Agitation, Notes, save
	}
	if a.tab != tabRecipes {
		t.Fatalf("expected to land on the Recipes tab, got tab %d", a.tab)
	}
	var created *Recipe
	for i := range store.Recipes {
		if store.Recipes[i].Name == "Smoke Brew" {
			created = &store.Recipes[i]
		}
	}
	if created == nil {
		t.Fatalf("recipe was not saved: %+v", store.Recipes)
	}
	if created.DoseG != 16 || created.WaterG != 220 || created.TempC != 90 || created.BrewSec != 90 {
		t.Errorf("saved numbers are wrong: %+v", created)
	}
	if got := grindLabel(*created); got != "medium | 70-80 | 72" {
		t.Errorf("unexpected grind display: %q", got)
	}
	if created.Roast != 4 {
		t.Errorf("default roast should be medium (4), got %d", created.Roast)
	}

	// --- validation refuses an empty form -----------------------------
	a.form = newFormView(a, nil)
	a.tab = tabEditor
	for range len(a.form.fields) {
		d.send(keyMsg(tea.KeyEnter)) // walk to the end and hit save
	}
	if a.form == nil || a.form.errMsg == "" {
		t.Fatal("empty form must not save and should show an error")
	}
	d.send(keyMsg(tea.KeyEsc)) // cancel
	if a.form != nil || a.tab != tabRecipes {
		t.Fatal("esc should discard the form and return to Recipes")
	}

	// --- rate the sample recipe ---------------------------------------
	d.text("v")
	if a.eval.rating == nil {
		t.Fatal("v should open the rating form for the selected recipe")
	}
	d.send(keyMsg(tea.KeyRight)) // acidity 4 -> 5
	for i := 0; i < 6; i++ {
		d.send(keyMsg(tea.KeyEnter)) // walk down the score rows
	}
	d.send(keyMsg(tea.KeyEnter)) // on Overall -> save
	if a.eval.rating != nil {
		t.Fatal("saving should close the rating form")
	}
	sample := store.Find(sampleID)
	if sample == nil || len(sample.Evals) != 1 {
		t.Fatalf("expected one evaluation on the sample, got %+v", sample)
	}
	if sample.Evals[0].Acidity != 5 || sample.Evals[0].Overall != 4 {
		t.Errorf("scores not stored correctly: %+v", sample.Evals[0])
	}
	if !strings.Contains(a.status, "Evaluated") {
		t.Errorf("expected a confirmation status, got %q", a.status)
	}

	// --- tuning report ------------------------------------------------
	d.tabsTo(tabInsights)
	if a.tab != tabInsights {
		t.Fatalf("expected the Insights tab, got %d", a.tab)
	}
	if a.ins.showID != "" {
		t.Fatal("insights should start at the picker")
	}
	d.send(keyMsg(tea.KeyEnter)) // open the report for the selected recipe
	if a.ins.showID == "" {
		t.Fatal("enter should open a tuning report")
	}
	report := a.ins.View()
	if !strings.Contains(report, "tuning report") {
		t.Errorf("report view looks wrong: %.80s", report)
	}

	// --- recipe detail -------------------------------------------------
	d.tabsTo(tabRecipes)
	d.send(keyMsg(tea.KeyEnter))
	if a.recipes.openID == "" {
		t.Fatal("enter should open the recipe detail")
	}
	detail := a.recipes.View()
	if !strings.Contains(detail, "Evaluation history") {
		t.Errorf("detail should show the evaluation history: %.80s", detail)
	}
	d.send(keyMsg(tea.KeyEsc))

	// --- delete with confirmation --------------------------------------
	before := len(store.Recipes)
	d.text("d")
	if len(store.Recipes) != before || a.recipes.confirmID == "" {
		t.Fatal("first d should only arm the confirmation")
	}
	d.text("d")
	if len(store.Recipes) != before-1 {
		t.Fatalf("second d should delete, now %d recipes", len(store.Recipes))
	}

	// --- the data file must be readable again --------------------------
	reloaded, err := LoadStore(store.Path)
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded.Recipes) != before-1 {
		t.Errorf("data file out of sync: %d vs %d", len(reloaded.Recipes), before-1)
	}
}

// TestProgramBoots runs the real Bubble Tea program with a piped ctrl+c.
func TestProgramBoots(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "boot.json"))
	p := tea.NewProgram(newApp(store),
		tea.WithInput(strings.NewReader("\x03")),
		tea.WithOutput(io.Discard),
		tea.WithoutRenderer(),
		tea.WithoutSignalHandler(),
	)
	done := make(chan error, 1)
	go func() { _, err := p.Run(); done <- err }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		p.Kill()
		t.Fatal("program did not stop on ctrl+c")
	}
}
