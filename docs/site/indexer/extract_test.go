package main

import (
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
		got = append(got, strings.Join(it.row(func(s string) string { return s }), "|"))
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

func TestTexts(t *testing.T) {
	src, err := read(filepath.Join("testdata", "tutor"))
	if err != nil {
		t.Fatal(err)
	}
	all, err := texts(src)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		// The catalog, then the files: every text shown, once, as written.
		"Start", "Where to begin.", "Home", "What it is.", "Variants and sizes.",
		"Learn", "Lessons.", "6. Forms", "A field and a check.",
		"Sopro", "An interface written in `Go`.", "Text before any section.", "What you get",
		"One  file.", "No `JavaScript` to write.", "Inside", "A section in a section.", "Go further",
		// The title of a page of the library is not a text of the catalog:
		// it is one where a page still writes it with page.
		"Use", "Button", "`ui.Primary` for the main action.", "Called on click.", "A native button.",
		"Playground", "Written by a function of the tutor.", "Forms", "A field, a control and a check.",
		"Não é só inglês", "Ação", "Wrapped", "No address of its own.",
	}
	if strings.Join(all, "\n") != strings.Join(want, "\n") {
		t.Fatalf("texts:\n%s\nwant:\n%s", strings.Join(all, "\n"), strings.Join(want, "\n"))
	}
	if textKey("Start") != "0ae8097f" || len(textKey("")) != 8 {
		t.Fatalf("textKey(Start) = %s", textKey("Start"))
	}
}

func TestATranslationKeepsTheCode(t *testing.T) {
	for _, c := range []struct {
		source, text string
		ok           bool
	}{
		{"Use `ui.Button` for an action.", "Use `ui.Button` para uma ação.", true},
		{"`a` before `b`", "`b` depois de `a`", true},
		{"No code.", "Sem código.", true},
		{"Use `ui.Button`.", "Use ui.Button.", false},
		{"Use `ui.Button`.", "Use `ui.Botão`.", false},
	} {
		if err := sameCode(c.source, c.text); (err == nil) != c.ok {
			t.Errorf("sameCode(%q, %q) = %v", c.source, c.text, err)
		}
	}
}

// The files in the repository are the ones the pages of today give, and
// every text of the tutor is in every language. When this fails, run
// go run ./docs/site/indexer, and translate what -missing lists.
func TestTheFilesAreUpToDate(t *testing.T) {
	if err := run("..", true, "", "", ""); err != nil {
		t.Fatal(err)
	}
}
