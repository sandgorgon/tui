# tui

A Go terminal-UI library with a full widget catalog and an embedded
VT100/xterm-compatible terminal emulator, built with **zero non-stdlib
dependencies**.

```
go get github.com/sandgorgon/tui
```

Status: pre-1.0, M0-M12 shipped (full widget catalog, PTY subsystem,
embedded terminal emulator, theming, fuzzing/golden tests/benchmarks/
examples gallery). No stable API yet — see
[`docs/DESIGN.md`](docs/DESIGN.md) §8 for the milestone table.

## What this is

- A complete TUI component library: layout, styling, input, and a full
  widget set (text, lists, tables, trees, forms, overlays, data viz).
  See `examples/gallery` for all of it running together in one app.
- A PTY subsystem with a full embedded VT100/xterm-compatible terminal
  emulator, capable enough to run a real shell, `vim`, `htop`, or `less`
  inside a pane — the building block for things like a terminal
  multiplexer or an embedded shell panel.
- Linux + macOS for v1 (Windows/ConPTY is a deferred, later phase).
  **macOS status:** implemented against Darwin's documented termios/pty
  ioctls and cross-compiles cleanly, but this project is developed and
  maintained entirely on Linux — no one on the project has Mac hardware
  to test or debug against. CI no longer runs a `macos-latest` leg (it
  briefly did and passed, but a CI-only pass with no one able to act on
  a Mac-specific failure isn't worth the false confidence). Treat Darwin
  support as unverified; see `pty/pty_darwin.go` and `term/term_darwin.go`
  if you hit anything Mac-specific, and contributions/reports from
  someone with real Mac hardware are welcome.

## Quick start

```go
package main

import (
	"fmt"
	"os"

	"github.com/sandgorgon/tui/cell"
	"github.com/sandgorgon/tui/input"
	"github.com/sandgorgon/tui/tui"
)

type model struct{}

func (m model) Init() tui.Cmd { return nil }

func (m model) Update(msg tui.Msg) (tui.Model, tui.Cmd) {
	if ke, ok := msg.(input.KeyEvent); ok && ke.Rune == 'q' {
		return m, tui.Quit()
	}
	return m, nil
}

func (m model) View() tui.Node {
	return tui.Text("hello, tui — press q to quit", cell.Style{})
}

func main() {
	if err := tui.NewApp(model{}, 80, 24).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

`Run` puts the terminal into raw mode and drives the app until `Update`
returns a `Cmd` that yields `tui.Quit()`. See `examples/todo` for a
complete Model with focus traversal and a retained `List` widget, and
`examples/gallery` for the full widget catalog exercised in one app.

## Documentation

- **New to the library?** The [guide](docs/GUIDE.md) walks through the
  concepts above in more depth: Model/Update/View, Msg/Cmd, layout
  constraints, retained widgets, and how input routing works.
- **Building something real?** The [reference](docs/REFERENCE.md) has
  every package, the rules of the application model and focus, every
  widget with the keys it handles, styling, embedding a terminal, and
  testing an app without a terminal.
- **Why is it like this?** The [design document](docs/DESIGN.md) and
  the [proposals](docs/proposals) behind later changes.
- The API: [pkg.go.dev](https://pkg.go.dev/github.com/sandgorgon/tui).
  Changes: [CHANGELOG.md](CHANGELOG.md). Contributing:
  [CONTRIBUTING.md](CONTRIBUTING.md).

## Design

The full architecture — layering, the component model, the PTY and VT
emulator design, the widget catalog, and the delivery roadmap — is in
[`docs/DESIGN.md`](docs/DESIGN.md). Two decisions worth calling out up
front:

- **Zero dependencies.** `go.mod` has no `require` lines at all, not even
  `golang.org/x/sys` or `golang.org/x/term`. Every syscall, ANSI sequence,
  and width table is implemented directly against the Go standard library.
- **Retained widgets, declarative diffing.** App code is written Elm-style
  (`Init`/`Update`/`View`), but `View()` returns a declarative node tree
  that's diffed and reconciled against retained widget instances — so
  ephemeral UI state (scroll position, cursor blink, in-progress edits)
  lives in the widgets, not in your application state. See §3.1 of the
  design doc for the full rationale.

<!-- 9-family:start (the same text is in every 9-family README; edit all of them together) -->
## The 9 family

This repository is one of a set of programs and libraries that bring
Plan 9's ideas (everything is a file, a per-process namespace built
with `bind`, and the 9P protocol between programs and machines) to an
ordinary Linux or macOS terminal. Each one is useful alone.

| Repository | What it is |
|---|---|
| [9sh](https://github.com/sandgorgon/9sh) | A login shell with a per-process namespace and the kyu scripting language. The others meet in its namespace. **Start here.** |
| [9mux](https://github.com/sandgorgon/9mux) | A terminal multiplexer whose panes can also browse a 9P server: files, 9sh's jobs, its history. |
| [9ed](https://github.com/sandgorgon/9ed) | A text editor that shows a file as cards (functions, sections) and reads and writes through 9sh's namespace. |
| [9vcs](https://github.com/sandgorgon/9vcs) | Version control for a small team, built on 9P, with no hosting platform. |
| [9ramfs](https://github.com/sandgorgon/9ramfs) | An in-memory 9P file server: scratch space to bind into 9sh or share with another machine. |
| [9p](https://github.com/sandgorgon/9p) | The Go library for the 9P protocol that all of them use (client, server, namespaces), plus the small `9pc` and `9ps` tools. |
| [9auth](https://github.com/sandgorgon/9auth) | The Go library for the identity and peer trust they share for mutual TLS between machines. |
| [tui](https://github.com/sandgorgon/tui) | The Go terminal-UI library that 9sh, 9mux and 9ed are drawn with. |

**Getting started:** install 9sh first and read its
[guide](https://github.com/sandgorgon/9sh/blob/master/docs/guide.md),
then add the others as you need them.

**Versions that work together.** They talk to each other over 9P, and
not every mix of old and new releases works (9vcs v0.2, for example,
needs 9sh v0.24.0 or later to find a repository through 9sh's
namespace). This set is tested together: 9ramfs's end-to-end tests
run 9sh, 9ed, `9pc` and 9vcs's storage against 9ramfs at exactly these
versions. 9mux, which runs without the others, is tested on its own.

| 9sh | 9ed | 9mux | 9vcs | 9ramfs | 9p (`9pc`, `9ps`) | 9auth | tui |
|---|---|---|---|---|---|---|---|
| v0.26.1 | v0.19.0 | v0.6.4 | v0.2.2 | v0.1.2 | v0.12.3 | v0.2.1 | v0.20.0 |
<!-- 9-family:end -->

## License

MIT — see [`LICENSE`](LICENSE).
