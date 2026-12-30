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
	"sort"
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
var projectPath string
var settingsPath string

var pathBuf []byte
var loaded []byte
var saveBuf []byte

// loadLaunch reads the launch file written by run.sh in the guest root.
// Line 1: rows cols
// Line 2: initial file path
// Line 3: initial project browser root
// Line 4: settings file path
func loadLaunch() {
	if launchOnce {
		return
	}
	launchOnce = true
	b, err := os.ReadFile(".scriptura_launch")
	if err != nil {
		return
	}
	lines := strings.SplitN(string(b), "\n", 4)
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
	if len(lines) > 2 {
		projectPath = strings.TrimRight(lines[2], "\r\n")
	}
	if len(lines) > 3 {
		settingsPath = strings.TrimRight(lines[3], "\r\n")
	}
	loadState()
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

func project_len() float64 {
	loadLaunch()
	return float64(len(projectPath))
}

func project_byte(i float64) float64 {
	loadLaunch()
	k := int(i)
	if k < 0 || k >= len(projectPath) {
		return -1
	}
	return float64(projectPath[k])
}

func projectBase() string {
	p := strings.TrimRight(projectPath, "/")
	if i := strings.LastIndexByte(p, '/'); i >= 0 {
		return p[i+1:]
	}
	return p
}

func project_base_len() float64 {
	loadLaunch()
	return float64(len(projectBase()))
}

func project_base_byte(i float64) float64 {
	loadLaunch()
	s := projectBase()
	k := int(i)
	if k < 0 || k >= len(s) {
		return -1
	}
	return float64(s[k])
}

var recentProjects []string

func loadState() {
	if settingsPath == "" {
		return
	}
	b, err := os.ReadFile(resolve(settingsPath))
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "theme=") {
			if i, err := strconv.Atoi(line[6:]); err == nil {
				applyThemeIndex(i)
			}
		} else if strings.HasPrefix(line, "recent=") {
			p := line[7:]
			if p != "" {
				recentProjects = append(recentProjects, p)
			}
		}
	}
}

func saveState() {
	if settingsPath == "" {
		return
	}
	var sb strings.Builder
	sb.WriteString("theme=")
	sb.WriteString(strconv.Itoa(themeIndex()))
	sb.WriteString("\n")
	for _, p := range recentProjects {
		sb.WriteString("recent=")
		sb.WriteString(p)
		sb.WriteString("\n")
	}
	os.WriteFile(resolve(settingsPath), []byte(sb.String()), 0644)
}

func addRecent(p string) {
	if p == "" {
		return
	}
	out := make([]string, 0, 10)
	out = append(out, p)
	for _, old := range recentProjects {
		if old != p && len(out) < 10 {
			out = append(out, old)
		}
	}
	recentProjects = out
	saveState()
}

func recent_count() float64 {
	loadLaunch()
	if len(recentProjects) > 5 {
		return 5
	}
	return float64(len(recentProjects))
}

func recentEntry(i int) string {
	if i < 0 || i >= len(recentProjects) || i >= 5 {
		return ""
	}
	return recentProjects[i]
}

