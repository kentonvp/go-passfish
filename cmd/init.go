package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"passfish/internal/config"
	"passfish/internal/database"
	"path/filepath"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize the password manager",
	Run: func(cmd *cobra.Command, args []string) {
		if err := createConfigIfMissing(); err != nil {
			log.Fatal(err)
		}

		cfg, err := loadConfig()
		if err != nil {
			log.Fatal(err)
		}

		db, err := database.New(cfg.DbPath)
		if err != nil {
			log.Fatal(err)
		}
		defer db.Close()

		hasPassphrase, err := db.HasPassphrase()
		if err != nil {
			log.Fatal(err)
		}
		if hasPassphrase {
			fmt.Println("passfish is already initialized.")
		} else {
			if err := initPassphrase(db); err != nil {
				log.Fatal(err)
			}
			fmt.Println("✅ Passphrase set.")
		}

		if cfg.LegacyPassphrase != "" {
			fmt.Printf("⚠️  %s still holds dbPassphrase in plain text. passfish no longer reads it, so delete that line.\n", cfgFile)
		}
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func createConfigIfMissing() error {
	cfgPath, err := filepath.Abs(cfgFile)
	if err != nil {
		return err
	}
	dir := filepath.Dir(cfgPath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	dbPath := filepath.Join(dir, AppName+".db")
	err = config.CreateConfigFile(cfgPath, dbPath)
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}
	fmt.Printf("Created config file %s using database %s\n", cfgPath, dbPath)
	return nil
}

func initPassphrase(db *database.Db) error {
	passphrase, err := promptNewPassphrase()
	if err != nil {
		return err
	}
	return db.SetPassphrase(passphrase)
}

func promptNewPassphrase() (string, error) {
	for {
		passphrase, err := readPasswordInput("Insert a passphrase, this should be *extra* secret: ")
		fmt.Println()
		if err != nil {
			return "", err
		}
		if len(passphrase) < 8 {
			fmt.Println("Come on... Your passphrase must be at LEAST 8 characters long.")
			continue
		}

		confirmation, err := readPasswordInput("Confirm the passphrase: ")
		fmt.Println()
		if err != nil {
			return "", err
		}
		if passphrase != confirmation {
			fmt.Println("❌ Passphrases do not match, try again.")
			continue
		}
		return passphrase, nil
	}
}
