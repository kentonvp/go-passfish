package cmd

import (
	"errors"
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
			passphrase, err := ui.NewSecret("Passphrase", vault.ValidatePassphrase)
			if err != nil {
				return err
			}
			if err := v.Initialize(passphrase); err != nil {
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
