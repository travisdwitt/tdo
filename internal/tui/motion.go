package tui

import "unicode"

type pos struct{ row, col int }

func (p pos) before(q pos) bool { return p.row < q.row || p.row == q.row && p.col < q.col }

type kind int

const (
	exclusive kind = iota
	inclusive
	linewise
)

func class(r rune) int {
	switch {
	case unicode.IsSpace(r):
		return 0
	case r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
		return 1
	}
	return 2
}

func (e *editor) class(p pos) int {
	if p.col >= len(e.lines[p.row]) {
		return 0
	}
	return class(e.lines[p.row][p.col])
}

func (e *editor) next(p pos) (pos, bool) {
	if p.col < len(e.lines[p.row]) {
		return pos{p.row, p.col + 1}, true
	}
	if p.row < len(e.lines)-1 {
		return pos{p.row + 1, 0}, true
	}
	return p, false
}

func (e *editor) prev(p pos) (pos, bool) {
	if p.col > 0 {
		return pos{p.row, p.col - 1}, true
	}
	if p.row > 0 {
		return pos{p.row - 1, len(e.lines[p.row-1])}, true
	}
	return p, false
}

func (e *editor) blank(p pos) bool { return len(e.lines[p.row]) == 0 }

func (e *editor) word(p pos) pos {
	if c := e.class(p); c != 0 {
		for e.class(p) == c {
			p, _ = e.next(p)
		}
	} else {
		p, _ = e.next(p)
	}
	for e.class(p) == 0 && !e.blank(p) {
		q, ok := e.next(p)
		if !ok {
			break
		}
		p = q
	}
	return p
}

func (e *editor) back(p pos) pos {
	p, _ = e.prev(p)
	for e.class(p) == 0 && !e.blank(p) {
		q, ok := e.prev(p)
		if !ok {
			return p
		}
		p = q
	}
	c := e.class(p)
	for p.col > 0 && c != 0 && e.class(pos{p.row, p.col - 1}) == c {
		p.col--
	}
	return p
}

func (e *editor) tail(p pos) pos {
	c := e.class(p)
	for c != 0 && p.col+1 < len(e.lines[p.row]) && e.class(pos{p.row, p.col + 1}) == c {
		p.col++
	}
	return p
}

func (e *editor) end(p pos) pos {
	p, _ = e.next(p)
	for e.class(p) == 0 {
		q, ok := e.next(p)
		if !ok {
			break
		}
		p = q
	}
	return e.tail(p)
}

func (e *editor) motion(k string, n int, counted bool) (pos, kind, bool) {
	p := e.at
	last := len(e.lines) - 1
	switch k {
	case "h", "left":
		return pos{p.row, max(0, p.col-n)}, exclusive, true
	case "l", "right":
		return pos{p.row, min(len(e.lines[p.row]), p.col+n)}, exclusive, true
	case "j", "down", "k", "up":
		if k == "k" || k == "up" {
			n = -n
		}
		row := max(0, min(last, p.row+n))
		return pos{row, min(e.want, len(e.lines[row]))}, linewise, true
	case "gg", "G":
		row := last
		if k == "gg" {
			row = 0
		}
		if counted {
			row = min(last, n-1)
		}
		return pos{row, 0}, linewise, true
	case "0", "home":
		return pos{p.row, 0}, exclusive, true
	case "^":
		c := 0
		for c < len(e.lines[p.row]) && unicode.IsSpace(e.lines[p.row][c]) {
			c++
		}
		return pos{p.row, c}, exclusive, true
	case "$", "end":
		row := min(last, p.row+n-1)
		return pos{row, max(0, len(e.lines[row])-1)}, inclusive, true
	case "w", "b", "e":
		step, how := e.word, exclusive
		if k == "b" {
			step = e.back
		}
		if k == "e" {
			step, how = e.end, inclusive
		}
		for range n {
			p = step(p)
		}
		return p, how, true
	}
	return p, exclusive, false
}
