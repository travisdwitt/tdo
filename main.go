package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"tdo/internal/config"
	"tdo/internal/tui"
)

func main() {
	dir := flag.String("dir", "", "directory holding tdo.txt and fin.txt")
	flag.Parse()
	if *dir == "" {
		*dir = config.Find()
	}
	if err := run(*dir, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "tdo:", err)
		os.Exit(1)
	}
}

func run(dir string, args []string) error {
	if len(args) == 0 {
		return tui.Run(dir, false)
	}
	if args[0] != "add" {
		return fmt.Errorf("unknown command %q", args[0])
	}
	if dir == "" {
		var err error
		if dir, err = tui.Setup(); err != nil {
			return err
		}
	}
	if text := strings.Join(args[1:], " "); text != "" {
		return tui.Add(dir, text)
	}
	return tui.Run(dir, true)
}
