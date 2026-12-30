// Package bubbletea is a small Bubble Tea-style terminal runtime stolen by the
// Press editor with `steal(bubbletea @ go ...)`.
//
// The real github.com/charmbracelet/bubbletea library cannot run inside a
// wasm32-wasip1 guest: it depends on termenv and x/sys/unix terminal syscalls
// that WASI preview 1 does not provide. This guest keeps the Bubble Tea idea
// (a model/update/view loop) on the Go side of the boundary and exposes only
// scalar terminal and file primitives to Press.
package bubbletea

import (
	"os"
	"strconv"
	"strings"
)

var outBuf []byte
var inBuf []byte
var inPos int

var launchOnce bool
var termRows = 24
var termCols = 80
var initialPath string

var pathBuf []byte
var loaded []byte
var saveBuf []byte

// loadLaunch reads the launch file written by run.sh in the guest root.
func loadLaunch() {
	if launchOnce {
		return
	}
	launchOnce = true
	b, err := os.ReadFile(".scriptura_launch")
	if err != nil {
		return
	}
	lines := strings.SplitN(string(b), "\n", 2)
	fields := strings.Fields(lines[0])
	if len(fields) >= 2 {
		if r, err := strconv.Atoi(fields[0]); err == nil && r > 0 {
			termRows = r
		}
		if c, err := strconv.Atoi(fields[1]); err == nil && c > 0 {
			termCols = c
		}
	}
	if len(lines) > 1 {
		initialPath = strings.TrimRight(lines[1], "\r\n")
	}
}

// resolve maps an editor path into the guest filesystem preopen.
// "fs" links to the working directory, "root" links to the host root.
func resolve(p string) string {
	if strings.HasPrefix(p, "/") {
		return "root" + p
	}
	return "fs/" + p
}

func rows() float64 {
	loadLaunch()
	return float64(termRows)
}

func cols() float64 {
	loadLaunch()
	return float64(termCols)
}

func init_len() float64 {
	loadLaunch()
	return float64(len(initialPath))
}

func init_byte(i float64) float64 {
	loadLaunch()
	k := int(i)
	if k < 0 || k >= len(initialPath) {
		return -1
	}
	return float64(initialPath[k])
}

func path_clear() float64 {
	pathBuf = pathBuf[:0]
	return 0
}

func path_add(c float64) float64 {
	pathBuf = append(pathBuf, byte(int(c)&0xff))
	return c
}

func path_len() float64 {
	return float64(len(pathBuf))
}

func path_byte(i float64) float64 {
	k := int(i)
	if k < 0 || k >= len(pathBuf) {
		return -1
	}
	return float64(pathBuf[k])
}

func file_load() float64 {
	if len(pathBuf) == 0 {
		return -1
	}
	b, err := os.ReadFile(resolve(string(pathBuf)))
	if err != nil {
		loaded = nil
		return -1
	}
	loaded = b
	return float64(len(b))
}

func file_byte(i float64) float64 {
	k := int(i)
	if k < 0 || k >= len(loaded) {
		return -1
	}
	return float64(loaded[k])
}

func save_clear() float64 {
	saveBuf = saveBuf[:0]
	return 0
}

func save_add(c float64) float64 {
	saveBuf = append(saveBuf, byte(int(c)&0xff))
	return c
}

func file_save() float64 {
	if len(pathBuf) == 0 {
		return -1
	}
	if err := os.WriteFile(resolve(string(pathBuf)), saveBuf, 0644); err != nil {
		return -1
	}
	return float64(len(saveBuf))
}

func enter() float64 {
	outBuf = append(outBuf, "\x1b[?1049h\x1b[?25l\x1b[2J\x1b[H"...)
	return 0
}

func leave() float64 {
	outBuf = append(outBuf, "\x1b[0m\x1b[?25h\x1b[?1049l"...)
	present()
	return 0
}

func clear() float64 {
	outBuf = append(outBuf, "\x1b[2J\x1b[H"...)
	return 0
}

func move(row float64, col float64) float64 {
	outBuf = append(outBuf, "\x1b["...)
	outBuf = strconv.AppendInt(outBuf, int64(row), 10)
	outBuf = append(outBuf, ';')
	outBuf = strconv.AppendInt(outBuf, int64(col), 10)
	outBuf = append(outBuf, 'H')
	return 0
}

func style(code float64) float64 {
	outBuf = append(outBuf, "\x1b["...)
	outBuf = strconv.AppendInt(outBuf, int64(code), 10)
	outBuf = append(outBuf, 'm')
	return 0
}

func clear_row() float64 {
	outBuf = append(outBuf, "\x1b[2K"...)
	return 0
}

func write_byte(b float64) float64 {
	outBuf = append(outBuf, byte(int(b)&0xff))
	return b
}

func present() float64 {
	if len(outBuf) > 0 {
		os.Stdout.Write(outBuf)
		outBuf = outBuf[:0]
	}
	return 0
}

func read_byte() float64 {
	if inPos >= len(inBuf) {
		tmp := make([]byte, 256)
		n, _ := os.Stdin.Read(tmp)
		if n <= 0 {
			return -1
		}
		inBuf = tmp[:n]
		inPos = 0
	}
	b := inBuf[inPos]
	inPos++
	return float64(b)
}

func has_buffered() float64 {
	if inPos < len(inBuf) {
		return 1
	}
	return 0
}
