#!/usr/bin/env python3
"""End-to-end tests for the Scriptura Lite TUI editor.

The tests build the editor once, then drive ./run.sh through a pseudo
terminal (pty) and check the screen output and saved files.
"""

import fcntl
import os
import pty
import select
import shutil
import signal
import struct
import subprocess
import sys
import tempfile
import termios
import time

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def build():
    print("build: ./run.sh --build-only", flush=True)
    res = subprocess.run(["./run.sh", "--build-only"], cwd=ROOT)
    if res.returncode != 0:
        raise SystemExit("build failed with exit code %d" % res.returncode)


def session(keys, args, rows=16, cols=64, settle=0.35):
    """Run ./run.sh in a pty, send keys, return (screen, stderr, exit code)."""
    master, slave = pty.openpty()
    fcntl.ioctl(
        slave,
        termios.TIOCSWINSZ,
        struct.pack("HHHH", rows, cols, 0, 0),
    )
    proc = subprocess.Popen(
        ["./run.sh"] + args,
        cwd=ROOT,
        stdin=slave,
        stdout=slave,
        stderr=subprocess.PIPE,
        close_fds=True,
        start_new_session=True,
    )
    os.close(slave)
    out = b""

    def drain(seconds):
        nonlocal out
        end = time.time() + seconds
        while time.time() < end:
            ready, _, _ = select.select([master], [], [], 0.05)
            if ready:
                try:
                    data = os.read(master, 65536)
                except OSError:
                    return
                if not data:
                    return
                out += data

    drain(3.0)
    for key in keys:
        os.write(master, key)
        drain(settle)
    drain(0.4)
    try:
        proc.wait(timeout=4)
    except Exception:
        try:
            os.killpg(os.getpgid(proc.pid), signal.SIGKILL)
        except Exception:
            pass
        proc.wait()
    err = proc.stderr.read().decode(errors="replace")
    os.close(master)
    return out.decode(errors="replace"), err, proc.returncode


def screen_text(text):
    return "".join(ch if (ch.isprintable() or ch == "\n") else "." for ch in text)


def check(name, cond, detail=""):
    if not cond:
        print("FAIL: %s %s" % (name, detail), flush=True)
        raise SystemExit(1)
    print("PASS: %s" % name, flush=True)


