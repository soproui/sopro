package main

import (
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// A method is shown when the code of an example of the page calls it.
var called = regexp.MustCompile(`[.\s]([A-Z]\w*)(\[[^\]]*\])?\(`)

// TestComponentPagesShowEveryCapability reads each page of a component and
// fails when a function or a method listed in its tables has no example: a
// capability that is only a line of a table is one nobody sees.
func TestComponentPagesShowEveryCapability(t *testing.T) {
	src, err := read(filepath.Join(".."))
	if err != nil {
		t.Fatal(err)
	}
	only := os.Getenv("SOPRO_PAGE")
	for _, p := range src.catalog.Elts {
		part := p.(*ast.CompositeLit)
		for _, e := range part.Elts[3].(*ast.CompositeLit).Elts {
			fields := map[string]ast.Expr{}
			for _, f := range e.(*ast.CompositeLit).Elts {
				if kv, ok := f.(*ast.KeyValueExpr); ok {
					fields[kv.Key.(*ast.Ident).Name] = kv.Value
				}
			}
			path, _ := text(fields["path"])
			if fields["category"] == nil || only != "" && !slices.Contains(strings.Split(only, ","), path) {
				continue
			}
			listed, shown := capabilities(t, src, fields["render"].(*ast.Ident).Name)
			var missing []string
			for _, name := range listed {
				if !shown[name] && !slices.Contains(missing, name) {
					missing = append(missing, name)
				}
			}
			if len(listed) == 0 {
				t.Errorf("%s: the page has no table of properties and methods read from the code", path)
			}
			if len(missing) > 0 {
				t.Errorf("%s: no example shows %s", path, strings.Join(missing, ", "))
			}
		}
	}
}

// capabilities returns what the tables of a page list and what the code of
// its examples calls, following the functions of the tutor the page uses.
func capabilities(t *testing.T, src *source, page string) (listed []string, shown map[string]bool) {
	shown = map[string]bool{}
	seen := map[string]bool{"main": true}
	var read func(name string)
	read = func(name string) {
		fn := src.funcs[name]
		if fn == nil || seen[name] {
			return
		}
		seen[name] = true
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				if c, ok := readCall(x); ok {
					rows, err := src.lib.rows(c)
					if err != nil {
						t.Errorf("%s: %v", page, err)
					}
					for _, m := range rows {
						listed = append(listed, m.name)
					}
					return false
				}
				// What is said about the code is not code.
				if id, ok := x.Fun.(*ast.Ident); ok && (id.Name == "prose" || id.Name == "list" || id.Name == "note") {
					return false
				}
			case *ast.BasicLit:
				if x.Kind == token.STRING {
					if s, err := strconv.Unquote(x.Value); err == nil {
						for _, m := range called.FindAllStringSubmatch(" "+s, -1) {
							shown[m[1]] = true
						}
					}
				}
			case *ast.Ident:
				if !strings.HasSuffix(x.Name, "Page") {
					read(x.Name)
				}
			}
			return true
		})
	}
	read(page)
	return listed, shown
}
