package cmd

import (
	"fmt"
	"goto/src/core"

	"github.com/spf13/cobra"
)

var SearchCmd = &cobra.Command{
	Use:     "search-path",
	Aliases: []string{"search", "find-path", "find"},
	Short:   "Search goto-paths in the goto-paths file",
	Example: `
# Format: goto search [ -t ] { -p path | -a abbreviation }
# To search a specific goto-path you can use the Path or the Abbreviation 
goto search --path ~/Documents
goto search --abbv docs
`,
	Args:   cobra.NoArgs,
	PreRun: preRunSearch,
	Run:    runSearch,
}

func preRunSearch(cmd *cobra.Command, _ []string) {
	if cmd.Flags().NFlag() == 0 || cmd.Flags().NFlag() > 2 {
		cobra.CheckErr("you must specify only one flag to find a gpath (Or Path or Abbreviation)")
	}

	if cmd.Flags().NFlag() == 1 && TemporalFlagPassed(cmd) {
		cobra.CheckErr("you must specify one flag to find a gpath (Or Path or Abbreviation)")
	}

	if cmd.Flags().NFlag() == 2 && !TemporalFlagPassed(cmd) {
		cobra.CheckErr("you must specify only one flag to find a gpath (Or Path or Abbreviation)")
	}
}

func runSearch(cmd *cobra.Command, _ []string) {
	path, _ := cmd.Flags().GetString(FlagPath)
	abbv, _ := cmd.Flags().GetString(FlagAbbreviation)

	idx, gp, err := core.SearchPath(path, abbv, TemporalFlagPassed(cmd))
	cobra.CheckErr(err)

	fmt.Printf("%v - %s\n", idx, gp.String())
}

func init() {
	RootCmd.AddCommand(SearchCmd)

	SearchCmd.Flags().StringP(FlagPath, "p", "", "The Path to search")
	SearchCmd.Flags().StringP(FlagAbbreviation, "a", "", "The Abbreviation of the Path")
	SearchCmd.MarkFlagsMutuallyExclusive(FlagPath, FlagAbbreviation)

	_ = SearchCmd.RegisterFlagCompletionFunc(FlagAbbreviation, CompleteAbbreviationFlag)
	_ = SearchCmd.RegisterFlagCompletionFunc(FlagPath, CompleteDirectoryFlag)
}
