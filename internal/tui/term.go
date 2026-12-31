package tui

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
)

var (
	finals = map[byte]string{'A': "up", 'B': "down", 'C': "right", 'D': "left", 'H': "home", 'F': "end", 'Z': "btab"}
	tildes = map[string]string{"3": "del", "5": "pgup", "6": "pgdn"}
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

func readKeys(tty *os.File, ch chan<- string) {
	r := bufio.NewReader(tty)
	for {
		c, _, err := r.ReadRune()
		if err != nil {
			close(ch)
			return
		}
		if c != 0x1b {
			ch <- string(c)
			continue
		}
		if r.Buffered() == 0 {
			ch <- "esc"
			continue
		}
		intro, _ := r.ReadByte()
		if intro != '[' && intro != 'O' {
			r.UnreadByte()
			ch <- "esc"
			continue
		}
		var par []byte
		b, _ := r.ReadByte()
		for b >= '0' && b <= ';' {
			par = append(par, b)
			b, _ = r.ReadByte()
		}
		k := finals[b]
		if b == '~' {
			k = tildes[string(par)]
		}
		if string(par) == "1;2" && (b == 'A' || b == 'B') {
			k = "S-" + k
		}
		if k != "" {
			ch <- k
		}
	}
}

func Run(dir string, solo bool) error {
	a := newApp()
	if solo {
		a.solo = true
		a.startAdd()
	}
	if dir == "" {
		a.askCreate()
	} else if err := a.open(dir); err != nil {
		return err
	}
	tty, err := os.Open("/dev/tty")
	if err != nil {
		return errors.New("no tty")
	}

	g, _ := stty("-g")
	saved := strings.TrimSpace(string(g))
	if _, err := stty("raw", "-echo"); err != nil {
		return fmt.Errorf("stty: %w", err)
	}
	defer func() {
		if saved != "" {
			stty(saved)
		} else {
			stty("sane")
		}
	}()
	fmt.Print("\x1b[?1049h\x1b[?25l")
	defer fmt.Print("\x1b[0 q\x1b[?25h\x1b[?1049l")

	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)
	keys := make(chan string, 8)
	go readKeys(tty, keys)

	a.size()
	a.render()
	for {
		select {
		case <-winch:
			a.size()
		case k, ok := <-keys:
			if !ok || !a.key(k) {
				return a.err
			}
		}
		a.render()
	}
}
