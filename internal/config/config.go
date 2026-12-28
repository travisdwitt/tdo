package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var rcRe = regexp.MustCompile(`(?m)^\s*todo_directory\s*=\s*"?([^"\n]+?)"?\s*$`)

func expand(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		p = "$HOME" + p[1:]
	}
	return filepath.Clean(os.ExpandEnv(p))
}

func Find() string {
	if d := os.Getenv("TODO_DIR"); d != "" {
		return expand(d)
	}
	if b, err := os.ReadFile(expand("~/.tdo/.tdorc")); err == nil {
		if m := rcRe.FindSubmatch(b); m != nil {
			return expand(string(m[1]))
		}
	}
	return ""
}

func Create() (string, error) {
	d := expand("~/.tdo")
	if err := os.MkdirAll(d, 0o755); err != nil {
		return "", err
	}
	for _, name := range []string{"tdo.txt", "fin.txt"} {
		f, err := os.OpenFile(filepath.Join(d, name), os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return "", err
		}
		f.Close()
	}
	return d, Use("~/.tdo/")
}

func Dir(dir string) (string, error) {
	d := expand(dir)
	if fi, err := os.Stat(d); err != nil || !fi.IsDir() {
		return "", fmt.Errorf("not a folder: %s", d)
	}
	return d, nil
}

func Use(dir string) error {
	rc := expand("~/.tdo/.tdorc")
	if err := os.MkdirAll(filepath.Dir(rc), 0o755); err != nil {
		return err
	}
	return os.WriteFile(rc, []byte("todo_directory = "+dir+"\n"), 0o644)
}