func recent_pick(i float64) float64 {
	loadLaunch()
	idx := int(i)
	if idx < 0 || idx >= len(recentProjects) || idx >= 5 {
		return 0
	}
	projectPath = recentProjects[idx]
	return 1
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

// ---------------------------------------------------------------- themes ----
// Colours mirror the Scriptura Qt editor theme families and syntax colours.

type rgb struct{ r, g, b int }

type uiTheme struct {
	bg, text, svg, button, highlight, base, border, light, mid, dark rgb
	kw, str, com, num, pre, tag, attr, css, variable, fn, esc rgb
	ok, err rgb
}

var familyNames = []string{"Default", "Blue", "Green", "Red", "Yellow", "Brown", "Cyan", "Violet"}

var themeFamily = 0
var themeDark = true
var themeHigh = false
var themeReady = false
var themeCache uiTheme

func scaleRGB(c rgb, f float64) rgb {
	return rgb{int(float64(c.r) * f), int(float64(c.g) * f), int(float64(c.b) * f)}
}

func lightenRGB(c rgb, f float64) rgb {
	ch := func(v int) int {
		n := int(float64(v) * f)
		if n > 255 {
			return 255
		}
		return n
	}
	return rgb{ch(c.r), ch(c.g), ch(c.b)}
}

func blend(a, b rgb, t float64) rgb {
	return rgb{
		int(float64(a.r)*t + float64(b.r)*(1-t)),
		int(float64(a.g)*t + float64(b.g)*(1-t)),
		int(float64(a.b)*t + float64(b.b)*(1-t)),
	}
}

func themeBg(family int, dark bool) rgb {
	switch family {
	case 1:
		if dark {
			return rgb{25, 35, 50}
		}
		return rgb{240, 248, 255}
	case 2:
		if dark {
			return rgb{25, 45, 30}
		}
		return rgb{240, 255, 240}
	case 3:
		if dark {
			return rgb{45, 25, 25}
		}
		return rgb{255, 245, 245}
	case 4:
		if dark {
			return rgb{45, 45, 25}
		}
		return rgb{255, 255, 240}
	case 5:
		if dark {
			return rgb{40, 30, 20}
		}
		return rgb{255, 250, 240}
	case 6:
		if dark {
			return rgb{25, 45, 45}
		}
		return rgb{240, 255, 255}
	case 7:
		if dark {
			return rgb{35, 25, 50}
		}
		return rgb{245, 240, 255}
	}
	if dark {
		return rgb{45, 45, 48}
	}
	return rgb{245, 245, 247}
}

func themeAccent(family int, dark bool) rgb {
	switch family {
	case 1:
		if dark {
			return rgb{80, 130, 230}
		}
		return rgb{0, 100, 230}
	case 2:
		if dark {
			return rgb{80, 190, 120}
		}
		return rgb{0, 160, 80}
	case 3:
		if dark {
			return rgb{220, 80, 80}
		}
		return rgb{200, 50, 50}
	case 4:
		if dark {
			return rgb{200, 180, 60}
		}
		return rgb{180, 160, 0}
	case 5:
		if dark {
			return rgb{180, 140, 80}
		}
		return rgb{160, 120, 60}
	case 6:
		if dark {
			return rgb{60, 190, 200}
		}
		return rgb{0, 170, 180}
	case 7:
		if dark {
			return rgb{160, 100, 220}
		}
		return rgb{140, 60, 200}
	}
	if dark {
		return rgb{100, 150, 255}
	}
	return rgb{0, 122, 255}
}

func buildTheme(family int, dark bool) uiTheme {
	var t uiTheme
	t.bg = themeBg(family, dark)
	t.highlight = themeAccent(family, dark)
	if dark {
		t.text = rgb{175, 175, 182}
		t.svg = rgb{140, 140, 148}
		t.button = rgb{68, 68, 73}
		t.base = rgb{42, 42, 46}
		t.border = rgb{76, 76, 81}
		t.light = rgb{82, 82, 87}
		t.mid = rgb{66, 66, 71}
		t.dark = rgb{52, 52, 57}

		t.kw = rgb{147, 197, 253}
		t.str = rgb{134, 239, 172}
		t.com = rgb{148, 163, 184}
		t.num = rgb{192, 132, 252}
		t.pre = rgb{168, 85, 247}
		t.tag = rgb{96, 165, 250}
		t.attr = rgb{251, 191, 36}
		t.css = rgb{45, 212, 191}
		t.variable = rgb{56, 189, 248}
		t.fn = rgb{249, 115, 22}
		t.esc = rgb{34, 211, 238}
		t.ok = rgb{134, 239, 172}
		t.err = rgb{248, 113, 113}
	} else {
		t.text = rgb{105, 105, 112}
		t.svg = rgb{125, 125, 135}
		t.button = rgb{234, 234, 239}
		t.base = rgb{250, 250, 252}
		t.border = rgb{220, 220, 224}
		t.light = rgb{232, 232, 236}
		t.mid = rgb{206, 206, 210}
		t.dark = rgb{190, 190, 194}

		t.kw = rgb{29, 78, 216}
		t.str = rgb{21, 128, 61}
		t.com = rgb{100, 116, 139}
		t.num = rgb{147, 51, 234}
		t.pre = rgb{126, 34, 206}
		t.tag = rgb{37, 99, 235}
		t.attr = rgb{161, 98, 7}
		t.css = rgb{15, 118, 110}
		t.variable = rgb{3, 105, 161}
		t.fn = rgb{217, 119, 6}
		t.esc = rgb{14, 116, 144}
		t.ok = rgb{21, 128, 61}
		t.err = rgb{220, 38, 38}
	}
	if themeHigh {
		if dark {
			t.bg = scaleRGB(t.bg, 0.55)
			t.base = scaleRGB(t.base, 0.55)
			t.text = rgb{255, 255, 255}
			t.svg = rgb{255, 255, 255}
			t.button = rgb{55, 55, 58}
			t.border = rgb{130, 130, 132}
			t.light = rgb{70, 70, 73}
			t.mid = rgb{75, 75, 78}
			t.dark = rgb{90, 90, 93}
			t.highlight = lightenRGB(t.highlight, 1.08)
		} else {
			t.bg = lightenRGB(t.bg, 1.02)
			t.text = rgb{0, 0, 0}
			t.svg = rgb{0, 0, 0}
			t.button = rgb{225, 225, 229}
			t.border = rgb{150, 150, 155}
			t.light = rgb{215, 215, 219}
			t.mid = rgb{185, 185, 190}
			t.dark = rgb{160, 160, 165}
			t.highlight = lightenRGB(t.highlight, 1.08)
		}
	}
	return t
}

func currentTheme() uiTheme {
	if !themeReady {
		themeCache = buildTheme(themeFamily, themeDark)
		themeReady = true
	}
	return themeCache
}

func theme_cycle() float64 {
	themeFamily = (themeFamily + 1) % 8
	themeReady = false
	saveState()
	return float64(themeFamily)
}

func theme_toggle() float64 {
	themeDark = !themeDark
	themeReady = false
	saveState()
	return 0
}

func theme_toggle_high() float64 {
	themeHigh = !themeHigh
	themeReady = false
	saveState()
	return 0
}

func themeLabel() string {
	mode := "Dark"
	if !themeDark {
		mode = "Light"
	}
	name := familyNames[themeFamily%8] + " " + mode
	if themeHigh {
		name += " High Contrast"
	}
	return name
}

func theme_label_len() float64 {
	return float64(len(themeLabel()))
}

func write_theme_label() float64 {
	s := themeLabel()
	outBuf = append(outBuf, s...)
	return float64(len(s))
}

// --------------------------------------------------------------- styling ----

type styleKey struct {
	fg, bg rgb
	attr   string
}

var currentBg = rgb{42, 42, 46}
var hlLastKey styleKey
var hlHasKey bool

func appendInt(n int) {
	outBuf = strconv.AppendInt(outBuf, int64(n), 10)
}

func appendStyle(fg, bg rgb, attr string) {
	outBuf = append(outBuf, "\x1b[0;38;2;"...)
	appendInt(fg.r)
	outBuf = append(outBuf, ';')
	appendInt(fg.g)
	outBuf = append(outBuf, ';')
	appendInt(fg.b)
	outBuf = append(outBuf, ";48;2;"...)
	appendInt(bg.r)
	outBuf = append(outBuf, ';')
	appendInt(bg.g)
	outBuf = append(outBuf, ';')
	appendInt(bg.b)
	if attr != "" {
		outBuf = append(outBuf, attr...)
	}
	outBuf = append(outBuf, 'm')
}

// style_role sets the current foreground, background and attributes.
// 0 editor text, 1 title text, 2 accent/title, 3 muted title, 4 gutter,
// 5 current gutter number, 6 current line, 7 status text, 8 status accent,
// 9 status muted, 10 prompt label, 11 prompt input, 12 filler mark,
// 13 success message, 14 error message.
func style_role(role float64) float64 {
	t := currentTheme()
	var fg, bg rgb
	attr := ""
	switch int(role) {
	case 0:
		fg, bg = t.text, t.base
	case 1:
		fg, bg = t.text, t.bg
	case 2:
		fg, bg, attr = t.highlight, t.bg, ";1"
	case 3:
		fg, bg = t.svg, t.bg
	case 4:
		fg, bg = t.svg, t.light
	case 5:
		fg, bg, attr = t.highlight, t.light, ";1"
	case 6:
		fg, bg = t.text, blend(t.highlight, t.base, 0.16)
	case 7:
		fg, bg = t.text, t.bg
	case 8:
		fg, bg, attr = t.highlight, t.bg, ";1"
	case 9:
		fg, bg = t.svg, t.bg
	case 10:
		fg, bg, attr = t.highlight, t.bg, ";1"
	case 11:
		fg, bg = t.text, t.bg
	case 12:
		fg, bg = t.border, t.base
	case 13:
		fg, bg, attr = t.ok, t.bg, ";1"
	case 14:
		fg, bg, attr = t.err, t.bg, ";1"
	default:
		fg, bg = t.text, t.base
	}
	appendStyle(fg, bg, attr)
	currentBg = bg
	hlHasKey = false
	return role
}

// ------------------------------------------------------ syntax highlight ----

var curLangID = 0
var curLangName = "Text"
var curHasHash = true
var curHasSlash = false
var curHasDash = false
var curHasPre = false

var langKeywords = map[int]map[string]bool{}
var langBuiltins = map[int]map[string]bool{}

func wordSet(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}

var keywordsReady = false

func initKeywords() {
	if keywordsReady {
		return
	}
	keywordsReady = true
	langKeywords[1] = wordSet("break", "default", "func", "interface", "select", "case", "defer", "go", "map", "struct", "chan", "else", "goto", "package", "switch", "const", "fallthrough", "if", "range", "type", "continue", "for", "import", "return", "var", "nil", "true", "false", "iota")
	langBuiltins[1] = wordSet("append", "cap", "close", "complex", "copy", "delete", "imag", "len", "make", "new", "panic", "print", "println", "real", "recover", "byte", "rune", "string", "int", "float64")

	langKeywords[2] = wordSet("False", "None", "True", "and", "as", "assert", "async", "await", "break", "class", "continue", "def", "del", "elif", "else", "except", "finally", "for", "from", "global", "if", "import", "in", "is", "lambda", "nonlocal", "not", "or", "pass", "raise", "return", "try", "while", "with", "yield")
	langBuiltins[2] = wordSet("print", "len", "range", "str", "int", "float", "list", "dict", "set", "tuple", "open", "sum", "enumerate", "zip", "map", "filter", "sorted", "reversed", "abs", "round", "isinstance", "issubclass", "super", "property", "staticmethod", "classmethod", "self")

	langKeywords[3] = wordSet("alignas", "alignof", "and", "and_eq", "asm", "auto", "bitand", "bitor", "bool", "break", "case", "catch", "char", "char8_t", "char16_t", "char32_t", "class", "compl", "concept", "const", "consteval", "constexpr", "constinit", "const_cast", "continue", "co_await", "co_return", "co_yield", "decltype", "default", "delete", "do", "double", "dynamic_cast", "else", "enum", "explicit", "export", "extern", "false", "float", "for", "friend", "goto", "if", "inline", "int", "long", "mutable", "namespace", "new", "noexcept", "not", "not_eq", "nullptr", "operator", "or", "or_eq", "private", "protected", "public", "register", "reinterpret_cast", "requires", "return", "short", "signed", "sizeof", "static", "static_assert", "static_cast", "struct", "switch", "template", "this", "thread_local", "throw", "true", "try", "typedef", "typeid", "typename", "union", "unsigned", "using", "virtual", "void", "volatile", "while", "xor", "xor_eq")
	langBuiltins[3] = wordSet("size_t", "ssize_t", "int8_t", "int16_t", "int32_t", "int64_t", "uint8_t", "uint16_t", "uint32_t", "uint64_t", "printf", "malloc", "free", "memcpy", "strlen", "include", "define")

	langKeywords[4] = wordSet("abstract", "any", "as", "async", "await", "boolean", "break", "case", "catch", "class", "const", "continue", "debugger", "declare", "default", "delete", "do", "else", "enum", "export", "extends", "false", "finally", "for", "from", "function", "get", "if", "implements", "import", "in", "instanceof", "interface", "is", "keyof", "let", "module", "namespace", "never", "new", "null", "number", "of", "private", "protected", "public", "readonly", "return", "set", "static", "string", "super", "switch", "symbol", "this", "throw", "true", "try", "type", "typeof", "undefined", "unknown", "var", "void", "while", "with", "yield")
	langBuiltins[4] = wordSet("console", "window", "document", "JSON", "Math", "Array", "Object", "String", "Number", "Promise", "require", "module", "exports")

	langKeywords[5] = wordSet("as", "async", "await", "break", "const", "continue", "crate", "dyn", "else", "enum", "extern", "false", "fn", "for", "if", "impl", "in", "let", "loop", "match", "mod", "move", "mut", "pub", "ref", "return", "self", "Self", "static", "struct", "super", "trait", "true", "type", "unsafe", "use", "where", "while")
	langBuiltins[5] = wordSet("String", "Vec", "Option", "Result", "Some", "None", "Ok", "Err", "Box", "str", "i8", "i16", "i32", "i64", "i128", "isize", "u8", "u16", "u32", "u64", "u128", "usize", "f32", "f64", "bool", "char", "println", "print", "format")

	langKeywords[6] = wordSet("abstract", "assert", "async", "await", "base", "bool", "boolean", "break", "byte", "case", "catch", "char", "class", "companion", "const", "constructor", "continue", "data", "default", "defer", "do", "double", "else", "enum", "extensions", "false", "final", "finally", "float", "for", "friend", "fun", "func", "function", "get", "goto", "guard", "if", "implements", "import", "in", "instanceof", "int", "interface", "internal", "is", "lateinit", "lazy", "let", "long", "native", "new", "nil", "none", "null", "object", "open", "operator", "override", "package", "private", "protected", "protocol", "public", "record", "return", "self", "sealed", "set", "short", "static", "strictfp", "struct", "super", "switch", "synchronized", "this", "throw", "throws", "transient", "true", "try", "typealias", "typeof", "using", "val", "var", "vararg", "virtual", "void", "volatile", "when", "where", "while", "yield")
	langBuiltins[6] = wordSet("String", "System", "Console", "print", "println", "list", "List", "Map", "Set")

	langKeywords[7] = wordSet("if", "then", "else", "elif", "fi", "for", "while", "do", "done", "case", "esac", "function", "in", "select", "until", "time", "return", "local", "export", "echo", "exit", "set", "unset")
	langBuiltins[7] = wordSet("cd", "pwd", "ls", "cat", "cp", "mv", "rm", "mkdir", "grep", "sed", "awk", "test", "read", "shift")

	langKeywords[8] = wordSet("steal", "def", "update", "loop", "if", "else", "let", "set", "get", "arr", "call", "return", "import", "extern", "bool", "int", "float", "string", "true", "false")
	langBuiltins[8] = wordSet("write_byte", "read_byte", "present", "clear", "move", "style")

	langKeywords[9] = wordSet("and", "break", "do", "else", "elseif", "end", "false", "for", "function", "if", "in", "local", "nil", "not", "or", "repeat", "return", "then", "true", "until", "while", "SELECT", "FROM", "WHERE", "INSERT", "INTO", "VALUES", "UPDATE", "SET", "DELETE", "CREATE", "TABLE", "DROP", "ALTER", "JOIN", "LEFT", "RIGHT", "INNER", "OUTER", "ON", "GROUP", "BY", "ORDER", "HAVING", "LIMIT", "DISTINCT", "AS", "NULL", "IS", "LIKE", "BETWEEN")
}

func extOf(p string) string {
	base := p
	if i := strings.LastIndexByte(base, '/'); i >= 0 {
		base = base[i+1:]
	}
	i := strings.LastIndexByte(base, '.')
	if i <= 0 {
		return ""
	}
	return strings.ToLower(base[i:])
}

// lang_detect picks the syntax language from the current path.
func lang_detect() float64 {
	initKeywords()
	switch extOf(string(pathBuf)) {
	case ".go":
		curLangID = 1
	case ".py", ".pyw", ".pyx", ".pxd", ".pyi":
		curLangID = 2
	case ".c", ".cc", ".cpp", ".cxx", ".h", ".hh", ".hpp", ".hxx":
		curLangID = 3
	case ".js", ".jsx", ".mjs", ".cjs", ".ts", ".tsx", ".mts", ".cts":
		curLangID = 4
	case ".rs":
		curLangID = 5
	case ".java", ".kt", ".kts", ".cs", ".swift", ".scala", ".dart":
		curLangID = 6
	case ".sh", ".bash", ".zsh", ".fish":
		curLangID = 7
	case ".press", ".pressl":
		curLangID = 8
	case ".lua", ".sql":
		curLangID = 9
	default:
		curLangID = 0
	}
	curHasHash = false
	curHasSlash = false
	curHasDash = false
	curHasPre = false
	switch curLangID {
	case 1:
		curLangName = "Go"
		curHasSlash = true
	case 2:
		curLangName = "Python"
		curHasHash = true
	case 3:
		curLangName = "C/C++"
		curHasSlash = true
		curHasPre = true
	case 4:
		curLangName = "JavaScript"
		curHasSlash = true
	case 5:
		curLangName = "Rust"
		curHasSlash = true
	case 6:
		curLangName = "Java"
		curHasSlash = true
	case 7:
		curLangName = "Shell"
		curHasHash = true
	case 8:
		curLangName = "Press"
		curHasHash = true
	case 9:
		curLangName = "Lua/SQL"
		curHasDash = true
	default:
		curLangName = "Text"
	}
	return float64(curLangID)
}

func lang_label_len() float64 {
	return float64(len(curLangName))
}

func write_lang_label() float64 {
	outBuf = append(outBuf, curLangName...)
	return float64(len(curLangName))
}

var hlWord []byte
var hlState = 0 // 0 normal, 1 string, 2 line comment, 3 block comment, 4 preprocessor
var hlQuote byte
var hlEsc bool
var hlPending byte
var hlAtLineStart = true

func hl_begin(lang float64) float64 {
	hlWord = hlWord[:0]
	hlState = 0
	hlEsc = false
	hlPending = 0
	hlAtLineStart = true
	hlHasKey = false
	return lang
}

func hl_emit(c byte, fg rgb, attr string) {
	k := styleKey{fg: fg, bg: currentBg, attr: attr}
	if !hlHasKey || k != hlLastKey {
		appendStyle(fg, currentBg, attr)
		hlLastKey = k
		hlHasKey = true
	}
	outBuf = append(outBuf, c)
}

func hl_wordChar(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
}

func hl_flushWord(next byte) {
	if len(hlWord) == 0 {
		return
	}
	t := currentTheme()
	w := string(hlWord)
	fg := t.text
	attr := ""
	if w[0] >= '0' && w[0] <= '9' {
		fg = t.num
	} else if langKeywords[curLangID][w] {
		fg, attr = t.kw, ";1"
	} else if langBuiltins[curLangID][w] {
		fg, attr = t.variable, ";1"
	} else if next == '(' {
		fg, attr = t.fn, ";1"
	}
	for i := 0; i < len(w); i++ {
		hl_emit(w[i], fg, attr)
	}
	hlWord = hlWord[:0]
}

func hl_process(ch byte) {
	t := currentTheme()
	switch hlState {
	case 2:
		hl_emit(ch, t.com, ";3")
		return
	case 4:
		hl_emit(ch, t.pre, ";1")
		return
	case 3:
		if hlEsc && ch == '/' {
			hl_emit(ch, t.com, ";3")
			hlState = 0
			hlEsc = false
			return
		}
		hl_emit(ch, t.com, ";3")
		hlEsc = ch == '*'
		return
	case 1:
		if hlEsc {
			hl_emit(ch, t.esc, "")
			hlEsc = false
			return
		}
		if ch == '\\' {
			hl_emit(ch, t.esc, "")
			hlEsc = true
			return
		}
		hl_emit(ch, t.str, "")
		if ch == hlQuote {
			hlState = 0
		}
		return
	}

	wasStart := hlAtLineStart
	if ch != ' ' && ch != '\t' {
		hlAtLineStart = false
	}

	if hl_wordChar(ch) {
		hlWord = append(hlWord, ch)
		return
	}
	hl_flushWord(ch)

	if hlPending != 0 {
		p := hlPending
		hlPending = 0
		if p == '/' && ch == '/' && curHasSlash {
			hl_emit(p, t.com, ";3")
			hl_emit(ch, t.com, ";3")
			hlState = 2
			return
		}
		if p == '/' && ch == '*' && curHasSlash {
			hl_emit(p, t.com, ";3")
			hl_emit(ch, t.com, ";3")
			hlState = 3
			hlEsc = false
			return
		}
		if p == '-' && ch == '-' && curHasDash {
			hl_emit(p, t.com, ";3")
			hl_emit(ch, t.com, ";3")
			hlState = 2
			return
		}
		hl_emit(p, t.text, "")
	}

	if ch == '/' && curHasSlash {
		hlPending = ch
		return
	}
	if ch == '-' && curHasDash {
		hlPending = ch
		return
	}
	if ch == '#' && curHasHash {
		hl_emit(ch, t.com, ";3")
		hlState = 2
		return
	}
	if ch == '#' && curHasPre && wasStart {
		hl_emit(ch, t.pre, ";1")
		hlState = 4
		return
	}
	if ch == '"' || ch == '\'' || ch == '`' {
		hl_emit(ch, t.str, "")
		hlState = 1
		hlQuote = ch
		hlEsc = false
		return
	}
	hl_emit(ch, t.text, "")
}

func hl_put(c float64) float64 {
	hl_process(byte(int(c) & 0xff))
	return c
}

func hl_end() float64 {
	hl_flushWord(0)
	hlState = 0
	hlEsc = false
	hlPending = 0
	hlAtLineStart = false
	hlHasKey = false
	return 0
}

// ---------------------------------------------------------- theme picker ----

func themeIndex() int {
	off := 2
	if themeDark {
		off = 0
	}
	if themeHigh {
		off++
	}
	return themeFamily*4 + off
}

func applyThemeIndex(i int) {
	if i < 0 {
		i = 0
	}
	if i > 31 {
		i = 31
	}
	themeFamily = i / 4
	rem := i % 4
	themeDark = rem < 2
	themeHigh = (rem % 2) == 1
	themeReady = false
}

func theme_current() float64 {
	return float64(themeIndex())
}

func theme_set(idx float64) float64 {
	i := int(idx)
	applyThemeIndex(i)
	saveState()
	return float64(themeIndex())
}

func theme_option_count() float64 {
	return 32
}

func themeOptionName(idx int) string {
	mode := "Light"
	if idx%4 < 2 {
		mode = "Dark"
	}
	name := familyNames[(idx/4)%8] + " " + mode
	if idx%2 == 1 {
		name += " High Contrast"
	}
	return name
}

// ---------------------------------------------------------- file browser ----

type browseEntry struct {
	name string
	dir  bool
}

var browseDir string
var browseEntries []browseEntry
var browsePicked string
var uiBuf []byte
var browsePickDir bool
var browseNew bool

func browseJoin(dir, name string) string {
	if dir == "" {
		return name
	}
	if dir == "/" {
		return "/" + name
	}
	return dir + "/" + name
}

func browseParent(dir string) string {
	if dir == "" || dir == "/" {
		return ""
	}
	i := strings.LastIndexByte(dir, '/')
	if i < 0 {
		return ""
	}
	if i == 0 {
		return "/"
	}
	return dir[:i]
}

func browseResolve(dir string) string {
	if strings.HasPrefix(dir, "/") {
		return "root" + dir
	}
	if dir == "" {
		return "fs"
	}
	return "fs/" + dir
}

func browseCandidates(dir string) []string {
	if strings.HasPrefix(dir, "/") {
		return []string{"root" + dir, "root/" + dir}
	}
	if dir == "" {
		return []string{"fs", "fs/", "fs/.", "./fs"}
	}
	return []string{"fs/" + dir, "fs/" + dir + "/", "fs/./" + dir}
}

func browseScan() {
	entries := []browseEntry{{name: "..", dir: true}}
	if data, err := os.ReadFile(".scriptura_files"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if line == "" {
				continue
			}
			parts := strings.SplitN(line, "\t", 3)
			if len(parts) != 3 {
				continue
			}
			if parts[0] != browseDir {
				continue
			}
			if (browsePickDir || browseNew) && parts[2] != "D" {
				continue
			}
			if len(entries) >= 2000 {
				break
			}
			entries = append(entries, browseEntry{name: parts[1], dir: parts[2] == "D"})
		}
	}
	if len(entries) > 2 {
		sort.Slice(entries[1:], func(i, j int) bool {
			a := entries[1+i]
			b := entries[1+j]
			if a.dir != b.dir {
				return a.dir
			}
			return a.name < b.name
		})
	}
	browseEntries = entries
}

