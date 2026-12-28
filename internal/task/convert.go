package task

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const BackupDir = "todotxt_backup"

func lines(b []byte) []string {
	s := strings.Split(strings.TrimPrefix(string(b), "\ufeff"), "\n")
	for i := range s {
		s[i] = strings.TrimSpace(s[i])
	}
	return s
}

func fromStd(line string) Task {
	var t Task
	w := strings.Fields(line)
	if w[0] == "x" {
		t.Done, w = true, w[1:]
		if len(w) > 0 && IsDate(w[0]) {
			t.Completed, w = w[0], w[1:]
		}
	}
	if len(w) > 0 && strings.HasPrefix(w[0], "(") && t.field(w[0]) {
		w = w[1:]
	}
	if len(w) > 0 && IsDate(w[0]) {
		t.Created, w = w[0], w[1:]
	}
	var title []string
	for _, s := range w {
		k, v, _ := strings.Cut(s, ":")
		rec := strings.TrimPrefix(v, "+")
		switch {
		case len(s) > 1 && (s[0] == '@' || s[0] == '+'):
			t.Tag(s[:1], s)
		case k == "due" && IsDate(v):
			t.Due = v
		case k == "rec" && IsRec(rec):
			t.Rec = rec
		case k == "pri" && t.field("("+v+")"):
		default:
			title = append(title, s)
		}
	}
	t.Title = strings.Join(title, " ")
	if t.header() == "" {
		t.Created = Today()
	}
	return t
}

func backup(path string, b []byte) error {
	dir := filepath.Join(filepath.Dir(path), BackupDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, filepath.Base(path)), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}

func Convert(src, dst string) error {
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		return fmt.Errorf("%s already exists", filepath.Base(dst))
	}
	b, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("read: %w", err)
	}
	var out []Task
	if s := lines(b); slices.Contains(s, "---") {
		if out, err = Load(src); err != nil {
			return err
		}
	} else {
		for _, l := range s {
			if l != "" {
				t := fromStd(l)
				t.Done = t.Done || filepath.Base(src) == "done.txt"
				out = append(out, t)
			}
		}
	}
	if err := backup(src, b); err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	if err := Save(dst, out); err != nil {
		return fmt.Errorf("save: %w", err)
	}
	return os.Remove(src)
}
