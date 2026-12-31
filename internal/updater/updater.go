package updater

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultAPIBase is the GitHub API endpoint used only when the user explicitly runs `clearpath update`.
	DefaultAPIBase = "https://api.github.com"
	DefaultRepo    = "helvinho/clearpath"

	// Safety caps so a misbehaving server or redirect cannot fill the disk.
	maxChecksumsSize = 1 << 20   // 1 MiB is far more than checksums.txt will ever need.
	maxArchiveSize   = 64 << 20  // 64 MiB; the release archive is ~2-3 MiB.
	maxBinarySize    = 128 << 20 // 128 MiB uncompressed ceiling for the binary itself.
)

// ReleaseAsset describes a file attached to a GitHub Release.
type ReleaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// Release describes the subset of GitHub Release metadata needed for self-updating.
type Release struct {
	TagName string         `json:"tag_name"`
	Assets  []ReleaseAsset `json:"assets"`
}

// Options configures an update check or installation.
type Options struct {
	CurrentVersion string
	Repo           string
	APIBase        string
	GOOS           string
	GOARCH         string
	ExecutablePath string
	CheckOnly      bool
	Client         *http.Client
}

// Result reports the outcome of CheckOrUpdate.
type Result struct {
	CurrentVersion  string
	LatestVersion   string
	UpdateAvailable bool
	Updated         bool
	ExecutablePath  string
	ArchiveName     string
}

func (o *Options) fillDefaults() error {
	if o.Repo == "" {
		o.Repo = DefaultRepo
	}
	if o.APIBase == "" {
		o.APIBase = DefaultAPIBase
	}
	if o.GOOS == "" {
		o.GOOS = runtime.GOOS
	}
	if o.GOARCH == "" {
		o.GOARCH = runtime.GOARCH
	}
	if o.Client == nil {
		o.Client = &http.Client{Timeout: 30 * time.Second}
	}
	if o.ExecutablePath == "" {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		if resolved, rerr := filepath.EvalSymlinks(exe); rerr == nil {
			exe = resolved
		}
		o.ExecutablePath = exe
	}
	return nil
}

// ExpectedAssetName returns the release archive filename for osName/arch.
func ExpectedAssetName(osName, arch string) string {
	ext := ".tar.gz"
	if osName == "windows" {
		ext = ".zip"
	}
	return fmt.Sprintf("clearpath_%s_%s%s", osName, arch, ext)
}

func expectedBinaryName(osName string) string {
	if osName == "windows" {
		return "clearpath.exe"
	}
	return "clearpath"
}

type semver struct {
	nums [3]int
	pre  []string
}

// CompareVersions compares two semver strings (e.g. "0.1.1" vs "v0.2.0").
// Returns -1 if a < b, 0 if a == b, 1 if a > b.
// Pre-release identifiers sort before the corresponding stable release
// (0.2.0-rc.1 < 0.2.0), following SemVer 2.0 precedence rules.
func CompareVersions(a, b string) int {
	pa := parseVersion(a)
	pb := parseVersion(b)
	for i := 0; i < 3; i++ {
		if pa.nums[i] < pb.nums[i] {
			return -1
		}
		if pa.nums[i] > pb.nums[i] {
			return 1
		}
	}
	switch {
	case len(pa.pre) == 0 && len(pb.pre) == 0:
		return 0
	case len(pa.pre) == 0:
		return 1
	case len(pb.pre) == 0:
		return -1
	}
	return comparePrerelease(pa.pre, pb.pre)
}

func parseVersion(v string) semver {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	// Build metadata (+...) never affects precedence.
	if idx := strings.IndexByte(v, '+'); idx >= 0 {
		v = v[:idx]
	}
	var pre []string
	if idx := strings.IndexByte(v, '-'); idx >= 0 {
		if raw := v[idx+1:]; raw != "" {
			pre = strings.Split(raw, ".")
		}
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	var out semver
	for i := 0; i < 3 && i < len(parts); i++ {
		n, err := strconv.Atoi(parts[i])
		if err == nil && n >= 0 {
			out.nums[i] = n
		}
	}
	out.pre = pre
	return out
}

func comparePrerelease(a, b []string) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		if c := comparePrereleaseIdent(a[i], b[i]); c != 0 {
			return c
		}
	}
	switch {
	case len(a) < len(b):
		return -1
	case len(a) > len(b):
		return 1
	default:
		return 0
	}
}

