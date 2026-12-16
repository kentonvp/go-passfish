package cmd

import (
	"os"
	"passfish/internal/database"
	"passfish/internal/models"
	"passfish/internal/passwords"
	"passfish/internal/vault"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

const testPassphrase = "correct horse battery"

// A developer's environment could force colors into piped output, which would
// break assertions on plain text. The CLI subprocesses inherit this.
func init() {
	os.Setenv("CLICOLOR_FORCE", "0")
	os.Setenv("TTY_FORCE", "0")
}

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

// fakeClipboard puts a stand-in pbcopy first on PATH so tests never touch the
// developer's clipboard. The returned function reads what the CLI copied.
func fakeClipboard(t *testing.T) func() string {
	t.Helper()
	dir := t.TempDir()
	clip := filepath.Join(dir, "clipboard")
	script := "#!/bin/sh\nexec /bin/cat > '" + clip + "'\n"
	if err := os.WriteFile(filepath.Join(dir, "pbcopy"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	return func() string {
		t.Helper()
		data, err := os.ReadFile(clip)
		if err != nil {
			t.Fatalf("nothing was copied to the clipboard: %v", err)
		}
		return string(data)
	}
}

// brokenClipboard hides pbcopy from the CLI, so every copy fails.
func brokenClipboard(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
}

// withoutPassphraseEnv unsets PASSFISH_PASSPHRASE for one test, so the CLI
// asks for the passphrase even if the developer exports it.
func withoutPassphraseEnv(t *testing.T) {
	t.Helper()
	old, had := os.LookupEnv("PASSFISH_PASSPHRASE")
	if err := os.Unsetenv("PASSFISH_PASSPHRASE"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if had {
			os.Setenv("PASSFISH_PASSPHRASE", old)
		}
	})
}

// revealPassword decrypts a stored password the way the CLI would.
func revealPassword(t *testing.T, dbPath, title string) string {
	t.Helper()
	v, err := vault.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	if err := v.Unlock(testPassphrase); err != nil {
		t.Fatal(err)
	}
	_, password, err := v.Reveal(title)
	if err != nil {
		t.Fatal(err)
	}
	return password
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
	copied := fakeClipboard(t)
	t.Setenv("PASSFISH_PASSPHRASE", testPassphrase)
	cfgPath, dbPath := newInitializedTestVault(t)

	res := runCLI(t, "", "add", "--config", cfgPath, "-l", "github", "-u", "mockuser", "-c")

	if res.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", res.exitCode, res.output)
	}
	password := copied()
	if len(password) != 16 {
		t.Errorf("copied password %q has length %d, want 16", password, len(password))
	}
	if stored := revealPassword(t, dbPath, "github"); stored != password {
		t.Errorf("stored password %q differs from the copied one %q", stored, password)
	}
}

func TestGoCopiesLoginAndRecordsAccess(t *testing.T) {
	copied := fakeClipboard(t)
	t.Setenv("PASSFISH_PASSPHRASE", testPassphrase)
	cfgPath, dbPath := newInitializedTestVault(t, seededLogin{"github", "mockuser", "s3cret pass", day(2020)})

	res := runCLI(t, "github\n", "go", "--config", cfgPath)

	if res.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", res.exitCode, res.output)
	}
	if !strings.Contains(res.output, "✓ Copied github") || !strings.Contains(res.output, "user mockuser") {
		t.Errorf("output does not report the copy:\n%s", res.output)
	}
	if got := copied(); got != "s3cret pass" {
		t.Errorf("clipboard = %q, want %q", got, "s3cret pass")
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
	fakeClipboard(t)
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
	fakeClipboard(t)
	t.Setenv("PASSFISH_PASSPHRASE", testPassphrase)
	cfgPath, _ := newInitializedTestVault(t, githubLogin)

	res := runCLI(t, "", "go", "--config", cfgPath, "githb")

	if !strings.Contains(res.output, `✗ No login named "githb". Did you mean github?`) {
		t.Errorf("output does not report the missing login and suggest github:\n%s", res.output)
	}
}

func TestGoOnEmptyVaultFails(t *testing.T) {
	fakeClipboard(t)
	t.Setenv("PASSFISH_PASSPHRASE", testPassphrase)
	cfgPath, _ := newInitializedTestVault(t)

	res := runCLI(t, "", "go", "--config", cfgPath)

	if res.exitCode != 1 {
		t.Errorf("exit code = %d, want 1; output:\n%s", res.exitCode, res.output)
	}
	if !strings.Contains(res.output, "✗ No logins yet") {
		t.Errorf("output does not explain the vault is empty:\n%s", res.output)
	}
	if strings.Contains(res.output, "Usage:") || strings.Contains(res.output, "panic") {
		t.Errorf("output shows usage or a panic:\n%s", res.output)
	}
}

func TestAddRejectsExistingLogin(t *testing.T) {
	fakeClipboard(t)
	t.Setenv("PASSFISH_PASSPHRASE", testPassphrase)
	cfgPath, dbPath := newInitializedTestVault(t, githubLogin)

	res := runCLI(t, "", "add", "--config", cfgPath, "-l", "github", "-u", "someone-else", "-c")

	if res.exitCode != 1 {
		t.Errorf("exit code = %d, want 1; output:\n%s", res.exitCode, res.output)
	}
	if !strings.Contains(res.output, `✗ A login named "github" already exists`) {
		t.Errorf("output does not report the existing login:\n%s", res.output)
	}
	if got := revealPassword(t, dbPath, "github"); got != githubLogin.password {
		t.Errorf("existing password changed to %q", got)
	}
}

func TestAddSavesEvenWhenCopyFails(t *testing.T) {
	brokenClipboard(t)
	t.Setenv("PASSFISH_PASSPHRASE", testPassphrase)
	cfgPath, dbPath := newInitializedTestVault(t)

	res := runCLI(t, "", "add", "--config", cfgPath, "-l", "github", "-u", "mockuser", "-c")

	if res.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", res.exitCode, res.output)
	}
	if !strings.Contains(res.output, "✓ Saved github") || !strings.Contains(res.output, "! Couldn't copy the password") {
		t.Errorf("output does not report a save with a failed copy:\n%s", res.output)
	}
	assertLoginExists(t, dbPath, "github", true)
}

