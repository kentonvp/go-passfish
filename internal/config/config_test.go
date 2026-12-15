package config_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"passfish/internal/config"
	"path"
	"path/filepath"
	"testing"
)

func TestNewConfig(t *testing.T) {
	// Create a temporary directory
	dir, err := os.MkdirTemp(".", "t_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	// Create a temporary file
	file, err := os.Create(path.Join(dir, "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}

	dbPath := path.Join(dir, "test_db.sql")
	// Write the YAML content to the file
	_, err = file.WriteString(fmt.Sprintf("\ndbPath: %s\n", dbPath))
	if err != nil {
		t.Fatal(err)
	}
	file.Close()

	// Create a new Config struct
	cfg, err := config.New(file.Name())
	if err != nil {
		t.Error("Expected nil, got an error")
	}

	// Check the values of the Config struct
	if cfg.DbPath != dbPath {
		t.Errorf("Expected \"DbPath\" to be %s, got %s", dbPath, cfg.DbPath)
	}
}

func TestNewConfigNoDbPath(t *testing.T) {
	// Create a temporary directory
	dir, err := os.MkdirTemp(".", "t_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	// Create a temporary file
	file, err := os.Create(path.Join(dir, "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	file.Close()

	cfg, err := config.New(file.Name())
	if cfg != nil {
		t.Errorf("Expected nil, got %v", cfg)
	}
	if err == nil {
		t.Error("Expected an error, got nil")
	}
}

func TestNewConfigFileNotExist(t *testing.T) {
	_, err := config.New("nonexistent.yaml")
	if err == nil {
		t.Error("Expected an error, got nil")
	}
}

func TestCreateConfigFile(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "passfish.yaml")
	dbPath := filepath.Join(dir, "my vault: #1.db")

	if err := config.CreateConfigFile(cfgPath, dbPath); err != nil {
		t.Fatal("Expected nil, got", err)
	}

	cfg, err := config.New(cfgPath)
	if err != nil {
		t.Fatal("Expected nil, got", err)
	}
	if cfg.DbPath != dbPath {
		t.Errorf("Expected \"DbPath\" to be %s, got %s", dbPath, cfg.DbPath)
	}
}

func TestCreateConfigFileKeepsExisting(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "passfish.yaml")
	if err := os.WriteFile(cfgPath, []byte("dbPath: keep.db\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := config.CreateConfigFile(cfgPath, "other.db"); !errors.Is(err, fs.ErrExist) {
		t.Error("Expected fs.ErrExist, got", err)
	}

	cfg, err := config.New(cfgPath)
	if err != nil {
		t.Fatal("Expected nil, got", err)
	}
	if cfg.DbPath != "keep.db" {
		t.Errorf("Expected \"DbPath\" to be keep.db, got %s", cfg.DbPath)
	}
}

func TestNewConfigLegacyPassphrase(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "passfish.yaml")
	if err := os.WriteFile(cfgPath, []byte("dbPath: vault.db\ndbPassphrase: oldsecret\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.New(cfgPath)
	if err != nil {
		t.Fatal("Expected nil, got", err)
	}
	if cfg.LegacyPassphrase != "oldsecret" {
		t.Errorf("Expected \"LegacyPassphrase\" to be oldsecret, got %s", cfg.LegacyPassphrase)
	}
}
