package blobs

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func setTempPath(t *testing.T, dir string) {
	t.Helper()
	prev := Path()
	SetPath(dir)
	t.Cleanup(func() {
		SetPath(prev)
	})
}

func writeTestFile(t *testing.T, root, rel, content string) string {
	t.Helper()
	full := filepath.Join(root, rel)
	require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
	require.NoError(t, os.WriteFile(full, []byte(content), 0o644))
	return full
}

func TestDifferentialAccess(t *testing.T) {
	var nilAddr *AddrPos
	require.True(t, nilAddr.Zero())
	require.True(t, (&AddrPos{}).Zero())
	require.False(t, (&AddrPos{Val: 1}).Zero())
	require.False(t, (&AddrPos{Pos: []token.Pos{1, 2}}).Zero())

	var nilStr *StringPos
	require.True(t, nilStr.Zero())
	require.True(t, (&StringPos{}).Zero())
	require.False(t, (&StringPos{Val: "x"}).Zero())
	require.False(t, (&StringPos{Pos: []token.Pos{1, 2}}).Zero())

	require.PanicsWithValue(t, "no name", func() {
		_ = (Access{Blob: AddrPos{Val: 0x1000}}).String()
	})
	require.PanicsWithValue(t, "no blob", func() {
		_ = (Access{Name: StringPos{Val: "getMemAt"}}).String()
	})
	require.PanicsWithValue(t, "no offset: rawExpr", func() {
		_ = (Access{
			Name: StringPos{Val: "getMemAt"},
			Blob: AddrPos{Val: 0x1000},
			Expr: StringPos{Val: "rawExpr"},
		}).String()
	})

	require.Equal(t, "getMemAt(0x1234, 0)", (Access{
		Name: StringPos{Val: "getMemAt"},
		Blob: AddrPos{Val: 0x1234},
		Off:  AddrPos{Val: 0, Pos: []token.Pos{0, 0}},
	}).String())

	require.Equal(t, "getMemAt(0x1234, 42)", (Access{
		Name: StringPos{Val: "getMemAt"},
		Blob: AddrPos{Val: 0x1234},
		Off:  AddrPos{Val: 42},
	}).String())

	require.Equal(t, "memmap.Int32(0xABCD, 16 + 4*i)", (Access{
		Name:  StringPos{Val: "memmap.Int32"},
		Blob:  AddrPos{Val: 0xABCD},
		Off:   AddrPos{Val: 16},
		Index: StringPos{Val: " 4*i "},
	}).String())

	require.Equal(t, "getMemAt(0xABCD, 16 - i)", (Access{
		Name:  StringPos{Val: "getMemAt"},
		Blob:  AddrPos{Val: 0xABCD},
		Off:   AddrPos{Val: 16},
		Index: StringPos{Val: " - i "},
	}).String())

	require.Equal(t, "getMemAt(0xABCD, + i)", (Access{
		Name:  StringPos{Val: "getMemAt"},
		Blob:  AddrPos{Val: 0xABCD},
		Index: StringPos{Val: "+ i"},
	}).String())
}

func TestDifferentialPathAndEachFile(t *testing.T) {
	dir := t.TempDir()
	setTempPath(t, dir)

	require.Equal(t, dir, Path())
	require.Equal(t, filepath.Join(dir, "a", "b.go"), Path("a", "b.go"))

	writeTestFile(t, dir, "sub/hello.txt", "hello")
	got, err := ReadFile("sub/hello.txt")
	require.NoError(t, err)
	require.Equal(t, "hello", string(got))

	_, err = ReadFile("does_not_exist.txt")
	require.Error(t, err)

	// Populate directory with excluded, non-matching, subdir, and included files.
	writeTestFile(t, dir, memmapGo1, "package p\n")
	writeTestFile(t, dir, memmapC, "/* c */\n")
	writeTestFile(t, dir, dataC, "/* data */\n")
	writeTestFile(t, dir, "vardefs.c", "/* vars */\n")
	writeTestFile(t, dir, "notes.txt", "skip\n")
	writeTestFile(t, dir, "a.c", "void a(){}\n")
	writeTestFile(t, dir, "b.go", "package p\n")

	var seen []string
	err = EachFile(func(path string) error {
		seen = append(seen, path)
		return nil
	})
	require.NoError(t, err)
	require.ElementsMatch(t, []string{"a.c", "b.go"}, seen)

	wantErr := errors.New("stop walk")
	err = EachFile(func(path string) error {
		return wantErr
	})
	require.ErrorIs(t, err, wantErr)

	// Path pointing to a regular file triggers ReadDir error (ENOTDIR, not io.EOF).
	regFile := writeTestFile(t, dir, "regular.txt", "x")
	SetPath(regFile)
	err = EachFile(func(path string) error { return nil })
	require.Error(t, err)

	// Non-existent path triggers os.Open error.
	SetPath(filepath.Join(dir, "missing_dir"))
	err = EachFile(func(path string) error { return nil })
	require.Error(t, err)
}

