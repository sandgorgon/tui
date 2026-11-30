//go:build linux

package term

import (
	"errors"
	"os"
	"syscall"
	"testing"
	"time"
)

// openBlocking opens path the way a process inherits its stdin: a
// blocking fd wrapped by os.NewFile, which the os package therefore
// never registers with the poller — so it has no read deadlines.
func openBlocking(t *testing.T, path string) *os.File {
	t.Helper()
	fd, err := syscall.Open(path, syscall.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	f := os.NewFile(uintptr(fd), path)
	t.Cleanup(func() { f.Close() })
	if err := f.SetReadDeadline(time.Time{}); !errors.Is(err, os.ErrNoDeadline) {
		t.Fatalf("blocking %s SetReadDeadline = %v, want os.ErrNoDeadline", path, err)
	}
	return f
}

// The reopening path itself needs a process whose controlling terminal
// is a pty this test controls — see TestOpenInputInChildWithCtty. These
// cover the fallbacks, which must leave stdin in place.

func TestOpenInputKeepsStdinWithDeadlines(t *testing.T) {
	_, slave := openTestPTY(t) // opened via os.OpenFile: already pollable
	in, closeIn := openInputPath(slave, slave.Name())
	defer closeIn()
	if in != slave {
		t.Error("openInputPath replaced a stdin that already supports deadlines")
	}
}

func TestOpenInputRejectsTerminalThatIsNotStdins(t *testing.T) {
	// Neither pty is this process's controlling terminal, so they can't
	// be proven to be the same terminal: stdin must be kept.
	_, slaveA := openTestPTY(t)
	_, slaveB := openTestPTY(t)
	for _, path := range []string{slaveA.Name(), slaveB.Name()} {
		stdin := openBlocking(t, slaveA.Name())
		in, closeIn := openInputPath(stdin, path)
		if in != stdin {
			t.Errorf("openInputPath(%s) switched away from stdin without proving it's the same terminal", path)
		}
		closeIn()
	}
}

func TestOpenInputMissingTTYKeepsStdin(t *testing.T) {
	_, slave := openTestPTY(t)
	stdin := openBlocking(t, slave.Name())
	in, closeIn := openInputPath(stdin, "/nonexistent/tty")
	defer closeIn()
	if in != stdin {
		t.Error("openInputPath switched away from stdin when the tty path can't be opened")
	}
}
