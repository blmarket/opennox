//go:build linux && 386

package golden

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"os/exec"
	"regexp"
	"runtime/debug"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Timeout bounds each side of a machine comparison.
var Timeout = 20 * time.Second

func runWithInput(t testing.TB, dir, name string, input []byte, env []string, args ...string) ([]byte, outcome) {
	out, _, st := runWithLogs(t, dir, name, input, env, args...)
	return out, st
}

func runWithLogs(t testing.TB, dir, name string, input []byte, env []string, args ...string) ([]byte, []byte, outcome) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdin = bytes.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		return stdout.Bytes(), stderr.Bytes(), outcome{"timeout", 0}
	}
	if err == nil {
		return stdout.Bytes(), stderr.Bytes(), outcome{"return", 0}
	}
	if e, ok := err.(*exec.ExitError); ok {
		st := e.Sys().(syscall.WaitStatus)
		if st.Signaled() {
			return stdout.Bytes(), stderr.Bytes(), outcome{"signal", int(st.Signal())}
		}
		return stdout.Bytes(), stderr.Bytes(), outcome{"exit", e.ExitCode()}
	}
	t.Fatalf("%s: %v: %s", name, err, stderr.Bytes())
	return nil, nil, outcome{}
}

// MapArena maps the fixture arena at its fixed address in this process.
func MapArena() error {
	const mapFixedNoReplace = 0x100000
	addr, _, errno := syscall.Syscall6(syscall.SYS_MMAP2, ArenaBase, ArenaSize,
		syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS|mapFixedNoReplace, ^uintptr(0), 0)
	if errno != 0 {
		maps, _ := os.ReadFile("/proc/self/maps")
		var used []string
		for _, l := range strings.Split(string(maps), "\n") {
			if f := strings.Fields(l); len(f) > 0 && f[0] < "f0000000" {
				used = append(used, f[0])
			}
		}
		return fmt.Errorf("map arena at %#x: %v; mapped: %s", ArenaBase, errno, strings.Join(used, " "))
	}
	if addr != ArenaBase {
		return fmt.Errorf("arena mapped at %#x, want %#x", addr, ArenaBase)
	}
	return nil
}

// Arena returns the arena bytes in the Go worker.
func Arena() []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(uintptr(ArenaBase))), ArenaSize)
}

// GoCall is one call made by a program on the Go side.
type GoCall struct {
	Args     []uint32
	ECX, EDX uint32
	// Results.
	EAX, RetEDX uint32
	ST0         float64
}

// GoSide executes programs against OpenNox in the worker process.
type GoSide struct {
	// Funcs maps original routine addresses to OpenNox counterparts.
	Funcs map[uint32]func(*GoCall)
	// Globals maps original global addresses to OpenNox storage that is
	// not part of a registered memmap blob.
	Globals []Global
}

// Global binds an original address range to OpenNox memory.
type Global struct {
	Addr uint32
	Data []byte
}

// Var binds a Go variable to an original address.
func Var[T any](addr uint32, p *T) Global {
	return Global{Addr: addr, Data: unsafe.Slice((*byte)(unsafe.Pointer(p)), unsafe.Sizeof(*p))}
}

// region returns the OpenNox storage containing addr, up to n bytes.
// Bound Go variables take precedence over memmap blobs.
func (g *GoSide) region(addr, n uint32) ([]byte, error) {
	if addr >= ArenaBase && uint64(addr) < ArenaBase+ArenaSize {
		end := min(uint64(addr)+uint64(n), ArenaBase+ArenaSize)
		return Arena()[addr-ArenaBase : uint32(end)-ArenaBase], nil
	}
	for _, v := range g.Globals {
		if addr >= v.Addr && uint64(addr) < uint64(v.Addr)+uint64(len(v.Data)) {
			d := v.Data[addr-v.Addr:]
			return d[:min(uint32(len(d)), n)], nil
		}
	}
	// A blob range must not hide a bound variable that starts inside it.
	limit := n
	for _, v := range g.Globals {
		if v.Addr > addr && v.Addr-addr < limit {
			limit = v.Addr - addr
		}
	}
	if b := memmap.BlobByAddr(uintptr(addr)); b != nil && len(b.Data) != 0 {
		d := b.Data[uintptr(addr)-b.Addr:]
		return d[:min(uint32(len(d)), limit)], nil
	}
	return nil, fmt.Errorf("no OpenNox storage for original address %#x", addr)
}

