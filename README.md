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

`run.sh` builds the project with `rho build` when the editor binary is missing
or older than its sources, prepares a small runtime store, puts the terminal
in raw mode, and runs the editor. Press `Ctrl+Q` to quit.

Run the build only:

```bash
PRESS_RHO_HOME="$PWD/.rho" ./run.sh --build-only
```

## Usage

- `./run.sh file.txt` opens `file.txt` (creates it on first save).
- `./run.sh` starts with the welcome screen. Pick New File, Open File,
  Open Project, or a recent project. New File opens the new-file browser to
  choose a folder and a name. Type any character to start a new file.
- Pick a project inside the editor (welcome screen, File -> Open Project...,
  or `Ctrl+P`). Then open files with `Ctrl+O` or File -> Open... in the file
  browser.

| Key | Action |
|-----|--------|
| Arrow keys | Move the cursor |
| Home / End | Start / end of line |
| Ctrl+Left / Ctrl+Right | Move by word |
| Page Up / Page Down | Move one page |
| Enter | New line |
| Tab | Insert two spaces |
| Backspace / Delete | Delete text |
| Ctrl+Z / Ctrl+Y | Undo / redo |
| Ctrl+S | Save (with no file name, opens the Save as prompt) |
| Ctrl+O | Open a file in the file browser (Up/Down select, Enter open) |
| Ctrl+P | Open a project folder |
| Ctrl+G | Go to line (type the line number, Enter; Esc cancels) |
| Ctrl+N | New file in a chosen folder (opens the new-file browser) |
| Esc or F1 | Open the interactive menu bar (File, Edit, View) |
| Ctrl+T | Cycle theme family (Default, Blue, Green, Red, Yellow, Brown, Cyan, Violet) |
| Ctrl+B | Toggle light/dark mode |
| Ctrl+Q | Quit |

The editor uses the Scriptura Qt editor theme: window, gutter, current-line
highlight, status bar and syntax colours. Syntax highlighting follows the file
extension (Go, Python, C/C++, JavaScript/TypeScript, Rust, Java, Shell, Press,
Lua/SQL). The theme selector has 32 themes: 8 families, each in Dark, Light,
Dark High Contrast and Light High Contrast. `Ctrl+T` cycles the theme family
and `Ctrl+B` switches dark/light. The selected theme and recent projects are
saved in `~/.config/scripturalite/state` (or `$XDG_CONFIG_HOME`).

## Interactive controls

Press `Esc` or `F1` to open the menu bar. Use Left/Right to choose a menu,
Up/Down to choose an item, Enter to run it, and Esc to close the menu.

- **File**: New, Open..., Open Project..., Save, Save As..., Quit (New opens the new-file browser)
- **Edit**: Undo, Redo, Goto Line...
- **View**: Theme..., Toggle Light/Dark, Cycle Theme, Toggle High Contrast

The welcome **Open File...** item and `Ctrl+O` open the file browser, as do the
**Open** and **Save As** menus. The browser starts at the project directory. Up/
Down selects an entry, Enter opens a directory or chooses a file, Right enters a
directory, Left goes up, Tab switches between the file list and the save name
(Save As), and Esc closes the browser.

The welcome **New File** item, `Ctrl+N`, and the **New** menu open the new-file
browser. It shows folders only and starts at the project directory. Up/Down
selects a folder, Enter opens the folder, Right enters a folder, Left goes up,
and Tab moves to the name field. Type a name and press Enter to create an empty
buffer with that path. The file is written when you save. Esc closes the
browser.

The **Open Project** menu (or `Ctrl+P`) opens a directory browser. Up/Down
selects a folder, Enter selects the highlighted folder as the project and
returns to the editor, Right enters a folder, Left goes up, Tab uses the
current folder, and Esc cancels. Recent projects appear on the welcome screen.

The **Theme** menu shows the 32 themes (8 families, each Dark, Light, Dark
High Contrast, Light High Contrast) in a list. Up/Down selects a theme, Enter
applies it, and Esc cancels.

The **Goto Line** menu opens a dialog. Type a line number or use Up/Down to
adjust it, then press Enter to jump and Esc to cancel.

The editor keeps the preferred column when you move up and down through
short lines. The status bar shows `row:col`, line count `L:n`, `*` when
modified, the last message (`SAVED`, `LOADED`, `LOAD FAILED`, ...) and the
language name.

## Project layout

- `pressSRC/main.pressl` - the editor: model, key update, ANSI view
- `guest/bubbletea.go` - Go guest package stolen by the editor; it provides
  terminal I/O, file loading/saving and the launch configuration
- `rho.list` - Press dependency record
- `run.sh` - build and launch wrapper
- `tests/test_tui.py` - pty tests for editing, saving and opening files

## Packages

`packaging/` holds the launcher and package build scripts:

```bash
packaging/build-deb.sh scripturalite dist    # needs dpkg-deb
packaging/build-rpm.sh scripturalite dist    # needs rpmbuild
packaging/build-arch.sh scripturalite dist   # needs makepkg (Arch Linux)
```

Each package installs the `scrpl` command to `/usr/bin` and the editor binary to
`/usr/lib/scriptura-lite/scripturalite`. Set `VERSION` to choose the package version;
the default comes from the git tag or commit.

CI builds the `.deb`, `.rpm` and Arch packages on every push and pull request
(`.github/workflows/packages.yml`). When a `v*` tag is created,
`.github/workflows/release.yml` runs the tests, builds all three packages, and
publishes them on a GitHub release.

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
