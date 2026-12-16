package cmd

import (
	"fmt"
	"log"
	"passfish/internal/clipboard"
	"passfish/internal/vault"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a login",
	Run: func(cmd *cobra.Command, args []string) {
		v, err := openVault()
		if err != nil {
			log.Fatal(err)
		}
		defer v.Close()

		if err := unlockVault(v); err != nil {
			log.Fatal(err)
		}

		login, err := cmd.Flags().GetString("login")
		if err != nil {
			log.Fatal(err)
		}
		for vault.ValidateRequired(login) != nil {
			login, err = readStringInput("Enter Login: ")
			if vault.ValidateRequired(login) != nil {
				log.Print("❌ Login cannot be empty.")
			}
			if err != nil {
				log.Fatal(err)
			}
		}

		// TODO: Check if login already exists. If it does, ask user if they want to overwrite.

		username, err := cmd.Flags().GetString("username")
		if err != nil {
			log.Fatal(err)
		}
		for vault.ValidateRequired(username) != nil {
			username, err = readStringInput(fmt.Sprintf("Enter a username for %s: ", login))
			if err != nil {
				log.Fatal(err)
			}

			if vault.ValidateRequired(username) != nil {
				log.Print("❌ Username cannot be empty.")
			}
		}

		genPassword, _ := cmd.Flags().GetBool("create")
		passwordLength, _ := cmd.Flags().GetInt("password-length")
		password := vault.GeneratePassword(passwordLength)
		if !genPassword {
			password, err = readPasswordInput("Enter Password: ")
			if err != nil {
				log.Fatal(err)
			}
			fmt.Println()
			if password == "" {
				log.Print("Entered empty password, using a generated password instead.")
				password = vault.GeneratePassword(passwordLength)
			} else {
				confirmation, err := readPasswordInput("Confirm Password: ")
				fmt.Println()
				if err != nil {
					log.Fatal(err)
				}

				if password != confirmation {
					log.Fatal("❌ Passwords do not match!!!")
				}
			}
		}

		if err := clipboard.Copy(password); err != nil {
			log.Println("❌ Error copying password to clipboard.")
		} else {
			fmt.Println("Password is copied to 📋...")
		}

		if err := v.Add(login, username, password); err != nil {
			log.Fatal(err)
		}
	},
}

func init() {
	rootCmd.AddCommand(addCmd)

	addCmd.Flags().StringP("login", "l", "", "pass in new login name")
	addCmd.Flags().StringP("username", "u", "", "pass in username")
	addCmd.Flags().BoolP("create", "c", false, "create a secure password automatically")
	addCmd.Flags().IntP("password-length", "N", 16, "length of the password to generate")
}
