package cmd

import (
	"fmt"
	"passfish/internal/clipboard"
	"passfish/internal/ui"
	"strings"

	"github.com/spf13/cobra"
)

var errNoLogins = fmt.Errorf("no logins yet. Add one with `%s add`", AppName)

var goCmd = &cobra.Command{
	Use:   "go [login]",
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

		title, err := ui.Pick("Copy which login?", loginRows(logins), strings.Join(args, " "))
		if err != nil {
			return err
		}

		if err := unlockVault(v); err != nil {
			return err
		}

		login, password, err := v.Reveal(title)
		if err != nil {
			return err
		}
		if err := clipboard.Copy(password); err != nil {
			return fmt.Errorf("couldn't copy the password to the clipboard: %w", err)
		}
		ui.Success("Copied %s %s", ui.Bold(login.Title), ui.Faint("· user "+login.Username))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(goCmd)
}
