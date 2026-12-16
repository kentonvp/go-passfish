package cmd

import (
	"errors"
	"fmt"
	"os"
	"passfish/internal/database"
)

func unlockVault(db *database.Db) ([]byte, error) {
	passphrase, found := os.LookupEnv("PASSFISH_PASSPHRASE")
	if !found {
		var err error
		if passphrase, err = readPasswordInput("Enter the passphrase: "); err != nil {
			return nil, err
		}
		fmt.Println()
	}

	key, err := db.Unlock(passphrase)
	if errors.Is(err, database.ErrLegacyKey) {
		if key, err = db.UpgradeLegacyKey(passphrase); err == nil {
			fmt.Println("🔐 Upgraded the vault to Argon2id key derivation. Older passfish versions can no longer open it.")
		}
	}

	switch {
	case errors.Is(err, database.ErrNoPassphrase):
		return nil, fmt.Errorf("❌ No passphrase set, run `%s init` first", AppName)
	case errors.Is(err, database.ErrWrongPassphrase):
		return nil, errors.New("❌ Incorrect passphrase")
	case err != nil:
		return nil, withRemoveHint(err)
	}
	return key, nil
}

func withRemoveHint(err error) error {
	if errors.Is(err, database.ErrUndecryptableLogins) {
		return fmt.Errorf("❌ %w. Remove them with `%s remove -l <login>`, then try again", err, AppName)
	}
	return err
}
