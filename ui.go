package main

import (
	"strconv"
	"strings"
)

const (
	marginX  = 4
	marginY  = 2
	chrome   = 4
	gutter   = 6
	cellText = 2
)

const (
	bTL, bTR, bBL, bBR = "┏", "┓", "┗", "┛"
	bH, bV, bML, bMR   = "━", "┃", "┣", "┫"
)

func (a *app) cell(t Task, sel bool, iw int) []string {
	body, meta := splitMeta(t.Text)
	textW := iw - gutter - 2
	preview := wrapText(body, textW)
	if len(preview) > cellText {
		preview = preview[:cellText]
		r := []rune(preview[cellText-1])
		if len(r) > textW-1 {
			r = r[:textW-1]
		}
		preview[cellText-1] = string(r) + "…"
	}
	for len(preview) < cellText {
		preview = append(preview, "")
	}

	var out []string
	row := func(s string) {
		s = pad(s, iw)
		if sel {
			s = selBG + strings.ReplaceAll(s, rst, rst+selBG) + rst
		}
		out = append(out, s)
	}

	bar := "  "
	if sel {
		bar = " " + accent + "▌" + rst
	}
	indent := strings.Repeat(" ", gutter)
	for i, ln := range preview {
		if i == 0 {
			row(bar + chip(t.Pri, t.Done) + " " + colorBody(ln))
		} else {
			row(indent + colorBody(ln))
		}
	}

	tags := indent + colorMeta(meta)
	right, rc := age(t.Created), fgFaint
	switch due := t.tag("due"); {
	case t.Done:
		right = t.Completed + "  " + age(t.Completed)
	case due != "":
		right, rc = "due "+due, dueColor(due)
	}
	if right != "" {
		if gap := iw - vis(tags) - len(right) - 1; gap > 0 {
			tags += strings.Repeat(" ", gap) + rc + right + rst
		}
	}
	row(tags)
	out = append(out, strings.Repeat(" ", iw))
	return out
}

func (a *app) title(iw int, l *list) string {
	tab := func(i int, name string) string {
		s := name + " " + strconv.Itoa(len(a.l[i].tasks))
		if i == a.v {
			return cDate + "[" + fgText + s + cDate + "]" + rst
		}
		return " " + fgFaint + s + rst + " "
	}
	left := " " + bold + cDate + "tdo" + rst + "   " + tab(0, "todo") + fgFaint + "  ·  " + rst + tab(1, "done") + " "
	right := ""
	if l.filt != "" {
		right = " " + cWarn + "find: " + truncVis(l.filt, 24) + rst + " "
	}
	fill := iw - vis(left) - vis(right) - 1
	if fill < 0 {
		fill, right = iw-vis(left)-1, ""
	}
	return fgFaint + bTL + bH + rst + left + fgFaint + strings.Repeat(bH, fill) + rst + right + fgFaint + bTR + rst
}

func (a *app) status(iw int) string {
	switch {
	case a.mode == "add" || a.mode == "edit" || a.mode == "filter" || a.mode == "due":
		label := map[string]string{"add": "new task", "edit": "edit", "filter": "find", "due": "due date"}[a.mode]
		in, ipos := a.input, a.ipos
		if w := iw - len(label) - 6; len(in) > w {
			in, ipos = in[len(in)-w:], ipos-(len(a.input)-w)
		}
		if ipos < 0 {
			ipos = 0
		}
		return " " + accent + label + " ❯ " + rst + fgText + in[:ipos] + "\x1b[7m " + rst + fgText + in[ipos:] + rst
	case a.mode == "confirm":
		return " " + cWarn + "delete this task?" + rst + fgDim + "   y yes   n no" + rst
	case a.msg != "":
		return " " + a.msg
	}
	keys := []string{"a: add", "e: edit", "x: done", "p: pri", "r: rec", "d: due", "D: del", "/: find", "⇥: tab", "q: quit"}
	if a.v == 1 {
		keys = []string{"u: restore", "D: del", "/: find", "⇥: tab", "q: quit"}
	}
	return " " + fgDim + strings.Join(keys, "  ") + rst
}

func (a *app) render() {
	l := a.cl()
	rows := l.rows()

	cardW := a.w - 2*marginX
	if cardW < 30 {
		cardW = a.w
	}
	iw := cardW - 2
	listH := a.h - 2*marginY - chrome
	if listH < 3 {
		listH = 3
	}

	var lines []string
	starts := make([]int, len(rows))
	for i, ri := range rows {
		starts[i] = len(lines)
		lines = append(lines, a.cell(l.tasks[ri], i == l.cur, iw)...)
	}
	if len(rows) == 0 {
		empty := "nothing here"
		if l.filt != "" {
			empty = "no match for " + l.filt
		}
		lines = []string{strings.Repeat(" ", iw), pad("  "+fgFaint+empty+rst, iw)}
	}

	cellH := cellText + 2
	if l.cur < len(starts) {
		if starts[l.cur] < l.off {
			l.off = starts[l.cur]
		}
		if end := starts[l.cur] + cellH; end > l.off+listH {
			l.off = end - listH
		}
	}
	if max := len(lines) - listH; l.off > max {
		l.off = max
	}
	if l.off < 0 {
		l.off = 0
	}

	b := a.out
	b.WriteString("\x1b[H\x1b[2J")
	mx := strings.Repeat(" ", (a.w-cardW)/2)
	put := func(s string) { b.WriteString(mx + s + "\x1b[K\r\n") }
	b.WriteString(strings.Repeat("\r\n", marginY))

	put(a.title(iw, l))
	for i := 0; i < listH; i++ {
		s := strings.Repeat(" ", iw)
		if j := l.off + i; j < len(lines) {
			s = lines[j]
		}
		put(fgFaint + bV + rst + s + fgFaint + bV + rst)
	}
	put(fgFaint + bML + strings.Repeat(bH, iw) + bMR + rst)
	put(fgFaint + bV + rst + pad(truncVis(a.status(iw), iw), iw) + fgFaint + bV + rst)
	put(fgFaint + bBL + strings.Repeat(bH, iw) + bBR + rst)
	b.Flush()
}
