package tui

import (
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	normal byte = iota
	insert
	visual
	vline
)

type snap struct {
	lines [][]rune
	at    pos
}

type editor struct {
	lines  [][]rune
	at     pos
	anchor pos
	mode   byte
	want   int
	count  int
	times  int
	op     string
	g      bool
	reg    []rune
	rows   bool
	undo   []snap
	redo   []snap
}

func newEditor(text string) *editor {
	e := &editor{}
	for _, s := range strings.Split(text, "\n") {
		e.lines = append(e.lines, []rune(s))
	}
	return e
}

func newInput(text string) *editor {
	e := newEditor(text)
	e.mode, e.at.col = insert, len(e.lines[0])
	return e
}

func (e *editor) text() string {
	out := make([]string, len(e.lines))
	for i, l := range e.lines {
		out[i] = string(l)
	}
	return strings.Join(out, "\n")
}

func (e *editor) snap() snap {
	lines := make([][]rune, len(e.lines))
	for i, l := range e.lines {
		lines[i] = slices.Clone(l)
	}
	return snap{lines, e.at}
}

func (e *editor) mark() { e.undo, e.redo = append(e.undo, e.snap()), nil }

func (e *editor) swap(from, to *[]snap) {
	if n := len(*from); n > 0 {
		*to = append(*to, e.snap())
		s := (*from)[n-1]
		*from = (*from)[:n-1]
		e.lines, e.at = s.lines, s.at
	}
}

func (e *editor) clamp() {
	e.at.row = max(0, min(e.at.row, len(e.lines)-1))
	limit := len(e.lines[e.at.row])
	if e.mode != insert {
		limit--
	}
	e.at.col = max(0, min(e.at.col, limit))
}

func (e *editor) idle() bool { return e.mode == normal && e.op == "" && e.count == 0 && !e.g }

func (e *editor) reset() { e.op, e.count, e.times, e.g = "", 0, 0, false }

func (e *editor) key(k string) {
	if e.mode == insert {
		e.insert(k)
	} else {
		e.command(k)
	}
	e.clamp()
	switch k {
	case "j", "down", "k", "up":
	case "$", "end":
		e.want = 1 << 30
	default:
		e.want = e.at.col
	}
}

func (e *editor) insert(k string) {
	line := e.lines[e.at.row]
	switch k {
	case "esc":
		e.mode = normal
		e.at.col--
		if n := len(e.undo); n > 0 && slices.EqualFunc(e.undo[n-1].lines, e.lines, slices.Equal[[]rune]) {
			e.undo = e.undo[:n-1]
		}
	case "\r", "\n":
		rest := slices.Clone(line[e.at.col:])
		e.lines[e.at.row] = line[:e.at.col]
		e.lines = slices.Insert(e.lines, e.at.row+1, rest)
		e.at = pos{e.at.row + 1, 0}
	case "\x7f", "\b":
		if e.at.col > 0 {
			e.lines[e.at.row] = slices.Delete(line, e.at.col-1, e.at.col)
			e.at.col--
		} else if e.at.row > 0 {
			col := len(e.lines[e.at.row-1])
			e.lines[e.at.row-1] = append(e.lines[e.at.row-1], line...)
			e.lines = slices.Delete(e.lines, e.at.row, e.at.row+1)
			e.at = pos{e.at.row - 1, col}
		}
	case "del":
		if e.at.col < len(line) {
			e.lines[e.at.row] = slices.Delete(line, e.at.col, e.at.col+1)
		} else if e.at.row < len(e.lines)-1 {
			e.lines[e.at.row] = append(line, e.lines[e.at.row+1]...)
			e.lines = slices.Delete(e.lines, e.at.row+1, e.at.row+2)
		}
	case "left":
		e.at.col--
	case "right":
		e.at.col++
	case "up":
		e.at.row--
	case "down":
		e.at.row++
	case "home":
		e.at.col = 0
	case "end":
		e.at.col = len(line)
	case "\t":
		for range 4 {
			e.insert(" ")
		}
	default:
		if r, n := utf8.DecodeRuneInString(k); n == len(k) && r >= ' ' {
			e.lines[e.at.row] = slices.Insert(line, e.at.col, r)
			e.at.col++
		}
	}
}

func (e *editor) begin(mode string) {
	e.mark()
	e.mode = insert
	line := e.lines[e.at.row]
	switch mode {
	case "a":
		e.at.col = min(len(line), e.at.col+1)
	case "A":
		e.at.col = len(line)
	case "I":
		p, _, _ := e.motion("^", 1, false)
		e.at = p
	case "o", "O":
		row := e.at.row
		if mode == "o" {
			row++
		}
		e.lines = slices.Insert(e.lines, row, []rune{})
		e.at = pos{row, 0}
	}
}
