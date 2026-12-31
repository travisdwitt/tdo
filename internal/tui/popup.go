package tui

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"tdo/internal/config"
	"tdo/internal/task"
)

const askTitle = "No tdo.txt file found, do you want to create one now?"

type popup struct {
	title string
	text  []string
	art   []string
	input *editor
	note  string
	enter bool
	abort bool
	yes   func()
	no    func()
	back  func()
}

func (a *app) confirm(title string, yes func()) {
	a.ask = &popup{title: title, yes: yes, no: func() {}, back: func() {}}
}

func (a *app) askKey(k string) {
	p := a.ask
	a.msg, a.ask = "", nil
	switch {
	case k == "\x03" && p.abort:
		a.done = true
	case p.yes == nil:
	case k == "esc" || k == "\x03":
		p.back()
	case k == "\r" || k == "\n":
		if p.enter || p.input != nil {
			p.yes()
		} else {
			a.ask = p
		}
	case p.input != nil:
		a.ask = p
		switch k {
		case "\x15":
			p.input = newInput("")
		case "\t", "up", "down":
		default:
			p.input.key(k)
		}
	case k == "y" || k == "Y":
		p.yes()
	case k == "n" || k == "N":
		p.no()
	default:
		a.ask = p
	}
}

func (a *app) about() {
	const fish = "\x1b[38;5;231m>" + cOrange + "<>"
	a.ask = &popup{art: []string{
		"",
		"     " + cURL + " __      __",
		"     " + cURL + "|  |_.--|  .-----.    " + fish,
		"     " + cURL + "|   _|  _  |  _  |  " + fish,
		"     " + cURL + "|____|_____|_____|     " + fish,
		fgFaint + "  " + strings.Repeat(bH, 32) + "  ",
		"          tdo task manager",
		"",
		"            MIT License",
		"  Copyright (c) 2026-27 Travis Witt",
		"",
	}}
}

func (a *app) askCreate() {
	a.ask = &popup{title: askTitle, enter: true, abort: true, yes: a.create, no: a.askFolder, back: a.askFolder}
}

func (a *app) create() {
	dir, err := config.Create()
	if err != nil {
		a.fail(err)
		return
	}
	a.fail(a.open(dir))
	a.ask = &popup{text: []string{"Created tdo.txt, fin.txt, and .tdorc in ~/.tdo/.", "Thanks for using tdo!"}}
}

func (a *app) askFolder() {
	home := os.Getenv("HOME")
	p := &popup{title: "Todo folder?", input: newInput(""), note: "enter for " + home, abort: true, back: a.askCreate}
	p.yes = func() {
		d := strings.TrimSpace(p.input.text())
		if d == "" {
			d = home
		}
		retry := func(err error) { p.note, a.ask = cWarn+err.Error()+fgText, p }
		dir, err := config.Dir(d)
		if err != nil {
			retry(err)
			return
		}
		var old [][2]string
		for _, n := range [][2]string{{"todo.txt", "tdo.txt"}, {"done.txt", "fin.txt"}} {
			src := filepath.Join(dir, n[0])
			if _, err := os.Stat(src); !os.IsNotExist(err) {
				old = append(old, [2]string{src, filepath.Join(dir, n[1])})
			}
		}
		if len(old) == 0 {
			a.use(dir)
			return
		}
		a.askConvert(dir, old, retry)
	}
	a.ask = p
}

func (a *app) askConvert(dir string, old [][2]string, retry func(error)) {
	a.ask = &popup{
		title: "Convert to tdo format?",
		text: []string{
			"tdo's format is inspired by todo.txt,",
			"but standard todo.txt files must be",
			"converted. Originals are copied to",
			task.BackupDir + "/ first.",
		},
		abort: true,
		no:    a.askFolder,
		back:  a.askFolder,
		yes: func() {
			for _, p := range old {
				if err := task.Convert(p[0], p[1]); err != nil {
					retry(err)
					return
				}
			}
			a.use(dir)
		},
	}
}

func (a *app) use(dir string) {
	if err := config.Use(dir); err != nil {
		a.fail(err)
		return
	}
	a.fail(a.open(dir))
}

func (a *app) fail(err error) {
	if err != nil {
		a.err, a.done = err, true
	}
}

func (p *popup) body(inner int) []string {
	center := func(s string) string { return strings.Repeat(" ", max(0, (inner-vis(s))/2)) + s }
	if p.input != nil {
		return []string{"", center(p.title), "  > " + window(p.input, inner-6), center(truncVis(p.note, inner-2)), ""}
	}
	if p.yes == nil {
		return []string{"", center(p.text[0]), center(p.text[1]), ""}
	}
	answers := strings.Repeat(" ", (inner-5)/2-1) + cDate + "Y" + fgText + " / " + cWarn + "N" + fgText
	rows := []string{""}
	for _, s := range p.text {
		rows = append(rows, center(s))
	}
	if p.text != nil {
		rows = append(rows, "")
	}
	return append(rows, center(p.title), answers, "")
}

func (a *app) drawPopup(height, cardW int) {
	p, iw := a.ask, cardW-2
	if p.art != nil {
		inner := 0
		for _, s := range p.art {
			inner = max(inner, vis(s))
		}
		a.box(p.art, inner, height, cardW)
		return
	}
	inner := max(22, len(p.title)+8)
	for _, s := range p.text {
		inner = max(inner, len(s)+4)
	}
	if p.input != nil {
		inner = max(22, min(46, iw-4))
	}
	if p.yes == nil {
		inner = len(askTitle) + 8
	}
	a.box(p.body(inner), inner, height, cardW)
}

func (a *app) box(body []string, inner, height, cardW int) {
	iw := cardW - 2
	top := strings.Repeat(bH, inner)
	if p := a.ask; p != nil && p.art != nil && p.title != "" {
		top = bH + " " + bold + cOrange + p.title + rst + fgFaint + " " + strings.Repeat(bH, inner-len(p.title)-3)
	}
	rows := []string{fgFaint + bTL + top + bTR}
	for _, s := range body {
		rows = append(rows, fgFaint+bV+fgText+pad(s, inner)+fgFaint+bV)
	}
	rows = append(rows, fgFaint+bBL+strings.Repeat(bH, inner)+bBR)
	row := marginY + 2 + max(0, (height-len(rows))/2)
	col := (a.w-cardW)/2 + 2 + max(0, (iw-inner-2)/2)
	put := func(y, x int, s string) {
		a.out.WriteString("\x1b[" + strconv.Itoa(y) + ";" + strconv.Itoa(x) + "H" + s + rst)
	}
	for i, s := range rows {
		if i > 0 {
			s += "░░"
		}
		put(row+i, col, s)
	}
	put(row+len(rows), col+2, fgFaint+strings.Repeat("░", inner+2))
}
