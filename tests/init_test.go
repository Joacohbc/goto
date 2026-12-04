package tests

import (
	"goto/src/core"
	"goto/src/utils"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitializeConfig(t *testing.T) {
	// Setup temp home
	tmpHome, err := os.MkdirTemp("", "goto_test_home")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpHome)

	// Set HOME to tmpHome
	oldHome := os.Getenv("HOME")
	defer os.Setenv("HOME", oldHome)
	os.Setenv("HOME", tmpHome)

	// Unset XDG_CONFIG_HOME to force usage of HOME/.config
	oldXDG := os.Getenv("XDG_CONFIG_HOME")
	defer os.Setenv("XDG_CONFIG_HOME", oldXDG)
	os.Unsetenv("XDG_CONFIG_HOME")

	// Set SHELL to bash
	oldShell := os.Getenv("SHELL")
	defer os.Setenv("SHELL", oldShell)
	os.Setenv("SHELL", "/bin/bash")

	// Create .bashrc
	bashrcPath := filepath.Join(tmpHome, ".bashrc")
	f, err := os.Create(bashrcPath)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()

	// Re-initialize utils to pick up new HOME and restore on cleanup
	defer func() {
		_ = utils.SetupConfigFile()
	}()
	_ = utils.SetupConfigFile()

	// Mock channel
	msgChan := make(chan core.Message, 100)

	// Run Init
	err = core.InitializeConfig(msgChan, false)
	if err != nil {
		t.Errorf("InitializeConfig failed: %v", err)
	}

	// Check if .bashrc was updated
	content, _ := os.ReadFile(bashrcPath)
	if !strings.Contains(string(content), "alias.sh") {
		t.Errorf(".bashrc does not contain source alias command: %s", string(content))
	}

	// Check if alias.sh exists
	expectedAliasPath := filepath.Join(tmpHome, ".config", "goto", "goto-run-testing", "alias.sh")
	if _, err := os.Stat(expectedAliasPath); os.IsNotExist(err) {
		t.Errorf("Alias file not created at %s", expectedAliasPath)
	}

	// Verify alias.sh contains autocompletion logic
	aliasContent, err := os.ReadFile(expectedAliasPath)
	if err != nil {
		t.Fatalf("Failed to read alias.sh: %v", err)
	}
	if !strings.Contains(string(aliasContent), "completion.bash") {
		t.Errorf("alias.sh does not contain completion.bash sourcing: %s", string(aliasContent))
	}
	if !strings.Contains(string(aliasContent), "completion.zsh") {
		t.Errorf("alias.sh does not contain completion.zsh sourcing: %s", string(aliasContent))
	}
}

