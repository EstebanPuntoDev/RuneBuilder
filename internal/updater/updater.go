package updater

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultRepoOwner = "EstebanPuntoDev"
	DefaultRepoName  = "RuneBuilder"
	DefaultAPIBase   = "https://api.github.com"

	minValidBinaryBytes = 512 * 1024 // 512 KB sanity threshold to reject HTML error pages
)

type State string

const (
	StateIdle        State = "idle"
	StateChecking    State = "checking"
	StateUpToDate    State = "up_to_date"
	StateAvailable   State = "available"
	StateDownloading State = "downloading"
	StateReady       State = "ready"
	StateRestarting  State = "restarting"
	StateError       State = "error"
)

type Status struct {
	State          State  `json:"state"`
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion,omitempty"`
	ReleaseURL     string `json:"releaseUrl,omitempty"`
	ReleaseNotes   string `json:"releaseNotes,omitempty"`
	DownloadURL    string `json:"downloadUrl,omitempty"`
	InstallerURL   string `json:"installerUrl,omitempty"`
	ChecksumURL    string `json:"checksumUrl,omitempty"`
	Progress       int    `json:"progress"`
	Error          string `json:"error,omitempty"`
}

type githubRelease struct {
	TagName    string `json:"tag_name"`
	Name       string `json:"name"`
	Body       string `json:"body"`
	HTMLURL    string `json:"html_url"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
	Assets     []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
		Size               int64  `json:"size"`
	} `json:"assets"`
}

type Service struct {
	owner      string
	repo       string
	apiBase    string
	httpClient *http.Client
}

func NewService() *Service {
	return &Service{
		owner:   DefaultRepoOwner,
		repo:    DefaultRepoName,
		apiBase: DefaultAPIBase,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// NormalizeVersion strips a leading "v"/"V" and whitespace.
func NormalizeVersion(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	return v
}

func parseSemverParts(v string) [3]int {
	v = NormalizeVersion(v)
	if idx := strings.IndexAny(v, "-+"); idx >= 0 {
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, err := strconv.Atoi(strings.TrimSpace(parts[i]))
		if err == nil && n > 0 {
			out[i] = n
		}
	}
	return out
}

// CompareVersions returns >0 if a > b, <0 if a < b, and 0 if equal.
func CompareVersions(a, b string) int {
	pa := parseSemverParts(a)
	pb := parseSemverParts(b)
	for i := 0; i < 3; i++ {
		if pa[i] > pb[i] {
			return 1
		}
		if pa[i] < pb[i] {
			return -1
		}
	}
	return 0
}

// CleanupOldExecutable removes leftover ".old" / ".new" files from a previous update.
func CleanupOldExecutable() {
	exePath, err := currentExecutablePath()
	if err != nil || exePath == "" {
		return
	}
	oldPath := exePath + ".old"
	newPath := exePath + ".new"
	_ = os.Remove(newPath)

	// Retry briefly because the previous process may still be releasing its file handle.
	for i := 0; i < 10; i++ {
		err := os.Remove(oldPath)
		if err == nil || os.IsNotExist(err) {
			return
		}
		time.Sleep(350 * time.Millisecond)
	}
}

func currentExecutablePath() (string, error) {
	p, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(p); err == nil && resolved != "" {
		return resolved, nil
	}
	return p, nil
}

func (s *Service) CheckLatest(ctx context.Context, currentVersion string) (Status, error) {
	cur := NormalizeVersion(currentVersion)
	if cur == "" {
		cur = "1.0.0"
	}

	url := fmt.Sprintf("%s/repos/%s/%s/releases/latest", strings.TrimRight(s.apiBase, "/"), s.owner, s.repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Status{State: StateError, CurrentVersion: cur, Error: err.Error()}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "RuneBuilder/"+cur)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return Status{State: StateError, CurrentVersion: cur, Error: err.Error()}, err
	}
	defer resp.Body.Close()

	// No published releases yet -> treat cleanly as up to date
	if resp.StatusCode == http.StatusNotFound {
		return Status{
			State:          StateUpToDate,
			CurrentVersion: cur,
			LatestVersion:  cur,
		}, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		err := fmt.Errorf("GitHub API devolvió HTTP %d", resp.StatusCode)
		return Status{State: StateError, CurrentVersion: cur, Error: err.Error()}, err
	}

	var rel githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return Status{State: StateError, CurrentVersion: cur, Error: err.Error()}, err
	}
	if rel.Draft || rel.Prerelease || strings.TrimSpace(rel.TagName) == "" {
		return Status{
			State:          StateUpToDate,
			CurrentVersion: cur,
			LatestVersion:  cur,
		}, nil
	}

	latest := NormalizeVersion(rel.TagName)
	st := Status{
		State:          StateUpToDate,
		CurrentVersion: cur,
		LatestVersion:  latest,
		ReleaseURL:     rel.HTMLURL,
		ReleaseNotes:   strings.TrimSpace(rel.Body),
	}

	for _, a := range rel.Assets {
		lower := strings.ToLower(a.Name)
		switch {
		case lower == "runebuilder.exe":
			st.DownloadURL = a.BrowserDownloadURL
		case strings.HasSuffix(lower, "-installer.exe"):
			st.InstallerURL = a.BrowserDownloadURL
		case lower == "sha256sums.txt":
			st.ChecksumURL = a.BrowserDownloadURL
		}
	}

	if CompareVersions(latest, cur) > 0 && (st.DownloadURL != "" || st.InstallerURL != "") {
		st.State = StateAvailable
	}
	return st, nil
}

func isDirWritable(dir string) bool {
	probe := filepath.Join(dir, fmt.Sprintf(".rb-update-probe-%d", time.Now().UnixNano()))
	f, err := os.Create(probe)
	if err != nil {
		return false
	}
	_ = f.Close()
	_ = os.Remove(probe)
	return true
}

func ParseChecksumMap(raw string) map[string]string {
	out := make(map[string]string)
	scanner := bufio.NewScanner(strings.NewReader(raw))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}
		hash := strings.ToLower(strings.TrimSpace(fields[0]))
		name := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(fields[1]), "*"))
		if len(hash) == 64 && name != "" {
			out[name] = hash
		}
	}
	return out
}

func (s *Service) fetchExpectedChecksum(ctx context.Context, checksumURL, assetName string) (string, error) {
	if checksumURL == "" {
		return "", nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, checksumURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "RuneBuilder-Updater")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", nil
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return "", err
	}
	sums := ParseChecksumMap(string(data))
	return sums[strings.ToLower(assetName)], nil
}

func (s *Service) downloadAndVerify(ctx context.Context, downloadURL, destPath, expectedSHA256 string, onProgress func(int)) error {
	dlClient := &http.Client{Timeout: 5 * time.Minute}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "RuneBuilder-Updater")

	resp, err := dlClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("error descargando actualización (HTTP %d)", resp.StatusCode)
	}

	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}
	tmpPath := destPath + ".part"
	f, err := os.Create(tmpPath)
	if err != nil {
		return err
	}

	hasher := sha256.New()
	total := resp.ContentLength
	var downloaded int64
	lastPct := -1
	buf := make([]byte, 32*1024)
	var magic [2]byte
	var magicRead int

	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if magicRead < 2 {
				for i := 0; i < n && magicRead < 2; i++ {
					magic[magicRead] = buf[i]
					magicRead++
				}
			}
			if _, wErr := f.Write(buf[:n]); wErr != nil {
				_ = f.Close()
				_ = os.Remove(tmpPath)
				return wErr
			}
			_, _ = hasher.Write(buf[:n])
			downloaded += int64(n)

			if total > 0 && onProgress != nil {
				pct := int((downloaded * 100) / total)
				if pct > 100 {
					pct = 100
				}
				if pct != lastPct {
					lastPct = pct
					onProgress(pct)
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			_ = f.Close()
			_ = os.Remove(tmpPath)
			return readErr
		}
	}

	if err := f.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	// Validate Windows PE executable signature ("MZ") and minimum size
	if magicRead < 2 || magic[0] != 'M' || magic[1] != 'Z' || downloaded < minValidBinaryBytes {
		_ = os.Remove(tmpPath)
		return errors.New("el archivo descargado no es un ejecutable válido de Windows")
	}

	if expectedSHA256 != "" {
		actual := hex.EncodeToString(hasher.Sum(nil))
		if !strings.EqualFold(actual, expectedSHA256) {
			_ = os.Remove(tmpPath)
			return fmt.Errorf("verificación SHA-256 fallida (esperado %s, recibido %s)", expectedSHA256[:12], actual[:12])
		}
	}

	_ = os.Remove(destPath)
	if err := os.Rename(tmpPath, destPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if onProgress != nil {
		onProgress(100)
	}
	return nil
}

// DownloadAndStage downloads the release binary into place (ready for atomic swap)
// or falls back to the NSIS installer in %TEMP% if the install folder is read-only.
func (s *Service) DownloadAndStage(ctx context.Context, st Status, onProgress func(int)) (stagedPath string, isInstaller bool, err error) {
	exePath, err := currentExecutablePath()
	if err != nil {
		return "", false, err
	}

	canReplaceInPlace := isDirWritable(filepath.Dir(exePath)) && st.DownloadURL != ""
	if canReplaceInPlace {
		expectedHash, _ := s.fetchExpectedChecksum(ctx, st.ChecksumURL, "RuneBuilder.exe")
		dest := exePath + ".new"
		if err := s.downloadAndVerify(ctx, st.DownloadURL, dest, expectedHash, onProgress); err != nil {
			return "", false, err
		}
		return dest, false, nil
	}

	if st.InstallerURL == "" {
		return "", false, errors.New("la carpeta de instalación no tiene permisos de escritura y no hay instalador disponible")
	}

	assetName := "RuneBuilder-amd64-installer.exe"
	if idx := strings.LastIndex(st.InstallerURL, "/"); idx >= 0 && idx+1 < len(st.InstallerURL) {
		assetName = st.InstallerURL[idx+1:]
	}
	expectedHash, _ := s.fetchExpectedChecksum(ctx, st.ChecksumURL, assetName)
	dest := filepath.Join(os.TempDir(), fmt.Sprintf("RuneBuilder-update-%s.exe", NormalizeVersion(st.LatestVersion)))
	if err := s.downloadAndVerify(ctx, st.InstallerURL, dest, expectedHash, onProgress); err != nil {
		return "", false, err
	}
	return dest, true, nil
}

// SwapExecutable atomically replaces exePath with stagedPath, rolling back on error.
func SwapExecutable(exePath, stagedPath string) error {
	oldPath := exePath + ".old"
	_ = os.Remove(oldPath)

	if err := os.Rename(exePath, oldPath); err != nil {
		return fmt.Errorf("no se pudo mover el ejecutable actual: %w", err)
	}
	if err := os.Rename(stagedPath, exePath); err != nil {
		// Roll back so the installation is never left broken
		_ = os.Rename(oldPath, exePath)
		return fmt.Errorf("no se pudo colocar el nuevo ejecutable: %w", err)
	}
	return nil
}

// ApplyStagedUpdate swaps the executable (if in-place) and returns the path to launch.
func ApplyStagedUpdate(stagedPath string, isInstaller bool) (string, error) {
	if isInstaller {
		return stagedPath, nil
	}
	exePath, err := currentExecutablePath()
	if err != nil {
		return "", err
	}
	if err := SwapExecutable(exePath, stagedPath); err != nil {
		return "", err
	}
	return exePath, nil
}
