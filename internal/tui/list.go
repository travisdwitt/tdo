package tui

import (
	"slices"
	"strconv"
	"strings"

	"tdo/internal/task"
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

type view struct {
	cur  int
	off  int
	filt string
	day  string
}

type list struct {
	view
	path  string
	order func(a, b task.Task) int
	tasks []task.Task
	seen  string
}

func (l *list) rows() []int {
	q := strings.ToLower(l.filt)
	var out []int
	for i, t := range l.tasks {
		match := q == "" || strings.Contains(strings.ToLower(t.Line()+"\n"+strings.Join(t.Notes, "\n")), q)
		if l.day != "" {
			match = t.Due == l.day
		}
		if match {
			out = append(out, i)
		}
	}
	l.sort(out)
	return out
}

func (l *list) sort(ids []int) {
	slices.SortStableFunc(ids, func(i, j int) int { return l.order(l.tasks[i], l.tasks[j]) })
}

func (l *list) focus(task int) {
	for r, i := range l.rows() {
		if i == task {
			l.cur = r
			return
		}
	}
}

func (l *list) find(s string) int {
	return slices.IndexFunc(l.tasks, func(t task.Task) bool { return t.String() == s })
}

func (l *list) current() string {
	if t := l.selected(); t != nil {
		return t.String()
	}
	return ""
}

func (l *list) sel() (int, bool) {
	r := l.rows()
	if len(r) == 0 {
		return 0, false
	}
	l.cur = max(0, min(l.cur, len(r)-1))
	return r[l.cur], true
}

func (l *list) selected() *task.Task {
	if i, ok := l.sel(); ok {
		return &l.tasks[i]
	}
	return nil
}

func (a *app) cell(t task.Task, n int, sel bool, iw int) []string {
	textW := iw - gutter - 2
	preview := wrapText(t.Title, textW)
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
			s = shade(s, selBG)
		}
		out = append(out, s)
	}

	bar := "  "
	if sel {
		bar = " " + cYellow + "▌" + rst
	}
	num := strconv.Itoa(n)
	if len(num) < 3 {
		num = " " + num
	}
	indent := bar + strings.Repeat(" ", gutter-2)
	mark := "   "
	if !t.Done {
		mark = chip(t.Pri, false)
	}
	for i, ln := range preview {
		switch i {
		case 0:
			row(bar + mark + " " + colorBody(ln))
		case 1:
			row(bar + fgDim + pad(num, gutter-3) + rst + " " + colorBody(ln))
		default:
			row(indent + colorBody(ln))
		}
	}

	tags := truncVis(indent+colorMeta(t), iw)
	right, rc := age(t.Created), fgFaint
	switch {
	case t.Done:
		var dates []string
		if t.Due != "" {
			dates = append(dates, "due: "+t.Due)
		}
		if t.Completed != "" {
			dates = append(dates, "done: "+t.Completed)
		}
		right, rc = strings.Join(dates, "  "), fgDim
	case t.Due != "":
		right, rc = "due: "+t.Due, dueColor(t.Due)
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
		if i == a.tab {
			return cOrange + "[" + fgText + name + cOrange + "]" + rst
		}
		return " " + fgFaint + name + rst + " "
	}
	left := " " + bold + cURL + "tdo" + rst + "   " + tab(0, "todo") + fgFaint + "  ·  " + rst + tab(1, "done") + fgFaint + "  ·  " + rst + tab(calTab, "calendar") + " "
	left = truncVis(left, iw-2)
	right := ""
	if l.filt != "" {
		right = " " + cOrange + "find: " + cURL + truncVis(l.filt, 24) + rst + " "
	}
	n := len(l.tasks)
	if a.tab == calTab {
		n = 0
		for _, t := range l.tasks {
			if strings.HasPrefix(t.Due, l.day[:len("2006-01")]) {
				n++
			}
		}
	}
	right += " " + fgDim + strconv.Itoa(n) + rst + " "
	fill := iw - vis(left) - vis(right) - 1
	if fill < 0 {
		fill, right = iw-vis(left)-1, ""
	}
	return fgFaint + bTL + bH + rst + left + fgFaint + strings.Repeat(bH, fill) + rst + right + fgFaint + bTR + rst
}

func (a *app) status(iw int) string {
	switch {
	case a.ask != nil && a.ask.abort:
		return " " + fgDim + "ctrl-c: quit" + rst
	case a.typing:
		return " " + cYellow + "/" + rst + fgText + a.query + bgCursor + " " + rst
	case a.line != nil:
		label, c := "find", cYellow
		switch a.mode {
		case modeDue:
			label, c = "due date", "\x1b[38;5;80m"
		case modeYear:
			label = "year"
		}
		in := a.line.lines[0]
		from := max(0, len(in)-(iw-len(label)-6))
		in, at := in[from:], max(0, a.line.at.col-from)
		return " " + c + label + " > " + rst + fgText + string(in[:at]) + bgCursor + " " + rst + fgText + string(in[at:]) + rst
	case a.mode == modeAdd:
		return " " + "\x1b[38;5;223m" + "new task" + rst
	case a.msg != "":
		return " " + a.msg
	case a.mode == modeView:
		return " " + fgDim + "j/k: task  pgup/dn: scroll  e: edit  /: find  n/N: match  esc: back" + rst
	case a.mode == modeEdit:
		return a.formStatus()
	}
	keys := []string{"a: add", "e: edit", "f: finish", "D: delete", "/: find"}
	if a.tab == 1 {
		keys = []string{"u: restore", "D: delete", "/: find"}
	}
	if a.tab == calTab {
		keys = []string{"pgup/dn: month", "T: today", "Y: year", "enter: select", "a: add", "/: find"}
		if a.pick {
			keys = []string{"j/k: task", "enter: open", "a: add", "e: edit", "f: finish", "D: delete", "/: find", "esc: back"}
		}
	}
	return " " + fgDim + strings.Join(keys, "  ") + rst
}

