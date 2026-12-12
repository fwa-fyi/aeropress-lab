package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestRenderScreens dumps every screen so the views are exercised with rich
// data (the files land in a temp dir; set RENDER_DIR to inspect them).
func TestRenderScreens(t *testing.T) {
	dir := os.Getenv("RENDER_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	dump := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	store := NewStore(filepath.Join(dir, "data.json"))
	// give the sample a history so the report has something to say
	store.Recipes[0].Evals = []Evaluation{
		{Date: time.Now().AddDate(0, 0, -7), Acidity: 5, Sweetness: 3, Bitterness: 5, Body: 4, Aroma: 4, Aftertaste: 3, Overall: 3, Notes: "sharp, drying finish"},
		{Date: time.Now().AddDate(0, 0, -3), Acidity: 5, Sweetness: 3, Bitterness: 6, Body: 4, Aroma: 4, Aftertaste: 4, Overall: 3, Notes: "still bitter"},
		{Date: time.Now().AddDate(0, 0, -1), Acidity: 4, Sweetness: 4, Bitterness: 5, Body: 4, Aroma: 5, Aftertaste: 4, Overall: 4, Notes: "better, cocoa"},
	}
	a := newApp(store)
	a.width, a.height = 96, 42
	a.layout()

	dump("01-recipes.txt", a.View())

	a.recipes.openDetail(store.Recipes[0].ID)
	dump("02-detail.txt", a.View())
	a.recipes.openID = ""

	a.form = newFormView(a, nil)
	a.tab = tabEditor
	a.form.fields[0].input.SetValue("Morning inverted")
	dump("03-editor.txt", a.View())
	a.form = nil
	a.tab = tabRecipes

	a.eval.open(store.Recipes[0].ID)
	a.eval.rating.scores = [7]int{5, 3, 6, 4, 5, 4, 3}
	a.eval.rating.idx = 1
	a.tab = tabEvaluate
	dump("04-rating.txt", a.View())
	a.eval.rating = nil

	a.ins.show(store.Recipes[0].ID)
	a.tab = tabInsights
	dump("05-insights.txt", a.View())

	a.tab = tabHelp
	dump("06-help.txt", a.View())

	// form with a validation error visible
	a.form = newFormView(a, nil)
	a.tab = tabEditor
	a.form.errMsg = "Temperature must be a number between 60 and 100 °C"
	a.form.idx = fTemp
	dump("07-editor-error.txt", a.View())

	// brew screen with its ratio calculator
	a.form = nil
	a.brew.open(store.Recipes[0].ID)
	a.tab = tabBrew
	dump("08-brew.txt", a.View())
}
