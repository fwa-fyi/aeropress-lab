package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recipes.json")

	s := NewStore(path)
	if len(s.Recipes) != 1 {
		t.Fatalf("expected the sample recipe, got %d", len(s.Recipes))
	}
	s.Recipes[0].Evals = append(s.Recipes[0].Evals, Evaluation{
		Acidity: 4, Sweetness: 5, Bitterness: 3, Body: 4, Aroma: 5, Aftertaste: 4, Overall: 5,
	})
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Recipes) != 1 || len(loaded.Recipes[0].Evals) != 1 {
		t.Fatalf("round trip lost data: %+v", loaded.Recipes)
	}
	if loaded.Recipes[0].Evals[0].Overall != 5 {
		t.Errorf("lost the score, got %d", loaded.Recipes[0].Evals[0].Overall)
	}

	// upsert and delete
	r := loaded.Recipes[0]
	r.Name = "Renamed"
	loaded.Upsert(r)
	if loaded.Find(r.ID).Name != "Renamed" {
		t.Error("upsert did not update in place")
	}
	if !loaded.Delete(r.ID) || loaded.Find(r.ID) != nil {
		t.Error("delete failed")
	}
	if err := loaded.Save(); err != nil {
		t.Fatal(err)
	}
	again, err := LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Recipes) != 0 {
		t.Errorf("expected empty store after delete, got %d", len(again.Recipes))
	}
}

func TestLoadMissingFileSeedsSample(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")
	s, err := LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Recipes) != 1 || s.Recipes[0].Name == "" {
		t.Fatalf("expected a seeded sample recipe, got %+v", s.Recipes)
	}
}

func TestLoadCorruptFileRefusesToStart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadStore(path); err == nil {
		t.Fatal("expected an error for a corrupt file")
	}
}
