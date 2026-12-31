package tui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"tdo/internal/task"
)

const (
	calTab = 2
	bgDay  = "\x1b[48;5;75;38;5;16m"
	bgNum  = "\x1b[48;5;238m"
)

func date(s string) time.Time {
	d, _ := time.Parse("2006-01-02", s)
	return d
}

func addMonths(d time.Time, n int) time.Time {
	first := d.AddDate(0, 0, 1-d.Day()).AddDate(0, n, 0)
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(d.Day(), last)-1)
}

func hit(t task.Task, query string) bool {
	s := append(task.Marked("@", t.Contexts), task.Marked("+", t.Projects)...)
	s = append(append(s, t.Title), t.Notes...)
	return len(spans([]rune(strings.Join(s, " ")), query)) > 0
}

func mark(s, query string) string {
	r := []rune(s)
	hits := spans(r, query)
	return paint(r, fgText, func(i int) string {
		if hitAt(hits, i) >= 0 {
			return bgHit
		}
		return ""
	})
}

func (a *app) turn(n int) {
	was := a.tab == calTab
	a.tab, a.pick = (a.tab+n+3)%3, false
	if was != (a.tab == calTab) {
		l := a.lists[0]
		l.view, a.alt = a.alt, l.view
	}
}

func (a *app) goDay(d time.Time) {
	if d.Year() < 1 || d.Year() > 9999 {
		return
	}
	l := a.current()
	l.day, l.cur, l.off, a.pick = d.Format("2006-01-02"), 0, 0, false
}

func (a *app) calKey(k string) bool {
	l := a.current()
	d := date(l.day)
	arrow := func(by, days int) {
		switch {
		case !a.pick:
			a.goDay(d.AddDate(0, 0, days))
		case by != 0:
			a.move(by)
		}
	}
	switch k {
	case "q", "\x03", "\t", "btab", "a", "!", "/":
		return false
	case "e", "f", " ", "D":
		return !a.pick
	case "\r", "\n":
		if a.pick {
			return false
		}
		a.pick, l.cur = len(l.rows()) > 0, 0
	case "esc":
		if a.pick {
			a.pick, l.cur, l.off = false, 0, 0
		} else {
			l.filt = ""
		}
	case "h", "left":
		arrow(0, -1)
	case "l", "right":
		arrow(0, 1)
	case "j", "down", "\x0e":
		arrow(1, 7)
	case "k", "up", "\x10":
		arrow(-1, -7)
	case "pgup", "K", "S-up":
		a.goDay(addMonths(d, -1))
	case "pgdn", "J", "S-down":
		a.goDay(addMonths(d, 1))
	case "T":
		a.goDay(date(task.Today()))
	case "Y":
		a.mode, a.line = modeYear, newInput("")
	}
	return true
}

func (a *app) setYear(s string) {
	y, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || y < 1 || y > 9999 {
		a.warn("year must be 1-9999")
		return
	}
	d := date(a.current().day)
	a.goDay(addMonths(d, (y-d.Year())*12))
}

func (a *app) month(iw, height int) []string {
	l := a.current()
	l.sel()
	d := date(l.day)
	first := d.AddDate(0, 0, 1-d.Day())
	lead, days := int(first.Weekday()), first.AddDate(0, 1, -1).Day()
	weeks := (lead + days + 6) / 7
	w := max(2, (iw-8)/7)
	margin := strings.Repeat(" ", max(0, (iw-7*w-8)/2))
	grid := height-3 >= 2*weeks
	space := height - 2
	if grid {
		space -= weeks + 1
	}

	due, found := map[string][]int{}, map[string]bool{}
	for i, t := range l.tasks {
		due[t.Due] = append(due[t.Due], i)
		if hit(t, l.filt) {
			found[t.Due] = true
		}
	}

	var out []string
	put := func(s string) { out = append(out, pad(truncVis(s, iw), iw)) }
	rule := func(left, mid, right string) {
		cells := slices.Repeat([]string{strings.Repeat("─", w)}, 7)
		put(margin + fgFaint + left + strings.Join(cells, mid) + right + rst)
	}
	name := d.Format("January 2006")
	put(strings.Repeat(" ", max(0, (iw-len(name))/2)) + bold + fgText + name + rst)
	head := margin + " "
	for _, s := range []string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"} {
		head += fgDim + pad(strings.Repeat(" ", max(0, (w-2)/2))+s, w) + rst + " "
	}
	put(head)

	bar := fgFaint + "│" + rst
	for wk := range weeks {
		h := max(1, space/weeks)
		if space >= weeks && wk < space%weeks {
			h++
		}
		switch {
		case grid && wk == 0:
			rule("┌", "┬", "┐")
		case grid:
			rule("├", "┼", "┤")
		}
		var cells [7][]string
		for i := range cells {
			if n := wk*7 + i - lead; n >= 0 && n < days {
				day := first.AddDate(0, 0, n)
				key := day.Format("2006-01-02")
				ids := due[key]
				l.sort(ids)
				cells[i] = a.dayBox(day, w, h, ids, found[key])
			}
		}
		for y := range h {
			line := margin + bar
			for _, c := range cells {
				s := ""
				if c != nil {
					s = c[y]
				}
				line += pad(s, w) + bar
			}
			put(line)
		}
	}
	if grid {
		rule("└", "┴", "┘")
	}
	return out
}

func (a *app) dayBox(day time.Time, w, h int, ids []int, found bool) []string {
	l := a.current()
	key := day.Format("2006-01-02")
	sel := key == l.day
	color := bgNum + fgText
	if key == task.Today() {
		color = bgCursor + bold + cOrange
	}
	switch {
	case sel:
		color = bgDay
	case found:
		color = bgHit
	}
	num := color + fmt.Sprintf("%2d", day.Day()) + rst
	count := num + cYellow + "·" + strconv.Itoa(len(ids)) + rst

	item := func(i int) string {
		t := l.tasks[ids[i]]
		title := strings.Join(strings.Fields(t.Title), " ")
		if l.filt != "" {
			title = mark(title, l.filt)
		} else {
			title = fgText + title
		}
		if t.Rec != "" {
			title = cCtx + "↻ " + title
		}
		s := truncVis(chip(t.Pri, false)+title+rst, w)
		if sel && a.pick && i == l.cur {
			s = shade(pad(s, w), bgCursor)
		}
		return s
	}

	out := make([]string, h)
	out[0] = num
	switch room := h - 1; {
	case room == 0 && sel && a.pick && len(ids) > 0:
		out[0] = num + " " + item(l.cur)
	case room == 0 && len(ids) > 0:
		out[0] = count
	case room > 0:
		shown := len(ids)
		if shown > room {
			shown = max(1, room-1)
		}
		from := 0
		if sel && a.pick {
			l.off = max(min(l.off, l.cur), l.cur-shown+1)
			from = min(l.off, len(ids)-shown)
		}
		for i := range shown {
			out[1+i] = item(from + i)
		}
		switch {
		case shown == len(ids):
		case room > 1:
			out[1+shown] = fgDim + "+" + strconv.Itoa(len(ids)-shown) + " more" + rst
		default:
			out[0] = count
		}
	}
	for i := range out {
		out[i] = pad(truncVis(out[i], w), w)
		if sel {
			out[i] = shade(out[i], selBG)
		}
	}
	return out
}
