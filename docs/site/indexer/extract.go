package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strconv"
	"strings"
)

// The kinds of item of the index.
const (
	kindPage    = "p" // a page of the tutor
	kindSection = "s" // a part of a page under a heading
	kindAPI     = "a" // a line of a table of properties: a function, a method, an option
)

// item is one thing the search finds, as the source has it: in English,
// with its texts apart, so that each can be given in another language.
type item struct {
	kind string
	// path is the address of the page, and anchor the section of it to
	// scroll to, when the item is in one that has an address.
	path, anchor string
	// title is what the item is called, where the titles of what it is in,
	// from the outside in, and text the pieces written about it.
	title string
	where []string
	text  []string
}

// row is an item as the index of a language holds it.
func (it item) row(tr func(string) string) []string {
	title := it.title
	if it.kind != kindAPI {
		title = tr(title) // a function is called the same in every language
	}
	where := make([]string, len(it.where))
	for i, w := range it.where {
		where[i] = tr(w)
	}
	text := make([]string, len(it.text))
	for i, t := range it.text {
		text[i] = plain(tr(t))
	}
	return []string{it.kind, it.path, it.anchor, plain(title), strings.Join(where, " › "), strings.Join(text, " ")}
}

// source is the tutor as the parser read it.
type source struct {
	funcs   map[string]*ast.FuncDecl
	catalog *ast.CompositeLit
	// categories is the list of the categories of the library.
	categories *ast.CompositeLit
	files      []*ast.File
}

// read parses the Go files of the tutor in dir.
func read(dir string) (*source, error) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	src := &source{funcs: map[string]*ast.FuncDecl{}}
	for _, pkg := range pkgs {
		// The files of a package in the order of their names, so that what
		// is read does not depend on the order of a map.
		names := make([]string, 0, len(pkg.Files))
		for name := range pkg.Files {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			src.files = append(src.files, pkg.Files[name])
			for _, decl := range pkg.Files[name].Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Recv == nil && d.Body != nil {
						src.funcs[d.Name.Name] = d
					}
				case *ast.GenDecl:
					for _, spec := range d.Specs {
						v, ok := spec.(*ast.ValueSpec)
						if !ok || len(v.Names) != 1 || len(v.Values) != 1 {
							continue
						}
						if lit, ok := v.Values[0].(*ast.CompositeLit); ok {
							switch v.Names[0].Name {
							case "catalog":
								src.catalog = lit
							case "categories":
								src.categories = lit
							}
						}
					}
				}
			}
		}
	}
	if src.catalog == nil {
		return nil, fmt.Errorf("%s: the variable catalog was not found", dir)
	}
	return src, nil
}

// extract returns what the search finds, in the order of the catalog: each
// page, then its sections and the lines of its tables as they are written.
func extract(src *source) ([]item, error) {
	var out []item
	for _, p := range src.catalog.Elts {
		part, ok := p.(*ast.CompositeLit)
		if !ok || len(part.Elts) != 4 {
			return nil, fmt.Errorf("catalog: a part is not written as {id, title, summary, entries}")
		}
		partTitle, _ := text(part.Elts[1])
		entries, ok := part.Elts[3].(*ast.CompositeLit)
		if !ok {
			return nil, fmt.Errorf("catalog: the entries of %q are not a list", partTitle)
		}
		for _, e := range entries.Elts {
			entry, ok := e.(*ast.CompositeLit)
			if !ok {
				return nil, fmt.Errorf("catalog: an entry of %q is not written as {id: ..., ...}", partTitle)
			}
			fields := map[string]ast.Expr{}
			for _, f := range entry.Elts {
				if kv, ok := f.(*ast.KeyValueExpr); ok {
					if key, ok := kv.Key.(*ast.Ident); ok {
						fields[key.Name] = kv.Value
					}
				}
			}
			path, _ := text(fields["path"])
			title, _ := text(fields["title"])
			summary, _ := text(fields["summary"])
			render, _ := fields["render"].(*ast.Ident)
			if path == "" || title == "" || render == nil {
				return nil, fmt.Errorf("catalog: an entry of %q has no path, title or render", partTitle)
			}
			fn := src.funcs[render.Name]
			if fn == nil {
				return nil, fmt.Errorf("catalog: %s: the function %s was not found", path, render.Name)
			}
			w := &walker{src: src, path: path, title: title, seen: map[string]bool{render.Name: true}, taken: map[string]bool{}}
			w.items = append(w.items, item{kind: kindPage, path: path, title: title, where: []string{partTitle}, text: []string{summary}})
			w.stmts(fn.Body.List)
			if !w.found {
				return nil, fmt.Errorf("%s: the function %s does not call page or lesson", path, render.Name)
			}
			out = append(out, w.items...)
		}
	}
	return out, nil
}

// walker reads the function of one page.
type walker struct {
	src         *source
	path, title string
	items       []item
	// seen are the functions already read for this page.
	seen map[string]bool
	// taken are the addresses of sections already given, as in page.
	taken map[string]bool
	found bool
}

