package fsnav

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultMaxIndexDirs caps recursive search indexing so it stays instant even on large disks.
	DefaultMaxIndexDirs = 4000

	indexCacheVersion = 1
	indexCacheMaxAge  = 24 * time.Hour
	maxIndexCacheRead = 16 << 20 // sanity cap when reading a cache file
)

// IndexRoot specifies a starting directory and maximum BFS depth for recursive folder search.
type IndexRoot struct {
	Path     string
	MaxDepth int
}

// skipIndexDirsAnywhere lists directory names that are always noise for folder navigation.
var skipIndexDirsAnywhere = map[string]bool{
	"node_modules":                 true,
	".git":                         true,
	".hg":                          true,
	".svn":                         true,
	"$recycle.bin":                 true,
	"system volume information":    true,
	"__pycache__":                  true,
	".cache":                       true,
	".npm":                         true,
	".cargo":                       true,
	".rustup":                      true,
	".gradle":                      true,
	".venv":                        true,
	"venv":                         true,
	"photos library.photoslibrary": true,
	"music library.musiclibrary":   true,
	"tv library.tvlibrary":         true,
}

// shouldSkipIndexDir reports whether the directory at fullPath should be left
// out of recursive indexing. Some names are only noise in a specific context:
//   - "Library" (macOS) and "AppData" (Windows) only when directly under home;
//   - "vendor" only when it looks like a Go vendored dependency tree.
//
// A project folder legitimately named "library", "vendor" or similar is still
// searchable.
func shouldSkipIndexDir(fullPath, name, home string) bool {
	lower := strings.ToLower(name)
	if skipIndexDirsAnywhere[lower] {
		return true
	}
	switch lower {
	case "library", "appdata":
		return home != "" && indexPathKey(filepath.Dir(fullPath)) == indexPathKey(home)
	case "vendor":
		if info, err := os.Stat(filepath.Join(fullPath, "modules.txt")); err == nil && !info.IsDir() {
			return true
		}
	}
	return false
}

func indexPathKey(p string) string {
	clean := filepath.Clean(p)
	if runtime.GOOS == "windows" {
		return strings.ToLower(clean)
	}
	return clean
}

// dirStamp records the modification time of a directory that was read while
// building an index. Directory mtimes change whenever entries are added,
// removed or renamed, which makes them a cheap invalidation key for the cache.
type dirStamp struct {
	Path    string `json:"path"`
	ModTime int64  `json:"mod_time"`
}

type indexCache struct {
	Version   int        `json:"version"`
	Key       string     `json:"key"`
	CreatedAt int64      `json:"created_at"`
	Dirs      []dirStamp `json:"dirs"`
	Entries   []DirEntry `json:"entries"`
}

// IndexSubdirs performs a breadth-first scan of subdirectories across roots,
// skipping noisy system/dependency directories and avoiding symlink loops.
func IndexSubdirs(roots []IndexRoot, home string, showHidden bool, maxTotal int) []DirEntry {
	entries, _ := scanSubdirs(roots, home, showHidden, maxTotal)
	return entries
}

// IndexSubdirsCached is like IndexSubdirs but keeps a persistent cache at
// cachePath. The cache is reused only while the roots, options and the
// modification time of every directory that was scanned still match, so
// folders that are added, removed or renamed invalidate it immediately.
// Cache read/write failures are silently ignored (the scan is simply redone).
func IndexSubdirsCached(cachePath string, roots []IndexRoot, home string, showHidden bool, maxTotal int) []DirEntry {
	if maxTotal <= 0 {
		maxTotal = DefaultMaxIndexDirs
	}
	key := indexCacheKey(roots, home, showHidden, maxTotal)
	if entries, ok := loadIndexCache(cachePath, key); ok {
		return entries
	}
	entries, stamps := scanSubdirs(roots, home, showHidden, maxTotal)
	saveIndexCache(cachePath, key, stamps, entries)
	return entries
}

func scanSubdirs(roots []IndexRoot, home string, showHidden bool, maxTotal int) ([]DirEntry, []dirStamp) {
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
	stamps := make([]dirStamp, 0, 64)
	for head := 0; head < len(queue) && len(results) < maxTotal; head++ {
		cur := queue[head]
		if cur.depth >= cur.maxDepth {
			continue
		}

		// Stat before ReadDir: if the directory changes in between, the recorded
		// mtime is older than reality and the next validation simply rescans.
		info, err := os.Stat(cur.path)
		if err != nil || !info.IsDir() {
			continue
		}
		entries, err := os.ReadDir(cur.path)
		if err != nil {
			continue
		}
		stamps = append(stamps, dirStamp{Path: cur.path, ModTime: info.ModTime().UnixNano()})

		for _, entry := range entries {
			if len(results) >= maxTotal {
				break
			}
			// Do not follow symlinks during recursive crawl to avoid cycles.
			if !entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
				continue
			}

			name := entry.Name()
			fullPath := filepath.Join(cur.path, name)
			if shouldSkipIndexDir(fullPath, name, home) {
				continue
			}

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

	return results, stamps
}

func indexCacheKey(roots []IndexRoot, home string, showHidden bool, maxTotal int) string {
	h := sha256.New()
	for _, r := range roots {
		h.Write([]byte(filepath.Clean(r.Path)))
		h.Write([]byte{0})
		h.Write([]byte(strconv.Itoa(r.MaxDepth)))
		h.Write([]byte{0})
	}
	h.Write([]byte(indexPathKey(home)))
	h.Write([]byte{0})
	h.Write([]byte(strconv.FormatBool(showHidden)))
	h.Write([]byte{0})
	h.Write([]byte(strconv.Itoa(maxTotal)))
	return hex.EncodeToString(h.Sum(nil))
}

func loadIndexCache(cachePath, key string) ([]DirEntry, bool) {
	if cachePath == "" {
		return nil, false
	}
	f, err := os.Open(cachePath)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxIndexCacheRead+1))
	if err != nil || len(data) > maxIndexCacheRead {
		return nil, false
	}
	var c indexCache
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, false
	}
	if c.Version != indexCacheVersion || c.Key != key || c.Entries == nil {
		return nil, false
	}
	if c.CreatedAt <= 0 || time.Since(time.Unix(0, c.CreatedAt)) > indexCacheMaxAge {
		return nil, false
	}
	for _, d := range c.Dirs {
		info, err := os.Stat(d.Path)
		if err != nil || !info.IsDir() || info.ModTime().UnixNano() != d.ModTime {
			return nil, false
		}
	}
	return c.Entries, true
}

func saveIndexCache(cachePath, key string, stamps []dirStamp, entries []DirEntry) {
	if cachePath == "" {
		return
	}
	c := indexCache{
		Version:   indexCacheVersion,
		Key:       key,
		CreatedAt: time.Now().UnixNano(),
		Dirs:      stamps,
		Entries:   entries,
	}
	data, err := json.Marshal(c)
	if err != nil {
		return
	}
	dir := filepath.Dir(cachePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, "index-cache-*.tmp")
	if err != nil {
		return
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return
	}
	if err := os.Rename(tmpName, cachePath); err != nil {
		_ = os.Remove(tmpName)
	}
}
