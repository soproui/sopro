package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/soproui/sopro/internal/codecgen"
)

// cmdGenerate writes code from the source of a package. Codecs are what it
// writes so far.
func cmdGenerate(args []string) error {
	if len(args) == 0 || args[0] != "codec" {
		return fmt.Errorf("usage: sopro generate codec [-check] [package]")
	}
	fs := flag.NewFlagSet("generate codec", flag.ExitOnError)
	check := fs.Bool("check", false, "write nothing; fail when a file of codecs is missing or out of date")
	fs.Parse(args[1:])
	dir := "."
	if fs.NArg() > 0 {
		dir = fs.Arg(0)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		// Not a directory: the import path of a package.
		found, err := packageDir(dir)
		if err != nil {
			return err
		}
		dir = found
	}
	files, err := codecgen.Generate(dir)
	if err != nil {
		return err
	}
	if *check {
		stale := codecgen.Stale(files)
		for _, path := range stale {
			fmt.Println("out of date:", path)
		}
		if len(stale) > 0 {
			return fmt.Errorf("%d file(s) of codecs out of date in %s; run `sopro generate codec`", len(stale), dir)
		}
		return nil
	}
	stale := codecgen.Stale(files)
	if err := codecgen.Write(files); err != nil {
		return err
	}
	written := 0
	for _, f := range files {
		if f.Content != nil {
			written++
		}
	}
	if written == 0 {
		fmt.Printf("no type marked with %s in %s\n", codecgen.Mark, dir)
		return nil
	}
	for _, path := range stale {
		fmt.Println("wrote", filepath.ToSlash(path))
	}
	if len(stale) == 0 {
		fmt.Printf("%d file(s) of codecs up to date in %s\n", written, dir)
	}
	return nil
}
