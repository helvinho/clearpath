package shell

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Profile describes a shell profile managed by Clear Path.
type Profile struct {
	Shell     string
	Path      string
	Exists    bool
	Installed bool
}

// Options configures shell setup, uninstall, and status checks.
type Options struct {
	Shell      string // optional explicit shell: zsh, bash, powershell, cmd
	BinaryPath string
	HomeDir    string
	OS         string
	LocalApp   string // optional override for %LOCALAPPDATA% (tests)
}

// SetupResult summarizes files updated by Setup.
type SetupResult struct {
	Updated     []Profile
	CmdInitPath string
}

// NormalizeShell canonicalizes user-provided shell names.
func NormalizeShell(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	switch s {
	case "zsh":
		return "zsh"
	case "bash", "sh":
		return "bash"
	case "ps", "pwsh", "powershell", "posh":
		return "powershell"
	case "cmd", "dos", "bat":
		return "cmd"
	default:
		return s
	}
}

// IsValidShell reports whether name is a supported shell.
func IsValidShell(name string) bool {
	switch NormalizeShell(name) {
	case "zsh", "bash", "powershell", "cmd":
		return true
	default:
		return false
	}
}

func (o *Options) fillDefaults() error {
	if o.OS == "" {
		o.OS = runtime.GOOS
	}
	if o.HomeDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		o.HomeDir = home
	}
	if o.BinaryPath == "" {
		exe, err := os.Executable()
		if err == nil {
			o.BinaryPath = exe
		}
	}
	if o.LocalApp == "" {
		if la := os.Getenv("LOCALAPPDATA"); la != "" {
			o.LocalApp = la
		} else {
			o.LocalApp = filepath.Join(o.HomeDir, "AppData", "Local")
		}
	}
	return nil
}

// DetectProfiles returns target shell profile paths for the current OS (or explicit opts.Shell).
func DetectProfiles(opts Options) ([]Profile, error) {
	if err := opts.fillDefaults(); err != nil {
		return nil, err
	}

	var candidates []struct {
		shell string
		path  string
	}

	explicit := NormalizeShell(opts.Shell)
	if explicit != "" {
		switch explicit {
		case "zsh":
			candidates = append(candidates, struct{ shell, path string }{"zsh", filepath.Join(opts.HomeDir, ".zshrc")})
		case "bash":
			candidates = append(candidates, struct{ shell, path string }{"bash", filepath.Join(opts.HomeDir, ".bashrc")})
			if opts.OS == "darwin" {
				bp := filepath.Join(opts.HomeDir, ".bash_profile")
				if fileExists(bp) {
					candidates = append(candidates, struct{ shell, path string }{"bash", bp})
				}
			}
		case "powershell":
			candidates = append(candidates, psProfileCandidates(opts.HomeDir)...)
		case "cmd":
			candidates = append(candidates, struct{ shell, path string }{
				"cmd",
				filepath.Join(opts.LocalApp, "clearpath", "init.cmd"),
			})
		default:
			return nil, fmt.Errorf("unsupported shell: %s", opts.Shell)
		}
	} else {
		switch opts.OS {
		case "windows":
			candidates = append(candidates, psProfileCandidates(opts.HomeDir)...)
			candidates = append(candidates, struct{ shell, path string }{
				"cmd",
				filepath.Join(opts.LocalApp, "clearpath", "init.cmd"),
			})
		case "darwin":
			candidates = append(candidates, struct{ shell, path string }{"zsh", filepath.Join(opts.HomeDir, ".zshrc")})
			bashrc := filepath.Join(opts.HomeDir, ".bashrc")
			bashProf := filepath.Join(opts.HomeDir, ".bash_profile")
			if fileExists(bashrc) {
				candidates = append(candidates, struct{ shell, path string }{"bash", bashrc})
			}
			if fileExists(bashProf) {
				candidates = append(candidates, struct{ shell, path string }{"bash", bashProf})
			}
		default:
			candidates = append(candidates, struct{ shell, path string }{"bash", filepath.Join(opts.HomeDir, ".bashrc")})
			zshrc := filepath.Join(opts.HomeDir, ".zshrc")
			if fileExists(zshrc) {
				candidates = append(candidates, struct{ shell, path string }{"zsh", zshrc})
			}
		}
	}

	profiles := make([]Profile, 0, len(candidates))
	for _, c := range candidates {
		p := Profile{Shell: c.shell, Path: c.path}
		data, err := os.ReadFile(c.path)
		if err == nil {
			p.Exists = true
			if c.shell == "cmd" {
				p.Installed = strings.Contains(string(data), "doskey cd=")
			} else {
				p.Installed = strings.Contains(string(data), MarkerStart) && strings.Contains(string(data), MarkerEnd)
			}
		}
		profiles = append(profiles, p)
	}
	return profiles, nil
}

func psProfileCandidates(home string) []struct{ shell, path string } {
	docs := filepath.Join(home, "Documents")
	if !dirExists(docs) {
		oneDrive := os.Getenv("OneDrive")
		if oneDrive != "" && dirExists(filepath.Join(oneDrive, "Documents")) {
			docs = filepath.Join(oneDrive, "Documents")
		} else if dirExists(filepath.Join(home, "OneDrive", "Documents")) {
			docs = filepath.Join(home, "OneDrive", "Documents")
		} else if dirExists(filepath.Join(home, "Documentos")) {
			docs = filepath.Join(home, "Documentos")
		}
	}
	return []struct{ shell, path string }{
		{"powershell", filepath.Join(docs, "WindowsPowerShell", "Microsoft.PowerShell_profile.ps1")},
		{"powershell", filepath.Join(docs, "PowerShell", "Microsoft.PowerShell_profile.ps1")},
	}
}

