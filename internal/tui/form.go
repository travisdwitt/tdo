package tui

import (
	"errors"
	"strings"

	"tdo/internal/task"
)

const (
	fPri = iota
	fCreated
	fDue
	fDone
	fRec
	fCtx
	fProj
	fTitle
	fCount
)

type form struct {
	idx   int
	vals  [fCount]string
	orig  [fCount]string
	text  string
	body  *editor
	input *editor
	field int
}

type spec struct {
	label string
	color func(v string, done bool) string
	note  func(v string, done bool) string
	ok    func(v string) bool
	rule  string
}

func fixed(c string) func(string, bool) string {
	return func(string, bool) string { return c }
}

func since(v string, _ bool) string { return age(v) }

func optional(ok func(string) bool) func(string) bool {
	return func(v string) bool { return v == "" || ok(v) }
}

var specs = [fTitle]spec{
	fPri: {
		label: "Priority ",
		ok: optional(func(v string) bool {
			v = strings.ToUpper(v)
			return len(v) == 1 && v[0] >= 'A' && v[0] <= 'Z'
		}),
		rule: "priority must be A-Z or empty",
	},
	fCreated: {label: "Created ", color: fixed(fgText), note: since, ok: task.IsDate, rule: "created must be YYYY-MM-DD"},
	fDue: {
		label: "Due ",
		color: func(v string, done bool) string {
			if done {
				return fgText
			}
			return dueColor(v)
		},
		note: func(v string, done bool) string {
			if done {
				return ""
			}
			return relative(v)
		},
		ok:   optional(task.IsDate),
		rule: "due must be YYYY-MM-DD or empty",
	},
	fDone: {label: "Finished ", color: fixed(fgText), note: since, ok: optional(task.IsDate), rule: "finished must be YYYY-MM-DD or empty"},
	fRec:  {label: "Recurring ", color: fixed(fgText), ok: optional(task.IsRec), rule: "recurring must be 1-999 then d, w, m or y, or empty"},
	fCtx:  {label: "@ ", color: fixed(cCtx)},
	fProj: {label: "+ ", color: fixed(cProj)},
}

func values(t task.Task) [fCount]string {
	pri := ""
	if t.Pri != 0 {
		pri = string(t.Pri)
	}
	return [fCount]string{pri, t.Created, t.Due, t.Completed, t.Rec, strings.Join(t.Contexts, ", "), strings.Join(t.Projects, ", "), t.Title}
}

func noteText(t task.Task) string {
	out := make([]string, len(t.Notes))
	for i, n := range t.Notes {
		out[i] = strings.ReplaceAll(strings.TrimPrefix(strings.TrimPrefix(n, ">"), " "), "\t", "    ")
	}
	return strings.Join(out, "\n")
}

func notes(text string) []string {
	if text == "" {
		return nil
	}
	out := strings.Split(text, "\n")
	for i, s := range out {
		if strings.HasPrefix(s, " ") {
			s = " " + s
		}
		out[i] = ">" + s
	}
	return out
}

func (a *app) edit(i int) {
	t := a.current().tasks[i]
	v, text := values(t), noteText(t)
	a.form = &form{idx: i, vals: v, orig: v, text: text, body: newEditor(text), field: -1}
	a.mode, a.top, a.msg = modeEdit, 0, ""
}

func (f *form) dirty() bool { return f.vals != f.orig || f.body.text() != f.text }

func (f *form) build(t task.Task) (task.Task, error) {
	var v [fCount]string
	for i, s := range f.vals {
		v[i] = strings.TrimSpace(s)
	}
	for i, s := range specs {
		if s.ok != nil && !s.ok(v[i]) {
			return t, errors.New(s.rule)
		}
	}
	t.Pri = 0
	if v[fPri] != "" {
		t.Pri = strings.ToUpper(v[fPri])[0]
	}
	t.Created, t.Due, t.Completed, t.Rec = v[fCreated], v[fDue], v[fDone], v[fRec]
	t.Contexts, t.Projects = nil, nil
	t.Tag("@", v[fCtx])
	t.Tag("+", v[fProj])
	t.Title = v[fTitle]
	if !t.Valid() {
		return t, errors.New("title is empty or starts with > @ +")
	}
	if text := f.body.text(); text != f.text {
		t.Notes = notes(text)
	}
	return t, nil
}

func (a *app) closeEdit() {
	l := a.current()
	a.mode, a.top = modeView, 0
	if i, ok := l.sel(); !ok || i != a.form.idx {
		a.mode, a.query = modeList, ""
	}
	a.form = nil
}

func (a *app) saveForm() {
	f, l := a.form, a.current()
	t, err := f.build(l.tasks[f.idx])
	if err != nil {
		a.warn(err.Error())
		return
	}
	old := l.tasks[f.idx].String()
	if err := a.sync(); err != nil {
		a.warn(err.Error())
		return
	}
	i := l.find(old)
	if i < 0 {
		i = len(l.tasks)
		l.tasks = append(l.tasks, t)
	}
	l.tasks[i] = t
	l.focus(i)
	a.save(a.src())
	a.form, a.mode, a.query = nil, modeList, ""
}

func (a *app) formKey(k string) {
	f := a.form
	a.msg = ""
	if k == "\x03" {
		k = "esc"
	}
	n := a.count
	a.count = 0
	d, num := digit(k)
	cmd := f.body.mode == normal && f.body.op == "" && !f.body.g
	switch {
	case a.typing:
		a.findKey(k)
	case f.input != nil:
		switch k {
		case "esc", "\r", "\n":
			f.vals[f.field], f.input = f.input.text(), nil
		case "\t", "up", "down":
		default:
			f.input.key(k)
		}
	case cmd && (k == "r" || k == "p" && f.field == fPri):
		a.cycle(k, n+f.body.count)
		f.body.reset()
	case cmd && num && f.field >= 0:
		a.count = min(9999, n*10+d)
	case f.body.mode == normal && f.body.idle() && a.formCommand(k):
	case f.field < 0:
		f.body.key(k)
	case k == "\r" || k == "\n":
		f.input = newInput(f.vals[f.field])
	}
}

func (a *app) cycle(k string, n int) {
	f := a.form
	if a.current().tasks[f.idx].Done {
		return
	}
	t := task.Task{Created: f.vals[fCreated], Due: f.vals[fDue], Rec: f.vals[fRec]}
	if v := f.vals[fPri]; v != "" {
		t.Pri = strings.ToUpper(v)[0]
	}
	if k == "p" {
		t.CyclePri()
	} else {
		t.CycleRec(n)
	}
	v := values(t)
	f.vals[fPri], f.vals[fRec], f.vals[fDue] = v[fPri], v[fRec], v[fDue]
}

func (a *app) formCommand(k string) bool {
	f := a.form
	switch k {
	case "\t", "btab":
		step := 1
		if k == "btab" {
			step = fCount
		}
		f.field = (f.field+1+step)%(fCount+1) - 1
		if f.field < 0 {
			f.body.at, f.body.want = pos{}, 0
		}
	case "/":
		a.find()
	case "n", "N":
		if a.query == "" {
			return false
		}
		a.jump(k == "N", false)
	case "esc":
		switch {
		case a.query != "":
			a.query = ""
		case f.dirty():
			a.confirm("Save Changes?", a.saveForm)
			a.ask.no = a.closeEdit
		default:
			a.closeEdit()
		}
	default:
		return false
	}
	return true
}
