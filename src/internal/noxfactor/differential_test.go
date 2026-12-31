package main

import (
	"errors"
	"go/ast"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDifferentialExternsAndReformat(t *testing.T) {
	// findExterns edge cases: comments (with & without trailing newline), no semicolon,
	// no space/tab in decl, function-like decl with (), array decl, pointer decl, no newline after ;
	src := []byte(`
// extern int commented_line;
extern ;
extern void func_decl(int x);
extern uint32_t used_var;
extern void *unused_var ;
extern int **arr1[5];
extern int tail_var;`)
	got := findExterns(src)
	require.Equal(t, []SrcDecl{
		{Name: "used_var", Src: "extern uint32_t used_var;\n"},
		{Name: "unused_var", Src: "extern void *unused_var ;\n"},
		{Name: "arr1", Src: "extern int **arr1[5];\n"},
		{Name: "tail_var", Src: "extern int tail_var;"},
	}, got)

	// Commented extern at EOF without trailing newline
	require.Empty(t, findExterns([]byte("// extern int eof_comment;")))
	// Extern without semicolon
	require.Empty(t, findExterns([]byte("extern int no_semi")))

	// removeUnusedExterns: no externs, all used, some unused
	noExt := []byte("int x = 1;\n")
	require.Equal(t, noExt, removeUnusedExterns(noExt))

	allUsed := []byte("extern int a;\nint f() { return a; }\n")
	require.Equal(t, allUsed, removeUnusedExterns(allUsed))

	mixed := []byte("extern int used;\nextern int unused;\nint f() { return used; }\n")
	require.Equal(t, "extern int used;\nint f() { return used; }\n", string(removeUnusedExterns(mixed)))

	// reformatC and reformatC2Go: missing file, unchanged, changed
	r := new(Refactorer)
	dir := t.TempDir()
	require.Error(t, r.reformatC(filepath.Join(dir, "missing.c")))
	require.Error(t, r.reformatC2Go(filepath.Join(dir, "missing.go")))

	cUnchanged := filepath.Join(dir, "same.c")
	require.NoError(t, os.WriteFile(cUnchanged, []byte("int x = 1;\n"), 0644))
	require.NoError(t, r.reformatC(cUnchanged))

	cChanged := filepath.Join(dir, "clean.c")
	require.NoError(t, os.WriteFile(cChanged, mixed, 0644))
	require.NoError(t, r.reformatC(cChanged))
	outC, err := os.ReadFile(cChanged)
	require.NoError(t, err)
	require.Equal(t, "extern int used;\nint f() { return used; }\n", string(outC))

	goChanged := filepath.Join(dir, "c2go.go")
	require.NoError(t, os.WriteFile(goChanged, []byte("package p\nextern int unused;\nfunc f() {}\n"), 0644))
	require.NoError(t, r.reformatC2Go(goChanged))
}

func TestDifferentialGoCallsAndRewrites(t *testing.T) {
	dir := t.TempDir()

	// File defining a Go function so C.myDefinedFunc() gets rewritten to myDefinedFunc()
	defPath := filepath.Join(dir, "defs.go")
	defSrc := `package p

type T struct{}
func (T) method() {}
func myDefinedFunc() {}
func mySelf() {
	mySelf()
	C.mySelf()
}
func mySelf_raw() {
	C.mySelf()
}
`
	require.NoError(t, os.WriteFile(defPath, []byte(defSrc), 0644))

	// zzz_ file with no imports block initially, triggering import insertion (both aliased and unaliased)
	zzzNoImp := filepath.Join(dir, "zzz_noimp.go")
	zzzNoImpSrc := `package p

func f(a, b, c, d, e, f2 any) {
	_ = image.Pt(1, 2)
	_ = image.Rect(0, 0, 1, 2)
	_ = memmap.PtrOff(1, 0x10)
	_ = noxflags.HasGame(0x1)
	_ = unknownIdent
	_ = NOX_MAX_WIDTH + NOX_MAX_HEIGHT
}
`
	require.NoError(t, os.WriteFile(zzzNoImp, []byte(zzzNoImpSrc), 0644))

	// zzz_ file with existing import block and all Go call, C call, flags, memmap, unsafe, libc, recv, binary, star rewrites
	zzzAll := filepath.Join(dir, "zzz_all.go")
	zzzAllSrc := `package p

import "fmt"

var globalVar int = NOX_MAX_WIDTH

type myType int

func allCalls(a, b, c, d, e, f2 any, ch chan int, s []int, m map[int]int) int {
	_ = fmt.Sprint(a)
	_ = alloc.Malloc(4)
	gameFPS()
	gameFrame()
	getMemIntPtr(1, 2)
	getMemU64Ptr(1, 2)
	mem_getU64Ptr(1, 2)
	getMemU32Ptr(1, 2)
	mem_getU32Ptr(1, 2)
	getMemU16Ptr(1, 2)
	mem_getU16Ptr(1, 2)
	getMemI16Ptr(1, 2)
	mem_getI16Ptr(1, 2)
	getMemByte(1, 2)
	mem_getU8Ptr(1, 2)
	getMemAt(1, 2)
	nox_common_gameFlags_check_40A5C0(1)
	nox_xxx_setGameFlags_40A4D0(2)
	nox_common_gameFlags_unset_40A540(4)
	nox_common_randomInt_415FA0(1, 2)
	nox_strman_loadString_40F1D0(CString("key"), 0, CString("file.c"), 10)
	nox_strman_loadString_40F1D0(otherCall("x", "y"), 0, obj.Method("z"), 10)
	nox_strman_loadString_40F1D0(nonCString("x"), 0, "plain", 10)
	nox_memfile_skip(a, 4)
	nox_memfile_read_u8(a)
	nox_memfile_read_i8(a)
	nox_memfile_read_u16(a)
	nox_memfile_read_i16(a)
	nox_memfile_read_u32(a)
	nox_memfile_read_i32(a)
	nox_xxx_gLoadImg_42F970(CString("img"))
	nox_game_SetCliDrawFunc(unsafe.Pointer(libc.FuncAddr(a)))
	setDrawFunc(0)
	setDrawFunc(a)
	nox_new_window_from_file(CString("w.wnd"), unsafe.Pointer(libc.FuncAddr(a)))
	nox_xxx_wndGetID_46B0A0(a)
	nox_xxx_wndSetWindowProc_46B300(a, b)
	nox_xxx_wndSetProc_46B2C0(a, b)
	nox_xxx_wndSetDrawFn_46B340(a, b)
	nox_gui_winSetFunc96_46B070(a, 0)
	nox_window_set_all_funcs(a, 0, unsafe.Pointer(libc.FuncAddr(b)), c)
	nox_xxx_windowDestroyMB_46C4E0(a)
	nox_xxx_wndGetChildByID_46B0C0(0, 10)
	nox_xxx_wndGetChildByID_46B0C0(a, 10)
	nox_window_call_field_93(a, 16, b, c)
	nox_window_call_field_94_fnc(a, 32, b, c, d, e)
	nox_window_call_field_94(a, 0x10, b, c)
	asWindowEvent(16, b, c)
	nox_window_set_hidden(a, 0)
	nox_window_set_hidden(a, 1)
	nox_window_set_hidden(a, 0x1)
	nox_window_set_hidden(a, b)
	wndIsShown_nox_xxx_wndIsShown_46ACC0(a)
	NewDialogWindow(a, 0, b, c, 0, 0)
	nox_xxx_setMouseBounds_430A70(1, 2, 3, 4)
	nox_xxx_drawString_43F6E0(0, a, 1, 2)
	nox_xxx_drawString_43F6E0(b, a, 1, 2)
	nox_window_setPos_46A9B0(a, 1, 2)
	nox_xxx_fileReadWrite_426AC0_file3_fread(a, 4)
	nox_xxx_fileCryptReadCrcMB_426C20(a, 4)
	nox_common_playerInfoGetByID_417040(1)
	nox_server_getFirstObject_4DA790()
	nox_server_getFirstObjectUninited_4DA870()
	nox_server_getNextObject_4DA7A0(a)
	nox_xxx_getNextUpdatable2Object_4DA850(a)
	nox_xxx_inventoryGetFirst_4E7980(a)
	nox_strman_get_lang_code()
	nox_common_randomIntMinMax_415FF0(1, 2, 3, 4)
	nox_xxx_spellNameToN_4243F0(a)
	nox_xxx_getTTByNameSpriteMB_44CFC0(CString("sp"))
	clientPlaySoundSpecial(1, 2)
	nox_xxx_aud_501960(1, a, b, c)
	nox_platform_get_ticks()
	unknownFunc(a)

	// C calls
	C.myDefinedFunc()
	C.undefinedCFunc()

	// Flags edge cases
	noxflags.HasGame()
	noxflags.HasGame(a)
	noxflags.HasGame(0xFFFFFFFFFFFFFFFFF)

	// Memmap edge cases
	memmap.PtrOff(1)
	memmap.PtrOff(1, 10)
	memmap.PtrOff(1, 0xFFFFFFFFFFFFFFFFF)
	memmap.PtrUint32(1, 0x20)

	// Unsafe / libc / recv edge cases
	_ = unsafe.Pointer()
	_ = unsafe.Pointer(a)
	_ = unsafe.Pointer(libc.FuncAddr(a))
	_ = unsafe.Sizeof(a)
	_ = libc.AsFunc(a, b)
	_ = libc.FuncAddr(a)
	getObj().setTooltipFunc(0)
	obj.SetAllFuncs(0, nil, a)

	// Binary expressions
	_ = libc.FuncAddr(a) == libc.FuncAddr(b)
	_ = libc.FuncAddr(a) != libc.FuncAddr(b)
	_ = a == true
	_ = a != true
	_ = a == b

	// Star expressions
	_ = *a
	_ = *fn(a, b)
	_ = *fn(a)
	_ = *(x)(a)
	_ = *(*int)(a)
	_ = *(*func())(a)

	// Paren CallExpr unwrap
	(unknownFunc)(a)

	// Statements & Expressions coverage
	var local int = 1
	;
	if local == 1 {
		local++
	} else {
		local--
	}
	for i := 0; i < 1; i++ {
		continue
	}
lbl:
	for k, v := range s {
		_ = k + v
		break lbl
	}
	defer func() { _ = a }()
	go func() { _ = a }()
	ch <- 1
	switch local := 1; local {
	case 1:
		_ = local
	}
	switch x := a.(type) {
	case int:
		_ = x
	}
	select {
	case ch <- 1:
		_ = 1
	default:
		_ = 2
	}
	_ = -local
	_ = s[0]
	_ = s[0:1:1]
	_ = a.(int)
	_ = map[int]int{1: 2}
	_ = []int{1, 2}
	_ = struct{ x int }{}
	var _ interface{}
	_ = genericFn[int, string](1)
	return 0
}
`
	require.NoError(t, os.WriteFile(zzzAll, []byte(zzzAllSrc), 0644))

	// Unchanged .go file and non-.go/.c/.h file and subdirectory
	unchangedGo := filepath.Join(dir, "unchanged.go")
	require.NoError(t, os.WriteFile(unchangedGo, []byte("package p\nfunc noop() {}\n"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "note.txt"), []byte("ignore"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "subdir"), 0755))

	// .h file to hit .c/.h case
	hPath := filepath.Join(dir, "hdr.h")
	require.NoError(t, os.WriteFile(hPath, []byte("extern int unused_h;\n"), 0644))

	require.NoError(t, run(dir))

	// Verify key rewrites
	outNoImp, err := os.ReadFile(zzzNoImp)
	require.NoError(t, err)
	require.Contains(t, string(outNoImp), `"image"`)
	require.Contains(t, string(outNoImp), `noxflags "github.com/opennox/opennox/v1/common/flags"`)
	require.Contains(t, string(outNoImp), `noxMaxWidth + noxMaxHeight`)

	outAll, err := os.ReadFile(zzzAll)
	require.NoError(t, err)
	sAll := string(outAll)
	require.Contains(t, sAll, "noxServer.TickRate()")
	require.Contains(t, sAll, "noxServer.Frame()")
	require.Contains(t, sAll, "memmap.PtrInt32(1, 2)")
	require.Contains(t, sAll, "strMan.GetStringInFile(")
	require.Contains(t, sAll, "a.Skip(4)")
	require.Contains(t, sAll, "a.ReadU8()")
	require.Contains(t, sAll, "a.Show()")
	require.Contains(t, sAll, "a.Hide()")
	require.Contains(t, sAll, "asWindowEvent(0x10, b, c)")
	require.Contains(t, sAll, "cgoAsFunc(*(*uint32)(a), (*func())(nil))")
	require.Contains(t, sAll, "platformTicks()")
	require.Contains(t, sAll, "myDefinedFunc()")
	require.Contains(t, sAll, "memmap.PtrUint32(1, 32)")
}

func TestDifferentialErrorsPanicsHelpersAndMain(t *testing.T) {
	r := &Refactorer{defined: map[string]struct{}{}}

	// Direct helper & edge-case coverage
	lit := intLit(42)
	require.Equal(t, token.INT, lit.Kind)
	require.Equal(t, "42", lit.Value)

	require.True(t, isZeroInt(intLit(0)))
	require.False(t, isZeroInt(ident("x")))
	require.True(t, isZero(ident("nil")))
	require.True(t, isZero(intLit(0)))
	require.False(t, isZero(strLit("0")))
	require.True(t, isOne(intLit(1)))
	require.False(t, isOne(ident("x")))

	// isFuncCall edge cases (Ident match, SelectorExpr match, non-match)
	cIdent := call("foo", ident("x"))
	gotC, ok := isFuncCall("foo", cIdent)
	require.True(t, ok)
	require.Equal(t, cIdent, gotC)
	_, ok = isFuncCall("bar", cIdent)
	require.False(t, ok)
	_, ok = isFuncCall("foo", ident("notcall"))
	require.False(t, ok)

	// Direct AST tests for unwrapFunc, visitUnsafeCall, visitBinaryExpr, visitStarExpr
	fnAddrA := callExpr(selExpr("libc", "FuncAddr"), ident("a"))
	fnAddrB := callExpr(selExpr("libc", "FuncAddr"), ident("b"))
	uPtrCall := callExpr(selExpr("unsafe", "Pointer"), fnAddrA)
	changed := false
	require.Equal(t, ident("a"), unwrapFunc(uPtrCall, &changed))
	require.True(t, changed)

	require.Equal(t, ident("a"), r.visitUnsafeCall(uPtrCall, "Pointer"))

	eqRes := r.visitBinaryExpr(&ast.BinaryExpr{X: fnAddrA, Op: token.EQL, Y: fnAddrB})
	require.Equal(t, call("cgoFuncEqual", ident("a"), ident("b")), eqRes)
	neqRes := r.visitBinaryExpr(&ast.BinaryExpr{X: fnAddrA, Op: token.NEQ, Y: fnAddrB})
	require.Equal(t, not(call("cgoFuncEqual", ident("a"), ident("b"))), neqRes)

	starParenNonPtr := &ast.StarExpr{X: callExpr(paren(ident("x")), ident("a"))}
	require.Equal(t, starParenNonPtr, r.visitStarExpr(starParenNonPtr))

	// Panic branches for unsupported AST types
	require.Panics(t, func() { r.visitDecl(&ast.BadDecl{}) })
	require.Panics(t, func() { r.visitDecl(&ast.GenDecl{Specs: []ast.Spec{nil}}) })
	require.Panics(t, func() { r.visitStmt(&ast.BadStmt{}) })
	require.Panics(t, func() { r.visitExpr(&ast.BadExpr{}) })

	// ProcessDir error paths
	require.Error(t, r.ProcessDir(filepath.Join(t.TempDir(), "missing")))

	// eg.Wait error (unreadable .go file)
	dirUnreadable := t.TempDir()
	unreadableGo := filepath.Join(dirUnreadable, "bad.go")
	require.NoError(t, os.WriteFile(unreadableGo, []byte("package p\n"), 0644))
	require.NoError(t, os.Chmod(unreadableGo, 0000))
	t.Cleanup(func() { _ = os.Chmod(unreadableGo, 0644) })
	require.Error(t, r.ProcessDir(dirUnreadable))

	// preProcessFile errors: missing file and invalid Go syntax
	require.Error(t, r.preProcessFile(filepath.Join(t.TempDir(), "missing.go")))
	dirBadSyntax := t.TempDir()
	badGo := filepath.Join(dirBadSyntax, "bad.go")
	require.NoError(t, os.WriteFile(badGo, []byte("not valid go"), 0644))
	require.Error(t, r.ProcessDir(dirBadSyntax))

	// processFile errors: missing file, invalid syntax, read-only write error via ProcessDir
	require.Error(t, r.processFile(filepath.Join(t.TempDir(), "missing.go")))
	require.Error(t, r.processFile(badGo))

	dirReadOnly := t.TempDir()
	roGo := filepath.Join(dirReadOnly, "ro.go")
	require.NoError(t, os.WriteFile(roGo, []byte("package p\nfunc f() { gameFPS() }\n"), 0444))
	t.Cleanup(func() { _ = os.Chmod(roGo, 0644) })
	require.Error(t, r.ProcessDir(dirReadOnly))

	// processFile formatNode fallback to printerFprint (success and error)
	origFormat := formatNode
	origPrint := printerFprint
	t.Cleanup(func() {
		formatNode = origFormat
		printerFprint = origPrint
	})

	dirFmt := t.TempDir()
	fmtGo := filepath.Join(dirFmt, "fmt.go")
	require.NoError(t, os.WriteFile(fmtGo, []byte("package p\nfunc f() { gameFPS() }\n"), 0644))
	formatNode = func(dst io.Writer, fset *token.FileSet, node any) error {
		return errors.New("format err")
	}
	require.NoError(t, r.processFile(fmtGo))

	require.NoError(t, os.WriteFile(fmtGo, []byte("package p\nfunc f() { gameFPS() }\n"), 0644))
	printerFprint = func(output io.Writer, fset *token.FileSet, node any) error {
		return errors.New("print err")
	}
	require.Error(t, r.processFile(fmtGo))
	formatNode = origFormat
	printerFprint = origPrint

	// main() success and error paths
	origArgs := os.Args
	origExit := osExit
	origFPath := *fPath
	t.Cleanup(func() {
		os.Args = origArgs
		osExit = origExit
		*fPath = origFPath
	})

	exitCode := 0
	osExit = func(code int) { exitCode = code }

	okDir := t.TempDir()
	os.Args = []string{"noxfactor", "-path=" + okDir}
	main()
	require.Equal(t, 0, exitCode)

	os.Args = []string{"noxfactor", "-path=" + filepath.Join(okDir, "does-not-exist")}
	main()
	require.Equal(t, 1, exitCode)
}
