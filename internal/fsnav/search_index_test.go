package fsnav

import (
	"os"
	"path/filepath"
	"testing"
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

	indexed := IndexSubdirs([]IndexRoot{{Path: home, MaxDepth: 4}}, false, 100)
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
	indexedHidden := IndexSubdirs([]IndexRoot{{Path: home, MaxDepth: 4}}, true, 100)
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
