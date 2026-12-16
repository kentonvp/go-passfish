package database_test

import (
	"bytes"
	"io/fs"
	"log"
	"os"
	"passfish/internal/database"
	"path/filepath"
	"strings"
	"testing"
)

func assertMode(t *testing.T, path string, want fs.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Errorf("mode of %s = %#o, want %#o", path, got, want)
	}
}

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return &buf
}

func TestNewCreatesVaultReadableOnlyByOwner(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "vault.db")

	db, err := database.New(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	assertMode(t, dbPath, 0o600)
}

func TestNewRestrictsExposedVault(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "vault.db")
	if err := os.WriteFile(dbPath, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dbPath, 0o644); err != nil {
		t.Fatal(err)
	}
	logged := captureLog(t)

	db, err := database.New(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	assertMode(t, dbPath, 0o600)
	if !strings.Contains(logged.String(), dbPath) {
		t.Errorf("expected a warning naming %s, got %q", dbPath, logged.String())
	}
}

func TestNewLeavesOwnerOnlyVaultQuiet(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "vault.db")
	if err := os.WriteFile(dbPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	logged := captureLog(t)

	db, err := database.New(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	assertMode(t, dbPath, 0o600)
	if logged.Len() != 0 {
		t.Errorf("expected no warning, got %q", logged.String())
	}
}
