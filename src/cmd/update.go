package cmd

import (
	"fmt"
	"goto/src/core"
	"strings"

	"github.com/spf13/cobra"
)

func resolveUpdateModeArg(cmd *cobra.Command, args []string) string {
	modesFlag, _ := cmd.Flags().GetString("modes")
	if modesFlag != "" {
		return modesFlag
	}
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

func updateModeCompletions(toComplete string) []string {
	var completions []string
	for _, m := range core.UpdateModes {
		longEntry := m.Long + "\t" + m.Description
		shortEntry := m.Short + "\t" + m.Description + " (short)"
		if toComplete == "" || strings.HasPrefix(longEntry, toComplete) {
			completions = append(completions, longEntry)
		}
		if toComplete == "" || strings.HasPrefix(shortEntry, toComplete) {
			completions = append(completions, shortEntry)
		}
	}
	for _, extra := range []string{"show\tShow all modes to update", "list\tList all modes to update"} {
		if toComplete == "" || strings.HasPrefix(extra, toComplete) {
			completions = append(completions, extra)
		}
	}
	return completions
}

var UpdateCmd = &cobra.Command{
	Use:     "update-path",
	Aliases: []string{"upd", "update", "modify-path", "mod"},
	Short:   "Update a path from goto-path file",
	Long: `
To use the update-path command you have 9 modes to update, each mode needs two args,
the first to identify the goto-path and the second specific to what is to be updated.

Modes:
- A "Path" and a new "Path" (path-path)
- A "Path" and a new "Abbreviation" (path-abbv)
- A "Path" and a new "Index" (path-indx)
- A "Abbreviation" and a new "Path" (abbv-path)
- A "Abbreviation" and a new "Abbreviation" (abbv-abbv)
- A "Abbreviation" and a new "Index" (abbv-indx)
- A "Index" and a new "Path" (indx-path)
- A "Index" and a new "Abbreviation" (indx-abbv)
- A "Index" and a new "Index" (indx-indx)
`,
	Example: `
# Format: goto update-path [ -t ] mode { -p path | -a abbreviation | -i index } -n new_value

# Update the home of the user
goto update-path path-path --path /home/myuser --new /home/mynewuser

# "h" the default abbreviation to home directory
goto update-path abbv-path --abbv h --new /home/mynewuser

# The same as:
goto update ap --abbv h --new /home/mynewuser

# Change the abbreviation of the path
goto update-path path-abbv --path /home/myuser --new home

# Or if you want to update the abbreviation of the home
goto update abbv-abbv --abbv h --new home
`,
	Args:   cobra.RangeArgs(0, 1),
	PreRun: preRunUpdate,

	ValidArgsFunction: func(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return updateModeCompletions(toComplete), cobra.ShellCompDirectiveNoFileComp
	},

	Run: runUpdate,
}

func preRunUpdate(cmd *cobra.Command, args []string) {
	modeVal := resolveUpdateModeArg(cmd, args)
	if modeVal == "" {
		cobra.CheckErr("must specify a mode to update")
	}

	if modeVal != "show" && modeVal != "list" && !FlagPassed(cmd, "new") {
		cobra.CheckErr("must specify the new field to update (path/abbreviation/index)")
	}
}

func runUpdate(cmd *cobra.Command, args []string) {
	modeVal := resolveUpdateModeArg(cmd, args)

	if modeVal == "show" || modeVal == "list" {
		for _, m := range core.UpdateModes {
			fmt.Println("Long form:", m.Long, "|", "Short form:", m.Short)
		}
		return
	}

	if modeVal == "" {
		cobra.CheckErr("must specify a mode to update (positional argument or flag --modes / -m)")
	}

	newVal, err := cmd.Flags().GetString("new")
	cobra.CheckErr(err)

	path, _ := cmd.Flags().GetString(FlagPath)
	abbv, _ := cmd.Flags().GetString(FlagAbbreviation)
	indx, _ := cmd.Flags().GetInt(FlagIndex)

	cobra.CheckErr(core.UpdatePath(modeVal, path, abbv, indx, newVal, TemporalFlagPassed(cmd)))
}

func init() {
	RootCmd.AddCommand(UpdateCmd)

	UpdateCmd.Flags().StringP(FlagPath, "p", "", "The Path to update")
	UpdateCmd.Flags().StringP(FlagAbbreviation, "a", "", "The Abbreviation of the Path")
	UpdateCmd.Flags().IntP(FlagIndex, "i", -1, "The Index of the Path")
	UpdateCmd.MarkFlagsMutuallyExclusive(FlagPath, FlagAbbreviation, FlagIndex)

	UpdateCmd.Flags().StringP("new", "n", "", "The new Path, Abbreviation, or Index")
	UpdateCmd.Flags().StringP("modes", "m", "", "Specify the update mode (or use 'show' to list all modes)")

	_ = UpdateCmd.RegisterFlagCompletionFunc(FlagAbbreviation, CompleteAbbreviationFlag)
	_ = UpdateCmd.RegisterFlagCompletionFunc(FlagPath, CompleteDirectoryFlag)

	_ = UpdateCmd.RegisterFlagCompletionFunc("modes", func(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return updateModeCompletions(toComplete), cobra.ShellCompDirectiveNoFileComp
	})

	_ = UpdateCmd.RegisterFlagCompletionFunc("new", func(cmd *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
		mode := resolveUpdateModeArg(cmd, args)
		if mode == "path-path" || mode == "pp" || mode == "abbv-path" || mode == "ap" || mode == "indx-path" || mode == "ip" {
			return nil, cobra.ShellCompDirectiveFilterDirs
		}
		return nil, cobra.ShellCompDirectiveNoFileComp
	})
}
