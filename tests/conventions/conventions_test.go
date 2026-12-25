// Package conventions checks rules of the source that no compiler enforces.
package conventions

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// Every Mount method must be marked //go:noinline.
//
// Components are mounted through the core.Component interface. TinyGo
// dispatches an interface call through one function per method, and its
// optimizer inlines into that function every implementation that has no
// other caller. The dispatcher then holds the stack frames of all of them
// at once (10 KB when this was found), and it is on the stack once per
// level of nesting. A goroutine stack has a fixed size under TinyGo, so a
// moderately deep page overflowed it. See docs/adr/0007.
func TestMountMethodsAreNotInlined(t *testing.T) {
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()
	found := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); name == ".tools" || name == ".git" || name == "dist" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Name.Name != "Mount" || !isMount(fn.Type) {
				continue
			}
			found++
			marked := false
			if fn.Doc != nil {
				for _, c := range fn.Doc.List {
					marked = marked || c.Text == "//go:noinline"
				}
			}
			if !marked {
				rel, _ := filepath.Rel(root, path)
				t.Errorf("%s:%d: Mount needs //go:noinline on the line before it", rel, fset.Position(fn.Pos()).Line)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found < 30 {
		t.Fatalf("found only %d Mount methods: the check is not looking at the source", found)
	}
}

// isMount reports whether the signature is Mount(*Context) dom.Node.
func isMount(ft *ast.FuncType) bool {
	if len(ft.Params.List) != 1 || ft.Results == nil || len(ft.Results.List) != 1 {
		return false
	}
	star, ok := ft.Params.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	switch x := star.X.(type) {
	case *ast.Ident:
		return x.Name == "Context"
	case *ast.SelectorExpr:
		return x.Sel.Name == "Context"
	}
	return false
}
