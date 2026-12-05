package vt

import (
	"bytes"
	"encoding/base64"
)

// osc dispatches a parsed OSC string's "Ps;Pt" payload: 0/1/2 (window/
// icon title), 8 (hyperlink) per docs/DESIGN.md §7, and 52 (clipboard
// write — see oscClipboard). Anything else is silently ignored.
func (s *Screen) osc(data []byte) {
	ps, pt, _ := bytes.Cut(data, []byte{';'})
	switch string(ps) {
	case "0", "1", "2":
		s.title = string(pt)
	case "8":
		s.oscHyperlink(pt)
	case "52":
		s.oscClipboard(pt)
	}
}

// maxPendingClipboard bounds how many OSC 52 writes a Screen holds for
// its host to collect (see TakeClipboardWrites). Only the newest
// matter — each one replaces the clipboard — so a child flooding them
// with no host draining the queue costs a fixed amount of memory.
const maxPendingClipboard = 8

// oscClipboard handles OSC 52's payload, "Pc;Pd": Pc names the target
// selection(s) (c, p, s, 0-7, or empty), which is ignored — the host
// decides where a copy goes; Pd is the text, base64-encoded. Only a
// write is recorded, for the host to pick up via TakeClipboardWrites.
// A query (Pd "?") is ignored rather than answered: replying would
// hand the child the contents of the user's clipboard, which a hosted
// program has no business reading. An empty Pd (a request to clear
// the clipboard) and invalid base64 are ignored too.
func (s *Screen) oscClipboard(pt []byte) {
	_, pd, ok := bytes.Cut(pt, []byte{';'})
	if !ok || len(pd) == 0 || string(pd) == "?" {
		return
	}
	text, err := base64.StdEncoding.DecodeString(string(pd))
	if err != nil {
		return
	}
	s.clipboard = append(s.clipboard, string(text))
	if n := len(s.clipboard); n > maxPendingClipboard {
		s.clipboard = s.clipboard[n-maxPendingClipboard:]
	}
}

// oscHyperlink handles OSC 8's payload, "params;URI" (params is
// typically empty or "id=..." and isn't used here). An empty URI
// closes the currently open hyperlink, per the OSC 8 convention.
func (s *Screen) oscHyperlink(pt []byte) {
	_, uri, ok := bytes.Cut(pt, []byte{';'})
	if !ok {
		uri = pt
	}
	s.currentHyperlink = string(uri)
}