func TestDifferentialLangC(t *testing.T) {
	// Direct indexTokenAll edge cases.
	require.Equal(t, -1, indexTokenAll([]byte(")"), '+'))
	require.Equal(t, -1, indexTokenAll([]byte("]"), '+'))
	require.Equal(t, 6, indexTokenAll([]byte("a[1+2]+(3-4)+5"), '+'))
	require.Equal(t, 12, indexTokenAll([]byte("a[1+2]-(3-4)+5"), '+'))
	require.Equal(t, -1, indexTokenAll([]byte("a->b + c-- + d-=1 + e++ + f+=1"), '*'))
	require.Equal(t, 5, indexTokenAll([]byte("a->b + c"), '+'))
	require.Equal(t, 4, indexTokenAll([]byte("a-- - b"), '-'))
	require.Equal(t, 5, indexTokenAll([]byte("a-=1 + b"), '+'))
	require.Equal(t, 4, indexTokenAll([]byte("a++ + b"), '+'))
	require.Equal(t, 5, indexTokenAll([]byte("a+=1 - b"), '-'))

	const src = `
void test() {
	getMemAt(0x1000, + 10)
	getMemAt(0x1000, - 4 + 20)
	getMemAt(0x1000, arr[i + 1] + 8 - (x + y))
	getMemAt(0x1000, a-- + b-=1 + c++ + d+=2 + p->q + 4)
	getMemAt(0x1000, x] + 4)
	getMemAt(0x1000, unclosed
	getMemAt(not_a_number, 10)
	getMemAt(0x2000, 0)
}
`
	fs := token.NewFileSet()
	list, err := BlobAccessesC(fs, "edge.c", []byte(src))
	require.Error(t, err)
	require.Len(t, list, 6)

	require.Equal(t, uintptr(10), list[0].Off.Val)
	require.Equal(t, "", list[0].Index.Val)
	require.Equal(t, "getMemAt(0x1000, 10)", list[0].String())

	require.Equal(t, uintptr(16), list[1].Off.Val)
	require.Equal(t, "", list[1].Index.Val)
	require.Nil(t, list[1].Off.Pos)

	require.Equal(t, uintptr(8), list[2].Off.Val)
	require.Equal(t, "+ arr[i + 1] - (x + y)", list[2].Index.Val)

	require.Equal(t, uintptr(4), list[3].Off.Val)
	require.Equal(t, "+ a-- + b-=1 + c++ + d+=2 + p->q", list[3].Index.Val)

	// Unmatched ']' causes indexTokenAll to return -1, keeping entire expr as single index part.
	require.Equal(t, uintptr(0), list[4].Off.Val)
	require.Equal(t, "+ x] + 4", list[4].Index.Val)

	require.Equal(t, uintptr(0x2000), list[5].Blob.Val)
	require.Equal(t, uintptr(0), list[5].Off.Val)
	require.Equal(t, "getMemAt(0x2000, 0)", list[5].String())

	// Trailing operator with whitespace triggers defensive panic("bug!").
	require.PanicsWithValue(t, "bug!", func() {
		_, _ = BlobAccessesC(token.NewFileSet(), "bug.c", []byte(`getMemAt(0x1000, 5 + )`))
	})
}

