# Changelog

All notable changes to tui are documented in this file. The format
follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and
versions follow [Semantic Versioning](https://semver.org/); before
1.0, a minor version may change the API.

Entries up to 0.19.0 are the release notes as they were published,
gathered here when this file was started; 0.1.1 to 0.1.8, which had no
release notes, list their commits.

## [Unreleased]

## [0.20.0] - 2026-12-11

### Added

- `tui.BaseColorer`, an optional Model interface: a Model that returns
  base foreground and background colors owns its whole color scheme.
  After each frame, every cell left in the terminal's default color,
  blank space included, gets them. A style that sets only some colors
  is completed from the base instead of mixed with the terminal's own,
  which could put the terminal's text color on an app's own background
  (dark text on a dark panel in a light terminal).
- `style.Theme.Opaque()`, a theme with explicit `Foreground` and
  `Background` colors for its appearance, every role keeping its
  contrast against them (tested, as for the default themes).

## [0.19.1] - 2026-12-11

### Added

- Documentation: a [reference](docs/REFERENCE.md) (packages, the application
  model and focus, layout, every widget and the keys it handles,
  styling, embedding a terminal, testing without a terminal), this
  CHANGELOG, and [CONTRIBUTING.md](CONTRIBUTING.md).
- Release pages are published from this CHANGELOG when a tag is pushed.

### Changed

- The README has a Documentation section and describes the rest of the
  9 family.

## [0.19.0] - 2026-12-05

New: `TextAreaOptions.Edit`, an app-made edit to a mounted TextArea.

Set `Edit` to a `widget.TextAreaEdit{Seq, Start, End, Text, Cursor}` to replace the runes in `[Start, End)` with `Text` and put the cursor at `Cursor`, or, with no text change, just move the cursor. The edit is applied once, when `Seq` changes. A content change is one undo step, like a keystroke, and keeps the undo history before it; a cursor-only move adds no step. The selection is cleared, and `OnChange`, `OnCursorChange` and `OnSelectionChange` fire as for a keystroke, only when something changed.

**Why:** an app that showed its own change (a cut, a paste, text from elsewhere) by remounting the TextArea wiped its undo history. In 9ed, cut and paste couldn't be undone.

No breaking API changes.

## [0.18.0] - 2026-12-05

New: `tui.WindowTitler`, a declarative window title.

Give your `Model` a `WindowTitle() string` method, and `Run` calls it after every redraw (after the `Update`, and after `FocusAware.SetFocusedKey` has seen the latest focus). It writes the title only when it changes, so the terminal always shows the title for the current state. An empty title leaves the terminal's title alone. The previous title is saved before the first write and restored when `Run` returns.

**Why:** `SetTitle` (v0.17.0) is a Cmd, and `Run` executes every Cmd on its own goroutine, so two `SetTitle`s sent close together can be written in either order. In 9sh this left the title stuck on `9sh: <command>` after 11 of 40 quick commands; with `WindowTitler`, 0.

`SetTitle` stays, for one-off titles. No breaking API changes.

## [0.17.0] - 2026-12-04

New: `tui.SetTitle(title)` sets the terminal's window title, which is what a terminal tab, window manager or multiplexer pane shows for an app.

- `Run` writes it on its own goroutine (OSC 2), like `CopyToClipboard`, so it can't interleave with render output. Control characters are dropped, since a stray BEL or ESC would end the sequence early.
- The first `SetTitle` of a run saves the terminal's previous title (XTWINOPS title stack), and `Run` restores it when it returns. An app that never sets a title never touches the title stack.
- `term.WriteTitle`, `term.PushTitle` and `term.PopTitle` are the underlying writers.

This is the other direction from v0.16.0's `TerminalOptions.OnTitle`, which reads a hosted program's title.

No breaking API changes.

## [0.16.0] - 2026-12-04

New: a `Terminal` now tells its host about the program running in it.

- `TerminalOptions.OnTitle` is called with the child's window title (OSC 0/1/2) whenever it changes. Shells commonly set it to `user@host: dir`, editors to the file being edited.
- `TerminalOptions.OnClipboard` is called with each text the child asks to copy (an OSC 52 write). Before, these were dropped, so a hosted program's own copy command did nothing. A host forwards the copy by having `Update` return `tui.CopyToClipboard(text)`. With `OnClipboard` left nil, writes are dropped as before.
- `vt.Screen.TakeClipboardWrites()` exposes the same OSC 52 writes at the vt level. Clipboard queries are never answered, so a hosted program can't read the user's clipboard.

Both callbacks are delivered through `TakePendingMsg`, like `OnExit`.

No breaking API changes.

## [0.15.0] - 2026-12-03

New: `TextAreaOptions.TabWidth`. When positive, a TextArea draws a tab as blank columns reaching the next tab stop, counted from the start of the line (or of the screen row under SoftWrap), instead of one column. Cursor columns, Up/Down, clicks, horizontal scroll and wrapping all follow those columns; the buffer keeps the tab as one rune, and the cursor sits on the tab's first cell. Zero, the default, keeps the one-column tab.

No breaking API changes.

## [0.14.2] - 2026-12-03

Fix: vt now resets the scroll region to the full screen on resize, as xterm does. Screen.Resize only clamped the region when the screen shrank, so after a grow the old bottom margin stayed and output kept scrolling inside the old height, leaving blank rows below (e.g. a shell in a 9mux pane that grew by zoom, closing a neighbour, or a larger window). A program that sets its own region redraws on SIGWINCH and sets it again.

Docs: FocusAware's one-render lag is now described accurately: an Update that inserts or removes focusables at or before the focused one can flush a stale frame, and should request focus through FocusRequester.

No breaking API changes.

## [0.14.1] - 2026-12-01

Fix: truecolor now reaches the screen under Windows ConPTY (WSL in Windows Terminal). render wrote extended colors in the colon form without a colorspace slot (48:2:r:g:b), which ConPTY drops entirely, so frames drifted from what the renderer remembered (e.g. focus highlights left behind). Foreground and background now use the semicolon form (38;2;r;g;b, 38;5;n); underline color keeps the colon form with T.416's empty colorspace slot (58:2::r:g:b). vt now reads the semicolon form as exactly r;g;b, as xterm does, instead of guessing a colorspace field that misread sequences setting two colors at once.

No breaking API changes.

## [0.14.0] - 2026-11-29

New: term.OpenInput returns a terminal input file that supports read deadlines; App.Run now reads through it. Fixes capability probing (term.Probe never detected anything, since os.Stdin has no deadlines) and escape sequences split across reads decoding as Esc plus stray keys, common under WSL / Windows Terminal. Also fixes a soft-wrapped TextArea reflowing when the cursor moved near a gutter-width boundary (e.g. line 100).

No breaking API changes.

## [0.13.0] - 2026-11-15

### New feature

- `widget.TextArea` can soft-wrap long lines: new `TextAreaOptions.SoftWrap` field. Off by default, so long lines still scroll horizontally unless a caller turns it on. Lines break after a space or tab (mid-word only for a word wider than the row). The last column is kept for the end-of-line cursor. Can be toggled between frames.
- Display only: buffer content and every rune offset (`InitialCursor`, `OnCursorChange`, `Highlights`, selection) are unchanged. While wrapped, `Up`/`Down`/`PageUp`/`PageDown` move by screen row and `Home`/`End` stay whole-line. A `Gutter` shows on a line's first row only.

### Fix

- With a `Gutter` set, a mouse click in a `TextArea` landed the cursor the gutter's width too far to the right.

Built for [9ed](https://github.com/sandgorgon/9ed)'s Edit mode, where long Markdown/prose lines only scrolled sideways.

## [0.12.0] - 2026-09-22

### New feature

- `widget.Terminal` can now drive an arbitrary `pty.Stream`, not just a locally-spawned `Command`. New `TerminalOptions.Stream` field, alongside the existing `Command`. Lets a host attach a real terminal-emulator widget to any live connection — e.g. a remote job's own stdin/stdout — without a local pty involved at all.
- New `pty.Stream` interface (`Read`/`Write`/`Close`/`Resize`); `*pty.Pty` satisfies it directly, so the existing `Command` path is unchanged.

Built for [9sh](https://github.com/sandgorgon/9sh)'s `attach(job)`, so a `&pty` job (local or reached via `@host{}`) can take over the TUI's whole screen with a real terminal emulator instead of a plain raw-passthrough terminal.

## [0.11.0] - 2026-09-20

New feature:
- tui: a Model can implement the new optional FocusRequester interface
  (RequestedFocus() (idx int, ok bool)) to move keyboard focus as part of
  the Update that decided to. After every Dispatch, once the new tree has
  rendered, App asks the Model whether that Update requested focus and
  applies it immediately, as SetFocus would (an out-of-range index is
  ignored). The request belongs to that one Update; the Model clears it
  at the start of the next.

  SetFocusCmd's Msg is applied through Run's asynchronous channel, so
  input already waiting behind a focus-moving key (a paste, type-ahead,
  a key macro) could be routed before the focus change landed, to the
  widget focus was leaving. That matters to an application whose keys
  mean different things on different widgets, e.g. a pane multiplexer
  where a letter is a command on a title bar and text in a shell.

No breaking API changes: SetFocusCmd and FocusMsg are unchanged, and a
Model that doesn't implement FocusRequester is unaffected.

## [0.10.0] - 2026-09-20

New feature:
- tui: a RawKeyClaimer's release key (e.g. widget.Terminal's Ctrl+\) is
  now also reported to Model.Update as a new ReleaseMsg{Key, FromIndex,
  FromKey}. FromIndex/FromKey identify the widget that was released,
  captured before focus moves (FocusAware's SetFocusedKey lags a render
  behind and would already report the new target). Focus still moves
  onward by default; an Update that wants the release to mean something
  else, e.g. a pane multiplexer treating it as the start of its own
  navigation, returns SetFocusCmd to override where focus lands.

No breaking API changes: the release key is still consumed (never
forwarded to the widget, never dispatched as a raw KeyEvent), so a Model
that ignores ReleaseMsg behaves exactly as before.

## [0.9.0] - 2026-09-15

New feature:
- widget: TextArea and TextInput gain OnSelectionChange, a callback
  option mirroring OnCursorChange's shape (start, end int, ok bool)
  that fires whenever the widget's active text selection changes —
  extending/shrinking via Shift+movement or a mouse drag, or being
  dropped. The selection range was already tracked and rendered
  internally (editBuffer.selectionRange()) but never surfaced to
  callers, e.g. for a clipboard-copy command or a "N characters
  selected" indicator (#42).

No breaking API changes.

## [0.8.1] - 2026-09-11

Bug fix:
- style: DefaultDark/DefaultLight gave Theme.Accent and Theme.Info the
  identical RGB value, so any consumer coloring by semantic role
  rendered the two categories identically with no indication it was
  intentional (#40). Info now gets its own distinct indigo/blue-violet,
  chosen to also land on a different ANSI-16 slot than Accent, with a
  regression test following the same pattern used for the
  Success/Warning/Error triad.

No breaking API changes.

## [0.8.0] - 2026-09-10

New:
- widget.Terminal: scrollback viewing. vt.Screen already collected up
  to 10,000 lines of primary-screen scrollback (#38's own words) but
  had no consumer - mouse wheel and PageUp/PageDown now scroll it into
  view (skipped on the alt screen, where vim/htop/less manage their
  own scrolling), Paint blends scrollback lines above the live buffer
  with a "[scrollback N/M]" indicator, and new output or a forwarded
  keystroke snaps back to live. New TerminalOptions.Theme (indicator
  styling) and TerminalOptions.DisableScrollback (opt-out).

No breaking API changes.

## [0.7.0] - 2026-09-10

New:
- style: added Theme.Chrome and ChromeText() - a role dedicated to text
  painted on a Border-tinted chrome panel (a status bar, gutter, or
  similar using BorderStyle() as its background), contrast-tested
  against Border itself (>=4.5:1). The obvious prior pairing,
  MutedText() on Border, fell to ~1.2-1.5:1 contrast in the default
  themes - Muted is tuned to recede against the terminal background,
  not to survive on Border, and now documents that.

Bug fix:
- style: backed Border off its v0.6.2 overcorrected brightness just
  enough to leave any text color room to clear a real contrast minimum
  against it.

No breaking API changes.

## [0.6.2] - 2026-09-08

Bug fix:
- style: DefaultDark/DefaultLight's Border and Muted colors were below
  WCAG contrast minimums (Border ~1.65:1, Muted ~2.76:1 on dark), and
  Success/Warning/Error relied on hue alone to stay distinct - they
  collapsed under protanopia/deuteranopia simulation and, worse,
  downsampled to the same ANSI-16 gray on Color16 terminals (plain
  xterm, Linux console), defeating the purpose of the roles. Retuned
  all four to meet contrast minimums, stay separable under
  colorblindness simulation, and land on distinct ANSI-16 slots, with
  regression tests for each.

No breaking API changes.

## [0.6.1] - 2026-09-07

Bug fix:
- widget: Terminal's OnExit no longer fires from HandleEvent, which used
  to discard whatever real keystroke triggered exit detection — never
  forwarded to the (dead) pty, and never delivered to whatever widget a
  host swapped in on OnExit. New tui.PendingMsgSource interface lets
  Terminal report OnExit's Msg to App.Dispatch instead, so detection no
  longer costs an input event (Fixes #33)

No breaking API changes.

## [0.6.0] - 2026-09-07

widget: List/TextArea/TextInput/Select gain a Frameless option (fixes #31)
to skip drawing the border, for callers that already visually separate a
widget from its surroundings (e.g. their own Box margin). Extended beyond
the filed issue's List/TextArea scope to TextInput/Select, which share the
identical border-drawing and border-offset mouse-hit-testing pattern.

Also fixes a shared width<2||height<2 Paint guard that unconditionally
blocked the new frameless path even where it doesn't need border room —
most notably a frameless TextInput at its natural 1-row height.

No breaking API changes.

## [0.5.2] - 2026-09-07

Bug fixes:
- tui: App.HandleInput only invokes an active FocusScope's
  OutsideClicker for a genuine left-click press (Button == MouseLeft,
  !Drag), not for release/drag/wheel events landing outside overlay
  bounds — fixes Modal and CommandPalette both flashing closed on a
  button's own release event (Fixes #28)
- tui: App.Run() unconditionally restores cursor visibility
  ("\x1b[?25h") on exit, symmetric with the existing unconditional
  raw-mode/alt-screen restores — fixes the real terminal's cursor
  staying hidden after exit when the last-focused widget hid its own
  caret (Fixes #29)

No breaking API changes.

## [0.5.1] - 2026-09-06

Bug fixes:
- widget: Terminal now gates mouse-event forwarding on the child
  process's own DECSET mouse-mode state (vt.Screen.MouseMode())
  instead of forwarding every mouse event unconditionally — a plain
  shell with no mouse reporting enabled no longer receives raw SGR
  bytes as literal keyboard input (Fixes #26)
- widget: Terminal now encodes arrow/Home/End keys in the SS3 form
  ("ESC O A") when the child has enabled application cursor-key mode
  (DECCKM), instead of always using the legacy CSI form

No breaking API changes.

## [0.5.0] - 2026-09-03

New feature:
- tui: optional FocusAware interface (SetFocusedKey(key any)),
  called by App.render() right before View() with the Node.Key of
  whichever Focusable widget last held focus (nil if unkeyed,
  nothing focused, or an active FocusScope is in effect). Lets a
  Model make presentation decisions based on "is focus anywhere
  within this logical group of widgets" without tui needing a
  first-class grouping primitive (Fixes #24)

No breaking API changes.

## [0.4.1] - 2026-09-03

Bug fix:
- widget: TextArea gutter padding/separator columns now paint with
  the caller's own per-row Gutter style instead of a hardcoded
  theme.MutedText(), removing a mismatched seam when a caller paints
  the gutter as one colored panel (Fixes #22)

## [0.4.0] - 2026-09-02

Two bug fixes in TextArea.handleKey, plus a new editing feature:

- Fixes #20: Ctrl+Up/Ctrl+Down fell through to plain vertical movement
  instead of being left unclaimed, silently moving the cursor a host
  app's own Ctrl+Up/Down keybinding relied on being left alone.
- Same fix extended to Ctrl+PgUp/Ctrl+PgDown (same gap — these
  conventionally mean tab-switching in browsers/editors).
- New: Ctrl+Backspace/Ctrl+Delete now delete a whole word (reusing the
  word-boundary logic Ctrl+Left/Right's word-jump already has), instead
  of falling through to a plain single-rune delete.

No breaking API changes.

## [0.3.1] - 2026-09-02

Fixes a real ordering race (#18): a widget-sourced Cmd (e.g.
TextArea.OnCursorChange's callback) was deferred through Run's async
goroutine+channel Cmd machinery with no ordering guarantee against the
next input event's own synchronous Update call, so a caller tracking a
widget's live value (e.g. restoring cursor position across a tab/pane
switch) could observe a stale value. App.HandleInput now resolves a
widget-sourced Cmd synchronously before advancing to the next event,
while Update's own Cmd (which may legitimately do real async work)
stays on the normal async path. HandleInput's public []Cmd contract is
unchanged.

No breaking API changes.

## [0.3.0] - 2026-09-02

Adds TextArea.OnCursorChange (func(offset int) tui.Msg), called
whenever the cursor moves — navigation keys, mouse click/drag, or an
edit that relocates it — not just on content changes like OnChange.
Closes the read-side gap InitialCursor (v0.2.0) left open: a caller
could place the cursor at mount but had no way to observe where it
currently is or moves to. Filed as #15, fixed in #16.

No breaking API changes.

## [0.2.1] - 2026-09-01

Fixes widget.TextInput blanking the first rune of its placeholder
whenever the field is empty and focused (the cursor cell overwrote it
with a blank space instead of reverse-videoing the placeholder's own
leading character). Filed as #13, fixed in #14.

No breaking API changes.

## [0.2.0] - 2026-08-30

### TextArea: initial cursor offset and a line-number gutter

- **`TextAreaOptions.InitialCursor *int`** — places the cursor at a specific rune offset into `Value` when the field mounts, instead of the previous end-of-text default. A pointer, not a plain `int`, so `0` (start of the field) isn't confused with "not set."
- **`TextAreaOptions.Gutter func(lineIdx int) (string, cell.Style)`** — paints a right-aligned column to the left of each visible line (e.g. line numbers, diagnostic markers), sized to the widest string across the currently visible rows plus one separator column. Recomputed each frame from only the visible rows, so it stays cheap even on large documents.

Filed as #11 (surfaced building 9ed's "go to a line number" and "show line numbers" features), fixed in #12.

No breaking API changes.

## [0.1.13] - 2026-08-29

Renderer.Render now actually erases real terminal content on a
buffer-size change instead of assuming it's already blank: it reset
its own bookkeeping of "what the terminal shows" to a blank buffer on
resize but never told the real terminal to erase, so any cell blank in
both places produced no diff and stale content from a
differently-sized previous frame kept bleeding through (real terminals
don't clear on resize). Now emits \x1b[2J on a size change, after
resetting tracked SGR/hyperlink state to default first so the erase
doesn't paint blanks in a leftover color. Filed as #9, fixed in #10.

No breaking API changes.

## [0.1.12] - 2026-08-29

Let Run() honor an Update-triggered FocusMsg: FocusMsg{Index int} and
SetFocusCmd(idx int) Cmd, the same XxxMsg/Xxx(...) Cmd shape as Quit/
QuitMsg and CopyToClipboard/ClipboardMsg, let application logic (not
just literal Tab/click input) move focus during a live session by
returning tui.SetFocusCmd(idx) from Update. Run()'s msgCh switch now
applies it via the existing App.SetFocus (#5, v0.1.11) and redraws.
Filed as #7, extends #5.

No breaking API changes.

## [0.1.11] - 2026-08-29

Expose App.FocusIndex() and App.SetFocus(idx int) so application code
driving an App from the outside (e.g. a Model's own Update) can read or
directly set which focusable currently has focus, instead of having to
shadow-track App's private focusIdx/focusables state or replay synthetic
Tab keypresses. SetFocus reassigns focusIdx unconditionally and
re-renders, mirroring HandleInput's existing mouse-click-to-focus
behavior. Filed as #5.

No breaking API changes.

## [0.1.10] - 2026-08-29

Reconciler: keyed subtrees now survive moving to a new parent across
frames (splitting or unsplitting a pane no longer restarts a live
widget.Terminal's pty). reconcileChildren previously matched
Node.Key only among one parent's own previous children; reconcile now
builds a whole previous-tree key index up front that it falls back to
once a key misses locally, with disposal deferred to a single
end-of-pass sweep so a node still findable elsewhere in the tree isn't
torn down early. Filed as #3, proposal and full writeup in
docs/proposals/reconciler-cross-parent-key-reuse.md and docs/DESIGN.md.

No breaking API changes.

## [0.1.9] - 2026-08-20

Fix a control-rune and wide-rune cursor desync in the renderer and
TextArea:
- cell.Painter.SetCell/Fill stored control runes (TAB included)
  verbatim, so the renderer emitted a raw control byte a real terminal
  doesn't advance one column for, desyncing the renderer's cursor
  tracking from the terminal's actual cursor. Confirmed against a real
  terminal via a raw-byte PTY capture.
- TextArea separately never accounted for wide (CJK/emoji) runes in its
  column math, corrupting Painter.SetCell's own continuation-cell
  bookkeeping and desyncing scroll/click/vertical-move position
  tracking.
- Documents both fixes in DESIGN.md and the originating proposal.

No breaking API changes.

## [0.1.8] - 2026-08-17

- docs: mark textarea-navigation-keys proposal as accepted/implemented

## [0.1.7] - 2026-08-17

- docs: document TextArea's new navigation keys in GUIDE.md

## [0.1.6] - 2026-08-17

- widget: add PageUp/PageDown, Ctrl+Home/End, and Ctrl+Left/Right to TextArea

## [0.1.5] - 2026-08-16

- widget: add per-region styling to TextArea and List

## [0.1.4] - 2026-07-30

- CI: remove macOS from the test matrix

## [0.1.3] - 2026-07-26

- docs: add user-facing GUIDE.md for new users

## [0.1.2] - 2026-07-26

- widget: fix CommandPalette query cursor clobbering bg's Attr

## [0.1.1] - 2026-07-26

- widget: fix StatusBar center segment overwriting right segment
- widget: fix stringWidth disagreeing with Painter.Text on zero-width runes
- Fix Terminal cursor going invisible over reverse-video content
- gallery: fix TreeView Enter not collapsing nodes
- Fix TextArea ghost cursor after inserting a newline
- CI: bump actions/checkout and actions/setup-go to clear Node 20 deprecation
- CI: also trigger on push to develop
- docs: update macOS status now that CI has passed on real Mac hardware

## [0.1.0] - 2026-07-26

- The first tagged snapshot: the application model, layout, styling, input decoding, the widget catalog, the pty subsystem and the terminal emulator.

[Unreleased]: https://github.com/sandgorgon/tui/compare/v0.20.0...develop
[0.20.0]: https://github.com/sandgorgon/tui/compare/v0.19.1...v0.20.0
[0.19.1]: https://github.com/sandgorgon/tui/compare/v0.19.0...v0.19.1
[0.19.0]: https://github.com/sandgorgon/tui/compare/v0.18.0...v0.19.0
[0.18.0]: https://github.com/sandgorgon/tui/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/sandgorgon/tui/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/sandgorgon/tui/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/sandgorgon/tui/compare/v0.14.2...v0.15.0
[0.14.2]: https://github.com/sandgorgon/tui/compare/v0.14.1...v0.14.2
[0.14.1]: https://github.com/sandgorgon/tui/compare/v0.14.0...v0.14.1
[0.14.0]: https://github.com/sandgorgon/tui/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/sandgorgon/tui/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/sandgorgon/tui/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/sandgorgon/tui/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/sandgorgon/tui/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/sandgorgon/tui/compare/v0.8.1...v0.9.0
[0.8.1]: https://github.com/sandgorgon/tui/compare/v0.8.0...v0.8.1
[0.8.0]: https://github.com/sandgorgon/tui/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/sandgorgon/tui/compare/v0.6.2...v0.7.0
[0.6.2]: https://github.com/sandgorgon/tui/compare/v0.6.1...v0.6.2
[0.6.1]: https://github.com/sandgorgon/tui/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/sandgorgon/tui/compare/v0.5.2...v0.6.0
[0.5.2]: https://github.com/sandgorgon/tui/compare/v0.5.1...v0.5.2
[0.5.1]: https://github.com/sandgorgon/tui/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/sandgorgon/tui/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/sandgorgon/tui/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/sandgorgon/tui/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/sandgorgon/tui/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/sandgorgon/tui/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/sandgorgon/tui/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/sandgorgon/tui/compare/v0.1.13...v0.2.0
[0.1.13]: https://github.com/sandgorgon/tui/compare/v0.1.12...v0.1.13
[0.1.12]: https://github.com/sandgorgon/tui/compare/v0.1.11...v0.1.12
[0.1.11]: https://github.com/sandgorgon/tui/compare/v0.1.10...v0.1.11
[0.1.10]: https://github.com/sandgorgon/tui/compare/v0.1.9...v0.1.10
[0.1.9]: https://github.com/sandgorgon/tui/compare/v0.1.8...v0.1.9
[0.1.8]: https://github.com/sandgorgon/tui/compare/v0.1.7...v0.1.8
[0.1.7]: https://github.com/sandgorgon/tui/compare/v0.1.6...v0.1.7
[0.1.6]: https://github.com/sandgorgon/tui/compare/v0.1.5...v0.1.6
[0.1.5]: https://github.com/sandgorgon/tui/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/sandgorgon/tui/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/sandgorgon/tui/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/sandgorgon/tui/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/sandgorgon/tui/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/sandgorgon/tui/releases/tag/v0.1.0
