//go:build linux && 386

// Package golden compares deterministic OpenNox fixtures with reviewed
// routines from the pinned Nox 1.2b executable. Tests only.
package golden

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

const SHA256 = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"

//go:embed testdata/batch.S
var driver string

// RequireData skips the test before it builds fixtures or reads game assets.
func RequireData(t *testing.T) {
	t.Helper()
	if os.Getenv("NOX_DATA") == "" {
		t.Skip("NOX_DATA is not set")
	}
}

var image = sync.OnceValues(func() ([]byte, error) {
	dir := os.Getenv("NOX_DATA")
	if dir == "" {
		return nil, fmt.Errorf("set NOX_DATA to the game directory containing Game.exe")
	}
	path := filepath.Join(dir, "Game.exe")
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		path = filepath.Join(dir, "GAME.exe")
		b, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, err
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(b)); got != SHA256 {
		return nil, fmt.Errorf("wrong SHA-256 for %s: got %s, want %s", path, got, SHA256)
	}
	return b, nil
})

// StaticBytes returns a copy of the pinned image's static data at a virtual address.
func StaticBytes(t *testing.T, addr, size int) []byte {
	t.Helper()
	exe, err := image()
	if err != nil {
		t.Fatal(err)
	}
	if addr < 0x581000 || addr > 0x5d5000 || size < 0 || size > 0x5d5000-addr {
		t.Fatalf("invalid static range at %#x, size %d", addr, size)
	}
	off := addr - 0x400000
	return bytes.Clone(exe[off : off+size])
}

// Arg is a four-byte word in a packed fixture or a pointer into it.
type Arg struct {
	offset  int
	pointer bool
}

func Word(offset int) Arg { return Arg{offset, false} }
func Ptr(offset int) Arg  { return Arg{offset, true} }

type Return int

const (
	EAX Return = iota
	Void
	Offset // pointer result relative to the fixture
	LowByte
)

type Routine struct {
	VA, Size int
	Args     []Arg
	Return   Return
	// Links are fixture fields initialized with pointers to other fixture fields.
	// They are restored to offsets after the call.
	Links map[int]int
}

type outcome struct {
	Kind string
	Code int
}

func execute(t *testing.T, dir string, env []string, name string, args ...string) (outcome, []byte) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("%s timeout: %v", name, ctx.Err())
	}
	if err == nil {
		return outcome{"return", 0}, out
	}
	if e, ok := err.(*exec.ExitError); ok {
		status := e.Sys().(syscall.WaitStatus)
		if status.Signaled() {
			return outcome{"signal", int(status.Signal())}, out
		}
		if bytes.Contains(out, []byte("panic: ")) {
			return outcome{"panic", e.ExitCode()}, out
		}
		return outcome{"exit", e.ExitCode()}, out
	}
	t.Fatalf("%s: %v", name, err)
	return outcome{}, nil
}