func TestInitializeConfig_Shells(t *testing.T) {
	shells := []struct {
		shellName   string
		shellPath   string
		rcFilename  string
		expectError bool
		preCreate   bool
		preContent  string
	}{
		{shellName: "zsh", shellPath: "/bin/zsh", rcFilename: ".zshrc", expectError: false, preCreate: true},
		{shellName: "fish", shellPath: "/usr/bin/fish", rcFilename: filepath.Join(".config", "fish", "config.fish"), expectError: false, preCreate: true},
		{shellName: "dash", shellPath: "/bin/dash", rcFilename: ".profile", expectError: false, preCreate: true},
		{shellName: "tcsh", shellPath: "/bin/tcsh", rcFilename: ".tcshrc", expectError: false, preCreate: true},
		{shellName: "csh", shellPath: "/bin/csh", rcFilename: ".cshrc", expectError: false, preCreate: true},
		{shellName: "ksh", shellPath: "/bin/ksh", rcFilename: ".kshrc", expectError: false, preCreate: true},
		{shellName: "sh", shellPath: "/bin/sh", rcFilename: ".profile", expectError: false, preCreate: true},
		{shellName: "unsupported", shellPath: "/bin/unsupported", rcFilename: "", expectError: true, preCreate: false},
		{shellName: "no-newline", shellPath: "/bin/bash", rcFilename: ".bashrc", expectError: false, preCreate: true, preContent: "# existing content without newline"},
		{shellName: "with-newline", shellPath: "/bin/bash", rcFilename: ".bashrc", expectError: false, preCreate: true, preContent: "# existing content with newline\n"},
	}

	for _, tc := range shells {
		t.Run(tc.shellName, func(t *testing.T) {
			tmpHome, err := os.MkdirTemp("", "goto_shell_test_"+tc.shellName)
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(tmpHome)

			oldHome := os.Getenv("HOME")
			defer os.Setenv("HOME", oldHome)
			os.Setenv("HOME", tmpHome)

			oldShell := os.Getenv("SHELL")
			defer os.Setenv("SHELL", oldShell)
			os.Setenv("SHELL", tc.shellPath)

			oldXDG := os.Getenv("XDG_CONFIG_HOME")
			defer os.Setenv("XDG_CONFIG_HOME", oldXDG)
			os.Unsetenv("XDG_CONFIG_HOME")

			defer func() {
				_ = utils.SetupConfigFile()
			}()
			_ = utils.SetupConfigFile()

			rcPath := ""
			if tc.preCreate {
				rcPath = filepath.Join(tmpHome, tc.rcFilename)
				if err := os.MkdirAll(filepath.Dir(rcPath), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(rcPath, []byte(tc.preContent), 0644); err != nil {
					t.Fatal(err)
				}
			}

			msgChan := make(chan core.Message, 100)
			err = core.InitializeConfig(msgChan, false)
			if tc.expectError {
				if err == nil {
					t.Errorf("expected error for shell %s but got nil", tc.shellName)
				}
				return
			}

			if err != nil {
				t.Fatalf("InitializeConfig failed for %s: %v", tc.shellName, err)
			}

			// Verify sentinel block was added
			content, err := os.ReadFile(rcPath)
			if err != nil {
				t.Fatalf("failed to read RC file %s: %v", rcPath, err)
			}

			contentStr := string(content)
			if !strings.Contains(contentStr, "# >>> goto initialize >>>") {
				t.Errorf("RC file %s does not contain sentinel start", rcPath)
			}
			if !strings.Contains(contentStr, "# <<< goto initialize <<<") {
				t.Errorf("RC file %s does not contain sentinel end", rcPath)
			}

			if tc.shellName == "no-newline" {
				if !strings.HasPrefix(contentStr, "# existing content without newline\n") {
					t.Errorf("expected newline before appending block, got: %q", contentStr)
				}
			}

			// Run InitializeConfig a second time to verify the sentinel block gets UPDATED instead of duplicated/appended
			err = core.InitializeConfig(msgChan, false)
			if err != nil {
				t.Fatalf("second InitializeConfig failed for %s: %v", tc.shellName, err)
			}

			contentAfterUpdate, err := os.ReadFile(rcPath)
			if err != nil {
				t.Fatal(err)
			}

			contentAfterUpdateStr := string(contentAfterUpdate)
			if contentAfterUpdateStr != contentStr {
				t.Errorf("second InitializeConfig was not byte-identical for %s:\nbefore: %q\nafter:  %q", tc.shellName, contentStr, contentAfterUpdateStr)
			}
			if strings.Count(contentAfterUpdateStr, "# >>> goto initialize >>>") != 1 {
				t.Errorf("expected exactly 1 sentinel block, got %d", strings.Count(contentAfterUpdateStr, "# >>> goto initialize >>>"))
			}
		})
	}
}

func setupInitTestEnv(t *testing.T) (string, string) {
	t.Helper()

	tmpHome, err := os.MkdirTemp("", "goto_alias_test_home")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(tmpHome) })

	oldHome := os.Getenv("HOME")
	oldXDG := os.Getenv("XDG_CONFIG_HOME")
	oldShell := os.Getenv("SHELL")
	t.Cleanup(func() {
		os.Setenv("HOME", oldHome)
		os.Setenv("XDG_CONFIG_HOME", oldXDG)
		os.Setenv("SHELL", oldShell)
	})

	os.Setenv("HOME", tmpHome)
	os.Unsetenv("XDG_CONFIG_HOME")
	os.Setenv("SHELL", "/bin/bash")

	bashrcPath := filepath.Join(tmpHome, ".bashrc")
	if err := os.WriteFile(bashrcPath, []byte(""), 0644); err != nil {
		t.Fatal(err)
	}

	utils.SetupConfigFile()
	aliasPath := filepath.Join(tmpHome, ".config", "goto", "goto-run-testing", "alias.sh")
	return tmpHome, aliasPath
}

func TestInitializeConfig_NoCdAlias(t *testing.T) {
	_, aliasPath := setupInitTestEnv(t)

	msgChan := make(chan core.Message, 100)
	if err := core.InitializeConfig(msgChan, true); err != nil {
		t.Fatalf("InitializeConfig with noCdAlias=true failed: %v", err)
	}

	contentBytes, err := os.ReadFile(aliasPath)
	if err != nil {
		t.Fatalf("failed to read alias.sh: %v", err)
	}
	content := string(contentBytes)

	if strings.Contains(content, `alias cd="goto"`) {
		t.Errorf("expected alias.sh not to define cd alias when noCdAlias=true, got:\n%s", content)
	}
	if !strings.Contains(content, "goto() {") {
		t.Errorf("expected alias.sh to define goto() function")
	}
	if !strings.Contains(content, `alias cdt="goto -t"`) {
		t.Errorf("expected alias.sh to keep cdt alias")
	}
}

