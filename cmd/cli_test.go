package cmd

import (
	"errors"
	"os"
	"os/exec"
	"passfish/internal/clipboard"
	"passfish/internal/config"
	"passfish/internal/database"
	"passfish/internal/models"
	"path/filepath"
	"strings"
	"testing"
)

// cliArgsEnv makes the test binary run the CLI instead of the tests, so a test
// can observe output and exit status from code paths that call log.Fatal.
const cliArgsEnv = "PASSFISH_TEST_CLI_ARGS"

// clipboardEnv redirects the CLI subprocess's clipboard so tests never touch
// the developer's: a file path receives the copied text, clipboardBroken makes
// every copy fail.
const (
	clipboardEnv    = "PASSFISH_TEST_CLIPBOARD"
	clipboardBroken = "broken"
)

func TestMain(m *testing.M) {
	if args, ok := os.LookupEnv(cliArgsEnv); ok {
		clipboard.Write = fakeClipboardWrite(os.Getenv(clipboardEnv))
		rootCmd.SetArgs(strings.Split(args, "\n"))
		Execute()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func fakeClipboardWrite(target string) func(string) error {
	return func(text string) error {
		if target == "" || target == clipboardBroken {
			return errors.New("clipboard unavailable")
		}
		return os.WriteFile(target, []byte(text), 0o600)
	}
}

type cliResult struct {
	output   string
	exitCode int
}

func runCLI(t *testing.T, stdin string, args ...string) cliResult {
	t.Helper()
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), cliArgsEnv+"="+strings.Join(args, "\n"))
	cmd.Stdin = strings.NewReader(stdin)
	output, err := cmd.CombinedOutput()

	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		t.Fatal(err)
	}
	return cliResult{output: string(output), exitCode: cmd.ProcessState.ExitCode()}
}

// newTestVault creates a config file and a vault holding the given logins, and
// returns the config path and the vault path.
func newTestVault(t *testing.T, logins ...string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "passfish.yaml")
	dbPath := filepath.Join(dir, "passfish.db")
	if err := config.CreateConfigFile(cfgPath, dbPath); err != nil {
		t.Fatal(err)
	}

	db, err := database.New(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, login := range logins {
		if err := db.InsertCredentials(models.BaseCredentials{
			Title:    login,
			Username: "user",
			Password: "encrypted",
		}); err != nil {
			t.Fatal(err)
		}
	}
	return cfgPath, dbPath
}
