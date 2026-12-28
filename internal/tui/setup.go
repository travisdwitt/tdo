package tui

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"os"
	"strings"

	"tdo/internal/config"
)

func Setup() (string, error) {
	a := newApp()
	a.askCreate()
	in := bufio.NewScanner(os.Stdin)
	for a.ask != nil && !a.done {
		p := a.ask
		for _, s := range p.text {
			fmt.Println(s)
		}
		switch {
		case p.input != nil:
			fmt.Printf("%s (%s)\n> ", p.title, p.note+rst)
		case p.yes != nil:
			fmt.Printf("%s Y / N: ", p.title)
		}
		if p.yes == nil {
			break
		}
		if !in.Scan() {
			return "", cmp.Or(in.Err(), errors.New("setup cancelled"))
		}
		k := strings.TrimSpace(in.Text())
		if p.input != nil {
			p.input, k = newInput(k), ""
		}
		a.askKey(cmp.Or(k, "\r"))
	}
	return config.Find(), a.err
}
