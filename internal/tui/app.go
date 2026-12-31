package tui

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"tdo/internal/task"
)

type mode int

const (
	modeList mode = iota
	modeView
	modeEdit
	modeAdd
	modeFilter
	modeDue
	modeYear
)

type app struct {
	lists [2]*list
	tab   int
	alt   view
	pick  bool
	count int
	mode  mode
	line  *editor
	top   int
	msg   string
	w, h  int
	out   *bufio.Writer

	form   *form
	query  string
	typing bool
	seek   bool
	at     pos

	ask  *popup
	add  *adder
	solo bool
	done bool
	err  error
}

func newApp() *app {
	return &app{out: bufio.NewWriter(os.Stdout), alt: view{day: task.Today()}, lists: [2]*list{{order: task.ByPriority}, {order: task.ByFinished}}}
}

func (a *app) open(dir string) error {
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return fmt.Errorf("%s is not a folder", dir)
	}
	for i, name := range []string{"tdo.txt", "fin.txt"} {
		a.lists[i].path = filepath.Join(dir, name)
	}
	return a.sync()
}

func (a *app) sync() error {
	for _, l := range a.lists {
		if l.path == "" {
			continue
		}
		b, err := os.ReadFile(l.path)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if string(b) == l.seen {
			continue
		}
		ts, err := task.Load(l.path)
		if err != nil {
			return err
		}
		old := l.current()
		l.tasks, l.seen = ts, string(b)
		if i := l.find(old); i >= 0 {
			l.focus(i)
		}
	}
	return nil
}

func (a *app) fresh(k string) bool {
	if a.mode == modeEdit {
		return true
	}
	old := a.current().current()
	if err := a.sync(); err != nil {
		a.warn(err.Error())
		a.done = k == "\x03"
		return false
	}
	if old != "" && a.mode != modeAdd && a.mode != modeFilter && a.current().current() != old {
		a.ask, a.line, a.mode, a.query, a.typing = nil, nil, modeList, "", false
		a.warn("changed elsewhere, try again")
		return false
	}
	return true
}

func (a *app) src() int { return a.tab % calTab }

func (a *app) current() *list { return a.lists[a.src()] }

func (a *app) warn(text string) { a.msg = cWarn + text + rst }

func (a *app) save(i int) error {
	l := a.lists[i]
	err := task.Save(l.path, l.tasks)
	if err != nil {
		a.warn("save failed: " + err.Error())
	} else {
		l.seen = task.Encode(l.tasks)
	}
	return err
}

func (a *app) move(n int) {
	l := a.current()
	l.cur = max(0, min(l.cur+n, len(l.rows())-1))
}

func (a *app) step(n int) {
	l := a.current()
	was := l.cur
	a.move(n)
	if l.cur != was {
		a.top, a.at = 0, pos{-2, 0}
	}
}

func (a *app) moveTask(from int) {
	l := a.lists[from]
	i, ok := l.sel()
	if !ok {
		return
	}
	t := l.tasks[i]
	l.tasks = slices.Delete(l.tasks, i, i+1)
	if from == 0 {
		if n, ok := t.Next(); ok {
			l.tasks = append(l.tasks, n)
		}
		t.Done, t.Pri, t.Completed = true, 0, task.Today()
		a.msg = cDate + "finished  " + rst + fgDim + truncVis(t.Title, a.w-20) + rst
	} else {
		t.Done, t.Completed = false, ""
		a.msg = cURL + "< restored to todo" + rst
	}
	a.lists[1-from].tasks = append(a.lists[1-from].tasks, t)
	a.save(0)
	a.save(1)
}

func (a *app) commit() {
	l, text := a.current(), a.line.text()
	switch a.mode {
	case modeFilter:
		l.filt, l.cur, l.off = text, 0, 0
	case modeDue:
		t := l.selected()
		if t == nil {
			break
		}
		if s := strings.TrimSpace(text); s == "" || task.IsDate(s) {
			t.Due = s
			a.save(a.src())
		} else {
			a.warn("due date must be YYYY-MM-DD")
		}
	case modeYear:
		a.setYear(text)
	}
	a.mode, a.line = modeList, nil
}

func (a *app) delete() {
	l := a.current()
	if i, ok := l.sel(); ok {
		l.tasks = slices.Delete(l.tasks, i, i+1)
		a.save(a.src())
	}
}
