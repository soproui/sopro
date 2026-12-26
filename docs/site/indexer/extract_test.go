package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtract(t *testing.T) {
	src, err := read(filepath.Join("testdata", "tutor"))
	if err != nil {
		t.Fatal(err)
	}
	items, err := extract(src)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, it := range items {
		got = append(got, strings.Join([]string{it.kind, it.path, it.anchor, it.title, it.where, it.text}, "|"))
	}
	want := []string{
		// A page: its part, and its summary followed by what it is about
		// and by what is written outside of any section.
		"p|/||Home|Start|What it is. An interface written in Go. Text before any section.",
		"s|/|what-you-get|What you get|Home|One file. No JavaScript to write.",
		// A section in a section is found at the address of the outer one.
		"s|/|what-you-get|Inside|Home › What you get|A section in a section.",
		// A section returned by a function of the tutor.
		"s|/|go-further|Go further|Home|",
		"p|/ui/button||Button|Start|Variants and sizes. A native button.",
		// Sections of a list handed to page, in the order they are put in
		// it; the text of a function called inside is theirs.
		"s|/ui/button|playground|Playground|Button|Written by a function of the tutor.",
		// What runs and its source are not text.
		"s|/ui/button|use|Use|Button|",
		// A second section of the same title gets another address.
		"s|/ui/button|use-2|Use|Button|",
		"a|/ui/button|use-2|Variant(v)|Button › Use|ui.Primary for the main action.",
		"a|/ui/button|use-2|OnClick(fn)|Button › Use|Called on click.",
		"p|/learn/forms||6. Forms|Learn|A field and a check. A field, a control and a check.",
		"s|/learn/forms|n-o-s-ingl-s|Não é só inglês|6. Forms|Ação",
		// A section inside something else has no address of its own.
		"s|/learn/forms||Wrapped|6. Forms|No address of its own.",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("items:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestExtractSaysWhatIsMissing(t *testing.T) {
	src, err := read(filepath.Join("testdata", "tutor"))
	if err != nil {
		t.Fatal(err)
	}
	delete(src.funcs, "buttonPage")
	if _, err := extract(src); err == nil || !strings.Contains(err.Error(), "buttonPage") {
		t.Fatalf("a page whose function is missing: %v", err)
	}
}

// The index in the repository is the one the pages of today give. When
// this fails, run: go run ./docs/site/indexer
func TestTheIndexIsUpToDate(t *testing.T) {
	src, err := read("..")
	if err != nil {
		t.Fatal(err)
	}
	items, err := extract(src)
	if err != nil {
		t.Fatal(err)
	}
	have, err := os.ReadFile(filepath.Join("..", "static", "search.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(have, encode(items)) {
		t.Fatal("docs/site/static/search.json is out of date: run go run ./docs/site/indexer")
	}
	// Every page is found, and a section is found once at each address.
	seen := map[string]bool{}
	pages := 0
	for _, it := range items {
		switch {
		case it.kind == kindPage:
			pages++
		case it.kind == kindSection && it.anchor != "" && it.where == pageOf(items, it.path):
			key := it.path + "#" + it.anchor
			if seen[key] {
				t.Errorf("two sections at %s", key)
			}
			seen[key] = true
		}
	}
	if pages < 50 {
		t.Errorf("%d pages in the index", pages)
	}
}

func pageOf(items []item, path string) string {
	for _, it := range items {
		if it.kind == kindPage && it.path == path {
			return it.title
		}
	}
	return ""
}
