package core

import (
	"fmt"
	"goto/src/utils"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// InitializeConfig sets up the configuration directory, binary, and shell alias.
func InitializeConfig(msgChan chan<- Message, noCdAlias bool) error {
	notifier := NewNotifier(msgChan)
	goos := runtime.GOOS
	if goos == "windows" {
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
		if err := os.MkdirAll(configDir, 0755); err != nil {
			return fmt.Errorf("failed to create config dir: %w", err)
		}
		notifier.Success("Config directory created.")
	} else {
		notifier.Info("Config directory already exists.")
	}
	return nil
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

	if exePath != targetExe {
		input, err := os.ReadFile(exePath)
		if err != nil {
			return "", err
		}

		err = os.WriteFile(targetExe, input, 0755)
		if err != nil {
			return "", err
		}
		notifier.Success("Copied binary to %s", targetExe)
		return targetExe, nil
	}
	return exePath, nil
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

	aliasContent := fmt.Sprintf(`#!/bin/bash
GOTO_FILE="%s"
#GOTO FUNC
goto() {
    if [ $# -eq 0 ] || [ "$1" = "-" ] || [ "$1" = "--" ] || [ "$1" = "-P" ] || [ "$1" = "-L" ]; then
        command cd "$@"
        return $?
    fi

    OUTPUT=$("$GOTO_FILE" "$@")
    EXIT_CODE=$?

    # If exit code is 2, the program returned a gpath successfully
    if [ "$EXIT_CODE" -eq 2 ]; then
        command cd "$OUTPUT" || return $?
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
    if [ -f "%s/completion.bash" ]; then
        source "%s/completion.bash"
    fi
elif [ -n "${ZSH_VERSION:-}" ]; then
    if [ -f "%s/completion.zsh" ]; then
        source "%s/completion.zsh"
    fi
fi
`, exePath, cdAliasBlock, configDir, configDir, configDir, configDir)

	aliasFile := filepath.Join(configDir, "alias.sh")
	err := os.WriteFile(aliasFile, []byte(aliasContent), 0644)
	if err != nil {
		return "", err
	}
	notifier.Success("Generated %s", aliasFile)
	return aliasFile, nil
}

func configureShell(aliasFile string, notifier *Notifier) error {
	shell := os.Getenv("SHELL")
	var shellRC string
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	if strings.Contains(shell, "zsh") {
		shellRC = filepath.Join(homeDir, ".zshrc")
	} else if strings.Contains(shell, "bash") {
		shellRC = filepath.Join(homeDir, ".bashrc")
	} else if strings.Contains(shell, "fish") {
		shellRC = filepath.Join(homeDir, ".config", "fish", "config.fish")
	} else if strings.Contains(shell, "dash") {
		shellRC = filepath.Join(homeDir, ".profile")
	} else if strings.Contains(shell, "tcsh") {
		shellRC = filepath.Join(homeDir, ".tcshrc")
	} else if strings.Contains(shell, "csh") {
		shellRC = filepath.Join(homeDir, ".cshrc")
	} else if strings.Contains(shell, "ksh") {
		shellRC = filepath.Join(homeDir, ".kshrc")
	} else if strings.HasSuffix(shell, "/sh") || shell == "sh" {
		shellRC = filepath.Join(homeDir, ".profile")
	} else {
		return fmt.Errorf("unsupported shell: %s", shell)
	}

	f, err := os.OpenFile(shellRC, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	content, err := os.ReadFile(shellRC)
	if err != nil {
		return err
	}

	userRC := shellRC
	if homeDir != "" {
		if strings.HasPrefix(shellRC, homeDir) {
			userRC = "~" + strings.TrimPrefix(shellRC, homeDir)
		}
	}

	sourceCmd := fmt.Sprintf("source %s", aliasFile)
	sentinelStart := "# >>> goto initialize >>>"
	sentinelEnd := "# <<< goto initialize <<<"
	sourceBlock := fmt.Sprintf("%s\n# !! Contents within this block are managed by 'goto init' !!\n%s\n%s\n", sentinelStart, sourceCmd, sentinelEnd)

	contentStr := string(content)
	if strings.Contains(contentStr, sentinelStart) && strings.Contains(contentStr, sentinelEnd) {
		// Update the existing sentinel block
		startIndex := strings.Index(contentStr, sentinelStart)
		endIndex := strings.Index(contentStr, sentinelEnd) + len(sentinelEnd)

		if startIndex < endIndex {
			newContent := contentStr[:startIndex] + sourceBlock + contentStr[endIndex:]
			err = os.WriteFile(shellRC, []byte(newContent), 0644)
			if err != nil {
				return err
			}
			notifier.Info("Updated source block in %s", userRC)
			notifier.Success("\nTo activate goto in your current shell session, please run:\n    source %s", userRC)
			return nil
		}
	}

	// Otherwise, append the source block
	// Ensure file ends with a newline before appending to prevent merging lines
	if len(content) > 0 && content[len(content)-1] != '\n' {
		if _, err := f.WriteString("\n"); err != nil {
			return err
		}
	}
	if _, err := f.WriteString(sourceBlock); err != nil {
		return err
	}
	notifier.Success("Added source command block to %s", userRC)
	notifier.Success("\nTo activate goto in your current shell session, please run:\n    source %s", userRC)
	return nil
}
