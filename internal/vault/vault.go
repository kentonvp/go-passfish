// Package vault holds passfish's business logic. It never reads from or writes
// to the terminal: callers gather input and present results.
package vault

import (
	"errors"
	"passfish/internal/database"
	"passfish/internal/passwords"
	"strconv"
	"unicode/utf8"
)

var (
	ErrNotInitialized     = errors.New("no passphrase set")
	ErrAlreadyInitialized = errors.New("passphrase already set")
	ErrWrongPassphrase    = errors.New("incorrect passphrase")
	ErrLocked             = errors.New("vault is locked")
	ErrNotFound           = errors.New("login not found")
	ErrExists             = errors.New("login already exists")
	ErrPassphraseTooShort = errors.New("passphrase must be at least " + strconv.Itoa(minPassphraseLength) + " characters")
	ErrEmpty              = errors.New("value cannot be empty")
	ErrInvalidLength      = errors.New("password length must be at least 1")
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
	err := v.db.SetPassphrase(passphrase)
	if errors.Is(err, database.ErrPassphraseExists) {
		return ErrAlreadyInitialized
	}
	return err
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
	if utf8.RuneCountInString(passphrase) < minPassphraseLength {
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

func GeneratePassword(length int) (string, error) {
	if length < 1 {
		return "", ErrInvalidLength
	}
	return passwords.New(length), nil
}
