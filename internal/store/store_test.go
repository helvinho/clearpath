package store

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStoreDefaultsAndPersistence(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	if err := s.Load(); err != nil {
		t.Fatalf("Load on missing file returned error: %v", err)
	}
	if s.State.Language != "pt" {
		t.Fatalf("expected default lang pt, got %q", s.State.Language)
	}
	if s.State.ShowHidden {
		t.Fatalf("expected ShowHidden false by default")
	}

	s.SetLanguage("en")
	s.SetShowHidden(true)
	if !s.ToggleFavorite("/tmp/projetos") {
		t.Fatalf("expected favorite to be added")
	}
	if !s.IsFavorite("/tmp/projetos/") {
		t.Fatalf("expected cleaned path to match favorite")
	}
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	s.RecordVisit("/tmp/projetos")
	s.RecordVisit("/tmp/downloads")
	s.RecordVisit("/tmp/projetos")

	if err := s.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	s2 := New(dir)
	if err := s2.Load(); err != nil {
		t.Fatalf("Reload failed: %v", err)
	}
	if s2.State.Language != "en" || !s2.State.ShowHidden {
		t.Fatalf("unexpected reloaded settings: %+v", s2.State)
	}
	if len(s2.State.Favorites) != 1 || s2.State.Favorites[0] != filepath.Clean("/tmp/projetos") {
		t.Fatalf("unexpected favorites: %+v", s2.State.Favorites)
	}
	if len(s2.State.Recents) != 2 {
		t.Fatalf("expected 2 recents, got %d", len(s2.State.Recents))
	}
	if s2.State.Recents[0].Path != filepath.Clean("/tmp/projetos") || s2.State.Recents[0].Visits != 2 {
		t.Fatalf("expected projetos at front with 2 visits, got %+v", s2.State.Recents[0])
	}

	if s2.ToggleFavorite("/tmp/projetos") {
		t.Fatalf("expected second toggle to remove favorite")
	}
	if s2.IsFavorite("/tmp/projetos") {
		t.Fatalf("expected favorite to be removed")
	}
}

func TestStoreRecentsCap(t *testing.T) {
	s := New(t.TempDir())
	for i := 0; i < MaxRecents+10; i++ {
		s.RecordVisit(fmt.Sprintf("/tmp/folder-%d", i))
	}
	if len(s.State.Recents) != MaxRecents {
		t.Fatalf("expected recents capped at %d, got %d", MaxRecents, len(s.State.Recents))
	}
	wantFront := filepath.Clean(fmt.Sprintf("/tmp/folder-%d", MaxRecents+9))
	if s.State.Recents[0].Path != wantFront {
		t.Fatalf("expected %s at front, got %s", wantFront, s.State.Recents[0].Path)
	}
}

func TestStoreCorruptFileRecovers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, stateFileName)
	if err := os.WriteFile(path, []byte("{not-json"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := New(dir)
	if err := s.Load(); err == nil {
		t.Fatalf("expected error on corrupt json")
	}
	if s.State.Language != "pt" || s.State.Favorites == nil || s.State.Recents == nil {
		t.Fatalf("expected defaults after corrupt json: %+v", s.State)
	}
}
