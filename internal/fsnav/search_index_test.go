package fsnav

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestIndexSubdirsBFSAndExclusions(t *testing.T) {
	home := t.TempDir()
	for _, rel := range []string{
		"Documentos/Trabalho/MeuApp",
		"Documentos/node_modules/pkg",
		"Library/Caches/Foo",
		"Downloads/Fotos",
		".hidden/Secret",
	} {
		if err := os.MkdirAll(filepath.Join(home, rel), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	indexed := IndexSubdirs([]IndexRoot{{Path: home, MaxDepth: 4}}, home, false, 100)
	byName := make(map[string]bool)
	for _, e := range indexed {
		byName[e.Name] = true
	}

	if !byName["Documentos"] || !byName["Trabalho"] || !byName["MeuApp"] || !byName["Fotos"] {
		t.Fatalf("expected nested visible folders to be indexed, got %+v", byName)
	}
	if byName["node_modules"] || byName["pkg"] || byName["Library"] || byName["Caches"] || byName[".hidden"] || byName["Secret"] {
		t.Fatalf("expected noisy/hidden folders to be skipped, got %+v", byName)
	}

	// With showHidden=true, .hidden should be indexed, while node_modules/Library stay excluded.
	indexedHidden := IndexSubdirs([]IndexRoot{{Path: home, MaxDepth: 4}}, home, true, 100)
	byNameH := make(map[string]bool)
	for _, e := range indexedHidden {
		byNameH[e.Name] = true
	}
	if !byNameH[".hidden"] || !byNameH["Secret"] {
		t.Fatalf("expected .hidden and Secret when showHidden=true, got %+v", byNameH)
	}
	if byNameH["node_modules"] || byNameH["Library"] {
		t.Fatalf("expected node_modules and Library skipped even when showHidden=true, got %+v", byNameH)
	}
}

func TestIndexSubdirsContextualExclusions(t *testing.T) {
	home := t.TempDir()
	for _, rel := range []string{
		"Library/Caches/Foo",
		"AppData/Local",
		"Work/library/Books",
		"Work/vendor/dep",
		"Work/plainvendor/Keep",
		"Work/vendorlib/Keep2",
	} {
		if err := os.MkdirAll(filepath.Join(home, rel), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// A Go-style vendor directory is recognized by its modules.txt marker.
	if err := os.WriteFile(filepath.Join(home, "Work", "vendor", "modules.txt"), []byte("# deps\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	indexed := IndexSubdirs([]IndexRoot{{Path: home, MaxDepth: 6}}, home, false, 200)
	byName := make(map[string]bool)
	for _, e := range indexed {
		byName[e.Name] = true
	}

	// Home-level system folders stay excluded.
	for _, skipped := range []string{"Library", "Caches", "Foo", "AppData", "Local", "dep"} {
		if byName[skipped] {
			t.Errorf("expected %q to be skipped, got %+v", skipped, byName)
		}
	}
	// Project folders with the same names are legitimate results.
	for _, kept := range []string{"Work", "library", "Books", "plainvendor", "Keep", "vendorlib", "Keep2"} {
		if !byName[kept] {
			t.Errorf("expected %q to be indexed, got %+v", kept, byName)
		}
	}
	if byName["vendor"] {
		t.Errorf("expected Go vendor dir with modules.txt to be skipped, got %+v", byName)
	}
}

func namesOf(entries []DirEntry) map[string]bool {
	out := make(map[string]bool, len(entries))
	for _, e := range entries {
		out[e.Name] = true
	}
	return out
}

func TestIndexSubdirsCachedInvalidatesOnChange(t *testing.T) {
	home := t.TempDir()
	for _, rel := range []string{"Projects/Alpha", "Projects/Beta", ".hidden/Secret"} {
		if err := os.MkdirAll(filepath.Join(home, rel), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cachePath := filepath.Join(t.TempDir(), "index-cache.json")
	roots := []IndexRoot{{Path: home, MaxDepth: 4}}

	first := namesOf(IndexSubdirsCached(cachePath, roots, home, false, 200))
	for _, want := range []string{"Projects", "Alpha", "Beta"} {
		if !first[want] {
			t.Fatalf("expected %q in first scan, got %+v", want, first)
		}
	}
	if first[".hidden"] || first["Secret"] {
		t.Fatalf("hidden folders should be excluded, got %+v", first)
	}
	if _, err := os.Stat(cachePath); err != nil {
		t.Fatalf("expected cache file to be written: %v", err)
	}

	// Same tree: cache hit returns the same entries.
	second := namesOf(IndexSubdirsCached(cachePath, roots, home, false, 200))
	if len(second) != len(first) || !second["Alpha"] || !second["Beta"] {
		t.Fatalf("unexpected cached result: %+v", second)
	}

	// Changing showHidden uses a different cache key and picks up hidden folders.
	withHidden := namesOf(IndexSubdirsCached(cachePath, roots, home, true, 200))
	if !withHidden[".hidden"] || !withHidden["Secret"] {
		t.Fatalf("expected hidden folders when showHidden=true, got %+v", withHidden)
	}

	// Adding a folder changes the parent's mtime, which invalidates the cache.
	if err := os.MkdirAll(filepath.Join(home, "Projects", "Gamma"), 0o755); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(filepath.Join(home, "Projects"), future, future); err != nil {
		t.Fatal(err)
	}
	third := namesOf(IndexSubdirsCached(cachePath, roots, home, false, 200))
	if !third["Gamma"] {
		t.Fatalf("expected newly created Gamma after invalidation, got %+v", third)
	}

	// Removing a folder also invalidates via the parent's mtime.
	if err := os.RemoveAll(filepath.Join(home, "Projects", "Alpha")); err != nil {
		t.Fatal(err)
	}
	later := future.Add(2 * time.Second)
	if err := os.Chtimes(filepath.Join(home, "Projects"), later, later); err != nil {
		t.Fatal(err)
	}
	fourth := namesOf(IndexSubdirsCached(cachePath, roots, home, false, 200))
	if fourth["Alpha"] {
		t.Fatalf("expected removed Alpha to disappear, got %+v", fourth)
	}
	if !fourth["Gamma"] || !fourth["Beta"] {
		t.Fatalf("expected remaining folders after removal, got %+v", fourth)
	}

	// A corrupt cache file is ignored and rebuilt transparently.
	if err := os.WriteFile(cachePath, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	fifth := namesOf(IndexSubdirsCached(cachePath, roots, home, false, 200))
	if !fifth["Gamma"] || fifth["Alpha"] {
		t.Fatalf("expected fresh scan after corrupt cache, got %+v", fifth)
	}
}
