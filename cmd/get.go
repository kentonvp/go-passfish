package cmd

import (
	"errors"
	"fmt"
	"passfish/internal/clipboard"
	"passfish/internal/ui"
	"passfish/internal/vault"
	"strings"

	"github.com/spf13/cobra"
)

var errNoLogins = fmt.Errorf("no logins yet. Add one with `%s add`", AppName)

var goCmd = &cobra.Command{
	Use:   "go",
	Short: "Copy a login's password",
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
			return errNoLogins
		}

		var login string
		for {
			if login, err = ui.Input("Copy which login?", vault.ValidateRequired); err != nil {
				return err
			}
			_, err = v.Find(login)
			if err == nil {
				break
			}
			if !errors.Is(err, vault.ErrNotFound) {
				return err
			}
			matches, err := v.Search(login, 3)
			if err != nil {
				return err
			}
			ui.Error(noLoginNamedError(login, matches))
		}

		if err := unlockVault(v); err != nil {
			return err
		}

		found, password, err := v.Reveal(login)
		if err != nil {
			return err
		}
		if err := clipboard.Copy(password); err != nil {
			return fmt.Errorf("couldn't copy the password to the clipboard: %w", err)
		}
		ui.Success("Copied %s %s", ui.Bold(found.Title), ui.Faint("· user "+found.Username))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(goCmd)
}

func noLoginNamedError(title string, suggestions []string) error {
	if len(suggestions) == 0 {
		return fmt.Errorf("no login named %q", title)
	}
	return fmt.Errorf("no login named %q. Did you mean %s?", title, strings.Join(suggestions, ", "))
}
