package main

import (
	"path/filepath"
	"testing"
)

func TestRatingsFollowBrewRevision(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recipes.json")
	s := NewStore(path)
	r := &s.Recipes[0]
	id := r.ID
	r.WaterG, r.TempC = 220.5, 90.5
	r.Evals = []Evaluation{cup(3, 2, 6, 4, 3)} // legacy JSON has no revision
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	s, err := LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	r = s.Find(id)
	a := newApp(s)
	if got := analyze(*r).Samples; got != 1 {
		t.Fatalf("legacy rating should count before a brew change, got %d ratings", got)
	}

	f := newFormView(a, r)
	f.fields[fNotes].input.SetValue("new notes")
	f.save()
	if r.BrewRevision != 0 || r.WaterG != 220.5 || r.TempC != 90.5 || analyze(*r).Samples != 1 {
		t.Fatalf("notes-only edit should not change brew settings or rating scope: %+v", r)
	}

	f = newFormView(a, r)
	f.fields[fTemp].input.SetValue("88")
	f.save()
	if an := analyze(*r); r.BrewRevision != 1 || an.Samples != 0 || an.Earlier != 1 {
		t.Fatalf("temperature edit should start fresh without removing history: %+v", an)
	}

	a.eval.open(id)
	a.eval.rating.scores[6] = 6
	a.eval.save()
	if an := analyze(*r); an.Samples != 1 || an.Earlier != 1 || an.OverallAvg != 6 {
		t.Fatalf("fresh rating should describe only the new settings: %+v", an)
	}

	s, err = LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	r = s.Find(id)
	if an := analyze(*r); r.BrewRevision != 1 || an.Samples != 1 || an.Earlier != 1 {
		t.Fatalf("revision scope must survive reload: %+v", an)
	}

	a = newApp(s)
	a.brew.open(id)
	a.brew.adjust(1)
	a.brew.apply()
	if an := analyze(*r); r.BrewRevision != 2 || an.Samples != 0 || an.Earlier != 2 {
		t.Fatalf("scaling the batch should start fresh too: %+v", an)
	}
}

func TestEvaluationSaveCanBeRetriedWithoutDuplicate(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(filepath.Join(dir, "missing-parent", "data.json"))
	a := newApp(s)
	r := &s.Recipes[0]
	a.eval.open(r.ID)
	a.eval.save()
	if len(r.Evals) != 0 || a.eval.rating == nil {
		t.Fatalf("a failed save should preserve the form without appending a rating")
	}
	s.Path = filepath.Join(dir, "data.json")
	a.eval.save()
	if len(r.Evals) != 1 || a.eval.rating != nil {
		t.Fatalf("retry should save exactly one rating")
	}
}
