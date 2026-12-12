package main

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// TestRatioCalcUsesRecipeRatio checks that coffee and water are worked out
// from the recipe's ratio, which stays fixed and is never an input.
func TestRatioCalcUsesRecipeRatio(t *testing.T) {
	c := ratioCalc{sel: 0, dose: 16, water: 240, ratio: 15}

	// coffee is the entered amount, water follows
	c.nudge(c.stepFor(0)) // 16 g → 16.5 g
	if c.dose != 16.5 {
		t.Errorf("coffee should step by 0.5 g, got %v", c.dose)
	}
	if c.water != 247.5 {
		t.Errorf("water should follow the ratio (16.5 × 15), got %v", c.water)
	}
	if c.ratio != 15 {
		t.Errorf("the ratio must stay fixed, got %v", c.ratio)
	}

	// water is the entered amount, coffee follows
	c.sel = 1
	c.nudge(c.stepFor(1)) // 247.5 g → 252.5 g
	if c.water != 252.5 {
		t.Errorf("water should step by 5 g, got %v", c.water)
	}
	if c.dose != 16.8 {
		t.Errorf("coffee should follow the ratio (252.5 / 15), got %v", c.dose)
	}
	if c.ratio != 15 {
		t.Errorf("the ratio must stay fixed, got %v", c.ratio)
	}

	// never zero or negative
	c.nudge(-c.stepFor(1) * 100)
	if c.water <= 0 || c.dose <= 0 {
		t.Errorf("amounts must stay above zero, got coffee %v water %v", c.dose, c.water)
	}

	// the ratio row is fixed, the two amounts are the selectable inputs
	rows := c.rows(Recipe{DoseG: 16, WaterG: 240})
	if !rows[2].fixed || rows[2].input || rows[2].sel {
		t.Errorf("the ratio row must be fixed, got %+v", rows[2])
	}
	for i, row := range rows[:2] {
		if want := i == c.sel; row.input != want || row.sel != want {
			t.Errorf("row %q input=%v sel=%v, want %v", row.label, row.input, row.sel, want)
		}
	}
}

// TestBrewOpensFromRecipesList presses b on the recipe list and expects the
// brew screen for exactly that recipe.
func TestBrewOpensFromRecipesList(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "brew.json"))
	a := newApp(store)
	a.width, a.height = 100, 40
	a.layout()
	d := &driver{t: t, a: a}

	d.text("b")
	if a.tab != tabBrew {
		t.Fatalf("b should open the Brew tab, got tab %d", a.tab)
	}
	if a.brew.id != store.Recipes[0].ID {
		t.Fatalf("brew screen should show the selected recipe, got %q", a.brew.id)
	}
	view := a.brew.View()
	if !strings.Contains(view, "Brew: "+store.Recipes[0].Name) {
		t.Errorf("brew screen misses the recipe name: %.80s", view)
	}
	if !strings.Contains(view, "Coffee & water calculator") {
		t.Errorf("brew screen misses the calculator: %.80s", view)
	}
	if !strings.Contains(view, "(recipe ratio)") {
		t.Errorf("the recipe ratio should be marked as fixed: %.200s", view)
	}

	// esc goes back to the Recipes tab, which still has its detail open
	d.send(keyMsg(tea.KeyEsc))
	if a.tab != tabRecipes {
		t.Fatalf("esc should return to the Recipes tab, got tab %d", a.tab)
	}
}

// TestBrewOpensFromRecipeDetail uses b on the open detail sheet.
func TestBrewOpensFromRecipeDetail(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "brew-detail.json"))
	a := newApp(store)
	a.width, a.height = 100, 40
	a.layout()
	d := &driver{t: t, a: a}

	d.send(keyMsg(tea.KeyEnter)) // open the detail sheet
	if a.recipes.openID == "" {
		t.Fatal("enter should open the recipe detail")
	}
	d.text("b")
	if a.tab != tabBrew || a.brew.id != a.recipes.openID {
		t.Fatalf("b on a detail sheet should brew that recipe, got tab %d id %q", a.tab, a.brew.id)
	}
}

