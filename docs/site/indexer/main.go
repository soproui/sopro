// Command indexer writes what the tutor needs besides its program: the
// index its search looks in, for each language, and the catalogs of its
// translations in the order of the source. It reads the Go source of the
// pages, without running it, and keeps what is written in them: the pages,
// their sections, the lines of the tables of properties and the text
// around them.
//
//	go run ./docs/site/indexer                    writes the files of docs/site/static
//	go run ./docs/site/indexer -check             fails when one is out of date or a text is not translated
//	go run ./docs/site/indexer -missing es        prints the texts Spanish lacks, as JSON, by key
//	go run ./docs/site/indexer -merge es f.json   adds the translations of a file, by key
//
// The tutor is written in English. A text is found in another language by
// a key made from the English text, so a text that changes has to be
// translated again: -missing says which. The files are kept in the
// repository, so that any build has them, and a test runs -check.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// translated are the languages the tutor has besides English.
var translated = []string{"es", "pt-BR"}

func main() {
	dir := flag.String("dir", "docs/site", "the directory of the tutor")
	check := flag.Bool("check", false, "do not write: fail when a file is out of date or a text is not translated")
	missing := flag.String("missing", "", "print the texts this language lacks, as JSON")
	uncovered := flag.Bool("uncovered", false, "print the functions and types of the components that no page documents")
	merge := flag.String("merge", "", "add to this language the translations of the file given after the flags")
	flag.Parse()
	if *uncovered {
		src, err := read(*dir)
		if err == nil {
			for _, line := range src.lib.uncovered(apiCalls(src)) {
				fmt.Println(line)
			}
			return
		}
		fmt.Fprintln(os.Stderr, "indexer:", err)
		os.Exit(1)
	}
	if err := run(*dir, *check, *missing, *merge, flag.Arg(0)); err != nil {
		fmt.Fprintln(os.Stderr, "indexer:", err)
		os.Exit(1)
	}
}

func run(dir string, check bool, missing, merge, file string) error {
	src, err := read(dir)
	if err != nil {
		return err
	}
	items, err := extract(src)
	if err != nil {
		return err
	}
	all, err := texts(src)
	if err != nil {
		return err
	}
	if missing != "" {
		have, err := readCatalog(catalogFile(dir, missing))
		if err != nil {
			return err
		}
		// In the order of the source, so that texts of the same page are
		// together for who translates them.
		lacking := map[string]string{}
		for _, t := range all {
			if _, ok := have[textKey(t)]; !ok {
				lacking[textKey(t)] = t
			}
		}
		os.Stdout.Write(encodeCatalog(all, lacking))
		return nil
	}
	if merge != "" {
		have, err := readCatalog(catalogFile(dir, merge))
		if err != nil {
			return err
		}
		more, err := readCatalog(file)
		if err != nil {
			return err
		}
		english := map[string]string{}
		for _, t := range all {
			english[textKey(t)] = t
		}
		for key, text := range more {
			source, known := english[key]
			if !known {
				return fmt.Errorf("%s: %s is not the key of a text of the tutor", file, key)
			}
			if err := sameCode(source, text); err != nil {
				return fmt.Errorf("%s: %s: %v", file, key, err)
			}
			have[key] = text
		}
		return write(catalogFile(dir, merge), encodeCatalog(all, have), false)
	}

	var problems []string
	files := map[string][]byte{filepath.Join(dir, "static", "search", "en.json"): encode(items, func(s string) string { return s })}
	gen, err := src.lib.generated(apiCalls(src))
	if err != nil {
		return err
	}
	files[filepath.Join(dir, "api_gen.go")] = gen
	for _, lang := range translated {
		have, err := readCatalog(catalogFile(dir, lang))
		if err != nil {
			return err
		}
		lacking := 0
		for _, t := range all {
			text, ok := have[textKey(t)]
			if !ok {
				lacking++
			} else if err := sameCode(t, text); err != nil {
				problems = append(problems, fmt.Sprintf("%s: %s: %v", lang, textKey(t), err))
			}
		}
		if lacking > 0 {
			problems = append(problems, fmt.Sprintf("%s lacks %d of %d texts: see -missing %s", lang, lacking, len(all), lang))
		}
		files[catalogFile(dir, lang)] = encodeCatalog(all, have)
		files[filepath.Join(dir, "static", "search", lang+".json")] = encode(items, func(s string) string {
			if text, ok := have[textKey(s)]; ok {
				return text
			}
			return s
		})
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if err := write(name, files[name], check); err != nil {
			problems = append(problems, err.Error())
		}
	}
	if check && len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "\n"))
	}
	for _, p := range problems {
		fmt.Fprintln(os.Stderr, "indexer:", p)
	}
	return nil
}

func catalogFile(dir, lang string) string {
	return filepath.Join(dir, "static", "i18n", lang+".json")
}

// readCatalog reads a catalog: an object of keys and texts. A file that is
// not there is an empty one.
func readCatalog(file string) (map[string]string, error) {
	out := map[string]string{}
	data, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("%s: %v", file, err)
	}
	return out, nil
}

// encodeCatalog writes the translations there are of the texts of the
// tutor, in the order of the source, one a line. A translation of a text
// that is no longer in the source is left out.
func encodeCatalog(all []string, have map[string]string) []byte {
	var b bytes.Buffer
	b.WriteString("{")
	first := true
	for _, t := range all {
		text, ok := have[textKey(t)]
		if !ok {
			continue
		}
		if !first {
			b.WriteByte(',')
		}
		first = false
		key, _ := marshal(textKey(t))
		value, _ := marshal(text)
		b.WriteString("\n" + string(key) + ": " + string(value))
	}
	b.WriteString("\n}\n")
	return b.Bytes()
}

// marshal is json.Marshal without the escapes meant for HTML, which would
// make "<" and "&" hard to read in a file that is never put in a page as
// markup.
func marshal(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	err := enc.Encode(v)
	return bytes.TrimRight(b.Bytes(), "\n"), err
}

// sameCode checks that a translation kept what is between backticks: the
// names of the code are the same in every language.
func sameCode(source, text string) error {
	a, b := strings.Split(source, "`"), strings.Split(text, "`")
	if len(a) != len(b) {
		return fmt.Errorf("the translation has %d backticks and the text %d", len(b)-1, len(a)-1)
	}
	var want, got []string
	for i := 1; i < len(a); i += 2 {
		want, got = append(want, a[i]), append(got, b[i])
	}
	sort.Strings(want)
	sort.Strings(got)
	for i := range want {
		if want[i] != got[i] {
			return fmt.Errorf("the code %q is not in the translation, which has %q", want[i], got[i])
		}
	}
	return nil
}

// encode writes the items as JSON: a list of lists of six texts, one item
// a line, so that a change to a page shows as a change to a few lines.
func encode(items []item, tr func(string) string) []byte {
	var b bytes.Buffer
	b.WriteString("[\n")
	for i, it := range items {
		line, _ := marshal(it.row(tr))
		b.Write(line)
		if i < len(items)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("]\n")
	return b.Bytes()
}

// write puts data in a file, or with check says that the file differs.
func write(file string, data []byte, check bool) error {
	old, _ := os.ReadFile(file)
	if bytes.Equal(old, data) {
		return nil
	}
	if check {
		return fmt.Errorf("%s is out of date: run go run ./docs/site/indexer", file)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(file, data, 0o644); err != nil {
		return err
	}
	fmt.Printf("%s: %d bytes\n", file, len(data))
	return nil
}
