package core

import (
	"fmt"
	"goto/src/utils"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	sentinelStart = "# >>> goto initialize >>>"
	sentinelEnd   = "# <<< goto initialize <<<"
)

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func InitializeConfig(msgChan chan<- Message, noCdAlias bool) error {
	notifier := NewNotifier(msgChan)
	if runtime.GOOS == "windows" {
		return fmt.Errorf("initialization is not supported on Windows")
	}

	configDir := utils.GetConfigDir()
	if err := ensureConfigDir(configDir, notifier); err != nil {
		return err
	}

	exePath, err := installBinary(configDir, notifier)
	if err != nil {
		return err
	}

	aliasFile, err := generateAliasFile(configDir, exePath, noCdAlias, notifier)
	if err != nil {
		return err
	}

	return configureShell(aliasFile, notifier)
}

func ensureConfigDir(configDir string, notifier *Notifier) error {
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		if err := os.MkdirAll(configDir, 0700); err != nil {
			return fmt.Errorf("failed to create config dir: %w", err)
		}
		notifier.Success("Config directory created.")
		return nil
	}
	notifier.Info("Config directory already exists.")
	return nil
}

func copyFileStream(srcPath, dstPath string, perm os.FileMode) error {
	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.OpenFile(dstPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return err
	}

	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		return err
	}

	return dst.Close()
}

func installBinary(configDir string, notifier *Notifier) (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", err
	}

	exePath, err = filepath.EvalSymlinks(exePath)
	if err != nil {
		return "", err
	}

	targetExe := filepath.Join(configDir, "goto.bin")
	if exePath == targetExe {
		return exePath, nil
	}

	if err := copyFileStream(exePath, targetExe, 0700); err != nil {
		return "", err
	}
	notifier.Success("Copied binary to %s", targetExe)
	return targetExe, nil
}

func generateAliasFile(configDir, exePath string, noCdAlias bool, notifier *Notifier) (string, error) {
	cdAliasBlock := `
# Only alias cd to goto in interactive human terminals (skip agents, CI, and non-TTY shells)
if [ -t 0 ] && [ -t 1 ] && [ "${TERM:-}" != "dumb" ] \
    && [ -z "${GOTO_NO_CD_ALIAS:-}" ] && [ -z "${CI:-}" ] \
    && [ -z "${CLAUDECODE:-}" ] && [ -z "${CURSOR_AGENT:-}" ] \
    && [ -z "${ANTIGRAVITY_AGENT:-}" ] && [ -z "${CODEX:-}" ] \
    && [ -z "${AIDER:-}" ] && [ -z "${OPENCODE:-}" ]; then
    alias cd="goto"
fi
`
	if noCdAlias {
		cdAliasBlock = ""
		notifier.Info("Skipped 'cd' alias generation (--no-cd-alias).")
	}

	quotedExe := shellQuote(exePath)
	quotedBashComp := shellQuote(filepath.Join(configDir, "completion.bash"))
	quotedZshComp := shellQuote(filepath.Join(configDir, "completion.zsh"))

	aliasContent := fmt.Sprintf(`#!/bin/bash
GOTO_FILE=%s
#GOTO FUNC
_goto_cd() {
    if [ -n "${ZSH_VERSION:-}" ]; then
        builtin cd "$@"
    else
        command cd "$@"
    fi
}

goto() {
    if [ $# -eq 0 ] || [ "$1" = "-" ] || [ "$1" = "--" ] || [ "$1" = "-P" ] || [ "$1" = "-L" ]; then
        _goto_cd "$@"
        return $?
    fi

    OUTPUT=$("$GOTO_FILE" "$@")
    EXIT_CODE=$?

    # If exit code is 2, the program returned a gpath successfully
    if [ "$EXIT_CODE" -eq 2 ]; then
        _goto_cd -- "$OUTPUT" || return $?
        if [ -t 1 ]; then
            echo "Go to: $OUTPUT"
        fi
    elif [ "$EXIT_CODE" -eq 1 ]; then
        echo "$OUTPUT"
        return 1
    else
        echo "$OUTPUT"
    fi
}
%salias cdt="goto -t"

# Source shell completions if they exist
if [ -n "${BASH_VERSION:-}" ]; then
    if [ -f %s ]; then
        source %s
    fi
elif [ -n "${ZSH_VERSION:-}" ]; then
    if [ -f %s ]; then
        source %s
    fi
fi
`, quotedExe, cdAliasBlock, quotedBashComp, quotedBashComp, quotedZshComp, quotedZshComp)

	aliasFile := filepath.Join(configDir, "alias.sh")
	if err := os.WriteFile(aliasFile, []byte(aliasContent), 0600); err != nil {
		return "", err
	}
	notifier.Success("Generated %s", aliasFile)
	return aliasFile, nil
}

