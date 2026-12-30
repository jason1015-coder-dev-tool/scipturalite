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

        # Open a relative path through the prompt.
        out, err, rc = session([b"\x0f", b"rho.list", b"\r", b"\x11"], [])
        check("open session exits cleanly", rc == 0, "rc=%r err=%r" % (rc, err[-300:]))
        check("open prompt loads relative path", "rho.list" in out and "LOADED" in out and "Open file:" in out)

        # New buffer clears the edited state.
        out, err, rc = session([b"hello", b"\x0e", b"\x11"], [])
        check("new-buffer session exits cleanly", rc == 0, "rc=%r err=%r" % (rc, err[-300:]))
        text = screen_text(out)
        check("new buffer clears modified mark", "1:1 L:1 " in text and "1:1 L:1 *" not in text, text[-200:])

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
    finally:
        shutil.rmtree(tmp, ignore_errors=True)
    print("All TUI tests passed.", flush=True)


if __name__ == "__main__":
    main()