func browseDirOfPath(p string) string {
	if p == "" {
		return ""
	}
	i := strings.LastIndexByte(p, '/')
	if i < 0 {
		return ""
	}
	if i == 0 {
		return "/"
	}
	return p[:i]
}

func browseBaseName(p string) string {
	if p == "" {
		return ""
	}
	i := strings.LastIndexByte(p, '/')
	if i < 0 {
		return p
	}
	return p[i+1:]
}

func browse_start(mode float64) float64 {
	browsePickDir = false
	browseNew = false
	if len(pathBuf) > 0 {
		browseDir = browseDirOfPath(string(pathBuf))
	} else {
		browseDir = projectPath
	}
	browseScan()
	browsePicked = ""
	return 0
}

func browse_start_project() float64 {
	browsePickDir = true
	browseNew = false
	browseDir = projectPath
	browseScan()
	browsePicked = ""
	return 0
}

func browse_start_new() float64 {
	browsePickDir = false
	browseNew = true
	browseDir = projectPath
	browseScan()
	browsePicked = ""
	return 0
}

func browse_open_entry(sel float64) float64 {
	i := int(sel)
	if i < 0 || i >= len(browseEntries) {
		return 0
	}
	e := browseEntries[i]
	if e.name == ".." {
		browseDir = browseParent(browseDir)
		browseScan()
		return 0
	}
	if e.dir {
		browseDir = browseJoin(browseDir, e.name)
		browseScan()
		return 0
	}
	return 0
}

