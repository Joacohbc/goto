package cmd

import "github.com/spf13/cobra"

const (
	FlagPath         = "path"
	FlagAbbreviation = "abbv"
	FlagIndex        = "indx"
	FlagTemporal     = "temporal"
)

func FlagPassed(cmd *cobra.Command, key string) bool {
	return cmd.Flags().Changed(key)
}

func TemporalFlagPassed(cmd *cobra.Command) bool {
	return cmd.Flags().Changed(FlagTemporal)
}
