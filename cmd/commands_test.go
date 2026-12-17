package cmd

import (
	"passfish/internal/database"
	"passfish/internal/models"
	"passfish/internal/passwords"
	"strings"
	"testing"
	"time"
)

const testPassphrase = "correct horse battery"

type seededLogin struct {
	title, username, password string
	lastUsed                  time.Time
}

// newInitializedTestVault is newTestVault with the passphrase set and logins
// whose passwords are encrypted under it.
func newInitializedTestVault(t *testing.T, logins ...seededLogin) (string, string) {
	t.Helper()
	cfgPath, dbPath := newTestVault(t)

	db, err := database.New(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.SetPassphrase(testPassphrase); err != nil {
		t.Fatal(err)
	}
	key, err := db.Unlock(testPassphrase)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range logins {
		if err := db.InsertCredentials(models.BaseCredentials{
			Title:    l.title,
			Username: l.username,
			Password: passwords.Encrypt(l.password, key),
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Conn.Exec(`update credentials set last_accessed = ? where title = ?`, l.lastUsed, l.title); err != nil {
			t.Fatal(err)
		}
	}
	return cfgPath, dbPath
}

// withoutClipboard hides pbcopy from the CLI so tests don't overwrite the
// developer's clipboard.
func withoutClipboard(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
}

func day(year int) time.Time {
	return time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
}

var githubLogin = seededLogin{"github", "mockuser", "s3cret pass", day(2026)}

func TestInitReportsExistingPassphrase(t *testing.T) {
	cfgPath, _ := newInitializedTestVault(t)

	res := runCLI(t, "", "init", "--config", cfgPath)

	if res.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", res.exitCode, res.output)
	}
	if !strings.Contains(res.output, "passfish is already initialized.") {
		t.Errorf("output does not report an existing passphrase:\n%s", res.output)
	}
}

func TestAddSavesLogin(t *testing.T) {
	withoutClipboard(t)
	t.Setenv("PASSFISH_PASSPHRASE", testPassphrase)
	cfgPath, dbPath := newInitializedTestVault(t)

	res := runCLI(t, "", "add", "--config", cfgPath, "-l", "github", "-u", "mockuser", "-c")

	if res.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", res.exitCode, res.output)
	}
	assertLoginExists(t, dbPath, "github", true)
}

func TestGoCopiesLoginAndRecordsAccess(t *testing.T) {
	withoutClipboard(t)
	t.Setenv("PASSFISH_PASSPHRASE", testPassphrase)
	cfgPath, dbPath := newInitializedTestVault(t, seededLogin{"github", "mockuser", "s3cret pass", day(2020)})

	res := runCLI(t, "github\n", "go", "--config", cfgPath)

	if res.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", res.exitCode, res.output)
	}
	if !strings.Contains(res.output, "Username mockuser") || !strings.Contains(res.output, "Copied") {
		t.Errorf("output does not report the copy:\n%s", res.output)
	}

	db, err := database.New(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cred, err := db.GetCredentials("github")
	if err != nil {
		t.Fatal(err)
	}
	if !cred.LastAccessed.After(day(2020)) {
		t.Errorf("last accessed = %v, want after %v", cred.LastAccessed, day(2020))
	}
}

func TestGoRejectsWrongPassphrase(t *testing.T) {
	withoutClipboard(t)
	t.Setenv("PASSFISH_PASSPHRASE", "wrong passphrase")
	cfgPath, _ := newInitializedTestVault(t, githubLogin)

	res := runCLI(t, "github\n", "go", "--config", cfgPath)

	if res.exitCode == 0 {
		t.Errorf("exit code = 0, want non-zero; output:\n%s", res.output)
	}
	if !strings.Contains(res.output, "Incorrect passphrase") {
		t.Errorf("output does not report the wrong passphrase:\n%s", res.output)
	}
}

func TestGoSuggestsCloseLogins(t *testing.T) {
	withoutClipboard(t)
	t.Setenv("PASSFISH_PASSPHRASE", testPassphrase)
	cfgPath, _ := newInitializedTestVault(t, githubLogin)

	res := runCLI(t, "githb\n", "go", "--config", cfgPath)

	if !strings.Contains(res.output, `could not find login "githb"`) {
		t.Errorf("output does not report the missing login:\n%s", res.output)
	}
	if !strings.Contains(res.output, "Did you mean") || !strings.Contains(res.output, "github") {
		t.Errorf("output does not suggest github:\n%s", res.output)
	}
}

func TestListShowsMostRecentlyUsedFirst(t *testing.T) {
	cfgPath, _ := newInitializedTestVault(t,
		seededLogin{"aws-prod", "root", "pw-aws", day(2024)},
		seededLogin{"github", "mockuser", "pw-github", day(2026)},
		seededLogin{"gitlab", "bob", "pw-gitlab", day(2025)},
	)

	res := runCLI(t, "", "list", "--config", cfgPath)

	if res.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", res.exitCode, res.output)
	}
	if !strings.Contains(res.output, "Displaying logins sorted by most recently accessed.") {
		t.Errorf("output is missing the heading:\n%s", res.output)
	}
	github, gitlab, aws := strings.Index(res.output, "github"), strings.Index(res.output, "gitlab"), strings.Index(res.output, "aws-prod")
	if !(0 <= github && github < gitlab && gitlab < aws) {
		t.Errorf("logins are not most recently used first:\n%s", res.output)
	}
}

func TestSearchRanksClosestFirst(t *testing.T) {
	cfgPath, _ := newInitializedTestVault(t,
		seededLogin{"aws-prod", "root", "pw-aws", day(2024)},
		githubLogin,
	)

	res := runCLI(t, "", "search", "--config", cfgPath, "githb")

	if res.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", res.exitCode, res.output)
	}
	if !strings.Contains(res.output, "1 | github") {
		t.Errorf("github is not the top match:\n%s", res.output)
	}
}
