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

<!-- 9-release-policy:start (the same text is in every 9-family CONTRIBUTING; edit all of them together) -->
## When to release

This repository is one of the [9 family](README.md#the-9-family),
which releases by one policy, so a release always means something to
the people who install it:

- **Keep the development branch current; release for users.**
  Dependency bumps, test pins and documentation can land at any time.
  A release is tagged only for a change this project's users would
  notice: a feature, a fix, a breaking change, or a fix in a dependency
  that reaches them. A change that is only a dependency bump or only
  documentation waits for the next real release. (Go builds with the
  newest version of a library that anything requires, so a program
  needn't be released just to use a newer library.)
- **Batch.** Let changes collect, and release related repositories
  together, as one set, rather than one release per change.
- **Make breaking changes stand out.** A change that can break a user's
  setup or scripts goes first in its CHANGELOG entry, under
  `### Breaking`, with the one line that fixes it. Group them into as
  few releases as possible.
- **Check what users will see.** A change to how something looks is
  checked on screen, in both light and dark terminals, before its
  release, not only by tests.
- **After a release,** update the versions in 9ramfs's `e2e/go.mod` and
  run its end-to-end tests. That file is the one record of which versions
  were tested together, so don't repeat them in a README.
- **Say when a release needs a newer sibling,** in its CHANGELOG entry:
  which one, and from what version.
<!-- 9-release-policy:end -->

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