func browse_choose_dir() float64 {
	if browseDir != "" {
		projectPath = browseDir
		addRecent(projectPath)
	}
	browsePickDir = false
	return 0
}

func browse_choose_entry(sel float64) float64 {
	i := int(sel)
	if i < 0 || i >= len(browseEntries) {
		return 0
	}
	e := browseEntries[i]
	if e.name == ".." {
		browseDir = browseParent(browseDir)
		browseScan()
		return 0
	}
	if !e.dir {
		return 0
	}
	browseDir = browseJoin(browseDir, e.name)
	if browseDir != "" {
		projectPath = browseDir
		addRecent(projectPath)
	}
	browsePickDir = false
	return 1
}

func browse_up() float64 {
	browseDir = browseParent(browseDir)
	browseScan()
	return 0
}

func browse_count() float64 {
	return float64(len(browseEntries))
}

func browse_name_len(i float64) float64 {
	idx := int(i)
	if idx < 0 || idx >= len(browseEntries) {
		return 0
	}
	return float64(len(browseEntries[idx].name))
}

func browse_name_byte(i, j float64) float64 {
	idx := int(i)
	if idx < 0 || idx >= len(browseEntries) {
		return -1
	}
	k := int(j)
	if k < 0 || k >= len(browseEntries[idx].name) {
		return -1
	}
	return float64(browseEntries[idx].name[k])
}