func TestInitializeConfig_AliasScriptBehavior(t *testing.T) {
	tmpHome, aliasPath := setupInitTestEnv(t)

	msgChan := make(chan core.Message, 100)
	if err := core.InitializeConfig(msgChan, false); err != nil {
		t.Fatalf("InitializeConfig failed: %v", err)
	}

	contentBytes, err := os.ReadFile(aliasPath)
	if err != nil {
		t.Fatalf("failed to read alias.sh: %v", err)
	}
	content := string(contentBytes)

	requiredSnippets := []string{
		`OUTPUT=$("$GOTO_FILE" "$@")`,
		`EXIT_CODE=$?`,
		`builtin cd "$@"`,
		`command cd "$@"`,
		`_goto_cd "$@"`,
		`_goto_cd -- "$OUTPUT" || return $?`,
		`[ -t 1 ]`,
		`GOTO_NO_CD_ALIAS`,
		`CLAUDECODE`,
		`CURSOR_AGENT`,
		`ANTIGRAVITY_AGENT`,
		`CODEX`,
		`AIDER`,
		`OPENCODE`,
		`alias cd="goto"`,
	}
	for _, snippet := range requiredSnippets {
		if !strings.Contains(content, snippet) {
			t.Errorf("alias.sh missing expected snippet %q", snippet)
		}
	}

	// Verify shell syntax with bash -n and sh -n
	for _, shBin := range []string{"bash", "sh"} {
		if _, err := exec.LookPath(shBin); err != nil {
			continue
		}
		out, err := exec.Command(shBin, "-n", aliasPath).CombinedOutput()
		if err != nil {
			t.Errorf("%s -n failed on alias.sh: %v\n%s", shBin, err, string(out))
		}
	}

	// Prepare directories with spaces and a mock GOTO_FILE binary
	dirWithSpaces := filepath.Join(tmpHome, "dir with spaces")
	otherDir := filepath.Join(tmpHome, "other")
	if err := os.MkdirAll(dirWithSpaces, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(otherDir, 0755); err != nil {
		t.Fatal(err)
	}

	mockBin := filepath.Join(tmpHome, "mock-goto.sh")
	mockScript := `#!/bin/sh
case "$1" in
    "exit0")
        echo "listed output"
        exit 0
        ;;
    "exit1")
        echo "error output"
        exit 1
        ;;
    "space dir")
        printf '%s\n' "` + dirWithSpaces + `"
        exit 2
        ;;
    *)
        echo "unexpected call: $*"
        exit 1
        ;;
esac
`
	if err := os.WriteFile(mockBin, []byte(mockScript), 0755); err != nil {
		t.Fatal(err)
	}

	t.Run("non-TTY shell does not define cd alias", func(t *testing.T) {
		cmd := exec.Command("bash", "-c", `source "$1"; alias cd 2>/dev/null`, "_", aliasPath)
		if err := cmd.Run(); err == nil {
			t.Errorf("expected alias cd not to be defined in non-TTY shell")
		}
	})

	t.Run("exit 0 propagates status 0 without bug", func(t *testing.T) {
		cmd := exec.Command("bash", "-c", `source "$1"; GOTO_FILE="$2"; out=$(goto exit0); rc=$?; printf '%d:%s' "$rc" "$out"`, "_", aliasPath, mockBin)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("bash failed: %v\n%s", err, string(out))
		}
		if string(out) != "0:listed output" {
			t.Errorf("expected '0:listed output', got %q", string(out))
		}
	})

	t.Run("exit 1 propagates status 1", func(t *testing.T) {
		cmd := exec.Command("bash", "-c", `source "$1"; GOTO_FILE="$2"; out=$(goto exit1); rc=$?; printf '%d:%s' "$rc" "$out"`, "_", aliasPath, mockBin)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("bash failed: %v\n%s", err, string(out))
		}
		if string(out) != "1:error output" {
			t.Errorf("expected '1:error output', got %q", string(out))
		}
	})

	t.Run("exit 2 changes dir with spaces and stays silent without TTY", func(t *testing.T) {
		cmd := exec.Command("bash", "-c", `source "$1"; GOTO_FILE="$2"; out=$(goto "space dir" && pwd); rc=$?; printf '%d:%s' "$rc" "$out"`, "_", aliasPath, mockBin)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("bash failed: %v\n%s", err, string(out))
		}
		expected := "0:" + dirWithSpaces
		if string(out) != expected {
			t.Errorf("expected %q, got %q", expected, string(out))
		}
	})

	t.Run("POSIX cd idioms delegate directly to command cd", func(t *testing.T) {
		script := `
source "$1"
GOTO_FILE="$2"
command cd "$3"
goto
home_pwd=$(pwd)
goto - >/dev/null
back_pwd=$(pwd)
goto -P "$4"
p_pwd=$(pwd)
goto -- "$3"
dash_pwd=$(pwd)
printf '%s|%s|%s|%s' "$home_pwd" "$back_pwd" "$p_pwd" "$dash_pwd"
`
		cmd := exec.Command("bash", "-c", script, "_", aliasPath, mockBin, otherDir, dirWithSpaces)
		cmd.Env = append(os.Environ(), "HOME="+tmpHome)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("bash failed: %v\n%s", err, string(out))
		}
		expected := strings.Join([]string{tmpHome, otherDir, dirWithSpaces, otherDir}, "|")
		if string(out) != expected {
			t.Errorf("expected %q, got %q", expected, string(out))
		}
	})

	t.Run("sourcing twice with cd alias enabled does not recurse", func(t *testing.T) {
		script := `
shopt -s expand_aliases
alias cd="goto"
source "$1"
source "$1"
GOTO_FILE="$2"
goto "space dir"
pwd
`
		cmd := exec.Command("bash", "-c", script, "_", aliasPath, mockBin)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("bash failed: %v\n%s", err, string(out))
		}
		if strings.TrimSpace(string(out)) != dirWithSpaces {
			t.Errorf("expected %q, got %q", dirWithSpaces, strings.TrimSpace(string(out)))
		}
	})

	t.Run("zsh uses builtin cd without command-not-found error", func(t *testing.T) {
		zshPath, err := exec.LookPath("zsh")
		if err != nil {
			t.Skip("zsh not installed")
		}
		script := `
source "$1"
GOTO_FILE="$2"
alias cd="goto"
eval 'cd "space dir"'
pwd
eval 'cd - >/dev/null'
`
		cmd := exec.Command(zshPath, "-f", "-c", script, "_", aliasPath, mockBin)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("zsh failed: %v\n%s", err, string(out))
		}
		if strings.TrimSpace(string(out)) != dirWithSpaces {
			t.Errorf("expected %q, got %q", dirWithSpaces, strings.TrimSpace(string(out)))
		}
	})
}

