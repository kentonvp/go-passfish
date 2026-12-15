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

func (db *Db) createPassphraseTable() error {
	sqlStmt := `
	create table if not exists passphrase (
		id integer primary key check (id = 1),
		passphrase blob not null
	);
	`
	_, err := db.Conn.Exec(sqlStmt)
	return err
}

func (db *Db) SetPassphrase(passphrase string) error {
	_, err := db.GetPassphrase()
	if err == nil {
		return ErrPassphraseExists
	}
	if !errors.Is(err, ErrNoPassphrase) {
		return err
	}

	if err := db.checkDecryptsSavedCredentials(passphrase); err != nil {
		return err
	}

	sqlStmt := `
	insert into passphrase (id, passphrase) values (1, ?);
	`
	_, err = db.Conn.Exec(sqlStmt, passwords.Encrypt(passphrase, passphrase))
	return err
}

func (db *Db) VerifyPassphrase(passphrase string) error {
	encrypted, err := db.GetPassphrase()
	if err != nil {
		return err
	}

	decrypted, err := passwords.Decrypt(encrypted, passphrase)
	if err != nil || decrypted != passphrase {
		return ErrWrongPassphrase
	}
	return nil
}

func (db *Db) GetPassphrase() (string, error) {
	sqlStmt := `
	select passphrase from passphrase;
	`
	var encrypted string
	err := db.Conn.QueryRow(sqlStmt).Scan(&encrypted)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNoPassphrase
	}
	return encrypted, err
}

func (db *Db) DeletePassphrase() error {
	sqlStmt := `
	delete from passphrase;
	`
	_, err := db.Conn.Exec(sqlStmt)
	return err
}

// Credentials saved before the passphrase table existed were encrypted with the
// config file's dbPassphrase; accepting any other passphrase would orphan them.
func (db *Db) checkDecryptsSavedCredentials(passphrase string) error {
	sqlStmt := `
	select password from credentials limit 1;
	`
	var encrypted string
	err := db.Conn.QueryRow(sqlStmt).Scan(&encrypted)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	if _, err := passwords.Decrypt(encrypted, passphrase); err != nil {
		return ErrWrongPassphrase
	}
	return nil
}
