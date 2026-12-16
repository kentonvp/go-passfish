package cmd

import (
	"errors"
	"fmt"
	"log"
	"passfish/internal/stringutils"
	"strings"

	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a login",
	Run: func(cmd *cobra.Command, args []string) {
		db, err := openDatabase()
		if err != nil {
			log.Fatal(err)
		}
		defer db.Close()

		toRemove, err := cmd.Flags().GetString("login")
		if err != nil {
			log.Fatal(err)
		}

		if db.NumberOfCredentials() == 0 {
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

			cred, err := db.GetCredentials(toRemove)
			if err != nil {
				log.Println("❌", errors.Join(err, fmt.Errorf("could not find login \"%s\"", toRemove)))
				titles, err := db.GetTitles()
				if err != nil {
					log.Fatal(err)
				}
				log.Printf("Did you mean [%s]\n", strings.Join(stringutils.FindTopMatches(titles, toRemove, 3), ", "))

				// Reset to trigger user input again.
				toRemove = ""
				continue
			}

			if err := db.DeleteCredentials(cred.Base.Title); err != nil {
				log.Fatalf("❌ Could not remove %q: %v", cred.Base.Title, err)
			}
			fmt.Printf("🗑️ Removed %s\n", cred.Base.Title)
			return
		}
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)

	removeCmd.Flags().StringP("login", "l", "", "pass in login name to remove")
}
