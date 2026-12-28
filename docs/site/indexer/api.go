package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/doc"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// The tables of properties, methods and events of the tutor are not
// written by hand: a page says which functions and types it documents
// (api("Button ButtonEl"), events("ButtonEl")) and what is shown of each is
// read here from the source of Sopro, so that a signature in the tutor is
// always the one of the code. A name that the code does not have stops the
// indexer.

// member is one function or method as the tutor shows it.
type member struct {
	name string
	// sig is the name with its parameters and what it returns.
	sig string
	// doc is the first sentence of its comment.
	doc string
	// event is true for a method that takes what is called when something
	// happens: its name starts with On.
	event bool
}

// apiType is a type with the methods it has itself and the types it embeds,
// whose methods it has too.
type apiType struct {
	methods []member
	embeds  []string
}

// library is what the packages of components declare.
type library struct {
	funcs map[string]member
	types map[string]*apiType
}

// apiPackages are the packages a page of the library may document, by
// their directory under the root of the repository.
var apiPackages = []string{"ui", "ui/admin", "ui/chart", "ui/icons"}

// readLibrary parses the packages of components under root.
func readLibrary(root string) (*library, error) {
	lib := &library{funcs: map[string]member{}, types: map[string]*apiType{}}
	fset := token.NewFileSet()
	for _, dir := range apiPackages {
		pkgs, err := parser.ParseDir(fset, filepath.Join(root, filepath.FromSlash(dir)), func(info os.FileInfo) bool {
			return !strings.HasSuffix(info.Name(), "_test.go")
		}, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		for _, pkg := range pkgs {
			names := make([]string, 0, len(pkg.Files))
			for name := range pkg.Files {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				for _, decl := range pkg.Files[name].Decls {
					switch d := decl.(type) {
					case *ast.FuncDecl:
						// Mount is what makes a type a component: every one
						// has it and no application calls it.
						if !d.Name.IsExported() || d.Name.Name == "Mount" {
							continue
						}
						m := member{name: d.Name.Name, sig: signature(fset, d), doc: sentence(d.Doc.Text()),
							event: isEvent(d.Name.Name)}
						if d.Recv == nil {
							if _, taken := lib.funcs[m.name]; !taken {
								lib.funcs[m.name] = m
							}
							continue
						}
						t := lib.typeOf(receiver(d.Recv.List[0].Type))
						t.methods = append(t.methods, m)
					case *ast.GenDecl:
						for _, spec := range d.Specs {
							ts, ok := spec.(*ast.TypeSpec)
							if !ok {
								continue
							}
							st, ok := ts.Type.(*ast.StructType)
							if !ok {
								continue
							}
							t := lib.typeOf(ts.Name.Name)
							for _, f := range st.Fields.List {
								if len(f.Names) == 0 {
									t.embeds = append(t.embeds, receiver(f.Type))
								}
							}
						}
					}
				}
			}
		}
	}
	return lib, nil
}

func (l *library) typeOf(name string) *apiType {
	if l.types[name] == nil {
		l.types[name] = &apiType{}
	}
	return l.types[name]
}

// receiver is the name of the type an expression names: without the star,
// the package and the type parameters.
func receiver(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.StarExpr:
		return receiver(x.X)
	case *ast.IndexExpr:
		return receiver(x.X)
	case *ast.IndexListExpr:
		return receiver(x.X)
	case *ast.SelectorExpr:
		return x.Sel.Name
	case *ast.Ident:
		return x.Name
	}
	return ""
}

// signature is a function as one writes a call to it: its name, its
// parameters and what it returns.
func signature(fset *token.FileSet, d *ast.FuncDecl) string {
	var b bytes.Buffer
	printer.Fprint(&b, fset, d.Type)
	return d.Name.Name + strings.Join(strings.Fields(strings.TrimPrefix(b.String(), "func")), " ")
}

// sentence is the first sentence of a comment, on one line.
func sentence(comment string) string {
	return new(doc.Package).Synopsis(comment)
}

func isEvent(name string) bool {
	return len(name) > 2 && strings.HasPrefix(name, "On") && unicode.IsUpper(rune(name[2]))
}

// apiCall is one table of a page: what it documents and the lines the
// page words itself, by the name of the member.
type apiCall struct {
	events bool
	names  []string
	// worded is the description the page gives of a member, in place of
	// the comment of the code.
	worded map[string]string
	// lines is what the page wrote, in its order: a line of no member is
	// shown at the end of the table, as it is.
	lines []member
}

// readCall reads api("A B", prop{...}, ...) or events("A"), when call is one.
func readCall(call *ast.CallExpr) (apiCall, bool) {
	fn, ok := call.Fun.(*ast.Ident)
	if !ok || (fn.Name != "api" && fn.Name != "events") || len(call.Args) == 0 {
		return apiCall{}, false
	}
	names, ok := text(call.Args[0])
	if !ok {
		return apiCall{}, false
	}
	c := apiCall{events: fn.Name == "events", names: strings.Fields(names), worded: map[string]string{}}
	for _, a := range call.Args[1:] {
		lit, ok := a.(*ast.CompositeLit)
		if !ok || len(lit.Elts) != 2 {
			continue
		}
		name, _ := text(value(lit.Elts[0]))
		desc, _ := text(value(lit.Elts[1]))
		c.worded[leading(name)] = desc
		c.lines = append(c.lines, member{name: name, doc: desc})
	}
	return c, true
}

