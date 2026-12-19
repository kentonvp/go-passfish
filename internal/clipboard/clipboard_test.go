package clipboard

import (
	"errors"
	"testing"
)

func TestCopyWritesTextToBackend(t *testing.T) {
	var got string
	old := Write
	Write = func(text string) error { got = text; return nil }
	t.Cleanup(func() { Write = old })

	if err := Copy("s3cret pass"); err != nil {
		t.Fatal(err)
	}
	if got != "s3cret pass" {
		t.Errorf("clipboard = %q, want %q", got, "s3cret pass")
	}
}

func TestCopyReportsBackendFailure(t *testing.T) {
	old := Write
	Write = func(string) error { return errors.New("no clipboard") }
	t.Cleanup(func() { Write = old })

	if err := Copy("s3cret pass"); err == nil {
		t.Error("Copy() = nil when the backend fails, want an error")
	}
}
