package database

import (
	"database/sql"
	"errors"
	"fmt"
	"passfish/internal/passwords"
	"sort"
	"strings"
)

var (
	ErrNoPassphrase        = errors.New("no passphrase set")
	ErrPassphraseExists    = errors.New("a passphrase already exists in the database")
	ErrWrongPassphrase     = errors.New("incorrect passphrase")
	ErrLegacyKey           = errors.New("the vault's key is derived with SHA-256 and must be upgraded")
	ErrUndecryptableLogins = errors.New("some logins do not decrypt with this passphrase")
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

// HasPassphrase reports whether the vault has a passphrase, including one from
// a version that derived the key with SHA-256.
func (db *Db) HasPassphrase() (bool, error) {
	_, err := db.readVaultKey()
	if errors.Is(err, ErrNoPassphrase) {
		_, err = db.legacyPassphrase()
	}
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, ErrNoPassphrase):
		return false, nil
	default:
		return false, err
	}
}

// SetPassphrase sets the passphrase of a vault that has none. Logins saved
// before passfish asked for a passphrase were encrypted under the SHA-256 key
// of the config file's dbPassphrase, so they must decrypt with this
// passphrase's legacy key; they are re-encrypted under the new key.
func (db *Db) SetPassphrase(passphrase string) error {
	hasPassphrase, err := db.HasPassphrase()
	if err != nil {
		return err
	}
	if hasPassphrase {
		return ErrPassphraseExists
	}

	tx, err := db.Conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	saved, undecryptable, err := decryptAll(tx, passwords.LegacyKey(passphrase))
	if err != nil {
		return err
	}
	if len(undecryptable) > 0 && len(saved) == 0 {
		return ErrWrongPassphrase
	}
	if len(undecryptable) > 0 {
		return undecryptableLoginsError(undecryptable)
	}

	if _, err := storeNewKey(tx, passphrase, saved); err != nil {
		return err
	}
	return tx.Commit()
}

// Unlock returns the vault key if passphrase is correct. It returns
// ErrLegacyKey for a vault that needs UpgradeLegacyKey first.
func (db *Db) Unlock(passphrase string) ([]byte, error) {
	vk, err := db.readVaultKey()
	if errors.Is(err, ErrNoPassphrase) {
		if _, err := db.legacyPassphrase(); err != nil {
			return nil, err
		}
		return nil, ErrLegacyKey
	}
	if err != nil {
		return nil, err
	}

	key := passwords.DeriveKey(passphrase, vk.salt, vk.params)
	if check, err := passwords.Decrypt(vk.keyCheck, key); err != nil || check != keyCheckPlaintext {
		return nil, ErrWrongPassphrase
	}
	return key, nil
}

// UpgradeLegacyKey re-encrypts a vault whose key was derived with SHA-256
// under a key derived with Argon2id, and returns the new key. Nothing changes
// unless every saved login decrypts.
func (db *Db) UpgradeLegacyKey(passphrase string) ([]byte, error) {
	encrypted, err := db.legacyPassphrase()
	if err != nil {
		return nil, err
	}
	legacyKey := passwords.LegacyKey(passphrase)
	if decrypted, err := passwords.Decrypt(encrypted, legacyKey); err != nil || decrypted != passphrase {
		return nil, ErrWrongPassphrase
	}

	tx, err := db.Conn.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	saved, undecryptable, err := decryptAll(tx, legacyKey)
	if err != nil {
		return nil, err
	}
	if len(undecryptable) > 0 {
		return nil, undecryptableLoginsError(undecryptable)
	}

	key, err := storeNewKey(tx, passphrase, saved)
	if err != nil {
		return nil, err
	}
	return key, tx.Commit()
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

// Vaults made before Argon2id kept the passphrase in this table, encrypted
// under its own SHA-256 key.
func (db *Db) legacyPassphrase() (string, error) {
	var tables int
	if err := db.Conn.QueryRow(`
	select count(*) from sqlite_master where type = 'table' and name = 'passphrase';
	`).Scan(&tables); err != nil {
		return "", err
	}
	if tables == 0 {
		return "", ErrNoPassphrase
	}

	var encrypted string
	err := db.Conn.QueryRow(`
	select passphrase from passphrase;
	`).Scan(&encrypted)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNoPassphrase
	}
	return encrypted, err
}

// decryptAll returns the saved passwords that decrypt with key, by title, and
// the titles of those that don't.
func decryptAll(tx *sql.Tx, key []byte) (map[string]string, []string, error) {
	rows, err := tx.Query(`
	select title, password from credentials;
	`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	saved := make(map[string]string)
	var undecryptable []string
	for rows.Next() {
		var title, encrypted string
		if err := rows.Scan(&title, &encrypted); err != nil {
			return nil, nil, err
		}
		password, err := passwords.Decrypt(encrypted, key)
		if err != nil {
			undecryptable = append(undecryptable, title)
			continue
		}
		saved[title] = password
	}
	return saved, undecryptable, rows.Err()
}

// storeNewKey derives a key from passphrase with a fresh salt, re-encrypts the
// saved passwords under it, and replaces any legacy passphrase table.
func storeNewKey(tx *sql.Tx, passphrase string, saved map[string]string) ([]byte, error) {
	salt := passwords.NewSalt()
	params := passwords.DefaultKDFParams
	key := passwords.DeriveKey(passphrase, salt, params)

	for title, password := range saved {
		if _, err := tx.Exec(`
		update credentials set password = ? where title = ?;
		`, passwords.Encrypt(password, key), title); err != nil {
			return nil, err
		}
	}

	if _, err := tx.Exec(`
	insert into vault_key (id, salt, kdf_time, kdf_memory, kdf_threads, key_check) values (1, ?, ?, ?, ?, ?);
	`, salt, params.Time, params.Memory, params.Threads, passwords.Encrypt(keyCheckPlaintext, key)); err != nil {
		return nil, err
	}

	if _, err := tx.Exec(`
	drop table if exists passphrase;
	`); err != nil {
		return nil, err
	}
	return key, nil
}

func undecryptableLoginsError(titles []string) error {
	sort.Strings(titles)
	quoted := make([]string, len(titles))
	for i, title := range titles {
		quoted[i] = fmt.Sprintf("%q", title)
	}
	return fmt.Errorf("%w: %s", ErrUndecryptableLogins, strings.Join(quoted, ", "))
}
