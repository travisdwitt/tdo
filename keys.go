package main

import (
	"bufio"
	"os"
	"unicode/utf8"
)

func readKeys(tty *os.File, ch chan<- string) {
	r := bufio.NewReader(tty)
	for {
		c, _, err := r.ReadRune()
		if err != nil {
			close(ch)
			return
		}
		if c != 0x1b {
			ch <- string(c)
			continue
		}
		if r.Buffered() == 0 {
			ch <- "esc"
			continue
		}
		intro, _ := r.ReadByte()
		if intro != '[' && intro != 'O' {
			ch <- "esc"
			continue
		}
		var par []byte
		b, _ := r.ReadByte()
		for b >= '0' && b <= ';' {
			par = append(par, b)
			b, _ = r.ReadByte()
		}
		switch {
		case b == 'A':
			ch <- "up"
		case b == 'B':
			ch <- "down"
		case b == 'C':
			ch <- "right"
		case b == 'D':
			ch <- "left"
		case b == 'H':
			ch <- "home"
		case b == 'F':
			ch <- "end"
		case b == '~' && string(par) == "5":
			ch <- "pgup"
		case b == '~' && string(par) == "6":
			ch <- "pgdn"
		}
	}
}

func (a *app) key(k string) bool {
	l := a.cl()

	if a.mode == "confirm" {
		if k == "y" {
			a.delete()
		}
		a.mode = ""
		return true
	}
	if a.mode != "" {
		a.editKey(k)
		return true
	}

	a.msg = ""
	switch k {
	case "q", "\x03":
		return false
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
		a.v = 1 - a.v
	case "/":
		a.mode, a.input, a.ipos = "filter", l.filt, len(l.filt)
	case "esc":
		l.filt, l.cur, l.off = "", 0, 0
	case "a":
		a.mode, a.input, a.ipos = "add", "", 0
	case "e":
		if i, ok := l.sel(); ok {
			a.mode, a.input = "edit", l.tasks[i].String()
			a.ipos = len(a.input)
		}
	case "x", " ":
		if a.v == 0 {
			a.moveTask(0)
		}
	case "u":
		if a.v == 1 {
			a.moveTask(1)
		}
	case "D":
		if _, ok := l.sel(); ok {
			a.mode = "confirm"
		}
	case "r":
		if a.v == 0 {
			a.cycleRec()
		}
	case "d":
		if i, ok := l.sel(); ok && a.v == 0 {
			a.mode, a.input = "due", l.tasks[i].tag("due")
			a.ipos = len(a.input)
		}
	case "p":
		if a.v == 0 {
			if i, ok := l.sel(); ok {
				l.tasks[i].Pri = nextPri(l.tasks[i].Pri)
				l.focus(i)
				a.save(0)
			}
		}
	}
	return true
}

func (a *app) editKey(k string) {
	switch k {
	case "\r", "\n":
		a.commit()
		return
	case "esc":
		a.mode, a.input, a.ipos = "", "", 0
		return
	case "\x7f", "\b":
		if a.ipos > 0 {
			a.input = a.input[:a.ipos-1] + a.input[a.ipos:]
			a.ipos--
		}
	case "left":
		if a.ipos > 0 {
			a.ipos--
		}
	case "right":
		if a.ipos < len(a.input) {
			a.ipos++
		}
	case "home":
		a.ipos = 0
	case "end":
		a.ipos = len(a.input)
	case "\x15":
		a.input, a.ipos = "", 0
	default:
		if r, n := utf8.DecodeRuneInString(k); n == len(k) && r >= ' ' {
			a.input = a.input[:a.ipos] + k + a.input[a.ipos:]
			a.ipos += len(k)
		}
	}
	if a.mode == "filter" {
		l := a.cl()
		l.filt, l.cur, l.off = a.input, 0, 0
	}
}
