package fsnav

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/helvinho/clearpath/internal/i18n"
)

// maxSubdirProbe caps how many entries MayHaveSubdirs reads from one folder.
const maxSubdirProbe = 500

// DirEntry describes a selectable subdirectory.
type DirEntry struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Hidden bool   `json:"hidden"`
}

// Shortcut represents a beginner-friendly system folder shortcut.
type Shortcut struct {
	Name string
	Path string
}

// ListDrives returns available logical drives on Windows, or nil on Unix.
func ListDrives() []string {
	return listDrivesPlatform()
}

// IsHidden reports whether an entry at fullPath with base name should be treated as hidden.
func IsHidden(fullPath, name string) bool {
	return isHiddenPlatform(fullPath, name)
}

// IsDriveRoot reports whether dir is a filesystem root (e.g. "/" on Unix or "C:\" on Windows).
func IsDriveRoot(dir string) bool {
	clean := filepath.Clean(dir)
	parent := filepath.Dir(clean)
	return parent == clean
}

// ParentDir returns the parent directory of dir and whether one exists.
func ParentDir(dir string) (string, bool) {
	clean := filepath.Clean(dir)
	parent := filepath.Dir(clean)
	if parent == clean {
		return clean, false
	}
	return parent, true
}

// ListDirs lists subdirectories inside dir (including symlinks that point to directories).
func ListDirs(dir string, showHidden bool) ([]DirEntry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	dirs := make([]DirEntry, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		fullPath := filepath.Join(dir, name)

		if !isDirEntry(entry, fullPath) {
			continue
		}

		hidden := IsHidden(fullPath, name)
		if hidden && !showHidden {
			continue
		}
		dirs = append(dirs, DirEntry{
			Name:   name,
			Path:   fullPath,
			Hidden: hidden,
		})
	}

	sort.Slice(dirs, func(i, j int) bool {
		li := strings.ToLower(dirs[i].Name)
		lj := strings.ToLower(dirs[j].Name)
		if li != lj {
			return li < lj
		}
		return dirs[i].Name < dirs[j].Name
	})
	return dirs, nil
}

// isDirEntry reports whether entry is a folder or a symlink pointing to one.
func isDirEntry(entry os.DirEntry, fullPath string) bool {
	if entry.IsDir() {
		return true
	}
	if entry.Type()&os.ModeSymlink == 0 {
		return false
	}
	info, err := os.Stat(fullPath)
	return err == nil && info.IsDir()
}

// ListFiles returns up to limit file names inside dir, sorted, plus the total
// number of files found.
func ListFiles(dir string, showHidden bool, limit int) (names []string, total int, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, 0, err
	}
	for _, entry := range entries {
		name := entry.Name()
		fullPath := filepath.Join(dir, name)
		if isDirEntry(entry, fullPath) || (!showHidden && IsHidden(fullPath, name)) {
			continue
		}
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		li, lj := strings.ToLower(names[i]), strings.ToLower(names[j])
		if li != lj {
			return li < lj
		}
		return names[i] < names[j]
	})
	total = len(names)
	if total > limit {
		names = names[:limit]
	}
	return names, total, nil
}

// protectedHomeDirs are folders macOS guards with a permission prompt.
var protectedHomeDirs = map[string]bool{
	"desktop": true, "documents": true, "downloads": true, "library": true,
	"movies": true, "music": true, "pictures": true,
}

// MayHaveSubdirs reports whether dir looks expandable. It answers true without
// touching the folder when reading it could be slow or trigger a permission
// prompt the user did not ask for.
func MayHaveSubdirs(dir, home string, showHidden bool) bool {
	if runtime.GOOS == "darwin" {
		parent := filepath.Dir(filepath.Clean(dir))
		if parent == "/Volumes" {
			return true
		}
		if home != "" && parent == filepath.Clean(home) && protectedHomeDirs[strings.ToLower(filepath.Base(dir))] {
			return true
		}
	}
	f, err := os.Open(dir)
	if err != nil {
		return false
	}
	defer f.Close()

	entries, _ := f.ReadDir(maxSubdirProbe)
	for _, entry := range entries {
		fullPath := filepath.Join(dir, entry.Name())
		if isDirEntry(entry, fullPath) && (showHidden || !IsHidden(fullPath, entry.Name())) {
			return true
		}
	}
	return len(entries) == maxSubdirProbe
}

// DisplayPath returns dir with the home folder shortened to "~".
func DisplayPath(dir, home string) string {
	clean := filepath.Clean(dir)
	if home == "" {
		return clean
	}
	cleanHome := filepath.Clean(home)
	cmpDir, cmpHome := clean, cleanHome
	if runtime.GOOS == "windows" {
		cmpDir, cmpHome = strings.ToLower(clean), strings.ToLower(cleanHome)
	}
	if cmpDir == cmpHome {
		return "~"
	}
	if strings.HasPrefix(cmpDir, cmpHome+string(filepath.Separator)) {
		return "~" + clean[len(cleanHome):]
	}
	return clean
}

// SystemShortcuts returns existing beginner-friendly shortcuts for the current user.
func SystemShortcuts(lang string) []Shortcut {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return nil
	}
	return SystemShortcutsForHome(home, lang)
}

