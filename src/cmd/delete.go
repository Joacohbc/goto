package cmd

import (
	"fmt"
	"goto/src/core"

	"github.com/spf13/cobra"
)

const msgPathDeleted = "The path %s (%s) was deleted\n"

// DeleteCmd represents the addGPath command
var DeleteCmd = &cobra.Command{
	Use:     "delete-path",
	Aliases: []string{"del", "delete", "remove-path", "rem", "remove"},
	Short:   "Delete a path from goto-path file",
	Long:    `To use the delete-path command you need to provide a Path, Abbreviation or Index to identify the goto-path to delete`,

	Example: `
# Format : goto delete-path [ -t ] { -p path | -a abbreviation | -i index } 

# To specify the "Path", "Abbreviation" or Index. use:

# Delete the gpath with the path "/home/user/Documents"
goto delete-path --path ~/Documents

# Delete the gpath with the abbreviation "docs"
goto delete-path --abbv docs

# Delete the gpath in the index "2"
goto delete-path --indx 2
`,
	Args: cobra.ExactArgs(0),
	PreRun: func(cmd *cobra.Command, _ []string) {

		/*
			Valid cases:
			- Specify only one flag, to indicate which gpath will be deleted
			- Specify 2 flags, to indicate which gpath will be deleted and the temporary flag

			Invalid cases:
			- 0 flags
			- +2 flags
			- 1 flag that it is the temporary flag
			- 2 flags and one of these it is not the temporary flag
		*/

		//If the number or flags are 0 or more than 2, return an error
		if cmd.Flags().NFlag() == 0 || cmd.Flags().NFlag() > 2 {
			cobra.CheckErr("you must specify only one flag to delete a gpath (Or Path or Abbreviation or Index)")
		}

		if cmd.Flags().NFlag() == 1 && TemporalFlagPassed(cmd) {
			cobra.CheckErr("you must specify one flag to delete a gpath (Or Path or Abbreviation or Index)")
		}

		if cmd.Flags().NFlag() == 2 && !TemporalFlagPassed(cmd) {
			cobra.CheckErr(fmt.Errorf("you must specify only one flag to delete a gpath (Or Path or Abbreviation or Index)"))
		}
	},
	Run: runDelete,
}

func runDelete(cmd *cobra.Command, _ []string) {
	path, _ := cmd.Flags().GetString(FlagPath)
	abbv, _ := cmd.Flags().GetString(FlagAbbreviation)
	indx, _ := cmd.Flags().GetInt(FlagIndex)

	deleted, err := core.DeletePath(path, abbv, indx, TemporalFlagPassed(cmd))
	cobra.CheckErr(err)

	fmt.Printf(msgPathDeleted, deleted.Path, deleted.Abbreviation)
}

func init() {
	RootCmd.AddCommand(DeleteCmd)

	DeleteCmd.Flags().StringP(FlagPath, "p", "", "The Path to delete")
	DeleteCmd.Flags().StringP(FlagAbbreviation, "a", "", "The Abbreviation of the Path")
	DeleteCmd.Flags().IntP(FlagIndex, "i", -1, "The Index of the Path")
	DeleteCmd.MarkFlagsMutuallyExclusive(FlagPath, FlagAbbreviation, FlagIndex)

	_ = DeleteCmd.RegisterFlagCompletionFunc(FlagAbbreviation, CompleteAbbreviationFlag)
	_ = DeleteCmd.RegisterFlagCompletionFunc(FlagPath, CompleteDirectoryFlag)
}
