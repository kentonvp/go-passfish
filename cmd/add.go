package cmd

import (
	"errors"
	"fmt"
	"passfish/internal/clipboard"
	"passfish/internal/ui"
	"passfish/internal/vault"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a login",
	RunE: func(cmd *cobra.Command, args []string) error {
		v, err := openVault()
		if err != nil {
			return err
		}
		defer v.Close()

		if err := unlockVault(v); err != nil {
			return err
		}

		login, err := cmd.Flags().GetString("login")
		if err != nil {
			return err
		}
		if login == "" {
			if login, err = ui.Input("Login", vault.ValidateRequired); err != nil {
				return err
			}
		}
		if err := checkLoginIsNew(v, login); err != nil {
			return err
		}

		username, err := cmd.Flags().GetString("username")
		if err != nil {
			return err
		}
		if username == "" {
			if username, err = ui.Input("Username", vault.ValidateRequired); err != nil {
				return err
			}
		}

		generate, _ := cmd.Flags().GetBool("create")
		passwordLength, _ := cmd.Flags().GetInt("password-length")
		password := ""
		if !generate {
			ui.Hint("  Leave the password empty to generate one.")
			if password, err = ui.NewSecret("Password", nil); err != nil {
				return err
			}
		}
		if password == "" {
			if password, err = vault.GeneratePassword(passwordLength); err != nil {
				return err
			}
		}

		err = v.Add(login, username, password)
		if errors.Is(err, vault.ErrExists) {
			return loginExistsError(login)
		}
		if err != nil {
			return err
		}

		if err := clipboard.Copy(password); err != nil {
			ui.Success("Saved %s", ui.Bold(login))
			ui.Warn("Couldn't copy the password to the clipboard: %v", err)
			return nil
		}
		ui.Success("Saved %s %s", ui.Bold(login), ui.Faint("· password copied to clipboard"))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)

	addCmd.Flags().StringP("login", "l", "", "pass in new login name")
	addCmd.Flags().StringP("username", "u", "", "pass in username")
	addCmd.Flags().BoolP("create", "c", false, "create a secure password automatically")
	addCmd.Flags().IntP("password-length", "N", 16, "length of the password to generate")
}

// checkLoginIsNew fails early, before any password prompt, when the title is
// taken. Add checks again when saving.
func checkLoginIsNew(v *vault.Vault, title string) error {
	_, err := v.Find(title)
	if err == nil {
		return loginExistsError(title)
	}
	if errors.Is(err, vault.ErrNotFound) {
		return nil
	}
	return err
}

func loginExistsError(title string) error {
	return fmt.Errorf("a login named %q already exists", title)
}
