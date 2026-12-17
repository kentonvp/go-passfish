package cmd

import (
	"errors"
	"fmt"
	"log"
	"passfish/internal/vault"
	"strings"

	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a login",
	Run: func(cmd *cobra.Command, args []string) {
		v, err := openVault()
		if err != nil {
			log.Fatal(err)
		}
		defer v.Close()

		toRemove, err := cmd.Flags().GetString("login")
		if err != nil {
			log.Fatal(err)
		}

		logins, err := v.Logins()
		if err != nil {
			log.Fatal(err)
		}
		if len(logins) == 0 {
			log.Println("❌", errors.New("no logins to remove"))
			return
		}

		for {
			if toRemove == "" {
				toRemove, err = readStringInput("Enter the login to remove: ")
				if err != nil {
					log.Fatal(err)
				}
			}

			err := v.Remove(toRemove)
			if errors.Is(err, vault.ErrNotFound) {
				log.Printf("❌ could not find login \"%s\"\n", toRemove)
				matches, err := v.Search(toRemove, 3)
				if err != nil {
					log.Fatal(err)
				}
				log.Printf("Did you mean [%s]\n", strings.Join(matches, ", "))

				// Reset to trigger user input again.
				toRemove = ""
				continue
			}
			if err != nil {
				log.Fatalf("❌ Could not remove %q: %v", toRemove, err)
			}
			fmt.Printf("🗑️ Removed %s\n", toRemove)
			return
		}
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)

	removeCmd.Flags().StringP("login", "l", "", "pass in login name to remove")
}
