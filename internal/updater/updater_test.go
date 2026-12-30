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