// walk reads n, adding what is written in it to the item at index cur.
func (w *walker) walk(n ast.Node, cur int) {
	ast.Inspect(n, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			name, ok := x.Fun.(*ast.Ident)
			if !ok {
				return true
			}
			switch name.Name {
			case "page":
				if len(x.Args) >= 2 {
					w.page(x.Args[1], x.Args[2:])
					return false
				}
			case "lesson":
				if len(x.Args) >= 3 {
					w.page(x.Args[2], x.Args[3:])
					return false
				}
			case "section":
				// A section inside something else has no address of its
				// own: it is found at the one it is in.
				w.section(x, cur, false)
				return false
			case "note":
				if len(x.Args) == 2 {
					if s, ok := text(x.Args[1]); ok {
						w.add(cur, s)
					}
					return false
				}
			case "prose", "list":
				for _, a := range x.Args {
					if s, ok := text(a); ok {
						w.add(cur, s)
					}
				}
				return false
			case "example", "code", "codeIn", "codeFile":
				return false // what runs and its source are not text to search
			}
		case *ast.CompositeLit:
			if t, ok := x.Type.(*ast.Ident); ok && t.Name == "prop" && len(x.Elts) == 2 {
				name, _ := text(value(x.Elts[0]))
				desc, _ := text(value(x.Elts[1]))
				if name != "" {
					w.items = append(w.items, item{kind: kindAPI, path: w.path, anchor: w.items[cur].anchor,
						title: name, where: w.where(cur), text: []string{desc}})
				}
				return false
			}
		case *ast.Ident:
			// A function of the tutor, called or handed over: what it
			// writes is on the page too.
			if fn := w.src.funcs[x.Name]; fn != nil && !w.seen[x.Name] {
				w.seen[x.Name] = true
				w.walk(fn.Body, cur)
			}
		}
		return true
	})
}

// page reads the call that lays out the page: what it is about and its body.
func (w *walker) page(lead ast.Expr, body []ast.Expr) {
	w.found = true
	if s, ok := text(lead); ok {
		w.add(0, s)
	}
	for _, arg := range body {
		w.top(arg)
	}
}

// stmts reads the statements of a function that makes a page or pieces of
// its body: what it assigns and what it returns may be such pieces.
func (w *walker) stmts(list []ast.Stmt) {
	for _, st := range list {
		switch x := st.(type) {
		case *ast.AssignStmt:
			for _, e := range x.Rhs {
				w.top(e)
			}
		case *ast.ReturnStmt:
			for _, e := range x.Results {
				w.top(e)
			}
		default:
			w.walk(st, 0)
		}
	}
}

// top reads what may be a piece of the body of a page. A section put there
// gets an address, as page gives it, whether it is written in the call, in
// a list that is handed to it, or returned by a function of the tutor.
func (w *walker) top(e ast.Expr) {
	switch x := e.(type) {
	case *ast.CompositeLit:
		if _, ok := x.Type.(*ast.ArrayType); ok {
			for _, el := range x.Elts {
				w.top(el)
			}
			return
		}
	case *ast.CallExpr:
		if name, ok := x.Fun.(*ast.Ident); ok {
			switch {
			case name.Name == "page" && len(x.Args) >= 2:
				w.page(x.Args[1], x.Args[2:])
				return
			case name.Name == "lesson" && len(x.Args) >= 3:
				w.page(x.Args[2], x.Args[3:])
				return
			case name.Name == "section":
				w.section(x, 0, true)
				return
			case name.Name == "append":
				for _, a := range x.Args {
					w.top(a)
				}
				return
			}
			if fn := w.src.funcs[name.Name]; fn != nil && !w.seen[name.Name] {
				w.seen[name.Name] = true
				for _, a := range x.Args {
					w.walk(a, 0)
				}
				w.stmts(fn.Body.List)
				return
			}
		}
	}
	w.walk(e, 0)
}

// section adds a section and reads what is in it.
func (w *walker) section(call *ast.CallExpr, cur int, anchored bool) {
	if len(call.Args) == 0 {
		return
	}
	title, ok := text(call.Args[0])
	if !ok {
		for _, a := range call.Args {
			w.walk(a, cur)
		}
		return
	}
	it := item{kind: kindSection, path: w.path, anchor: w.items[cur].anchor, title: title, where: w.where(cur)}
	if anchored {
		it.anchor = slug(title)
		for n := 2; w.taken[it.anchor]; n++ {
			it.anchor = slug(title) + "-" + strconv.Itoa(n)
		}
		w.taken[it.anchor] = true
	}
	w.items = append(w.items, it)
	at := len(w.items) - 1
	for _, a := range call.Args[1:] {
		w.walk(a, at)
	}
}

// where says what the things inside the item at cur are in.
func (w *walker) where(cur int) []string {
	if cur == 0 {
		return []string{w.title}
	}
	return []string{w.title, w.items[cur].title}
}

