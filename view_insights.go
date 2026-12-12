package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// insightsView picks a recipe and shows its tuning report.
type insightsView struct {
	app      *app
	list     list.Model
	viewport viewport.Model
	showID   string // non-empty = report visible
	w, h     int
}

func newInsightsView(a *app) *insightsView {
	v := &insightsView{app: a}
	v.list = newList("Tuning report", v.items())
	v.viewport = viewport.New(80, 20)
	return v
}

func (v *insightsView) items() []list.Item {
	items := make([]list.Item, 0, len(v.app.store.Recipes))
	for _, r := range v.app.store.Recipes {
		items = append(items, recipeItem{r})
	}
	return items
}

func (v *insightsView) refresh() {
	v.list.SetItems(v.items())
}

func (v *insightsView) setSize(w, h int) {
	v.w, v.h = w, h
	v.list.SetSize(w, h)
	v.viewport.Width = w
	v.viewport.Height = h
	if v.showID != "" {
		v.render()
	}
}

// show opens the report for one recipe.
func (v *insightsView) show(id string) {
	v.showID = id
	v.render()
}

func (v *insightsView) render() {
	r := v.app.store.Find(v.showID)
	if r == nil {
		v.showID = ""
		return
	}
	v.viewport.SetContent(renderAnalysis(analyze(*r), v.w))
	_ = v.viewport.GotoTop()
}

func (v *insightsView) Update(msg tea.Msg) tea.Cmd {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		if v.showID != "" {
			var cmd tea.Cmd
			v.viewport, cmd = v.viewport.Update(msg)
			return cmd
		}
		var cmd tea.Cmd
		v.list, cmd = v.list.Update(msg)
		return cmd
	}
	key := k.String()

	if v.showID != "" {
		switch key {
		case "esc", "b":
			v.showID = ""
			return nil
		case "v":
			return v.app.openEval(v.showID)
		case "e":
			if r := v.app.store.Find(v.showID); r != nil {
				return v.app.openForm(r)
			}
		}
		var cmd tea.Cmd
		v.viewport, cmd = v.viewport.Update(msg)
		return cmd
	}

	if v.list.FilterState() != list.Filtering {
		switch key {
		case "q":
			return tea.Quit
		case "esc":
			if v.list.IsFiltered() {
				break // let the list reset its filter
			}
			v.app.tab = tabRecipes
			return nil
		case "enter":
			if it, ok := v.list.SelectedItem().(recipeItem); ok {
				v.show(it.r.ID)
			}
			return nil
		}
	}
	var cmd tea.Cmd
	v.list, cmd = v.list.Update(msg)
	return cmd
}

func (v *insightsView) View() string {
	if v.showID != "" {
		return v.viewport.View()
	}
	return v.list.View()
}

func (v *insightsView) hint() string {
	if v.showID != "" {
		return "esc/b back · v rate this recipe · e edit · ↑↓ scroll · tab switch"
	}
	return "enter analyse · / filter · esc back · tab switch · q quit"
}

