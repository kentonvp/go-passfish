package cmd

import (
	"passfish/internal/ui"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Display added logins",
	RunE: func(cmd *cobra.Command, args []string) error {
		v, err := openVault()
		if err != nil {
			return err
		}
		defer v.Close()

		logins, err := v.Logins()
		if err != nil {
			return err
		}
		if len(logins) == 0 {
			ui.Hint("No logins yet. Add one with `%s add`", AppName)
			return nil
		}

		rows := make([][]string, 0, len(logins))
		for _, login := range logins {
			rows = append(rows, []string{login.Title, login.Username, ui.Ago(login.LastUsed)})
		}
		ui.Info("%s", ui.Table([]string{"LOGIN", "USERNAME", "LAST USED"}, rows))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
