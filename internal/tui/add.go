package tui

import (
	"cmp"
	"errors"
	"strings"

	"tdo/internal/task"
)

const (
	aTitle = iota
	aPri
	aDue
	aCtx
	aProj
	aNote
	aCount
)

var addLabels = [aCount]string{"Title", "Priority", "Due", "@", "+", "Notes"}

type adder struct {
	in    [aCount]*editor
	field int
}

func (d *adder) val(i int) string { return strings.TrimSpace(d.in[i].text()) }

func (d *adder) build() (task.Task, error) {
	t := task.Parse(d.val(aTitle))
	for _, f := range [][2]int{{aPri, fPri}, {aDue, fDue}} {
		if !specs[f[1]].ok(d.val(f[0])) {
			return t, errors.New(specs[f[1]].rule)
		}
	}
	if v := d.val(aPri); v != "" {
		t.Pri = strings.ToUpper(v)[0]
	}
	t.Due = cmp.Or(d.val(aDue), t.Due)
	t.Tag("@", d.val(aCtx))
	t.Tag("+", d.val(aProj))
	t.Notes = notes(d.val(aNote))
	return t, nil
}

func (a *app) insert(t task.Task) error {
	if !t.Valid() {
		return errors.New("title is empty or starts with > @ +")
	}
	t.Created = cmp.Or(t.Created, task.Today())
	l := a.lists[0]
	l.tasks = append(l.tasks, t)
	if err := a.save(0); err != nil {
		l.tasks = l.tasks[:len(l.tasks)-1]
		return err
	}
	l.focus(len(l.tasks) - 1)
	return nil
}

func Add(dir, text string) error {
	a := newApp()
	if err := a.open(dir); err != nil {
		return err
	}
	return a.insert(task.Parse(text))
}

func (a *app) startAdd() {
	d := &adder{}
	for i := range d.in {
		d.in[i] = newInput("")
	}
	if a.tab != calTab {
		a.tab = 0
	}
	d.in[aDue] = newInput(a.current().day)
	a.add, a.mode, a.msg = d, modeAdd, ""
}

func (a *app) endAdd() {
	a.add, a.mode, a.msg = nil, modeList, ""
	a.done = a.solo
}

func (a *app) addKey(k string) {
	d := a.add
	a.msg = ""
	switch k {
	case "esc", "\x03":
		a.endAdd()
	case "\r", "\n":
		t, err := d.build()
		if err == nil {
			err = a.insert(t)
		}
		if err != nil {
			a.warn(err.Error())
			return
		}
		a.endAdd()
	case "\t", "down":
		d.field = (d.field + 1) % aCount
	case "btab", "up":
		d.field = (d.field + aCount - 1) % aCount
	case "\x15":
		d.in[d.field] = newInput("")
	default:
		d.in[d.field].key(k)
	}
}

func (a *app) drawAdd(height, cardW int) {
	d := a.add
	inner := max(22, min(64, cardW-6))
	room := inner - 14
	body := []string{" " + bold + fgText + "New task" + rst, ""}
	for i, label := range addLabels {
		mark, val := "  ", fgText+truncVis(d.val(i), room)+rst
		if i == d.field {
			mark, val = cYellow+"▌ "+rst, window(d.in[i], room)
		}
		body = append(body, " "+mark+fgDim+pad(label, 10)+rst+val)
	}
	hint := fgDim + "enter: save  tab: next  esc: cancel" + rst
	body = append(body, "", " "+truncVis(cmp.Or(a.msg, hint), inner-2))
	a.box(body, inner, height, cardW)
}