func (w *walker) add(cur int, s string) {
	w.items[cur].text = append(w.items[cur].text, s)
}

// value is the value of an element of a literal, written with its name or
// without it.
func value(e ast.Expr) ast.Expr {
	if kv, ok := e.(*ast.KeyValueExpr); ok {
		return kv.Value
	}
	return e
}

// text is the string an expression is, when it is written out: a literal,
// or literals joined by "+".
func text(e ast.Expr) (string, bool) {
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(x.Value)
		return s, err == nil
	case *ast.BinaryExpr:
		if x.Op != token.ADD {
			return "", false
		}
		a, ok := text(x.X)
		if !ok {
			return "", false
		}
		b, ok := text(x.Y)
		return a + b, ok
	case *ast.ParenExpr:
		return text(x.X)
	}
	return "", false
}

// plain is a text of the tutor as it is read: without the backticks that
// mark code, and with one space where there were several.
func plain(s string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(s, "`", "")), " ")
}

// slug is the address of a section, as the tutor makes it from its title.
// It has to stay the same as the function slug of the tutor.
func slug(title string) string {
	var b strings.Builder
	gap := false
	for _, c := range strings.ToLower(title) {
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
			if gap && b.Len() > 0 {
				b.WriteByte('-')
			}
			gap = false
			b.WriteRune(c)
		} else {
			gap = true
		}
	}
	if b.Len() == 0 {
		return "section"
	}
	return b.String()
}

// textKey is the name of a text in the catalogs: eight hexadecimal digits
// made from the English text (FNV-1a, 32 bits). It has to stay the same as
// the function textKey of the tutor.
func textKey(text string) string {
	h := uint32(2166136261)
	for i := 0; i < len(text); i++ {
		h = (h ^ uint32(text[i])) * 16777619
	}
	return fmt.Sprintf("%08x", h)
}

// said says which arguments of a function of the tutor are texts shown to
// the reader, and so translated: from the first listed on, when rest.
var said = map[string]struct {
	args []int
	rest bool
}{
	"page": {args: []int{0, 1}}, "lesson": {args: []int{1, 2}}, "section": {args: []int{0}},
	"prose": {args: []int{0}, rest: true}, "list": {args: []int{0}, rest: true}, "props": {args: []int{0}},
	"tr": {args: []int{0}}, "tr0": {args: []int{0}}, "said": {args: []int{0}}, "saidInline": {args: []int{0}},
	"button": {args: []int{0}}, "note": {args: []int{1}}, "named": {args: []int{2}},
}

// texts returns every text of the tutor that is shown to the reader, each
// once, in the order of the source: the catalog first, then the files by
// name. Two texts that would have the same key are an error.
func texts(src *source) ([]string, error) {
	var out []string
	keys := map[string]string{}
	var failure error
	add := func(e ast.Expr) {
		s, ok := text(e)
		if !ok || strings.TrimSpace(s) == "" {
			return
		}
		key := textKey(s)
		if other, seen := keys[key]; seen {
			if other != s && failure == nil {
				failure = fmt.Errorf("two texts have the key %s: %q and %q", key, other, s)
			}
			return
		}
		keys[key] = s
		out = append(out, s)
	}
	for _, p := range src.catalog.Elts {
		part, ok := p.(*ast.CompositeLit)
		if !ok || len(part.Elts) != 4 {
			continue
		}
		add(part.Elts[1])
		add(part.Elts[2])
		if entries, ok := part.Elts[3].(*ast.CompositeLit); ok {
			for _, e := range entries.Elts {
				if entry, ok := e.(*ast.CompositeLit); ok {
					for _, f := range entry.Elts {
						if kv, ok := f.(*ast.KeyValueExpr); ok {
							if key, ok := kv.Key.(*ast.Ident); ok && (key.Name == "title" || key.Name == "summary") {
								add(kv.Value)
							}
						}
					}
				}
			}
		}
	}
	if src.categories != nil {
		for _, c := range src.categories.Elts {
			if lit, ok := c.(*ast.CompositeLit); ok && len(lit.Elts) == 3 {
				add(lit.Elts[1])
				add(lit.Elts[2])
			}
		}
	}
	for _, file := range src.files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				name, ok := x.Fun.(*ast.Ident)
				if !ok {
					return true
				}
				if how, ok := said[name.Name]; ok {
					for _, i := range how.args {
						if i < len(x.Args) {
							add(x.Args[i])
						}
					}
					if last := how.args[len(how.args)-1]; how.rest && len(x.Args) > last {
						for _, a := range x.Args[last+1:] {
							add(a)
						}
					}
				}
			case *ast.CompositeLit:
				if t, ok := x.Type.(*ast.Ident); ok && t.Name == "prop" && len(x.Elts) == 2 {
					add(value(x.Elts[1]))
				}
			}
			return true
		})
	}
	return out, failure
}
