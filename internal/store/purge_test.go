package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPurgeOnlyDeletesOwnFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "clearpath")
	s := New(dir)
	if err := s.Update(func(fresh *Store) { fresh.ToggleFavorite("/tmp") }); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"index-cache.json", "state-1.tmp", "index-cache-1.tmp", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Purge(); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "notes.txt" {
		t.Fatalf("expected only notes.txt to remain, got %v, %v", entries, err)
	}

	if err := os.Remove(filepath.Join(dir, "notes.txt")); err != nil {
		t.Fatal(err)
	}
	if err := s.Purge(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("empty folder should be removed, got %v", err)
	}
	if err := s.Purge(); err != nil {
		t.Fatalf("purging twice should be fine: %v", err)
	}
}
