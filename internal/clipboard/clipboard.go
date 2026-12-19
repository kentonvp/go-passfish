package clipboard

import (
	atotto "github.com/atotto/clipboard"
)

// Write is the backend Copy uses; tests replace it so they never touch the
// real clipboard.
var Write = atotto.WriteAll

// Copy copies the given text to the clipboard.
func Copy(text string) error {
	return Write(text)
}
