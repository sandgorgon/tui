package tui

import (
	"github.com/sandgorgon/tui/cell"
	"github.com/sandgorgon/tui/input"
)

// Msg is anything fed into Model.Update: a decoded input.Event, the
// result of a Cmd, or an application-defined type. There's no
// interface to implement — any value can be a Msg, and Update
// type-switches on it.
type Msg any

// Cmd is a unit of asynchronous work. The App runs it on its own
// goroutine and feeds the Msg it returns back into the event loop,
// exactly like Elm/bubbletea's command pattern — the mechanism that
// keeps all Model mutation on the single event-loop goroutine even
// though the work producing a Msg (a timer, an I/O call, ...) doesn't
// run there. A nil Cmd (or a Cmd returning a nil Msg) does nothing.
type Cmd func() Msg

// Model is implemented by application state. Update and View must not
// block or do I/O directly — real work belongs in a Cmd returned from
// either, so the event-loop goroutine that calls them never stalls.
type Model interface {
	// Init returns the Cmd (if any) to run once, immediately after the
	// App starts, before the first View.
	Init() Cmd
	// Update handles msg, returning the next Model and an optional Cmd
	// to run as a result.
	Update(msg Msg) (Model, Cmd)
	// View describes the current frame as a Node tree.
	View() Node
}

// FocusAware is an optional interface a Model can implement to learn
// which focusable widget currently holds keyboard focus, identified
// by the Node.Key its Node was given (nil for an unkeyed widget, or
// if nothing is focused, or if focus is currently inside an active
// FocusScope — a Modal/CommandPalette's own scoped body isn't key-
// addressable this way; see collectFocusablesAndKeys). App.render()
// calls SetFocusedKey immediately before View(), so a Model can
// consult it while building the frame.
//
// The key reported is the one at the current focus index in the
// *previous* render's focus order — the new tree's order isn't known
// until View() returns. A focus move on its own (Tab/Shift-Tab, a
// click, SetFocus, a FocusRequester request) is reported correctly,
// since the index is updated before the render that reports it. What
// lags is a change to the tree itself: when an Update inserts or
// removes a focusable at or before the focused one (or the index gets
// clamped because the tree shrank), the frame View() builds still
// names whichever widget used to sit at that index, which may be one
// that no longer exists.
//
// The next render() catches up, but nothing guarantees one happens
// before the frame reaches the terminal. Some paths do render again:
// App.handleInput re-renders after forwarding an event to the focused
// widget, and Dispatch re-renders when a FocusRequester asks for
// focus. A Msg applied on its own — a Cmd's result arriving through
// Run's channel, or a widget's Cmd resolved after its event — gets a
// single render, and Run flushes that stale frame and keeps it until
// the next one. An Update that changes the tree in a way that moves
// focus to a different widget should therefore also request focus
// through FocusRequester (its render reads the key from the new tree),
// or the Model should derive the look from its own state rather than
// from the reported key.
//
// This exists so a Model can make presentation decisions that depend
// on "is focus currently anywhere within this logical group of
// widgets" — e.g. a pane multiplexer highlighting a pane's title bar
// while focus is on any of that pane's own focusables, not just the
// title bar itself — without tui needing a first-class grouping
// primitive: the Model compares the reported key against its own
// key-naming convention.
type FocusAware interface {
	SetFocusedKey(key any)
}

// FocusRequester is an optional interface a Model can implement to move
// keyboard focus as part of the Update that decided to, instead of
// returning SetFocusCmd. A Cmd's Msg is applied later, through Run's
// asynchronous channel, so input already waiting (a paste, type-ahead,
// a key macro) can be read and routed before the focus change lands —
// to whatever widget had focus a moment earlier. That is harmless for
// most applications but wrong for one whose keys mean different things
// on different widgets, such as a pane multiplexer where a letter is a
// command on a title bar and text in a shell.
//
// After every Dispatch, once the new tree has been rendered (so the
// index space is the one the new frame's focus order defines), App asks
// the Model whether the Update that just ran requested focus, and if so
// applies it immediately, exactly as SetFocus would: an out-of-range
// index is ignored. The request belongs to that one Update — a Model
// should report ok only for the Update that made it, and clear it at
// the start of the next, or the stale request would refocus on every
// later Dispatch.
type FocusRequester interface {
	RequestedFocus() (idx int, ok bool)
}

// QuitMsg, produced by Quit, tells the App to stop its Run loop.
type QuitMsg struct{}

// Quit is a Cmd that ends the App's Run loop. Returning it from Update
// (typically as `return m, tui.Quit()`) is the normal way for an
// application to exit.
func Quit() Cmd {
	return func() Msg { return QuitMsg{} }
}

// ClipboardMsg, produced by CopyToClipboard, tells Run to write Text
// to the system clipboard.
type ClipboardMsg struct{ Text string }

// CopyToClipboard is a Cmd that copies text to the system clipboard
// via OSC 52 (term.WriteClipboard) — the complementary answer to
// mouse reporting breaking the terminal's own native click-drag
// selection (see docs/DESIGN.md §9): an app-initiated copy that
// doesn't depend on it. It's usable from Update (`return m,
// tui.CopyToClipboard(text)`, the same shape as Quit()) or from a
// widget's onEvent callback, which can simply return ClipboardMsg{Text:
// text} directly as its Msg — HandleEvent's existing "wrap whatever
// onEvent returns in a Cmd" plumbing (see Focusable, List, ...) already
// turns that into the same thing.
//
// This Cmd deliberately does not write anything itself: doing so from
// its own goroutine could interleave, byte for byte, with the App's
// own render output on the same stdout, since both would be
// concurrent writers with no shared lock. Instead it returns
// ClipboardMsg, which Run recognizes and writes on its own single
// goroutine — the same one already responsible for all terminal
// output, so there's nothing to interleave with.
func CopyToClipboard(text string) Cmd {
	return func() Msg { return ClipboardMsg{Text: text} }
}

