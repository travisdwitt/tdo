package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Task struct {
	Done      bool
	Pri       byte
	Completed string
	Created   string
	Text      string
}

func isDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func ParseTask(line string) Task {
	var t Task
	s := strings.TrimRight(line, "\r")
	field := func() string {
		if i := strings.IndexByte(s, ' '); i >= 0 {
			return s[:i]
		}
		return s
	}
	adv := func(w string) { s = strings.TrimPrefix(s[len(w):], " ") }

	if f := field(); f == "x" {
		t.Done = true
		adv(f)
	}
	if f := field(); len(f) == 3 && f[0] == '(' && f[2] == ')' && f[1] >= 'A' && f[1] <= 'Z' {
		t.Pri = f[1]
		adv(f)
	}
	if f := field(); t.Done && isDate(f) {
		t.Completed = f
		adv(f)
	}
	if f := field(); isDate(f) {
		t.Created = f
		adv(f)
	}
	t.Text = s
	return t
}

func (t Task) String() string {
	var b strings.Builder
	if t.Done {
		b.WriteString("x ")
	}
	if t.Pri != 0 {
		b.WriteString("(" + string(t.Pri) + ") ")
	}
	if t.Completed != "" {
		b.WriteString(t.Completed + " ")
	}
	if t.Created != "" {
		b.WriteString(t.Created + " ")
	}
	b.WriteString(t.Text)
	return b.String()
}

func LoadTasks(path string) ([]Task, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Task
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 64*1024), 1024*1024)
	for s.Scan() {
		if strings.TrimSpace(s.Text()) != "" {
			out = append(out, ParseTask(s.Text()))
		}
	}
	return out, s.Err()
}

func SaveTasks(path string, tasks []Task) error {
	var b strings.Builder
	for _, t := range tasks {
		b.WriteString(t.String() + "\n")
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tdo-*")
	if err != nil {
		return err
	}
	if _, err := tmp.WriteString(b.String()); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func today() string { return time.Now().Format("2006-01-02") }

var recNext = map[string]string{"": "1d", "1d": "1w", "1w": "1m", "1m": "1y", "1y": ""}

var recStep = map[string][3]int{"1d": {0, 0, 1}, "1w": {0, 0, 7}, "1m": {0, 1, 0}, "1y": {1, 0, 0}}

func (t Task) tag(k string) string {
	for _, w := range strings.Fields(t.Text) {
		if v, ok := strings.CutPrefix(w, k+":"); ok {
			return v
		}
	}
	return ""
}

func (t Task) setTag(k, v string) Task {
	var f []string
	for _, w := range strings.Fields(t.Text) {
		if !strings.HasPrefix(w, k+":") {
			f = append(f, w)
		}
	}
	if v != "" {
		f = append(f, k+":"+v)
	}
	t.Text = strings.Join(f, " ")
	return t
}

func shift(date string, s [3]int) string {
	d, err := time.Parse("2006-01-02", date)
	if err != nil {
		d = time.Now()
	}
	return d.AddDate(s[0], s[1], s[2]).Format("2006-01-02")
}

func (t Task) next() (Task, bool) {
	s, ok := recStep[t.tag("rec")]
	if !ok {
		return t, false
	}
	due := shift(t.tag("due"), s)
	t.Created = today()
	return t.setTag("due", due), true
}

func nextPri(p byte) byte {
	if p == 0 {
		return 'A'
	}
	if p >= 'D' {
		return 0
	}
	return p + 1
}

func lessTodo(a, b Task) bool {
	pa, pb := a.Pri, b.Pri
	if pa == 0 {
		pa = 'Z' + 1
	}
	if pb == 0 {
		pb = 'Z' + 1
	}
	if pa != pb {
		return pa < pb
	}
	return a.Created < b.Created
}

func lessDone(a, b Task) bool { return a.Completed > b.Completed }
