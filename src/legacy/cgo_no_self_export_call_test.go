package legacy

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"sort"
	"strings"
	"testing"
)

// TestNoCgoCallToLocalExport ensures non-test Go files in package legacy do not
// call C.<fn>(...) when <fn> is already implemented in Go with //export <fn>.
// Going Go -> C -> Go through cgo triggers runtime panics whenever a Go pointer
// is passed in and returned across the cgo boundary (e.g. "result of Go function
// ... called from cgo is unpinned Go pointer").
func TestNoCgoCallToLocalExport(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	var goFiles []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") {
			goFiles = append(goFiles, e.Name())
		}
	}
	sort.Strings(goFiles)

	fset := token.NewFileSet()
	exports := make(map[string]string) // export name -> defining file:line
	parsed := make(map[string]*ast.File, len(goFiles))

	for _, name := range goFiles {
		f, err := parser.ParseFile(fset, name, nil, parser.ParseComments)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		parsed[name] = f
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Doc == nil || fd.Recv != nil {
				continue
			}
			for _, c := range fd.Doc.List {
				if strings.HasPrefix(c.Text, "//export ") {
					exp := strings.TrimSpace(strings.TrimPrefix(c.Text, "//export "))
					exports[exp] = fset.Position(fd.Pos()).String()
				}
			}
		}
	}

	var violations []string
	for _, name := range goFiles {
		if strings.HasSuffix(name, "_test.go") || strings.HasPrefix(name, "ctest_") || name == "ctest.go" {
			continue
		}
		f := parsed[name]
		ast.Inspect(f, func(n ast.Node) bool {
			ce, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := ce.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			xid, ok := sel.X.(*ast.Ident)
			if !ok || xid.Name != "C" {
				return true
			}
			if defPos, ok := exports[sel.Sel.Name]; ok {
				pos := fset.Position(sel.Pos())
				violations = append(violations, pos.String()+": C."+sel.Sel.Name+"(...) calls local //export defined at "+defPos+"; call "+sel.Sel.Name+"(...) directly")
			}
			return true
		})
	}

	if len(violations) > 0 {
		const maxShow = 30
		shown := violations
		if len(shown) > maxShow {
			shown = shown[:maxShow]
		}
		t.Fatalf("found %d same-package C.<exported>(...) call(s) (showing up to %d):\n%s",
			len(violations), maxShow, strings.Join(shown, "\n"))
	}
}
