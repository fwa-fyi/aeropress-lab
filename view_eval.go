package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// ratingState is the 1..7 scoring form for one brew.
type ratingState struct {
	recipe Recipe
	scores [7]int // acidity, sweetness, bitterness, body, aroma, aftertaste, overall
	notes  textinput.Model
	idx    int // 0..6 = score rows, 7 = notes
}

// evalView picks a recipe and scores a brew of it.
type evalView struct {
	app    *app
	list   list.Model
	rating *ratingState
	w, h   int
}

func newEvalView(a *app) *evalView {
	v := &evalView{app: a}
	v.list = newList("Rate a brew", v.items())
	return v
}

func (v *evalView) items() []list.Item {
	items := make([]list.Item, 0, len(v.app.store.Recipes))
	for _, r := range v.app.store.Recipes {
		items = append(items, recipeItem{r})
	}
	return items
}

func (v *evalView) refresh() {
	v.list.SetItems(v.items())
}

func (v *evalView) setSize(w, h int) {
	v.w, v.h = w, h
	v.list.SetSize(w, h)
}

// open starts the rating form for one recipe.
func (v *evalView) open(id string) tea.Cmd {
	r := v.app.store.Find(id)
	if r == nil {
		return nil
	}
	notes := textinput.New()
	notes.Prompt = ""
	notes.Placeholder = "tasting notes (optional), e.g. chocolate, long finish"
	notes.CharLimit = 200
	notes.PromptStyle = styleValue
	notes.TextStyle = styleValue
	notes.PlaceholderStyle = styleHint

	st := &ratingState{recipe: *r, notes: notes}
	for i := range st.scores {
		st.scores[i] = 4 // start in the middle of the scale
	}
	v.rating = st
	return textinput.Blink
}

func (v *evalView) blinkCmd() tea.Cmd {
	if v.rating != nil && v.rating.idx == 7 {
		return v.rating.notes.Focus()
	}
	return textinput.Blink
}

func (v *evalView) Update(msg tea.Msg) tea.Cmd {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		if v.rating != nil && v.rating.idx == 7 {
			var cmd tea.Cmd
			v.rating.notes, cmd = v.rating.notes.Update(msg)
			return cmd
		}
		return nil
	}
	if v.rating != nil {
		return v.updateRating(k)
	}

	key := k.String()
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
				return v.open(it.r.ID)
			}
			return nil
		}
	}
	var cmd tea.Cmd
	v.list, cmd = v.list.Update(msg)
	return cmd
}

func (v *evalView) updateRating(k tea.KeyMsg) tea.Cmd {
	st := v.rating
	key := k.String()

	// Notes row: the text input owns the keyboard except for navigation.
	if st.idx == 7 {
		switch key {
		case "up", "shift+tab":
			st.idx = 6
			st.notes.Blur()
			return nil
		case "enter":
			return v.save()
		case "esc":
			v.rating = nil
			v.app.status = "Evaluation discarded"
			return nil
		}
		var cmd tea.Cmd
		st.notes, cmd = st.notes.Update(k)
		return cmd
	}

	switch key {
	case "up":
		st.idx = clamp(st.idx-1, 0, 6)
		return nil
	case "down":
		st.idx = clamp(st.idx+1, 0, 7)
		if st.idx == 7 {
			return st.notes.Focus()
		}
		return nil
	case "left":
		st.scores[st.idx] = clamp(st.scores[st.idx]-1, 1, 7)
		return nil
	case "right":
		st.scores[st.idx] = clamp(st.scores[st.idx]+1, 1, 7)
		return nil
	case "enter":
		if st.idx == 6 {
			return v.save()
		}
		st.idx++
		return nil
	case "esc":
		v.rating = nil
		v.app.status = "Evaluation discarded"
		return nil
	}
	return nil
}

