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
		for vault.ValidateRequired(login) != nil {
			if login, err = readStringInput("Enter Login: "); err != nil {
				return err
			}
			if vault.ValidateRequired(login) != nil {
				ui.Error(errors.New("login cannot be empty"))
			}
		}
		if err := checkLoginIsNew(v, login); err != nil {
			return err
		}

		username, err := cmd.Flags().GetString("username")
		if err != nil {
			return err
		}
		for vault.ValidateRequired(username) != nil {
			if username, err = readStringInput(fmt.Sprintf("Enter a username for %s: ", login)); err != nil {
				return err
			}
			if vault.ValidateRequired(username) != nil {
				ui.Error(errors.New("username cannot be empty"))
			}
		}

		generate, _ := cmd.Flags().GetBool("create")
		passwordLength, _ := cmd.Flags().GetInt("password-length")
		password := ""
		if !generate {
			if password, err = readPasswordInput("Enter Password: "); err != nil {
				return err
			}
			fmt.Println()
			if password != "" {
				confirmation, err := readPasswordInput("Confirm Password: ")
				fmt.Println()
				if err != nil {
					return err
				}
				if password != confirmation {
					return errors.New("passwords do not match")
				}
			}
		}
		if password == "" {
			password = vault.GeneratePassword(passwordLength)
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
