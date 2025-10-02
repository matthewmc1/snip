package cmd

import (
	"fmt"
	"snip/internal/export"
	"snip/internal/storage"

	"github.com/spf13/cobra"
)

var (
	saveExport bool
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export snippets as email",
	Long:  `Export the current week's snippets as a formatted email.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		store := storage.NewStore()
		snippets, err := store.GetCurrentWeek()
		if err != nil {
			return err
		}

		email := export.GenerateEmail(snippets)
		fmt.Println(email)

		if saveExport {
			if err := store.SaveExport(email); err != nil {
				return fmt.Errorf("failed to save export: %w", err)
			}
			fmt.Println("\n✓ Export saved to ~/.snip/exports/")
		}

		return nil
	},
}

func init() {
	exportCmd.Flags().BoolVarP(&saveExport, "save", "s", false, "Save export to file and mark week as exported")
	rootCmd.AddCommand(exportCmd)
}