// access applies fn to consecutive storage segments covering addr..addr+n.
func (g *GoSide) access(addr, n uint32, fn func(seg []byte, off int)) error {
	for off := uint32(0); off < n; {
		seg, err := g.region(addr+off, n-off)
		if err != nil {
			return err
		}
		if len(seg) == 0 {
			return fmt.Errorf("empty OpenNox storage at %#x", addr+off)
		}
		fn(seg, int(off))
		off += uint32(len(seg))
	}
	return nil
}

// Exec runs an encoded program and returns a trace in the driver format.
func (g *GoSide) Exec(prog []byte) (out []byte) {
	w := func(v ...uint32) {
		for _, x := range v {
			out = binary.LittleEndian.AppendUint32(out, x)
		}
	}
	fail := func(format string, args ...any) []byte {
		msg := fmt.Sprintf(format, args...)
		w(recPanic, uint32(len(msg)))
		out = append(out, msg...)
		for len(out)%4 != 0 {
			out = append(out, 0)
		}
		return out
	}
	u32 := func() uint32 {
		v := binary.LittleEndian.Uint32(prog)
		prog = prog[4:]
		return v
	}
	var lastEAX uint32
	var regs [16]uint32
	for len(prog) >= 4 {
		switch u32() {
		case cmdWrite:
			addr, n := u32(), u32()
			data := prog[:n]
			if err := g.access(addr, n, func(seg []byte, off int) { copy(seg, data[off:]) }); err != nil {
				return fail("%v", err)
			}
			prog = prog[(n+3)&^3:]
		case cmdFill:
			addr, n, b := u32(), u32(), u32()
			if err := g.access(addr, n, func(seg []byte, _ int) {
				for i := range seg {
					seg[i] = byte(b)
				}
			}); err != nil {
				return fail("%v", err)
			}
		case cmdMark:
			w(cmdMark, u32())
		case cmdCopy:
			dst, src, n := u32(), u32(), u32()
			buf := make([]byte, n)
			if err := g.access(src, n, func(seg []byte, off int) { copy(buf[off:], seg) }); err != nil {
				return fail("%v", err)
			}
			if err := g.access(dst, n, func(seg []byte, off int) { copy(seg, buf[off:]) }); err != nil {
				return fail("%v", err)
			}
		case cmdSaveRet:
			slot := u32() & 15
			regs[slot] = lastEAX
		case cmdReadReg:
			slot, off, n := u32()&15, u32(), u32()
			base := regs[slot] + off
			src := make([]byte, n)
			copy(src, unsafe.Slice((*byte)(unsafe.Pointer(uintptr(base))), n))
			w(cmdRead, n)
			out = append(out, src...)
			for len(out)%4 != 0 {
				out = append(out, 0)
			}
		case cmdWriteReg:
			slot, off, n := u32()&15, u32(), u32()
			data := prog[:n]
			base := regs[slot] + off
			copy(unsafe.Slice((*byte)(unsafe.Pointer(uintptr(base))), n), data)
			prog = prog[(n+3)&^3:]
		case cmdRead:
			addr, n := u32(), u32()
			src := make([]byte, n)
			if err := g.access(addr, n, func(seg []byte, off int) { copy(src[off:], seg) }); err != nil {
				return fail("%v", err)
			}
			w(cmdRead, n)
			out = append(out, src...)
			for len(out)%4 != 0 {
				out = append(out, 0)
			}
		case cmdCall:
			addr, flags, ecx, edx, n := u32(), u32(), u32(), u32(), u32()
			c := &GoCall{ECX: ecx, EDX: edx}
			for i := uint32(0); i < n; i++ {
				v := u32()
				if v&0xfffffff0 == 0xffffff00 {
					v = regs[v&15]
				}
				c.Args = append(c.Args, v)
			}
			fn := g.Funcs[addr]
			if fn == nil {
				return fail("no OpenNox counterpart for %#x", addr)
			}
			var perr any
			var stack []byte
			func() {
				defer func() {
					if perr = recover(); perr != nil {
						stack = debug.Stack()
					}
				}()
				fn(c)
			}()
			if perr != nil {
				return fail("panic in OpenNox counterpart of %#x: %v\n%s", addr, perr, stack)
			}
			lastEAX = c.EAX
			st := uint64(0)
			if flags&RetFloat != 0 {
				st = math.Float64bits(c.ST0)
			}
			if flags&RetEAX == 0 {
				c.EAX = 0
			}
			if flags&8 != 0 {
				c.EAX &= 0xff
			}
			if flags&RetEDX == 0 {
				c.RetEDX = 0
			}
			w(cmdCall, c.EAX, c.RetEDX, uint32(st), uint32(st>>32))
		case cmdEnd:
			w(cmdEnd)
			return out
		default:
			return fail("bad program")
		}
	}
	return fail("program without end")
}

