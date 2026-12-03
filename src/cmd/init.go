package cmd

import (
	"fmt"
	"goto/src/core"
	"goto/src/utils"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var InitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize goto configuration and shell alias",
	Long:  `Initialize the .config directory, goto-paths.json, and generate alias.sh. It also adds the alias to your shell configuration.`,
	Args:  cobra.NoArgs,
	Run:   runInit,
}

func writeCompletionFile(targetPath string, generate func(io.Writer) error) error {
	f, err := os.OpenFile(targetPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	if err := generate(f); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func generateCompletions(configDir string) error {
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory for completions: %w", err)
	}

	if err := writeCompletionFile(filepath.Join(configDir, "completion.bash"), func(w io.Writer) error {
		return RootCmd.GenBashCompletionV2(w, true)
	}); err != nil {
		return fmt.Errorf("failed to generate bash completion: %w", err)
	}

	if err := writeCompletionFile(filepath.Join(configDir, "completion.zsh"), RootCmd.GenZshCompletion); err != nil {
		return fmt.Errorf("failed to generate zsh completion: %w", err)
	}

	genFish := func(w io.Writer) error {
		return RootCmd.GenFishCompletion(w, true)
	}
	if err := writeCompletionFile(filepath.Join(configDir, "completion.fish"), genFish); err != nil {
		return fmt.Errorf("failed to generate fish completion: %w", err)
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil
	}

	fishUserCompDir := filepath.Join(homeDir, ".config", "fish", "completions")
	if strings.Contains(os.Getenv("SHELL"), "fish") {
		if err := os.MkdirAll(fishUserCompDir, 0700); err != nil {
			return fmt.Errorf("failed to create fish completions directory: %w", err)
		}
	}

	if _, err := os.Stat(fishUserCompDir); err == nil {
		if err := writeCompletionFile(filepath.Join(fishUserCompDir, "goto.fish"), genFish); err != nil {
			return fmt.Errorf("failed to install user fish completion: %w", err)
		}
	}

	return nil
}

func runInit(cmd *cobra.Command, _ []string) {
	noCdAlias, err := cmd.Flags().GetBool("no-cd-alias")
	cobra.CheckErr(err)

	handler := core.NewMessageHandler(func(msg core.Message) {
		fmt.Println(msg.Content)
	})

	err = core.InitializeConfig(handler.Channel(), noCdAlias)
	handler.CloseAndWait()

	cobra.CheckErr(err)
	cobra.CheckErr(generateCompletions(utils.GetConfigDir()))
}

func init() {
	InitCmd.Flags().Bool("no-cd-alias", false, "Do not generate the 'alias cd=\"goto\"' override in alias.sh")
	RootCmd.AddCommand(InitCmd)
}