// save appends the evaluation to the recipe and returns to the picker.
func (v *evalView) save() tea.Cmd {
	st := v.rating
	e := Evaluation{
		Date:         time.Now(),
		BrewRevision: st.recipe.BrewRevision,
		Acidity:      st.scores[0],
		Sweetness:    st.scores[1],
		Bitterness:   st.scores[2],
		Body:         st.scores[3],
		Aroma:        st.scores[4],
		Aftertaste:   st.scores[5],
		Overall:      st.scores[6],
		Notes:        strings.TrimSpace(st.notes.Value()),
	}
	r := v.app.store.Find(st.recipe.ID)
	if r == nil {
		v.rating = nil
		return nil
	}
	if r.BrewRevision != st.recipe.BrewRevision {
		v.rating = nil
		v.app.status = "Recipe settings changed – reopen the rating form"
		return nil
	}
	updated := *r
	updated.Evals = append(r.Evals[:len(r.Evals):len(r.Evals)], e)
	updated.UpdatedAt = e.Date
	if err := v.app.store.saveRecipe(updated); err != nil {
		v.app.status = "Save failed: " + err.Error()
		return nil
	}
	v.app.status = fmt.Sprintf("Evaluated %q – overall %d/7", r.Name, e.Overall)
	v.rating = nil
	v.refresh()
	v.app.recipes.refresh()
	v.app.refreshSideViews()
	return nil
}

func (v *evalView) View() string {
	if v.rating != nil {
		return ratingView(*v.rating, v.w)
	}
	return v.list.View()
}

func (v *evalView) hint() string {
	if v.rating != nil {
		if v.rating.idx == 7 {
			return "type notes · enter save · ↑ back to scores · esc cancel"
		}
		return "↑↓ row · ←→ score 1–7 · enter save (or next) · esc cancel"
	}
	return "enter rate · / filter · esc back · tab switch · q quit"
}

// ratingView renders the seven score rows plus the notes line.
func ratingView(st ratingState, w int) string {
	r := st.recipe
	b := bandFor(r.Roast)
	var sb strings.Builder

	sb.WriteString(styleSection.Render("Evaluate: "+r.Name) + "\n")
	meta := fmt.Sprintf("%s roast · %.1f g → %s · %s · %d s · %s",
		b.Name, r.DoseG, r.RatioLabel(), tempLabel(r.TempC), r.BrewSec, grindLabel(r))
	sb.WriteString(styleHint.Render(wrapText(meta, w)) + "\n")
	window := fmt.Sprintf("your window: %.0f–%.0f°C · %d–%d s · 1:%s–1:%s",
		b.TempMin, b.TempMax, b.TimeMin, b.TimeMax, fmtRatio(b.RatioMin), fmtRatio(b.RatioMax))
	sb.WriteString(styleHint.Render(wrapText(window, w)) + "\n\n")
	sb.WriteString(styleHint.Render(wrapText("Sensory scores: 1 = low, 7 = high (not good or bad). Overall: 1 = disliked, 7 = loved.", w)) + "\n\n")

	row := func(idx int, label string, score int, big bool) string {
		selected := idx == st.idx
		name := padRight(label, 12)
		bar := scoreBar(score)
		num := fmt.Sprintf("%d/7", score)
		numStyle := styleValue
		if big {
			numStyle = scoreStyle(score).Bold(true)
		}
		if selected {
			return styleSelRow.Render("▸") + " " + styleSelRow.Render(name) + " " +
				bar + "  " + numStyle.Bold(true).Render(num)
		}
		return styleHint.Render("  ") + styleValue.Render(name) + " " +
			bar + "  " + numStyle.Render(num)
	}

	for i, ax := range sensoryAxes {
		sb.WriteString(row(i, ax.Label, st.scores[i], false) + "\n")
	}
	sb.WriteString(row(6, "Overall", st.scores[6], true) + "\n")

	sb.WriteString("\n")
	if st.idx == 7 {
		sb.WriteString(styleSelRow.Render("▸ Notes") + "  " + st.notes.View() + "\n")
	} else {
		notes := st.notes.Value()
		if notes == "" {
			notes = st.notes.Placeholder
		}
		sb.WriteString(styleHint.Render("  Notes") + "  " + styleHint.Render(notes) + "\n")
	}
	return sb.String()
}
