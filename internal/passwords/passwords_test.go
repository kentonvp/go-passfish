package passwords_test

import (
	"passfish/internal/passwords"
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	plaintext := "secret"
	passphrase := "abracadabra"

	encrypted := passwords.Encrypt(plaintext, passphrase)
	decrypted, err := passwords.Decrypt(encrypted, passphrase)
	if err != nil {
		t.Fatal("Expected nil, got", err)
	}

	if plaintext != decrypted {
		t.Errorf("Expected %s, got %s", plaintext, decrypted)
	}
}

func TestDecryptWrongPassphrase(t *testing.T) {
	encrypted := passwords.Encrypt("secret", "abracadabra")

	if _, err := passwords.Decrypt(encrypted, "wrongpass"); err == nil {
		t.Error("Expected an error, got nil")
	}
}

func TestDecryptTruncatedCiphertext(t *testing.T) {
	if _, err := passwords.Decrypt("short", "abracadabra"); err == nil {
		t.Error("Expected an error, got nil")
	}
}
