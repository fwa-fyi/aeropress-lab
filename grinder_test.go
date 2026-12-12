package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestGrinderConfig(t *testing.T) {
	if grinderConfigErr != nil {
		t.Fatal(grinderConfigErr)
	}
	if grinder.Key != "K7" || grinder.Full != (clickRange{0, 125}) || grinder.AeroPress != (clickRange{40, 100}) {
		t.Fatalf("unexpected bundled grinder: %+v", grinder)
	}
	for _, config := range []string{
		`{}`,
		`{"first": {}, "second": {}}`,
		`{"test": {"key": "T", "range": {"grinder": {"to": 100}, "aeropress": {"from": 40, "to": 60}}}}`,
		`{"test": {"key": "T", "range": {"grinder": {"from": 0, "to": 100}, "aeropress": {"from": 60, "to": 40}}}}`,
		`{"test": {"key": "T", "range": {"grinder": {"from": 0, "to": 100}, "aeropress": {"from": 40, "to": 120}}}}`,
	} {
		if _, err := parseGrinder([]byte(config)); err == nil {
			t.Errorf("accepted invalid config %s", config)
		}
	}
	other, err := parseGrinder([]byte(`{"test": {"key": "T", "range": {"grinder": {"from": 0, "to": 60}, "aeropress": {"from": 10, "to": 40}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := other.mappedRange("medium"); !ok || got != (clickRange{25, 30}) {
		t.Errorf("expected mapping from config, got %v (known: %v)", got, ok)
	}
}

func TestGrindDisplay(t *testing.T) {
	click := 85 // deliberately outside the description's mapping
	for _, tt := range []struct {
		description string
		click       *int
		want        string
	}{
		{"medium", &click, "medium | 70-80 | 85"},
		{"medium-fine (like table salt)", &click, "medium-fine (like table salt) | 60-70 | 85"},
		{"medium-fine | 70-80", nil, "medium-fine | 60-70 | –"},
		{"medium-fine to fine", nil, "medium-fine to fine | 50-70 | –"},
		{"very fine", nil, "very fine | 40-50 | –"},
		{"coarse", nil, "coarse | 90-100 | –"},
		{"table salt", &click, "table salt | – | 85"},
	} {
		if got := grindLabel(Recipe{Grind: tt.description, GrindNumber: tt.click}); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}

func TestEditorGrindNumberPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recipes.json")
	s := NewStore(path)
	r := &s.Recipes[0]
	r.Grind = "medium-fine | 70-80"
	a := newApp(s)
	f := newFormView(a, r)
	for _, invalid := range []string{"-1", "126", "72.5"} {
		f.fields[fGrindNumber].input.SetValue(invalid)
		f.save()
		if !strings.Contains(f.errMsg, "0-125") || r.GrindNumber != nil {
			t.Fatalf("accepted invalid grind number %q or didn't explain the valid range: %q", invalid, f.errMsg)
		}
	}
	f.fields[fGrindNumber].input.SetValue("0")
	f.save()
	if r.GrindNumber == nil || *r.GrindNumber != 0 || r.BrewRevision != 1 {
		t.Fatalf("click zero must be a real brew setting: %+v", r)
	}

	s, err := LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	r = &s.Recipes[0]
	a = newApp(s)
	f = newFormView(a, r)
	if got := f.fields[fGrindNumber].input.Value(); got != "0" || r.Grind != "medium-fine | 70-80" {
		t.Fatalf("reload lost the exact setting or original description: %+v", r)
	}
	f.fields[fNotes].input.SetValue("notes only")
	f.save()
	if r.BrewRevision != 1 {
		t.Fatalf("unchanged clicks must not start a new revision: %+v", r)
	}
	f = newFormView(a, r)
	f.fields[fGrindNumber].input.SetValue("72")
	f.save()
	if r.GrindNumber == nil || *r.GrindNumber != 72 || r.BrewRevision != 2 {
		t.Fatalf("changed clicks must start a new revision: %+v", r)
	}
	f = newFormView(a, r)
	f.fields[fGrindNumber].input.SetValue("")
	f.save()
	if r.GrindNumber != nil || r.BrewRevision != 3 {
		t.Fatalf("clearing the grind setting must leave it unrecorded: %+v", r)
	}
}
