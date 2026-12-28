package tui

import (
	"slices"
	"strings"
)

func (e *editor) command(k string) {
	if len(k) == 1 && k >= "0" && k <= "9" && (k != "0" || e.count > 0) {
		e.count = min(9999, e.count*10+int(k[0]-'0'))
		return
	}
	if e.g {
		e.g = false
		if k != "g" {
			e.reset()
			return
		}
		k = "gg"
	} else if k == "g" {
		e.g = true
		return
	}
	counted := e.count > 0 || e.times > 0
	n := max(1, e.count) * max(1, e.times)

	if p, how, ok := e.motion(k, n, counted); ok {
		e.travel(k, n, p, how)
		e.reset()
		return
	}
	if e.mode == visual || e.mode == vline {
		e.pick(k)
		e.reset()
		return
	}
	if e.op != "" {
		if k == e.op {
			e.apply(k, e.at, pos{min(len(e.lines)-1, e.at.row+n-1), 0}, linewise)
		}
		e.reset()
		return
	}
	switch k {
	case "y", "d", "c":
		e.op, e.times, e.count = k, e.count, 0
		return
	case "i", "a", "I", "A", "o", "O":
		e.begin(k)
	case "v":
		e.mode, e.anchor = visual, e.at
	case "V":
		e.mode, e.anchor = vline, e.at
	case "x":
		if len(e.lines[e.at.row]) > 0 {
			e.apply("d", e.at, pos{e.at.row, min(len(e.lines[e.at.row]), e.at.col+n) - 1}, inclusive)
		}
	case "D", "C":
		row := min(len(e.lines)-1, e.at.row+n-1)
		op := "d"
		if k == "C" {
			op = "c"
		}
		e.apply(op, e.at, pos{row, len(e.lines[row])}, exclusive)
	case "p", "P":
		e.paste(k == "p", n)
	case "u":
		for range n {
			e.swap(&e.undo, &e.redo)
		}
	case "\x12":
		for range n {
			e.swap(&e.redo, &e.undo)
		}
	}
	e.reset()
}

func (e *editor) travel(k string, n int, p pos, how kind) {
	if e.op != "" {
		switch {
		case how == linewise && k != "gg" && k != "G" && p.row == e.at.row:
			return
		case (k == "$" || k == "end") && p.col == len(e.lines[p.row]):
			how = exclusive
		case k == "w":
			switch {
			case e.op == "c" && e.class(e.at) != 0:
				p, how = e.at, inclusive
				for range n - 1 {
					p = e.word(p)
				}
				p = e.tail(p)
			case e.blank(e.at) && p.row > e.at.row:
				p, how = pos{p.row - 1, 0}, linewise
			case p.row > e.at.row:
				p = pos{p.row - 1, len(e.lines[p.row-1])}
			case p.col == len(e.lines[p.row]):
				how = exclusive
			}
		}
		e.apply(e.op, e.at, p, how)
		return
	}
	e.at = p
}

func (e *editor) pick(k string) {
	how := inclusive
	if e.mode == vline {
		how = linewise
	}
	switch k {
	case "esc":
		e.mode = normal
	case "v", "V":
		to := visual
		if k == "V" {
			to = vline
		}
		if e.mode == to {
			e.mode = normal
		} else {
			e.mode = to
		}
	case "o":
		e.at, e.anchor = e.anchor, e.at
	case "y", "d", "c", "x":
		if k == "x" {
			k = "d"
		}
		e.mode = normal
		e.apply(k, e.anchor, e.at, how)
	}
}

func (e *editor) apply(op string, a, b pos, how kind) {
	if b.before(a) {
		a, b = b, a
	}
	if op != "y" {
		e.mark()
	}
	if how == linewise {
		var text []string
		for _, l := range e.lines[a.row : b.row+1] {
			text = append(text, string(l))
		}
		e.reg, e.rows = []rune(strings.Join(text, "\n")), true
		switch op {
		case "y":
			e.at = pos{a.row, e.at.col}
		case "d":
			e.lines = slices.Delete(e.lines, a.row, b.row+1)
			if len(e.lines) == 0 {
				e.lines = [][]rune{{}}
			}
			e.at = pos{min(a.row, len(e.lines)-1), 0}
		case "c":
			e.lines = slices.Replace(e.lines, a.row, b.row+1, []rune{})
			e.at, e.mode = pos{a.row, 0}, insert
		}
		return
	}
	if how == inclusive {
		b, _ = e.next(b)
	}
	e.reg, e.rows = e.slice(a, b), false
	if op != "y" {
		joined := append(slices.Clone(e.lines[a.row][:a.col]), e.lines[b.row][b.col:]...)
		e.lines = slices.Replace(e.lines, a.row, b.row+1, joined)
	}
	e.at = a
	if op == "c" {
		e.mode = insert
	}
}

func (e *editor) slice(a, b pos) []rune {
	if a.row == b.row {
		return slices.Clone(e.lines[a.row][a.col:b.col])
	}
	out := slices.Clone(e.lines[a.row][a.col:])
	for _, l := range e.lines[a.row+1 : b.row] {
		out = append(append(out, '\n'), l...)
	}
	return append(append(out, '\n'), e.lines[b.row][:b.col]...)
}

func (e *editor) paste(after bool, n int) {
	if e.reg == nil && !e.rows {
		return
	}
	e.mark()
	if e.rows {
		row := e.at.row
		if after {
			row++
		}
		var add [][]rune
		for range n {
			add = append(add, newEditor(string(e.reg)).lines...)
		}
		e.lines = slices.Insert(e.lines, row, add...)
		e.at = pos{row, 0}
		return
	}
	col := e.at.col
	if after && len(e.lines[e.at.row]) > 0 {
		col++
	}
	line := e.lines[e.at.row]
	add := newEditor(strings.Repeat(string(e.reg), n)).lines
	tail := slices.Clone(line[col:])
	end := len(add) - 1
	add[0] = append(slices.Clone(line[:col]), add[0]...)
	last := len(add[end])
	add[end] = append(add[end], tail...)
	e.lines = slices.Replace(e.lines, e.at.row, e.at.row+1, add...)
	if end == 0 {
		e.at.col = max(col, last-1)
	} else {
		e.at.col = col
	}
}
