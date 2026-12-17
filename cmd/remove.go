package cmd

import (
	"errors"
	"fmt"
	"passfish/internal/ui"
	"strings"

	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:   "remove [login]",
	Short: "Remove a login",
	RunE: func(cmd *cobra.Command, args []string) error {
		v, err := openVault()
		if err != nil {
			return err
		}
		defer v.Close()

		filter, err := cmd.Flags().GetString("login")
		if err != nil {
			return err
		}
		if filter == "" {
			filter = strings.Join(args, " ")
		}

		logins, err := v.Logins()
		if err != nil {
			return err
		}
		if len(logins) == 0 {
			return errors.New("no logins to remove")
		}

		title, err := ui.Pick("Remove which login?", loginRows(logins), filter)
		if err != nil {
			return err
		}

		// Piped input never confirms, so scripts keep working as before.
		if ui.InputIsTerminal() {
			confirmed, err := ui.Confirm(fmt.Sprintf("Remove %s?", title))
			if err != nil {
				return err
			}
			if !confirmed {
				ui.Hint("Kept %s", title)
				return nil
			}
		}

		if err := v.Remove(title); err != nil {
			return fmt.Errorf("could not remove %q: %w", title, err)
		}
		ui.Success("Removed %s", ui.Bold(title))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)

	removeCmd.Flags().StringP("login", "l", "", "pass in login name to remove")
}