func browse_is_dir(i float64) float64 {
	idx := int(i)
	if idx < 0 || idx >= len(browseEntries) || !browseEntries[idx].dir {
		return 0
	}
	return 1
}

func browse_pick_open(sel float64) float64 {
	i := int(sel)
	if i < 0 || i >= len(browseEntries) {
		return 0
	}
	e := browseEntries[i]
	if e.name == ".." {
		browseDir = browseParent(browseDir)
		browseScan()
		return 0
	}
	if e.dir {
		browseDir = browseJoin(browseDir, e.name)
		browseScan()
		return 0
	}
	browsePicked = e.name
	pathBuf = []byte(browseJoin(browseDir, e.name))
	return 1
}

func browse_pick_save(sel float64) float64 {
	i := int(sel)
	if i < 0 || i >= len(browseEntries) {
		return 0
	}
	e := browseEntries[i]
	if e.name == ".." {
		browseDir = browseParent(browseDir)
		browseScan()
		return 0
	}
	if e.dir {
		browseDir = browseJoin(browseDir, e.name)
		browseScan()
		return 0
	}
	browsePicked = e.name
	return 1
}

func browse_picked_len() float64 {
	return float64(len(browsePicked))
}

func browse_picked_byte(k float64) float64 {
	i := int(k)
	if i < 0 || i >= len(browsePicked) {
		return -1
	}
	return float64(browsePicked[i])
}

