# Contributing to Scriptura Lite

Scriptura Lite is a Press project. The editor lives in `pressSRC/main.pressl`
and the stolen Go terminal guest lives in `guest/bubbletea.go`.

## Build and run

```bash
./run.sh
```

`run.sh` refreshes the Go sandbox manifest and `pressINDEX`, runs
`rho build`, sets up the runtime store with `fs/` and `root/` links, puts the
terminal in raw mode, and starts `./scripturalite`.

Build only:

```bash
PRESS_RHO_HOME="$PWD/.rho" ./run.sh --build-only
```

## Packages

Build packages locally with `packaging/build-deb.sh`, `packaging/build-rpm.sh`
or `packaging/build-arch.sh`. Each script takes the binary path and an output
directory (default: `scripturalite` and `dist/`).

- `.github/workflows/packages.yml` builds the editor and all three packages on
  pushes, pull requests and manual runs.
- `.github/workflows/release.yml` runs the tests, builds all three packages and
  creates a GitHub release when a `v*` tag is pushed.

## Guidelines

- **Editor logic stays in Press.** Model, key handling, and view code belong in
  `pressSRC/main.pressl`.
- **The Go guest stays small.** `guest/bubbletea.go` only exposes scalar
  terminal and file primitives to Press; it does not hold editor state.
- **Refresh the Go guest.** `rho build` caches custom-steal commands, so
  `run.sh` deletes `.rho/go/.rho-environment.json`, `.rho/go/bubbletea.go`
  and `pressINDEX` before building. Do the same if you change
  `guest/bubbletea.go` and build with `rho build` directly.
- **Keep the source style.** Press blocks use commas between expressions; put
  comments only between top-level statements, not inside blocks.

## Checking the change

Run the tests:

```bash
python3 tests/test_tui.py
```

You can also run `./run.sh`, edit a file, save with Ctrl+S, and reopen it with
Ctrl+O. Check the saved file on disk.
