package tests

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"goto/src/core"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsNewerVersion(t *testing.T) {
	tests := []struct {
		current string
		remote  string
		want    bool
	}{
		{"v1.0.0", "v1.0.1", true},
		{"1.0.0", "1.0.1", true},
		{"v1.0.1", "v1.0.0", false},
		{"v1.0.0", "v1.0.0", false},
		{"v1.0.0", "v1.1.0", true},
		{"v1.0.0", "v2.0.0", true},
		{"v0.9.0", "v1.0.0", true},
		{"v1.0.0.0", "v1.0.0.1", true},
		{"v1.0", "v1.0.1", true},
		{"v2.0.0", "v1.9.9", false},
		{"v1.2.3", "v1.2.3", false},
		{"v1.0.0", "2.0.0", true},
		{"1.0.0", "v2.0.0", true},
		// Pre-release comparisons
		{"1.2.4-rc1", "1.2.4", true},
		{"1.2.4", "1.2.4-rc1", false},
		{"1.2.3", "1.2.4-rc1", true},
		{"1.2.4-rc1", "1.2.4-rc2", true},
		{"1.2.4-rc2", "1.2.4-rc1", false},
		{"1.2.4-rc.2", "1.2.4-rc.10", true},
		{"1.2.4-1", "1.2.4-alpha", true},
		{"1.2.4-alpha", "1.2.4-1", false},
		{"1.2.4-alpha", "1.2.4-alpha.1", true},
		{"1.1.0-testing", "1.1.0", true},
		{"1.1.0", "1.1.0-testing", false},
		{"1.2.4-rc1", "1.2.4-rc1", false},
		// Build metadata ignored in precedence
		{"v1.2.3+build1", "v1.2.3+build2", false},
		{"v1.2.3+build1", "v1.2.4+build1", true},
		// Unknown, empty, and malformed versions
		{"unknown", "v1.0.0", true},
		{"", "v1.0.0", true},
		{"v1.0.0", "unknown", false},
		{"v1.0.0", "", false},
		{"unknown", "unknown", false},
		{"v1.0.0", "not-a-version", false},
		{"v1.0.0", "v1.0.0-", false},
	}

	for _, tt := range tests {
		got := core.IsNewerVersion(tt.current, tt.remote)
		if got != tt.want {
			t.Errorf("IsNewerVersion(%q, %q) = %v; want %v", tt.current, tt.remote, got, tt.want)
		}
	}
}

func TestFindAssetURL(t *testing.T) {
	tests := []struct {
		name      string
		assets    []core.GitHubAsset
		osName    string
		archName  string
		wantURL   string
		wantHash  string
		wantError bool
	}{
		{
			name: "exact match found",
			assets: []core.GitHubAsset{
				{Name: "goto-linux-amd64", BrowserDownloadURL: "https://example.com/goto-linux-amd64", Digest: "sha256:abc123"},
				{Name: "goto-darwin-amd64", BrowserDownloadURL: "https://example.com/goto-darwin-amd64", Digest: "sha256:def456"},
			},
			osName:    "linux",
			archName:  "amd64",
			wantURL:   "https://example.com/goto-linux-amd64",
			wantHash:  "sha256:abc123",
			wantError: false,
		},
		{
			name: "windows exe match found",
			assets: []core.GitHubAsset{
				{Name: "goto-windows-amd64.exe", BrowserDownloadURL: "https://example.com/goto-windows-amd64.exe", Digest: "sha256:win123"},
			},
			osName:    "windows",
			archName:  "amd64",
			wantURL:   "https://example.com/goto-windows-amd64.exe",
			wantHash:  "sha256:win123",
			wantError: false,
		},
		{
			name: "no asset found",
			assets: []core.GitHubAsset{
				{Name: "goto-linux-amd64", BrowserDownloadURL: "https://example.com/goto-linux-amd64"},
			},
			osName:    "darwin",
			archName:  "arm64",
			wantError: true,
		},
		{
			name:      "empty assets",
			assets:    []core.GitHubAsset{},
			osName:    "linux",
			archName:  "amd64",
			wantError: true,
		},
		{
			name: "match without digest",
			assets: []core.GitHubAsset{
				{Name: "goto-linux-arm64", BrowserDownloadURL: "https://example.com/goto-linux-arm64"},
			},
			osName:    "linux",
			archName:  "arm64",
			wantURL:   "https://example.com/goto-linux-arm64",
			wantHash:  "",
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url, hash, err := core.FindAssetURL(tt.assets, tt.osName, tt.archName)
			if tt.wantError {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if url != tt.wantURL {
				t.Errorf("url = %q; want %q", url, tt.wantURL)
			}
			if hash != tt.wantHash {
				t.Errorf("hash = %q; want %q", hash, tt.wantHash)
			}
		})
	}
}

