package database

import (
	"database/sql"
	"errors"
	"passfish/internal/passwords"
)

var (
	ErrNoPassphrase     = errors.New("no passphrase set")
	ErrPassphraseExists = errors.New("a passphrase already exists in the database")
	ErrWrongPassphrase  = errors.New("incorrect passphrase")
)

// keyCheckPlaintext is encrypted under the vault key to verify a passphrase,
// so the vault never holds an encryption of the passphrase itself.
const keyCheckPlaintext = "passfish key check"

type vaultKey struct {
	salt     []byte
	params   passwords.KDFParams
	keyCheck string
}

func (db *Db) createVaultKeyTable() error {
	sqlStmt := `
	create table if not exists vault_key (
		id integer primary key check (id = 1),
		salt blob not null,
		kdf_time integer not null,
		kdf_memory integer not null,
		kdf_threads integer not null,
		key_check blob not null
	);
	`
	_, err := db.Conn.Exec(sqlStmt)
	return err
}

func (db *Db) HasPassphrase() (bool, error) {
	_, err := db.readVaultKey()
	if errors.Is(err, ErrNoPassphrase) {
		return false, nil
	}
	return err == nil, err
}

// SetPassphrase derives the vault key from passphrase with a fresh salt and
// stores what is needed to derive and verify it again.
func (db *Db) SetPassphrase(passphrase string) error {
	hasPassphrase, err := db.HasPassphrase()
	if err != nil {
		return err
	}
	if hasPassphrase {
		return ErrPassphraseExists
	}

	salt := passwords.NewSalt()
	params := passwords.DefaultKDFParams
	key := passwords.DeriveKey(passphrase, salt, params)

	sqlStmt := `
	insert into vault_key (id, salt, kdf_time, kdf_memory, kdf_threads, key_check) values (1, ?, ?, ?, ?, ?);
	`
	_, err = db.Conn.Exec(sqlStmt, salt, params.Time, params.Memory, params.Threads, passwords.Encrypt(keyCheckPlaintext, key))
	return err
}

// Unlock returns the vault key if passphrase is correct.
func (db *Db) Unlock(passphrase string) ([]byte, error) {
	vk, err := db.readVaultKey()
	if err != nil {
		return nil, err
	}

	key := passwords.DeriveKey(passphrase, vk.salt, vk.params)
	if check, err := passwords.Decrypt(vk.keyCheck, key); err != nil || check != keyCheckPlaintext {
		return nil, ErrWrongPassphrase
	}
	return key, nil
}

func (db *Db) readVaultKey() (*vaultKey, error) {
	sqlStmt := `
	select salt, kdf_time, kdf_memory, kdf_threads, key_check from vault_key;
	`
	var vk vaultKey
	err := db.Conn.QueryRow(sqlStmt).Scan(&vk.salt, &vk.params.Time, &vk.params.Memory, &vk.params.Threads, &vk.keyCheck)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoPassphrase
	}
	if err != nil {
		return nil, err
	}
	return &vk, nil
}
