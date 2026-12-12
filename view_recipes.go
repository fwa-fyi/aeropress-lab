package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// recipeItem adapts a Recipe to bubbles/list.
type recipeItem struct{ r Recipe }

func (i recipeItem) Title() string       { return i.r.Name }
func (i recipeItem) FilterValue() string { return i.r.Name }
func (i recipeItem) Description() string {
	return fmt.Sprintf("%s roast · %s · %.1f g → %s · %s · %d s · %d evals",
		bandFor(i.r.Roast).Name, i.r.Method, i.r.DoseG, i.r.RatioLabel(),
		tempLabel(i.r.TempC), i.r.BrewSec, len(i.r.Evals))
}

// newList builds a themed list with the help bar disabled (our own footer
// carries the key hints).
func newList(title string, items []list.Item) list.Model {
	d := list.NewDefaultDelegate()
	d.Styles.SelectedTitle = stylePickSelT
	d.Styles.SelectedDesc = stylePickSelD
	d.Styles.NormalTitle = styleValue
	d.Styles.NormalDesc = stylePickDesc

	m := list.New(items, d, 80, 20)
	m.Title = title
	m.SetShowHelp(false)
	m.SetShowStatusBar(false)
	m.DisableQuitKeybindings()
	m.Styles.Title = stylePickTitle
	m.Styles.TitleBar = lipgloss.NewStyle().PaddingBottom(1)
	return m
}

// recipesView is the recipe browser plus a read-only detail screen.
type recipesView struct {
	app       *app
	list      list.Model
	viewport  viewport.Model
	openID    string // non-empty = detail screen showing that recipe
	confirmID string // non-empty = waiting for a second "d" to delete
	w, h      int
}

func newRecipesView(a *app) *recipesView {
	v := &recipesView{app: a}
	v.list = newList("Recipes", v.items())
	v.viewport = viewport.New(80, 20)
	return v
}

func (v *recipesView) items() []list.Item {
	items := make([]list.Item, 0, len(v.app.store.Recipes))
	for _, r := range v.app.store.Recipes {
		items = append(items, recipeItem{r})
	}
	return items
}

func (v *recipesView) selected() (Recipe, bool) {
	it, ok := v.list.SelectedItem().(recipeItem)
	if !ok {
		return Recipe{}, false
	}
	return it.r, true
}

// refresh rebuilds the list, keeping the selection and open detail in sync.
func (v *recipesView) refresh() {
	keep, has := "", false
	if it, ok := v.list.SelectedItem().(recipeItem); ok {
		keep, has = it.r.ID, true
	}
	v.list.SetItems(v.items())
	if has {
		for i, it := range v.list.Items() {
			if it.(recipeItem).r.ID == keep {
				v.list.Select(i)
				break
			}
		}
	}
	if v.openID != "" {
		v.renderDetail()
	}
}

func (v *recipesView) setSize(w, h int) {
	v.w, v.h = w, h
	v.list.SetSize(w, h)
	v.viewport.Width = w
	v.viewport.Height = h
	if v.openID != "" {
		v.renderDetail()
	}
}

func (v *recipesView) openDetail(id string) {
	v.openID = id
	v.renderDetail()
}

func (v *recipesView) renderDetail() {
	r := v.app.store.Find(v.openID)
	if r == nil {
		v.openID = ""
		return
	}
	v.viewport.SetContent(recipeDetail(*r, v.w))
	_ = v.viewport.GotoTop()
}

func (v *recipesView) Update(msg tea.Msg) tea.Cmd {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		if v.openID != "" {
			var cmd tea.Cmd
			v.viewport, cmd = v.viewport.Update(msg)
			return cmd
		}
		var cmd tea.Cmd
		v.list, cmd = v.list.Update(msg)
		return cmd
	}
	key := k.String()

	// ---- detail screen ----
	if v.openID != "" {
		switch key {
		case "esc":
			v.openID = ""
			return nil
		case "b":
			v.app.openBrew(v.openID)
			return nil
		case "e":
			if r := v.app.store.Find(v.openID); r != nil {
				return v.app.openForm(r)
			}
		case "v":
			return v.app.openEval(v.openID)
		case "i":
			v.app.openInsights(v.openID)
			return nil
		}
		var cmd tea.Cmd
		v.viewport, cmd = v.viewport.Update(msg)
		return cmd
	}

	// ---- list screen ----
	if v.list.FilterState() == list.Filtering {
		var cmd tea.Cmd
		v.list, cmd = v.list.Update(msg)
		return cmd
	}
	r, hasSel := v.selected()
	switch key {
	case "q":
		return tea.Quit
	case "esc":
		if v.confirmID != "" {
			v.confirmID = ""
			v.app.status = "Delete cancelled"
			return nil
		}
		if v.list.IsFiltered() {
			break // let the list reset its filter
		}
		return nil
	case "enter":
		if hasSel {
			v.openDetail(r.ID)
		}
		return nil
	case "b":
		if hasSel {
			v.app.openBrew(r.ID)
		}
		return nil
	case "n":
		return v.app.openForm(nil)
	case "e":
		if hasSel {
			return v.app.openForm(&r)
		}
	case "v":
		if hasSel {
			return v.app.openEval(r.ID)
		}
	case "i":
		if hasSel {
			v.app.openInsights(r.ID)
		}
		return nil
	case "d":
		if !hasSel {
			return nil
		}
		if v.confirmID == r.ID {
			v.app.store.Delete(r.ID)
			_ = v.app.store.Save()
			if v.openID == r.ID {
				v.openID = ""
			}
			if v.app.ins.showID == r.ID {
				v.app.ins.showID = ""
			}
			v.confirmID = ""
			v.app.status = fmt.Sprintf("Deleted %q", r.Name)
			v.refresh()
			v.app.refreshSideViews()
		} else {
			v.confirmID = r.ID
			v.app.status = fmt.Sprintf("Delete %q? Press d again, esc cancels", r.Name)
		}
		return nil
	}

	var cmd tea.Cmd
	v.list, cmd = v.list.Update(msg)
	return cmd
}

