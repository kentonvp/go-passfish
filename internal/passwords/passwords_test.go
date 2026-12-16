package passwords_test

import (
	"bytes"
	"passfish/internal/passwords"
	"testing"
)

// Cheap parameters keep the tests fast; production uses DefaultKDFParams.
var testParams = passwords.KDFParams{Time: 1, Memory: 1024, Threads: 1}

func TestEncryptDecrypt(t *testing.T) {
	plaintext := "secret"
	key := passwords.DeriveKey("abracadabra", passwords.NewSalt(), testParams)

	encrypted := passwords.Encrypt(plaintext, key)
	decrypted, err := passwords.Decrypt(encrypted, key)
	if err != nil {
		t.Fatal("Expected nil, got", err)
	}

	if plaintext != decrypted {
		t.Errorf("Expected %s, got %s", plaintext, decrypted)
	}
}

func TestDecryptWrongKey(t *testing.T) {
	salt := passwords.NewSalt()
	encrypted := passwords.Encrypt("secret", passwords.DeriveKey("abracadabra", salt, testParams))

	if _, err := passwords.Decrypt(encrypted, passwords.DeriveKey("wrongpass", salt, testParams)); err == nil {
		t.Error("Expected an error, got nil")
	}
}

func TestDecryptTruncatedCiphertext(t *testing.T) {
	key := passwords.DeriveKey("abracadabra", passwords.NewSalt(), testParams)
	if _, err := passwords.Decrypt("short", key); err == nil {
		t.Error("Expected an error, got nil")
	}
}

func TestDeriveKeyIsDeterministic(t *testing.T) {
	salt := passwords.NewSalt()
	first := passwords.DeriveKey("abracadabra", salt, testParams)
	second := passwords.DeriveKey("abracadabra", salt, testParams)

	if !bytes.Equal(first, second) {
		t.Error("Expected the same key for the same passphrase, salt and parameters")
	}
	if len(first) != passwords.KeySize {
		t.Errorf("Expected a %d-byte key, got %d bytes", passwords.KeySize, len(first))
	}
}

func TestDeriveKeyDependsOnSalt(t *testing.T) {
	first := passwords.DeriveKey("abracadabra", passwords.NewSalt(), testParams)
	second := passwords.DeriveKey("abracadabra", passwords.NewSalt(), testParams)

	if bytes.Equal(first, second) {
		t.Error("Expected different keys for different salts")
	}
}

func TestDeriveKeyDependsOnParams(t *testing.T) {
	salt := passwords.NewSalt()
	first := passwords.DeriveKey("abracadabra", salt, testParams)
	second := passwords.DeriveKey("abracadabra", salt, passwords.KDFParams{Time: 2, Memory: 1024, Threads: 1})

	if bytes.Equal(first, second) {
		t.Error("Expected different keys for different parameters")
	}
}

func TestNewSaltIsRandom(t *testing.T) {
	first, second := passwords.NewSalt(), passwords.NewSalt()

	if len(first) != passwords.SaltSize {
		t.Errorf("Expected a %d-byte salt, got %d bytes", passwords.SaltSize, len(first))
	}
	if bytes.Equal(first, second) {
		t.Error("Expected two different salts")
	}
}

func TestDefaultKDFParamsMeetRFC9106(t *testing.T) {
	// RFC 9106 section 4, second recommended option.
	want := passwords.KDFParams{Time: 3, Memory: 64 * 1024, Threads: 4}
	if passwords.DefaultKDFParams != want {
		t.Errorf("Expected %+v, got %+v", want, passwords.DefaultKDFParams)
	}
}
