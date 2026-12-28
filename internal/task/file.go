package task

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func parseBlock(lines []string) (Task, error) {
	var t Task
	for i, w := range strings.Fields(lines[0]) {
		if i == 0 && w == "x" {
			t.Done = true
		} else if !t.field(w) {
			return t, errors.New("bad first line: " + lines[0])
		}
	}
	for _, s := range lines[1:] {
		switch {
		case strings.HasPrefix(s, ">"):
			t.Notes = append(t.Notes, s)
		case t.Title != "":
			return t, errors.New("unexpected line: " + s)
		case strings.HasPrefix(s, "@"):
			t.Tag("@", s)
		case strings.HasPrefix(s, "+"):
			t.Tag("+", s)
		default:
			t.Title = s
		}
	}
	return t, nil
}

func (t Task) String() string {
	out := []string{t.header()}
	if len(t.Contexts) > 0 {
		out = append(out, "@"+strings.Join(t.Contexts, ","))
	}
	if len(t.Projects) > 0 {
		out = append(out, "+"+strings.Join(t.Projects, ","))
	}
	if t.Title != "" {
		out = append(out, t.Title)
	}
	return strings.Join(append(out, t.Notes...), "\n")
}

func Parse(s string) Task {
	var t Task
	var title []string
	for i, w := range strings.Fields(s) {
		switch {
		case i == 0 && w == "x":
			t.Done = true
		case t.field(w):
		case len(w) > 1 && (w[0] == '@' || w[0] == '+'):
			t.Tag(w[:1], w)
		default:
			title = append(title, w)
		}
	}
	t.Title = strings.Join(title, " ")
	return t
}

func Load(path string) ([]Task, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var out []Task
	var block []string
	n, start := 0, 0
	flush := func() error {
		if len(block) == 0 {
			return nil
		}
		t, err := parseBlock(block)
		if err != nil {
			return fmt.Errorf("%s: task at line %d: %w", path, start, err)
		}
		out, block = append(out, t), nil
		return nil
	}

	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 64*1024), 1024*1024)
	for s.Scan() {
		n++
		switch line := strings.TrimSpace(s.Text()); line {
		case "":
		case "---":
			if err := flush(); err != nil {
				return nil, err
			}
		default:
			if len(block) == 0 {
				start = n
			}
			block = append(block, line)
		}
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	return out, flush()
}

func Encode(tasks []Task) string {
	var b strings.Builder
	for _, t := range tasks {
		b.WriteString(t.String() + "\n---\n")
	}
	return b.String()
}

func Save(path string, tasks []Task) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tdo-*")
	if err != nil {
		return err
	}
	if _, err := tmp.WriteString(Encode(tasks)); err != nil {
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
