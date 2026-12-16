package clipboard

import (
	"os/exec"
	"strings"
)

// Copy copies the given text to the clipboard. It uses the pbcopy command on macOS.
func Copy(text string) error {
	copyCmd := exec.Command("pbcopy")
	copyCmd.Stdin = strings.NewReader(text)
	return copyCmd.Run()
}