const recPanic = 9

// Field names a byte offset within a read region for diagnostics.
type Field func(off int) string

// Check describes how to compare one program with both implementations.
type Check struct {
	Machine Machine
	Program *Program
	// Setup builds the OpenNox side. It runs only in the fresh worker.
	Setup func(t *testing.T) *GoSide
	// Fields names read regions in order, for diagnostics. Optional.
	Fields []Field
	// Mask clears bytes before comparison: read index -> offsets. Each
	// masked range must be justified where it is declared.
	Mask map[int][][2]int
	// Known lists reproduced divergences. A check whose every difference is
	// explained passes with status "known"; a declared divergence that no
	// longer reproduces fails so the entry gets removed.
	Known []Known
}

// Result summarizes a machine comparison for coverage reports.
type Result struct {
	Records, Calls, Reads, Marks int
	Status                       string // match, known, mismatch, unsupported, crash, timeout, missing
	Detail                       string
	Mismatches                   int            // differing words and call results
	First                        string         // first difference
	Known                        map[string]int // explained differences by ID
}

const workerEnv = "NOX_MACHINE_WORKER"

// IsWorker reports whether this process is a Go-side worker.
func IsWorker() bool { return os.Getenv(workerEnv) != "" }

// Compare runs the program against Game.exe and in a fresh OpenNox worker
// process and compares every record. It returns a Result; the test fails
// on any difference unless allowFail is set (used by negative controls).
func (c Check) Compare(t *testing.T) Result {
	t.Helper()
	if dest := os.Getenv(workerEnv); dest != "" {
		prog, err := os.ReadFile(dest + ".in")
		if err != nil {
			t.Fatal(err)
		}
		debug.SetGCPercent(-1)
		if err := MapArena(); err != nil {
			t.Fatal(err)
		}
		side := c.Setup(t)
		if err := os.WriteFile(dest, side.Exec(prog), 0600); err != nil {
			t.Fatal(err)
		}
		t.SkipNow()
	}
	res := c.run(t)
	switch {
	case res.Status == "known":
		t.Logf("KNOWN DIVERGENCE: %s", res.Detail)
	case res.Status != "match":
		t.Fatalf("%s: %s", res.Status, res.Detail)
	case len(c.Known) > 0:
		t.Fatalf("declared known divergences no longer reproduce: remove them")
	}
	return res
}

// Run performs the comparison and returns the result without failing.
func (c Check) Run(t *testing.T) Result {
	t.Helper()
	if IsWorker() {
		c.Compare(t)
	}
	return c.run(t)
}