func browseSuggested() string {
	if browseNew {
		return "untitled.txt"
	}
	base := browseBaseName(string(pathBuf))
	if base == "" {
		base = "untitled.txt"
	}
	return base
}

func browse_suggested_len() float64 {
	return float64(len(browseSuggested()))
}

func browse_suggested_byte(k float64) float64 {
	s := browseSuggested()
	i := int(k)
	if i < 0 || i >= len(s) {
		return -1
	}
	return float64(s[i])
}

func ui_buf_clear() float64 {
	uiBuf = uiBuf[:0]
	return 0
}

func ui_buf_add(c float64) float64 {
	uiBuf = append(uiBuf, byte(int(c)&0xff))
	return c
}

func browse_build_path() float64 {
	pathBuf = []byte(browseJoin(browseDir, string(uiBuf)))
	return float64(len(pathBuf))
}

func browse_build_new_path() float64 {
	name := strings.TrimSpace(string(uiBuf))
	if name == "" || strings.ContainsAny(name, "/\\\x00") || name == "." || name == ".." {
		return 0
	}
	pathBuf = []byte(browseJoin(browseDir, name))
	browseNew = false
	return 1
}

// ------------------------------------------------------- overlay drawing ----

type menuEntry struct {
	label string
	hint  string
}

var menuDefs = [][]menuEntry{
	{{"New", "Ctrl+N"}, {"Open...", "Ctrl+O"}, {"Open Project...", ""}, {"Save", "Ctrl+S"}, {"Save As...", ""}, {"Quit", "Ctrl+Q"}},
	{{"Undo", "Ctrl+Z"}, {"Redo", "Ctrl+Y"}, {"Goto Line...", "Ctrl+G"}},
	{{"Theme...", ""}, {"Toggle Light/Dark", "Ctrl+B"}, {"Cycle Theme", "Ctrl+T"}, {"Toggle High Contrast", ""}},
}

func menu_items(m float64) float64 {
	i := int(m)
	if i < 0 || i >= len(menuDefs) {
		return 0
	}
	return float64(len(menuDefs[i]))
}

func uiMove(row, col int) {
	outBuf = append(outBuf, "\x1b["...)
	outBuf = strconv.AppendInt(outBuf, int64(row), 10)
	outBuf = append(outBuf, ';')
	outBuf = strconv.AppendInt(outBuf, int64(col), 10)
	outBuf = append(outBuf, 'H')
}