func (a *app) formStatus() string {
	name := [...]string{"NORMAL", "INSERT", "VISUAL", "V-LINE"}[a.form.body.mode]
	hint := "tab: header  i: insert  v: visual  /: find  esc: done/save"
	switch {
	case a.form.input != nil:
		name, hint = "INSERT", "enter/esc: done"
	case a.form.field >= 0:
		hint = "tab/S-tab: move  enter: edit  esc: done/save"
	case a.form.body.mode == insert:
		hint = "esc: normal"
	case a.form.body.mode != normal:
		hint = "y: yank  d: delete  c: change  esc: normal"
	}
	c := map[string]string{"NORMAL": cURL, "INSERT": "\x1b[38;5;114m", "VISUAL": cOrange, "V-LINE": "\x1b[38;5;174m"}[name]
	return " " + c + "-- " + name + " --" + rst + "  " + fgDim + hint + rst
}

func (a *app) listLines(iw, height int) []string {
	if a.tab == calTab {
		return a.month(iw, height)
	}
	l := a.current()
	rows := l.rows()
	var lines []string
	starts := make([]int, len(rows))
	for i, ri := range rows {
		starts[i] = len(lines)
		lines = append(lines, a.cell(l.tasks[ri], i+1, i == l.cur, iw)...)
	}
	if len(rows) == 0 {
		empty := "nothing here"
		if l.filt != "" {
			empty = "no match for " + l.filt
		}
		lines = []string{strings.Repeat(" ", iw), pad("  "+fgFaint+empty+rst, iw)}
	}
	if l.cur < len(starts) {
		if starts[l.cur] < l.off {
			l.off = starts[l.cur]
		}
		if end := starts[l.cur] + cellText + 2; end > l.off+height {
			l.off = end - height
		}
	}
	l.off = max(0, min(l.off, len(lines)-height))
	return lines[l.off:]
}

func (a *app) viewLines(t task.Task, iw, height int) []string {
	lines, cur := a.detail(t, iw)
	if cur >= 0 && (a.form != nil || a.seek) {
		if cur < height {
			a.top = 0
		}
		a.top = max(cur-height+1, min(a.top, cur))
	}
	a.seek = false
	a.top = max(0, min(a.top, len(lines)-height))
	return lines[a.top:]
}

func (a *app) render() {
	cardW := a.w - 2*marginX
	if cardW < 30 {
		cardW = a.w
	}
	iw := cardW - 2
	height := max(3, a.h-2*marginY-chrome)

	lines := a.listLines(iw, height)
	if t := a.current().selected(); t != nil && (a.mode == modeView || a.mode == modeEdit) {
		lines = a.viewLines(*t, iw, height)
	}

	b := a.out
	b.WriteString("\x1b[H\x1b[2J")
	if a.solo {
		if a.ask != nil {
			a.drawPopup(height, cardW)
		} else if a.add != nil {
			a.drawAdd(height, cardW)
		}
		b.Flush()
		return
	}
	mx := strings.Repeat(" ", (a.w-cardW)/2)
	show := "\x1b[?25l"
	put := func(s string) {
		if strings.Contains(s, caret) {
			s, show = strings.Replace(s, caret, "\x1b7", 1), "\x1b8\x1b[6 q\x1b[?25h"
		}
		b.WriteString(mx + s + "\x1b[K\r\n")
	}
	b.WriteString(strings.Repeat("\r\n", marginY))

	put(a.title(iw, a.current()))
	for i := range height {
		s := strings.Repeat(" ", iw)
		if i < len(lines) {
			s = lines[i]
		}
		put(fgFaint + bV + rst + s + fgFaint + bV + rst)
	}
	put(fgFaint + bML + strings.Repeat(bH, iw) + bMR + rst)
	tip := ""
	if !a.writing() {
		tip = fgDim + "  ?: help " + rst
	}
	room := iw - vis(tip)
	put(fgFaint + bV + rst + pad(truncVis(a.status(iw), room), room) + tip + fgFaint + bV + rst)
	put(fgFaint + bBL + strings.Repeat(bH, iw) + bBR + rst)
	if a.ask != nil {
		a.drawPopup(height, cardW)
	} else if a.add != nil {
		a.drawAdd(height, cardW)
	}
	b.WriteString(show)
	b.Flush()
}
