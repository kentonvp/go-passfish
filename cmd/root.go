/*
Copyright © 2024 Kenton Van Peursem <kentonvp@gmail.com>
*/
package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"passfish/internal/config"
	"passfish/internal/ui"
	"passfish/internal/vault"
	"path/filepath"

	"github.com/spf13/cobra"
)

const AppName = "passfish"
const Version = "0.1.0"

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:           AppName,
	Short:         "CLI Password Manager",
	Version:       Version,
	SilenceErrors: true,
	// Flags are parsed by now, so only runtime errors skip the usage text.
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		cmd.SilenceUsage = true
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig()
		if err != nil {
			return err
		}
		ui.Info("%s %s", ui.Faint("Config  "), cfgFile)
		ui.Info("%s %s", ui.Faint("Database"), cfg.DbPath)
		return nil
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	log.SetFlags(0)
	log.SetOutput(ui.LogWriter())

	err := rootCmd.Execute()
	if errors.Is(err, ui.ErrCancelled) {
		os.Exit(130)
	}
	if err != nil {
		ui.Error(err)
		os.Exit(1)
	}
}

func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	defaultCfgFile := filepath.Join(home, ".config", AppName, AppName+".yaml")
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", defaultCfgFile, "config file")
}

// Commands load the config when they run, not in init(), because --config is
// only parsed once Execute starts.
func loadConfig() (*config.Config, error) {
	cfg, err := config.New(cfgFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("no config file at %s, run `%s init` to create one", cfgFile, AppName)
	}
	if err != nil {
		return nil, fmt.Errorf("reading config file %s: %w", cfgFile, err)
	}
	return cfg, nil
}

func openVault() (*vault.Vault, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}
	return vault.Open(cfg.DbPath)
}
