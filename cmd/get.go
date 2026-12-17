package cmd

import (
	"errors"
	"fmt"
	"log"
	"passfish/internal/clipboard"
	"passfish/internal/vault"
	"strings"

	"github.com/spf13/cobra"
)

var goCmd = &cobra.Command{
	Use:   "go",
	Short: "Get a login",
	Run: func(cmd *cobra.Command, args []string) {
		v, err := openVault()
		if err != nil {
			log.Fatal(err)
		}
		defer v.Close()

		var login string = ""
		for {
			if login == "" {
				login, err = readStringInput("Enter the login to copy: ")
				if err != nil {
					log.Fatal(err)
				}
			}

			_, err = v.Find(login)
			if errors.Is(err, vault.ErrNotFound) {
				log.Printf("❌ could not find login \"%s\"\n", login)
				matches, err := v.Search(login, 3)
				if err != nil {
					log.Fatal(err)
				}
				log.Printf("Did you mean %s, or %s\n",
					strings.Join(matches[0:len(matches)-1], ", "),
					matches[len(matches)-1])

				// Reset to trigger user prompt again
				login = ""
				continue
			}
			if err != nil {
				log.Fatal(err)
			}

			if err := unlockVault(v); err != nil {
				log.Fatal(err)
			}

			found, password, err := v.Reveal(login)
			if err != nil {
				log.Fatalf("❌ Could not decrypt %q: %v", login, err)
			}

			clipboard.Copy(password)
			fmt.Printf("Username %s\n", found.Username)
			fmt.Printf("Copied 🔑\n")
			break
		}
	},
}

func init() {
	rootCmd.AddCommand(goCmd)
}
