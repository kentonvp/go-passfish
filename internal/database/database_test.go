package database_test

import (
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

	if _, err := db.GetPassphrase(); !errors.Is(err, database.ErrNoPassphrase) {
		t.Error("Expected ErrNoPassphrase, got", err)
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
}

func TestVerifyPassphrase(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	if err := db.SetPassphrase("passphrase"); err != nil {
		t.Fatal("Expected nil, got", err)
	}

	if err := db.VerifyPassphrase("passphrase"); err != nil {
		t.Error("Expected nil, got", err)
	}
}

func TestVerifyWrongPassphrase(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	if err := db.SetPassphrase("passphrase"); err != nil {
		t.Fatal("Expected nil, got", err)
	}

	if err := db.VerifyPassphrase("wrongpass"); !errors.Is(err, database.ErrWrongPassphrase) {
		t.Error("Expected ErrWrongPassphrase, got", err)
	}
}

func TestVerifyPassphraseNotSet(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	if err := db.VerifyPassphrase("passphrase"); !errors.Is(err, database.ErrNoPassphrase) {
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

func TestPassphraseTableHoldsOneRow(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	if err := db.SetPassphrase("passphrase"); err != nil {
		t.Fatal("Expected nil, got", err)
	}

	if _, err := db.Conn.Exec("insert into passphrase (id, passphrase) values (2, 'x');"); err == nil {
		t.Error("Expected a constraint error, got nil")
	}
}

func TestSetPassphraseMustDecryptSavedCredentials(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	if err := db.InsertCredentials(models.BaseCredentials{
		Title:    "loginTitle",
		Username: "user",
		Password: passwords.Encrypt("secret", "oldpassphrase"),
	}); err != nil {
		t.Fatal(err)
	}

	if err := db.SetPassphrase("newpassphrase"); !errors.Is(err, database.ErrWrongPassphrase) {
		t.Error("Expected ErrWrongPassphrase, got", err)
	}

	if err := db.SetPassphrase("oldpassphrase"); err != nil {
		t.Error("Expected nil, got", err)
	}
}

func TestGetPassphraseEmpty(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	if _, err := db.GetPassphrase(); !errors.Is(err, database.ErrNoPassphrase) {
		t.Error("Expected ErrNoPassphrase, got", err)
	}
}

func TestGetPassphrase(t *testing.T) {
	db, dbPath := mockDb()
	defer cleanUp(path.Dir(dbPath))
	defer db.Close()

	if err := db.SetPassphrase("passphrase"); err != nil {
		t.Fatal("Expected nil, got", err)
	}

	encrypted, err := db.GetPassphrase()
	if err != nil {
		t.Fatal("Expected nil, got", err)
	}
	if encrypted == "passphrase" {
		t.Error("Expected an encrypted password, got \"passphrase\"")
	}
}