// SystemShortcutsForHome returns existing shortcuts relative to home (exported for testing).
func SystemShortcutsForHome(home, lang string) []Shortcut {
	msg := i18n.Get(lang)
	seen := make(map[string]bool)
	var out []Shortcut

	addIfDir := func(label string, candidates ...string) {
		for _, cand := range candidates {
			if cand == "" {
				continue
			}
			clean := filepath.Clean(cand)
			key := clean
			if runtime.GOOS == "windows" {
				key = strings.ToLower(clean)
			}
			if seen[key] {
				return
			}
			info, err := os.Stat(clean)
			if err != nil || !info.IsDir() {
				continue
			}
			seen[key] = true
			out = append(out, Shortcut{Name: label, Path: clean})
			return
		}
	}

	addIfDir(msg.ShortcutHome, home)

	oneDrive := os.Getenv("OneDrive")
	addIfDir(msg.ShortcutDesktop,
		filepath.Join(home, "Desktop"),
		filepath.Join(home, "Área de Trabalho"),
		joinIfSet(oneDrive, "Desktop"),
		joinIfSet(oneDrive, "Área de Trabalho"),
		filepath.Join(home, "OneDrive", "Desktop"),
	)
	addIfDir(msg.ShortcutDownloads,
		filepath.Join(home, "Downloads"),
	)
	addIfDir(msg.ShortcutDocuments,
		filepath.Join(home, "Documents"),
		filepath.Join(home, "Documentos"),
		joinIfSet(oneDrive, "Documents"),
		joinIfSet(oneDrive, "Documentos"),
		filepath.Join(home, "OneDrive", "Documents"),
	)
	addIfDir(msg.ShortcutProjects,
		filepath.Join(home, "Projects"),
		filepath.Join(home, "Projetos"),
		filepath.Join(home, "projects"),
		filepath.Join(home, "projetos"),
		filepath.Join(home, "dev"),
		filepath.Join(home, "Dev"),
		filepath.Join(home, "Code"),
		filepath.Join(home, "code"),
		filepath.Join(home, "Workspace"),
		filepath.Join(home, "workspace"),
	)
	addIfDir(msg.ShortcutPictures,
		filepath.Join(home, "Pictures"),
		filepath.Join(home, "Imagens"),
		joinIfSet(oneDrive, "Pictures"),
	)
	addIfDir(msg.ShortcutMusic,
		filepath.Join(home, "Music"),
		filepath.Join(home, "Músicas"),
	)
	addIfDir(msg.ShortcutVideos,
		filepath.Join(home, "Videos"),
		filepath.Join(home, "Movies"),
		filepath.Join(home, "Vídeos"),
	)

	return out
}

func joinIfSet(base, rel string) string {
	if strings.TrimSpace(base) == "" {
		return ""
	}
	return filepath.Join(base, rel)
}

// BaseName returns a human-friendly display name for dir (never empty, even at root).
func BaseName(dir string) string {
	clean := filepath.Clean(dir)
	if IsDriveRoot(clean) {
		return clean
	}
	base := filepath.Base(clean)
	if base == "" || base == "." {
		return clean
	}
	return base
}

// FormatBreadcrumb formats dir with ` › ` separators, shortening home to `~` and left-truncating if wider than maxWidth.
func FormatBreadcrumb(dir, home string, maxWidth int) string {
	clean := filepath.Clean(dir)
	display := clean
	if home != "" {
		cleanHome := filepath.Clean(home)
		cmpClean := clean
		cmpHome := cleanHome
		if runtime.GOOS == "windows" {
			cmpClean = strings.ToLower(clean)
			cmpHome = strings.ToLower(cleanHome)
		}
		if cmpClean == cmpHome {
			display = "~"
		} else if strings.HasPrefix(cmpClean, cmpHome+string(filepath.Separator)) {
			rel := clean[len(cleanHome)+1:]
			display = "~" + string(filepath.Separator) + rel
		}
	}

	var parts []string
	if strings.HasPrefix(display, "~") {
		parts = append(parts, "~")
		rest := strings.TrimPrefix(display, "~")
		rest = strings.TrimPrefix(rest, string(filepath.Separator))
		if rest != "" {
			parts = append(parts, strings.Split(rest, string(filepath.Separator))...)
		}
	} else {
		vol := filepath.VolumeName(display)
		if vol != "" {
			parts = append(parts, vol)
			rest := strings.TrimPrefix(display, vol)
			rest = strings.TrimLeft(rest, `\/`)
			if rest != "" {
				parts = append(parts, strings.Split(rest, string(filepath.Separator))...)
			}
		} else if strings.HasPrefix(display, "/") {
			rest := strings.TrimLeft(display, "/")
			if rest == "" {
				parts = []string{"/"}
			} else {
				parts = append([]string{"/"}, strings.Split(rest, "/")...)
			}
		} else {
			parts = strings.Split(display, string(filepath.Separator))
		}
	}

	const sep = " › "
	joined := strings.Join(parts, sep)
	if maxWidth <= 0 || utf8.RuneCountInString(joined) <= maxWidth {
		return joined
	}

	// Left-truncate by whole segments when possible.
	for i := 1; i < len(parts); i++ {
		candidate := "…" + sep + strings.Join(parts[i:], sep)
		if utf8.RuneCountInString(candidate) <= maxWidth {
			return candidate
		}
	}

	// Final fallback: trim leading runes of the single remaining segment.
	last := parts[len(parts)-1]
	runes := []rune(last)
	if maxWidth <= 1 {
		return "…"
	}
	keep := maxWidth - 1
	if keep < len(runes) {
		return "…" + string(runes[len(runes)-keep:])
	}
	return "…" + last
}
