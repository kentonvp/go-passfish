package cmd

import (
	"fmt"
	"log"
	"passfish/internal/stringutils"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Display added logins",
	Run: func(cmd *cobra.Command, args []string) {
		v, err := openVault()
		if err != nil {
			log.Fatal(err)
		}
		defer v.Close()

		logins, err := v.Logins()
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println("🕰️ Displaying logins sorted by most recently accessed.")
		for i, login := range logins {
			fmt.Printf("%3d | %s | %s | %s\n",
				i,
				stringutils.CenterString(login.Title, 20),
				stringutils.CenterString(login.Username, 20),
				login.LastUsed)
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
