package passwords

import (
	"crypto/rand"
	"crypto/sha256"
	"log"

	"golang.org/x/crypto/argon2"
)

// KDFParams are the Argon2id cost parameters. A vault stores the ones its key
// was derived with, so the defaults can be raised without breaking old vaults.
type KDFParams struct {
	Time    uint32
	Memory  uint32 // KiB
	Threads uint8
}

// DefaultKDFParams is RFC 9106's second recommended option.
var DefaultKDFParams = KDFParams{Time: 3, Memory: 64 * 1024, Threads: 4}

const (
	KeySize  = 32
	SaltSize = 16
)

func NewSalt() []byte {
	salt := make([]byte, SaltSize)
	if _, err := rand.Read(salt); err != nil {
		log.Fatal(err)
	}
	return salt
}

// DeriveKey derives a 256-bit AES key from the passphrase with Argon2id.
func DeriveKey(passphrase string, salt []byte, params KDFParams) []byte {
	return argon2.IDKey([]byte(passphrase), salt, params.Time, params.Memory, params.Threads, KeySize)
}

// LegacyKey is the unsalted SHA-256 key that vaults used before Argon2id. It
// exists only to decrypt those vaults so they can be re-encrypted.
func LegacyKey(passphrase string) []byte {
	key := sha256.Sum256([]byte(passphrase))
	return key[:]
}