func TestDifferentialLangGo(t *testing.T) {
	// Helper nil/short checks.
	require.Nil(t, nodePos(nil))
	vs := &blobAccessVisitor{}
	require.Nil(t, vs.newString(nil))
	require.Nil(t, vs.newStringFor(nil))
	require.Equal(t, "", resolveTokString(token.NewFileSet(), []byte("abc"), []token.Pos{1}))
	a, s := vs.getStatic(nil)
	require.Nil(t, a)
	require.Nil(t, s)

	// Parse error path.
	_, err := BlobAccessesGo(token.NewFileSet(), "bad.go", []byte("package ???"))
	require.Error(t, err)

	const src = `package main

func f(a, b, x uintptr) {
	// Ignored calls:
	foo(0x1000, 1)
	memmap.Ptr(0x1000)
	memmap.Ptr(0x1000, 1, 2)
	other.Ptr(0x1000, 1)
	a.b.Ptr(0x1000, 1)
	memmap.Ptr(x, 1)
	memmap.Ptr(0x1000+x, 1)

	// Valid accesses covering all getStatic branches:
	memmap.Ptr(0x1000, "str")
	memmap.Ptr(0x1000, 99999999999999999999999999999999)
	memmap.Ptr(0x1000, a - b)
	memmap.Ptr(0x1000, 100 - a)
	memmap.Ptr(0x1000, 100 + a - b)
	memmap.Ptr(0x1000, a + b)
	memmap.Ptr(0x1000, a + 10)
	memmap.Ptr(0x1000, 10 + a)
	memmap.Ptr(0x1000, 10 + 20)
	memmap.Ptr(0x1000, 10 + (20 + a))
	memmap.Ptr(0x1000, (10 + a) + 20)
	memmap.Ptr(0x1000, (10 + a) + (20 + b))
	memmap.Ptr(0x1000, 8 * a)
	memmap.Ptr(0x1000, x)
}
`
	fs := token.NewFileSet()
	list, err := BlobAccessesGo(fs, "good.go", []byte(src))
	require.NoError(t, err)
	require.Len(t, list, 14)

	require.Equal(t, `"str"`, list[0].Index.Val)
	require.Equal(t, uintptr(0), list[0].Off.Val)

	require.Equal(t, "99999999999999999999999999999999", list[1].Index.Val)

	require.Equal(t, "a - b", list[2].Index.Val)
	require.Equal(t, uintptr(0), list[2].Off.Val)

	require.Equal(t, uintptr(100), list[3].Off.Val)
	require.Equal(t, "- a", list[3].Index.Val)

	require.Equal(t, uintptr(100), list[4].Off.Val)
	require.Equal(t, "a - b", list[4].Index.Val)

	require.Equal(t, uintptr(0), list[5].Off.Val)
	require.Equal(t, "a + b", list[5].Index.Val)

	require.Equal(t, uintptr(10), list[6].Off.Val)
	require.Equal(t, "a", list[6].Index.Val)

	require.Equal(t, uintptr(10), list[7].Off.Val)
	require.Equal(t, "a", list[7].Index.Val)

	require.Equal(t, uintptr(30), list[8].Off.Val)
	require.Equal(t, "", list[8].Index.Val)

	// (20 + a) is wrapped in *ast.ParenExpr, so test unparenthesized chains too:
	const chainSrc = `package main
func g(a, b uintptr) {
	memmap.Ptr(0x1000, 10 + 20 + a)
	memmap.Ptr(0x1000, a + 10 + 20)
	memmap.Ptr(0x1000, 10 + a + 20)
}
`
	list2, err := BlobAccessesGo(token.NewFileSet(), "chain.go", []byte(chainSrc))
	require.NoError(t, err)
	require.Len(t, list2, 3)
	require.Equal(t, uintptr(30), list2[0].Off.Val)
	require.Equal(t, "a", list2[0].Index.Val)
	require.Equal(t, uintptr(30), list2[1].Off.Val)
	require.Equal(t, "a", list2[1].Index.Val)
	require.Equal(t, uintptr(30), list2[2].Off.Val)
	require.Equal(t, "a", list2[2].Index.Val)

	// Also cover ADD where both sides have non-zero static AND non-zero rest:
	// e.g. `10 + a` on LHS and `20 + b` on RHS without parens isn't possible by Go precedence,
	// so test getStatic directly with an *ast.BinaryExpr whose X and Y are BinaryExprs.
	const subAddSrc = `package main
func h(a, b uintptr) {
	memmap.Ptr(0x1000, 10 + a)
	memmap.Ptr(0x1000, 20 + b)
}
`
	fs3 := token.NewFileSet()
	_, err = BlobAccessesGo(fs3, "subadd.go", []byte(subAddSrc))
	require.NoError(t, err)

	// Direct BinaryExpr ADD with xr != nil && yr != nil and x != nil && y != nil, plus xr == nil && yr != nil.
	f3, err := parseBinaryAddCase()
	require.NoError(t, err)
	require.Equal(t, uintptr(30), f3.bothVal)
	require.Equal(t, "ab", f3.bothRest)
	require.Equal(t, uintptr(30), f3.rhsRestVal)
	require.Equal(t, "b", f3.rhsRest)

	// goFormat error path on invalid Go file.
	dir := t.TempDir()
	setTempPath(t, dir)
	writeTestFile(t, dir, "bad.go", "package ???\n")
	require.Error(t, goFormat("bad.go"))
}

type binaryAddResult struct {
	bothVal    uintptr
	bothRest   string
	rhsRestVal uintptr
	rhsRest    string
}

func parseBinaryAddCase() (binaryAddResult, error) {
	// Parse `package p; var _ = (10 + a) + (20 + b)` and unwrap ParenExprs to exercise ADD combining two BinaryExprs.
	const src = `package p
var _ = (10 + a) + (20 + b)
var _ = 10 + (20 + b)
`
	fs := token.NewFileSet()
	parsed, err := parser.ParseFile(fs, "p.go", []byte(src), 0)
	if err != nil {
		return binaryAddResult{}, err
	}
	vs := &blobAccessVisitor{fs: fs, file: []byte(src)}

	unwrap := func(e ast.Expr) ast.Expr {
		if p, ok := e.(*ast.ParenExpr); ok {
			return p.X
		}
		return e
	}
	getAdd := func(idx int) *ast.BinaryExpr {
		decl := parsed.Decls[idx].(*ast.GenDecl)
		spec := decl.Specs[0].(*ast.ValueSpec)
		bin := spec.Values[0].(*ast.BinaryExpr)
		return &ast.BinaryExpr{X: unwrap(bin.X), OpPos: bin.OpPos, Op: bin.Op, Y: unwrap(bin.Y)}
	}

	v1, r1 := vs.getStatic(getAdd(0))
	v2, r2 := vs.getStatic(getAdd(1))

	return binaryAddResult{
		bothVal:    v1.Val,
		bothRest:   r1.Val,
		rhsRestVal: v2.Val,
		rhsRest:    r2.Val,
	}, nil
}

