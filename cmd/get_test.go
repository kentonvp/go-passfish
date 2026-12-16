package cmd

import (
	"os"
	"passfish/internal/database"
	"passfish/internal/models"
	"passfish/internal/passwords"
	"path/filepath"
	"strings"
	"testing"
)

// fakeClipboard puts a pbcopy on PATH that discards its input, so tests don't
// overwrite the clipboard of whoever runs them.
func fakeClipboard(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pbcopy"), []byte("#!/bin/sh\ncat > /dev/null\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// makeLegacyVault gives the vault the passphrase table and SHA-256 key that
// passfish used before Argon2id, holding one login.
func makeLegacyVault(t *testing.T, dbPath string, passphrase string, login string) {
	t.Helper()
	db, err := database.New(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	legacyKey := passwords.LegacyKey(passphrase)
	if _, err := db.Conn.Exec(`create table passphrase (
		id integer primary key check (id = 1),
		passphrase blob not null
	);`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Conn.Exec("insert into passphrase (id, passphrase) values (1, ?);",
		passwords.Encrypt(passphrase, legacyKey)); err != nil {
		t.Fatal(err)
	}
	if err := db.InsertCredentials(models.BaseCredentials{
		Title:    login,
		Username: "user",
		Password: passwords.Encrypt("secret", legacyKey),
	}); err != nil {
		t.Fatal(err)
	}
}

func TestGoUpgradesLegacyVaultAndCopiesPassword(t *testing.T) {
	fakeClipboard(t)
	cfgPath, dbPath := newTestVault(t)
	makeLegacyVault(t, dbPath, "correct horse", "github")
	t.Setenv("PASSFISH_PASSPHRASE", "correct horse")

	res := runCLI(t, "github\n", "go", "--config", cfgPath)

	if res.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", res.exitCode, res.output)
	}
	if !strings.Contains(res.output, "Upgraded the vault") {
		t.Errorf("output does not report the upgrade:\n%s", res.output)
	}
	if !strings.Contains(res.output, "Copied") {
		t.Errorf("output does not report copying the password:\n%s", res.output)
	}
}
