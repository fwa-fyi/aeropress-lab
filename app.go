package main

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

var tabNames = []string{"Recipes", "Brew", "Evaluate", "Insights", "Editor", "Help"}

const (
	tabRecipes = iota
	tabBrew
	tabEvaluate
	tabInsights
	tabEditor
	tabHelp
)

// app is the root model: a tab strip over five screens.
type app struct {
	store  *Store
	width  int
	height int
	tab    int
	status string

	recipes *recipesView
	form    *formView
	eval    *evalView
	ins     *insightsView
	brew    *brewView
}

func newApp(store *Store) *app {
	a := &app{store: store, width: 80, height: 24}
	a.recipes = newRecipesView(a)
	a.eval = newEvalView(a)
	a.ins = newInsightsView(a)
	a.brew = newBrewView(a)
	return a
}

func (a *app) Init() tea.Cmd { return nil }

func (a *app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		a.layout()
		return a, nil

	case tea.KeyMsg:
		a.status = "" // status lines live until the next key press
		switch msg.String() {
		case "ctrl+c":
			return a, tea.Quit
		case "tab":
			a.tab = (a.tab + 1) % len(tabNames)
			return a, a.initTab()
		case "shift+tab":
			a.tab = (a.tab + len(tabNames) - 1) % len(tabNames)
			return a, a.initTab()
		}
		return a, a.route(msg)

	default:
		return a, a.route(msg)
	}
}

// route forwards a message to the active screen.
func (a *app) route(msg tea.Msg) tea.Cmd {
	switch a.tab {
	case tabRecipes:
		return a.recipes.Update(msg)
	case tabEditor:
		if a.form == nil {
			return nil
		}
		return a.form.Update(msg)
	case tabBrew:
		return a.brew.Update(msg)
	case tabEvaluate:
		return a.eval.Update(msg)
	case tabInsights:
		return a.ins.Update(msg)
	default: // help screen
		if k, ok := msg.(tea.KeyMsg); ok {
			switch k.String() {
			case "esc":
				a.tab = tabRecipes
			case "q":
				return tea.Quit
			}
		}
		return nil
	}
}

// initTab prepares a screen when it is switched to.
func (a *app) initTab() tea.Cmd {
	a.refreshSideViews()
	switch a.tab {
	case tabEditor:
		if a.form == nil {
			a.form = newFormView(a, nil)
		}
		return textinput.Blink
	case tabEvaluate:
		return a.eval.blinkCmd()
	}
	return nil
}

// refreshSideViews re-reads the store into the pickers and the open report.
func (a *app) refreshSideViews() {
	a.eval.refresh()
	a.ins.refresh()
	a.brew.refresh()
	if a.ins.showID != "" {
		a.ins.render()
	}
}

// contentSize returns the space left for a screen's content, reserving
// two header lines, one footer line and the panel border.
func (a *app) contentSize() (int, int) {
	w := a.width - 6
	h := a.height - 6
	if w < 24 {
		w = 24
	}
	if h < 6 {
		h = 6
	}
	return w, h
}

func (a *app) layout() {
	w, h := a.contentSize()
	a.recipes.setSize(w, h)
	if a.form != nil {
		a.form.setSize(w, h)
	}
	a.eval.setSize(w, h)
	a.ins.setSize(w, h)
	a.brew.setSize(w, h)
}

// openForm switches to the editor with a blank or pre-filled form.
func (a *app) openForm(r *Recipe) tea.Cmd {
	a.form = newFormView(a, r)
	a.tab = tabEditor
	return textinput.Blink
}

// openEval switches to the evaluation tab with a rating form for one recipe.
func (a *app) openEval(id string) tea.Cmd {
	a.tab = tabEvaluate
	return a.eval.open(id)
}

// openInsights switches to the insights tab for one recipe.
func (a *app) openInsights(id string) {
	a.tab = tabInsights
	a.ins.show(id)
}

// openBrew switches to the brew tab, showing the brewing sheet and the
// ratio calculator for one recipe.
func (a *app) openBrew(id string) {
	a.tab = tabBrew
	a.brew.open(id)
}

