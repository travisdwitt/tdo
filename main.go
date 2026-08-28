//	      [Hey buddy, you're doin' great]
//	  oo /
//   <¦>
//	 _¦_
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
)

func stty(args ...string) ([]byte, error) {
	out, err := exec.Command("stty", append([]string{"-f", "/dev/tty"}, args...)...).Output()
	if err != nil {
		return exec.Command("stty", append([]string{"-F", "/dev/tty"}, args...)...).Output()
	}
	return out, nil
}

func (a *app) size() {
	a.w, a.h = 80, 24
	out, _ := stty("size")
	if f := strings.Fields(string(out)); len(f) == 2 {
		if r, err := strconv.Atoi(f[0]); err == nil && r > 8 {
			a.h = r
		}
		if c, err := strconv.Atoi(f[1]); err == nil && c > 20 {
			a.w = c
		}
	}
}

func expand(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		p = "$HOME" + p[1:]
	}
	return filepath.Clean(os.ExpandEnv(p))
}

var rcRe = regexp.MustCompile(`(?m)^\s*todo_directory\s*=\s*"?([^"\n]+?)"?\s*$`)

func todoDir() (string, error) {
	if d := os.Getenv("TODO_DIR"); d != "" {
		return expand(d), nil
	}
	for _, p := range []string{"~/.tdorc", "~/.tdo/.tdorc"} {
		if b, err := os.ReadFile(expand(p)); err == nil {
			if m := rcRe.FindSubmatch(b); m != nil {
				return expand(string(m[1])), nil
			}
		}
	}
	return setup()
}

func setup() (string, error) {
	in := bufio.NewScanner(os.Stdin)
	fmt.Print("tdo has no config yet.\nCreate a todo folder at ~/.tdo? [Y/n]: ")
	if !in.Scan() {
		return expand("~"), nil
	}
	switch strings.ToLower(strings.TrimSpace(in.Text())) {
	case "", "y", "yes":
		d := expand("~/.tdo")
		if err := os.MkdirAll(d, 0o755); err != nil {
			return "", err
		}
		for _, name := range []string{"todo.txt", "done.txt"} {
			f, err := os.OpenFile(filepath.Join(d, name), os.O_CREATE|os.O_WRONLY, 0o644)
			if err != nil {
				return "", err
			}
			f.Close()
		}
		if err := os.WriteFile(filepath.Join(d, ".tdorc"), []byte("todo_directory = ~/.tdo/\n"), 0o644); err != nil {
			return "", err
		}
		fmt.Println("created ~/.tdo with todo.txt, done.txt and .tdorc")
		return d, nil
	}
	home := os.Getenv("HOME")
	for {
		fmt.Printf("Folder holding todo.txt and done.txt [%s]: ", home)
		if !in.Scan() {
			return home, nil
		}
		d := strings.TrimSpace(in.Text())
		if d == "" {
			d = home
		}
		d = expand(d)
		if fi, err := os.Stat(d); err != nil || !fi.IsDir() {
			fmt.Println("not a folder:", d)
			continue
		}
		if err := os.WriteFile(expand("~/.tdorc"), []byte("todo_directory = "+d+"\n"), 0o644); err != nil {
			return "", err
		}
		return d, nil
	}
}

func load(dir string) (*app, error) {
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("%s is not a folder", dir)
	}
	a := &app{out: bufio.NewWriter(os.Stdout)}
	for i, name := range []string{"todo.txt", "done.txt"} {
		p := filepath.Join(dir, name)
		ts, err := LoadTasks(p)
		if err != nil {
			return nil, err
		}
		less := lessTodo
		if i == 1 {
			less = lessDone
		}
		a.l[i] = &list{path: p, tasks: ts, less: less}
	}
	return a, nil
}

func main() {
	dir := flag.String("dir", "", "directory holding todo.txt and done.txt")
	flag.Parse()
	if *dir == "" {
		d, err := todoDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, "tdo:", err)
			os.Exit(1)
		}
		*dir = d
	}

	a, err := load(*dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "tdo:", err)
		os.Exit(1)
	}
	tty, err := os.Open("/dev/tty")
	if err != nil {
		fmt.Fprintln(os.Stderr, "tdo: no tty")
		os.Exit(1)
	}

	g, _ := stty("-g")
	saved := strings.TrimSpace(string(g))
	if _, err := stty("raw", "-echo"); err != nil {
		fmt.Fprintln(os.Stderr, "tdo: stty:", err)
		os.Exit(1)
	}
	defer func() {
		if saved != "" {
			stty(saved)
		} else {
			stty("sane")
		}
	}()
	fmt.Print("\x1b[?1049h\x1b[?25l")
	defer fmt.Print("\x1b[?25h\x1b[?1049l")

	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)
	kc := make(chan string, 8)
	go readKeys(tty, kc)

	a.size()
	a.render()
	for {
		select {
		case <-winch:
			a.size()
		case k, ok := <-kc:
			if !ok || !a.key(k) {
				return
			}
		}
		a.render()
	}
}