func comparePrereleaseIdent(a, b string) int {
	an, bn := isNumericIdent(a), isNumericIdent(b)
	switch {
	case an && bn:
		// Compare as arbitrarily large non-negative integers.
		at := strings.TrimLeft(a, "0")
		bt := strings.TrimLeft(b, "0")
		if len(at) != len(bt) {
			if len(at) < len(bt) {
				return -1
			}
			return 1
		}
		return strings.Compare(at, bt)
	case an:
		// Numeric identifiers always have lower precedence than alphanumeric ones.
		return -1
	case bn:
		return 1
	default:
		return strings.Compare(a, b)
	}
}

func isNumericIdent(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// CleanupOldBinary removes a leftover .old executable created during a previous Windows self-update.
func CleanupOldBinary(exePath string) {
	if exePath == "" {
		return
	}
	oldPath := exePath + ".old"
	if _, err := os.Stat(oldPath); err == nil {
		_ = os.Remove(oldPath)
	}
}

// CheckOrUpdate queries the latest GitHub Release and, unless CheckOnly is true,
// downloads, verifies SHA-256 via checksums.txt, extracts, and atomically replaces the binary.
func CheckOrUpdate(opts Options) (Result, error) {
	if err := opts.fillDefaults(); err != nil {
		return Result{}, err
	}

	CleanupOldBinary(opts.ExecutablePath)

	rel, err := fetchLatestRelease(opts.Client, opts.APIBase, opts.Repo)
	if err != nil {
		return Result{}, err
	}

	res := Result{
		CurrentVersion: opts.CurrentVersion,
		LatestVersion:  strings.TrimPrefix(rel.TagName, "v"),
		ExecutablePath: opts.ExecutablePath,
	}

	if CompareVersions(opts.CurrentVersion, rel.TagName) >= 0 {
		return res, nil
	}
	res.UpdateAvailable = true
	if opts.CheckOnly {
		return res, nil
	}

	archiveName := ExpectedAssetName(opts.GOOS, opts.GOARCH)
	res.ArchiveName = archiveName

	var archiveURL, checksumsURL string
	for _, a := range rel.Assets {
		switch a.Name {
		case archiveName:
			archiveURL = a.BrowserDownloadURL
		case "checksums.txt":
			checksumsURL = a.BrowserDownloadURL
		}
	}
	if archiveURL == "" {
		return res, fmt.Errorf("release %s does not include %s", rel.TagName, archiveName)
	}
	if checksumsURL == "" {
		return res, fmt.Errorf("release %s is missing checksums.txt (aborting for safety)", rel.TagName)
	}

	tmpDir, err := os.MkdirTemp("", "clearpath-update-*")
	if err != nil {
		return res, err
	}
	defer os.RemoveAll(tmpDir)

	checksumsPath := filepath.Join(tmpDir, "checksums.txt")
	if err := downloadFile(opts.Client, checksumsURL, checksumsPath, maxChecksumsSize); err != nil {
		return res, fmt.Errorf("failed to download checksums.txt: %w", err)
	}
	expectedHash, err := lookupChecksum(checksumsPath, archiveName)
	if err != nil {
		return res, err
	}

	archivePath := filepath.Join(tmpDir, archiveName)
	if err := downloadFile(opts.Client, archiveURL, archivePath, maxArchiveSize); err != nil {
		return res, fmt.Errorf("failed to download %s: %w", archiveName, err)
	}

	actualHash, err := fileSHA256(archivePath)
	if err != nil {
		return res, err
	}
	if !strings.EqualFold(actualHash, expectedHash) {
		return res, fmt.Errorf("checksum mismatch for %s: got %s, want %s", archiveName, actualHash, expectedHash)
	}

	binName := expectedBinaryName(opts.GOOS)
	newBinPath := filepath.Join(tmpDir, binName)
	if opts.GOOS == "windows" {
		err = extractFromZip(archivePath, binName, newBinPath)
	} else {
		err = extractFromTarGz(archivePath, binName, newBinPath)
	}
	if err != nil {
		return res, err
	}

	if err := replaceBinary(opts.ExecutablePath, newBinPath, opts.GOOS); err != nil {
		return res, err
	}

	res.Updated = true
	return res, nil
}

func fetchLatestRelease(client *http.Client, apiBase, repo string) (Release, error) {
	url := fmt.Sprintf("%s/repos/%s/releases/latest", strings.TrimRight(apiBase, "/"), repo)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return Release{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "clearpath-updater")

	resp, err := client.Do(req)
	if err != nil {
		return Release{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("GitHub API returned HTTP %d", resp.StatusCode)
	}

	var rel Release
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return Release{}, err
	}
	if strings.TrimSpace(rel.TagName) == "" {
		return Release{}, errors.New("latest release has no tag_name")
	}
	return rel, nil
}

func downloadFile(client *http.Client, url, dest string, maxBytes int64) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "clearpath-updater")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if maxBytes > 0 && resp.ContentLength > maxBytes {
		return fmt.Errorf("download from %s is too large (%d bytes, limit %d)", url, resp.ContentLength, maxBytes)
	}

	f, err := os.Create(dest)
	if err != nil {
		return err
	}

	// Read at most maxBytes+1 so we can detect (and reject) oversized bodies
	// even when the server does not send a Content-Length header.
	var written int64
	if maxBytes > 0 {
		written, err = io.Copy(f, io.LimitReader(resp.Body, maxBytes+1))
	} else {
		written, err = io.Copy(f, resp.Body)
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if maxBytes > 0 && written > maxBytes {
		return fmt.Errorf("download from %s exceeds the safety limit of %d bytes", url, maxBytes)
	}
	return nil
}

