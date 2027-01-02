package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/helvinho/clearpath/internal/i18n"
)

const (
	MaxRecents    = 30
	ConfigDirEnv  = "CLEARPATH_CONFIG_DIR"
	stateFileName = "state.json"
)

// RecentEntry tracks a previously visited folder.
type RecentEntry struct {
	Path        string    `json:"path"`
	LastVisited time.Time `json:"last_visited"`
	Visits      int       `json:"visits"`
}

// State represents the persisted user preferences and history.
type State struct {
	Language   string        `json:"language"`
	ShowHidden bool          `json:"show_hidden"`
	ShowFiles  bool          `json:"show_files"`
	Favorites  []string      `json:"favorites"`
	Recents    []RecentEntry `json:"recents"`
}

// Store reads and writes Clear Path state atomically to disk.
type Store struct {
	path  string
	State State
	Now   func() time.Time
}

// DefaultConfigDir resolves the base directory for Clear Path configuration.
func DefaultConfigDir() (string, error) {
	if override := strings.TrimSpace(os.Getenv(ConfigDirEnv)); override != "" {
		return override, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		home, herr := os.UserHomeDir()
		if herr != nil {
			return "", err
		}
		return filepath.Join(home, ".config", "clearpath"), nil
	}
	return filepath.Join(base, "clearpath"), nil
}

// NewDefault creates a Store backed by the default OS config directory.
func NewDefault() (*Store, error) {
	dir, err := DefaultConfigDir()
	if err != nil {
		return nil, err
	}
	return New(dir), nil
}

// New creates a Store saving state.json inside configDir.
func New(configDir string) *Store {
	return &Store{
		path: filepath.Join(configDir, stateFileName),
		State: State{
			Language:   i18n.LangPT,
			ShowHidden: false,
			Favorites:  []string{},
			Recents:    []RecentEntry{},
		},
		Now: time.Now,
	}
}

// Path returns the full path to state.json.
func (s *Store) Path() string {
	return s.path
}

// Dir returns the directory that holds state.json (and auxiliary caches).
func (s *Store) Dir() string {
	return filepath.Dir(s.path)
}

// Purge deletes the files Clear Path created in its configuration folder, and
// the folder itself when nothing else is left in it. Anything Clear Path did
// not create stays, since CLEARPATH_CONFIG_DIR can point to any folder.
func (s *Store) Purge() error {
	dir := s.Dir()
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var errs []error
	for _, entry := range entries {
		if !entry.IsDir() && isOwnFile(entry.Name()) {
			errs = append(errs, os.Remove(filepath.Join(dir, entry.Name())))
		}
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}
	_ = os.Remove(dir) // fails, as intended, when other files remain
	return nil
}

func isOwnFile(name string) bool {
	switch name {
	case stateFileName, stateFileName + ".lock", "index-cache.json":
		return true
	}
	for _, pattern := range []string{"state-*.tmp", "index-cache-*.tmp"} {
		if ok, _ := filepath.Match(pattern, name); ok {
			return true
		}
	}
	return false
}

// Update reloads the persisted state under an exclusive file lock, applies
// mutate to that fresh copy, saves it atomically, and publishes the result to s.
// Read-modify-write cycles that go through Update are serialized across
// processes, so concurrent shell hooks (for example two terminals running
// `cd` at the same time) cannot overwrite each other's recents or favorites.
func (s *Store) Update(mutate func(*Store)) error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	lk, err := acquireLock(s.path + ".lock")
	if err != nil {
		return err
	}
	defer lk.release()

	fresh := New(dir)
	fresh.State = cloneState(s.State)
	if s.Now != nil {
		fresh.Now = s.Now
	}
	// A missing or corrupt file keeps the in-memory defaults instead of failing.
	_ = fresh.Load()
	mutate(fresh)
	if err := fresh.Save(); err != nil {
		return err
	}
	s.State = fresh.State
	return nil
}

func cloneState(st State) State {
	out := st
	out.Favorites = append([]string{}, st.Favorites...)
	out.Recents = append([]RecentEntry{}, st.Recents...)
	return out
}

// Load reads state.json from disk, initializing defaults when absent or corrupt.
func (s *Store) Load() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.ensureDefaults()
			return nil
		}
		s.ensureDefaults()
		return err
	}
	var loaded State
	if err := json.Unmarshal(data, &loaded); err != nil {
		s.ensureDefaults()
		return err
	}
	s.State = loaded
	s.ensureDefaults()
	return nil
}

func (s *Store) ensureDefaults() {
	s.State.Language = i18n.NormalizeLang(s.State.Language)
	if s.State.Favorites == nil {
		s.State.Favorites = []string{}
	}
	if s.State.Recents == nil {
		s.State.Recents = []RecentEntry{}
	}
}

// Save writes state.json atomically using a temporary file and rename.
func (s *Store) Save() error {
	s.ensureDefaults()
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.State, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, "state-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		// On Windows, Rename fails if target exists in some Go/OS combos, though Go 1.24 handles MoveFileExW.
		if runtime.GOOS == "windows" {
			_ = os.Remove(s.path)
			if err2 := os.Rename(tmpName, s.path); err2 != nil {
				return err2
			}
		} else {
			return err
		}
	}
	cleanup = false
	return nil
}

func samePath(a, b string) bool {
	ca := filepath.Clean(a)
	cb := filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(ca, cb)
	}
	return ca == cb
}

// IsFavorite reports whether path is in the user's favorites list.
func (s *Store) IsFavorite(path string) bool {
	if path == "" {
		return false
	}
	for _, fav := range s.State.Favorites {
		if samePath(fav, path) {
			return true
		}
	}
	return false
}

// ToggleFavorite adds or removes path from favorites and returns true if added.
func (s *Store) ToggleFavorite(path string) bool {
	clean := filepath.Clean(path)
	for i, fav := range s.State.Favorites {
		if samePath(fav, clean) {
			s.State.Favorites = append(s.State.Favorites[:i], s.State.Favorites[i+1:]...)
			return false
		}
	}
	s.State.Favorites = append([]string{clean}, s.State.Favorites...)
	return true
}

// RecordVisit records a folder visit, incrementing its count, moving it to the front, and capping at MaxRecents.
func (s *Store) RecordVisit(path string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	clean := filepath.Clean(path)
	now := s.Now()

	visits := 1
	filtered := make([]RecentEntry, 0, len(s.State.Recents)+1)
	for _, entry := range s.State.Recents {
		if samePath(entry.Path, clean) {
			visits = entry.Visits + 1
			continue
		}
		filtered = append(filtered, entry)
	}
	entry := RecentEntry{
		Path:        clean,
		LastVisited: now,
		Visits:      visits,
	}
	s.State.Recents = append([]RecentEntry{entry}, filtered...)
	if len(s.State.Recents) > MaxRecents {
		s.State.Recents = s.State.Recents[:MaxRecents]
	}
}

// SetLanguage updates the persisted language.
func (s *Store) SetLanguage(lang string) {
	s.State.Language = i18n.NormalizeLang(lang)
}

// SetShowFiles updates whether files are listed inside open folders.
func (s *Store) SetShowFiles(show bool) {
	s.State.ShowFiles = show
}

// SetShowHidden updates whether hidden folders are displayed.
func (s *Store) SetShowHidden(show bool) {
	s.State.ShowHidden = show
}
