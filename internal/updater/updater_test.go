package updater

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.1.0", "0.1.0", 0},
		{"v0.1.1", "0.1.1", 0},
		{"0.1.1", "v0.1.2", -1},
		{"0.1.2", "v0.1.10", -1},
		{"0.2.0", "0.1.9", 1},
		{"1.0.0", "0.9.9", 1},
		{"0.2.0-rc.1", "0.2.0", -1},
		{"0.2.0", "0.2.0-rc.1", 1},
		{"0.2.0-rc.1", "0.2.0-rc.2", -1},
		{"0.2.0-rc.10", "0.2.0-rc.2", 1},
		{"0.2.0-alpha", "0.2.0-alpha.1", -1},
		{"0.2.0-alpha.1", "0.2.0-beta", -1},
		{"0.2.0-1", "0.2.0-alpha", -1},
		{"0.2.0-rc.1+build.5", "0.2.0-rc.1", 0},
		{"v0.2.0-rc.1", "0.2.0-rc.1", 0},
		{"1.0.0-alpha", "0.9.9", 1},
	}
	for _, tc := range cases {
		if got := CompareVersions(tc.a, tc.b); got != tc.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func makeTarGz(t *testing.T, name string, content []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	hdr := &tar.Header{
		Name: name,
		Mode: 0o755,
		Size: int64(len(content)),
	}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func makeZip(t *testing.T, name string, content []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestCheckOrUpdateTarGzAndChecksumMismatch(t *testing.T) {
	newBin := []byte("new-clearpath-binary-v0.2.0")
	archiveName := "clearpath_darwin_arm64.tar.gz"
	archiveBytes := makeTarGz(t, "clearpath", newBin)
	goodHash := sha256Hex(archiveBytes)

	serveChecksum := goodHash
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/helvinho/clearpath/releases/latest":
			rel := Release{
				TagName: "v0.2.0",
				Assets: []ReleaseAsset{
					{Name: archiveName, BrowserDownloadURL: srv.URL + "/dl/" + archiveName},
					{Name: "checksums.txt", BrowserDownloadURL: srv.URL + "/dl/checksums.txt"},
				},
			}
			_ = json.NewEncoder(w).Encode(rel)
		case "/dl/" + archiveName:
			_, _ = w.Write(archiveBytes)
		case "/dl/checksums.txt":
			_, _ = fmt.Fprintf(w, "%s  %s\n", serveChecksum, archiveName)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	exe := filepath.Join(dir, "clearpath")
	if err := os.WriteFile(exe, []byte("old-binary"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Already up-to-date.
	res, err := CheckOrUpdate(Options{
		CurrentVersion: "0.2.0",
		APIBase:        srv.URL,
		GOOS:           "darwin",
		GOARCH:         "arm64",
		ExecutablePath: exe,
	})
	if err != nil || res.UpdateAvailable || res.Updated {
		t.Fatalf("expected up-to-date, got res=%+v err=%v", res, err)
	}

	// Check-only detects available update without replacing binary.
	res, err = CheckOrUpdate(Options{
		CurrentVersion: "0.1.1",
		APIBase:        srv.URL,
		GOOS:           "darwin",
		GOARCH:         "arm64",
		ExecutablePath: exe,
		CheckOnly:      true,
	})
	if err != nil || !res.UpdateAvailable || res.Updated {
		t.Fatalf("expected check-only update available, got res=%+v err=%v", res, err)
	}

	// Checksum mismatch aborts safely without modifying exe.
	serveChecksum = "0000000000000000000000000000000000000000000000000000000000000000"
	_, err = CheckOrUpdate(Options{
		CurrentVersion: "0.1.1",
		APIBase:        srv.URL,
		GOOS:           "darwin",
		GOARCH:         "arm64",
		ExecutablePath: exe,
	})
	if err == nil {
		t.Fatal("expected error on checksum mismatch")
	}
	got, _ := os.ReadFile(exe)
	if string(got) != "old-binary" {
		t.Fatalf("existing binary modified after checksum mismatch: %q", string(got))
	}

	// Valid checksum replaces binary cleanly.
	serveChecksum = goodHash
	res, err = CheckOrUpdate(Options{
		CurrentVersion: "0.1.1",
		APIBase:        srv.URL,
		GOOS:           "darwin",
		GOARCH:         "arm64",
		ExecutablePath: exe,
	})
	if err != nil || !res.Updated {
		t.Fatalf("expected successful update, got res=%+v err=%v", res, err)
	}
	got, _ = os.ReadFile(exe)
	if !bytes.Equal(got, newBin) {
		t.Fatalf("unexpected updated binary content: %q", string(got))
	}
}

func TestExtractFromZip(t *testing.T) {
	want := []byte("windows-exe-bytes")
	zipBytes := makeZip(t, "clearpath.exe", want)
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "clearpath_windows_amd64.zip")
	if err := os.WriteFile(zipPath, zipBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	outPath := filepath.Join(dir, "clearpath.exe")
	if err := extractFromZip(zipPath, "clearpath.exe", outPath); err != nil {
		t.Fatalf("extractFromZip failed: %v", err)
	}
	got, err := os.ReadFile(outPath)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("got %q (err=%v), want %q", string(got), err, string(want))
	}
}

func TestLookupChecksumRejectsMalformedHash(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "checksums.txt")
	archive := "clearpath_darwin_arm64.tar.gz"

	if err := os.WriteFile(path, []byte("not-a-sha256  "+archive+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := lookupChecksum(path, archive); err == nil {
		t.Fatal("expected malformed checksum to be rejected")
	}

	good := strings.Repeat("AB", 32)
	if err := os.WriteFile(path, []byte(good+"  "+archive+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := lookupChecksum(path, archive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != strings.ToLower(good) {
		t.Fatalf("got %q, want lowercase %q", got, strings.ToLower(good))
	}
}

func TestDownloadFileEnforcesSizeLimit(t *testing.T) {
	payload := bytes.Repeat([]byte("x"), 4096)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Flush headers first so the response is streamed without Content-Length,
		// exercising the streaming limit rather than only the header check.
		w.(http.Flusher).Flush()
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "download.bin")
	if err := downloadFile(srv.Client(), srv.URL, dest, 1024); err == nil {
		t.Fatal("expected oversized download to be rejected")
	}
	if err := downloadFile(srv.Client(), srv.URL, dest, int64(len(payload))); err != nil {
		t.Fatalf("download within limit failed: %v", err)
	}
	got, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("unexpected downloaded content (err=%v, len=%d)", err, len(got))
	}
}
