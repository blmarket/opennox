package main

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func saveExportpkgGlobals(t *testing.T) {
	t.Helper()
	origDir := *fDir
	origMode := *fMode
	origArgs := append([]string(nil), os.Args...)
	origExit := osExit
	t.Cleanup(func() {
		*fDir = origDir
		*fMode = origMode
		os.Args = origArgs
		osExit = origExit
	})
}

func exprString(t *testing.T, e ast.Expr) string {
	t.Helper()
	var buf bytes.Buffer
	if err := format.Node(&buf, token.NewFileSet(), e); err != nil {
		t.Fatalf("format.Node(%T): %v", e, err)
	}
	return buf.String()
}

func TestDifferentialHelpersAndWriteAST(t *testing.T) {
	if got := asExportedName("fooBar"); got != "FooBar" {
		t.Fatalf("asExportedName(fooBar) = %q, want FooBar", got)
	}
	if got := asExportedName("Already"); got != "Already" {
		t.Fatalf("asExportedName(Already) = %q, want Already", got)
	}

	// isC checks: non-selector, nested selector, non-C package, C selector.
	if id, ok := isC(ast.NewIdent("C")); ok || id != nil {
		t.Fatalf("isC(Ident) = (%v, %v), want (nil, false)", id, ok)
	}
	nestedSel := &ast.SelectorExpr{
		X:   &ast.SelectorExpr{X: ast.NewIdent("a"), Sel: ast.NewIdent("b")},
		Sel: ast.NewIdent("c"),
	}
	if id, ok := isC(nestedSel); ok || id != nil {
		t.Fatalf("isC(a.b.c) = (%v, %v), want (nil, false)", id, ok)
	}
	nonC := &ast.SelectorExpr{X: ast.NewIdent("fmt"), Sel: ast.NewIdent("Println")}
	if id, ok := isC(nonC); ok || id != nil {
		t.Fatalf("isC(fmt.Println) = (%v, %v), want (nil, false)", id, ok)
	}
	cSel := &ast.SelectorExpr{X: ast.NewIdent("C"), Sel: ast.NewIdent("myFunc")}
	if id, ok := isC(cSel); !ok || id.Name != "myFunc" {
		t.Fatalf("isC(C.myFunc) = (%v, %v), want (myFunc, true)", id, ok)
	}

	// writeAST valid AST -> writes formatted source.
	dir := t.TempDir()
	okPath := filepath.Join(dir, "ok.go")
	fs := token.NewFileSet()
	validFile := &ast.File{Name: ast.NewIdent("demo")}
	if err := writeAST(okPath, fs, validFile); err != nil {
		t.Fatalf("writeAST valid: %v", err)
	}
	gotBytes, err := os.ReadFile(okPath)
	if err != nil {
		t.Fatalf("read ok.go: %v", err)
	}
	if strings.TrimSpace(string(gotBytes)) != "package demo" {
		t.Fatalf("ok.go = %q, want %q", string(gotBytes), "package demo")
	}

	// writeAST invalid AST with unsorted imports -> format.Node re-parses and fails,
	// falling back to printer.Fprint and returning a wrapped error.
	badPath := filepath.Join(dir, "bad.go")
	badFile := &ast.File{
		Name: ast.NewIdent("123 invalid"),
		Decls: []ast.Decl{
			&ast.GenDecl{
				Tok:    token.IMPORT,
				Lparen: 1,
				Specs: []ast.Spec{
					&ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: `"z"`}},
					&ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: `"a"`}},
				},
			},
		},
	}
	if err := writeAST(badPath, fs, badFile); err == nil {
		t.Fatalf("expected error from writeAST on unformattable AST")
	}
	raw, err := os.ReadFile(badPath)
	if err != nil || !strings.Contains(string(raw), "123 invalid") {
		t.Fatalf("expected fallback printer output, got %q (err=%v)", string(raw), err)
	}
}

