package cmd

import (
	"errors"
	"fmt"
	"os"
	"passfish/internal/database"
)

func readVerifiedPassphrase(db *database.Db) (string, error) {
	passphrase, found := os.LookupEnv("PASSFISH_PASSPHRASE")
	if !found {
		var err error
		if passphrase, err = readPasswordInput("Enter the passphrase: "); err != nil {
			return "", err
		}
		fmt.Println()
	}

	err := db.VerifyPassphrase(passphrase)
	switch {
	case errors.Is(err, database.ErrNoPassphrase):
		return "", fmt.Errorf("❌ No passphrase set, run `%s init` first", AppName)
	case errors.Is(err, database.ErrWrongPassphrase):
		return "", errors.New("❌ Incorrect passphrase")
	case err != nil:
		return "", err
	}
	return passphrase, nil
}
