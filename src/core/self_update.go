package core

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	defaultReleaseAPIURL   = "https://api.github.com/repos/Joacohbc/goto/releases/latest"
	apiRequestTimeout      = 30 * time.Second
	downloadRequestTimeout = 2 * time.Minute
	maxAPIResponseBytes    = 1 << 20
)

type GitHubAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Digest             string `json:"digest"`
}

type GitHubRelease struct {
	TagName string        `json:"tag_name"`
	Assets  []GitHubAsset `json:"assets"`
}

type UpdateOptions struct {
	APIBaseURL     string
	HTTPClient     *http.Client
	DownloadClient *http.Client
	ExecutablePath string
	GOOS           string
	GOARCH         string
}

func defaultAPIClient() *http.Client {
	return &http.Client{Timeout: apiRequestTimeout}
}

func defaultDownloadClient() *http.Client {
	return &http.Client{Timeout: downloadRequestTimeout}
}

func (o UpdateOptions) resolvedAPIBaseURL() string {
	if o.APIBaseURL != "" {
		return o.APIBaseURL
	}
	return defaultReleaseAPIURL
}

func (o UpdateOptions) resolvedAPIClient() *http.Client {
	if o.HTTPClient != nil {
		return o.HTTPClient
	}
	return defaultAPIClient()
}

func (o UpdateOptions) resolvedDownloadClient() *http.Client {
	if o.DownloadClient != nil {
		return o.DownloadClient
	}
	if o.HTTPClient != nil {
		return o.HTTPClient
	}
	return defaultDownloadClient()
}

func (o UpdateOptions) resolvedPlatform() (string, string) {
	goos := o.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}
	goarch := o.GOARCH
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	return goos, goarch
}

func (o UpdateOptions) resolvedExecutablePath() (string, error) {
	exePath := o.ExecutablePath
	if exePath == "" {
		var err error
		exePath, err = os.Executable()
		if err != nil {
			return "", err
		}
	}
	return filepath.EvalSymlinks(exePath)
}

func UpdateBinary(msgChan chan<- Message, currentVersion string) error {
	return UpdateBinaryWithOptions(msgChan, currentVersion, UpdateOptions{})
}

func UpdateBinaryWithOptions(msgChan chan<- Message, currentVersion string, opts UpdateOptions) error {
	notifier := NewNotifier(msgChan)

	goos, goarch := opts.resolvedPlatform()
	if goos == "windows" {
		return errors.New("self-update not supported on Windows")
	}

	notifier.Info("Checking for updates...\n")
	release, err := GetLatestReleaseWithOptions(opts)
	if err != nil {
		return fmt.Errorf("failed to check for updates: %w", err)
	}

	newVersion := release.TagName
	if !IsNewerVersion(currentVersion, newVersion) {
		notifier.Info("You are already using the latest version (%s).\n", currentVersion)
		return nil
	}

	notifier.Alert("New version available: %s (current: %s)\n", newVersion, currentVersion)

	downloadURL, digest, err := FindAssetURL(release.Assets, goos, goarch)
	if err != nil {
		return fmt.Errorf("failed to find suitable binary for %s/%s: %w", goos, goarch, err)
	}

	currentExe, err := opts.resolvedExecutablePath()
	if err != nil {
		return err
	}

	tmpFilePath, err := stageDownload(notifier, filepath.Dir(currentExe), downloadURL, opts.resolvedDownloadClient())
	if err != nil {
		return fmt.Errorf("failed to download: %w", err)
	}
	defer func() {
		_ = os.Remove(tmpFilePath)
	}()

	if err := verifyOrWarnDigest(notifier, tmpFilePath, digest); err != nil {
		return err
	}

	if err := os.Chmod(tmpFilePath, 0755); err != nil {
		return fmt.Errorf("failed to set executable permissions: %w", err)
	}

	if err := os.Rename(tmpFilePath, currentExe); err != nil {
		return fmt.Errorf("failed to replace binary: %w", err)
	}

	notifier.Success("Successfully updated from %s to %s\n", currentVersion, newVersion)
	return nil
}

func stageDownload(notifier *Notifier, targetDir, downloadURL string, client *http.Client) (string, error) {
	if err := validateHTTPSURL(downloadURL); err != nil {
		return "", err
	}

	tmpFile, err := os.CreateTemp(targetDir, ".goto-update-*")
	if err != nil {
		return "", err
	}
	tmpFilePath := tmpFile.Name()

	notifier.Info("Downloading latest version from %s...\n", downloadURL)
	if err := downloadToWriter(tmpFile, downloadURL, client); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmpFilePath)
		return "", err
	}

	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpFilePath)
		return "", err
	}

	return tmpFilePath, nil
}

func verifyOrWarnDigest(notifier *Notifier, filePath, digest string) error {
	if digest == "" {
		notifier.Warning("Warning: release asset has no checksum digest; skipping verification.\n")
		return nil
	}

	notifier.Info("Verifying download checksum...\n")
	if err := VerifyDigest(filePath, digest); err != nil {
		return fmt.Errorf("checksum verification failed: %w", err)
	}
	notifier.Success("Checksum verified successfully.\n")
	return nil
}

