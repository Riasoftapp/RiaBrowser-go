//go:build windows

package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	RiaBrowserRepo        = "Riasoftapp/RiaBrowser-go"
	RiaBrowserReleasesURL = "https://github.com/Riasoftapp/RiaBrowser-go/releases/latest"
)

var githubAPIBase = "https://api.github.com"

var (
	modKernel32Update        = syscall.NewLazyDLL("kernel32.dll")
	procOpenProcessUpdate    = modKernel32Update.NewProc("OpenProcess")
	procWaitSingleObjUpdate  = modKernel32Update.NewProc("WaitForSingleObject")
	procCloseHandleUpdate    = modKernel32Update.NewProc("CloseHandle")
)

// ReleaseInfo holds metadata for the latest published GitHub release.
type ReleaseInfo struct {
	TagName     string `json:"tagName"`
	Version     string `json:"version"`
	Body        string `json:"body"`
	HTMLURL     string `json:"htmlUrl"`
	AssetName   string `json:"assetName"`
	DownloadURL string `json:"downloadUrl"`
	Sha256      string `json:"sha256"`
}

// UpdateCheckResult is sent to the UI when an update check completes.
type UpdateCheckResult struct {
	Available      bool   `json:"available"`
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	ReleaseNotes   string `json:"releaseNotes"`
	HTMLURL        string `json:"htmlUrl"`
	AssetName      string `json:"assetName"`
	DownloadURL    string `json:"downloadUrl"`
	Sha256         string `json:"sha256"`
	Writable       bool   `json:"writable"`
	Error          string `json:"error,omitempty"`
}

type githubReleaseResponse struct {
	TagName    string                `json:"tag_name"`
	Body       string                `json:"body"`
	HTMLURL    string                `json:"html_url"`
	Draft      bool                  `json:"draft"`
	Prerelease bool                  `json:"prerelease"`
	Assets     []githubAssetResponse `json:"assets"`
}

type githubAssetResponse struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Digest             string `json:"digest"`
}

func parseVersionParts(v string) ([]int, error) {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	if idx := strings.IndexAny(v, "-+"); idx >= 0 {
		v = v[:idx]
	}
	if v == "" {
		return nil, errors.New("empty version")
	}
	rawParts := strings.Split(v, ".")
	parts := make([]int, len(rawParts))
	for i, p := range rawParts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("invalid version part %q", p)
		}
		parts[i] = n
	}
	return parts, nil
}

// CompareVersions returns 1 if remote > local, -1 if remote < local, 0 if equal.
func CompareVersions(remote, local string) (int, error) {
	rp, err := parseVersionParts(remote)
	if err != nil {
		return 0, err
	}
	lp, err := parseVersionParts(local)
	if err != nil {
		return 0, err
	}
	maxLen := len(rp)
	if len(lp) > maxLen {
		maxLen = len(lp)
	}
	for i := 0; i < maxLen; i++ {
		rv, lv := 0, 0
		if i < len(rp) {
			rv = rp[i]
		}
		if i < len(lp) {
			lv = lp[i]
		}
		if rv > lv {
			return 1, nil
		}
		if rv < lv {
			return -1, nil
		}
	}
	return 0, nil
}

// FetchLatestRelease queries GitHub /releases/latest and resolves the portable zip + SHA-256.
func FetchLatestRelease(repo, currentVersion, assetSuffix string) (*ReleaseInfo, error) {
	url := strings.TrimRight(githubAPIBase, "/") + "/repos/" + repo + "/releases/latest"
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "RiaBrowser/"+currentVersion)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github api status %d", resp.StatusCode)
	}

	var gh githubReleaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&gh); err != nil {
		return nil, err
	}
	if gh.Draft || gh.Prerelease {
		return nil, errors.New("latest release is draft or prerelease")
	}

	rel := &ReleaseInfo{
		TagName: gh.TagName,
		Version: strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(gh.TagName), "v"), "V"),
		Body:    strings.TrimSpace(gh.Body),
		HTMLURL: gh.HTMLURL,
	}

	suffixLower := strings.ToLower(assetSuffix)
	var sumsURL string
	for _, a := range gh.Assets {
		nameLower := strings.ToLower(a.Name)
		if strings.HasSuffix(nameLower, suffixLower) {
			rel.AssetName = a.Name
			rel.DownloadURL = a.BrowserDownloadURL
			rel.Sha256 = normalizeSha256(a.Digest)
		} else if nameLower == "sha256sums.txt" || strings.HasSuffix(nameLower, ".sha256") {
			sumsURL = a.BrowserDownloadURL
		}
	}

	if rel.DownloadURL == "" {
		return nil, fmt.Errorf("asset matching %s not found in release %s", assetSuffix, rel.TagName)
	}

	if rel.Sha256 == "" && sumsURL != "" {
		if sum, err := fetchSha256FromSums(client, sumsURL, rel.AssetName, "RiaBrowser/"+currentVersion); err == nil {
			rel.Sha256 = sum
		}
	}

	return rel, nil
}