func TestInitializeConfig_FreshDirAndRC(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmpHome, "custom-xdg"))
	t.Setenv("SHELL", "/bin/bash")

	defer func() {
		_ = utils.SetupConfigFile()
	}()
	_ = utils.SetupConfigFile()

	configDir := utils.GetConfigDir()
	if err := os.RemoveAll(configDir); err != nil {
		t.Fatal(err)
	}

	msgChan := make(chan core.Message, 100)
	if err := core.InitializeConfig(msgChan, true); err != nil {
		t.Fatalf("InitializeConfig on fresh dir/RC failed: %v", err)
	}

	if _, err := os.Stat(filepath.Join(tmpHome, ".bashrc")); err != nil {
		t.Errorf("expected .bashrc to be created: %v", err)
	}
	if _, err := os.Stat(filepath.Join(configDir, "alias.sh")); err != nil {
		t.Errorf("expected alias.sh to be created: %v", err)
	}
}

func TestInitializeConfig_InvertedSentinelsAndBlockedConfigDir(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmpHome, "xdg"))
	t.Setenv("SHELL", "/bin/bash")

	defer func() {
		_ = utils.SetupConfigFile()
	}()
	_ = utils.SetupConfigFile()

	// Inverted sentinels in .bashrc should fall back to appending cleanly
	rcPath := filepath.Join(tmpHome, ".bashrc")
	inverted := "# <<< goto initialize <<<\n# >>> goto initialize >>>\n"
	if err := os.WriteFile(rcPath, []byte(inverted), 0600); err != nil {
		t.Fatal(err)
	}

	msgChan := make(chan core.Message, 100)
	if err := core.InitializeConfig(msgChan, false); err != nil {
		t.Fatalf("InitializeConfig with inverted sentinels failed: %v", err)
	}

	info, err := os.Stat(rcPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("expected RC permissions 0600 preserved, got %o", info.Mode().Perm())
	}

	// Blocked config dir (parent is a regular file) should fail cleanly
	blocker := filepath.Join(tmpHome, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", blocker)
	_ = utils.SetupConfigFile()
	if err := core.InitializeConfig(msgChan, false); err == nil {
		t.Error("expected error when config dir cannot be created under a regular file")
	}
}
