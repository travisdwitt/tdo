package tui

import "strings"

func (a *app) key(k string) bool {
	if !a.fresh(k) {
		return !a.done
	}
	if a.tab != calTab || a.mode != modeList || a.ask != nil {
		k = strings.TrimPrefix(k, "S-")
	}
	switch {
	case a.ask != nil:
		a.askKey(k)
	case k == "?" && !a.writing():
		a.help()
	case a.mode == modeView:
		a.viewKey(k)
	case a.mode == modeEdit:
		a.formKey(k)
	case a.mode == modeList:
		a.listKey(k)
	case a.mode == modeAdd:
		a.addKey(k)
	default:
		a.lineKey(k)
	}
	a.pick = a.pick && len(a.current().rows()) > 0
	return !a.done
}

func digit(k string) (int, bool) {
	if len(k) != 1 || k[0] < '0' || k[0] > '9' {
		return 0, false
	}
	return int(k[0] - '0'), true
}

func (a *app) quit() {
	a.confirm("Quit tdo?", func() { a.done = true })
}

func (a *app) listKey(k string) {
	l := a.current()
	a.msg = ""
	n := a.count
	a.count = 0
	if a.tab == calTab && a.calKey(k) {
		return
	}
	if d, ok := digit(k); ok && a.tab == 0 {
		a.count = n*10 + d
		return
	}
	switch k {
	case "q", "\x03":
		a.quit()
	case "j", "down", "\x0e":
		a.move(1)
	case "k", "up", "\x10":
		a.move(-1)
	case "g":
		l.cur = 0
	case "G":
		a.move(len(l.rows()))
	case "\x04", "pgdn":
		a.move(a.h / 2)
	case "\x15", "pgup":
		a.move(-a.h / 2)
	case "\t":
		a.turn(1)
	case "btab":
		a.turn(-1)
	case "/":
		a.mode, a.line = modeFilter, newInput(l.filt)
	case "esc":
		l.filt, l.cur, l.off = "", 0, 0
	case "\r", "\n":
		if l.selected() != nil {
			a.mode, a.top = modeView, 0
		}
	case "a":
		a.startAdd()
	case "!":
		a.about()
	case "e":
		if i, ok := l.sel(); ok {
			a.edit(i)
		}
	case "f", " ":
		if a.tab != 1 {
			a.moveTask(0)
		}
	case "u":
		if a.tab == 1 {
			a.moveTask(1)
		}
	case "D":
		if l.selected() != nil {
			a.confirm("Delete Task?", a.delete)
		}
	case "r":
		if t := l.selected(); t != nil && a.tab == 0 {
			t.CycleRec(n)
			a.save(0)
		}
	case "d":
		if t := l.selected(); t != nil && a.tab == 0 {
			a.mode, a.line = modeDue, newInput(t.Due)
		}
	case "p":
		if i, ok := l.sel(); ok && a.tab == 0 {
			l.tasks[i].CyclePri()
			l.focus(i)
			a.save(0)
		}
	}
}

func (a *app) viewKey(k string) {
	a.msg = ""
	if a.typing {
		a.findKey(k)
		return
	}
	switch k {
	case "\x03":
		a.quit()
	case "esc":
		if a.query != "" {
			a.query = ""
		} else {
			a.mode = modeList
		}
	case "q", "\r", "\n":
		a.mode, a.query = modeList, ""
	case "e":
		if i, ok := a.current().sel(); ok {
			a.edit(i)
		}
	case "/":
		a.find()
	case "n", "N":
		if a.query != "" {
			a.jump(k == "N", false)
		}
	case "j", "down", "\x0e":
		a.step(1)
	case "k", "up", "\x10":
		a.step(-1)
	case "\x04", "pgdn":
		a.top += a.h / 2
	case "\x15", "pgup":
		a.top -= a.h / 2
	}
}

func (a *app) lineKey(k string) {
	switch k {
	case "\r", "\n":
		a.commit()
		return
	case "esc":
		a.mode, a.line = modeList, nil
		return
	case "\x15":
		a.line = newInput("")
	case "\t":
	default:
		a.line.key(k)
	}
	if a.mode == modeFilter {
		l := a.current()
		l.filt, l.cur, l.off = a.line.text(), 0, 0
	}
}