def main():
    build()
    tmp = tempfile.mkdtemp(prefix="scriptura-test-")
    os.environ["XDG_CONFIG_HOME"] = os.path.join(tmp, "config")
    try:
        # Edit, move, delete, save.
        path = os.path.join(tmp, "tui_new.txt")
        out, err, rc = session(
            [b"ab", b"\t", b"cd", b"\r", b"XY", b"\x7f", b"\x1b[A", b"\x1b[H", b"Z", b"\x1b[3~", b"\x13", b"\x11"],
            [path],
        )
        check("edit session exits cleanly", rc == 0, "rc=%r err=%r" % (rc, err[-300:]))
        with open(path, "rb") as fh:
            data = fh.read()
        check("edit session saves expected bytes", data == b"Zb  cd\nX", repr(data))

        # Ctrl+O opens the interactive file browser; select rho.list and open it.
        skip = {".rho", ".git", "pressINDEX", "node_modules"}
        names = [n for n in os.listdir(ROOT) if n not in skip]
        dirs = sorted(n for n in names if os.path.isdir(os.path.join(ROOT, n)))
        files = sorted(n for n in names if not os.path.isdir(os.path.join(ROOT, n)))
        pick = 1 + len(dirs) + files.index("rho.list")
        out, err, rc = session([b"\x0f"] + [b"\x1b[B"] * pick + [b"\r", b"\x11"], [])
        text = screen_text(out)
        check("open session exits cleanly", rc == 0, "rc=%r err=%r" % (rc, err[-300:]))
        check("open browser lists files and loads the pick", " Open " in text and "rho.list" in text and "LOADED" in text, text[-400:])

        # Ctrl+N opens the new-file browser; Tab then Enter creates a new buffer.
        out, err, rc = session([b"hello", b"\x0e", b"\t", b"\r", b"\x11"], [])
        check("new-buffer session exits cleanly", rc == 0, "rc=%r err=%r" % (rc, err[-300:]))
        text = screen_text(out)
        check("new browser shown", " New " in text and "Name:" in text, text[-400:])
        check("new buffer clears modified mark", "1:1 L:1 " in text and "1:1 L:1 *" not in text, text[-200:])

        # The new-file browser lists only folders.
        out, err, rc = session([b"\x0e", b"\x11"], [])
        text = screen_text(out)
        check("new browser session exits cleanly", rc == 0, "rc=%r err=%r" % (rc, err[-300:]))
        check("new browser hides files", " New " in text and "rho.list" not in text and "README.md" not in text, text[-400:])

        # New File from welcome opens the browser and creates the file in the chosen folder.
        sub = "zz_new_dir_test"
        subpath = os.path.join(ROOT, sub)
        if os.path.isdir(subpath):
            shutil.rmtree(subpath)
        os.mkdir(subpath)
        try:
            skip = {".rho", ".git", "pressINDEX", "node_modules"}
            names = [n for n in os.listdir(ROOT) if n not in skip]
            dirs = sorted(n for n in names if os.path.isdir(os.path.join(ROOT, n)))
            pick = 1 + dirs.index(sub)
            keys = [b"\r"] + [b"\x1b[B"] * pick + [b"\r", b"\t"]
            keys += [b"\x7f"] * len("untitled.txt") + [b"new.txt", b"\r", b"hi", b"\x13", b"\x11"]
            out, err, rc = session(keys, [])
            check("new-file session exits cleanly", rc == 0, "rc=%r err=%r" % (rc, err[-300:]))
            data = b""
            target = os.path.join(subpath, "new.txt")
            if os.path.exists(target):
                with open(target, "rb") as fh:
                    data = fh.read()
            check("new file is created in the chosen folder", data == b"hi", repr(data))
        finally:
            shutil.rmtree(subpath, ignore_errors=True)

        # Undo and redo restore edits.
        path = os.path.join(tmp, "tui_undo.txt")
        out, err, rc = session(
            [b"abcd", b"\x1a", b"\x19", b"\x1a", b"\x1a", b"\x13", b"\x11"],
            [path],
        )
        check("undo session exits cleanly", rc == 0, "rc=%r err=%r" % (rc, err[-300:]))
        with open(path, "rb") as fh:
            data = fh.read()
        check("undo and redo produce expected bytes", data == b"ab", repr(data))

        # Save with no file name opens the save-as prompt.
        path = os.path.join(tmp, "tui_saveas.txt")
        out, err, rc = session(
            [b"hi", b"\x13", path.encode(), b"\r", b"\x11"],
            [],
        )
        check("save-as session exits cleanly", rc == 0, "rc=%r err=%r" % (rc, err[-300:]))
        check("save-as prompt shown", "Save as:" in out and "SAVED" in out)
        with open(path, "rb") as fh:
            data = fh.read()
        check("save-as writes expected bytes", data == b"hi", repr(data))

        # Goto line moves the cursor to a later line.
        path = os.path.join(tmp, "tui_goto.txt")
        with open(path, "wb") as fh:
            fh.write(b"one\ntwo\nthree\n")
        out, err, rc = session(
            [b"\x07", b"3", b"\r", b"X", b"\x13", b"\x11"],
            [path],
        )
        check("goto session exits cleanly", rc == 0, "rc=%r err=%r" % (rc, err[-300:]))
        with open(path, "rb") as fh:
            data = fh.read()
        check("goto line inserts on target line", data == b"one\ntwo\nXthree\n", repr(data))

        # Ctrl+Left and Ctrl+Right move by words.
        path = os.path.join(tmp, "tui_words.txt")
        out, err, rc = session(
            [b"foo bar baz", b"\x1b[1;5D", b"\x1b[1;5D", b"X", b"\x13", b"\x11"],
            [path],
        )
        check("word session exits cleanly", rc == 0, "rc=%r err=%r" % (rc, err[-300:]))
        with open(path, "rb") as fh:
            data = fh.read()
        check("word movement inserts at word start", data == b"foo Xbar baz", repr(data))

        # Moving down and up keeps the preferred column.
        path = os.path.join(tmp, "tui_col.txt")
        with open(path, "wb") as fh:
            fh.write(b"abcdef\nx\nabcdef\n")
        out, err, rc = session(
            [b"\x1b[C", b"\x1b[C", b"\x1b[B", b"\x1b[B", b"Z", b"\x13", b"\x11"],
            [path],
        )
        check("column session exits cleanly", rc == 0, "rc=%r err=%r" % (rc, err[-300:]))
        with open(path, "rb") as fh:
            data = fh.read()
        check("sticky column restored on short line", data == b"abcdef\nx\nabZcdef\n", repr(data))

        # Welcome screen appears when launched with no file or project.
        out, err, rc = session([b"\x11"], [])
        text = screen_text(out)
        check("welcome session exits cleanly", rc == 0, "rc=%r err=%r" % (rc, err[-300:]))
        check("welcome screen shows project actions", "Open Project..." in text and "New File" in text, text[-400:])

        # Direction keys move the welcome selection to Open Project and Enter opens it.
        out, err, rc = session([b"\x1b[B", b"\x1b[B", b"\r", b"\x11"], [])
        text = screen_text(out)
        check("welcome arrow selection exits cleanly", rc == 0, "rc=%r err=%r" % (rc, err[-300:]))
        check("welcome arrow keys select Open Project", " Project " in text and "tests" in text, text[-400:])

        # Typing and Backspace work in a new buffer started from welcome.
        out, err, rc = session([b"abc", b"\x7f", b"\x11"], [])
        text = screen_text(out)
        check("welcome typing session exits cleanly", rc == 0, "rc=%r err=%r" % (rc, err[-300:]))
        check("welcome typing and backspace work", "1:3 L:1 *" in text, text[-400:])

        # Ctrl+P project picker selects the highlighted folder inside the editor.
        state = os.path.join(tmp, "config", "scripturalite", "state")
        if os.path.exists(state):
            os.remove(state)
        out, err, rc = session([b"\x10", b"\x1b[B", b"\r", b"\x11"], [])
        text = screen_text(out)
        check("project picker session exits cleanly", rc == 0, "rc=%r err=%r" % (rc, err[-300:]))
        check("project picker returns to editor", "1:1 L:1 " in text, text[-400:])
        saved = open(state).read() if os.path.exists(state) else ""
        check("project picker saves recent project", "recent=" in saved, repr(saved))

        # Theme selector lists high-contrast themes and saves the choice.
        out, err, rc = session([b"\x1bOP", b"\x1b[C", b"\x1b[C", b"\r", b"\x1b[B", b"\r", b"\x11"], [])
        text = screen_text(out)
        check("theme session exits cleanly", rc == 0, "rc=%r err=%r" % (rc, err[-300:]))
        check("theme selector shows high contrast themes", "Theme" in text and "High Contrast" in text, text[-400:])
        state = os.path.join(tmp, "config", "scripturalite", "state")
        saved = open(state).read() if os.path.exists(state) else ""
        check("theme selection is saved", "theme=1" in saved, repr(saved))
    finally:
        shutil.rmtree(tmp, ignore_errors=True)
    print("All TUI tests passed.", flush=True)


if __name__ == "__main__":
    main()
