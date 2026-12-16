package cmd

import (
	"errors"
	"fmt"
	"passfish/internal/ui"
	"passfish/internal/vault"

	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a login",
	RunE: func(cmd *cobra.Command, args []string) error {
		v, err := openVault()
		if err != nil {
			return err
		}
		defer v.Close()

		toRemove, err := cmd.Flags().GetString("login")
		if err != nil {
			return err
		}

		logins, err := v.Logins()
		if err != nil {
			return err
		}
		if len(logins) == 0 {
			return errors.New("no logins to remove")
		}

		for {
			if toRemove == "" {
				if toRemove, err = ui.Input("Remove which login?", vault.ValidateRequired); err != nil {
					return err
				}
			}

			err := v.Remove(toRemove)
			if errors.Is(err, vault.ErrNotFound) {
				matches, err := v.Search(toRemove, 3)
				if err != nil {
					return err
				}
				ui.Error(noLoginNamedError(toRemove, matches))
				toRemove = ""
				continue
			}
			if err != nil {
				return fmt.Errorf("could not remove %q: %w", toRemove, err)
			}
			ui.Success("Removed %s", ui.Bold(toRemove))
			return nil
		}
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)

	removeCmd.Flags().StringP("login", "l", "", "pass in login name to remove")
}