func uiAt(row, col int, fg, bg rgb, attr, s string) {
	if row < 1 || col < 1 {
		return
	}
	uiMove(row, col)
	appendStyle(fg, bg, attr)
	outBuf = append(outBuf, s...)
}

func fitText(s string, width int) string {
	if width <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) > width {
		r = r[:width]
	}
	out := string(r)
	if len(r) < width {
		out += strings.Repeat(" ", width-len(r))
	}
	return out
}

func uiTop(width int, title string) string {
	inner := width - 2
	if title == "" {
		return "┌" + strings.Repeat("─", inner) + "┐"
	}
	tr := []rune(title)
	if len(tr) > inner-2 {
		tr = tr[:inner-2]
	}
	left := (inner - len(tr) - 2) / 2
	if left < 0 {
		left = 0
	}
	right := inner - left - len(tr) - 2
	if right < 0 {
		right = 0
	}
	return "┌" + strings.Repeat("─", left) + "┤" + string(tr) + "├" + strings.Repeat("─", right) + "┐"
}

func uiBox(row, col, width, height int, title string) {
	if width < 4 || height < 2 {
		return
	}
	t := currentTheme()
	uiAt(row, col, t.border, t.bg, "", uiTop(width, title))
	for r := 1; r < height-1; r++ {
		uiAt(row+r, col, t.border, t.bg, "", "│")
		uiAt(row+r, col+width-1, t.border, t.bg, "", "│")
	}
	uiAt(row+height-1, col, t.border, t.bg, "", "└"+strings.Repeat("─", width-2)+"┘")
}

func uiHint(row, col, width int, hint string) {
	if row > termRows-1 {
		return
	}
	t := currentTheme()
	uiAt(row, col, t.svg, t.bg, "", fitText(hint, width))
}

func draw_menubar(menuIdx, itemIdx, mode float64) float64 {
	loadLaunch()
	if termCols < 44 {
		return 0
	}
	t := currentTheme()
	titles := []string{" File ", " Edit ", " View "}
	col := termCols - 18 + 1
	for i, title := range titles {
		fg, bg, attr := t.text, t.bg, ""
		if int(mode) == 4 && i == int(menuIdx) {
			fg, bg, attr = rgb{255, 255, 255}, t.highlight, ";1"
		}
		uiAt(1, col, fg, bg, attr, title)
		col += len(title)
	}
	return 0
}

func overlay_menu(mi, ii float64) float64 {
	loadLaunch()
	m := int(mi)
	if m < 0 || m >= len(menuDefs) {
		return 0
	}
	t := currentTheme()
	items := menuDefs[m]
	width := 26
	if width > termCols {
		width = termCols
	}
	inner := width - 2
	height := len(items) + 2
	col := termCols - 17 + m*6
	if col+width-1 > termCols {
		col = termCols - width + 1
	}
	if col < 1 {
		col = 1
	}
	row := 2
	if row+height-1 > termRows-1 {
		return 0
	}
	uiBox(row, col, width, height, "")
	for idx, it := range items {
		r := row + 1 + idx
		selected := idx == int(ii)
		fg, bg, attr := t.text, t.bg, ""
		if selected {
			fg, bg, attr = rgb{255, 255, 255}, t.highlight, ";1"
		}
		line := " " + it.label
		gap := inner - len([]rune(line)) - len([]rune(it.hint)) - 1
		if gap < 1 {
			gap = 1
		}
		content := line + strings.Repeat(" ", gap) + it.hint + " "
		uiAt(r, col+1, fg, bg, attr, fitText(content, inner))
		uiAt(r, col+width-1, t.border, t.bg, "", "│")
	}
	return 0
}

func overlay_themes(sel float64) float64 {
	loadLaunch()
	t := currentTheme()
	width := 38
	if width > termCols-2 {
		width = termCols - 2
	}
	if width < 16 {
		return 0
	}
	total := int(theme_option_count())
	visible := termRows - 6
	if visible > total {
		visible = total
	}
	if visible < 5 {
		visible = 5
	}
	height := visible + 2
	row := 2 + (termRows-2-height)/2
	if row < 2 {
		row = 2
	}
	if row+height > termRows-1 {
		visible = termRows - 1 - row - 2
		if visible < 1 {
			return 0
		}
		height = visible + 2
	}
	col := (termCols-width)/2 + 1
	if col < 1 {
		col = 1
	}
	uiBox(row, col, width, height, " Theme ")
	start := int(sel) - visible/2
	if start < 0 {
		start = 0
	}
	if start > total-visible {
		start = total - visible
	}
	for r := 0; r < visible; r++ {
		idx := start + r
		if idx >= total {
			break
		}
		selected := idx == int(sel)
		fg, bg, attr := t.text, t.bg, ""
		if selected {
			fg, bg, attr = rgb{255, 255, 255}, t.highlight, ";1"
		}
		prefix := "  "
		if selected {
			prefix = "> "
		}
		label := prefix + themeOptionName(idx)
		if idx == themeIndex() {
			label += " *"
		}
		uiAt(row+1+r, col+1, fg, bg, attr, fitText(label, width-2))
		uiAt(row+1+r, col+width-1, t.border, t.bg, "", "│")
	}
	uiHint(row+height, col, width, "Up/Down select  Enter apply  Esc cancel")
	return 0
}

