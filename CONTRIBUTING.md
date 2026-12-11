# Contributing to tui

Thanks for helping. tui is a small library with a few firm rules;
this file is what you need to know before sending a change.

## Getting started

```
git clone https://github.com/sandgorgon/tui
cd tui
go test ./...
go run ./examples/gallery
```

You need Go 1.26 or later. Development happens on Linux; macOS is
implemented but has nobody to test it, so a report or fix from real
Mac hardware is especially welcome.

## Branches

- `develop` is where work lands. Branch from it, and open your pull
  request against it.
- `main` is what is released. A release is a pull request from
  `develop` to `main`, then a tag on `main` (`vX.Y.Z`), which
  publishes the release page from this repository's CHANGELOG.

## The rules

- **No dependencies.** `go.mod` has no `require` lines, not even
  `golang.org/x/...`; CI fails if one appears. Implement what you need
  against the standard library.
- **Update and View never block.** Anything slow is a `Cmd`.
- **Business state in the Model, screen state in the widget.** A
  widget takes what the app means (a selected row) as a prop every
  frame, and keeps only what the screen needs (scroll, an edit in
  progress). See [DESIGN.md](docs/DESIGN.md) §3.1.
- **Every focus trap has a way out.** A widget that claims Tab must
  have a release key.
- **No breaking API change without a minor version** and a CHANGELOG
  entry that says what to change.

## Before you send a pull request

```
gofmt -l .                # prints nothing
go vet ./...
go test -race ./...
go test ./input/... -run='^$' -fuzz=FuzzDecode -fuzztime=20s
go test ./vt/...    -run='^$' -fuzz=FuzzParser -fuzztime=20s
```

CI runs the same. A change to input decoding or the emulator should
add cases to its tests, and seeds to the fuzz corpus if it parses new
input.

## Documentation

A change people will notice belongs in the docs:

- [CHANGELOG.md](CHANGELOG.md), under `[Unreleased]`: what changed,
  why, and whether the API broke.
- The [guide](docs/GUIDE.md) for a concept a new user meets; the
  [reference](docs/REFERENCE.md) for a widget, a key, an option or a
  rule; doc comments for every exported name.
- A larger design question goes in `docs/proposals/` first, as the
  existing proposals do, and its outcome in
  [DESIGN.md](docs/DESIGN.md) §9.
- The "The 9 family" section of the README is the same in every
  9-family repository, between `9-family:start` and `9-family:end`
  markers. Change it in all of them at once.

## Reporting a problem

Open an issue with the terminal (and its version) you saw it in,
what you did, what you expected and what happened. For a rendering or
input problem, `go run ./examples/rawecho` shows the exact events your
terminal sends.
