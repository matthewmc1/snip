package cmd

import (
	"fmt"
	"snip/internal/storage"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [category] [text]",
	Short: "Add a snippet entry",
	Long:  `Add a snippet entry to the current week. Categories: outcomes, code, project, blockers`,
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		category := args[0]
		text := args[1]

		store := storage.NewStore()
		if err := store.AddEntry(category, text); err != nil {
			return err
		}

		fmt.Printf("Added to %s: %s\n", category, text)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
