package main

import (
	"strconv"
	"strings"
	"time"
)

const (
	rst     = "\x1b[0m"
	bold    = "\x1b[1m"
	fgDim   = "\x1b[38;5;245m"
	fgFaint = "\x1b[38;5;240m"
	fgText  = "\x1b[38;5;252m"
	accent  = "\x1b[38;5;177m"
	selBG   = "\x1b[48;5;236m"
	cProj   = "\x1b[38;5;176m"
	cCtx    = "\x1b[38;5;80m"
	cDate   = "\x1b[38;5;108m"
	cURL    = "\x1b[38;5;75m"
	cWarn   = "\x1b[38;5;203m"
	cOrange = "\x1b[38;5;208m"
	cYellow = "\x1b[38;5;179m"
)

func vis(s string) int {
	n, esc := 0, false
	for _, r := range s {
		switch {
		case r == 0x1b:
			esc = true
		case esc:
			if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
				esc = false
			}
		default:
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

func truncVis(s string, w int) string {
	if vis(s) <= w || w < 2 {
		return s
	}
	var b strings.Builder
	n, esc := 0, false
	for _, r := range s {
		switch {
		case r == 0x1b:
			esc = true
		case esc:
			if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
				esc = false
			}
		default:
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
	if w < 8 {
		w = 8
	}
	var out []string
	line := ""
	for _, word := range strings.Fields(s) {
		for len([]rune(word)) > w {
			if line != "" {
				out, line = append(out, line), ""
			}
			r := []rune(word)
			out, word = append(out, string(r[:w])), string(r[w:])
		}
		switch {
		case line == "":
			line = word
		case len([]rune(line))+1+len([]rune(word)) <= w:
			line += " " + word
		default:
			out, line = append(out, line), word
		}
	}
	if line != "" {
		out = append(out, line)
	}
	return out
}

func chip(p byte, done bool) string {
	switch {
	case done:
		return cDate + " ✓ " + rst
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
	n, _ := time.Parse("2006-01-02", today())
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
	return fgFaint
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

func splitMeta(text string) (body, meta string) {
	var bw, mw []string
	for _, w := range strings.Fields(text) {
		if strings.HasPrefix(w, "due:") {
			continue
		}
		if len(w) > 1 && (w[0] == '@' || w[0] == '+') || strings.HasPrefix(w, "rec:") {
			mw = append(mw, w)
			continue
		}
		bw = append(bw, w)
	}
	return strings.Join(bw, " "), strings.Join(mw, " ")
}

func colorBody(s string) string {
	f := strings.Fields(s)
	for i, w := range f {
		switch {
		case strings.HasPrefix(w, "http://"), strings.HasPrefix(w, "https://"):
			f[i] = cURL + w + rst
		case isDate(w) || strings.Contains(w, ":"):
			f[i] = fgDim + w + rst
		}
	}
	return fgText + strings.Join(f, " ") + rst
}

func colorMeta(s string) string {
	f := strings.Fields(s)
	for i, w := range f {
		if strings.HasPrefix(w, "+") {
			f[i] = cProj + w + rst
		} else {
			f[i] = cCtx + w + rst
		}
	}
	return strings.Join(f, " ")
}
