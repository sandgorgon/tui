# tui reference

What each package is for, the rules of the application model, every
widget and the keys it handles, and how to test an app without a
terminal. Start with the [guide](GUIDE.md); the
[design document](DESIGN.md) explains why things are the way they
are; [pkg.go.dev](https://pkg.go.dev/github.com/sandgorgon/tui) has
every type and function.

## Packages

Import paths start with `github.com/sandgorgon/tui`. Most apps need
only `tui`, `widget`, `layout`, `cell`, `input` and `style`.

| Package | What it is | You use it to |
|---|---|---|
| `tui` | The application model: `App`, `Model`, `Node`, `Cmd`, `Msg`, focus. | Run an app. |
| `widget` | The widget catalog (below). | Build screens. |
| `layout` | A one-pass constraint solver: `Length`, `Percent`, `Ratio`, `Min`, `Max`, `Fill`. | Size a `tui.Box`'s children. |
| `cell` | The cell grid: `Cell`, `Style`, `Color`, `Buffer`, `Painter`. | Style text; paint a custom widget. |
| `input` | Decodes terminal input into `KeyEvent`, `MouseEvent`, `PasteEvent`, `FocusEvent`. | Handle keys and the mouse. |
| `style` | Themes (`Default`, `DefaultDark`, `DefaultLight`, `DetectAppearance`) and a style builder. | Color an app consistently, light or dark. |
| `term` | Raw mode, capability probing, resize, window title, clipboard (OSC 52). | Rarely directly: `App.Run` does it. |
| `render` | Diffs two frames and writes the ANSI that turns one into the other. | Rarely directly. |
| `pty` | Pseudo-terminals: `Open`, `Start(cmd)`, resizing. | Run a program in a terminal you control. |
| `vt` | A VT100/xterm emulator: `Parser` driving a `Screen`. | Show a program's screen in a widget. |

The module has no dependencies outside the Go standard library. It
works on Linux; macOS is implemented but untested (see the README).

## The application model

An app is a `tui.Model`:

| Method | Called | Must |
|---|---|---|
| `Init() Cmd` | Once, when `Run` starts. | Return work to start, or nil. |
| `Update(Msg) (Model, Cmd)` | For every message: input, a `Cmd`'s result, a widget's event. | Not block or do I/O: return a `Cmd` for that. |
| `View() Node` | After every update. | Describe the whole frame; it is diffed against the last one. |

- **`Cmd`** is `func() Msg`, run on its own goroutine; its result
  comes back to `Update`. A nil `Cmd`, or one returning nil, does
  nothing. `tui.Batch(cmds...)` runs several.
- **Built-in commands:** `tui.Quit()` ends `Run`;
  `tui.SetTitle(s)` sets the window title (restored when `Run`
  returns); `tui.CopyToClipboard(s)` copies with OSC 52;
  `tui.SetFocusCmd(i)` moves focus to the i-th focusable widget.
- **`Node`** constructors: `tui.Text`, `tui.Box(direction,
  tui.Child(constraint, node)...)`, `tui.Focusable(key, node,
  onEvent)`, `tui.Component(key, props, newWidget)`, and the `widget`
  functions.
- **Keys and identity.** A widget keeps its state (cursor, scroll,
  undo history) from frame to frame as long as its node is in the
  same place, or has the same `key`. Give a key to anything that moves
  between frames, or it starts over.
- **Business state vs widget state.** What your app means (which row
  is selected, which tab is open) lives in your Model and is passed in
  every frame. What only the screen needs (scroll offset, an edit in
  progress) lives in the widget. `TextInput` and `TextArea` own their
  text after they mount: `Value` is only the starting text; read
  changes through `OnChange`.

### Focus

- Tab and Shift-Tab move focus among focusable nodes in tree order. A
  click focuses what it lands on.
- `App.FocusIndex()` and `App.SetFocus(i)` read and set it from
  outside; `tui.SetFocusCmd(i)` from `Update`.
- A widget that needs Tab itself claims it while focused: `TextArea`
  always, `Terminal` with `WantsRawTab`. Its **release key** gives
  focus back: Esc for `TextArea`, Ctrl+\ for `Terminal`, either
  changeable with `ReleaseKey` in its options. `Update` then gets a `tui.ReleaseMsg`.
- An open `Modal` or `CommandPalette` keeps focus inside itself until
  it closes.

### Optional interfaces

A Model may implement:

| Interface | To |
|---|---|
| `FocusAware` | Learn the key of the focused widget, just before `View`. |
| `FocusRequester` | Move focus as part of the same update, before any input that is already waiting is delivered. |
| `WindowTitler` | Keep the window title in step with your state. |
| `BaseColorer` | Own the base text and background colors: every cell left in the terminal's default color gets them (see [Styling](#styling)). |

A custom widget (a `tui.Widget`: `Reconcile`, `Paint`, `HandleEvent`,
and focus methods) may implement `RawKeyClaimer`, `FocusScope`,
`OverlayPainter`, `OverlayBounds`, `OutsideClicker` or
`PendingMsgSource`. Their doc comments describe each; `widget`'s own
widgets are the examples.

## Layout

`tui.Box(layout.Vertical, ...)` stacks children; `layout.Horizontal`
puts them side by side. Each child's constraint says how much of the
Box it gets:

| Constraint | Gets |
|---|---|
| `layout.Length(n)` | exactly n cells |
| `layout.Percent(p)` | p% of the Box |
| `layout.Ratio(a, b)` | a/b of the Box |
| `layout.Min(n)` | at least n, more if there's room |
| `layout.Max(n)` | at most n |
| `layout.Fill(w)` | a share of what's left, weighted by w |

Layout runs every frame against the current size, so an app resizes
with no code of its own. Widgets don't measure themselves: a
`Viewport` is told its content's height.

## Widgets

All in package `widget`. **Caller-driven** widgets show your state and
hand you events (through `onEvent`) to change it: they don't move
their own cursor. **Self-contained** ones handle their own keys and
report results through callbacks.

| Widget | Kind | What it is |
|---|---|---|
| `Paragraph(text, style)` | display | Word-wrapped text. |
| `StatusBar(left, center, right, bg)` | display | A one-line bar with three aligned groups. |
| `ProgressBar(fraction, opts)` | display | Determinate or indeterminate progress. |
| `Spinner(opts)` | display | A one-cell spinner. |
| `List(items, cursor, opts, onEvent)` | caller-driven | A scrolling list, optionally multi-select or frameless. A click arrives with `Y` set to the item's index. |
| `Table(columns, rows, cursor, opts, onEvent)` | caller-driven | A virtualized grid. Shift+Left/Right resize the current column; sorting is yours (the header shows it). |
| `Tree(rows, cursor, theme, onEvent)` | caller-driven | An expand/collapse tree over rows you flatten. |
| `Select(options, selected, cursor, opts, onEvent)` | caller-driven | A dropdown that opens in place (`opts.Open`). |
| `Tabs(labels, active, theme, onEvent)` | caller-driven | A strip of tab labels. |
| `RadioGroup(options, selected, theme, onEvent)` | caller-driven | One of several. |
| `CheckboxGroup(options, checked, cursor, theme, onEvent)` | caller-driven | Any of several. |
| `TextInput(opts)` | self-contained | A one-line text field with undo. |
| `TextArea(opts)` | self-contained | A multi-line text field with undo, selection and optional wrapping. |
| `CommandPalette(commands, opts)` | self-contained | A fuzzy-search command list overlay. |
| `Modal(body, opts)` | container | A centered dialog that covers the screen while open. |
| `Viewport(child, height)` | container | Scrolls a child taller than its space (Up/Down, PgUp/PgDn, Home/End). |
| `Terminal(opts)` | self-contained | A real program on a pty, shown through the emulator. |

### Keys

**TextInput** and **TextArea**:

| Key | Does |
|---|---|
| Left, Right, Home, End | Move the cursor (Home/End: start and end of the line). |
| Ctrl+Left, Ctrl+Right | Move by word (TextArea). |
| Ctrl+Home, Ctrl+End | Start and end of the text (TextArea). |
| Up, Down, PgUp, PgDn | Move by line or page (TextArea). |
| Shift + a move | Extend the selection. |
| Backspace, Delete | Delete a character, or the selection. |
| Ctrl+Backspace, Ctrl+Delete | Delete a word (TextArea). |
| Ctrl+Z, Ctrl+Y | Undo, redo. |
| Enter | Submit (TextInput); a new line (TextArea). |
| Ctrl+Enter | Submit (TextArea). |
| Tab | A tab character (TextArea, which claims Tab). |
| Esc | Give focus back (TextArea's default release key). |

TextArea leaves Ctrl+Up/Down/PgUp/PgDn alone for the app to use.

**CommandPalette:** type to filter, Up/Down to choose, Enter to run,
Esc to close; Left/Right/Home/End/Backspace/Delete edit the query.

**Terminal:** keys go to the program. With `WantsRawTab` set, Tab goes
to it too (for a shell's completion), and the release key (default
Ctrl+\) gives focus back; without it, Tab moves focus as usual.

## Styling

`cell.Style` is a foreground, a background and attributes; set it
directly, or derive it from a `style.Theme`. `style.Default(
style.DetectAppearance(os.Getenv))` picks the light or dark theme from
the environment. Themes leave plain text in the terminal's own colors
and color only roles: `Primary`, `Secondary`, `Accent`, `Muted`,
`Border` and more. Widgets take a `Theme` in their options.

To own every color instead, so the app looks the same in any terminal
and never puts the terminal's text color on a background of its own
(dark text on a dark panel, in a light terminal), use
`theme.Opaque()`, which gives the theme explicit `Foreground` and
`Background` colors for its appearance, and have the Model implement
`tui.BaseColorer`:

```go
func (m *model) BaseColors() (fg, bg cell.Color) {
	return m.theme.Foreground, m.theme.Background
}
```

After each frame, every cell whose foreground or background is still
the terminal default (including blank space) gets these, so a style
that sets only a foreground, say, gets the theme's background.

## Embedding a terminal

`widget.Terminal(widget.TerminalOptions{...})` is the easy way: give
it a `Command` (an `*exec.Cmd`) and it starts it on a pty, feeds its
output through `vt`, and paints the screen. `OnExit`, `OnTitle` and
`OnClipboard` turn the program's exit, title changes and clipboard
writes into messages for `Update`. For something the widget doesn't do, use the
pieces: `pty.Start(cmd)` for the process, `vt.NewParser()` and
`vt.NewScreen(cols, rows)` for the emulator. `examples/multiplexer`
and `examples/ptyshell` do it by hand.

## Testing an app

An `App` runs without a terminal:

```go
app := tui.NewApp(model, 80, 24)               // renders the first frame
app.HandleInput(input.KeyEvent{Rune: 'j'})     // returns Cmds to run, if any
app.Dispatch(myMsg)                            // as if a Cmd returned myMsg
row := app.Buffer()                            // the current frame's cells
app.Resize(100, 30)
```

Run the `Cmd`s yourself (call them and `Dispatch` their results) to
step an app deterministically. `App.InitCmd()` is `Init`'s Cmd, which
`NewApp` doesn't run.

## Examples

| Example | Shows |
|---|---|
| `examples/todo` | A complete small app: a counter and a list, with focus. |
| `examples/gallery` | Every widget. |
| `examples/staticlayout` | Nested layout: header, footer, sidebar, panels. |
| `examples/rawecho` | Raw input decoding: prints each event. |
| `examples/ptyshell` | A shell on a pty through `vt`. |
| `examples/multiplexer` | Several terminals side by side. |

Run one with `go run ./examples/gallery`.