func normalizeSha256(raw string) string {
	s := strings.TrimSpace(strings.ToLower(raw))
	s = strings.TrimPrefix(s, "sha256:")
	if len(s) != 64 {
		return ""
	}
	if _, err := hex.DecodeString(s); err != nil {
		return ""
	}
	return s
}

func fetchSha256FromSums(client *http.Client, sumsURL, assetName, userAgent string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, sumsURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("checksum fetch status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return "", err
	}
	targetLower := strings.ToLower(assetName)
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) == 0 {
			continue
		}
		hash := normalizeSha256(fields[0])
		if hash == "" {
			continue
		}
		if len(fields) == 1 || strings.ToLower(strings.TrimPrefix(fields[len(fields)-1], "*")) == targetLower {
			return hash, nil
		}
	}
	return "", errors.New("asset hash not found in checksums file")
}

// CheckDirWritable verifies whether the application directory allows creating/replacing files.
func CheckDirWritable(dir string) bool {
	f, err := os.CreateTemp(dir, ".riabrowser-write-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

// DownloadAndVerifyPortableZip downloads the portable zip, verifies SHA-256, and extracts it to staging.
func DownloadAndVerifyPortableZip(rel *ReleaseInfo, workDir, userAgent string) (string, error) {
	if rel == nil || rel.DownloadURL == "" {
		return "", errors.New("missing download url")
	}
	if normalizeSha256(rel.Sha256) == "" {
		return "", errors.New("missing SHA-256 checksum for release asset")
	}

	_ = os.RemoveAll(workDir)
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		return "", err
	}

	zipPath := filepath.Join(workDir, rel.AssetName)
	client := &http.Client{Timeout: 5 * time.Minute}
	req, err := http.NewRequest(http.MethodGet, rel.DownloadURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download status %d", resp.StatusCode)
	}

	out, err := os.Create(zipPath)
	if err != nil {
		return "", err
	}
	hasher := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(out, hasher), resp.Body)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(zipPath)
		return "", copyErr
	}
	if closeErr != nil {
		_ = os.Remove(zipPath)
		return "", closeErr
	}

	actual := hex.EncodeToString(hasher.Sum(nil))
	expected := normalizeSha256(rel.Sha256)
	if !strings.EqualFold(actual, expected) {
		_ = os.Remove(zipPath)
		return "", fmt.Errorf("SHA-256 mismatch: expected %s, got %s", expected, actual)
	}

	stagingDir := filepath.Join(workDir, "staging")
	if err := ExtractZip(zipPath, stagingDir); err != nil {
		_ = os.Remove(zipPath)
		return "", err
	}
	_ = os.Remove(zipPath)
	return stagingDir, nil
}

