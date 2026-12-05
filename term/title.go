package term

import (
	"io"
	"strings"
)

// WriteTitle sets the terminal's window/tab title via OSC 2. Control
// characters in title are dropped first: a stray BEL or ESC would end
// the sequence early and spill the rest of the title onto the screen
// as text. BEL-terminated, like WriteClipboard. A terminal that doesn't
// support titles ignores the sequence.
func WriteTitle(w io.Writer, title string) error {
	clean := strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) {
			return -1
		}
		return r
	}, title)
	_, err := io.WriteString(w, "\x1b]2;"+clean+"\x07")
	return err
}

// PushTitle saves the terminal's current window title on its title
// stack (XTWINOPS 22;0), so PopTitle can put it back. Terminals without
// a title stack ignore it, and then the title an app set simply stays.
func PushTitle(w io.Writer) error {
	_, err := io.WriteString(w, "\x1b[22;0t")
	return err
}

// PopTitle restores the window title PushTitle saved (XTWINOPS 23;0).
func PopTitle(w io.Writer) error {
	_, err := io.WriteString(w, "\x1b[23;0t")
	return err
}
