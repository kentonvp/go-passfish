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
	switch {
	case errors.Is(err, database.ErrNoPassphrase):
		return nil, fmt.Errorf("❌ No passphrase set, run `%s init` first", AppName)
	case errors.Is(err, database.ErrWrongPassphrase):
		return nil, errors.New("❌ Incorrect passphrase")
	case err != nil:
		return nil, err
	}
	return key, nil
}
