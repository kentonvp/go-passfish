package cmd

import (
	"errors"
	"fmt"
	"os"
	"passfish/internal/ui"
	"passfish/internal/vault"
)

func unlockVault(v *vault.Vault) error {
	passphrase, found := os.LookupEnv("PASSFISH_PASSPHRASE")
	if !found {
		var err error
		if passphrase, err = ui.Password("Passphrase"); err != nil {
			return err
		}
	}

	err := v.Unlock(passphrase)
	if errors.Is(err, vault.ErrNotInitialized) {
		return fmt.Errorf("no passphrase set, run `%s init` first", AppName)
	}
	return err
}
