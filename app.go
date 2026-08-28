package main

import (
	"bufio"
	"strings"
)

type app struct {
	l     [2]*list
	v     int
	mode  string
	input string
	ipos  int
	msg   string
	w, h  int
	out   *bufio.Writer
}

func (a *app) cl() *list { return a.l[a.v] }

func (a *app) save(i int) {
	if err := SaveTasks(a.l[i].path, a.l[i].tasks); err != nil {
		a.msg = cWarn + "save failed: " + err.Error() + rst
	}
}

func (a *app) move(n int) {
	rows := len(a.cl().rows())
	c := a.cl().cur + n
	if c >= rows {
		c = rows - 1
	}
	if c < 0 {
		c = 0
	}
	a.cl().cur = c
}

func (a *app) moveTask(from int) {
	l := a.l[from]
	i, ok := l.sel()
	if !ok {
		return
	}
	t := l.tasks[i]
	l.tasks = append(l.tasks[:i], l.tasks[i+1:]...)
	if from == 0 {
		if n, ok := t.next(); ok {
			l.tasks = append(l.tasks, n)
		}
		t.Done, t.Pri, t.Completed = true, 0, today()
		a.msg = cDate + "✓ done  " + rst + fgDim + truncVis(t.Text, a.w-20) + rst
	} else {
		t.Done, t.Completed = false, ""
		a.msg = accent + "↩ restored to todo" + rst
	}
	a.l[1-from].tasks = append(a.l[1-from].tasks, t)
	a.save(0)
	a.save(1)
}

func (a *app) cycleRec() {
	l := a.l[0]
	i, ok := l.sel()
	if !ok {
		return
	}
	r := recNext[l.tasks[i].tag("rec")]
	l.tasks[i] = l.tasks[i].setTag("rec", r)
	if s, ok := recStep[r]; ok {
		l.tasks[i] = l.tasks[i].setTag("due", shift(l.tasks[i].Created, s))
	}
	a.save(0)
}

func (a *app) commit() {
	l := a.cl()
	switch a.mode {
	case "filter":
		l.filt, l.cur, l.off = a.input, 0, 0
	case "add":
		if s := strings.TrimSpace(a.input); s != "" {
			t := ParseTask(s)
			if t.Created == "" {
				t.Created = today()
			}
			l.tasks = append(l.tasks, t)
			l.focus(len(l.tasks) - 1)
			a.save(a.v)
		}
	case "due":
		i, ok := l.sel()
		if !ok {
			break
		}
		s := strings.TrimSpace(a.input)
		if s == "" || isDate(s) {
			l.tasks[i] = l.tasks[i].setTag("due", s)
			a.save(a.v)
		} else {
			a.msg = cWarn + "due date must be YYYY-MM-DD" + rst
		}
	case "edit":
		if i, ok := l.sel(); ok {
			if s := strings.TrimSpace(a.input); s != "" {
				l.tasks[i] = ParseTask(s)
				l.focus(i)
				a.save(a.v)
			}
		}
	}
	a.mode, a.input, a.ipos = "", "", 0
}

func (a *app) delete() {
	l := a.cl()
	if i, ok := l.sel(); ok {
		l.tasks = append(l.tasks[:i], l.tasks[i+1:]...)
		a.save(a.v)
	}
}