// TitleMsg, produced by SetTitle, tells Run to set the terminal's
// window title.
type TitleMsg struct{ Title string }

// SetTitle is a Cmd that sets the terminal's window/tab title (OSC 2,
// term.WriteTitle) — what a terminal tab, a window manager or a
// multiplexer pane shows for this app. Like CopyToClipboard it writes
// nothing itself: Run writes it on its own goroutine, so it can't
// interleave with render output. The first SetTitle of a run also
// saves the terminal's previous title (term.PushTitle), and Run puts
// it back when it returns (term.PopTitle), so an app's title doesn't
// outlive it on terminals with a title stack.
//
// Run executes every Cmd on its own goroutine, so two SetTitles issued
// close together can be written in either order, leaving the older
// title showing. For a title that follows the app's state, implement
// WindowTitler instead; SetTitle suits a one-off title.
func SetTitle(title string) Cmd {
	return func() Msg { return TitleMsg{Title: title} }
}

// WindowTitler is an optional interface for a Model that names the
// terminal's window/tab title from its own state, the way View names
// its screen. Run calls WindowTitle after every redraw (so after any
// Update, and after FocusAware.SetFocusedKey has seen the latest focus)
// and writes it (term.WriteTitle) only when it differs from what it
// last wrote, so the terminal always ends up showing the title for the
// current state. An empty title leaves the terminal's title alone.
//
// As with SetTitle, the terminal's previous title is saved before the
// first write and restored when Run returns.
type WindowTitler interface {
	WindowTitle() string
}

// BaseColorer is an optional interface for a Model that owns its whole
// color scheme instead of leaving the base text and background colors
// to the terminal. After each frame is painted, every cell whose
// foreground or background is the terminal default (the zero
// cell.Color, which is also what blank, unpainted cells have) gets
// BaseColors' fg or bg instead — so the screen is filled with bg, and a
// style that sets only some colors (a highlight's Fg, a panel's Bg) is
// completed from the base rather than mixed with whatever colors the
// terminal happens to use. Without it, a Model that paints its own
// backgrounds can put the terminal's default text on a background it
// never meant that text for: dark text on a dark panel in a light
// terminal. Return the zero Color for either to leave that one to the
// terminal; style.Theme.Opaque gives a theme explicit ones.
type BaseColorer interface {
	BaseColors() (fg, bg cell.Color)
}

// ReleaseMsg is delivered to Model.Update when the focused
// RawKeyClaimer's ReleaseKey is pressed, in place of the raw KeyEvent
// (which is consumed, never forwarded to the widget or to Update).
// Focus has already moved onward by the time Update runs — the default
// behavior, unchanged for a Model that ignores this Msg — so a Model
// that wants the release to mean something else (e.g. a pane
// multiplexer treating it as the start of its own navigation mode)
// returns SetFocusCmd from Update to override where focus ended up.
//
// FromIndex is the focus index (see App.FocusIndex) of the widget that
// was released, and FromKey its Node.Key (nil if it was unkeyed) —
// captured before focus moved, since FocusAware's SetFocusedKey lags a
// render behind and would already report the new target.
type ReleaseMsg struct {
	Key       input.KeyEvent
	FromIndex int
	FromKey   any
}

// FocusMsg, produced by SetFocusCmd, tells Run to move focus to Index
// via the App's own SetFocus (see app.go) — the same index space
// FocusIndex/SetFocus already use, and the same silent-no-op behavior
// on an out-of-range Index.
type FocusMsg struct{ Index int }

// SetFocusCmd is a Cmd that moves focus to idx, the missing
// during-Run() counterpart to calling App.SetFocus directly (only
// usable by code holding *App before Run starts). Returning it from
// Update (`return m, tui.SetFocusCmd(idx)`, the same shape as Quit()
// and CopyToClipboard()) lets application logic — not just literal
// Tab/click input — move focus in a live session: a numbered tab-jump
// hotkey, restoring focus after a modal closes, a wizard advancing to
// its next field, and so on.
func SetFocusCmd(idx int) Cmd {
	return func() Msg { return FocusMsg{Index: idx} }
}

// BatchMsg, produced by Batch, tells the App to run each Cmd
// concurrently rather than treating BatchMsg itself as an application
// Msg — Update never sees a BatchMsg.
type BatchMsg []Cmd

// Batch returns a Cmd that runs every non-nil Cmd in cmds concurrently,
// each feeding its own resulting Msg back into the event loop
// independently (there's no combined result to wait for). Useful when
// Update needs to kick off more than one piece of async work in
// response to a single Msg.
func Batch(cmds ...Cmd) Cmd {
	var filtered []Cmd
	for _, c := range cmds {
		if c != nil {
			filtered = append(filtered, c)
		}
	}
	if len(filtered) == 0 {
		return nil
	}
	return func() Msg { return BatchMsg(filtered) }
}