func (a *app) View() string {
	var content string
	switch a.tab {
	case tabRecipes:
		content = a.recipes.View()
	case tabBrew:
		content = a.brew.View()
	case tabEditor:
		if a.form == nil {
			content = styleHint.Render("No form open – go to the Recipes tab and press n (new) or e (edit).")
		} else {
			content = a.form.View()
		}
	case tabEvaluate:
		content = a.eval.View()
	case tabInsights:
		content = a.ins.View()
	default:
		content = helpView()
	}

	return strings.Join([]string{
		a.header(),
		stylePanel.Width(a.contentW() + 2).Render(content),
		a.footer(),
	}, "\n")
}

// contentW is the usable content width inside the panel.
func (a *app) contentW() int {
	w, _ := a.contentSize()
	return w
}

func (a *app) header() string {
	tabs := make([]string, 0, len(tabNames))
	for i, name := range tabNames {
		if i == a.tab {
			tabs = append(tabs, styleTabActive.Render(name))
		} else {
			tabs = append(tabs, styleTabInactive.Render(name))
		}
	}
	return styleTitle.Render("AeroPress Brew Lab") + "  " + strings.Join(tabs, " ")
}

func (a *app) footer() string {
	line := styleFooter.Render(a.hint())
	if a.status != "" {
		line += "   " + styleStatus.Render(a.status)
	}
	return line
}

func (a *app) hint() string {
	switch a.tab {
	case tabRecipes:
		return a.recipes.hint()
	case tabEditor:
		if a.form == nil {
			return "n new recipe · tab switch · q quit"
		}
		return a.form.hint()
	case tabEvaluate:
		return a.eval.hint()
	case tabInsights:
		return a.ins.hint()
	case tabBrew:
		return a.brew.hint()
	default:
		return "esc back · tab switch · q quit"
	}
}

// helpView is the static help screen.
func helpView() string {
	var b strings.Builder
	b.WriteString(styleSection.Render("AeroPress Brew Lab – how it works") + "\n\n")

	b.WriteString(styleSection.Render("Roast scale (1–7)") + "\n")
	b.WriteString(styleHint.Render(wrapText(
		"1 light, 2 light-medium, 3 medium-light, 4 medium, 5 medium-dark, 6 dark, 7 heavy/dark. "+
			"Every recipe carries a roast level, and each level has a window of sensible water temperature, "+
			"brew time, dose ratio and grind. The Insights tab flags recipes that sit outside their window.", 66)) + "\n\n")

	b.WriteString(styleSection.Render("Grind settings") + "\n")
	b.WriteString(styleHint.Render(wrapText(
		"Grind is shown as description | mapped range | actual setting. The mapped range is a guide; "+
			"enter the clicks you used separately in the Editor. Lower numbers are finer.", 66)) + "\n\n")

	b.WriteString(styleSection.Render("Evaluation (no timer needed)") + "\n")
	b.WriteString(styleHint.Render(wrapText(
		"Score each sense by intensity, 1 (low) to 7 (high). Overall is how much you liked the cup. "+
			"Insights uses up to five recent ratings for the current settings. Changing a brewing parameter "+
			"starts a fresh set of ratings; earlier cups stay in recipe history.", 66)) + "\n\n")

	b.WriteString(styleSection.Render("How recipes get tuned") + "\n")
	b.WriteString(styleHint.Render(wrapText(
		"Use the roast window as a starting point. After rating a cup, follow taste-based advice instead. "+
			"If ratings disagree, repeat the brew to confirm the pattern. Otherwise try the first suggestion "+
			"or one alternative, change only that variable, and rate the next cup.", 66)) + "\n\n")

	b.WriteString(styleSection.Render("Keys") + "\n")
	b.WriteString(styleHint.Render(
		"tab / shift+tab  switch tabs\n" +
			"enter            open, advance, save\n" +
			"esc              back / cancel\n" +
			"↑ ↓ ← →          navigate lists, adjust scores\n" +
			"/                filter the recipe list\n" +
			"q                quit (outside text fields)"))
	return b.String()
}
