package database_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"passfish/internal/database"
	"passfish/internal/models"
	"passfish/internal/passwords"
	"path"
	"testing"
)

func mockDbPath() string {
	dir, err := os.MkdirTemp(".", "t_*")
	if err != nil {
		panic(err)
	}
	return path.Join(dir, "test.db")
}

func cleanUp(dir string) {
	os.RemoveAll(dir)
}

const nTestUsers int = 10

func mockDb() (*database.Db, string) {
	dbPath := mockDbPath()
	db, err := database.New(dbPath)
	if err != nil {
		panic(err)
	}

	return db, dbPath
}

func addTestUsers(db *database.Db) {
	for i := 0; i < nTestUsers; i++ {
		if err := db.InsertCredentials(models.BaseCredentials{
			Title:    fmt.Sprintf("loginTitle%d", i),
			Username: fmt.Sprintf("user%d", i),
			Password: "password",
		}); err != nil {
			panic(err)
		}
	}
}

func TestNew(t *testing.T) {
	dbPath := mockDbPath()
	defer cleanUp(path.Dir(dbPath))

	db, err := database.New(dbPath)
	if err != nil {
		t.Error("Expected nil, got an error")
	}
	db.Close()
}

func TestCreateTable(t *testing.T) {
	dbPath := mockDbPath()
	defer cleanUp(path.Dir(dbPath))

	db, _ := database.New(dbPath)
	defer db.Close()

	if err := db.CreateTables(); err != nil {
		t.Error("Expected nil, got an error")
	}
}

func TestInsertCredential(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	creds := models.BaseCredentials{
		Title:    "loginTitle",
		Username: "user1",
		Password: "password",
	}

	if err := db.InsertCredentials(creds); err != nil {
		t.Error("Expected nil, got an error")
	}
}

func TestGetTitles(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	addTestUsers(db)

	titles, err := db.GetTitles()
	if err != nil {
		t.Error("Expected nil, got an error")
	}

	if len(titles) != nTestUsers {
		t.Error("Expected 1, got", len(titles))
	}
}

func TestGetCredentials(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	addTestUsers(db)

	creds, err := db.GetCredentials("loginTitle0")
	if err != nil {
		t.Error("Expected nil, got an error")
	}

	if creds.Base.Username != "user0" {
		t.Error("Expected \"user0\", got ", creds.Base.Username)
	}

	creds, err = db.GetCredentials("loginTitle9")
	if err != nil {
		t.Error("Expected nil, got an error")
	}

	if creds.Base.Username != "user9" {
		t.Error("Expected \"user9\", got ", creds.Base.Username)
	}
}

func TestUpdateCredentials(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	addTestUsers(db)

	// Confirm that the credentials start as lowercase.
	creds, err := db.GetCredentials("loginTitle0")
	if err != nil {
		t.Error("Expected nil, got an error")
	}
	if creds.Base.Username != "user0" {
		t.Error("Expected \"user0\", got ", creds.Base.Username)
	}
	if creds.Base.Password != "password" {
		t.Error("Expected \"password\", got ", creds.Base.Password)
	}

	// Update the \"loginTitle0\" credentials.
	newCreds := models.BaseCredentials{
		Title:    "loginTitle0",
		Username: "USER0",
		Password: "PASSWORD",
	}
	if err := db.UpdateCredentials(newCreds); err != nil {
		t.Error("Expected nil, got an error")
	}

	// Retrieve and check the updated credentials.
	creds, err = db.GetCredentials("loginTitle0")
	if err != nil {
		t.Error("Expected nil, got an error")
	}

	if creds.Base.Username != "USER0" {
		t.Error("Expected \"USER0\", got ", creds.Base.Username)
	}
	if creds.Base.Password != "PASSWORD" {
		t.Error("Expected \"PASSWORD\", got ", creds.Base.Password)
	}
}

func TestDeleteCredentials(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	addTestUsers(db)

	// Confirm that the credentials exist.
	creds, err := db.GetCredentials("loginTitle0")
	if err != nil {
		t.Error("Expected nil, got an error")
	}
	if creds.Base.Username != "user0" {
		t.Error("Expected \"user0\", got ", creds.Base.Username)
	}

	// Delete the credentials.
	if err := db.DeleteCredentials("loginTitle0"); err != nil {
		t.Error("Expected nil, got an error")
	}

	// Confirm that the credentials no longer exist.
	_, err = db.GetCredentials("loginTitle0")
	if err == nil {
		t.Error("Expected an error, got nil")
	}
}

