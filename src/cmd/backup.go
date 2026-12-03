package cmd

import (
	"fmt"
	"goto/src/core"
	"goto/src/utils"

	"github.com/spf13/cobra"
)

// BackupCmd represents the backup command
var BackupCmd = &cobra.Command{
	Use:   "backup",
	Short: "Do a backup of the goto-paths file",
	Example: `
# Format: goto backup [ -t ] [ -o path ]

# Made a backup of goto-paths in the config directory
goto backup

# If you want to specify the output path
goto backup -o /the/path/file.json.backup
`,
	Args: cobra.ExactArgs(0),
	Run:  runBackup,
}

func runBackup(cmd *cobra.Command, _ []string) {

	output, err := cmd.Flags().GetString("output")
	cobra.CheckErr(err)
	if output == "" {
		output = utils.GetDefaultBackupFilePath()
	}

	cobra.CheckErr(core.BackupGPaths(output, TemporalFlagPassed(cmd)))
	fmt.Printf("Backup complete from %s\n", utils.GetFilePath(TemporalFlagPassed(cmd)))
}

func init() {
	RootCmd.AddCommand(BackupCmd)

	//Flags
	BackupCmd.Flags().StringP("output", "o", "", "The backup destination path (defaults to <configDir>/goto-paths.json.backup)")
}