// TestBrewCalculatorAppliesToRecipe edits one amount, lets the other follow
// the fixed ratio and saves both back into the recipe and the data file.
func TestBrewCalculatorAppliesToRecipe(t *testing.T) {
	path := filepath.Join(t.TempDir(), "apply.json")
	store := NewStore(path)
	store.Recipes[0].DoseG, store.Recipes[0].WaterG = 15, 220
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	a := newApp(store)
	a.width, a.height = 100, 40
	a.layout()
	d := &driver{t: t, a: a}
	recipeRatio := 220.0 / 15.0

	d.text("b")
	if a.tab != tabBrew {
		t.Fatalf("expected the Brew tab, got %d", a.tab)
	}
	if a.brew.calc.water != 220 || a.brew.calc.dose != 15 || a.brew.calc.ratio != recipeRatio {
		t.Fatalf("calculator should start from the recipe: %+v", a.brew.calc)
	}
	if a.brew.calc.sel != 0 {
		t.Fatalf("coffee should be the amount selected first, got sel %d", a.brew.calc.sel)
	}

	// coffee 15 → 15.5 g, water follows the fixed ratio
	d.send(keyMsg(tea.KeyRight))
	if a.brew.calc.dose != 15.5 {
		t.Errorf("coffee should step by 0.5 g, got %v", a.brew.calc.dose)
	}
	if a.brew.calc.water != 227.3 {
		t.Errorf("water should be 15.5 × ratio = 227.3 g, got %v", a.brew.calc.water)
	}
	if a.brew.calc.ratio != recipeRatio {
		t.Errorf("the ratio must not move: %v vs %v", a.brew.calc.ratio, recipeRatio)
	}
	if !a.brew.dirty {
		t.Error("editing an amount should mark the calculator as changed")
	}
	view := a.brew.View()
	if !strings.Contains(view, "recipe 15 g") {
		t.Errorf("edited rows should show the saved recipe value: %.200s", view)
	}

	// water row: selected with ↓, coffee follows
	d.send(keyMsg(tea.KeyDown))
	if a.brew.calc.sel != 1 {
		t.Fatalf("down should select the water row, got sel %d", a.brew.calc.sel)
	}

	d.send(keyMsg(tea.KeyEnter)) // apply
	saved := store.Find(store.Recipes[0].ID)
	if saved.DoseG != 15.5 || saved.WaterG != 227.3 {
		t.Errorf("recipe not updated: %+v", saved)
	}
	if a.brew.dirty {
		t.Error("applying should clear the changed flag")
	}
	if !strings.Contains(a.status, "Applied") {
		t.Errorf("expected a confirmation status, got %q", a.status)
	}
	reloaded, err := LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Recipes[0].DoseG != 15.5 || reloaded.Recipes[0].WaterG != 227.3 {
		t.Errorf("data file was not written: %+v", reloaded.Recipes[0])
	}

	// water 227.3 → 232.3 g, coffee follows the recipe ratio
	d.send(keyMsg(tea.KeyRight))
	if a.brew.calc.water != 232.3 {
		t.Errorf("water should step by 5 g, got %v", a.brew.calc.water)
	}
	if a.brew.calc.dose != 15.8 {
		t.Errorf("coffee should follow the ratio, got %v", a.brew.calc.dose)
	}
	if a.brew.calc.ratio != saved.Ratio() {
		t.Errorf("the ratio must stay the recipe's: %v vs %v", a.brew.calc.ratio, saved.Ratio())
	}

	// r resets everything back to the saved recipe
	d.text("r")
	if a.brew.dirty || a.brew.calc.dose != 15.5 || a.brew.calc.water != 227.3 {
		t.Errorf("reset should restore the recipe values, got %+v", a.brew.calc)
	}
}

// TestBrewScreenFitsNarrowTerminal renders the brew screen at the default
// 80×24 size and checks that no line spills over the panel border.
func TestBrewScreenFitsNarrowTerminal(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "narrow.json"))
	store.Recipes[0].Notes = "A long note that has to be wrapped somewhere sensible so it does not run past the panel border at all."
	a := newApp(store)
	a.layout()
	d := &driver{t: t, a: a}

	d.text("b")
	view := a.brew.View()
	max := a.contentW() - 2 // panel padding on both sides
	for i, ln := range strings.Split(view, "\n") {
		if w := lipgloss.Width(ln); w > max {
			t.Errorf("line %d is %d cells wide (panel allows %d): %q", i+1, w, max, ln)
		}
	}
}
