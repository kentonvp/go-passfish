package cmd

import (
	"errors"
	"fmt"
	"os"
	"passfish/internal/vault"
)

func unlockVault(v *vault.Vault) error {
	passphrase, found := os.LookupEnv("PASSFISH_PASSPHRASE")
	if !found {
		var err error
		if passphrase, err = readPasswordInput("Enter the passphrase: "); err != nil {
			return err
		}
		fmt.Println()
	}

	err := v.Unlock(passphrase)
	switch {
	case errors.Is(err, vault.ErrNotInitialized):
		return fmt.Errorf("❌ No passphrase set, run `%s init` first", AppName)
	case errors.Is(err, vault.ErrWrongPassphrase):
		return errors.New("❌ Incorrect passphrase")
	}
	return err
}