// ExtractZip extracts a zip archive into destDir with zip-slip protection.
func ExtractZip(zipPath, destDir string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()

	absDest, err := filepath.Abs(destDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(absDest, 0o755); err != nil {
		return err
	}

	for _, f := range r.File {
		targetPath := filepath.Join(absDest, f.Name)
		absTarget, err := filepath.Abs(targetPath)
		if err != nil {
			return err
		}
		prefix := absDest + string(os.PathSeparator)
		if absTarget != absDest && !strings.HasPrefix(absTarget, prefix) {
			return fmt.Errorf("illegal zip entry path: %s", f.Name)
		}

		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(absTarget, 0o755); err != nil {
				return err
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(absTarget), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		dst, err := os.OpenFile(absTarget, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, f.Mode())
		if err != nil {
			_ = rc.Close()
			return err
		}
		_, copyErr := io.Copy(dst, rc)
		_ = dst.Close()
		_ = rc.Close()
		if copyErr != nil {
			return copyErr
		}
	}
	return nil
}

// PrepareAndLaunchUpdater copies the running executable to temp and starts it in --apply-update mode.
func PrepareAndLaunchUpdater(exePath, stagingDir string, excludes []string) error {
	targetDir := filepath.Dir(exePath)
	exeBase := filepath.Base(exePath)
	workDir := filepath.Dir(stagingDir)
	updaterPath := filepath.Join(workDir, "RiaBrowser-updater.exe")

	if err := copyFileSimple(exePath, updaterPath); err != nil {
		return err
	}

	args := []string{
		"--apply-update",
		"-target", targetDir,
		"-staging", stagingDir,
		"-exe", exeBase,
		"-pid", strconv.Itoa(os.Getpid()),
		"-exclude", strings.Join(excludes, ";"),
	}
	cmd := exec.Command(updaterPath, args...)
	cmd.Dir = workDir
	return cmd.Start()
}

func copyFileSimple(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

// copyDirPreserve recursively copies src into dst, skipping any relative/base names in excludes.
func copyDirPreserve(src, dst string, excludes map[string]bool) error {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if excludes[strings.ToLower(name)] {
			continue
		}
		srcPath := filepath.Join(src, name)
		dstPath := filepath.Join(dst, name)
		if entry.IsDir() {
			if err := copyDirPreserve(srcPath, dstPath, excludes); err != nil {
				return err
			}
		} else {
			if err := copyFileSimple(srcPath, dstPath); err != nil {
				return err
			}
		}
	}
	return nil
}

func waitForProcessExit(pid int, timeout time.Duration) {
	if pid <= 0 {
		time.Sleep(1500 * time.Millisecond)
		return
	}
	const synchronize = 0x00100000
	h, _, _ := procOpenProcessUpdate.Call(synchronize, 0, uintptr(pid))
	if h == 0 {
		return
	}
	defer procCloseHandleUpdate.Call(h)
	ms := uint32(timeout.Milliseconds())
	procWaitSingleObjUpdate.Call(h, uintptr(ms))
}

// RunUpdaterCLI executes the out-of-process file replacement and restarts the updated app.
func RunUpdaterCLI(args []string) int {
	fs := flag.NewFlagSet("updater", flag.ContinueOnError)
	target := fs.String("target", "", "target app dir")
	staging := fs.String("staging", "", "staging dir")
	exeName := fs.String("exe", "", "executable name")
	pid := fs.Int("pid", 0, "parent pid")
	excludeRaw := fs.String("exclude", "", "semicolon-separated excluded names")
	if err := fs.Parse(args); err != nil {
		return 1
	}

	logPath := filepath.Join(os.TempDir(), "RiaBrowser-updater.log")
	logLine := func(msg string) {
		f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err == nil {
			_, _ = fmt.Fprintf(f, "%s  %s\n", time.Now().Format("2006-01-02 15:04:05"), msg)
			_ = f.Close()
		}
	}

	if *target == "" || *staging == "" || *exeName == "" {
		logLine("Eksik parametre.")
		return 1
	}

	logLine(fmt.Sprintf("Bekleniyor PID=%d...", *pid))
	waitForProcessExit(*pid, 90*time.Second)
	time.Sleep(300 * time.Millisecond)

	excludes := make(map[string]bool)
	for _, part := range strings.Split(*excludeRaw, ";") {
		p := strings.TrimSpace(strings.ToLower(part))
		if p != "" {
			excludes[p] = true
		}
	}

	logLine(fmt.Sprintf("Dosyalar kopyalaniyor: %s -> %s", *staging, *target))
	var copyErr error
	for attempt := 0; attempt < 5; attempt++ {
		copyErr = copyDirPreserve(*staging, *target, excludes)
		if copyErr == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if copyErr != nil {
		logLine("Kopyalama hatasi: " + copyErr.Error())
		return 5
	}

	_ = os.RemoveAll(*staging)
	logLine("Staging temizlendi.")

	targetExe := filepath.Join(*target, *exeName)
	cmd := exec.Command(targetExe)
	cmd.Dir = *target
	if err := cmd.Start(); err != nil {
		logLine("Baslatma hatasi: " + err.Error())
		return 6
	}
	logLine("Uygulama baslatildi: " + targetExe)
	return 0
}
