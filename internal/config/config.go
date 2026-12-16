package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	DbPath string `yaml:"dbPath"`
	// Older versions kept the master passphrase here in plain text.
	LegacyPassphrase string `yaml:"dbPassphrase,omitempty"`
}

type MissingFieldError struct {
	Field string
}

func (e *MissingFieldError) Error() string {
	return fmt.Sprintf("missing required field: \"%s\"", e.Field)
}

func verifyConfig(cfg *Config) error {
	if cfg.DbPath == "" {
		return &MissingFieldError{Field: "dbPath"}
	}
	return nil
}

// CreateConfigFile never overwrites: it fails with fs.ErrExist if cfgPath exists.
func CreateConfigFile(cfgPath string, dbPath string) error {
	data, err := yaml.Marshal(Config{DbPath: dbPath})
	if err != nil {
		return err
	}

	f, err := os.OpenFile(cfgPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}

	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func New(cfgPath string) (*Config, error) {
	var cfg Config
	reader, err := os.Open(cfgPath)

	if err != nil {
		return nil, err
	}
	defer reader.Close()

	if err := yaml.NewDecoder(reader).Decode(&cfg); err != nil {
		return nil, err
	}

	if err = verifyConfig(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
