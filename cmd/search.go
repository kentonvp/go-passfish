package cmd

import (
	"passfish/internal/ui"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search <terms>",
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

		top, err := v.Search(strings.Join(args, " "), 5)
		if err != nil {
			return err
		}
		for i, title := range top {
			ui.Info("%s %s", ui.Faint(strconv.Itoa(i+1)), title)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
