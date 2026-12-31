package tui

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func fuzzy(word, term string) bool {
	for _, r := range term {
		i := strings.IndexRune(word, r)
		if i < 0 {
			return false
		}
		word = word[i+utf8.RuneLen(r):]
	}
	return true
}

func spans(line []rune, query string) [][2]int {
	terms := strings.Fields(strings.ToLower(query))
	var out [][2]int
	for i := 0; i < len(line); i++ {
		if unicode.IsSpace(line[i]) {
			continue
		}
		j := i
		for j < len(line) && !unicode.IsSpace(line[j]) {
			j++
		}
		word := strings.ToLower(string(line[i:j]))
		for _, t := range terms {
			if fuzzy(word, t) {
				out = append(out, [2]int{i, j})
				break
			}
		}
		i = j
	}
	return out
}

func hitAt(hits [][2]int, i int) int {
	for _, h := range hits {
		if i >= h[0] && i < h[1] {
			return h[0]
		}
	}
	return -1
}

func (a *app) doc() (string, [][]rune) {
	if a.form != nil {
		return a.form.vals[fTitle], a.form.body.lines
	}
	t := a.current().selected()
	return t.Title, newEditor(noteText(*t)).lines
}

func (a *app) hits() []pos {
	title, body := a.doc()
	var out []pos
	for _, s := range spans([]rune(title), a.query) {
		out = append(out, pos{-1, s[0]})
	}
	for row, line := range body {
		for _, s := range spans(line, a.query) {
			out = append(out, pos{row, s[0]})
		}
	}
	return out
}

func (a *app) cursor() pos {
	switch {
	case a.form == nil:
		return a.at
	case a.form.field == fTitle:
		if a.at.row == -1 {
			return a.at
		}
		return pos{-1, -1}
	case a.form.field >= 0:
		return pos{-2, 0}
	}
	return a.form.body.at
}

func (a *app) jump(back, here bool) {
	hits := a.hits()
	if len(hits) == 0 {
		a.warn("no match")
		return
	}
	from := a.cursor()
	h := hits[0]
	if back {
		h = hits[len(hits)-1]
		for _, p := range hits {
			if p.before(from) {
				h = p
			}
		}
	} else {
		for _, p := range hits {
			if from.before(p) || here && p == from {
				h = p
				break
			}
		}
	}
	a.at, a.seek = h, true
	if a.form == nil {
		return
	}
	if h.row < 0 {
		a.form.field = fTitle
		return
	}
	a.form.field = -1
	a.form.body.at, a.form.body.want = h, h.col
}

func (a *app) find() {
	a.typing, a.query, a.at = true, "", pos{-2, 0}
}

func (a *app) findKey(k string) {
	switch k {
	case "esc", "\x03":
		a.typing, a.query = false, ""
	case "\r", "\n":
		a.typing = false
		if a.query != "" {
			a.jump(false, true)
		}
	case "\x7f", "\b":
		if r := []rune(a.query); len(r) > 0 {
			a.query = string(r[:len(r)-1])
		}
	default:
		if r, n := utf8.DecodeRuneInString(k); n == len(k) && r >= ' ' {
			a.query += k
		}
	}
}