func TestNumberOfCredentials(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	addTestUsers(db)

	cnt := db.NumberOfCredentials()
	if cnt != nTestUsers {
		t.Error("Expected", nTestUsers, ", got", cnt)
	}
}

func TestNewCreatesTables(t *testing.T) {
	dbPath := mockDbPath()
	defer cleanUp(path.Dir(dbPath))

	db, err := database.New(dbPath)
	if err != nil {
		t.Fatal("Expected nil, got", err)
	}
	defer db.Close()

	if hasPassphrase, err := db.HasPassphrase(); err != nil || hasPassphrase {
		t.Error("Expected no passphrase, got", hasPassphrase, err)
	}
	if _, err := db.GetTitles(); err != nil {
		t.Error("Expected nil, got", err)
	}
}

func TestSetPassphrase(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	if err := db.SetPassphrase("passphrase"); err != nil {
		t.Error("Expected nil, got", err)
	}
	if hasPassphrase, err := db.HasPassphrase(); err != nil || !hasPassphrase {
		t.Error("Expected a passphrase, got", hasPassphrase, err)
	}
}

func TestUnlock(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	if err := db.SetPassphrase("passphrase"); err != nil {
		t.Fatal("Expected nil, got", err)
	}

	key, err := db.Unlock("passphrase")
	if err != nil {
		t.Fatal("Expected nil, got", err)
	}
	again, err := db.Unlock("passphrase")
	if err != nil {
		t.Fatal("Expected nil, got", err)
	}
	if !bytes.Equal(key, again) {
		t.Error("Expected Unlock to return the same key each time")
	}
}

func TestUnlockWrongPassphrase(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	if err := db.SetPassphrase("passphrase"); err != nil {
		t.Fatal("Expected nil, got", err)
	}

	if _, err := db.Unlock("wrongpass"); !errors.Is(err, database.ErrWrongPassphrase) {
		t.Error("Expected ErrWrongPassphrase, got", err)
	}
}

func TestUnlockPassphraseNotSet(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	if _, err := db.Unlock("passphrase"); !errors.Is(err, database.ErrNoPassphrase) {
		t.Error("Expected ErrNoPassphrase, got", err)
	}
}

func TestSetPassphraseMulti(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	if err := db.SetPassphrase("passphrase"); err != nil {
		t.Fatal("Expected nil, got", err)
	}

	if err := db.SetPassphrase("passphrase"); !errors.Is(err, database.ErrPassphraseExists) {
		t.Error("Expected ErrPassphraseExists, got", err)
	}
}

func TestVaultKeyTableHoldsOneRow(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	if err := db.SetPassphrase("passphrase"); err != nil {
		t.Fatal("Expected nil, got", err)
	}

	if _, err := db.Conn.Exec(`insert into vault_key (id, salt, kdf_time, kdf_memory, kdf_threads, key_check)
		select 2, salt, kdf_time, kdf_memory, kdf_threads, key_check from vault_key;`); err == nil {
		t.Error("Expected a constraint error, got nil")
	}
}

func TestSetPassphraseStoresSaltAndParams(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	if err := db.SetPassphrase("passphrase"); err != nil {
		t.Fatal("Expected nil, got", err)
	}

	salt, params, _ := readVaultKey(t, db)
	if len(salt) != passwords.SaltSize {
		t.Errorf("Expected a %d-byte salt, got %d bytes", passwords.SaltSize, len(salt))
	}
	if params != passwords.DefaultKDFParams {
		t.Errorf("Expected %+v, got %+v", passwords.DefaultKDFParams, params)
	}
}

func TestVaultDoesNotStoreThePassphrase(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	if err := db.SetPassphrase("passphrase"); err != nil {
		t.Fatal("Expected nil, got", err)
	}

	salt, params, keyCheck := readVaultKey(t, db)
	decrypted, err := passwords.Decrypt(keyCheck, passwords.DeriveKey("passphrase", salt, params))
	if err != nil {
		t.Fatal("Expected the key check to decrypt, got", err)
	}
	if decrypted == "passphrase" {
		t.Error("Expected the key check not to hold the passphrase")
	}
}

func readVaultKey(t *testing.T, db *database.Db) ([]byte, passwords.KDFParams, string) {
	t.Helper()
	var (
		salt     []byte
		params   passwords.KDFParams
		keyCheck string
	)
	if err := db.Conn.QueryRow("select salt, kdf_time, kdf_memory, kdf_threads, key_check from vault_key;").
		Scan(&salt, &params.Time, &params.Memory, &params.Threads, &keyCheck); err != nil {
		t.Fatal(err)
	}
	return salt, params, keyCheck
}
