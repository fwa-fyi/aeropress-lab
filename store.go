package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Recipe is one AeroPress recipe together with its evaluation history.
//
// Roast uses the scale 1..7: 1 = light, 4 = medium, 7 = heavy/dark.
type Recipe struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	Roast        int          `json:"roast"` // 1 light ... 7 dark
	DoseG        float64      `json:"dose_g"`
	WaterG       float64      `json:"water_g"`
	TempC        float64      `json:"temp_c"`
	BrewSec      int          `json:"brew_sec"`
	Grind        string       `json:"grind"`
	GrindNumber  *int         `json:"grind_number,omitempty"` // actual grinder clicks; nil if unrecorded
	Method       string       `json:"method"`                 // Standard | Inverted
	Filter       string       `json:"filter"`                 // Paper | Double paper | Metal
	Agitation    string       `json:"agitation"`
	Notes        string       `json:"notes"`
	Evals        []Evaluation `json:"evals"`
	BrewRevision uint64       `json:"brew_revision,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

// Evaluation scores one brewed cup on a 1..7 scale per sensory axis.
type Evaluation struct {
	Date         time.Time `json:"date"`
	BrewRevision uint64    `json:"brew_revision,omitempty"`
	Acidity      int       `json:"acidity"`
	Sweetness    int       `json:"sweetness"`
	Bitterness   int       `json:"bitterness"`
	Body         int       `json:"body"`
	Aroma        int       `json:"aroma"`
	Aftertaste   int       `json:"aftertaste"`
	Overall      int       `json:"overall"`
	Notes        string    `json:"notes"`
}

// Ratio returns water grams per gram of coffee (e.g. 14.7 for a 1:14.7 brew).
func (r Recipe) Ratio() float64 {
	if r.DoseG <= 0 {
		return 0
	}
	return r.WaterG / r.DoseG
}

// RatioLabel renders the ratio as "1:14.7".
func (r Recipe) RatioLabel() string {
	if r.Ratio() == 0 {
		return "–"
	}
	return "1:" + fmtRatio(r.Ratio())
}

// Store persists recipes as JSON.
type Store struct {
	Path    string   `json:"-"`
	Recipes []Recipe `json:"recipes"`
}

// LoadStore reads the data file, seeding a sample recipe when it does not exist yet.
func LoadStore(path string) (*Store, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return NewStore(path), nil
		}
		return nil, err
	}
	s := &Store{Path: path}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, fmt.Errorf("could not parse %s: %w", path, err)
	}
	s.Path = path
	return s, nil
}

// NewStore creates an empty store with one clearly marked sample recipe.
func NewStore(path string) *Store {
	return &Store{Path: path, Recipes: []Recipe{sampleRecipe()}}
}

// Save writes the store to disk atomically.
func (s *Store) Save() error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.Path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.Path)
}

// Find returns a pointer to a recipe by ID, or nil.
func (s *Store) Find(id string) *Recipe {
	for i := range s.Recipes {
		if s.Recipes[i].ID == id {
			return &s.Recipes[i]
		}
	}
	return nil
}

// Upsert inserts or replaces a recipe by ID.
func (s *Store) Upsert(r Recipe) {
	for i := range s.Recipes {
		if old := s.Recipes[i]; old.ID == r.ID {
			r.BrewRevision = old.BrewRevision
			if !sameBrew(old, r) {
				r.BrewRevision++
			}
			s.Recipes[i] = r
			return
		}
	}
	s.Recipes = append(s.Recipes, r)
}

// sameBrew ignores metadata edits but treats scaling the batch as a brew change.
func sameBrew(a, b Recipe) bool {
	return a.Roast == b.Roast && a.DoseG == b.DoseG && a.WaterG == b.WaterG &&
		a.TempC == b.TempC && a.BrewSec == b.BrewSec && a.Grind == b.Grind &&
		a.Method == b.Method && a.Filter == b.Filter && a.Agitation == b.Agitation &&
		sameGrindNumber(a.GrindNumber, b.GrindNumber)
}

func sameGrindNumber(a, b *int) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// saveRecipe rolls back the in-memory change if it cannot be persisted.
func (s *Store) saveRecipe(r Recipe) error {
	old := s.Find(r.ID)
	var previous Recipe
	if old != nil {
		previous = *old
	}
	s.Upsert(r)
	if err := s.Save(); err != nil {
		if old != nil {
			*old = previous
		} else {
			s.Recipes = s.Recipes[:len(s.Recipes)-1]
		}
		return err
	}
	return nil
}

// Delete removes a recipe by ID and reports whether it existed.
func (s *Store) Delete(id string) bool {
	for i := range s.Recipes {
		if s.Recipes[i].ID == id {
			s.Recipes = append(s.Recipes[:i], s.Recipes[i+1:]...)
			return true
		}
	}
	return false
}

func newID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

func sampleRecipe() Recipe {
	now := time.Now()
	return Recipe{
		ID:        newID(),
		Name:      "Sample – Classic AeroPress",
		Roast:     4,
		DoseG:     15,
		WaterG:    220,
		TempC:     90,
		BrewSec:   90,
		Grind:     "medium-fine (like table salt)",
		Method:    "Standard",
		Filter:    "Paper",
		Agitation: "3 gentle stirs right after the pour",
		Notes:     "Sample recipe – rate it (v), tune it (i) or delete it (d).",
		CreatedAt: now,
		UpdatedAt: now,
	}
}
