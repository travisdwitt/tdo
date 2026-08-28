package main

import (
	"sort"
	"strings"
)

type list struct {
	path  string
	less  func(a, b Task) bool
	tasks []Task
	cur   int
	off   int
	filt  string
}

func (l *list) rows() []int {
	q := strings.ToLower(l.filt)
	var out []int
	for i, t := range l.tasks {
		if q == "" || strings.Contains(strings.ToLower(t.String()), q) {
			out = append(out, i)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return l.less(l.tasks[out[i]], l.tasks[out[j]]) })
	return out
}

func (l *list) focus(task int) {
	for r, i := range l.rows() {
		if i == task {
			l.cur = r
			return
		}
	}
}

func (l *list) sel() (int, bool) {
	r := l.rows()
	if len(r) == 0 {
		return 0, false
	}
	if l.cur >= len(r) {
		l.cur = len(r) - 1
	}
	if l.cur < 0 {
		l.cur = 0
	}
	return r[l.cur], true
}
