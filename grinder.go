package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

//go:embed grinders.json
var grinderConfig []byte

var grinder, grinderConfigErr = parseGrinder(grinderConfig)

type clickRange struct{ From, To int }

func (r clickRange) contains(click int) bool { return r.From <= click && click <= r.To }
func (r clickRange) String() string          { return fmt.Sprintf("%d-%d", r.From, r.To) }

type grinderSpec struct {
	Key       string
	Full      clickRange
	AeroPress clickRange
}

func parseGrinder(data []byte) (grinderSpec, error) {
	type bounds struct{ From, To *int }
	var entries map[string]struct {
		Key   string `json:"key"`
		Range struct {
			Grinder   bounds `json:"grinder"`
			AeroPress bounds `json:"aeropress"`
		} `json:"range"`
	}
	if err := json.Unmarshal(data, &entries); err != nil {
		return grinderSpec{}, err
	}
	if len(entries) != 1 {
		return grinderSpec{}, fmt.Errorf("expected exactly one grinder, found %d", len(entries))
	}
	valid := func(b bounds) bool {
		return b.From != nil && b.To != nil && *b.From >= 0 && *b.From < *b.To
	}
	var spec grinderSpec
	for name, entry := range entries {
		if strings.TrimSpace(name) == "" || strings.TrimSpace(entry.Key) == "" {
			return grinderSpec{}, fmt.Errorf("the grinder must have a name and a key")
		}
		g, a := entry.Range.Grinder, entry.Range.AeroPress
		if !valid(g) || !valid(a) || *a.From < *g.From || *a.To > *g.To {
			return grinderSpec{}, fmt.Errorf("%s: expected fine-to-coarse ranges with the AeroPress range inside the grinder range", name)
		}
		spec = grinderSpec{Key: entry.Key, Full: clickRange{*g.From, *g.To}, AeroPress: clickRange{*a.From, *a.To}}
	}
	return spec, nil
}

// The AeroPress range is divided into equal-width bands from fine to coarse.
// Adjacent bands share a boundary click; these are guides, not hard limits.
var grindBands = [...]string{"very fine", "fine", "medium-fine", "medium", "medium-coarse", "coarse"}

func (g grinderSpec) mappedRange(description string) (clickRange, bool) {
	// Recognize labels with trailing notes, such as "medium-fine (like table salt)".
	if i := strings.IndexAny(description, "(,|"); i >= 0 {
		description = description[:i]
	}
	index := func(s string) int {
		s = strings.Join(strings.Fields(s), " ")
		s = strings.NewReplacer("medium fine", "medium-fine", "medium coarse", "medium-coarse", "very-fine", "very fine").Replace(s)
		for i, label := range grindBands {
			if s == label {
				return i
			}
		}
		return -1
	}
	first, last, combined := strings.Cut(strings.ToLower(description), " to ")
	if !combined {
		last = first
	}
	a, b := index(first), index(last)
	if a < 0 || b < 0 {
		return clickRange{}, false
	}
	boundary := func(i int) int {
		span := g.AeroPress.To - g.AeroPress.From
		return g.AeroPress.From + int(math.Round(float64(span)*float64(i)/float64(len(grindBands))))
	}
	return clickRange{boundary(min(a, b)), boundary(max(a, b) + 1)}, true
}

// grindDescription hides a legacy range suffix in read-only views. The original
// text stays in the recipe file; a range never implies an actual setting.
func grindDescription(text string) string {
	label, suffix, ok := strings.Cut(text, "|")
	if ok {
		from, to, ok := strings.Cut(strings.ReplaceAll(suffix, "–", "-"), "-")
		if ok {
			_, fromErr := strconv.Atoi(strings.TrimSpace(from))
			_, toErr := strconv.Atoi(strings.TrimSpace(to))
			if fromErr == nil && toErr == nil {
				return strings.TrimSpace(label)
			}
		}
	}
	return strings.TrimSpace(text)
}

func grindNumberLabel(click *int) string {
	if click == nil {
		return "–"
	}
	return strconv.Itoa(*click)
}

func grindLabel(r Recipe) string {
	text := grindDescription(r.Grind)
	window := "–"
	if mapped, ok := grinder.mappedRange(text); ok {
		window = mapped.String()
	}
	if text == "" {
		text = "unset"
	}
	return strings.Join([]string{text, window, grindNumberLabel(r.GrindNumber)}, " | ")
}