// leading is the identifier a name of a line starts with: Variant, of
// "Variant(v)".
func leading(name string) string {
	for i, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			return name[:i]
		}
	}
	return name
}

// apiCalls is every table of the tutor, in the order of the source.
func apiCalls(src *source) []apiCall {
	var out []apiCall
	for _, file := range src.files {
		ast.Inspect(file, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if c, ok := readCall(call); ok {
					out = append(out, c)
				}
			}
			return true
		})
	}
	return out
}

// inlineEmbeds is how many methods an embedded type may have for them to be
// listed with the ones of the type that embeds it; a larger one is named,
// with its methods, and documented on a page of its own.
const inlineEmbeds = 8

// rows returns the lines of a table: the functions and the methods of the
// names of a call, of the kind the call asks for, each with the words the
// page gave it or the comment of the code.
func (l *library) rows(c apiCall) ([]member, error) {
	var out []member
	seen := map[string]bool{}
	var methods func(name string, top bool) error
	methods = func(name string, top bool) error {
		t := l.types[name]
		if t == nil {
			return fmt.Errorf("the code has no function or type %s", name)
		}
		if !top && len(t.methods) > inlineEmbeds {
			return nil
		}
		for _, m := range t.methods {
			if m.event == c.events && !seen[m.name] {
				seen[m.name] = true
				out = append(out, m)
			}
		}
		for _, e := range t.embeds {
			if l.types[e] != nil {
				if err := methods(e, false); err != nil {
					return err
				}
			}
		}
		return nil
	}
	for _, name := range c.names {
		if f, ok := l.funcs[name]; ok {
			if !c.events {
				out = append(out, f)
			}
			continue
		}
		if err := methods(name, true); err != nil {
			return nil, err
		}
	}
	for i := range out {
		if words, ok := c.worded[out[i].name]; ok {
			out[i].doc = words
		}
	}
	return out, nil
}

// generated writes the file of the tutor that holds what its tables show:
// for each name a page documents, its signature and its comment.
func (l *library) generated(calls []apiCall) ([]byte, error) {
	// A comment the pages always replace with their own words is left out.
	needDoc := map[string]bool{}
	named := map[string]bool{}
	var mark func(name string, c apiCall)
	mark = func(name string, c apiCall) {
		named[name] = true
		if f, ok := l.funcs[name]; ok {
			if _, worded := c.worded[f.name]; !worded {
				needDoc[name+"."+f.name] = true
			}
			return
		}
		t := l.types[name]
		if t == nil {
			return
		}
		for _, m := range t.methods {
			if _, worded := c.worded[m.name]; !worded {
				needDoc[name+"."+m.name] = true
			}
		}
		for _, e := range t.embeds {
			if l.types[e] != nil {
				mark(e, c)
			}
		}
	}
	for _, c := range calls {
		for _, name := range c.names {
			if _, ok := l.funcs[name]; !ok && l.types[name] == nil {
				return nil, fmt.Errorf("api: the code has no function or type %s", name)
			}
			mark(name, c)
		}
	}
	names := make([]string, 0, len(named))
	for name := range named {
		names = append(names, name)
	}
	sort.Strings(names)
	var b bytes.Buffer
	b.WriteString("//go:build js && wasm\n\n// Code generated by go run ./docs/site/indexer from the source of Sopro; DO NOT EDIT.\n\npackage main\n\n")
	b.WriteString("// apiOf is what the tables of the pages show of each function and type\n// they document: see indexer/api.go.\nvar apiOf = map[string]apiEntry{\n")
	line := func(owner string, m member) {
		doc := ""
		if needDoc[owner+"."+m.name] {
			doc = m.doc
		}
		fmt.Fprintf(&b, "{%s, %s, %s, %v},\n", strconv.Quote(m.name), strconv.Quote(m.sig), strconv.Quote(doc), m.event)
	}
	for _, name := range names {
		fmt.Fprintf(&b, "%s: {", strconv.Quote(name))
		if f, ok := l.funcs[name]; ok {
			b.WriteString("function: true, members: []member{\n")
			line(name, f)
			b.WriteString("}},\n")
			continue
		}
		t := l.types[name]
		b.WriteString("members: []member{\n")
		for _, m := range t.methods {
			line(name, m)
		}
		b.WriteString("}")
		var embeds []string
		for _, e := range t.embeds {
			if l.types[e] != nil {
				embeds = append(embeds, strconv.Quote(e))
			}
		}
		if len(embeds) > 0 {
			fmt.Fprintf(&b, ", embeds: []string{%s}", strings.Join(embeds, ", "))
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n")
	return format.Source(b.Bytes())
}

// uncovered lists the exported functions and the types with methods that no
// page documents, for the report of what the tutor lacks.
func (l *library) uncovered(calls []apiCall) []string {
	named := map[string]bool{}
	var mark func(string)
	mark = func(name string) {
		if named[name] {
			return
		}
		named[name] = true
		if t := l.types[name]; t != nil {
			for _, e := range t.embeds {
				mark(e)
			}
		}
	}
	for _, c := range calls {
		for _, name := range c.names {
			mark(name)
		}
	}
	var out []string
	for name := range l.funcs {
		if !named[name] {
			out = append(out, "func "+name)
		}
	}
	for name, t := range l.types {
		if !named[name] && ast.IsExported(name) && len(t.methods) > 0 {
			out = append(out, "type "+name+" ("+strconv.Itoa(len(t.methods))+" methods)")
		}
	}
	sort.Strings(out)
	return out
}
