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

const maxPreviewScan = 500

// DirEntry describes a selectable subdirectory.
type DirEntry struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Hidden bool   `json:"hidden"`
}

// PreviewItem describes a file or folder shown in the preview pane.
type PreviewItem struct {
	Name  string
	IsDir bool
}

// DirPreview summarizes the contents of a directory without blocking on huge folders.
type DirPreview struct {
	Path      string
	DirCount  int
	FileCount int
	Items     []PreviewItem
	Truncated bool
	Err       error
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

		isDir := entry.IsDir()
		if !isDir && entry.Type()&os.ModeSymlink != 0 {
			if info, serr := os.Stat(fullPath); serr == nil && info.IsDir() {
				isDir = true
			}
		}
		if !isDir {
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

// PreviewDir scans up to maxPreviewScan entries in dir and returns counts and sample items.
func PreviewDir(dir string, showHidden bool, maxItems int) DirPreview {
	if maxItems <= 0 {
		maxItems = 8
	}
	preview := DirPreview{Path: dir}

	f, err := os.Open(dir)
	if err != nil {
		preview.Err = err
		return preview
	}
	defer f.Close()

	entries, err := f.ReadDir(maxPreviewScan + 1)
	if err != nil && len(entries) == 0 {
		preview.Err = err
		return preview
	}
	if len(entries) > maxPreviewScan {
		preview.Truncated = true
		entries = entries[:maxPreviewScan]
	}

	var dirNames []string
	var fileNames []string
	for _, entry := range entries {
		name := entry.Name()
		fullPath := filepath.Join(dir, name)
		if !showHidden && IsHidden(fullPath, name) {
			continue
		}
		isDir := entry.IsDir()
		if !isDir && entry.Type()&os.ModeSymlink != 0 {
			if info, serr := os.Stat(fullPath); serr == nil && info.IsDir() {
				isDir = true
			}
		}
		if isDir {
			preview.DirCount++
			dirNames = append(dirNames, name)
		} else {
			preview.FileCount++
			fileNames = append(fileNames, name)
		}
	}

	sortCI := func(slice []string) {
		sort.Slice(slice, func(i, j int) bool {
			li, lj := strings.ToLower(slice[i]), strings.ToLower(slice[j])
			if li != lj {
				return li < lj
			}
			return slice[i] < slice[j]
		})
	}
	sortCI(dirNames)
	sortCI(fileNames)

	for _, name := range dirNames {
		if len(preview.Items) >= maxItems {
			break
		}
		preview.Items = append(preview.Items, PreviewItem{Name: name, IsDir: true})
	}
	for _, name := range fileNames {
		if len(preview.Items) >= maxItems {
			break
		}
		preview.Items = append(preview.Items, PreviewItem{Name: name, IsDir: false})
	}
	return preview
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
