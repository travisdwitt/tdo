package task

import (
	"cmp"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Task struct {
	Done      bool
	Pri       byte
	Created   string
	Due       string
	Completed string
	Rec       string
	Contexts  []string
	Projects  []string
	Title     string
	Notes     []string
}

const maxRec = 999

var recRe = regexp.MustCompile(`^[1-9]\d{0,2}[dwmy]$`)

var recStep = map[byte][3]int{'d': {0, 0, 1}, 'w': {0, 0, 7}, 'm': {0, 1, 0}, 'y': {1, 0, 0}}

func IsDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func Today() string { return time.Now().Format("2006-01-02") }

func IsRec(s string) bool { return recRe.MatchString(s) }

func step(rec string) ([3]int, bool) {
	if !IsRec(rec) {
		return [3]int{}, false
	}
	n, _ := strconv.Atoi(rec[:len(rec)-1])
	u := recStep[rec[len(rec)-1]]
	return [3]int{u[0] * n, u[1] * n, u[2] * n}, true
}

func shift(date string, s [3]int) string {
	d, err := time.Parse("2006-01-02", date)
	if err != nil {
		d = time.Now()
	}
	return d.AddDate(s[0], s[1], s[2]).Format("2006-01-02")
}

func (t Task) Next() (Task, bool) {
	s, ok := step(t.Rec)
	if !ok {
		return t, false
	}
	t.Created, t.Due = Today(), shift(t.Due, s)
	return t, true
}

func (t *Task) CycleRec(n int) {
	switch {
	case n > 0:
		t.Rec = strconv.Itoa(min(n, maxRec)) + "d"
	case !IsRec(t.Rec):
		t.Rec = "1d"
	default:
		num, unit := t.Rec[:len(t.Rec)-1], t.Rec[len(t.Rec)-1]
		if i := strings.IndexByte("dwm", unit); i >= 0 {
			t.Rec = num + "wmy"[i:i+1]
		} else {
			t.Rec = ""
		}
	}
	if s, ok := step(t.Rec); ok {
		t.Due = shift(t.Created, s)
	}
}

func (t *Task) CyclePri() {
	switch {
	case t.Pri == 0:
		t.Pri = 'A'
	case t.Pri >= 'D':
		t.Pri = 0
	default:
		t.Pri++
	}
}

func rank(p byte) byte {
	if p == 0 {
		return 'Z' + 1
	}
	return p
}

func ByPriority(a, b Task) int {
	return cmp.Or(cmp.Compare(rank(a.Pri), rank(b.Pri)), strings.Compare(a.Created, b.Created))
}

func ByFinished(a, b Task) int { return strings.Compare(b.Completed, a.Completed) }

func (t *Task) field(w string) bool {
	if len(w) == 3 && w[0] == '(' && w[2] == ')' && w[1] >= 'A' && w[1] <= 'Z' {
		t.Pri = w[1]
		return true
	}
	k, v, _ := strings.Cut(w, ":")
	switch {
	case k == "c" && IsDate(v):
		t.Created = v
	case k == "d" && IsDate(v):
		t.Due = v
	case k == "f" && IsDate(v):
		t.Completed = v
	case k == "r" && IsRec(v):
		t.Rec = v
	default:
		return false
	}
	return true
}

func (t *Task) Tag(mark, s string) {
	for _, v := range strings.Split(s, ",") {
		if v = strings.TrimLeft(strings.TrimSpace(v), mark); v == "" {
			continue
		}
		if mark == "@" {
			t.Contexts = append(t.Contexts, v)
		} else {
			t.Projects = append(t.Projects, v)
		}
	}
}

func (t Task) header() string {
	var f []string
	if t.Done {
		f = append(f, "x")
	}
	if t.Pri != 0 {
		f = append(f, "("+string(t.Pri)+")")
	}
	for _, p := range [][2]string{{"c", t.Created}, {"d", t.Due}, {"f", t.Completed}, {"r", t.Rec}} {
		if p[1] != "" {
			f = append(f, p[0]+":"+p[1])
		}
	}
	return strings.Join(f, " ")
}

func Marked(mark string, v []string) []string {
	out := make([]string, len(v))
	for i, s := range v {
		out[i] = mark + s
	}
	return out
}

func (t Task) Line() string {
	f := []string{t.header()}
	f = append(f, Marked("@", t.Contexts)...)
	f = append(f, Marked("+", t.Projects)...)
	return strings.TrimSpace(strings.Join(append(f, t.Title), " "))
}

func (t Task) Valid() bool {
	return t.Title != "" && t.Title != "---" && !strings.ContainsRune(">@+", rune(t.Title[0]))
}
