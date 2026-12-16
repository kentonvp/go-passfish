package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

// Db is a database connection.
type Db struct {
	Conn *sql.DB
}

// New creates a new database connection obviously.
func New(dbPath string) (*Db, error) {
	if err := restrictToOwner(dbPath); err != nil {
		return nil, err
	}

	dbConn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	db := Db{
		Conn: dbConn,
	}

	if err := db.CreateTables(); err != nil {
		dbConn.Close()
		return nil, err
	}

	return &db, nil
}

// SQLite gives journal and WAL files the database file's mode, so restricting
// the vault file covers them too.
func restrictToOwner(dbPath string) error {
	f, err := os.OpenFile(dbPath, os.O_RDONLY|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return err
	}
	mode := info.Mode().Perm()
	if mode&0o077 == 0 {
		return nil
	}

	if err := f.Chmod(0o600); err != nil {
		return fmt.Errorf("restricting %s to its owner: %w", dbPath, err)
	}
	log.Printf("⚠️  %s was accessible to other users (mode %#o); restricted it to 0600.", dbPath, mode)
	return nil
}

// Closes the database connection.
func (db *Db) Close() {
	db.Conn.Close()
}

func (db *Db) CreateTables() error {
	if err := db.createCredentialsTable(); err != nil {
		return err
	}

	if err := db.createPassphraseTable(); err != nil {
		return err
	}

	return nil
}
