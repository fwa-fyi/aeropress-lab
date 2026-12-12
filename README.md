# AeroPress Brew Lab

A small TUI for managing AeroPress recipes **and evaluating them** — no timer,
just recipes, cup scores and concrete advice on how to tune the next brew.

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea),
[Bubbles](https://github.com/charmbracelet/bubbles) and
[Lip Gloss](https://github.com/charmbracelet/lipgloss).

```
go run .
```

Data lives in `aeropress-recipes.json` next to the binary (change with
`-data path.json`). A clearly marked sample recipe is seeded on first run.
Press `q` to quit; everything is saved as you go.

## Screens (tab / shift+tab to switch)

| Tab        | What it does                                                        |
|------------|---------------------------------------------------------------------|
| **Recipes**  | browse (`/` filters), open the detail sheet, create/edit/rate/inspect/delete |
| **Brew**     | the brewing sheet for one recipe (`b` on the list or detail) plus a coffee/water calculator driven by the recipe's fixed ratio |
| **Editor**   | the recipe form: name, roast level, dose, water, temp, brew time, grind description and setting, method, filter, agitation, notes |
| **Evaluate** | pick a recipe, score the cup 1–7 per sense, add tasting notes        |
| **Insights** | the tuning report: verdict, sensory profile, roast-window check and prioritised changes for the next brew |
| **Help**     | short manual                                                        |

Common keys: `enter` open/advance/save · `esc` back/cancel · `↑ ↓ ← →` navigate
and adjust · `n/e/v/i/d/b` on the recipe list (new/edit/rate/inspect/delete/brew).

## The coffee & water calculator

The Brew tab always shows the recipe you came from. **The ratio comes from
the recipe and is fixed — it is never an input.** Coffee and water are the
two amounts you set, and the calculator works one out from the other:

* `↑ ↓` picks coffee or water: the amount being entered is marked
  `(input)`, the other one is `(computed)` from the fixed ratio,
* `← →` nudges the amount (`shift` for ten steps at a time) and the other
  amount follows immediately,
* the ratio is checked against the roast window of the recipe,
* `enter` writes both amounts back into the recipe (the ratio stays the
  same), `r` resets the calculator to the saved values,
* edited rows show the value stored in the recipe next to the new one.

## The roast scale

Every recipe carries a roast level on a **1–7** scale:

```
1 light · 2 light-medium · 3 medium-light · 4 medium ·
5 medium-dark · 6 dark · 7 heavy/dark
```

Each level has a *window* of sensible parameters (temperature, brew time,
dose ratio, a grind hint). Dark roasts are brittle and extract fast, so their
window sits at cooler water and shorter contact; light roasts need the
opposite. The report flags any recipe outside its window — even before you
have scored a single brew.

## Grinder settings

The app bundles the single grinder in `grinders.json`. Its full range is the
set of valid clicks; its AeroPress range is a guide. In both, `from` is finer
and `to` is coarser. The AeroPress range is split into six bands with shared
endpoints: very fine, fine, medium-fine, medium, medium-coarse, and coarse.
This gives the included K7 a `medium` range of `70-80`.

The grind display is **description | mapped range | actual setting**, for
example `medium | 70-80 | 72`. Enter the description and the actual click
separately in the Editor. The actual click can differ from the mapped range
and is saved as `grind_number`. Existing recipes without a number show `–`
in that slot; the app never guesses what click was used.

## The evaluation system

After a brew, score each sensory axis **1 (low intensity) – 7 (high intensity)**. Higher isn't necessarily better; **Overall** is how much you liked the cup.

| Axis       | What you are rating                                   |
|------------|-------------------------------------------------------|
| Acidity    | brightness vs. flatness                               |
| Sweetness  | sugary vs. dull                                       |
| Bitterness | how pronounced the bitterness is                      |
| Body       | heavy/syrupy vs. watery                               |
| Aroma      | fragrance of crust and cup                            |
| Aftertaste | how long the finish lingers                           |
| Overall    | your gut score for the cup                            |

Insights uses up to five recent ratings **for the current brew settings**. It shows average intensity, an overall verdict and a trend fitted across the recent overall scores. A fitted change of at least one overall point counts as improving or declining; one cup alone can't show a trend.

Changing a brewing parameter (including scaling the dose and water) starts a new revision. Earlier ratings stay in recipe history, but no longer guide tuning. Name and notes edits don't start a new revision. Ratings from existing recipe files without revision data are treated as belonging to the initial settings.

## How recipes get tuned

The roast window is a starting point, not a goal. Without ratings, the report suggests moving outlying parameters to the closest edge of the window, including the actual grind setting when recorded. Once you rate a cup, the window stays visible for reference but doesn't override the tasting advice. Taste-based grind adjustments move one click finer or coarser within the full grinder range.

Taste-based advice looks for a pattern in a majority of recent cups, not just in averaged scores. Bitterness with low sweetness can suggest easing extraction; high acidity with low sweetness can suggest increasing it. High acidity and bitterness together, or disagreement across cups, call for a repeat before changing settings. Without a competing extraction signal, thin body can prompt a strength test (a slightly higher dose at the same water amount), and flatness can prompt a small increase in extraction. Advice from a single cup is tentative.

Try the first experiment **or** one alternative, not all of them at once. Taste-driven targets stay within the editor's limits but may step outside the roast window; the report labels those targets. Brew again and rate the new settings before making another change.

## Files

| File                | Contents                                              |
|---------------------|-------------------------------------------------------|
| `main.go`           | entry point, data-file flag                           |
| `store.go`          | recipe/evaluation model, JSON persistence             |
| `grinders.json` / `grinder.go` | single grinder configuration and click-range mapping |
| `tuning.go`         | roast windows, rating summaries, and tuning rules     |
| `app.go`            | root model: tabs, header/footer, help screen          |
| `view_recipes.go`   | browser, recipe detail with evaluation history        |
| `view_brew.go`      | brewing sheet for one recipe and the coffee/water calculator |
| `view_form.go`      | recipe editor form                                    |
| `view_eval.go`      | recipe picker and 1–7 rating form                     |
| `view_insights.go`  | recipe picker and tuning report                       |
| `styles.go`         | palette, bars, text helpers                           |

## Tests

```
go test ./...
```

* `grinder_test.go` — configuration, grind mapping and exact setting persistence;
* `tuning_test.go` — taste signals, bounded adjustments, conflicting ratings,
  roast-window guidance and trends;
* `evaluation_test.go` — revision tracking through edits, ratings and batch
  scaling; safe retry when a rating cannot be saved;
* `smoke_test.go` — walks the whole UI (create → validate → rate → report →
  detail → delete) plus a real Bubble Tea program boot/quit;
* `brew_test.go` — the `b` key from the recipe list/detail and the coffee &
  water calculator (fixed recipe ratio, stepping, applying the result to the
  recipe, panel fit);
* `store_test.go` — persistence round trips and corrupt-file handling;
* `render_test.go` — renders every screen with rich data
  (set `RENDER_DIR=/some/dir` to keep the dumps for inspection).
