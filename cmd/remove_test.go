package cmd

import (
	"os"
	"passfish/internal/database"
	"strings"
	"testing"
)

func assertLoginExists(t *testing.T, dbPath string, login string, want bool) {
	t.Helper()
	db, err := database.New(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.GetCredentials(login)
	if exists := err == nil; exists != want {
		t.Errorf("login %q exists = %v, want %v", login, exists, want)
	}
}

func TestRemoveUnknownLoginIsNotReportedAsRemoved(t *testing.T) {
	cfgPath, dbPath := newTestVault(t, "github")

	res := runCLI(t, "github\n", "remove", "--config", cfgPath, "-l", "does-not-exist")

	if res.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", res.exitCode, res.output)
	}
	if strings.Contains(res.output, "Removed does-not-exist") {
		t.Errorf("output reports removing a login that does not exist:\n%s", res.output)
	}
	if !strings.Contains(res.output, "Removed github") {
		t.Errorf("output does not report removing github:\n%s", res.output)
	}
	assertLoginExists(t, dbPath, "github", false)
}

func TestRemoveFailsWhenDeleteFails(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write to a read-only vault")
	}
	cfgPath, dbPath := newTestVault(t, "github")
	if err := os.Chmod(dbPath, 0o400); err != nil {
		t.Fatal(err)
	}

	res := runCLI(t, "", "remove", "--config", cfgPath, "-l", "github")

	if res.exitCode == 0 {
		t.Errorf("exit code = 0, want non-zero; output:\n%s", res.output)
	}
	if strings.Contains(res.output, "Removed") {
		t.Errorf("output reports a removal that failed:\n%s", res.output)
	}
	assertLoginExists(t, dbPath, "github", true)
}
