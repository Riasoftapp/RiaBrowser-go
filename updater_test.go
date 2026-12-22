//go:build windows

package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		remote string
		local  string
		want   int
	}{
		{"v1.3.0", "1.2.2", 1},
		{"1.3.0", "1.3.0", 0},
		{"1.2.2", "1.3.0", -1},
		{"v2.0.0", "1.9.9", 1},
		{"1.3.0.1", "1.3.0", 1},
	}
	for _, tc := range cases {
		got, err := CompareVersions(tc.remote, tc.local)
		if err != nil {
			t.Fatalf("CompareVersions(%q, %q) err: %v", tc.remote, tc.local, err)
		}
		if got != tc.want {
			t.Fatalf("CompareVersions(%q, %q) = %d, want %d", tc.remote, tc.local, got, tc.want)
		}
	}
}

func makeTestZip(t *testing.T, files map[string]string) ([]byte, string) {
	t.Helper()
	zipPath := filepath.Join(t.TempDir(), "test.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	return raw, hex.EncodeToString(sum[:])
}

func TestFetchDownloadVerifyAndPreserve(t *testing.T) {
	zipBytes, zipHash := makeTestZip(t, map[string]string{
		"RiaBrowser.exe":  "new-binary-v1.3.0",
		"README_TR.md":    "updated-readme",
		"RiaBrowser.ini":  "should-not-overwrite",
		"RiaBrowser.vault": "should-not-overwrite-vault",
	})

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/Riasoftapp/RiaBrowser-go/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name":   "v1.3.0",
				"body":       "Auto update support",
				"html_url":   srv.URL + "/releases/v1.3.0",
				"draft":      false,
				"prerelease": false,
				"assets": []map[string]any{
					{
						"name":                 "RiaBrowser-v1.3.0-portable.zip",
						"browser_download_url": srv.URL + "/dl/RiaBrowser-v1.3.0-portable.zip",
						"digest":               "sha256:" + zipHash,
					},
				},
			})
		case "/dl/RiaBrowser-v1.3.0-portable.zip":
			_, _ = w.Write(zipBytes)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	origBase := githubAPIBase
	githubAPIBase = srv.URL
	defer func() { githubAPIBase = origBase }()

	rel, err := FetchLatestRelease("Riasoftapp/RiaBrowser-go", "1.2.2", "-portable.zip")
	if err != nil {
		t.Fatalf("FetchLatestRelease failed: %v", err)
	}
	if rel.Version != "1.3.0" || rel.Sha256 != zipHash {
		t.Fatalf("unexpected release: %+v", rel)
	}

	workDir := filepath.Join(t.TempDir(), "work")
	staging, err := DownloadAndVerifyPortableZip(rel, workDir, "RiaBrowser/1.2.2")
	if err != nil {
		t.Fatalf("DownloadAndVerifyPortableZip failed: %v", err)
	}

	// Verify bad hash is rejected
	badRel := *rel
	badRel.Sha256 = strings.Repeat("0", 64)
	if _, err := DownloadAndVerifyPortableZip(&badRel, filepath.Join(t.TempDir(), "bad"), "RiaBrowser/1.2.2"); err == nil {
		t.Fatal("expected SHA-256 mismatch error, got nil")
	}

	// Verify user ini & vault are preserved on copy
	targetDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(targetDir, "RiaBrowser.exe"), []byte("old-binary-v1.2.2"), 0o755)
	_ = os.WriteFile(filepath.Join(targetDir, "RiaBrowser.ini"), []byte("user-ini"), 0o644)
	_ = os.WriteFile(filepath.Join(targetDir, "RiaBrowser.vault"), []byte("user-vault"), 0o600)

	excludes := map[string]bool{
		"riabrowser.ini":   true,
		"riabrowser.vault": true,
	}
	if err := copyDirPreserve(staging, targetDir, excludes); err != nil {
		t.Fatalf("copyDirPreserve failed: %v", err)
	}

	gotExe, _ := os.ReadFile(filepath.Join(targetDir, "RiaBrowser.exe"))
	if string(gotExe) != "new-binary-v1.3.0" {
		t.Fatalf("exe not updated: %q", string(gotExe))
	}
	gotIni, _ := os.ReadFile(filepath.Join(targetDir, "RiaBrowser.ini"))
	if string(gotIni) != "user-ini" {
		t.Fatalf("ini overwritten: %q", string(gotIni))
	}
	gotVault, _ := os.ReadFile(filepath.Join(targetDir, "RiaBrowser.vault"))
	if string(gotVault) != "user-vault" {
		t.Fatalf("vault overwritten: %q", string(gotVault))
	}
}