func TestDifferentialRewriteAndFormat(t *testing.T) {
	dir := t.TempDir()
	setTempPath(t, dir)

	origTimeSince := timeSince
	t.Cleanup(func() { timeSince = origTimeSince })
	timeSince = func(time.Time) time.Duration { return 2 * time.Second }

	writeTestFile(t, dir, "sample.c", "void f() {\n\tgetMemAt(0x1000, 10 + 5);\n\tgetMemAt(0x1000, 20);\n}\n")
	writeTestFile(t, dir, "sample.go", "package p\n\nfunc f() {\n\tmemmap.Ptr(0x1000, 10+5)\n\tmemmap.Ptr(0x1000, 20)\n}\n")

	require.NoError(t, FormatAccesses())

	cOut, err := ReadFile("sample.c")
	require.NoError(t, err)
	require.Contains(t, string(cOut), "getMemAt(0x1000, 15)")
	require.Contains(t, string(cOut), "getMemAt(0x1000, 20)")

	goOut, err := ReadFile("sample.go")
	require.NoError(t, err)
	require.Contains(t, string(goOut), "memmap.Ptr(0x1000, 15)")

	// Second pass should be a no-op (changed == 0).
	require.NoError(t, FormatAccesses())

	// Callback error propagation.
	wantErr := errors.New("callback fail")
	err = RewriteAccess(func(a *Access) (bool, error) {
		return false, wantErr
	})
	require.ErrorIs(t, err, wantErr)

	// Error when goFormat fails after writing a rewritten .go file (empty PATH).
	t.Run("goFormatFail", func(t *testing.T) {
		d := t.TempDir()
		setTempPath(t, d)
		writeTestFile(t, d, "fmt.go", "package p\nfunc f() { memmap.Ptr(0x1000, 1+2) }\n")
		t.Setenv("PATH", t.TempDir())
		require.Error(t, FormatAccesses())
	})

	// Error when WriteFile fails on read-only file.
	t.Run("writeFileFail", func(t *testing.T) {
		d := t.TempDir()
		setTempPath(t, d)
		p := writeTestFile(t, d, "ro.c", "void f() { getMemAt(0x1000, 1 + 2); }\n")
		require.NoError(t, os.Chmod(p, 0o444))
		t.Cleanup(func() { _ = os.Chmod(p, 0o644) })
		require.Error(t, FormatAccesses())
	})

	// Error when ReadFile fails (dangling symlink with .go extension).
	t.Run("readFileFail", func(t *testing.T) {
		d := t.TempDir()
		setTempPath(t, d)
		require.NoError(t, os.Symlink(filepath.Join(d, "missing"), filepath.Join(d, "broken.go")))
		require.Error(t, FormatAccesses())
	})

	// Error when blobAccesses fails (invalid Go syntax).
	t.Run("parseFail", func(t *testing.T) {
		d := t.TempDir()
		setTempPath(t, d)
		writeTestFile(t, d, "bad.go", "package ???\n")
		require.Error(t, FormatAccesses())
	})
}

func TestDifferentialSpans(t *testing.T) {
	// Leading gap, adjacent, gap, contained duplicate, overlapping merge, unsorted, and other blob ignored.
	dir := t.TempDir()
	setTempPath(t, dir)
	writeTestFile(t, dir, "a.c", `
void f() {
	getMemAt(0x1000, 20);
	getMemAt(0x1000, 8);
	getMemAt(0x1000, 8);
	getMemAt(0x1000, 10);
	getMemAt(0x1000, 14);
	getMemAt(0x2000, 100);
}
`)
	spans, err := BlobSpans(0x1000)
	require.NoError(t, err)
	require.Equal(t, []Span{
		{Off: 0, Size: 8, Used: false},
		{Off: 8, Size: 6, Used: true},  // 8..12 merged with 10..14
		{Off: 14, Size: 4, Used: true}, // adjacent 14..18
		{Off: 18, Size: 2, Used: false},
		{Off: 20, Size: 4, Used: true},
	}, spans)

	// Starts at offset 0 -> exercises len(out) == 0 branch.
	dir2 := t.TempDir()
	setTempPath(t, dir2)
	writeTestFile(t, dir2, "b.go", "package p\nfunc f() { memmap.Ptr(0x1000, 0) }\n")
	spans2, err := BlobSpans(0x1000)
	require.NoError(t, err)
	require.Equal(t, []Span{{Off: 0, Size: 4, Used: true}}, spans2)

	// No accesses for blob -> empty result.
	spans3, err := BlobSpans(0x9999)
	require.NoError(t, err)
	require.Empty(t, spans3)

	// Error propagation from RewriteAccess.
	SetPath(filepath.Join(dir, "nonexistent"))
	_, err = BlobSpans(0x1000)
	require.Error(t, err)
}

