package cmd

import (
	"fmt"
	"passfish/internal/ui"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search for a login",
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			ui.Hint("No search terms given")
			return nil
		}

		v, err := openVault()
		if err != nil {
			return err
		}
		defer v.Close()

		// if more than 1 arguments then join them
		// and search for the joined string
		var search string
		if len(args) > 1 {
			search = strings.Join(args, " ")
		} else {
			search = args[0]
		}

		start := time.Now()
		top, err := v.Search(search, 5)
		if err != nil {
			return err
		}
		fmt.Printf("🔎 Top Matches (%s)\n", time.Since(start))
		for i, w := range top {
			fmt.Printf("%d | %s\n", i+1, w)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