func TestVerifyDigest(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.bin")
	testContent := []byte("test content for hashing")

	if err := os.WriteFile(testFile, testContent, 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	h := sha256.New()
	h.Write(testContent)
	expectedHash := hex.EncodeToString(h.Sum(nil))

	tests := []struct {
		name      string
		filepath  string
		digest    string
		wantError bool
	}{
		{
			name:      "valid sha256 digest",
			filepath:  testFile,
			digest:    "sha256:" + expectedHash,
			wantError: false,
		},
		{
			name:      "invalid sha256 digest",
			filepath:  testFile,
			digest:    "sha256:0000000000000000000000000000000000000000000000000000000000000000",
			wantError: true,
		},
		{
			name:      "unsupported digest format",
			filepath:  testFile,
			digest:    "md5:abcd1234",
			wantError: true,
		},
		{
			name:      "file not found",
			filepath:  filepath.Join(tmpDir, "nonexistent.bin"),
			digest:    "sha256:" + expectedHash,
			wantError: true,
		},
		{
			name:      "empty digest prefix",
			filepath:  testFile,
			digest:    expectedHash,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := core.VerifyDigest(tt.filepath, tt.digest)
			if tt.wantError && err == nil {
				t.Error("expected error but got nil")
			}
			if !tt.wantError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestDownloadFile(t *testing.T) {
	testContent := []byte("test binary content")
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/success":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(testContent)
		case "/not-found":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte("Not Found"))
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	tmpDir := t.TempDir()

	t.Run("successful download over HTTPS", func(t *testing.T) {
		dstFile := filepath.Join(tmpDir, "downloaded.bin")
		err := core.DownloadFileWithClient(dstFile, server.URL+"/success", server.Client())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		content, err := os.ReadFile(dstFile)
		if err != nil {
			t.Fatalf("failed to read downloaded file: %v", err)
		}
		if string(content) != string(testContent) {
			t.Errorf("content mismatch: got %q, want %q", content, testContent)
		}

		info, err := os.Stat(dstFile)
		if err != nil {
			t.Fatalf("failed to stat file: %v", err)
		}
		if info.Mode()&0111 == 0 {
			t.Error("file is not executable")
		}
	})

	t.Run("404 not found", func(t *testing.T) {
		dstFile := filepath.Join(tmpDir, "notfound.bin")
		err := core.DownloadFileWithClient(dstFile, server.URL+"/not-found", server.Client())
		if err == nil {
			t.Fatal("expected error but got nil")
		}
		if !strings.Contains(err.Error(), "bad status") {
			t.Errorf("expected 'bad status' error, got: %v", err)
		}
		if _, statErr := os.Stat(dstFile); !os.IsNotExist(statErr) {
			t.Error("expected partial file to be removed on download failure")
		}
	})

	t.Run("rejects non-HTTPS URL", func(t *testing.T) {
		dstFile := filepath.Join(tmpDir, "insecure.bin")
		err := core.DownloadFile(dstFile, "http://example.com/goto-linux-amd64")
		if err == nil {
			t.Fatal("expected error for non-HTTPS URL but got nil")
		}
		if !strings.Contains(err.Error(), "must use https") {
			t.Errorf("expected https error, got: %v", err)
		}
	})

	t.Run("invalid destination", func(t *testing.T) {
		dstFile := filepath.Join(tmpDir, "nonexistent", "file.bin")
		err := core.DownloadFileWithClient(dstFile, server.URL+"/success", server.Client())
		if err == nil {
			t.Error("expected error but got nil")
		}
	})
}

func TestGetLatestRelease(t *testing.T) {
	t.Run("successful API call", func(t *testing.T) {
		expected := core.GitHubRelease{
			TagName: "v1.2.3",
			Assets: []core.GitHubAsset{
				{Name: "goto-linux-amd64", BrowserDownloadURL: "https://example.com/file", Digest: "sha256:abc"},
			},
		}
		releaseJSON, _ := json.Marshal(expected)

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(releaseJSON)
		}))
		defer server.Close()

		result, err := core.GetLatestReleaseWithOptions(core.UpdateOptions{
			APIBaseURL: server.URL,
			HTTPClient: server.Client(),
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.TagName != expected.TagName {
			t.Errorf("TagName = %q; want %q", result.TagName, expected.TagName)
		}
		if len(result.Assets) != 1 || result.Assets[0].Name != "goto-linux-amd64" {
			t.Errorf("unexpected assets: %+v", result.Assets)
		}
	})

	t.Run("API returns error status", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer server.Close()

		_, err := core.GetLatestReleaseWithOptions(core.UpdateOptions{
			APIBaseURL: server.URL,
			HTTPClient: server.Client(),
		})
		if err == nil {
			t.Fatal("expected error but got nil")
		}
		if !strings.Contains(err.Error(), "bad status") {
			t.Errorf("expected 'bad status' error, got: %v", err)
		}
	})

	t.Run("invalid JSON response", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("{invalid-json"))
		}))
		defer server.Close()

		_, err := core.GetLatestReleaseWithOptions(core.UpdateOptions{
			APIBaseURL: server.URL,
			HTTPClient: server.Client(),
		})
		if err == nil {
			t.Fatal("expected JSON unmarshal error but got nil")
		}
	})
}

