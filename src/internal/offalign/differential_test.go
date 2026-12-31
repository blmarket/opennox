package main

import (
	"bytes"
	"errors"
	"go/ast"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDifferentialCSrcHelpers(t *testing.T) {
	// indexToken: nested delimiters and unmatched cases
	require.Equal(t, 5, indexToken([]byte("a+(b))rest"), '(', ')'))
	require.Equal(t, -1, indexToken([]byte("a+(b"), '(', ')'))

	// indexTokenAll: parens, brackets, unmatched closing delimiters, found & not found
	require.Equal(t, 6, indexTokenAll([]byte("(b[1])+c"), '+'))
	require.Equal(t, -1, indexTokenAll([]byte("a)+b"), '+'))
	require.Equal(t, -1, indexTokenAll([]byte("a]+b"), '+'))
	require.Equal(t, -1, indexTokenAll([]byte("(b+c)"), '+'))
	require.Equal(t, -1, indexTokenAll([]byte("abc"), '+'))

	// splitToken: empty, single, multiple
	require.Empty(t, splitToken(nil, '+'))
	require.Equal(t, [][]byte{[]byte("a"), []byte("b"), []byte("c")}, splitToken([]byte("a+b+c"), '+'))
	require.Equal(t, [][]byte{[]byte("a"), []byte("(b+c)"), []byte("d")}, splitToken([]byte("a+(b+c)+d"), '+'))

	// unbrace: empty, no leading paren, unclosed paren, non-enclosing parens, nested parens
	require.Nil(t, unbrace([]byte("   ")))
	require.Equal(t, []byte("abc"), unbrace([]byte(" abc ")))
	require.Equal(t, []byte("(abc"), unbrace([]byte("(abc")))
	require.Equal(t, []byte("(a)+(b)"), unbrace([]byte("(a)+(b)")))
	require.Equal(t, []byte("x+1"), unbrace([]byte(" (( x+1 )) ")))
}

func TestDifferentialBlobCallsAndOffsets(t *testing.T) {
	// nextBlobCall edge cases
	_, ok := nextBlobCall([]byte("no call here"))
	require.False(t, ok)
	_, ok = nextBlobCall([]byte("getMemPtr(0x10, 4"))
	require.False(t, ok)
	_, ok = nextBlobCall([]byte("getMemPtr(0x10)"))
	require.False(t, ok)
	_, ok = nextBlobCall([]byte("getMemPtr(notnum, 4)"))
	require.False(t, ok)

	// BlobCalls with nested call
	src := []byte("x = getMemPtr(0x100, 4 + getMemByte(0x200, 8));")
	calls := BlobCalls(src)
	require.Len(t, calls, 2)
	require.Equal(t, "getMemPtr", calls[0].Name)
	require.Equal(t, uintptr(0x100), calls[0].Base)
	sum, ok := calls[0].ParseOffs()
	require.True(t, ok)
	require.Equal(t, uintptr(4), sum.Static)
	require.Equal(t, []string{"getMemByte(0x200, 8)"}, sum.Raw)
	require.Equal(t, "getMemByte", calls[1].Name)
	require.Equal(t, uintptr(0x200), calls[1].Base)

	// parseOffSum edge cases
	_, ok = parseOffSum(nil)
	require.False(t, ok)
	_, ok = parseOffSum([]byte("a + b"))
	require.False(t, ok)

	// parseOffSum combining static, static mult, var mult, duplicate mults, and raw
	sum, ok = parseOffSum([]byte("4 + 2*3 + 8*i + 8*(j+1) + foo"))
	require.True(t, ok)
	require.Equal(t, uintptr(10), sum.Static)
	require.Len(t, sum.Mult, 1)
	require.Equal(t, uintptr(8), sum.Mult[0].Static)
	require.Equal(t, "10 + 8*(1 + i + j) + foo", sum.String())

	// parseOffMult edge cases
	_, ok = parseOffMult(nil)
	require.False(t, ok)
	_, ok = parseOffMult([]byte("a*b"))
	require.False(t, ok)
	_, ok = parseOffMult([]byte("2*a*b"))
	require.False(t, ok)

	m, ok := parseOffMult([]byte("10"))
	require.True(t, ok)
	require.Equal(t, "10*1", m.String())

	m, ok = parseOffMult([]byte("10*2*(1+1)"))
	require.True(t, ok)
	require.Equal(t, uintptr(40), m.Static)
	require.True(t, m.Sum.Zero())

	m, ok = parseOffMult([]byte("4*(a+b)"))
	require.True(t, ok)
	require.Equal(t, "4*(a+b)", m.String())

	m, ok = parseOffMult([]byte("4*(1+a)"))
	require.True(t, ok)
	require.Equal(t, "4*(1 + a)", m.String())

	// BlobOffMult.String static-only non-zero sum and Replace
	mStatic := BlobOffMult{Static: 4, Sum: BlobOffSum{Static: 3}}
	require.Equal(t, "4*3", mStatic.String())

	mRep := BlobOffMult{Static: 4, Sum: BlobOffSum{Raw: []string{"x"}, Mult: []BlobOffMult{{Static: 2, Sum: BlobOffSum{Raw: []string{"y"}}}}}}
	mRep.Replace(func(s string) string { return s + "_1" })
	require.Equal(t, "4*(2*y_1 + x_1)", mRep.String())

	// Merge, FindMult, Parts, AlignedOffset
	s1 := BlobOffSum{Static: 2, Mult: []BlobOffMult{{Static: 4, Sum: BlobOffSum{Raw: []string{"a"}}}}, Raw: []string{"r1"}}
	s2 := BlobOffSum{Static: 3, Mult: []BlobOffMult{{Static: 4, Sum: BlobOffSum{Raw: []string{"b"}}}, {Static: 8, Sum: BlobOffSum{Raw: []string{"c"}}}}, Raw: []string{"r2"}}
	s1.Merge(s2)
	require.Equal(t, uintptr(5), s1.Static)
	require.Equal(t, 5, s1.Parts())

	found, rest := s1.FindMult(4)
	require.NotNil(t, found)
	require.Equal(t, uintptr(4), found.Static)
	require.Len(t, rest, 1)

	notFound, rest2 := s1.FindMult(16)
	require.Nil(t, notFound)
	require.Equal(t, s1.Mult, rest2)
}

func TestDifferentialOffsetAlignC(t *testing.T) {
	// No blob calls -> nil
	require.Nil(t, offsetAlign([]byte("int x = 1;"), 0x100, 10, 4, 2))
	// Wrong blob -> nil
	require.Nil(t, offsetAlign([]byte("getMemPtr(0x200, 12)"), 0x100, 10, 4, 2))
	// Unparseable offset -> nil
	require.Nil(t, offsetAlign([]byte("getMemPtr(0x100, a + b)"), 0x100, 10, 4, 2))
	// Out of base/size range -> nil
	require.Nil(t, offsetAlign([]byte("getMemPtr(0x100, 100)"), 0x100, 10, 4, 2))
	require.Nil(t, offsetAlign([]byte("getMemPtr(0x100, 4)"), 0x100, 10, 4, 2))

	// cnt == 0 defaults to 1
	got := offsetAlign([]byte("getMemPtr(0x100, 12)"), 0x100, 10, 4, 0)
	require.Equal(t, "getMemPtr(0x100, 10 + 2)", string(got))

	// Nested + elem mult + leftover mult + raw + idempotency
	got = offsetAlign([]byte("a = getMemBytePtr(0x1A3A, 2+getMemBytePtr(0x1A3A, 9)+8 + 2*idx + 4*other);"), 0x1A3A, 6, 2, 4)
	require.Equal(t, "a = getMemBytePtr(0x1A3A, 6 + 2*(2 + idx) + 4*other + getMemBytePtr(0x1A3A, 6 + 2*1 + 1));", string(got))
	require.Equal(t, string(got), string(offsetAlign(got, 0x1A3A, 6, 2, 4)))
}

func TestDifferentialOffsetAlignGoAndAST(t *testing.T) {
	// Invalid Go source panics
	require.Panics(t, func() {
		offsetAlignGo("bad.go", []byte("not valid go"), 0x100, 10, 4, 2)
	})

	// No memmap import -> nil
	require.Nil(t, offsetAlignGo("nomem.go", []byte("package p\nfunc f() {}\n"), 0x100, 10, 4, 2))

	// Named memmap import with no replacements -> nil
	noRepl := `package p
import memmap "example.com/other"
func f(x int) {
	memmap.Ptr(0x100)
	foo(0x100, 10)
	get().Ptr(0x100, 10)
	other.Ptr(0x100, 10)
	memmap.Ptr("str", 10)
	memmap.Ptr(0x200, 10)
	memmap.Ptr(0x100, x)
	memmap.Ptr(0x100, 999)
}
`
	require.Nil(t, offsetAlignGo("norepl.go", []byte(noRepl), 0x100, 10, 4, 2))

	// Blob literal overflow panics in Visit
	overflowBlob := `package p
import "example.com/memmap"
func f() {
	memmap.Ptr(0xFFFFFFFFFFFFFFFFF, 10)
}
`
	require.Panics(t, func() {
		offsetAlignGo("overflow.go", []byte(overflowBlob), 0x100, 10, 4, 2)
	})

	// formatNode error panics
	origFormat := formatNode
	t.Cleanup(func() { formatNode = origFormat })
	formatNode = func(dst io.Writer, fset *token.FileSet, node any) error {
		return errors.New("format boom")
	}
	require.Panics(t, func() {
		offsetAlignGo("fmt.go", []byte("package p\nimport \"example.com/memmap\"\nfunc f() { memmap.Ptr(0x100, 10) }\n"), 0x100, 10, 4, 2)
	})
	formatNode = origFormat

	// Comprehensive Go expression alignment cases
	goSrc := `package p
import "example.com/memmap"
func f(i, j int) {
	memmap.Ptr(0x100, 10)
	memmap.Ptr(0x100, 14)
	memmap.Ptr(0x100, (14))
	memmap.Ptr(0x100, (14+i))
	memmap.Ptr(0x100, (i)+14)
	memmap.Ptr(0x100, 2*7)
	memmap.Ptr(0x100, 28/2)
	memmap.Ptr(0x100, 14-i)
	memmap.Ptr(0x100, (14+j)-i)
	memmap.Ptr(0x100, (i-j)+14)
	memmap.Ptr(0x100, (i+j)+14)
	memmap.Ptr(0x100, (i+10)+4)
	memmap.Ptr(0x100, 10+(4+i))
	memmap.Ptr(0x100, (10+i)+(4+j))
	memmap.Ptr(0x100, 10+4*i)
	memmap.Ptr(0x100, 14+i*4)
	memmap.Ptr(0x100, 10+(2*2))
	memmap.Ptr(0x100, 10+(4*i))
	memmap.Ptr(0x100, 10+(4*i+4*j))
	memmap.Ptr(0x100, 10+(4*i+j))
	memmap.Ptr(0x100, 10+(j+4*i))
	memmap.Ptr(0x100, 10+(j+i))
	memmap.Ptr(0x100, 10+(i<<2))
	memmap.Ptr(0x100, 10+(2+i)*2)
	memmap.Ptr(0x100, 10+(4+i)*j)
	memmap.Ptr(0x100, 10+j*(4+i))
	memmap.Ptr(0x100, 10+8*i)
	memmap.Ptr(0x100, 10+i/2)
	memmap.Ptr(0x100, 10+999999999999999999999999)
	memmap.Ptr(0x100, 10+"a")
}
`
	out := offsetAlignGo("ok.go", []byte(goSrc), 0x100, 10, 4, 4)
	require.NotNil(t, out)
	require.Contains(t, string(out), "10+4*0+0")
	require.Contains(t, string(out), "10+4*(i+1)+0")
	require.Contains(t, string(out), "10+4*(i+j)+0")

	// cnt == 0 && n == 0 && elem == 1 (omits mul and field parts)
	simple := `package p
import "example.com/memmap"
func f() {
	memmap.Ptr(0x100, 10)
	memmap.Ptr(0x100, 10+2*2)
}
`
	outSimple := offsetAlignGo("simple.go", []byte(simple), 0x100, 10, 1, 0)
	require.NotNil(t, outSimple)
	require.Contains(t, string(outSimple), "memmap.Ptr(0x100, 10)")

	// Direct getMultExpr cases for MUL with static and additive subexpressions
	al := &offAligner{blob: 0x100, base: 10, elem: 4, cnt: 4}
	mulConst := &ast.BinaryExpr{X: astUint(2), Op: token.MUL, Y: astUint(2)}
	require.Equal(t, astUint(1), al.getMultExpr(mulConst))
	add2i := &ast.BinaryExpr{X: astUint(2), Op: token.ADD, Y: &ast.Ident{Name: "i"}}
	require.Nil(t, al.getMultExpr(&ast.BinaryExpr{X: add2i, Op: token.MUL, Y: astUint(2)}))
	add4i := &ast.BinaryExpr{X: astUint(4), Op: token.ADD, Y: &ast.Ident{Name: "i"}}
	require.Nil(t, al.getMultExpr(&ast.BinaryExpr{X: add4i, Op: token.MUL, Y: &ast.Ident{Name: "j"}}))
	add4j := &ast.BinaryExpr{X: astUint(4), Op: token.ADD, Y: &ast.Ident{Name: "j"}}
	require.Nil(t, al.getMultExpr(&ast.BinaryExpr{X: &ast.Ident{Name: "i"}, Op: token.MUL, Y: add4j}))

	// Direct staticExprGo(nil)
	v, r := staticExprGo(nil)
	require.Equal(t, uintptr(0), v)
	require.Nil(t, r)

	// astCommut panics
	require.Panics(t, func() { astCommut(token.ADD) })
	require.Panics(t, func() { astCommut(token.ADD, nil) })
}

func TestDifferentialFilesDirAndMain(t *testing.T) {
	// Parameter validation errors
	_, err := offsetAlignDir(".", 0, 1, 1, 1)
	require.Error(t, err)
	_, err = offsetAlignDir(".", 1, 0, 1, 1)
	require.Error(t, err)
	_, err = offsetAlignDir(".", 1, 1, 0, 1)
	require.Error(t, err)

	// Missing directory error in eachFileGo
	_, err = offsetAlignDir(filepath.Join(t.TempDir(), "missing"), 0x100, 10, 4, 2)
	require.Error(t, err)

	// Build a temp workspace with Go files, C files, ignored C files, hidden dir, non-matching files
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".hidden"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".hidden", "skip.go"), []byte("package p\n"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("hello"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "memmap.c"), []byte("getMemBytePtr(0x1A3A, 8)"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "unchanged.c"), []byte("int x = 1;"), 0644))
	// This C file changes on BOTH pass 1 and pass 2 of offsetAlignFile so offsetAlignFile returns ok=true
	cPath := filepath.Join(dir, "test.c")
	require.NoError(t, os.WriteFile(cPath, []byte("getMemBytePtr(0x1A3A, 6 + 4*getMemBytePtr(0x1A3A, 8))"), 0644))
	goPath := filepath.Join(dir, "test.go")
	require.NoError(t, os.WriteFile(goPath, []byte("package p\nimport \"example.com/memmap\"\nfunc f() { memmap.Ptr(0x1A3A, 8) }\n"), 0644))
	goNoChange := filepath.Join(dir, "noop.go")
	require.NoError(t, os.WriteFile(goNoChange, []byte("package p\nfunc f() {}\n"), 0644))

	n, err := offsetAlignDir(dir, 0x1A3A, 6, 2, 4)
	require.NoError(t, err)
	require.Equal(t, 2, n)

	cOut, err := os.ReadFile(cPath)
	require.NoError(t, err)
	require.Equal(t, "getMemBytePtr(0x1A3A, 6 + 4*(getMemBytePtr(0x1A3A, 6 + 2*1)))", string(cOut))

	goOut, err := os.ReadFile(goPath)
	require.NoError(t, err)
	require.Contains(t, string(goOut), "6+2*1+0")

	// eachFileGo ignore path
	var seen []string
	err = eachFileGo(dir, []string{"noop.go"}, func(p string) error {
		seen = append(seen, filepath.Base(p))
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, []string{"test.go"}, seen)

	// rewriteFile and offsetAlignFile ReadFile errors
	_, err = rewriteFile(filepath.Join(dir, "nope.go"), func(b []byte) []byte { return b })
	require.Error(t, err)
	_, err = offsetAlignFile(filepath.Join(dir, "nope.c"), 0x1A3A, 6, 2, 4)
	require.Error(t, err)

	// offsetAlignDir error from readFileListC (unreadable hidden dir skipped by eachFileGo)
	dirErrC := t.TempDir()
	unreadable := filepath.Join(dirErrC, ".secret")
	require.NoError(t, os.MkdirAll(unreadable, 0755))
	require.NoError(t, os.Chmod(unreadable, 0000))
	t.Cleanup(func() { _ = os.Chmod(unreadable, 0755) })
	_, err = offsetAlignDir(dirErrC, 0x1A3A, 6, 2, 4)
	require.Error(t, err)

	// offsetAlignDir error from offsetAlignFile (unreadable .c file)
	dirErrCFile := t.TempDir()
	badC := filepath.Join(dirErrCFile, "bad.c")
	require.NoError(t, os.WriteFile(badC, []byte("getMemBytePtr(0x1A3A, 8)"), 0644))
	require.NoError(t, os.Chmod(badC, 0000))
	t.Cleanup(func() { _ = os.Chmod(badC, 0644) })
	_, err = offsetAlignDir(dirErrCFile, 0x1A3A, 6, 2, 4)
	require.Error(t, err)

	// offsetAlignDir error from rewriteFile on unreadable .go file
	dirErrGoFile := t.TempDir()
	badGo := filepath.Join(dirErrGoFile, "bad.go")
	require.NoError(t, os.WriteFile(badGo, []byte("package p\n"), 0644))
	require.NoError(t, os.Chmod(badGo, 0000))
	t.Cleanup(func() { _ = os.Chmod(badGo, 0644) })
	_, err = offsetAlignDir(dirErrGoFile, 0x1A3A, 6, 2, 4)
	require.Error(t, err)

	// main() success (with --print) and failure (calling osExit)
	origArgs := os.Args
	origExit := osExit
	t.Cleanup(func() {
		os.Args = origArgs
		osExit = origExit
	})

	exitCode := 0
	osExit = func(code int) { exitCode = code }

	mainDir := t.TempDir()
	os.Args = []string{"offalign", "--blob=256", "--base=10", "--elem=4", "--cnt=2", "--print", "--path=" + mainDir}
	main()
	require.Equal(t, 0, exitCode)

	os.Args = []string{"offalign", "--blob=0", "--path=" + mainDir}
	main()
	require.Equal(t, 1, exitCode)

	// Sanity check bytes.Equal path in rewriteFile
	f := filepath.Join(mainDir, "same.txt")
	require.NoError(t, os.WriteFile(f, []byte("abc"), 0644))
	ok, err := rewriteFile(f, func(b []byte) []byte { return bytes.Clone(b) })
	require.NoError(t, err)
	require.False(t, ok)
}