func (c Check) run(t *testing.T) Result {
	want := c.Machine.Run(t, c.Program)
	dir := t.TempDir()
	dest := dir + "/go.bin"
	if err := os.WriteFile(dest+".in", c.Program.Bytes(OpenNox), 0600); err != nil {
		t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	path := strings.Split(t.Name(), "/")
	for i := range path {
		path[i] = "^" + regexp.QuoteMeta(path[i]) + "$"
	}
	stdout, stderr, status := runWithLogs(t, "", self, nil, []string{workerEnv + "=" + dest}, "-test.run="+strings.Join(path, "/"))
	log := append(stdout, stderr...)
	tail := string(log[max(0, len(log)-1500):])
	res := Result{Records: len(want)}
	for _, r := range want {
		switch r.Kind {
		case "call":
			res.Calls++
		case "read":
			res.Reads++
		case "mark":
			res.Marks++
		}
	}
	if status.Kind == "timeout" {
		res.Status, res.Detail = "timeout", "OpenNox worker timed out:\n"+tail
		return res
	}
	raw, err := os.ReadFile(dest)
	if err != nil {
		res.Status, res.Detail = "crash", fmt.Sprintf("OpenNox worker %v without a trace:\n%s", status, tail)
		return res
	}
	got, err := decodeGo(raw)
	if err != nil {
		res.Status, res.Detail = "crash", err.Error()
		return res
	}
	return c.diff(want, got, res)
}

func decodeGo(raw []byte) ([]Record, error) {
	var recs []Record
	for i := 0; i < len(raw); {
		if len(raw)-i >= 8 && binary.LittleEndian.Uint32(raw[i:]) == recPanic {
			n := int(binary.LittleEndian.Uint32(raw[i+4:]))
			if i+8+n > len(raw) {
				return nil, fmt.Errorf("truncated OpenNox failure record")
			}
			return append(recs, Record{Kind: "panic", Import: string(raw[i+8 : i+8+n])}), nil
		}
		n, ok := recordLen(raw[i:])
		if !ok {
			return nil, fmt.Errorf("undecodable OpenNox trace at byte %d", i)
		}
		r, err := DecodeTrace(raw[i:i+n], nil)
		if err != nil {
			return nil, err
		}
		recs = append(recs, r...)
		i += n
	}
	return recs, nil
}

func recordLen(b []byte) (int, bool) {
	if len(b) < 4 {
		return 0, false
	}
	switch binary.LittleEndian.Uint32(b) {
	case cmdCall:
		return 20, len(b) >= 20
	case cmdRead:
		if len(b) < 8 {
			return 0, false
		}
		n := 8 + (int(binary.LittleEndian.Uint32(b[4:]))+3)&^3
		return n, len(b) >= n
	case cmdMark:
		return 8, len(b) >= 8
	case cmdEnd:
		return 4, true
	}
	return 0, false
}

// Mismatch is one differing call result or read word.
type Mismatch struct {
	Record int    // trace record index
	Read   int    // read index, or -1 for a call
	Offset int    // byte offset within the read
	Field  string // field name
	Mark   string // last marker before the record
	Step   string // program step
	Want   Record // Game.exe
	Got    Record // OpenNox
	W, G   uint32 // differing word (reads) or EAX (calls)
}

func (m Mismatch) String() string {
	if m.Read < 0 {
		return fmt.Sprintf("call result at record %d after %s (%s): Game.exe %v, OpenNox %v", m.Record, m.Mark, m.Step, m.Want, m.Got)
	}
	return fmt.Sprintf("read %d (%s) after %s, field %s: Game.exe %#x (%v), OpenNox %#x (%v)", m.Read, m.Step, m.Mark, m.Field, m.W, math.Float32frombits(m.W), m.G, math.Float32frombits(m.G))
}

// Known explains a reproduced divergence. It must match every mismatch it
// is meant to cover; unexplained mismatches still fail.
type Known struct {
	ID      string
	Explain string
	Match   func(m Mismatch) bool
}

func (c Check) diff(want, got []Record, res Result) Result {
	steps := c.Program.Steps()
	reads := 0
	lastMark := "start"
	var all []Mismatch
	for i := 0; i < max(len(want), len(got)); i++ {
		if i >= len(want) || i >= len(got) {
			res.Status = "mismatch"
			res.Detail = fmt.Sprintf("record %d after %s: Game.exe has %d records, OpenNox %d", i, lastMark, len(want), len(got))
			return res
		}
		a, b := want[i], got[i]
		for _, r := range []Record{a, b} {
			switch r.Kind {
			case "import":
				res.Status = "unsupported"
				res.Detail = fmt.Sprintf("Game.exe record %d after %s: %v", i, lastMark, r)
				return res
			case "signal":
				res.Status = "crash"
				res.Detail = fmt.Sprintf("Game.exe record %d after %s: %v", i, lastMark, r)
				return res
			case "panic":
				res.Status = "crash"
				res.Detail = fmt.Sprintf("OpenNox record %d after %s: %s", i, lastMark, r.Import)
				return res
			}
		}
		if a.Kind != b.Kind {
			res.Status = "mismatch"
			res.Detail = fmt.Sprintf("record %d after %s: Game.exe %v, OpenNox %v", i, lastMark, a, b)
			return res
		}
		switch a.Kind {
		case "mark":
			if a.ID != b.ID {
				res.Status, res.Detail = "mismatch", fmt.Sprintf("mark %d vs %d", a.ID, b.ID)
				return res
			}
			lastMark = fmt.Sprintf("mark %d", a.ID)
		case "call":
			if a.EAX != b.EAX || a.EDX != b.EDX || math.Float64bits(a.ST0) != math.Float64bits(b.ST0) {
				all = append(all, Mismatch{Record: i, Read: -1, Mark: lastMark, Step: nthStep(steps, "call", i, want), Want: a, Got: b, W: a.EAX, G: b.EAX})
			}
		case "read":
			x, y := bytes.Clone(a.Data), bytes.Clone(b.Data)
			for _, m := range c.Mask[reads] {
				for j := m[0]; j < m[1] && j < len(x) && j < len(y); j++ {
					x[j], y[j] = 0, 0
				}
			}
			if len(x) != len(y) {
				res.Status = "mismatch"
				res.Detail = fmt.Sprintf("read %d sizes differ", reads)
				return res
			}
			for s := 0; s < len(x); s += 4 {
				e := min(s+4, len(x))
				if bytes.Equal(x[s:e], y[s:e]) {
					continue
				}
				j := s
				for x[j] == y[j] {
					j++
				}
				name := fmt.Sprintf("byte %d", j)
				if reads < len(c.Fields) && c.Fields[reads] != nil {
					name = c.Fields[reads](j)
				}
				var w, g [4]byte
				copy(w[:], x[s:e])
				copy(g[:], y[s:e])
				all = append(all, Mismatch{Record: i, Read: reads, Offset: j, Field: name, Mark: lastMark, Step: nthStep(steps, "read", i, want), Want: a, Got: b,
					W: binary.LittleEndian.Uint32(w[:]), G: binary.LittleEndian.Uint32(g[:])})
			}
			reads++
		}
	}
	res.Mismatches = len(all)
	if len(all) == 0 {
		res.Status = "match"
		return res
	}
	res.First = all[0].String()
	res.Known = map[string]int{}
	for _, m := range all {
		explained := false
		for _, k := range c.Known {
			if k.Match(m) {
				res.Known[k.ID]++
				explained = true
				break
			}
		}
		if !explained {
			res.Status = "mismatch"
			res.Detail = m.String()
			if n := len(all); n > 1 {
				res.Detail += fmt.Sprintf(" (%d differing words or results in total; first: %s)", n, all[0])
			}
			return res
		}
	}
	res.Status = "known"
	var ids []string
	for _, k := range c.Known {
		if n := res.Known[k.ID]; n > 0 {
			ids = append(ids, fmt.Sprintf("%s x%d: %s", k.ID, n, k.Explain))
		}
	}
	res.Detail = fmt.Sprintf("all %d differences explained by known divergences (%s); first: %s", len(all), strings.Join(ids, "; "), all[0])
	return res
}

// nthStep finds the program step that produced record i.
func nthStep(steps []string, kind string, i int, recs []Record) string {
	n := 0
	for j := 0; j < i; j++ {
		if recs[j].Kind == kind {
			n++
		}
	}
	for _, s := range steps {
		if strings.HasPrefix(s, kind) {
			if n == 0 {
				return s
			}
			n--
		}
	}
	return "?"
}
