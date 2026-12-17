// Package vault holds passfish's business logic. It never reads from or writes
// to the terminal: callers gather input and present results.
package vault

import (
	"errors"
	"passfish/internal/database"
	"passfish/internal/passwords"
)

var (
	ErrNotInitialized     = errors.New("no passphrase set")
	ErrWrongPassphrase    = errors.New("incorrect passphrase")
	ErrLocked             = errors.New("vault is locked")
	ErrNotFound           = errors.New("login not found")
	ErrPassphraseTooShort = errors.New("passphrase must be at least 8 characters")
	ErrEmpty              = errors.New("value cannot be empty")
)

const minPassphraseLength = 8

type Vault struct {
	db  *database.Db
	key []byte
}

func Open(dbPath string) (*Vault, error) {
	db, err := database.New(dbPath)
	if err != nil {
		return nil, err
	}
	return &Vault{db: db}, nil
}

func (v *Vault) Close() error {
	return v.db.Conn.Close()
}

func (v *Vault) Initialized() (bool, error) {
	return v.db.HasPassphrase()
}

func (v *Vault) Initialize(passphrase string) error {
	if err := ValidatePassphrase(passphrase); err != nil {
		return err
	}
	return v.db.SetPassphrase(passphrase)
}

func (v *Vault) Unlock(passphrase string) error {
	key, err := v.db.Unlock(passphrase)
	switch {
	case errors.Is(err, database.ErrNoPassphrase):
		return ErrNotInitialized
	case errors.Is(err, database.ErrWrongPassphrase):
		return ErrWrongPassphrase
	case err != nil:
		return err
	}
	v.key = key
	return nil
}

func ValidatePassphrase(passphrase string) error {
	if len(passphrase) < minPassphraseLength {
		return ErrPassphraseTooShort
	}
	return nil
}

func ValidateRequired(value string) error {
	if value == "" {
		return ErrEmpty
	}
	return nil
}

func GeneratePassword(length int) string {
	return passwords.New(length)
}
