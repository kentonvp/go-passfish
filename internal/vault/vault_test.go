package vault

import (
	"errors"
	"path/filepath"
	"testing"
)

const testPassphrase = "correct horse battery"

func newTestVault(t *testing.T) *Vault {
	t.Helper()
	v, err := Open(filepath.Join(t.TempDir(), "vault.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { v.Close() })
	return v
}

func newUnlockedVault(t *testing.T) *Vault {
	t.Helper()
	v := newTestVault(t)
	if err := v.Initialize(testPassphrase); err != nil {
		t.Fatal(err)
	}
	if err := v.Unlock(testPassphrase); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestNewVaultIsNotInitialized(t *testing.T) {
	v := newTestVault(t)

	initialized, err := v.Initialized()

	if err != nil || initialized {
		t.Errorf("Initialized() = %v, %v; want false, nil", initialized, err)
	}
}

func TestInitializeSetsPassphrase(t *testing.T) {
	v := newTestVault(t)

	if err := v.Initialize(testPassphrase); err != nil {
		t.Fatal(err)
	}

	initialized, err := v.Initialized()
	if err != nil || !initialized {
		t.Errorf("Initialized() = %v, %v; want true, nil", initialized, err)
	}
}

func TestInitializeRejectsShortPassphrase(t *testing.T) {
	v := newTestVault(t)

	err := v.Initialize("short")

	if !errors.Is(err, ErrPassphraseTooShort) {
		t.Fatalf("Initialize(%q) = %v, want ErrPassphraseTooShort", "short", err)
	}
	if initialized, _ := v.Initialized(); initialized {
		t.Error("vault is initialized after a rejected passphrase")
	}
}

func TestInitializeTwiceFails(t *testing.T) {
	v := newTestVault(t)
	if err := v.Initialize(testPassphrase); err != nil {
		t.Fatal(err)
	}

	if err := v.Initialize("another passphrase"); !errors.Is(err, ErrAlreadyInitialized) {
		t.Errorf("second Initialize() = %v, want ErrAlreadyInitialized", err)
	}
}

func TestUnlockBeforeInitialize(t *testing.T) {
	v := newTestVault(t)

	if err := v.Unlock(testPassphrase); !errors.Is(err, ErrNotInitialized) {
		t.Errorf("Unlock() = %v, want ErrNotInitialized", err)
	}
}

func TestUnlockWrongPassphrase(t *testing.T) {
	v := newTestVault(t)
	if err := v.Initialize(testPassphrase); err != nil {
		t.Fatal(err)
	}

	if err := v.Unlock("wrong passphrase"); !errors.Is(err, ErrWrongPassphrase) {
		t.Errorf("Unlock() = %v, want ErrWrongPassphrase", err)
	}
}

func TestValidatePassphrase(t *testing.T) {
	tests := []struct {
		passphrase string
		want       error
	}{
		{"", ErrPassphraseTooShort},
		{"1234567", ErrPassphraseTooShort},
		{"12345678", nil},
		{"ééééééé", ErrPassphraseTooShort}, // 7 characters, 14 bytes
		{"éééééééé", nil},
	}
	for _, tt := range tests {
		if got := ValidatePassphrase(tt.passphrase); !errors.Is(got, tt.want) {
			t.Errorf("ValidatePassphrase(%q) = %v, want %v", tt.passphrase, got, tt.want)
		}
	}
}

func TestValidateRequired(t *testing.T) {
	if err := ValidateRequired(""); !errors.Is(err, ErrEmpty) {
		t.Errorf("ValidateRequired(\"\") = %v, want ErrEmpty", err)
	}
	if err := ValidateRequired("github"); err != nil {
		t.Errorf("ValidateRequired(%q) = %v, want nil", "github", err)
	}
}

func TestGeneratePasswordLength(t *testing.T) {
	if got := len(GeneratePassword(24)); got != 24 {
		t.Errorf("len(GeneratePassword(24)) = %d, want 24", got)
	}
}
