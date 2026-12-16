package clipboard

import (
	"os"
	"path/filepath"
	"testing"
)

// fakePbcopy puts a pbcopy script running body first on PATH, so the test
// never touches the real clipboard.
func fakePbcopy(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\n" + body + "\n"
	if err := os.WriteFile(filepath.Join(dir, "pbcopy"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	return dir
}

func TestCopySendsTextToPbcopy(t *testing.T) {
	dir := t.TempDir()
	clip := filepath.Join(dir, "clipboard")
	fakePbcopy(t, "exec /bin/cat > '"+clip+"'")

	if err := Copy("s3cret pass"); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(clip)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "s3cret pass" {
		t.Errorf("clipboard = %q, want %q", got, "s3cret pass")
	}
}

func TestCopyReportsPbcopyFailure(t *testing.T) {
	fakePbcopy(t, "exit 1")

	if err := Copy("s3cret pass"); err == nil {
		t.Error("Copy() = nil when pbcopy fails, want an error")
	}
}

func TestCopyReportsMissingPbcopy(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	if err := Copy("s3cret pass"); err == nil {
		t.Error("Copy() = nil without pbcopy, want an error")
	}
}
