package main

import (
	"errors"
	"flag"
	"os"
	"os/exec"
)

// cmdTest runs the native tests, which exercise components on the in-memory
// DOM, and optionally Sopro's own real-browser suite.
func cmdTest(args []string) error {
	fl := flag.NewFlagSet("test", flag.ExitOnError)
	browser := fl.Bool("browser", false, "also run the real-browser suite (only inside a Sopro checkout)")
	fl.Parse(args)
	rest := fl.Args()
	if len(rest) == 0 {
		rest = []string{"./..."}
	}
	run := func(a ...string) error {
		cmd := exec.Command("go", a...)
		cmd.Stdout, cmd.Stderr, cmd.Stdin = os.Stdout, os.Stderr, os.Stdin
		return cmd.Run()
	}
	if err := run(append([]string{"test"}, rest...)...); err != nil {
		return err
	}
	if !*browser {
		return nil
	}
	if _, err := os.Stat("tests/browser/browser_test.go"); err != nil {
		return errors.New("-browser runs Sopro's own suite and needs a Sopro checkout as the current directory")
	}
	return run("test", "-tags", "browser", "-count=1", "./tests/browser")
}