func GetLatestRelease() (*GitHubRelease, error) {
	return GetLatestReleaseWithOptions(UpdateOptions{})
}

func GetLatestReleaseWithOptions(opts UpdateOptions) (*GitHubRelease, error) {
	apiURL := opts.resolvedAPIBaseURL()
	client := opts.resolvedAPIClient()

	resp, err := client.Get(apiURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad status: %s", resp.Status)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxAPIResponseBytes))
	if err != nil {
		return nil, err
	}

	var release GitHubRelease
	if err := json.Unmarshal(body, &release); err != nil {
		return nil, err
	}

	return &release, nil
}

func FindAssetURL(assets []GitHubAsset, osName, archName string) (string, string, error) {
	targetName := fmt.Sprintf("goto-%s-%s", osName, archName)

	for _, asset := range assets {
		if asset.Name == targetName || asset.Name == targetName+".exe" {
			return asset.BrowserDownloadURL, asset.Digest, nil
		}
	}

	return "", "", fmt.Errorf("no asset found matching %s or %s.exe", targetName, targetName)
}

func VerifyDigest(filePath, digest string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	if !strings.HasPrefix(digest, "sha256:") {
		return fmt.Errorf("unsupported digest format: %s", digest)
	}

	expectedHash := strings.TrimPrefix(digest, "sha256:")
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}

	calculatedHash := hex.EncodeToString(h.Sum(nil))
	if calculatedHash != expectedHash {
		return fmt.Errorf("hash mismatch: expected %s, got %s", expectedHash, calculatedHash)
	}
	return nil
}

func validateHTTPSURL(rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return fmt.Errorf("download URL must use https scheme: %q", rawURL)
	}
	return nil
}

func downloadToWriter(w io.Writer, rawURL string, client *http.Client) error {
	if err := validateHTTPSURL(rawURL); err != nil {
		return err
	}

	resp, err := client.Get(rawURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	_, err = io.Copy(w, resp.Body)
	return err
}

func DownloadFile(dstPath string, rawURL string) error {
	return DownloadFileWithClient(dstPath, rawURL, defaultDownloadClient())
}

func DownloadFileWithClient(dstPath string, rawURL string, client *http.Client) error {
	if err := validateHTTPSURL(rawURL); err != nil {
		return err
	}
	if client == nil {
		client = defaultDownloadClient()
	}

	out, err := os.Create(dstPath)
	if err != nil {
		return err
	}

	if err := downloadToWriter(out, rawURL, client); err != nil {
		_ = out.Close()
		_ = os.Remove(dstPath)
		return err
	}

	if err := out.Close(); err != nil {
		_ = os.Remove(dstPath)
		return err
	}

	return os.Chmod(dstPath, 0755)
}

type semVer struct {
	parts      []int
	preRelease []string
}

func parseSemVer(raw string) (semVer, bool) {
	cleaned := strings.TrimPrefix(strings.TrimSpace(raw), "v")
	if cleaned == "" || cleaned == "unknown" {
		return semVer{}, false
	}

	withoutBuild, _, _ := strings.Cut(cleaned, "+")
	corePart, prePart, hasPre := strings.Cut(withoutBuild, "-")
	if corePart == "" {
		return semVer{}, false
	}

	rawParts := strings.Split(corePart, ".")
	parts := make([]int, len(rawParts))
	for i, part := range rawParts {
		val, err := strconv.Atoi(part)
		if err != nil || val < 0 {
			return semVer{}, false
		}
		parts[i] = val
	}

	var preRelease []string
	if hasPre {
		if prePart == "" {
			return semVer{}, false
		}
		preRelease = strings.Split(prePart, ".")
	}

	return semVer{parts: parts, preRelease: preRelease}, true
}

func compareIntSlices(a, b []int) int {
	maxLen := max(len(a), len(b))
	for i := range maxLen {
		valA := 0
		if i < len(a) {
			valA = a[i]
		}
		valB := 0
		if i < len(b) {
			valB = b[i]
		}
		if c := cmp.Compare(valA, valB); c != 0 {
			return c
		}
	}
	return 0
}

func comparePreReleaseIdentifier(a, b string) int {
	numA, errA := strconv.Atoi(a)
	numB, errB := strconv.Atoi(b)

	switch {
	case errA == nil && errB == nil:
		return cmp.Compare(numA, numB)
	case errA == nil:
		return -1
	case errB == nil:
		return 1
	default:
		return strings.Compare(a, b)
	}
}

func comparePreRelease(a, b []string) int {
	if len(a) == 0 && len(b) == 0 {
		return 0
	}
	if len(a) == 0 {
		return 1
	}
	if len(b) == 0 {
		return -1
	}

	minLen := min(len(a), len(b))
	for i := range minLen {
		if c := comparePreReleaseIdentifier(a[i], b[i]); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(a), len(b))
}

func IsNewerVersion(current, remote string) bool {
	verR, okR := parseSemVer(remote)
	if !okR {
		return false
	}
	verC, okC := parseSemVer(current)
	if !okC {
		return true
	}

	if c := compareIntSlices(verC.parts, verR.parts); c != 0 {
		return c < 0
	}
	return comparePreRelease(verC.preRelease, verR.preRelease) < 0
}