func TestDifferentialMemmap(t *testing.T) {
	dir := t.TempDir()
	setTempPath(t, dir)

	// Missing file error.
	_, err := ReadMemmap()
	require.Error(t, err)

	// Write error when parent dir does not exist.
	emptyMap := &Mapping{pre: []byte("package nox\n")}
	require.Error(t, emptyMap.Write())

	const sample = `package nox

var vars = []struct {
	Blob uintptr
	Off  uintptr
	Size uintptr
	Name string
}{
	{0x2000, 16, 4, "varB"}, // 0x2010
	// {0x1000, 8, 4, "varDisabled"}, // VAR:custom comment
	{0x1000, 0, 4, "varA"},
}
`
	writeTestFile(t, dir, memmapGo2, sample)

	m, err := ReadMemmap()
	require.NoError(t, err)
	require.Len(t, m.Vars, 3)

	// Sorted by Blob + Off.
	require.Equal(t, Var{Blob: 0x1000, Off: 0, Size: 4, Name: "varA", Comment: "", Disabled: false}, m.Vars[0])
	require.Equal(t, Var{Blob: 0x1000, Off: 8, Size: 4, Name: "varDisabled", Comment: "VAR:custom comment", Disabled: true}, m.Vars[1])
	require.Equal(t, Var{Blob: 0x2000, Off: 16, Size: 4, Name: "varB", Comment: "", Disabled: false}, m.Vars[2])

	require.NoError(t, m.Write())

	m2, err := ReadMemmap()
	require.NoError(t, err)
	require.Equal(t, m.Vars, m2.Vars)

	raw, err := ReadFile(memmapGo2)
	require.NoError(t, err)
	require.Contains(t, string(raw), "// 0x1000")
	require.Contains(t, string(raw), "// VAR:custom comment")

	// goFormat error on Write.
	badMap := &Mapping{pre: []byte("package ???\n")}
	require.Error(t, badMap.Write())

	// Parse error cases in ReadMemmap.
	parseErrCases := []struct {
		name string
		line string
	}{
		{"blobOverflow", "\t{0xFFFFFFFFFFFFFFFF1, 0, 4, \"a\"},\n"},
		{"offOverflow", "\t{0x1000, 999999999999999999999999, 4, \"a\"},\n"},
		{"sizeOverflow", "\t{0x1000, 0, 999999999999999999999999, \"a\"},\n"},
		{"badQuote", "\t{0x1000, 0, 4, \"\\xZZ\"},\n"},
	}
	for _, tc := range parseErrCases {
		t.Run(tc.name, func(t *testing.T) {
			d := t.TempDir()
			setTempPath(t, d)
			writeTestFile(t, d, memmapGo2, "package nox\n"+tc.line)
			_, err := ReadMemmap()
			require.Error(t, err)
		})
	}
}

func makeValidBlobFixture(t *testing.T, dir string, withData bool) {
	t.Helper()

	writeTestFile(t, dir, memmapGo1, `package legacy

/*
extern unsigned char byte_1000[24];
extern unsigned char byte_2000[8];
*/
import "C"

func init() {
	memmap.RegisterBlobData(0x1000, "byte_1000", unsafe.Slice((*byte)(unsafe.Pointer(&C.byte_1000[0])), int(unsafe.Sizeof(C.byte_1000))))
	memmap.RegisterBlobData(0x2000, "byte_2000", unsafe.Slice((*byte)(unsafe.Pointer(&C.byte_2000[0])), int(unsafe.Sizeof(C.byte_2000))))
}
`)

	writeTestFile(t, dir, memmapGo2, `package nox

func init() {
	memmap.RegisterBlob(0x1000, "byte_1000", 24)
	memmap.RegisterBlob(0x2000, "byte_2000", 8)
}

var vars = []struct {
	Blob uintptr
	Off  uintptr
	Size uintptr
	Name string
}{
	{0x1000, 0, 4, "leftVar"},  // 0x1000
	{0x1000, 8, 4, "gapVar"},   // 0x1008
	{0x1000, 16, 4, "rightVar"}, // 0x1010
	{0x2000, 0, 4, "otherVar"}, // 0x2000
}
`)

	writeTestFile(t, dir, memmapC, `#include "memmap.h"

extern unsigned char byte_1000[24];
extern unsigned char byte_2000[8];

void* getMem(unsigned int addr, unsigned int off, unsigned int size) {
	switch (addr) {
	case 0x1000:
		if (off+size <= sizeof(byte_1000))
			return &byte_1000[off];
	case 0x2000:
		if (off+size <= sizeof(byte_2000))
			return &byte_2000[off];
	}
	return 0;
}
`)

	dataVal := "0"
	if withData {
		var parts []string
		for i := 0; i < 24; i++ {
			if i == 0 {
				parts = append(parts, "0x00u")
			} else {
				parts = append(parts, "0x01")
			}
		}
		// Include trailing comma to cover trailing empty token in parseBytes.
		dataVal = strings.Join(parts, ", ") + ","
	}
	writeTestFile(t, dir, dataC, `// data header

unsigned char byte_1000[24] = {`+dataVal+`};
unsigned char byte_2000[8] = {0};

// data footer
`)
}