func overlay_files(sel, saveMode, sfocus float64) float64 {
	loadLaunch()
	if len(browseEntries) == 0 {
		return 0
	}
	t := currentTheme()
	width := termCols - 8
	if width > 58 {
		width = 58
	}
	if width < 24 {
		width = termCols - 2
	}
	if width < 10 {
		return 0
	}
	save := saveMode != 0
	listRows := termRows - 6
	if listRows > 16 {
		listRows = 16
	}
	if listRows < 3 {
		listRows = 3
	}
	height := listRows + 2
	if save {
		height++
	}
	row := 2 + (termRows-2-height)/2
	if row < 2 {
		row = 2
	}
	if row+height > termRows-1 {
		listRows = termRows - 1 - row - 2
		if save {
			listRows--
		}
		if listRows < 1 {
			return 0
		}
		height = listRows + 2
		if save {
			height++
		}
	}
	col := (termCols-width)/2 + 1
	if col < 1 {
		col = 1
	}
	title := " Open "
	if save {
		title = " Save "
	}
	if browsePickDir {
		title = " Project "
	}
	if browseNew {
		title = " New "
	}
	dirShow := browseDir
	if dirShow == "" {
		dirShow = "."
	}
	title += dirShow + " "
	hint := "Up/Down select  Enter open  Right dir  Left up  Esc cancel"
	if browsePickDir {
		hint = "Up/Down select  Enter choose  Right dir  Left up  Tab current  Esc cancel"
	}
	if save {
		hint = "Up/Down select  Enter choose  Tab name  Esc cancel"
	}
	uiBox(row, col, width, height, title)
	inner := width - 2
	count := len(browseEntries)
	start := 0
	if count > listRows {
		start = int(sel) - listRows/2
		if start < 0 {
			start = 0
		}
		if start > count-listRows {
			start = count - listRows
		}
	}
	for r := 0; r < listRows; r++ {
		idx := start + r
		rr := row + 1 + r
		if idx >= count {
			uiAt(rr, col+1, t.text, t.bg, "", fitText("", inner))
			uiAt(rr, col+width-1, t.border, t.bg, "", "│")
			continue
		}
		e := browseEntries[idx]
		selected := idx == int(sel)
		fg, bg, attr := t.text, t.bg, ""
		if e.dir {
			fg, attr = t.highlight, ";1"
		}
		if selected {
			fg, bg, attr = rgb{255, 255, 255}, t.highlight, ";1"
		}
		name := e.name
		if e.name == ".." {
			name = "../"
		} else if e.dir {
			name += "/"
		}
		prefix := "  "
		if selected {
			prefix = "> "
		}
		uiAt(rr, col+1, fg, bg, attr, fitText(prefix+name, inner))
		uiAt(rr, col+width-1, t.border, t.bg, "", "│")
	}
	if save {
		nr := row + 1 + listRows
		ufg, ubg, uattr := t.text, t.base, ""
		countStr := string(uiBuf)
		if sfocus != 0 {
			ufg, ubg, uattr = t.bg, t.highlight, ";1"
			countStr += "_"
		}
		line := " Name: " + countStr
		uiAt(nr, col+1, ufg, ubg, uattr, fitText(line, inner))
		uiAt(nr, col+width-1, t.border, t.bg, "", "│")
	}
	if save {
		if sfocus != 0 {
			hint = "Type name  Enter save  Tab list  Esc cancel"
		}
	}
	if browseNew {
		hint = "Up/Down select folder  Enter open  Tab name  Esc cancel"
		if sfocus != 0 {
			hint = "Type name  Enter create  Tab list  Esc cancel"
		}
	}
	uiHint(row+height, col, width, hint)
	return 0
}

func overlay_goto() float64 {
	loadLaunch()
	t := currentTheme()
	width := 36
	if width > termCols-2 {
		width = termCols - 2
	}
	if width < 16 {
		return 0
	}
	height := 3
	row := 2 + (termRows-2-height)/2
	if row < 2 {
		row = 2
	}
	if row+height > termRows-1 {
		return 0
	}
	col := (termCols-width)/2 + 1
	if col < 1 {
		col = 1
	}
	uiBox(row, col, width, height, " Goto line ")
	line := "  Line: " + string(uiBuf) + "_"
	uiAt(row+1, col+1, t.text, t.base, "", fitText(line, width-2))
	uiAt(row+1, col+width-1, t.border, t.bg, "", "│")
	uiHint(row+height, col, width, "Type a number  Up/Down adjust  Enter go  Esc cancel")
	return 0
}

type welcomeLine struct {
	text string
	sel  bool
}

func overlay_welcome(sel, recentCount float64) float64 {
	loadLaunch()
	t := currentTheme()
	width := 50
	if width > termCols-2 {
		width = termCols - 2
	}
	if width < 20 {
		return 0
	}
	lines := []welcomeLine{
		{text: "Scriptura Lite"},
		{text: ""},
		{text: "New File", sel: int(sel) == 0},
		{text: "Open File...", sel: int(sel) == 1},
		{text: "Open Project...", sel: int(sel) == 2},
	}
	recent := int(recentCount)
	if recent > 5 {
		recent = 5
	}
	if recent > 0 {
		lines = append(lines, welcomeLine{text: ""})
		lines = append(lines, welcomeLine{text: "Recent Projects"})
		for i := 0; i < recent; i++ {
			lines = append(lines, welcomeLine{text: recentEntry(i), sel: int(sel) == 3+i})
		}
	}
	height := len(lines) + 2
	row := 2 + (termRows-2-height)/2
	if row < 2 {
		row = 2
	}
	if row+height > termRows-1 {
		return 0
	}
	col := (termCols-width)/2 + 1
	if col < 1 {
		col = 1
	}
	uiBox(row, col, width, height, " Scriptura Lite ")
	for i, ln := range lines {
		fg, bg, attr := t.text, t.bg, ""
		label := ln.text
		if i == 0 {
			fg, attr = t.highlight, ";1"
			label = "  " + ln.text
		} else if ln.text == "Recent Projects" {
			fg = t.svg
			label = "  " + ln.text
		} else if i >= 2 && i <= 4 {
			label = "    " + ln.text
			if ln.sel {
				label = "  > " + ln.text
				fg, bg, attr = rgb{255, 255, 255}, t.highlight, ";1"
			}
		} else if i > 4 && ln.text != "" {
			label = "    " + ln.text
			if ln.sel {
				label = "  > " + ln.text
				fg, bg, attr = rgb{255, 255, 255}, t.highlight, ";1"
			}
		}
		uiAt(row+1+i, col+1, fg, bg, attr, fitText(label, width-2))
		uiAt(row+1+i, col+width-1, t.border, t.bg, "", "│")
	}
	uiHint(row+height, col, width, "Type to new file  Enter choose  Esc menu  Ctrl+Q quit")
	return 0
}