func TestPermissionWarningHasNoTimestamp(t *testing.T) {
	cfgPath, dbPath := newInitializedTestVault(t, githubLogin)
	if err := os.Chmod(dbPath, 0o644); err != nil {
		t.Fatal(err)
	}

	res := runCLI(t, "", "list", "--config", cfgPath)

	if !strings.Contains(res.output, "! "+dbPath+" was accessible to other users") {
		t.Errorf("output does not warn about the permissions:\n%s", res.output)
	}
	if regexp.MustCompile(`\d{4}/\d{2}/\d{2}`).MatchString(res.output) {
		t.Errorf("output contains a log timestamp:\n%s", res.output)
	}
}

func TestGoReadsPassphraseFromPipedInput(t *testing.T) {
	copied := fakeClipboard(t)
	withoutPassphraseEnv(t)
	cfgPath, _ := newInitializedTestVault(t, githubLogin)

	res := runCLI(t, "github\n"+testPassphrase+"\n", "go", "--config", cfgPath)

	if res.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", res.exitCode, res.output)
	}
	if got := copied(); got != githubLogin.password {
		t.Errorf("clipboard = %q, want %q", got, githubLogin.password)
	}
}

func TestAddReadsEveryAnswerFromPipedInput(t *testing.T) {
	copied := fakeClipboard(t)
	withoutPassphraseEnv(t)
	cfgPath, dbPath := newInitializedTestVault(t)
	input := strings.Join([]string{testPassphrase, "github", "mockuser", "s3cret pass", "s3cret pass"}, "\n") + "\n"

	res := runCLI(t, input, "add", "--config", cfgPath)

	if res.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", res.exitCode, res.output)
	}
	if got := copied(); got != "s3cret pass" {
		t.Errorf("clipboard = %q, want %q", got, "s3cret pass")
	}
	if got := revealPassword(t, dbPath, "github"); got != "s3cret pass" {
		t.Errorf("stored password = %q, want %q", got, "s3cret pass")
	}
}

