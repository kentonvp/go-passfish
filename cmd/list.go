package cmd

import (
	"fmt"
	"passfish/internal/stringutils"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Display added logins",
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

		fmt.Println("🕰️ Displaying logins sorted by most recently accessed.")
		for i, login := range logins {
			fmt.Printf("%3d | %s | %s | %s\n",
				i,
				stringutils.CenterString(login.Title, 20),
				stringutils.CenterString(login.Username, 20),
				login.LastUsed)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