func TestDifferentialBlobs(t *testing.T) {
	// Get priority across all 6 internal slices + Update + Add.
	var b Blobs
	require.Nil(t, b.Get(0x1))
	b.mapc.blobs2 = []Blob{{Blob: 0x6}}
	require.Equal(t, uintptr(0x6), b.Get(0x6).Blob)
	b.mapg1.blobs2 = []Blob{{Blob: 0x5}}
	require.Equal(t, uintptr(0x5), b.Get(0x5).Blob)
	b.mapc.blobs1 = []Blob{{Blob: 0x4, Size: 4}}
	require.Equal(t, uintptr(0x4), b.Get(0x4).Blob)
	b.mapg2.blobs = []Blob{{Blob: 0x3, Size: 3}}
	require.Equal(t, uintptr(0x3), b.Get(0x3).Blob)
	b.mapg1.blobs1 = []Blob{{Blob: 0x2, Size: 2}}
	require.Equal(t, uintptr(0x2), b.Get(0x2).Blob)
	b.data.blobs = []Blob{{Blob: 0x1, Size: 1, Data: []byte{7}}}
	require.Equal(t, uintptr(0x1), b.Get(0x1).Blob)

	b.Add(Blob{Blob: 0x99, Size: 10, Data: []byte{1, 2}})
	require.Equal(t, uintptr(10), b.Get(0x99).Size)
	b.Update(Blob{Blob: 0x99, Size: 20, Data: []byte{3, 4}})
	require.Equal(t, uintptr(20), b.Get(0x99).Size)

	// Full ReadBlobs -> Write -> ReadBlobs round-trip (with >20 bytes data + zero data).
	dir := t.TempDir()
	setTempPath(t, dir)
	makeValidBlobFixture(t, dir, true)

	bl, err := ReadBlobs()
	require.NoError(t, err)
	b1 := bl.Get(0x1000)
	require.NotNil(t, b1)
	require.Equal(t, uintptr(24), b1.Size)
	require.Len(t, b1.Data, 24)
	require.Equal(t, byte(0), b1.Data[0])
	require.Equal(t, byte(1), b1.Data[23])

	b2 := bl.Get(0x2000)
	require.NotNil(t, b2)
	require.Equal(t, uintptr(8), b2.Size)
	require.Nil(t, b2.Data)

	require.NoError(t, bl.Write())

	bl2, err := ReadBlobs()
	require.NoError(t, err)
	require.Equal(t, bl.Get(0x1000), bl2.Get(0x1000))
	require.Equal(t, bl.Get(0x2000), bl2.Get(0x2000))

	// ReadBlobs error at each of the 4 files.
	for _, remove := range []string{memmapGo1, memmapGo2, memmapC, dataC} {
		t.Run("missing_"+remove, func(t *testing.T) {
			d := t.TempDir()
			setTempPath(t, d)
			makeValidBlobFixture(t, d, false)
			require.NoError(t, os.Remove(filepath.Join(d, remove)))
			_, err := ReadBlobs()
			require.Error(t, err)
		})
	}

	// Write error at each of the 4 files (including goFormat failure for Go files).
	for _, tc := range []struct {
		name  string
		setup func(d string, bl *Blobs)
	}{
		{
			name: "writeMemmapGo1_writeFail",
			setup: func(d string, bl *Blobs) {
				require.NoError(t, os.Remove(filepath.Join(d, memmapGo1)))
				require.NoError(t, os.Mkdir(filepath.Join(d, memmapGo1), 0o755))
			},
		},
		{
			name: "writeMemmapGo1_fmtFail",
			setup: func(d string, bl *Blobs) {
				bl.mapg1.pre = []byte("package ???\n")
			},
		},
		{
			name: "writeMemmapGo2_writeFail",
			setup: func(d string, bl *Blobs) {
				require.NoError(t, os.Remove(filepath.Join(d, memmapGo2)))
				require.NoError(t, os.Mkdir(filepath.Join(d, memmapGo2), 0o755))
			},
		},
		{
			name: "writeMemmapGo2_fmtFail",
			setup: func(d string, bl *Blobs) {
				bl.mapg2.pre = []byte("package ???\n")
			},
		},
		{
			name: "writeMemmapC_writeFail",
			setup: func(d string, bl *Blobs) {
				require.NoError(t, os.Remove(filepath.Join(d, memmapC)))
				require.NoError(t, os.Mkdir(filepath.Join(d, memmapC), 0o755))
			},
		},
		{
			name: "writeData_writeFail",
			setup: func(d string, bl *Blobs) {
				require.NoError(t, os.Remove(filepath.Join(d, dataC)))
				require.NoError(t, os.Mkdir(filepath.Join(d, dataC), 0o755))
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := t.TempDir()
			setTempPath(t, d)
			makeValidBlobFixture(t, d, false)
			bl, err := ReadBlobs()
			require.NoError(t, err)
			tc.setup(d, bl)
			require.Error(t, bl.Write())
		})
	}

	// Parse error cases for readMemmapC.
	for _, tc := range []struct {
		name    string
		content string
	}{
		{"extBlobOverflow", "extern unsigned char byte_FFFFFFFFFFFFFFFF1[4];\n"},
		{"extSizeOverflow", "extern unsigned char byte_1000[99999999999999999999999];\n"},
		{"caseBlobOverflow", "\tcase 0xFFFFFFFFFFFFFFFF1:\n\t\tif (off+size <= sizeof(byte_1000))\n\t\t\treturn &byte_1000[off];\n"},
		{"caseMismatch", "\tcase 0x1000:\n\t\tif (off+size <= sizeof(byte_2000))\n\t\t\treturn &byte_1000[off];\n"},
	} {
		t.Run("mapC_"+tc.name, func(t *testing.T) {
			d := t.TempDir()
			setTempPath(t, d)
			writeTestFile(t, d, memmapC, tc.content)
			var b Blobs
			require.Error(t, b.readMemmapC())
		})
	}

	// Parse error cases for readMemmapGo1.
	for _, tc := range []struct {
		name    string
		content string
	}{
		{"extBlobOverflow", "extern unsigned char byte_FFFFFFFFFFFFFFFF1[4];\n"},
		{"extSizeOverflow", "extern unsigned char byte_1000[99999999999999999999999];\n"},
		{"regBlobOverflow", "\tmemmap.RegisterBlobData(0xFFFFFFFFFFFFFFFF1, \"byte_1000\", unsafe.Slice((*byte)(unsafe.Pointer(&C.byte_1000[0])), int(unsafe.Sizeof(C.byte_1000))))\n"},
		{"regMismatch", "\tmemmap.RegisterBlobData(0x1000, \"byte_2000\", unsafe.Slice((*byte)(unsafe.Pointer(&C.byte_1000[0])), int(unsafe.Sizeof(C.byte_1000))))\n"},
	} {
		t.Run("mapG1_"+tc.name, func(t *testing.T) {
			d := t.TempDir()
			setTempPath(t, d)
			writeTestFile(t, d, memmapGo1, tc.content)
			var b Blobs
			require.Error(t, b.readMemmapGo1())
		})
	}

	// Parse error cases for readMemmapGo2.
	for _, tc := range []struct {
		name    string
		content string
	}{
		{"blob1Overflow", "\tmemmap.RegisterBlob(0xFFFFFFFFFFFFFFFF1, \"byte_1000\", 4)\n"},
		{"blob2Overflow", "\tmemmap.RegisterBlob(0x1000, \"byte_FFFFFFFFFFFFFFFF1\", 4)\n"},
		{"mismatch", "\tmemmap.RegisterBlob(0x1000, \"byte_2000\", 4)\n"},
		{"sizeOverflow", "\tmemmap.RegisterBlob(0x1000, \"byte_1000\", 99999999999999999999999)\n"},
	} {
		t.Run("mapG2_"+tc.name, func(t *testing.T) {
			d := t.TempDir()
			setTempPath(t, d)
			writeTestFile(t, d, memmapGo2, tc.content)
			var b Blobs
			require.Error(t, b.readMemmapGo2())
		})
	}

	// Parse error and truncation edge cases for readData / parseBytes.
	for _, tc := range []struct {
		name    string
		content string
		wantErr bool
	}{
		{"blobOverflow", "unsigned char byte_FFFFFFFFFFFFFFFF1[4] = {0};\n", true},
		{"sizeOverflow", "unsigned char byte_1000[99999999999999999999999] = {0};\n", true},
		{"noLBrace", "unsigned char byte_1000[4] = ", false},
		{"noRBrace", "unsigned char byte_1000[4] = {1, 2", false},
		{"noSemi", "unsigned char byte_1000[4] = {1, 2}", false},
		{"emptyBraces", "unsigned char byte_1000[4] = {};\n", false},
		{"trailingCommaSpace", "unsigned char byte_1000[4] = {1, 2, };\n", false},
		{"badByte", "unsigned char byte_1000[4] = {256};\n", true},
	} {
		t.Run("dataC_"+tc.name, func(t *testing.T) {
			d := t.TempDir()
			setTempPath(t, d)
			writeTestFile(t, d, dataC, tc.content)
			var b Blobs
			err := b.readData()
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDifferentialSplitBlob(t *testing.T) {
	// Happy path: with initialized Data, non-zero gap, rightSize > 0, and C + Go source files.
	t.Run("withDataAndGap", func(t *testing.T) {
		dir := t.TempDir()
		setTempPath(t, dir)
		makeValidBlobFixture(t, dir, true)

		writeTestFile(t, dir, "use.c", `void f() {
	getMemAt(0x1000, 4);
	getMemAt(0x1000, 16);
	getMemAt(0x2000, 4);
}
`)
		writeTestFile(t, dir, "use.go", `package p

func f() {
	memmap.Ptr(0x1000, 4)
	memmap.Ptr(0x1000, 16)
	memmap.Ptr(0x2000, 4)
}
`)

		require.NoError(t, SplitBlob(0x1000, 8, 4))

		bl, err := ReadBlobs()
		require.NoError(t, err)
		left := bl.Get(0x1000)
		require.NotNil(t, left)
		require.Equal(t, uintptr(8), left.Size)
		require.Len(t, left.Data, 8)

		right := bl.Get(0x100C)
		require.NotNil(t, right)
		require.Equal(t, uintptr(12), right.Size)
		require.Len(t, right.Data, 12)

		m, err := ReadMemmap()
		require.NoError(t, err)
		require.Contains(t, m.Vars, Var{Blob: 0x1000, Off: 0, Size: 4, Name: "leftVar"})
		require.Contains(t, m.Vars, Var{Blob: 0x1008, Off: 0, Size: 4, Name: "gapVar"})
		require.Contains(t, m.Vars, Var{Blob: 0x100C, Off: 4, Size: 4, Name: "rightVar"})
		require.Contains(t, m.Vars, Var{Blob: 0x2000, Off: 0, Size: 4, Name: "otherVar"})

		cData, err := ReadFile("use.c")
		require.NoError(t, err)
		require.Contains(t, string(cData), "getMemAt(0x1000, 4)")
		require.Contains(t, string(cData), "getMemAt(0x100C, 4)")
		require.Contains(t, string(cData), "getMemAt(0x2000, 4)")

		goData, err := ReadFile("use.go")
		require.NoError(t, err)
		require.Contains(t, string(goData), "memmap.Ptr(0x1000, 4)")
		require.Contains(t, string(goData), "memmap.Ptr(0x100C, 4)")
		require.Contains(t, string(goData), "memmap.Ptr(0x2000, 4)")
	})

	// Happy path: zero data (Data == nil) and rightSize == 0 (tail removed).
	t.Run("nilDataZeroRightSize", func(t *testing.T) {
		dir := t.TempDir()
		setTempPath(t, dir)
		makeValidBlobFixture(t, dir, false)

		require.NoError(t, SplitBlob(0x1000, 8, 16))
		bl, err := ReadBlobs()
		require.NoError(t, err)
		require.Equal(t, uintptr(8), bl.Get(0x1000).Size)
		require.Nil(t, bl.Get(0x1018))
	})

	// Error: ReadBlobs fails.
	t.Run("readBlobsErr", func(t *testing.T) {
		setTempPath(t, t.TempDir())
		require.Error(t, SplitBlob(0x1000, 8, 0))
	})

	// Error: blob not found.
	t.Run("notFound", func(t *testing.T) {
		dir := t.TempDir()
		setTempPath(t, dir)
		makeValidBlobFixture(t, dir, false)
		err := SplitBlob(0xDEAD, 8, 0)
		require.ErrorContains(t, err, "old blob not found")
	})

	// Error: bl.Write() fails (read-only memmap.go).
	t.Run("blobsWriteErr", func(t *testing.T) {
		dir := t.TempDir()
		setTempPath(t, dir)
		makeValidBlobFixture(t, dir, false)
		p := filepath.Join(dir, memmapGo1)
		require.NoError(t, os.Chmod(p, 0o444))
		t.Cleanup(func() { _ = os.Chmod(p, 0o644) })
		require.Error(t, SplitBlob(0x1000, 8, 0))
	})

	// Error: ReadMemmap() fails after bl.Write() succeeds.
	t.Run("readMemmapErr", func(t *testing.T) {
		dir := t.TempDir()
		setTempPath(t, dir)
		makeValidBlobFixture(t, dir, false)
		writeTestFile(t, dir, memmapGo2, `package nox

func init() {
	memmap.RegisterBlob(0x1000, "byte_1000", 24)
}

var vars = []struct {
	Blob uintptr
	Off  uintptr
	Size uintptr
	Name string
}{
	{0xFFFFFFFFFFFFFFFF1, 0, 4, "overflow"},
}
`)
		require.Error(t, SplitBlob(0x1000, 8, 0))
	})

	// Error: mapping starts in left blob and crosses into gap.
	t.Run("mappingCrossesGapStart", func(t *testing.T) {
		dir := t.TempDir()
		setTempPath(t, dir)
		makeValidBlobFixture(t, dir, false)
		// leftVar is at 0..4; splitting at off=2 crosses it.
		err := SplitBlob(0x1000, 2, 4)
		require.ErrorContains(t, err, "not aligned with the gap")
	})

	// Error: mapping starts in gap and crosses into right blob.
	t.Run("mappingCrossesGapEnd", func(t *testing.T) {
		dir := t.TempDir()
		setTempPath(t, dir)
		makeValidBlobFixture(t, dir, false)
		// gapVar is at 8..12; gap 8..10 crosses it.
		err := SplitBlob(0x1000, 8, 2)
		require.ErrorContains(t, err, "not aligned with the gap")
	})

	// Error: m.Write() fails (via goFormat) after bl.Write() and ReadMemmap() succeed.
	t.Run("memmapWriteErr", func(t *testing.T) {
		dir := t.TempDir()
		setTempPath(t, dir)
		makeValidBlobFixture(t, dir, false)
		// Valid Go for bl.Write()'s gofmt, but ReadMemmap moves varA into the raw string
		// where its comment's backtick breaks Go syntax during m.Write().
		writeTestFile(t, dir, memmapGo2, "package nox\n\nfunc init() {\n\tmemmap.RegisterBlob(0x1000, \"byte_1000\", 24)\n}\n\nvar x = []struct {\n\ta, b, c uintptr\n\td       string\n}{\n\t{0x1000, 0, 4, \"a\"}, // VAR:close`\n}\n\nconst s = `\n\t{0x1000, 16, 4, \"b\"},\n`\n")
		require.Error(t, SplitBlob(0x1000, 8, 4))
	})

	// Error: source access inside the removed gap.
	t.Run("accessInGap", func(t *testing.T) {
		dir := t.TempDir()
		setTempPath(t, dir)
		makeValidBlobFixture(t, dir, false)
		writeTestFile(t, dir, "gap.c", "void f() { getMemAt(0x1000, 10); }\n")
		err := SplitBlob(0x1000, 8, 4)
		require.ErrorContains(t, err, "inside the gap")
	})
}