func (r Routine) native(t *testing.T, dir string, data []byte, stride int) (outcome, []byte) {
	t.Helper()
	exe, err := image()
	if err != nil {
		t.Fatal(err)
	}
	var pre, post strings.Builder
	for field, target := range r.Links {
		fmt.Fprintf(&pre, "lea %d(%%esi),%%eax\nmov %%eax,%d(%%esi)\n", target, field)
		fmt.Fprintf(&post, "sub %%esi,%d(%%esi)\n", field)
	}
	for i := len(r.Args) - 1; i >= 0; i-- {
		a := r.Args[i]
		if a.offset < 0 || a.offset >= stride || (!a.pointer && a.offset+4 > stride) {
			t.Fatal("argument outside fixture")
		}
		op := "mov"
		if a.pointer {
			op = "lea"
		}
		fmt.Fprintf(&pre, "%s %d(%%esi),%%eax\npush %%eax\n", op, a.offset)
	}
	fmt.Fprintf(&post, "add $%d,%%esp\n", len(r.Args)*4)
	switch r.Return {
	case EAX:
	case Void:
		post.WriteString("xor %eax,%eax\n")
	case Offset:
		post.WriteString("sub %esi,%eax\n")
	case LowByte:
		post.WriteString("movzbl %al,%eax\n")
	default:
		t.Fatal("unknown return convention")
	}
	asm := strings.NewReplacer("PREPARE_ARGS", pre.String(), "FINISH_CALL", post.String()).Replace(driver)
	off := r.VA - 0x400000
	if off < 0x1000 || r.Size <= 0 || off+r.Size > 0x180216 {
		t.Fatal("routine outside .text")
	}
	for name, b := range map[string][]byte{"driver.S": []byte(asm), "routine.bin": exe[off : off+r.Size], "constants.bin": exe[0x181000:0x1d5000], "inputs.bin": data} {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	build := func(name string, args ...string) {
		if status, msg := execute(t, dir, nil, name, args...); status.Kind != "return" {
			t.Fatalf("%s %v: %s", name, status, msg)
		}
	}
	build("as", "--32", "--defsym", fmt.Sprintf("stride=%d", stride), "-o", "driver.o", "driver.S")
	build("ld", "-m", "elf_i386", fmt.Sprintf("--section-start=.original=%#x", r.VA), "--section-start=.constants=0x581000", "-o", "reference", "driver.o")
	return execute(t, dir, nil, filepath.Join(dir, "reference"))
}

// Compare runs a single batch per named subtest. The Go worker is a fresh
// invocation of the same test. Neither side can terminate the test coordinator.
func Compare[T any](t *testing.T, r Routine, cases []T, goCall func(*T) uint32) {
	t.Helper()
	stride := binary.Size(*new(T))
	if len(cases) == 0 || stride <= 0 {
		t.Fatal("empty or variable-sized fixture")
	}
	for field, target := range r.Links {
		if int(unsafe.Sizeof(cases[0])) != stride || field < 0 || field%4 != 0 || field+4 > stride || target < 0 || target >= stride {
			t.Fatal("invalid link or padded record")
		}
	}
	if dest := os.Getenv("NOX_GOLDEN_WORKER"); dest != "" {
		var out bytes.Buffer
		for i := range cases {
			base := unsafe.Pointer(&cases[i])
			for field, target := range r.Links {
				*(*uint32)(unsafe.Add(base, field)) = uint32(uintptr(base)) + uint32(target)
			}
			ret := goCall(&cases[i])
			for field := range r.Links {
				*(*uint32)(unsafe.Add(base, field)) -= uint32(uintptr(base))
			}
			if err := binary.Write(&out, binary.LittleEndian, ret); err != nil {
				t.Fatal(err)
			}
			if err := binary.Write(&out, binary.LittleEndian, cases[i]); err != nil {
				t.Fatal(err)
			}
		}
		file, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			t.Fatal(err)
		}
		_, err = file.Write(out.Bytes())
		if closeErr := file.Close(); closeErr != nil {
			t.Fatal(closeErr)
		}
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	var data bytes.Buffer
	if err := binary.Write(&data, binary.LittleEndian, cases); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	native, expected := r.native(t, dir, data.Bytes(), stride)
	dest := filepath.Join(dir, "go.bin")
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	path := strings.Split(t.Name(), "/")
	for i := range path {
		path[i] = "^" + regexp.QuoteMeta(path[i]) + "$"
	}
	goStatus, log := execute(t, "", []string{"NOX_GOLDEN_WORKER=" + dest}, self, "-test.run="+strings.Join(path, "/"))
	if native.Kind != "return" || goStatus.Kind != "return" {
		// A shared batch failure never counts as a match. Compare only isolated
		// single fixtures, and never treat a test/tool failure as a game crash.
		if len(cases) == 1 && native == goStatus && native.Kind == "signal" {
			t.Logf("%#x matched signal %d", r.VA, native.Code)
			return
		}
		t.Fatalf("%#x GAME.exe %v, Go %v; %s", r.VA, native, goStatus, log)
	}
	actual, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("Go worker: %v %s", err, log)
	}
	size := stride + 4
	if len(actual) != size*len(cases) || len(expected) != len(actual) {
		t.Fatalf("invalid output sizes: Go %d, GAME.exe %d, want %d", len(actual), len(expected), size*len(cases))
	}
	for i := range cases {
		a, b := actual[i*size:(i+1)*size], expected[i*size:(i+1)*size]
		if !bytes.Equal(a, b) {
			j := 0
			for a[j] == b[j] {
				j++
			}
			t.Fatalf("%#x case %d input %.240s: Go return %#x, GAME.exe %#x, first differing output byte %d (Go %#x, GAME.exe %#x)", r.VA, i, fmt.Sprint(cases[i]), binary.LittleEndian.Uint32(a), binary.LittleEndian.Uint32(b), j, a[j], b[j])
		}
	}
	t.Logf("%#x: %d cases", r.VA, len(cases))
}

// Words holds up to four integer arguments.
type Words [4]uint32

// Scalar compares cdecl functions with integer arguments.
func Scalar(t *testing.T, va, size, n int, cases []Words, fn func(Words) uint32) {
	t.Helper()
	r := Routine{VA: va, Size: size}
	for i := 0; i < n; i++ {
		r.Args = append(r.Args, Word(i*4))
	}
	Compare(t, r, cases, func(w *Words) uint32 { return fn(*w) })
}