func resolveShellRC(shell, homeDir string) (string, string, error) {
	switch {
	case strings.Contains(shell, "zsh"):
		return filepath.Join(homeDir, ".zshrc"), "source", nil
	case strings.Contains(shell, "bash"):
		return filepath.Join(homeDir, ".bashrc"), "source", nil
	case strings.Contains(shell, "fish"):
		return filepath.Join(homeDir, ".config", "fish", "config.fish"), "source", nil
	case strings.Contains(shell, "dash"):
		return filepath.Join(homeDir, ".profile"), ".", nil
	case strings.Contains(shell, "tcsh"):
		return filepath.Join(homeDir, ".tcshrc"), "source", nil
	case strings.Contains(shell, "csh"):
		return filepath.Join(homeDir, ".cshrc"), "source", nil
	case strings.Contains(shell, "ksh"):
		return filepath.Join(homeDir, ".kshrc"), ".", nil
	case strings.HasSuffix(shell, "/sh") || shell == "sh":
		return filepath.Join(homeDir, ".profile"), ".", nil
	default:
		return "", "", fmt.Errorf("unsupported shell: %s", shell)
	}
}

func formatDisplayRC(shellRC, homeDir string) string {
	if homeDir != "" && strings.HasPrefix(shellRC, homeDir) {
		return "~" + strings.TrimPrefix(shellRC, homeDir)
	}
	return shellRC
}

func upsertSentinelBlock(existing, sourceBlock string) (string, bool) {
	startIndex := strings.Index(existing, sentinelStart)
	endMarkerIndex := strings.Index(existing, sentinelEnd)
	if startIndex != -1 && endMarkerIndex != -1 && startIndex < endMarkerIndex {
		endIndex := endMarkerIndex + len(sentinelEnd)
		rest := strings.TrimPrefix(existing[endIndex:], "\n")
		return existing[:startIndex] + sourceBlock + rest, true
	}

	if len(existing) > 0 && !strings.HasSuffix(existing, "\n") {
		return existing + "\n" + sourceBlock, false
	}
	return existing + sourceBlock, false
}

func configureShell(aliasFile string, notifier *Notifier) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	shellRC, sourceKeyword, err := resolveShellRC(os.Getenv("SHELL"), homeDir)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(shellRC), 0700); err != nil {
		return err
	}

	perm := os.FileMode(0600)
	var existing string
	if info, err := os.Stat(shellRC); err == nil {
		perm = info.Mode().Perm()
		data, err := os.ReadFile(shellRC)
		if err != nil {
			return err
		}
		existing = string(data)
	} else if !os.IsNotExist(err) {
		return err
	}

	sourceCmd := fmt.Sprintf("%s %s", sourceKeyword, shellQuote(aliasFile))
	sourceBlock := fmt.Sprintf("%s\n# !! Contents within this block are managed by 'goto init' !!\n%s\n%s\n", sentinelStart, sourceCmd, sentinelEnd)

	updatedContent, wasUpdated := upsertSentinelBlock(existing, sourceBlock)
	if err := os.WriteFile(shellRC, []byte(updatedContent), perm); err != nil {
		return err
	}

	userRC := formatDisplayRC(shellRC, homeDir)
	if wasUpdated {
		notifier.Info("Updated source block in %s", userRC)
	} else {
		notifier.Success("Added source command block to %s", userRC)
	}
	notifier.Success("\nTo activate goto in your current shell session, please run:\n    source %s", userRC)
	return nil
}