func TestDifferentialExportModeAndEdgeCases(t *testing.T) {
	saveExportpkgGlobals(t)
	dir := t.TempDir()
	legacyDir := filepath.Join(dir, "legacy")
	if err := os.MkdirAll(legacyDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Non-.go file should be ignored by eachSrcFile.
	if err := os.WriteFile(filepath.Join(dir, "README.txt"), []byte("ignore me"), 0644); err != nil {
		t.Fatal(err)
	}

	// File with C import (with cgo doc comment + extra comment), grouped imports, single non-C import,
	// non-import GenDecl, func without doc, func with regular doc, void //export, and returning //export.
	srcFull := `// File header comment.
package sample

import (
	"fmt"
	"os"
)

import "strings"

/*
#include <stdlib.h>
*/
import "C"

var keepVar = 1

func noDoc() {}

// regularDoc does not start with export.
func regularDoc() {
	_, _ = fmt.Sprint(os.Args, strings.TrimSpace("x"))
}

//export doVoid
// extra comment
func doVoid(a, b int) {
	_ = a + b
}

//export addNums
func addNums(x int, y int) int {
	return x + y
}
`
	if err := os.WriteFile(filepath.Join(dir, "full.go"), []byte(srcFull), 0644); err != nil {
		t.Fatal(err)
	}

	// File with only import "C" (no doc comment, no //export funcs -> len(vars.Specs) == 0).
	srcOnlyC := "package sample\n\nimport \"C\"\n\nfunc helper() {}\n"
	if err := os.WriteFile(filepath.Join(dir, "onlyc.go"), []byte(srcOnlyC), 0644); err != nil {
		t.Fatal(err)
	}

	// File with neither import "C" nor //export (len(decls) == 0 -> skipped without writing).
	srcPlain := "package sample\n\nfunc plain() int { return 1 }\n"
	if err := os.WriteFile(filepath.Join(dir, "plain.go"), []byte(srcPlain), 0644); err != nil {
		t.Fatal(err)
	}

	*fDir = dir
	*fMode = "export"
	if err := run(); err != nil {
		t.Fatalf("run(export) failed: %v", err)
	}

	// Verify legacy/full.go contents.
	legFull, err := os.ReadFile(filepath.Join(legacyDir, "full.go"))
	if err != nil {
		t.Fatalf("read legacy/full.go: %v", err)
	}
	legFullStr := string(legFull)
	for _, want := range []string{
		"package legacy",
		`import "C"`,
		"DoVoid  func(a, b int)",
		"AddNums func(x int, y int) int",
		"//export doVoid",
		"DoVoid(a, b)",
		"//export addNums",
		"return AddNums(x, y)",
	} {
		if !strings.Contains(legFullStr, want) {
			t.Fatalf("legacy/full.go missing %q:\n%s", want, legFullStr)
		}
	}

	// Verify original full.go had import "C" and //export stripped.
	modFull, err := os.ReadFile(filepath.Join(dir, "full.go"))
	if err != nil {
		t.Fatalf("read modified full.go: %v", err)
	}
	if strings.Contains(string(modFull), `import "C"`) || strings.Contains(string(modFull), "//export") {
		t.Fatalf("full.go still contains C import or //export:\n%s", string(modFull))
	}

	// Verify legacy/onlyc.go exists and legacy/plain.go does NOT exist.
	if _, err := os.Stat(filepath.Join(legacyDir, "onlyc.go")); err != nil {
		t.Fatalf("expected legacy/onlyc.go: %v", err)
	}
	if _, err := os.Stat(filepath.Join(legacyDir, "plain.go")); !os.IsNotExist(err) {
		t.Fatalf("expected legacy/plain.go not to be created, err=%v", err)
	}

	// Running export a second time skips already-exported files.
	if err := run(); err != nil {
		t.Fatalf("second run(export) failed: %v", err)
	}

	// exportProcessFile error paths: missing file and syntax error.
	if err := exportProcessFile(filepath.Join(dir, "missing.go"), filepath.Join(legacyDir, "missing.go")); err == nil {
		t.Fatalf("expected error on missing source file")
	}
	badSyntax := filepath.Join(dir, "bad.go")
	if err := os.WriteFile(badSyntax, []byte("package ???"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := exportProcessFile(badSyntax, filepath.Join(legacyDir, "bad.go")); err == nil {
		t.Fatalf("expected parse error on invalid syntax")
	}

	// exportProcessAST write error on epath (missing parent dir) and write error on path (path is a dir).
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "mem.go", "package p\nimport \"C\"\n", parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	if err := exportProcessAST(filepath.Join(dir, "mem.go"), filepath.Join(dir, "no-such-dir", "mem.go"), fs, file); err == nil {
		t.Fatalf("expected write error for nonexistent epath parent dir")
	}
	file2, err := parser.ParseFile(fs, "mem2.go", "package p\nimport \"C\"\n", parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	dirAsFile := filepath.Join(dir, "adir")
	if err := os.MkdirAll(dirAsFile, 0755); err != nil {
		t.Fatal(err)
	}
	if err := exportProcessAST(dirAsFile, filepath.Join(legacyDir, "mem2.go"), fs, file2); err == nil {
		t.Fatalf("expected write error when source path is a directory")
	}
}

func TestDifferentialCCallModeAndTypeInference(t *testing.T) {
	saveExportpkgGlobals(t)

	// Thoroughly test every branch of ccallInferType.
	cases := []struct {
		expr     string
		wantExpr string
		wantType string
		wantWrap string // wrapped("v"), or "" if wrap == nil
	}{
		{"42", "42", "int", "C.int(v)"},
		{`"hello"`, `"hello"`, "string", "internCStr(v)"},
		{"3.14", "3.14", "fixme", ""},
		{"nil", "nil", "unsafe.Pointer", ""},
		{"true", "true", "bool", ""},
		{"false", "false", "bool", ""},
		{"someVar", "someVar", "fixme", ""},
		{"int32(x)", "x", "int32", ""},
		{"internCStr(s)", "s", "string", "internCStr(v)"},
		{"internWStr(w)", "w", "string", "internWStr(v)"},
		{"otherFn(x)", "otherFn(x)", "fixme", ""},
		{"a.b.c(x)", "a.b.c(x)", "fixme", ""},
		{"unsafe.Pointer(p)", "unsafe.Pointer(p)", "unsafe.Pointer", ""},
		{"C.int(x)", "x", "int", "C.int(v)"},
		{"C.uint(x)", "x", "uint", "C.uint(v)"},
		{"C.short(x)", "x", "int16", "C.short(v)"},
		{"C.ushort(x)", "x", "uint16", "C.ushort(v)"},
		{"C.char(x)", "x", "int8", "C.char(v)"},
		{"C.uchar(x)", "x", "uint8", "C.uchar(v)"},
		{"C.float(x)", "x", "float32", "C.float(v)"},
		{"C.double(x)", "x", "float64", "C.double(v)"},
		{"C.other(x)", "C.other(x)", "fixme", ""},
		{"pkg.Fn(x)", "pkg.Fn(x)", "fixme", ""},
	}
	for _, tc := range cases {
		e, err := parser.ParseExpr(tc.expr)
		if err != nil {
			t.Fatalf("ParseExpr(%q): %v", tc.expr, err)
		}
		gotE, gotT, wrap := ccallInferType(e)
		if s := exprString(t, gotE); s != tc.wantExpr {
			t.Fatalf("ccallInferType(%q) expr = %q, want %q", tc.expr, s, tc.wantExpr)
		}
		if s := exprString(t, gotT); s != tc.wantType {
			t.Fatalf("ccallInferType(%q) type = %q, want %q", tc.expr, s, tc.wantType)
		}
		if tc.wantWrap == "" {
			if wrap != nil {
				t.Fatalf("ccallInferType(%q) expected nil wrap", tc.expr)
			}
		} else {
			if wrap == nil {
				t.Fatalf("ccallInferType(%q) expected non-nil wrap", tc.expr)
			}
			if s := exprString(t, wrap(ast.NewIdent("v"))); s != tc.wantWrap {
				t.Fatalf("ccallInferType(%q) wrap(v) = %q, want %q", tc.expr, s, tc.wantWrap)
			}
		}
	}

	// End-to-end runCCall covering getters, setters, vardefs creation & reuse,
	// legacy_exports wiring, repeated C call deduplication, and skipped AST nodes.
	dir := t.TempDir()
	legacyDir := filepath.Join(dir, "legacy")
	if err := os.MkdirAll(legacyDir, 0755); err != nil {
		t.Fatal(err)
	}
	// Non-.go file in legacy/ should be skipped by eachDstFile.
	if err := os.WriteFile(filepath.Join(legacyDir, "notes.txt"), []byte("skip"), 0644); err != nil {
		t.Fatal(err)
	}

	legacyExportsSrc := `package sample

import "legacy"

func helperNotInit() {}

func init() {
	legacy.WiredFn = wiredFn
}
`
	if err := os.WriteFile(filepath.Join(dir, "legacy_exports.go"), []byte(legacyExportsSrc), 0644); err != nil {
		t.Fatal(err)
	}

	sampleSrc := `package sample

import (
	"fmt"
	"unsafe"
)

func demo(p unsafe.Pointer, s string, a int16) {
	var ptr *C.int
	var arr [4]C.int
	var val C.int
	st := C.MyStruct{}
	_, _, _, _ = ptr, arr, val, st
	C.counter++
	fmt.Println(C.int(1))
	C.alreadyDef()
	C.brandNew(1, "hi", nil, true, int32(a), internCStr(s), unsafe.Pointer(p), C.short(a))
	C.brandNew(2, "yo", nil, false, int32(a), internCStr(s), unsafe.Pointer(p), C.short(a))
	_ = C.knownVar
	_ = C.newVar
	C.knownSet = 10
	C.knownVar = 20
	C.onlySet = 30
	C.newVar = 40
}
`
	if err := os.WriteFile(filepath.Join(dir, "sample.go"), []byte(sampleSrc), 0644); err != nil {
		t.Fatal(err)
	}

	legacySampleSrc := `package legacy

import "C"

const SomeConst = 7

var (
	NotFunc  int
	WiredFn  func()
	Unwired  func()
)

func AlreadyDef() {}
func Get_knownVar() int32 { return 0 }
func Set_knownSet(v int32) {}
func Get_ignoredSig(a int) int { return a }
func Set_ignoredSig() {}
`
	if err := os.WriteFile(filepath.Join(legacyDir, "sample.go"), []byte(legacySampleSrc), 0644); err != nil {
		t.Fatal(err)
	}

	*fDir = dir
	*fMode = "ccall"
	if err := run(); err != nil {
		t.Fatalf("run(ccall) failed: %v", err)
	}

	// Verify vardefs.go was created with expected getters/setters.
	vardefs, err := os.ReadFile(filepath.Join(legacyDir, "vardefs.go"))
	if err != nil {
		t.Fatalf("read legacy/vardefs.go: %v", err)
	}
	vdStr := string(vardefs)
	for _, want := range []string{
		"func Get_newVar() int",
		"func Set_knownVar(v int32)",
		"func Set_onlySet(v int)",
		"func Set_newVar(v int)",
	} {
		if !strings.Contains(vdStr, want) {
			t.Fatalf("vardefs.go missing %q:\n%s", want, vdStr)
		}
	}

	// Verify legacy/sample.go gained BrandNew wrapper exactly once.
	legSample, err := os.ReadFile(filepath.Join(legacyDir, "sample.go"))
	if err != nil {
		t.Fatalf("read legacy/sample.go: %v", err)
	}
	if count := strings.Count(string(legSample), "func BrandNew("); count != 1 {
		t.Fatalf("expected 1 BrandNew decl in legacy/sample.go, got %d:\n%s", count, string(legSample))
	}

	// Verify legacy_exports.go wired Unwired and did not duplicate WiredFn.
	expBytes, err := os.ReadFile(filepath.Join(dir, "legacy_exports.go"))
	if err != nil {
		t.Fatalf("read legacy_exports.go: %v", err)
	}
	expStr := string(expBytes)
	if !strings.Contains(expStr, "legacy.Unwired = unwired") {
		t.Fatalf("expected legacy.Unwired = unwired in legacy_exports.go:\n%s", expStr)
	}
	if count := strings.Count(expStr, "legacy.WiredFn = wiredFn"); count != 1 {
		t.Fatalf("expected 1 WiredFn assignment, got %d", count)
	}

	// Verify sample.go rewrote C.brandNew and getters/setters.
	modSample, err := os.ReadFile(filepath.Join(dir, "sample.go"))
	if err != nil {
		t.Fatalf("read modified sample.go: %v", err)
	}
	modStr := string(modSample)
	for _, want := range []string{
		"legacy.BrandNew(",
		"legacy.Get_knownVar()",
		"legacy.Get_newVar()",
		"legacy.Set_knownSet(10)",
		"legacy.Set_knownVar(20)",
		"legacy.Set_onlySet(30)",
		"legacy.Set_newVar(40)",
	} {
		if !strings.Contains(modStr, want) {
			t.Fatalf("sample.go missing %q:\n%s", want, modStr)
		}
	}

	// Second ccall run exercises the existing vardefs.go (varsF != nil) path.
	if err := run(); err != nil {
		t.Fatalf("second run(ccall) failed: %v", err)
	}
}

func TestDifferentialMainAndErrors(t *testing.T) {
	saveExportpkgGlobals(t)

	// Unsupported mode via main() triggers stderr output and osExit(1).
	dir := t.TempDir()
	var exitCode int
	osExit = func(code int) {
		exitCode = code
	}
	os.Args = []string{"exportpkg", "-dir", dir, "-mode", "invalid"}
	main()
	if exitCode != 1 {
		t.Fatalf("main() invalid mode exitCode = %d, want 1", exitCode)
	}

	// Valid empty dir with -mode=export via main() succeeds without calling osExit.
	exitCode = 0
	os.Args = []string{"exportpkg", "-dir", dir, "-mode", "export"}
	main()
	if exitCode != 0 {
		t.Fatalf("main() export mode exitCode = %d, want 0", exitCode)
	}

	// eachSrcFile error when dir does not exist (both export and ccall modes).
	*fDir = filepath.Join(dir, "does-not-exist")
	*fMode = "export"
	if err := run(); err == nil {
		t.Fatalf("expected error for nonexistent dir in export mode")
	}
	*fMode = "ccall"
	if err := run(); err == nil {
		t.Fatalf("expected error for nonexistent dir in ccall mode")
	}

	// eachDstFile error when legacy/ subdir does not exist.
	noLegacyDir := t.TempDir()
	*fDir = noLegacyDir
	*fMode = "ccall"
	if err := run(); err == nil {
		t.Fatalf("expected error when legacy/ dir is missing")
	}

	// eachSrcAST os.Open error via dangling symlink and ParseFile error via bad syntax.
	srcErrDir := t.TempDir()
	*fDir = srcErrDir
	if err := os.Symlink(filepath.Join(srcErrDir, "nonexistent.go"), filepath.Join(srcErrDir, "broken.go")); err != nil {
		t.Fatal(err)
	}
	if err := eachSrcAST(token.NewFileSet(), func(string, *ast.File) error { return nil }); err == nil {
		t.Fatalf("expected os.Open error on dangling symlink in eachSrcAST")
	}
	_ = os.Remove(filepath.Join(srcErrDir, "broken.go"))
	if err := os.WriteFile(filepath.Join(srcErrDir, "bad.go"), []byte("package ???"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := eachSrcAST(token.NewFileSet(), func(string, *ast.File) error { return nil }); err == nil {
		t.Fatalf("expected ParseFile error on invalid syntax in eachSrcAST")
	}

	// eachDstAST os.Open error and ParseFile error.
	dstErrDir := t.TempDir()
	dstLegacy := filepath.Join(dstErrDir, "legacy")
	if err := os.MkdirAll(dstLegacy, 0755); err != nil {
		t.Fatal(err)
	}
	*fDir = dstErrDir
	if err := os.Symlink(filepath.Join(dstLegacy, "nonexistent.go"), filepath.Join(dstLegacy, "broken.go")); err != nil {
		t.Fatal(err)
	}
	if err := eachDstAST(token.NewFileSet(), func(string, *ast.File) error { return nil }); err == nil {
		t.Fatalf("expected os.Open error on dangling symlink in eachDstAST")
	}
	_ = os.Remove(filepath.Join(dstLegacy, "broken.go"))
	if err := os.WriteFile(filepath.Join(dstLegacy, "bad.go"), []byte("package ???"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := eachDstAST(token.NewFileSet(), func(string, *ast.File) error { return nil }); err == nil {
		t.Fatalf("expected ParseFile error on invalid syntax in eachDstAST")
	}

	// runCCall write error on dsts (read-only legacy file).
	roDstDir := t.TempDir()
	roDstLegacy := filepath.Join(roDstDir, "legacy")
	if err := os.MkdirAll(roDstLegacy, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(roDstDir, "legacy_exports.go"), []byte("package p\nfunc init() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(roDstDir, "a.go"), []byte("package p\nfunc f() { C.foo() }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	roLegacyFile := filepath.Join(roDstLegacy, "a.go")
	if err := os.WriteFile(roLegacyFile, []byte("package legacy\nimport \"C\"\n"), 0444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(roLegacyFile, 0644) })
	*fDir = roDstDir
	if err := runCCall(); err == nil {
		t.Fatalf("expected write error on read-only dst file in runCCall")
	}

	// runCCall write error on srcs (read-only src file, writable dst file).
	roSrcDir := t.TempDir()
	roSrcLegacy := filepath.Join(roSrcDir, "legacy")
	if err := os.MkdirAll(roSrcLegacy, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(roSrcDir, "legacy_exports.go"), []byte("package p\nfunc init() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	roSrcFile := filepath.Join(roSrcDir, "a.go")
	if err := os.WriteFile(roSrcFile, []byte("package p\nfunc f() { C.foo() }\n"), 0444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(roSrcFile, 0644) })
	if err := os.WriteFile(filepath.Join(roSrcLegacy, "a.go"), []byte("package legacy\nimport \"C\"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	*fDir = roSrcDir
	if err := runCCall(); err == nil {
		t.Fatalf("expected write error on read-only src file in runCCall")
	}
}
