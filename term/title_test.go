package term

import (
	"bytes"
	"testing"
)

func TestWriteTitleFormat(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteTitle(&buf, "9sh: make test"); err != nil {
		t.Fatalf("WriteTitle: %v", err)
	}
	if got, want := buf.String(), "\x1b]2;9sh: make test\x07"; got != want {
		t.Errorf("WriteTitle = %q, want %q", got, want)
	}
}

func TestWriteTitleDropsControlCharacters(t *testing.T) {
	var buf bytes.Buffer
	_ = WriteTitle(&buf, "a\x07b\x1b]c\nd\u009ce")
	if got, want := buf.String(), "\x1b]2;ab]cde\x07"; got != want {
		t.Errorf("WriteTitle = %q, want %q (control characters would end the sequence early)", got, want)
	}
}

func TestPushPopTitle(t *testing.T) {
	var buf bytes.Buffer
	_ = PushTitle(&buf)
	_ = PopTitle(&buf)
	if got, want := buf.String(), "\x1b[22;0t\x1b[23;0t"; got != want {
		t.Errorf("Push+Pop = %q, want %q", got, want)
	}
}