// Setup installs or updates the Clear Path cd hook in detected (or selected) shell profiles.
func Setup(opts Options) (SetupResult, error) {
	if err := opts.fillDefaults(); err != nil {
		return SetupResult{}, err
	}
	profiles, err := DetectProfiles(opts)
	if err != nil {
		return SetupResult{}, err
	}

	var result SetupResult
	for _, p := range profiles {
		if p.Shell == "cmd" {
			dir := filepath.Dir(p.Path)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return result, err
			}
			cdCmdPath := filepath.Join(dir, "cd.cmd")
			cdContent := renderCmdWrapper(opts.BinaryPath)
			if err := os.WriteFile(cdCmdPath, []byte(cdContent), 0o755); err != nil {
				return result, err
			}
			initContent := renderCmdInit(cdCmdPath)
			if err := os.WriteFile(p.Path, []byte(initContent), 0o755); err != nil {
				return result, err
			}
			p.Exists = true
			p.Installed = true
			result.CmdInitPath = p.Path
			result.Updated = append(result.Updated, p)
			continue
		}

		block, err := RenderScript(p.Shell, opts.BinaryPath)
		if err != nil {
			return result, err
		}
		if err := upsertBlock(p.Path, block); err != nil {
			return result, err
		}
		p.Exists = true
		p.Installed = true
		result.Updated = append(result.Updated, p)
	}
	return result, nil
}

// Uninstall removes Clear Path's marked block (or CMD helper scripts) from profiles.
func Uninstall(opts Options) ([]Profile, error) {
	if err := opts.fillDefaults(); err != nil {
		return nil, err
	}
	profiles, err := DetectProfiles(opts)
	if err != nil {
		return nil, err
	}

	var removed []Profile
	for _, p := range profiles {
		if !p.Exists {
			continue
		}
		if p.Shell == "cmd" {
			_ = os.Remove(p.Path)
			_ = os.Remove(filepath.Join(filepath.Dir(p.Path), "cd.cmd"))
			removed = append(removed, p)
			continue
		}
		changed, err := removeBlock(p.Path)
		if err != nil {
			return removed, err
		}
		if changed {
			removed = append(removed, p)
		}
	}
	return removed, nil
}

// upsertBlock inserts or replaces the MarkerStart..MarkerEnd block idempotently.
func upsertBlock(path, block string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	existingBytes, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	existing := string(existingBytes)

	return writeProfile(path, existing, replaceOrAppendBlock(existing, block))
}

func replaceOrAppendBlock(content, block string) string {
	startIdx := strings.Index(content, MarkerStart)
	endIdx := strings.Index(content, MarkerEnd)
	if startIdx >= 0 && endIdx > startIdx {
		afterEnd := endIdx + len(MarkerEnd)
		prefix := content[:startIdx]
		suffix := content[afterEnd:]
		return prefix + block + suffix
	}

	if strings.TrimSpace(content) == "" {
		return block + "\n"
	}
	sep := "\n\n"
	if strings.HasSuffix(content, "\n\n") {
		sep = ""
	} else if strings.HasSuffix(content, "\n") {
		sep = "\n"
	}
	return content + sep + block + "\n"
}

func removeBlock(path string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	content := string(data)
	startIdx := strings.Index(content, MarkerStart)
	endIdx := strings.Index(content, MarkerEnd)
	if startIdx < 0 || endIdx <= startIdx {
		return false, nil
	}

	afterEnd := endIdx + len(MarkerEnd)
	prefix := strings.TrimRight(content[:startIdx], "\n")
	suffix := strings.TrimLeft(content[afterEnd:], "\n")

	var updated string
	switch {
	case prefix == "" && suffix == "":
		updated = ""
	case prefix == "":
		updated = suffix
	case suffix == "":
		updated = prefix + "\n"
	default:
		updated = prefix + "\n\n" + suffix
	}
	if err := writeProfile(path, content, updated); err != nil {
		return false, err
	}
	return true, nil
}

// writeProfile rewrites a shell profile in place, which keeps its permissions
// and any symlink pointing to it. A copy of the previous content sits next to
// the profile during the write and is deleted once the write succeeds, so an
// interrupted write never loses the user's configuration.
func writeProfile(path, previous, next string) error {
	if next == previous && fileExists(path) {
		return nil
	}
	if previous == "" {
		return os.WriteFile(path, []byte(next), 0o644)
	}
	backup, err := backupProfile(path, previous)
	if err != nil {
		return err
	}
	if err := writeAndSync(path, next); err != nil {
		return fmt.Errorf("%w (backup: %s)", err, backup)
	}
	_ = os.Remove(backup)
	return nil
}

// backupProfile saves content in a file only the user can read, because shell
// profiles may hold secrets.
func backupProfile(path, content string) (string, error) {
	pattern := filepath.Base(path) + ".clearpath-backup-*"
	f, err := os.CreateTemp(filepath.Dir(path), pattern)
	if err != nil {
		// The profile may be writable inside a read-only folder.
		if f, err = os.CreateTemp("", pattern); err != nil {
			return "", err
		}
	}
	_, err = f.WriteString(content)
	err = errors.Join(err, f.Sync(), f.Close())
	if err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

func writeAndSync(path, content string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(content)
	return errors.Join(err, f.Sync(), f.Close())
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