func sha256Digest(data []byte) string {
	h := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(h[:])
}

func collectMessages(msgChan chan core.Message) []core.Message {
	close(msgChan)
	var msgs []core.Message
	for msg := range msgChan {
		msgs = append(msgs, msg)
	}
	return msgs
}

func assertNoTempArtifacts(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("failed to read dir %s: %v", dir, err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".goto-update-") {
			t.Errorf("leftover temp file found: %s", entry.Name())
		}
	}
}

func TestUpdateBinary(t *testing.T) {
	t.Run("windows unsupported", func(t *testing.T) {
		msgChan := make(chan core.Message, 10)
		err := core.UpdateBinaryWithOptions(msgChan, "v1.0.0", core.UpdateOptions{
			GOOS:   "windows",
			GOARCH: "amd64",
		})
		close(msgChan)
		if err == nil || !strings.Contains(err.Error(), "not supported on Windows") {
			t.Errorf("expected Windows unsupported error, got: %v", err)
		}
	})

	t.Run("already on latest version", func(t *testing.T) {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			release := core.GitHubRelease{TagName: "v2.0.0"}
			_ = json.NewEncoder(w).Encode(release)
		}))
		defer server.Close()

		msgChan := make(chan core.Message, 10)
		err := core.UpdateBinaryWithOptions(msgChan, "v2.0.0", core.UpdateOptions{
			APIBaseURL: server.URL,
			HTTPClient: server.Client(),
			GOOS:       "linux",
			GOARCH:     "amd64",
		})
		msgs := collectMessages(msgChan)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		foundUpToDate := false
		for _, m := range msgs {
			if strings.Contains(m.Content, "already using the latest version") {
				foundUpToDate = true
			}
		}
		if !foundUpToDate {
			t.Errorf("expected up-to-date message, got: %+v", msgs)
		}
	})

	t.Run("atomic replacement with valid sha256 digest", func(t *testing.T) {
		tmpDir := t.TempDir()
		fakeExe := filepath.Join(tmpDir, "goto")
		if err := os.WriteFile(fakeExe, []byte("old-binary"), 0755); err != nil {
			t.Fatalf("failed to create fake executable: %v", err)
		}

		newBinary := []byte("new-binary-v2.0.0")
		var serverURL string
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/release":
				release := core.GitHubRelease{
					TagName: "v2.0.0",
					Assets: []core.GitHubAsset{
						{
							Name:               "goto-linux-amd64",
							BrowserDownloadURL: serverURL + "/binary",
							Digest:             sha256Digest(newBinary),
						},
					},
				}
				_ = json.NewEncoder(w).Encode(release)
			case "/binary":
				_, _ = w.Write(newBinary)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer server.Close()
		serverURL = server.URL

		msgChan := make(chan core.Message, 20)
		err := core.UpdateBinaryWithOptions(msgChan, "v1.0.0", core.UpdateOptions{
			APIBaseURL:     server.URL + "/release",
			HTTPClient:     server.Client(),
			ExecutablePath: fakeExe,
			GOOS:           "linux",
			GOARCH:         "amd64",
		})
		msgs := collectMessages(msgChan)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		got, err := os.ReadFile(fakeExe)
		if err != nil {
			t.Fatalf("failed to read updated binary: %v", err)
		}
		if string(got) != string(newBinary) {
			t.Errorf("binary content = %q; want %q", got, newBinary)
		}

		info, err := os.Stat(fakeExe)
		if err != nil {
			t.Fatalf("failed to stat updated binary: %v", err)
		}
		if info.Mode().Perm() != 0700 {
			t.Errorf("binary permissions = %o; want 0700", info.Mode().Perm())
		}

		assertNoTempArtifacts(t, tmpDir)

		hasSuccess := false
		for _, m := range msgs {
			if m.Level == core.Success && strings.Contains(m.Content, "Successfully updated") {
				hasSuccess = true
			}
		}
		if !hasSuccess {
			t.Errorf("expected Success message, got: %+v", msgs)
		}
	})

	t.Run("empty digest emits warning and still updates", func(t *testing.T) {
		tmpDir := t.TempDir()
		fakeExe := filepath.Join(tmpDir, "goto")
		if err := os.WriteFile(fakeExe, []byte("old-binary"), 0755); err != nil {
			t.Fatalf("failed to create fake executable: %v", err)
		}

		newBinary := []byte("unsigned-binary-v2.0.0")
		var serverURL string
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/release":
				release := core.GitHubRelease{
					TagName: "v2.0.0",
					Assets: []core.GitHubAsset{
						{
							Name:               "goto-linux-amd64",
							BrowserDownloadURL: serverURL + "/binary",
							Digest:             "",
						},
					},
				}
				_ = json.NewEncoder(w).Encode(release)
			case "/binary":
				_, _ = w.Write(newBinary)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer server.Close()
		serverURL = server.URL

		msgChan := make(chan core.Message, 20)
		err := core.UpdateBinaryWithOptions(msgChan, "v1.0.0", core.UpdateOptions{
			APIBaseURL:     server.URL + "/release",
			HTTPClient:     server.Client(),
			ExecutablePath: fakeExe,
			GOOS:           "linux",
			GOARCH:         "amd64",
		})
		msgs := collectMessages(msgChan)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		got, err := os.ReadFile(fakeExe)
		if err != nil {
			t.Fatalf("failed to read updated binary: %v", err)
		}
		if string(got) != string(newBinary) {
			t.Errorf("binary content = %q; want %q", got, newBinary)
		}

		hasWarning := false
		for _, m := range msgs {
			if m.Level == core.Warning {
				hasWarning = true
			}
		}
		if !hasWarning {
			t.Errorf("expected Warning message when digest is empty, got: %+v", msgs)
		}
		assertNoTempArtifacts(t, tmpDir)
	})

	t.Run("checksum mismatch aborts without modifying binary", func(t *testing.T) {
		tmpDir := t.TempDir()
		fakeExe := filepath.Join(tmpDir, "goto")
		original := []byte("original-binary")
		if err := os.WriteFile(fakeExe, original, 0755); err != nil {
			t.Fatalf("failed to create fake executable: %v", err)
		}

		var serverURL string
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/release":
				release := core.GitHubRelease{
					TagName: "v2.0.0",
					Assets: []core.GitHubAsset{
						{
							Name:               "goto-linux-amd64",
							BrowserDownloadURL: serverURL + "/binary",
							Digest:             "sha256:0000000000000000000000000000000000000000000000000000000000000000",
						},
					},
				}
				_ = json.NewEncoder(w).Encode(release)
			case "/binary":
				_, _ = w.Write([]byte("tampered-binary"))
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer server.Close()
		serverURL = server.URL

		msgChan := make(chan core.Message, 20)
		err := core.UpdateBinaryWithOptions(msgChan, "v1.0.0", core.UpdateOptions{
			APIBaseURL:     server.URL + "/release",
			HTTPClient:     server.Client(),
			ExecutablePath: fakeExe,
			GOOS:           "linux",
			GOARCH:         "amd64",
		})
		close(msgChan)
		if err == nil || !strings.Contains(err.Error(), "checksum verification failed") {
			t.Fatalf("expected checksum verification error, got: %v", err)
		}

		got, _ := os.ReadFile(fakeExe)
		if string(got) != string(original) {
			t.Errorf("original binary was modified on checksum failure: got %q", got)
		}
		assertNoTempArtifacts(t, tmpDir)
	})

	t.Run("non-HTTPS asset URL rejected without modifying binary", func(t *testing.T) {
		tmpDir := t.TempDir()
		fakeExe := filepath.Join(tmpDir, "goto")
		original := []byte("original-binary")
		if err := os.WriteFile(fakeExe, original, 0755); err != nil {
			t.Fatalf("failed to create fake executable: %v", err)
		}

		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			release := core.GitHubRelease{
				TagName: "v2.0.0",
				Assets: []core.GitHubAsset{
					{
						Name:               "goto-linux-amd64",
						BrowserDownloadURL: "http://example.com/goto-linux-amd64",
					},
				},
			}
			_ = json.NewEncoder(w).Encode(release)
		}))
		defer server.Close()

		msgChan := make(chan core.Message, 20)
		err := core.UpdateBinaryWithOptions(msgChan, "v1.0.0", core.UpdateOptions{
			APIBaseURL:     server.URL,
			HTTPClient:     server.Client(),
			ExecutablePath: fakeExe,
			GOOS:           "linux",
			GOARCH:         "amd64",
		})
		close(msgChan)
		if err == nil || !strings.Contains(err.Error(), "must use https") {
			t.Fatalf("expected HTTPS error, got: %v", err)
		}

		got, _ := os.ReadFile(fakeExe)
		if string(got) != string(original) {
			t.Errorf("original binary was modified on HTTPS rejection: got %q", got)
		}
		assertNoTempArtifacts(t, tmpDir)
	})

	t.Run("missing platform asset", func(t *testing.T) {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			release := core.GitHubRelease{
				TagName: "v2.0.0",
				Assets: []core.GitHubAsset{
					{Name: "goto-darwin-arm64", BrowserDownloadURL: "https://example.com/goto-darwin-arm64"},
				},
			}
			_ = json.NewEncoder(w).Encode(release)
		}))
		defer server.Close()

		msgChan := make(chan core.Message, 10)
		err := core.UpdateBinaryWithOptions(msgChan, "v1.0.0", core.UpdateOptions{
			APIBaseURL: server.URL,
			HTTPClient: server.Client(),
			GOOS:       "linux",
			GOARCH:     "amd64",
		})
		close(msgChan)
		if err == nil || !strings.Contains(err.Error(), "failed to find suitable binary") {
			t.Errorf("expected missing asset error, got: %v", err)
		}
	})

	t.Run("default platform and executable resolution on already up to date", func(t *testing.T) {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			release := core.GitHubRelease{TagName: "v1.0.0"}
			_ = json.NewEncoder(w).Encode(release)
		}))
		defer server.Close()

		msgChan := make(chan core.Message, 10)
		err := core.UpdateBinaryWithOptions(msgChan, "v1.0.0", core.UpdateOptions{
			APIBaseURL: server.URL,
			HTTPClient: server.Client(),
		})
		close(msgChan)
		if err != nil {
			t.Fatalf("expected nil when already up to date, got: %v", err)
		}
	})

	t.Run("download failure when asset returns 500", func(t *testing.T) {
		tmpDir := t.TempDir()
		fakeExe := filepath.Join(tmpDir, "goto")
		if err := os.WriteFile(fakeExe, []byte("old"), 0700); err != nil {
			t.Fatal(err)
		}

		var serverURL string
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/download/goto-linux-amd64" {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			release := core.GitHubRelease{
				TagName: "v2.0.0",
				Assets: []core.GitHubAsset{
					{Name: "goto-linux-amd64", BrowserDownloadURL: serverURL + "/download/goto-linux-amd64"},
				},
			}
			_ = json.NewEncoder(w).Encode(release)
		}))
		defer server.Close()
		serverURL = server.URL

		msgChan := make(chan core.Message, 10)
		err := core.UpdateBinaryWithOptions(msgChan, "v1.0.0", core.UpdateOptions{
			APIBaseURL:     server.URL,
			HTTPClient:     server.Client(),
			ExecutablePath: fakeExe,
			GOOS:           "linux",
			GOARCH:         "amd64",
		})
		close(msgChan)
		if err == nil || !strings.Contains(err.Error(), "failed to download") {
			t.Errorf("expected download failure error, got: %v", err)
		}
		assertNoTempArtifacts(t, tmpDir)
	})

	t.Run("non-existent executable path fails EvalSymlinks", func(t *testing.T) {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			release := core.GitHubRelease{
				TagName: "v2.0.0",
				Assets: []core.GitHubAsset{
					{Name: "goto-linux-amd64", BrowserDownloadURL: "https://example.com/goto-linux-amd64"},
				},
			}
			_ = json.NewEncoder(w).Encode(release)
		}))
		defer server.Close()

		msgChan := make(chan core.Message, 10)
		err := core.UpdateBinaryWithOptions(msgChan, "v1.0.0", core.UpdateOptions{
			APIBaseURL:     server.URL,
			HTTPClient:     server.Client(),
			ExecutablePath: filepath.Join(t.TempDir(), "does-not-exist"),
			GOOS:           "linux",
			GOARCH:         "amd64",
		})
		close(msgChan)
		if err == nil {
			t.Error("expected error for non-existent executable path")
		}
	})

	t.Run("DownloadFileWithClient nil client rejects non-HTTPS", func(t *testing.T) {
		err := core.DownloadFileWithClient(filepath.Join(t.TempDir(), "out"), "http://127.0.0.1/bin", nil)
		if err == nil || !strings.Contains(err.Error(), "must use https") {
			t.Errorf("expected HTTPS error, got: %v", err)
		}
	})

	t.Run("GetLatestReleaseWithOptions rejects unreachable host", func(t *testing.T) {
		_, err := core.GetLatestReleaseWithOptions(core.UpdateOptions{
			APIBaseURL: "http://127.0.0.1:1",
		})
		if err == nil {
			t.Error("expected error for unreachable API server")
		}
	})
}

func TestGitHubTypes(t *testing.T) {
	asset := core.GitHubAsset{
		Name:               "test-asset",
		BrowserDownloadURL: "https://example.com/asset",
		Digest:             "sha256:abc123",
	}

	if asset.Name != "test-asset" {
		t.Errorf("asset name = %q; want %q", asset.Name, "test-asset")
	}

	release := core.GitHubRelease{
		TagName: "v1.0.0",
		Assets:  []core.GitHubAsset{asset},
	}

	if release.TagName != "v1.0.0" {
		t.Errorf("release tag = %q; want %q", release.TagName, "v1.0.0")
	}

	if len(release.Assets) != 1 {
		t.Errorf("assets count = %d; want 1", len(release.Assets))
	}
}