func TestInitSetsPassphraseFromPipedInput(t *testing.T) {
	cfgPath, dbPath := newTestVault(t)
	input := "short\n" + testPassphrase + "\n" + testPassphrase + "\n"

	res := runCLI(t, input, "init", "--config", cfgPath)

	if res.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", res.exitCode, res.output)
	}
	if !strings.Contains(res.output, "✗ Passphrase must be at least 8 characters") {
		t.Errorf("output does not reject the short passphrase:\n%s", res.output)
	}
	if !strings.Contains(res.output, "✓ Passphrase set") {
		t.Errorf("output does not confirm the passphrase:\n%s", res.output)
	}
	v, err := vault.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	if err := v.Unlock(testPassphrase); err != nil {
		t.Errorf("Unlock() with the new passphrase = %v", err)
	}
}

func TestGoCopiesNamedLoginWithoutAsking(t *testing.T) {
	copied := fakeClipboard(t)
	t.Setenv("PASSFISH_PASSPHRASE", testPassphrase)
	cfgPath, _ := newInitializedTestVault(t, githubLogin, seededLogin{"gitlab", "bob", "pw-gitlab", day(2025)})

	res := runCLI(t, "", "go", "--config", cfgPath, "github")

	if res.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", res.exitCode, res.output)
	}
	if strings.Contains(res.output, "Copy which login?") {
		t.Errorf("go asked for a login it was given:\n%s", res.output)
	}
	if got := copied(); got != githubLogin.password {
		t.Errorf("clipboard = %q, want %q", got, githubLogin.password)
	}
}

func TestRemoveByArgumentDoesNotConfirmWhenPiped(t *testing.T) {
	cfgPath, dbPath := newInitializedTestVault(t, githubLogin)

	res := runCLI(t, "", "remove", "--config", cfgPath, "github")

	if res.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", res.exitCode, res.output)
	}
	if strings.Contains(res.output, "Remove github?") {
		t.Errorf("remove asked for confirmation with piped input:\n%s", res.output)
	}
	if !strings.Contains(res.output, "✓ Removed github") {
		t.Errorf("output does not report the removal:\n%s", res.output)
	}
	assertLoginExists(t, dbPath, "github", false)
}

func TestPipedPassphraseIsNeverEchoedBack(t *testing.T) {
	fakeClipboard(t)
	withoutPassphraseEnv(t)
	cfgPath, _ := newInitializedTestVault(t, githubLogin)
	runs := []struct {
		stdin string
		args  []string
	}{
		{"githb\n" + testPassphrase + "\n", []string{"go", "--config", cfgPath}},
		{testPassphrase + "\n", []string{"go", "--config", cfgPath, "githb"}},
		{testPassphrase + "\n", []string{"go", "--config", cfgPath}},
	}
	for _, run := range runs {
		res := runCLI(t, run.stdin, run.args...)

		if res.exitCode != 1 {
			t.Errorf("%v: exit code = %d, want 1; output:\n%s", run.args, res.exitCode, res.output)
		}
		if strings.Contains(res.output, testPassphrase) {
			t.Errorf("%v: output contains the passphrase:\n%s", run.args, res.output)
		}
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
	if !strings.Contains(res.output, "LOGIN") || !strings.Contains(res.output, "LAST USED") {
		t.Errorf("output is missing the table header:\n%s", res.output)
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
	if !strings.HasPrefix(res.output, "1 github\n") {
		t.Errorf("github is not the top match:\n%s", res.output)
	}
}

func TestListOnEmptyVaultHints(t *testing.T) {
	cfgPath, _ := newInitializedTestVault(t)

	res := runCLI(t, "", "list", "--config", cfgPath)

	if res.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", res.exitCode, res.output)
	}
	if !strings.Contains(res.output, "No logins yet") {
		t.Errorf("output does not explain the vault is empty:\n%s", res.output)
	}
}

func TestSearchWithoutTermsHints(t *testing.T) {
	cfgPath, _ := newInitializedTestVault(t, githubLogin)

	res := runCLI(t, "", "search", "--config", cfgPath)

	if res.exitCode != 0 || !strings.Contains(res.output, "No search terms given") {
		t.Errorf("exit code = %d, output:\n%s\nwant 0 and a hint", res.exitCode, res.output)
	}
}
