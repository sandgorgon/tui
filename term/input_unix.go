//go:build linux || darwin

package term

import (
	"os"
	"time"
	"unsafe"
)

// OpenInput returns a file to read terminal input from that, unlike
// os.Stdin, supports SetReadDeadline — which Probe and input.Decoder's
// Escape-vs-sequence timeout both depend on — plus a func that releases
// it. Call it once, before reading input, and read from the returned
// file instead of stdin; keep passing stdin itself to MakeRaw/Restore
// (termios state belongs to the device, so either file works there).
//
// Why it's needed: Go's os.Stdin wraps fd 0 as it was inherited, and an
// inherited tty fd is normally in blocking mode, so the os package
// never registers it with the runtime poller and SetReadDeadline fails
// with os.ErrNoDeadline. On such a file Probe returns at once having
// read nothing, and the Decoder can't wait for the rest of an escape
// sequence — an arrow key whose bytes arrive in two reads (common
// behind Windows ConPTY, e.g. WSL under Windows Terminal) decodes as a
// bare Escape followed by stray keystrokes. Setting O_NONBLOCK on fd 0
// itself would fix that but also changes the parent shell's file
// description, which shares it. Reopening the controlling terminal
// gives a separate file description, so the poller can own it freely.
//
// If stdin already supports deadlines, it's returned as-is. If
// /dev/tty can't be opened, isn't the terminal stdin is, or doesn't
// support deadlines either, stdin is returned unchanged — the same
// degraded-but-working behavior as before (see input.Decoder). The
// returned func is a no-op in those cases; otherwise it closes the
// reopened file, which also unblocks a Read pending on it.
func OpenInput(stdin *os.File) (*os.File, func() error) {
	return openInputPath(stdin, "/dev/tty")
}

func openInputPath(stdin *os.File, path string) (*os.File, func() error) {
	noop := func() error { return nil }
	if stdin.SetReadDeadline(time.Time{}) == nil {
		return stdin, noop
	}
	tty, err := os.OpenFile(path, os.O_RDONLY, 0)
	if err != nil {
		return stdin, noop
	}
	if !sameTerminal(stdin, tty) || tty.SetReadDeadline(time.Time{}) != nil {
		tty.Close()
		return stdin, noop
	}
	return tty, tty.Close
}

// sameTerminal reports whether a and b are the same controlling
// terminal. Comparing device numbers doesn't work: an fd opened from
// /dev/tty reports /dev/tty's own device number, not that of the
// terminal it stands for. Instead, both are asked for their terminal's
// foreground process group (TIOCGPGRP), which succeeds only on the
// calling process's controlling terminal — so if both answer, and
// agree, both are that one terminal.
func sameTerminal(a, b *os.File) bool {
	pa, okA := foregroundPgrp(a)
	pb, okB := foregroundPgrp(b)
	return okA && okB && pa == pb
}

func foregroundPgrp(f *os.File) (int32, bool) {
	var pgrp int32
	err := WithFd(f, func(fd int) error { return ioctl(fd, tiocgpgrp, unsafe.Pointer(&pgrp)) })
	return pgrp, err == nil
}
