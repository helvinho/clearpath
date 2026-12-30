package fsnav

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	// DefaultMaxIndexDirs caps recursive search indexing so it stays instant even on large disks.
	DefaultMaxIndexDirs = 4000
)

// IndexRoot specifies a starting directory and maximum BFS depth for recursive folder search.
type IndexRoot struct {
	Path     string
	MaxDepth int
}

// skipIndexDirs contains noisy/huge cache, system, and dependency directories skipped during deep search.
var skipIndexDirs = map[string]bool{
	"node_modules":               true,
	".git":                       true,
	".hg":                        true,
	".svn":                       true,
	"library":                    true, // macOS ~/Library
	"appdata":                    true, // Windows AppData
	"$recycle.bin":               true,
	"system volume information":  true,
	"vendor":                     true,
	"__pycache__":                true,
	".cache":                     true,
	".npm":                       true,
	".cargo":                     true,
	".rustup":                    true,
	".gradle":                    true,
	".venv":                      true,
	"venv":                       true,
	"photos library.photoslibrary": true,
	"music library.musiclibrary":   true,
	"tv library.tvlibrary":         true,
}

func shouldSkipIndexDir(name string) bool {
	return skipIndexDirs[strings.ToLower(name)]
}

func indexPathKey(p string) string {
	clean := filepath.Clean(p)
	if runtime.GOOS == "windows" {
		return strings.ToLower(clean)
	}
	return clean
}

// IndexSubdirs performs a breadth-first scan of subdirectories across roots,
// skipping noisy system/dependency directories and avoiding symlink loops.
func IndexSubdirs(roots []IndexRoot, showHidden bool, maxTotal int) []DirEntry {
	if maxTotal <= 0 {
		maxTotal = DefaultMaxIndexDirs
	}

	type queueItem struct {
		path     string
		depth    int
		maxDepth int
	}

	visited := make(map[string]bool)
	seenOut := make(map[string]bool)
	queue := make([]queueItem, 0, len(roots))

	for _, r := range roots {
		if strings.TrimSpace(r.Path) == "" || r.MaxDepth <= 0 {
			continue
		}
		clean := filepath.Clean(r.Path)
		key := indexPathKey(clean)
		if visited[key] {
			continue
		}
		info, err := os.Stat(clean)
		if err != nil || !info.IsDir() {
			continue
		}
		visited[key] = true
		queue = append(queue, queueItem{path: clean, depth: 0, maxDepth: r.MaxDepth})
	}

	results := make([]DirEntry, 0, 128)
	for head := 0; head < len(queue) && len(results) < maxTotal; head++ {
		cur := queue[head]
		if cur.depth >= cur.maxDepth {
			continue
		}

		entries, err := os.ReadDir(cur.path)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if len(results) >= maxTotal {
				break
			}
			// Do not follow symlinks during recursive crawl to avoid cycles.
			if !entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
				continue
			}

			name := entry.Name()
			if shouldSkipIndexDir(name) {
				continue
			}

			fullPath := filepath.Join(cur.path, name)
			hidden := IsHidden(fullPath, name)
			if hidden && !showHidden {
				continue
			}

			key := indexPathKey(fullPath)
			if !seenOut[key] {
				seenOut[key] = true
				results = append(results, DirEntry{
					Name:   name,
					Path:   fullPath,
					Hidden: hidden,
				})
			}

			if !visited[key] && cur.depth+1 < cur.maxDepth {
				visited[key] = true
				queue = append(queue, queueItem{
					path:     fullPath,
					depth:    cur.depth + 1,
					maxDepth: cur.maxDepth,
				})
			}
		}
	}

	return results
}
