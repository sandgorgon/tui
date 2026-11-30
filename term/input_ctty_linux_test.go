//go:build linux

package term_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sandgorgon/tui/input"
	"github.com/sandgorgon/tui/pty"
	"github.com/sandgorgon/tui/term"
)

const openInputHelperEnv = "TUI_TERM_OPENINPUT_HELPER"

// TestOpenInputInChildWithCtty is the end-to-end regression for
// OpenInput: a child process whose stdin is a blocking pty — its
// controlling terminal, as for any program started from a shell — gets
// a deadline-capable input file, so Probe sees the terminal's replies
// and an arrow key whose bytes arrive in two reads (as ConPTY, e.g.
// WSL under Windows Terminal, can deliver them) still decodes as one
// key instead of a bare Escape plus stray keystrokes.
func TestOpenInputInChildWithCtty(t *testing.T) {
	if os.Getenv(openInputHelperEnv) != "" {
		t.Skip("running as the helper process")
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestOpenInputHelperProcess$")
	cmd.Env = append(os.Environ(), openInputHelperEnv+"=1")
	p, err := pty.Start(cmd)
	if err != nil {
		t.Skipf("pty.Start: %v", err)
	}
	defer p.Close()

	// The fake terminal: answer the probe, then send a split arrow key
	// once the child says it's decoding.
	var (
		mu  sync.Mutex
		out bytes.Buffer
	)
	done := make(chan struct{})
	go func() {
		defer close(done)
		answered, sentKey := false, false
		buf := make([]byte, 4096)
		for {
			n, err := p.Read(buf)
			mu.Lock()
			out.Write(buf[:n])
			s := out.String()
			mu.Unlock()
			if !answered && strings.Contains(s, "\x1b[c") {
				answered = true
				p.Write([]byte("\x1b[?62;22c\x1b[?2026;2$y"))
			}
			if !sentKey && strings.Contains(s, "DECODING") {
				sentKey = true
				p.Write([]byte("\x1b"))
				time.Sleep(15 * time.Millisecond) // well inside the Decoder's 50ms Escape timeout
				p.Write([]byte("[A"))
			}
			if err != nil {
				return
			}
		}
	}()

	waitErr := make(chan error, 1)
	go func() { waitErr <- cmd.Wait() }()
	select {
	case err := <-waitErr:
		if err != nil {
			mu.Lock()
			t.Fatalf("helper failed: %v\noutput: %q", err, out.String())
		}
	case <-time.After(10 * time.Second):
		cmd.Process.Kill()
		t.Fatal("helper timed out")
	}
	select {
	case <-done:
	case <-time.After(time.Second):
	}

	mu.Lock()
	got := out.String()
	mu.Unlock()
	for _, want := range []string{
		"stdin-deadline=unsupported", // precondition: the bug's trigger is present
		"reopened=true",
		"detected=true sync=true",
		fmt.Sprintf("event=%#v", input.KeyEvent{Key: input.KeyUp}),
	} {
		if !strings.Contains(got, want) {
			t.Errorf("helper output missing %q\nfull output: %q", want, got)
		}
	}
}

// TestOpenInputHelperProcess is the child half of
// TestOpenInputInChildWithCtty; it does nothing in a normal test run.
func TestOpenInputHelperProcess(t *testing.T) {
	if os.Getenv(openInputHelperEnv) == "" {
		t.Skip("only runs as TestOpenInputInChildWithCtty's helper process")
	}
	saved, err := term.MakeRaw(os.Stdin)
	if err != nil {
		t.Fatal(err)
	}
	defer term.Restore(os.Stdin, saved)
	say := func(format string, args ...any) { fmt.Fprintf(os.Stdout, format+"\r\n", args...) }

	if err := os.Stdin.SetReadDeadline(time.Time{}); errors.Is(err, os.ErrNoDeadline) {
		say("stdin-deadline=unsupported")
	}
	in, closeIn := term.OpenInput(os.Stdin)
	defer closeIn()
	say("reopened=%v", in != os.Stdin)

	caps, _ := term.Probe(in, os.Stdout, 2*time.Second, term.Capabilities{})
	say("detected=%v sync=%v", caps.Detected, caps.SynchronizedOutput)

	say("DECODING")
	ev, err := input.NewDecoder(in).Decode()
	if err != nil {
		t.Fatal(err)
	}
	say("event=%#v", ev)
}
