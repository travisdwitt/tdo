package tui

import (
	"strconv"
	"strings"
	"time"
	"unicode"

	"tdo/internal/task"
)

const (
	rst     = "\x1b[0m"
	bold    = "\x1b[1m"
	fgDim   = "\x1b[38;5;245m"
	fgFaint = "\x1b[38;5;240m"
	fgText  = "\x1b[38;5;252m"
	selBG   = "\x1b[48;5;236m"
	cProj   = "\x1b[38;5;180m"
	cCtx    = "\x1b[38;5;110m"
	cDate   = "\x1b[38;5;108m"
	cURL    = "\x1b[38;5;75m"
	cWarn   = "\x1b[38;5;203m"
	cOrange = "\x1b[38;5;208m"
	cYellow = "\x1b[38;5;179m"
)

func escapes() func(rune) bool {
	esc := false
	return func(r rune) bool {
		switch {
		case r == 0x1b:
			esc = true
		case esc:
			esc = !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z')
		default:
			return false
		}
		return true
	}
}

func vis(s string) int {
	n, skip := 0, escapes()
	for _, r := range s {
		if !skip(r) {
			n++
		}
	}
	return n
}

func pad(s string, w int) string {
	if n := w - vis(s); n > 0 {
		return s + strings.Repeat(" ", n)
	}
	return s
}

func shade(s, bg string) string {
	return bg + strings.ReplaceAll(s, rst, rst+bg) + rst
}

func truncVis(s string, w int) string {
	if vis(s) <= w || w < 2 {
		return s
	}
	var b strings.Builder
	n, skip := 0, escapes()
	for _, r := range s {
		if !skip(r) {
			if n == w-1 {
				b.WriteString("…" + rst)
				return b.String()
			}
			n++
		}
		b.WriteRune(r)
	}
	return b.String()
}

func wrapText(s string, w int) []string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	var out []string
	for _, f := range folds(r, max(8, w)) {
		out = append(out, strings.TrimRight(string(r[f[0]:f[1]]), " "))
	}
	return out
}

func chip(p byte, done bool) string {
	switch {
	case done:
		return cDate + " x " + rst
	case p == 'A':
		return "\x1b[48;5;131;38;5;231m A " + rst
	case p == 'B':
		return "\x1b[48;5;136;38;5;231m B " + rst
	case p == 'C':
		return "\x1b[48;5;24;38;5;231m C " + rst
	case p == 0:
		return fgFaint + " · " + rst
	}
	return "\x1b[48;5;238;38;5;252m " + string(p) + " " + rst
}

func daysUntil(date string) (int, bool) {
	d, err := time.Parse("2006-01-02", date)
	if err != nil {
		return 0, false
	}
	n, _ := time.Parse("2006-01-02", task.Today())
	return int(d.Sub(n).Hours() / 24), true
}

func dueColor(due string) string {
	n, ok := daysUntil(due)
	switch {
	case !ok:
		return fgFaint
	case n < 0:
		return cWarn
	case n <= 2:
		return cOrange
	case n <= 7:
		return cYellow
	case n <= 14:
		return cDate
	}
	return fgDim
}

func age(d string) string {
	t, err := time.Parse("2006-01-02", d)
	if err != nil {
		return ""
	}
	days := int(time.Since(t).Hours() / 24)
	switch {
	case days <= 0:
		return "today"
	case days == 1:
		return "yesterday"
	case days < 14:
		return strconv.Itoa(days) + "d ago"
	case days < 70:
		return strconv.Itoa(days/7) + "w ago"
	default:
		return strconv.Itoa(days/30) + "mo ago"
	}
}

func colorBody(s string) string {
	f := strings.Fields(s)
	for i, w := range f {
		switch {
		case strings.HasPrefix(w, "http://"), strings.HasPrefix(w, "https://"):
			f[i] = cURL + w + rst
		case task.IsDate(w) || strings.Contains(w, ":"):
			f[i] = fgDim + w + rst
		}
	}
	return fgText + strings.Join(f, " ") + rst
}

func colorMeta(t task.Task) string {
	var f []string
	add := func(c string, v ...string) {
		for _, w := range v {
			f = append(f, c+w+rst)
		}
	}
	add(cCtx, task.Marked("@", t.Contexts)...)
	add(cProj, task.Marked("+", t.Projects)...)
	if t.Rec != "" {
		add(cCtx, "r:"+t.Rec)
	}
	if len(t.Notes) > 0 {
		add(fgDim, "[...]")
	}
	return strings.Join(f, " ")
}

const (
	bgCursor = "\x1b[7m"
	caret    = "\x1b[s"
	bgSelect = "\x1b[48;5;60m"
	bgHit    = "\x1b[48;5;178;38;5;16m"
	bgFocus  = "\x1b[48;5;208;38;5;16m"
)

func folds(r []rune, w int) [][2]int {
	var out [][2]int
	from := 0
	for len(r)-from > w {
		to := from + w
		for i := to; i > from; i-- {
			if unicode.IsSpace(r[i]) {
				to = i + 1
				break
			}
		}
		out = append(out, [2]int{from, to})
		from = to
	}
	return append(out, [2]int{from, len(r)})
}

func paint(r []rune, base string, style func(int) string) string {
	var b strings.Builder
	last := ""
	for i, c := range r {
		if s := base + style(i); s != last {
			b.WriteString(rst + s)
			last = s
		}
		b.WriteRune(c)
	}
	return b.String() + rst
}

func relative(date string) string {
	n, ok := daysUntil(date)
	switch {
	case !ok:
		return ""
	case n < 0:
		return strconv.Itoa(-n) + "d overdue"
	case n == 0:
		return "today"
	}
	return "in " + strconv.Itoa(n) + "d"
}
