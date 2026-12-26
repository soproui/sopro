// Command indexer writes the index the search of the tutor looks in. It
// reads the Go source of the pages, without running it, and keeps what is
// written in them: the pages, their sections, the lines of the tables of
// properties and the text around them.
//
//	go run ./docs/site/indexer          writes docs/site/static/search.json
//	go run ./docs/site/indexer -check   fails when that file is out of date
//
// The index is a file of the tutor, loaded when the search is first opened,
// and is kept in the repository so that any build has it.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir := flag.String("dir", "docs/site", "the directory of the tutor")
	check := flag.Bool("check", false, "do not write: fail when the index is out of date")
	flag.Parse()

	src, err := read(*dir)
	if err == nil {
		var items []item
		if items, err = extract(src); err == nil {
			err = write(filepath.Join(*dir, "static", "search.json"), encode(items), len(items), *check)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "indexer:", err)
		os.Exit(1)
	}
}

// encode writes the items as JSON: a list of lists of six texts, one item
// a line, so that a change to a page shows as a change to a few lines.
func encode(items []item) []byte {
	var b bytes.Buffer
	b.WriteString("[\n")
	for i, it := range items {
		line, _ := json.Marshal([]string{it.kind, it.path, it.anchor, it.title, it.where, it.text})
		b.Write(line)
		if i < len(items)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("]\n")
	return b.Bytes()
}

func write(file string, data []byte, count int, check bool) error {
	old, _ := os.ReadFile(file)
	if bytes.Equal(old, data) {
		return nil
	}
	if check {
		return fmt.Errorf("%s is out of date: run go run ./docs/site/indexer", file)
	}
	if err := os.WriteFile(file, data, 0o644); err != nil {
		return err
	}
	fmt.Printf("%s: %d items, %d bytes\n", file, count, len(data))
	return nil
}
