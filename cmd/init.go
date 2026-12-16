package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"passfish/internal/config"
	"passfish/internal/ui"
	"passfish/internal/vault"
	"path/filepath"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize the password manager",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := createConfigIfMissing(); err != nil {
			return err
		}

		cfg, err := loadConfig()
		if err != nil {
			return err
		}

		v, err := vault.Open(cfg.DbPath)
		if err != nil {
			return err
		}
		defer v.Close()

		initialized, err := v.Initialized()
		if err != nil {
			return err
		}
		if initialized {
			ui.Info("passfish is already initialized.")
		} else {
			if err := initPassphrase(v); err != nil {
				return err
			}
			ui.Success("Passphrase set")
		}

		if cfg.LegacyPassphrase != "" {
			ui.Warn("%s still holds dbPassphrase in plain text. passfish no longer reads it, so delete that line.", cfgFile)
		}
		return nil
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
	ui.Success("Created config %s %s", cfgPath, ui.Faint("· database "+dbPath))
	return nil
}

func initPassphrase(v *vault.Vault) error {
	passphrase, err := promptNewPassphrase()
	if err != nil {
		return err
	}
	return v.Initialize(passphrase)
}

func promptNewPassphrase() (string, error) {
	for {
		passphrase, err := readPasswordInput("Insert a passphrase, this should be *extra* secret: ")
		fmt.Println()
		if err != nil {
			return "", err
		}
		if vault.ValidatePassphrase(passphrase) != nil {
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
