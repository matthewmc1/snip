package cmd

import (
	"github.com/spf13/cobra"
	"snip/internal/tui"
)

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Launch the TUI interface",
	Long:  `Launch the interactive terminal UI for managing snippets.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return tui.Start()
	},
}

func init() {
	rootCmd.AddCommand(tuiCmd)
}
