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
| **Editor**   | the recipe form: name, roast level, dose, water, temp, brew time, grind, method, filter, agitation, notes |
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

## The evaluation system

After a brew, score each axis **1 (low) – 7 (high)**:

| Axis       | What you are rating                                   |
|------------|-------------------------------------------------------|
| Acidity    | brightness vs. flatness                               |
| Sweetness  | sugary vs. dull                                       |
| Bitterness | harsh/ashy vs. clean (the over-extraction signal)     |
| Body       | heavy/syrupy vs. watery                               |
| Aroma      | fragrance of crust and cup                            |
| Aftertaste | how long the finish lingers                           |
| Overall    | your gut score for the cup                            |

From the history the app derives:

* **averages** of the last five evaluations (recent brews outweigh old ones),
* **balance index** — 100 means all six senses are equally expressed,
  0 means one note dominates,
* **trend** — is the overall score improving ↑, steady → or declining ↓,
* a **verdict** (excellent … revisit the fundamentals).

## How recipes get tuned

The Insights report combines two layers:

1. **Roast-window checks** (always available): temperature, brew time and
   dose ratio are compared against the band for the recipe's roast level.
2. **Score-driven rules** (once you have evaluations, averaged over the last
   five brews):
   * *bitter + not sweet* → over-extraction: cooler water, shorter time,
     coarser grind, less agitation;
   * *sour + not sweet* → under-extraction: hotter water, longer time,
     finer grind, more agitation;
   * *high acidity + high bitterness* → harsh cup: cool slightly, coarsen;
   * *thin body* → finer grind, stronger ratio, metal/double-paper filter;
   * *flat profile* → more agitation, a touch more heat.

Rules are **merged per parameter** (never two conflicting changes for one
dial), evaluation-driven targets are **clamped back into the roast window**,
and the result is sorted by priority — `fix first`, `worth trying`,
`optional`. Brew it again, score it, and the next report reacts to the
result: a simple closed tuning loop.

## Files

| File                | Contents                                              |
|---------------------|-------------------------------------------------------|
| `main.go`           | entry point, data-file flag                           |
| `store.go`          | recipe/evaluation model, JSON persistence             |
| `tuning.go`         | roast windows, averages, balance, tuning rules        |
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

* `tuning_test.go` — the rules: over/under-extraction, window clamping,
  suggestion merging, balance/trend, and a healthy recipe that suggests
  nothing;
* `smoke_test.go` — walks the whole UI (create → validate → rate → report →
  detail → delete) plus a real Bubble Tea program boot/quit;
* `brew_test.go` — the `b` key from the recipe list/detail and the coffee &
  water calculator (fixed recipe ratio, stepping, applying the result to the
  recipe, panel fit);
* `store_test.go` — persistence round trips and corrupt-file handling;
* `render_test.go` — renders every screen with rich data
  (set `RENDER_DIR=/some/dir` to keep the dumps for inspection).
