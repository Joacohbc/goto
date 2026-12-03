package cmd

import (
	"fmt"
	"goto/src/core"

	"github.com/spf13/cobra"
)

var UpdateBinaryCmd = &cobra.Command{
	Use:   "update-goto",
	Short: "Update goto to the latest version",
	Long:  `Downloads the latest release from GitHub and updates the current binary if a newer version is available.`,
	Run: func(cmd *cobra.Command, args []string) {
		updateBinary()
	},
}

func init() {
	RootCmd.AddCommand(UpdateBinaryCmd)
}

func updateBinary() {
	handler := core.NewMessageHandler(func(msg core.Message) {
		fmt.Print(msg.Content)
	})

	err := core.UpdateBinary(handler.Channel(), VersionGoto)
	handler.CloseAndWait()

	cobra.CheckErr(err)
}
