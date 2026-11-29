package updater

import (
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
	// DefaultRepo adalah repository GitHub sumber rilis auto-updater.
	DefaultRepo = "examinis-heaven/compres-foto"
)

// ReleaseInfo menyimpan hasil pengecekan versi terbaru dari GitHub Releases.
type ReleaseInfo struct {
	Repo            string `json:"repo"`
	CurrentVersion  string `json:"currentVersion"`
	LatestVersion   string `json:"latestVersion"`
	UpdateAvailable bool   `json:"updateAvailable"`
	ReleaseName     string `json:"releaseName"`
	ReleaseNotes    string `json:"releaseNotes"`
	ReleaseURL      string `json:"releaseUrl"`
	AssetName       string `json:"assetName"`
	DownloadURL     string `json:"downloadUrl"`
	AssetSize       int64  `json:"assetSize"`
}

type ghRelease struct {
	TagName string    `json:"tag_name"`
	Name    string    `json:"name"`
	Body    string    `json:"body"`
	HTMLURL string    `json:"html_url"`
	Assets  []ghAsset `json:"assets"`
}

type ghAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

// CleanupOldBinary menghapus file .old sisa proses self-update sebelumnya.
func CleanupOldBinary() {
	exePath, err := os.Executable()
	if err != nil {
		return
	}
	_ = os.Remove(exePath + ".old")
}

// Check memeriksa rilis terbaru di GitHub untuk binary tertentu ("compres-foto-cli" atau "compres-foto-gui").
func Check(currentVersion, binaryBaseName string) (*ReleaseInfo, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", DefaultRepo)
	client := &http.Client{Timeout: 15 * time.Second}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", fmt.Sprintf("%s/%s", binaryBaseName, currentVersion))

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gagal menghubungi GitHub: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return &ReleaseInfo{
			Repo:            DefaultRepo,
			CurrentVersion:  normalizeVersion(currentVersion),
			LatestVersion:   normalizeVersion(currentVersion),
			UpdateAvailable: false,
			ReleaseURL:      fmt.Sprintf("https://github.com/%s/releases", DefaultRepo),
			ReleaseNotes:    "Belum ada rilis yang dipublikasikan di GitHub.",
		}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API mengembalikan status %s", resp.Status)
	}

	var rel ghRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, fmt.Errorf("gagal membaca respons rilis GitHub: %w", err)
	}

	curVer := normalizeVersion(currentVersion)
	latVer := normalizeVersion(rel.TagName)

	info := &ReleaseInfo{
		Repo:            DefaultRepo,
		CurrentVersion:  curVer,
		LatestVersion:   latVer,
		UpdateAvailable: compareSemver(latVer, curVer) > 0,
		ReleaseName:     rel.Name,
		ReleaseNotes:    rel.Body,
		ReleaseURL:      rel.HTMLURL,
	}

	expectedAsset := expectedAssetName(binaryBaseName)
	for _, a := range rel.Assets {
		if strings.EqualFold(a.Name, expectedAsset) {
			info.AssetName = a.Name
			info.DownloadURL = a.BrowserDownloadURL
			info.AssetSize = a.Size
			break
		}
	}

	return info, nil
}

// Apply mengunduh binary terbaru dari downloadURL lalu mengganti executable yang sedang berjalan.
func Apply(downloadURL string) error {
	if downloadURL == "" {
		return errors.New("URL unduhan binary rilis tidak tersedia untuk sistem operasi ini")
	}

	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("gagal mendeteksi lokasi executable: %w", err)
	}
	exePath, err = filepath.EvalSymlinks(exePath)
	if err != nil {
		return fmt.Errorf("gagal menyelesaikan path executable: %w", err)
	}

	client := &http.Client{Timeout: 5 * time.Minute}
	req, err := http.NewRequest(http.MethodGet, downloadURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "compres-foto-updater")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("gagal mengunduh update: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("gagal mengunduh binary: status %s", resp.Status)
	}

	tmpPath := exePath + ".new"
	outFile, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return fmt.Errorf("gagal membuat file sementara (%s): %w", tmpPath, err)
	}
	if _, err := io.Copy(outFile, resp.Body); err != nil {
		_ = outFile.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("gagal menyimpan file update: %w", err)
	}
	if err := outFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	// Di Windows, file .exe yang sedang berjalan tidak bisa ditimpa langsung,
	// namun dapat di-rename ke .old lalu diganti dengan file .new.
	oldPath := exePath + ".old"
	_ = os.Remove(oldPath)

	if err := os.Rename(exePath, oldPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("gagal memindahkan binary lama: %w", err)
	}

	if err := os.Rename(tmpPath, exePath); err != nil {
		// Rollback jika gagal
		_ = os.Rename(oldPath, exePath)
		_ = os.Remove(tmpPath)
		return fmt.Errorf("gagal menerapkan binary baru: %w", err)
	}

	return nil
}

func expectedAssetName(binaryBaseName string) string {
	if runtime.GOOS == "windows" {
		return binaryBaseName + ".exe"
	}
	return fmt.Sprintf("%s-%s-%s", binaryBaseName, runtime.GOOS, runtime.GOARCH)
}

func normalizeVersion(v string) string {
	return strings.TrimPrefix(strings.TrimSpace(v), "v")
}

// compareSemver mengembalikan 1 jika a > b, -1 jika a < b, 0 jika sama.
func compareSemver(a, b string) int {
	pa := strings.Split(strings.Split(a, "-")[0], ".")
	pb := strings.Split(strings.Split(b, "-")[0], ".")
	maxLen := len(pa)
	if len(pb) > maxLen {
		maxLen = len(pb)
	}
	for i := 0; i < maxLen; i++ {
		var va, vb int
		if i < len(pa) {
			va, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			vb, _ = strconv.Atoi(pb[i])
		}
		if va > vb {
			return 1
		}
		if va < vb {
			return -1
		}
	}
	return 0
}