// renderAnalysis turns an Analysis into the full report text.
func renderAnalysis(an Analysis, w int) string {
	r := an.Recipe
	b := an.Band
	var sb strings.Builder

	sb.WriteString(styleSection.Render(r.Name+" – tuning report") + "\n")
	meta := fmt.Sprintf("%s roast (level %d) · %.1f g → %s · %s · %d s · %s · %s",
		b.Name, r.Roast, r.DoseG, r.RatioLabel(), tempLabel(r.TempC), r.BrewSec,
		grindLabel(r), r.Method)
	sb.WriteString(styleHint.Render(wrapText(meta, w)) + "\n\n")

	// ---- verdict ----
	verdictStyle := styleWarn
	switch {
	case an.Samples == 0:
		verdictStyle = styleHint
	case an.OverallAvg >= 5:
		verdictStyle = styleGood
	case an.OverallAvg >= 3.5:
		verdictStyle = styleWarn
	default:
		verdictStyle = styleBad
	}
	head := fmt.Sprintf("Verdict: %s", verdictStyle.Render(an.Verdict))
	if an.Samples == 0 {
		sb.WriteString(wrapText(head, w) + "\n")
	} else {
		tail := fmt.Sprintf("overall %.1f/7 · %d evaluation%s · trend %s",
			an.OverallAvg, an.Samples, plural(an.Samples), an.Trend)
		if lipgloss.Width(head)+lipgloss.Width(tail)+3 <= w {
			sb.WriteString(head + styleHint.Render("   "+tail) + "\n")
		} else {
			sb.WriteString(head + "\n")
			sb.WriteString(styleHint.Render(wrapIndent(tail, w)) + "\n")
		}
	}
	if an.Earlier > 0 {
		note := fmt.Sprintf("%d evaluation%s from earlier settings kept in recipe history, not used here.", an.Earlier, plural(an.Earlier))
		sb.WriteString(styleHint.Render(wrapText(note, w)) + "\n")
	}
	if an.Invalid > 0 {
		note := fmt.Sprintf("Skipped %d evaluation%s with scores outside 1–7.", an.Invalid, plural(an.Invalid))
		sb.WriteString(styleHint.Render(wrapText(note, w)) + "\n")
	}

	// ---- sensory profile ----
	if an.Samples > 0 {
		sb.WriteString("\n" + styleSection.Render(fmt.Sprintf("Sensory profile (latest %d for these settings)", an.Samples)) + "\n")
		for _, ax := range sensoryAxes {
			v := an.Averages[ax.Key]
			sb.WriteString(fmt.Sprintf("  %s %s %4.1f\n",
				padRight(ax.Label, 12), scoreBar(int(math.Round(v))), v))
		}
		sb.WriteString(fmt.Sprintf("  %s %s %4.1f   %s\n",
			padRight("Overall", 12), scoreBar(int(math.Round(an.OverallAvg))), an.OverallAvg,
			verdictStyle.Render(an.Verdict)))
	}

	// ---- roast window ----
	sb.WriteString("\n" + styleSection.Render("Roast window ("+b.Name+")") + "\n")
	for _, c := range an.BandChecks {
		mark, markStyle := "✓", styleGood
		switch {
		case c.Unchecked:
			mark, markStyle = "–", styleHint
		case !c.OK:
			mark, markStyle = "⚠", styleWarn
		}
		line := fmt.Sprintf("%-11s %-9s window %s", c.Param, c.Current, c.Window)
		if lipgloss.Width(line)+4 <= w {
			sb.WriteString("  " + markStyle.Render(mark) + " " + line + "\n")
		} else {
			sb.WriteString("  " + markStyle.Render(mark) + " " + c.Param + " " + c.Current + "\n")
			sb.WriteString(styleHint.PaddingLeft(4).Render(wrapText("window "+c.Window, w-4)) + "\n")
		}
	}
	sb.WriteString(styleHint.Render(wrapIndent(b.Hint, w-2)) + "\n")

	// ---- suggestions ----
	sb.WriteString("\n" + styleSection.Render("Tune for your next brew") + "\n")
	sb.WriteString(styleHint.Render(wrapText(an.Guidance, w)) + "\n")
	if an.Samples == 1 {
		sb.WriteString(styleHint.Render(wrapText("Based on one cup; repeat to confirm.", w)) + "\n")
	}
	if len(an.Suggestions) > 0 {
		sb.WriteString(styleHint.Render(wrapText("Change one variable at a time, then rate the next cup.", w)) + "\n")
	}
	for i, s := range an.Suggestions {
		prioPlain, prioStyle := "alternative", styleHint
		if i == 0 {
			prioPlain, prioStyle = "try first", styleGood
		}
		prio := prioStyle.Render(prioPlain)
		header := fmt.Sprintf("%d. %-12s %s → %s", i+1, padRight(s.Param, 12), s.Current, s.Target)
		if lipgloss.Width("  "+header)+lipgloss.Width("  "+prioPlain) <= w {
			sb.WriteString("  " + styleSelRow.Render(header) + "  " + prio + "\n")
		} else {
			for _, ln := range strings.Split(wrapText(header, w-2), "\n") {
				sb.WriteString("  " + styleSelRow.Render(ln) + "\n")
			}
			sb.WriteString("  " + prio + "\n")
		}
		reason := s.Reason
		if s.OutsideWindow {
			reason += " This target is outside the roast window."
		}
		for _, ln := range strings.Split(wrapText(reason, w-5), "\n") {
			sb.WriteString("     " + styleHint.Render(ln) + "\n")
		}
	}
	return sb.String()
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