func lookupChecksum(checksumsPath, targetName string) (string, error) {
	f, err := os.Open(checksumsPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}
		name := strings.TrimPrefix(fields[1], "*")
		if name == targetName || filepath.Base(name) == targetName {
			sum := strings.ToLower(fields[0])
			if !isSHA256Hex(sum) {
				return "", fmt.Errorf("invalid SHA-256 checksum for %s in checksums.txt", targetName)
			}
			return sum, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("checksum not found for %s in checksums.txt", targetName)
}

func isSHA256Hex(s string) bool {
	if len(s) != sha256.Size*2 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func extractFromTarGz(archivePath, targetName, destPath string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if filepath.Base(hdr.Name) == targetName && hdr.Typeflag == tar.TypeReg {
			out, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
			if err != nil {
				return err
			}
			n, err := io.Copy(out, io.LimitReader(tr, maxBinarySize+1))
			if err != nil {
				_ = out.Close()
				return err
			}
			if n > maxBinarySize {
				_ = out.Close()
				return fmt.Errorf("%s inside %s exceeds the maximum binary size", targetName, filepath.Base(archivePath))
			}
			return out.Close()
		}
	}
	return fmt.Errorf("%s not found inside %s", targetName, filepath.Base(archivePath))
}

func extractFromZip(archivePath, targetName, destPath string) error {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer zr.Close()

	for _, entry := range zr.File {
		if filepath.Base(entry.Name) == targetName && !entry.FileInfo().IsDir() {
			if entry.UncompressedSize64 > uint64(maxBinarySize) {
				return fmt.Errorf("%s inside %s exceeds the maximum binary size", targetName, filepath.Base(archivePath))
			}
			rc, err := entry.Open()
			if err != nil {
				return err
			}
			out, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
			if err != nil {
				_ = rc.Close()
				return err
			}
			n, err := io.Copy(out, io.LimitReader(rc, maxBinarySize+1))
			if err != nil {
				_ = rc.Close()
				_ = out.Close()
				return err
			}
			if n > maxBinarySize {
				_ = rc.Close()
				_ = out.Close()
				return fmt.Errorf("%s inside %s exceeds the maximum binary size", targetName, filepath.Base(archivePath))
			}
			_ = rc.Close()
			return out.Close()
		}
	}
	return fmt.Errorf("%s not found inside %s", targetName, filepath.Base(archivePath))
}

func replaceBinary(targetPath, newBinPath, osName string) error {
	dir := filepath.Dir(targetPath)
	staged, err := os.CreateTemp(dir, ".clearpath-update-*")
	if err != nil {
		return err
	}
	stagedPath := staged.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(stagedPath)
		}
	}()

	src, err := os.Open(newBinPath)
	if err != nil {
		_ = staged.Close()
		return err
	}
	if _, err := io.Copy(staged, src); err != nil {
		_ = src.Close()
		_ = staged.Close()
		return err
	}
	_ = src.Close()
	if err := staged.Close(); err != nil {
		return err
	}
	if err := os.Chmod(stagedPath, 0o755); err != nil {
		return err
	}

	if osName == "windows" {
		oldPath := targetPath + ".old"
		_ = os.Remove(oldPath)
		if err := os.Rename(targetPath, oldPath); err != nil {
			return err
		}
		if err := os.Rename(stagedPath, targetPath); err != nil {
			// Roll back original binary if moving the new one fails.
			_ = os.Rename(oldPath, targetPath)
			return err
		}
		cleanup = false
		return nil
	}

	if err := os.Rename(stagedPath, targetPath); err != nil {
		return err
	}
	cleanup = false
	return nil
}
