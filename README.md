# Scriptura Lite

A small terminal (TUI) text editor written in [Press](https://github.com/press-lang/press).
It follows the Bubble Tea model -> update -> view loop and steals a Go guest
package through Press's `steal()` mechanism.

## Requirements

- `press` tools on `PATH`: `rho`, `press_wasm_compiler`, `wasm_frontend_default`
- Go 1.24 or newer in `~/.rho/go/toolchain/usr/local/go` (or on `PATH`)
- LLVM 21 and `ld.lld` for `rho build`

## Build and run

```bash
./run.sh [file]
```

`run.sh` builds the project with `rho build`, prepares a small runtime store,
puts the terminal in raw mode, and runs the editor. Press `Ctrl+Q` to quit.

Run the build only:

```bash
PRESS_RHO_HOME="$PWD/.rho" ./run.sh --build-only
```

## Usage

- `./run.sh file.txt` opens `file.txt` (creates it on first save).
- `./run.sh` starts with an empty buffer.

| Key | Action |
|-----|--------|
| Arrow keys | Move the cursor |
| Home / End | Start / end of line |
| Page Up / Page Down | Move one page |
| Enter | New line |
| Tab | Insert two spaces |
| Backspace / Delete | Delete text |
| Ctrl+S | Save |
| Ctrl+O | Open a file (type its path, Enter; Esc cancels) |
| Ctrl+N | New empty buffer |
| Ctrl+Q | Quit |

The status bar shows `row:col`, line count `L:n`, `*` when modified, and the
last message (`SAVED`, `LOADED`, `LOAD FAILED`, ...).

## Project layout

- `pressSRC/main.pressl` - the editor: model, key update, ANSI view
- `guest/bubbletea.go` - Go guest package stolen by the editor; it provides
  terminal I/O, file loading/saving and the launch configuration
- `rho.list` - Press dependency record
- `run.sh` - build and launch wrapper
- `tests/test_tui.py` - pty tests for editing, saving and opening files

## Tests

```bash
python3 tests/test_tui.py
```

The tests build the editor with `rho build`, start it in a pseudo terminal,
send keys, and check the saved files and screen text. CI runs the same tests
on Linux (`.github/workflows/ci.yml`).

## Notes on the Go guest

The real `github.com/charmbracelet/bubbletea` package cannot run in Press's
`wasm32-wasip1` lane: it needs `termenv` and Unix terminal syscalls that WASI
preview 1 does not have. The project therefore steals a local Go guest package
named `bubbletea` that provides Bubble Tea-style terminal primitives (raw byte
input, buffered ANSI output, cursor movement, file read/write) as scalar
functions. `pressSRC/main.pressl` implements the Bubble Tea model/update/view
loop on top of those primitives.

`run.sh` links the guest's preopen directory to the working directory (`fs/`)
and to `/` (`root/`), so relative and absolute paths work from the editor.
