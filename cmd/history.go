package cmd

import (
	"fmt"
	"snip/internal/storage"

	"github.com/spf13/cobra"
)

var historyCmd = &cobra.Command{
	Use:   "history",
	Short: "List all weekly snippet history",
	Long:  `List all weekly snippets including current and archived weeks.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		store := storage.NewStore()
		weeks, err := store.ListHistory()
		if err != nil {
			return err
		}

		if len(weeks) == 0 {
			fmt.Println("No history found.")
			return nil
		}

		fmt.Println("Weekly Snippet History:")
		fmt.Println("=======================\n")

		for _, week := range weeks {
			exportStatus := "❌ Not exported"
			if week.Exported {
				exportStatus = "✓ Exported"
			}

			fmt.Printf("Week %s %d (%s to %s) - %d entries [%s]\n",
				week.Week,
				week.Year,
				week.StartDate.Format("Jan 2"),
				week.EndDate.Format("Jan 2"),
				len(week.Entries),
				exportStatus,
			)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(historyCmd)
}