func (v *recipesView) View() string {
	if v.openID != "" {
		return v.viewport.View()
	}
	return v.list.View()
}

func (v *recipesView) hint() string {
	if v.openID != "" {
		return "esc back · b brew · e edit · v rate · i insights · ↑↓ scroll · tab switch"
	}
	if v.confirmID != "" {
		return "d confirm delete · esc cancel"
	}
	return "enter open · b brew · n new · e edit · v rate · i insights · d delete · / filter · q quit"
}

// recipeDetail renders the read-only recipe sheet with its evaluation history.
func recipeDetail(r Recipe, w int) string {
	b := bandFor(r.Roast)
	var sb strings.Builder

	sb.WriteString(styleSection.Render(r.Name) + "\n")
	sb.WriteString(styleHint.Render(fmt.Sprintf("%s roast (level %d) · %s · %s filter",
		b.Name, r.Roast, r.Method, r.Filter)) + "\n\n")

	rows := [][2]string{
		{"Coffee", fmt.Sprintf("%.1f g", r.DoseG)},
		{"Water", fmt.Sprintf("%.0f g  (%s)", r.WaterG, r.RatioLabel())},
		{"Temperature", fmt.Sprintf("%s   (window %.0f–%.0f°C)", tempLabel(r.TempC), b.TempMin, b.TempMax)},
		{"Brew time", fmt.Sprintf("%d s    (window %d–%d s)", r.BrewSec, b.TimeMin, b.TimeMax)},
		{"Grind", grindLabel(r)},
		{"Agitation", agitationLabel(r)},
	}
	for _, row := range rows {
		sb.WriteString("  " + styleLabel.Render(padRight(row[0], 13)) + styleValue.Render(row[1]) + "\n")
	}
	if strings.TrimSpace(r.Notes) != "" {
		sb.WriteString("\n" + styleSection.Render("Notes") + "\n")
		for _, ln := range strings.Split(wrapText(r.Notes, w-2), "\n") {
			sb.WriteString("  " + styleValue.Render(ln) + "\n")
		}
	}

	sb.WriteString("\n" + styleSection.Render(fmt.Sprintf("Evaluation history (%d)", len(r.Evals))) + "\n")
	if len(r.Evals) == 0 {
		sb.WriteString(styleHint.Render("No evaluations yet – brew it and press v to score the cup.") + "\n")
	} else {
		sb.WriteString(styleHint.Render(fmt.Sprintf("  %-10s  %2s %2s %2s %2s %2s %2s  %4s  %s",
			"date", "ac", "sw", "bi", "bo", "ar", "af", "ov", "notes")) + "\n")
		shown := 0
		for i := len(r.Evals) - 1; i >= 0 && shown < 12; i-- {
			e := r.Evals[i]
			date := e.Date.Format("2006-01-02")
			if e.BrewRevision != r.BrewRevision {
				date += "*"
			}
			overall := fmt.Sprintf("%4s", fmt.Sprintf("%d/7", e.Overall))
			sb.WriteString(fmt.Sprintf("  %-10s  %2d %2d %2d %2d %2d %2d  %4s  %s\n",
				date,
				e.Acidity, e.Sweetness, e.Bitterness, e.Body, e.Aroma, e.Aftertaste,
				scoreStyle(e.Overall).Render(overall),
				styleHint.Render(truncate(e.Notes, max(8, w-39)))))
			shown++
		}
		if len(r.Evals) > shown {
			sb.WriteString(styleHint.Render(fmt.Sprintf("  … %d older entries\n", len(r.Evals)-shown)))
		}
		an := analyze(r)
		if an.Earlier > 0 {
			sb.WriteString(styleHint.Render("  * Earlier brew settings") + "\n")
		}
		if an.Samples > 0 {
			var parts []string
			for _, ax := range sensoryAxes {
				parts = append(parts, fmt.Sprintf("%s %.1f", ax.Key[:2], an.Averages[ax.Key]))
			}
			avg := fmt.Sprintf("current settings, avg of latest %d: %s · overall %.1f",
				an.Samples, strings.Join(parts, " "), an.OverallAvg)
			for _, ln := range strings.Split(wrapText(avg, w-2), "\n") {
				sb.WriteString("  " + styleHint.Render(ln) + "\n")
			}
		}
	}
	return sb.String()
}

// scoreStyle colours a score by how good it is.
func scoreStyle(v int) lipgloss.Style {
	switch {
	case v >= 5:
		return styleGood
	case v >= 3:
		return styleWarn
	default:
		return styleBad
	}
}
