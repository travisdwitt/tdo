package tui

import (
	"strconv"
	"strings"

	"tdo/internal/task"
)

type page struct {
	lines []string
	cur   int
	iw    int
}

func (p *page) add(s string) { p.lines = append(p.lines, pad(" "+s, p.iw)) }

func (a *app) detail(t task.Task, iw int) ([]string, int) {
	v := values(t)
	if a.form != nil {
		v = a.form.vals
	}
	p := &page{cur: -1, iw: iw}
	a.headerLines(p, v, t.Done)
	p.add(" " + fgFaint + strings.Repeat("─", max(0, iw-4)) + rst)
	a.titleLines(p, v[fTitle])
	if a.form != nil || len(t.Notes) > 0 {
		p.add("")
		_, body := a.doc()
		for row, r := range body {
			a.block(p, r, row, fgText, "")
		}
	}
	return p.lines, p.cur
}

func (a *app) headerLines(p *page, v [fCount]string, done bool) {
	w := p.iw - 4
	l := a.current()
	count := strconv.Itoa(l.cur+1) + " of " + strconv.Itoa(len(l.rows()))
	cols := a.columns(w)
	last := 2*len(strconv.Itoa(len(l.rows()))) + len(" of ")
	line := ""
	flush := func() {
		line = strings.TrimRight(line, " ")
		if len(p.lines) == 0 {
			line = pad(line, w+1-len(count)) + fgDim + count + rst
		}
		p.add(line)
		line = ""
	}
	for _, group := range [][]int{{fPri, fCreated, fDue, fDone, fRec}, {fCtx, fProj}} {
		for _, i := range group {
			s := pad(a.item(i, v[i], done, w), cols[i])
			room := w + 2
			if len(p.lines) == 0 {
				room -= last + 2
			}
			if line != "" && vis(line)+vis(s)+2 > room {
				flush()
			}
			if line != "" {
				line += "  "
			}
			line += s
			if a.form != nil && a.form.field == i {
				p.cur = len(p.lines)
			}
		}
		flush()
	}
}

func (a *app) columns(w int) [fTitle]int {
	var out [fTitle]int
	l := a.current()
	for _, j := range l.rows() {
		t := l.tasks[j]
		v := values(t)
		for i := range out {
			out[i] = max(out[i], vis(cell(i, v[i], t.Done, w))+2)
		}
	}
	return out
}

func (a *app) item(i int, val string, done bool, w int) string {
	left, right := " ", " "
	if a.form != nil && a.form.field == i {
		left, right = cYellow+"["+rst, cYellow+"]"+rst
		if a.form.input != nil {
			f := specs[i]
			in := strings.Replace(window(a.form.input, w-len(f.label)-2), bgCursor, caret, 1)
			return left + fgDim + f.label + rst + in + right
		}
	}
	return left + cell(i, val, done, w) + right
}

func cell(i int, val string, done bool, w int) string {
	f := specs[i]
	if i == fPri {
		var p byte
		if val != "" {
			p = strings.ToUpper(val)[0]
		}
		return truncVis(chip(p, done), w-2)
	}

	note, color := "", fgFaint
	if f.note != nil {
		note = f.note(val, done)
	}
	if i == fCtx || i == fProj {
		val = strings.ReplaceAll(val, ", ", "  ")
	}
	if val == "" {
		val = "—"
	} else {
		color = f.color(val, done)
	}
	s := fgDim + f.label + rst + color + val + rst
	if note != "" {
		s += fgFaint + " (" + note + ")" + rst
	}
	return truncVis(s, w-2)
}

func window(e *editor, room int) string {
	r, c := append(append([]rune{}, e.lines[0]...), ' '), e.at.col
	room = max(1, room)
	from := max(0, c-room+1)
	return paint(r[from:min(len(r), from+room)], fgText, func(i int) string {
		if i == c-from {
			return bgCursor
		}
		return ""
	})
}

func (a *app) titleLines(p *page, title string) {
	left, right := "  ", ""
	first := len(p.lines)
	if a.form != nil && a.form.field == fTitle {
		p.cur, left, right = first, " "+cYellow+"["+rst, cYellow+"]"+rst
	}
	label := ""
	if a.form != nil {
		label = "Title: "
	}
	p.iw -= len(label)
	a.block(p, []rune(title), -1, bold+fgText, right)
	p.iw += len(label)
	head := left + fgDim + label + rst
	for i := first; i < len(p.lines); i++ {
		p.lines[i] = pad(head+strings.TrimPrefix(p.lines[i], "  "), p.iw)
		head = strings.Repeat(" ", 2+len(label))
	}
}

func (a *app) block(p *page, r []rune, row int, base, tail string) {
	lines, at := a.wrapped(r, row, p.iw-4, base)
	if at >= 0 {
		p.cur = len(p.lines) + at
	}
	lines[len(lines)-1] += tail
	for _, s := range lines {
		p.add(" " + s)
	}
}

func (a *app) wrapped(r []rune, row, w int, base string) ([]string, int) {
	cur := -1
	var sel func(int) bool
	block := bgCursor
	if f := a.form; f != nil {
		v := f.body
		if f.input != nil || v.mode == insert {
			block = caret
		}
		switch {
		case row < 0 && f.input != nil && f.field == fTitle:
			r, cur = f.input.lines[0], f.input.at.col
		case row >= 0 && f.field < 0:
			if row == v.at.row {
				cur = v.at.col
			}
			lo, hi := v.anchor, v.at
			if hi.before(lo) {
				lo, hi = hi, lo
			}
			switch v.mode {
			case visual:
				sel = func(i int) bool { p := pos{row, i}; return !p.before(lo) && !hi.before(p) }
			case vline:
				sel = func(int) bool { return row >= lo.row && row <= hi.row }
			}
		}
	}
	var hits [][2]int
	if a.query != "" {
		hits = spans(r, a.query)
	}
	style := func(i int) string {
		if i == cur {
			return block
		}
		if sel != nil && sel(i) {
			return bgSelect
		}
		switch from := hitAt(hits, i); {
		case from < 0:
			return ""
		case a.at == (pos{row, from}):
			return bgFocus
		}
		return bgHit
	}
	full := r
	if cur == len(r) || sel != nil && len(r) == 0 && sel(0) {
		full = append(append([]rune{}, r...), ' ')
	}
	mark := cur
	if mark < 0 && a.seek && a.at.row == row {
		mark = a.at.col
	}
	var out []string
	at := -1
	for _, f := range folds(full, w) {
		if mark >= f[0] && mark < f[1] {
			at = len(out)
		}
		out = append(out, paint(full[f[0]:f[1]], base, func(i int) string { return style(f[0] + i) }))
	}
	return out, at
}
