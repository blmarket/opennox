//go:build linux && 386

package golden

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
)

//go:embed testdata/machine.S
var machineDriver string

// Arena is a fixed fixture region mapped at the same address in the
// reference process and in the Go worker, so pointers inside fixtures are
// identical on both sides and need no translation.
const (
	ArenaBase = 0x40000000
	ArenaSize = 16 << 20
)

const (
	cmdWrite   = 1
	cmdCall    = 2
	cmdRead    = 3
	cmdEnd     = 4
	cmdFill    = 5
	cmdMark    = 6
	cmdCopy    = 10
	cmdSaveRet  = 11
	cmdReadReg  = 12
	cmdWriteReg = 13

	recFault  = 7
	recSignal = 8
)

// RegArg returns a call argument sentinel that resolves to saved return
// register slot (0..15) on each side independently, allowing different
// heap allocation addresses to be passed back into subsequent calls.
func RegArg(slot uint32) uint32 { return 0xffffff00 | (slot & 15) }

// Program is a deterministic list of memory writes, calls and reads. The
// same program runs against Game.exe and against OpenNox.
type Program struct {
	bufs  [2]bytes.Buffer // Game.exe, OpenNox
	side  int             // -1 both, or only one side
	steps []string        // human-readable, for diagnostics
}

// Sides of a program. Side-specific steps may only write memory, for
// example code addresses in Game.exe and descriptors in OpenNox.
const (
	Both     = -1
	Original = 0
	OpenNox  = 1
)

// Only restricts the following writes to one side until Only(Both).
func (p *Program) Only(side int) { p.side = side }

func (p *Program) raw(b []byte) {
	for i := range p.bufs {
		if p.side == Both || p.side == i {
			p.bufs[i].Write(b)
		}
	}
}

func (p *Program) word(v ...uint32) {
	for _, w := range v {
		p.raw(binary.LittleEndian.AppendUint32(nil, w))
	}
}

func (p *Program) both(what string) {
	if p.side != Both {
		panic("golden: " + what + " must run on both sides")
	}
}

// Write stores bytes at an absolute address.
func (p *Program) Write(addr uint32, data []byte) {
	p.word(cmdWrite, addr, uint32(len(data)))
	p.raw(data)
	p.raw(make([]byte, (4-len(data)%4)%4))
	p.steps = append(p.steps, fmt.Sprintf("write %#x+%d", addr, len(data)))
}

// WriteU32 stores little-endian words at an absolute address.
func (p *Program) WriteU32(addr uint32, v ...uint32) {
	b := make([]byte, 4*len(v))
	for i, w := range v {
		binary.LittleEndian.PutUint32(b[4*i:], w)
	}
	p.Write(addr, b)
}

// WriteF32 stores float32 values.
func (p *Program) WriteF32(addr uint32, v ...float32) {
	w := make([]uint32, len(v))
	for i, f := range v {
		w[i] = math.Float32bits(f)
	}
	p.WriteU32(addr, w...)
}

// Copy copies memory within the process, for example to commit a
// pending position the same way on both sides.
func (p *Program) Copy(dst, src, n uint32) {
	p.word(cmdCopy, dst, src, n)
	p.steps = append(p.steps, fmt.Sprintf("copy %#x<-%#x+%d", dst, src, n))
}

// Fill sets a range to one byte value.
func (p *Program) Fill(addr, n uint32, b byte) {
	p.word(cmdFill, addr, n, uint32(b))
	p.steps = append(p.steps, fmt.Sprintf("fill %#x+%d", addr, n))
}

// Return conventions of a call. Only declared registers are compared.
const (
	RetFloat = 1 // ST0
	RetEAX   = 2
	RetEDX   = 4
)

// Call invokes a cdecl routine returning a 32-bit value in EAX. The stack
// pointer is restored afterwards, so stdcall callees are supported too.
func (p *Program) Call(addr uint32, args ...uint32) { p.call(addr, RetEAX, 0, 0, args) }

// CallVoid invokes a routine without a result.
func (p *Program) CallVoid(addr uint32, args ...uint32) { p.call(addr, 0, 0, 0, args) }

// CallByte invokes a routine whose result is the low byte of EAX.
func (p *Program) CallByte(addr uint32, args ...uint32) { p.call(addr, RetEAX|8, 0, 0, args) }

// CallF invokes a routine that returns a float in ST0.
func (p *Program) CallF(addr uint32, args ...uint32) { p.call(addr, RetFloat, 0, 0, args) }

// CallThis invokes a routine with ECX and EDX set (thiscall or fastcall).
func (p *Program) CallThis(addr, ecx, edx, ret uint32, args ...uint32) {
	p.call(addr, ret, ecx, edx, args)
}

func (p *Program) call(addr, flags, ecx, edx uint32, args []uint32) {
	p.both("calls")
	p.word(cmdCall, addr, flags, ecx, edx, uint32(len(args)))
	p.word(args...)
	p.steps = append(p.steps, fmt.Sprintf("call %#x%x", addr, args))
}

// Read appends the contents of a range to the trace.
func (p *Program) Read(addr, n uint32) {
	p.both("reads")
	p.word(cmdRead, addr, n)
	p.steps = append(p.steps, fmt.Sprintf("read %#x+%d", addr, n))
}

// SaveRet stores the raw EAX from the previous call into register slot (0..15).
func (p *Program) SaveRet(slot uint32) {
	p.both("saveret")
	p.word(cmdSaveRet, slot&15)
	p.steps = append(p.steps, fmt.Sprintf("saveret r%d", slot&15))
}

// ReadReg appends n bytes starting at regs[slot]+off to the trace.
func (p *Program) ReadReg(slot, off, n uint32) {
	p.both("readreg")
	p.word(cmdReadReg, slot&15, off, n)
	p.steps = append(p.steps, fmt.Sprintf("read r%d+%#x+%d", slot&15, off, n))
}

// WriteReg writes data starting at regs[slot]+off on each side independently.
func (p *Program) WriteReg(slot, off uint32, data []byte) {
	p.word(cmdWriteReg, slot&15, off, uint32(len(data)))
	p.raw(data)
	p.raw(make([]byte, (4-len(data)%4)%4))
	p.steps = append(p.steps, fmt.Sprintf("write r%d+%#x+%d", slot&15, off, len(data)))
}

// Mark appends a sequence marker, for example a tick number.
func (p *Program) Mark(id uint32) {
	p.both("marks")
	p.word(cmdMark, id)
	p.steps = append(p.steps, fmt.Sprintf("mark %d", id))
}

// NewProgram returns an empty program for both sides.
func NewProgram() *Program { return &Program{side: Both} }

// Bytes returns the encoded program for one side including the end command.
func (p *Program) Bytes(side int) []byte {
	out := bytes.Clone(p.bufs[side].Bytes())
	return binary.LittleEndian.AppendUint32(out, cmdEnd)
}

// Steps lists the encoded steps for diagnostics.
func (p *Program) Steps() []string { return p.steps }

// Record is one decoded trace entry.
type Record struct {
	Kind   string // call, read, mark, end, import, signal
	EAX    uint32
	EDX    uint32
	ST0    float64
	Data   []byte
	ID     uint32
	Import string
	Signal int
	EIP    uint32
	Addr   uint32
}

func (r Record) String() string {
	switch r.Kind {
	case "call":
		return fmt.Sprintf("call eax=%#x edx=%#x st0=%v", r.EAX, r.EDX, r.ST0)
	case "read":
		return fmt.Sprintf("read %d bytes", len(r.Data))
	case "mark":
		return fmt.Sprintf("mark %d", r.ID)
	case "import":
		return fmt.Sprintf("unsupported import %s called from %#x", r.Import, r.EIP)
	case "signal":
		return fmt.Sprintf("signal %d at eip %#x addr %#x", r.Signal, r.EIP, r.Addr)
	}
	return r.Kind
}

// DecodeTrace parses driver output. The Go executor produces the same format.
func DecodeTrace(data []byte, imports []string) ([]Record, error) {
	var out []Record
	u32 := func() (uint32, bool) {
		if len(data) < 4 {
			return 0, false
		}
		v := binary.LittleEndian.Uint32(data)
		data = data[4:]
		return v, true
	}
	for len(data) > 0 {
		tag, _ := u32()
		switch tag {
		case cmdCall:
			if len(data) < 16 {
				return out, fmt.Errorf("truncated call record")
			}
			r := Record{Kind: "call"}
			r.EAX, _ = u32()
			r.EDX, _ = u32()
			lo, _ := u32()
			hi, _ := u32()
			r.ST0 = math.Float64frombits(uint64(hi)<<32 | uint64(lo))
			out = append(out, r)
		case cmdRead:
			n, ok := u32()
			pad := (int(n) + 3) &^ 3
			if !ok || len(data) < pad {
				return out, fmt.Errorf("truncated read record")
			}
			out = append(out, Record{Kind: "read", Data: bytes.Clone(data[:n])})
			data = data[pad:]
		case cmdMark:
			id, ok := u32()
			if !ok {
				return out, fmt.Errorf("truncated mark")
			}
			out = append(out, Record{Kind: "mark", ID: id})
		case cmdEnd:
			out = append(out, Record{Kind: "end"})
		case recFault:
			i, _ := u32()
			ret, _ := u32()
			name := fmt.Sprintf("#%d", i)
			if int(i) < len(imports) {
				name = imports[i]
			}
			out = append(out, Record{Kind: "import", Import: name, EIP: ret})
		case recSignal:
			sig, _ := u32()
			eip, _ := u32()
			addr, ok := u32()
			if !ok {
				return out, fmt.Errorf("truncated signal record")
			}
			out = append(out, Record{Kind: "signal", Signal: int(sig), EIP: eip, Addr: addr})
		default:
			return out, fmt.Errorf("unknown record tag %d", tag)
		}
	}
	return out, nil
}

// Import is one entry of the PE import address table.
type Import struct {
	Slot uint32 // IAT address
	Name string // DLL!Function
}

var peImports = sync.OnceValues(func() ([]Import, error) {
	exe, err := image()
	if err != nil {
		return nil, err
	}
	rd := func(off uint32) uint32 { return binary.LittleEndian.Uint32(exe[off:]) }
	cstr := func(off uint32) string {
		end := bytes.IndexByte(exe[off:], 0)
		return string(exe[off : off+uint32(end)])
	}
	// File offsets equal RVAs for every section of the pinned image.
	pe := rd(0x3c)
	dir := rd(pe + 24 + 104)
	var out []Import
	for d := dir; ; d += 20 {
		orig, name, first := rd(d), rd(d+12), rd(d+16)
		if name == 0 {
			break
		}
		if orig == 0 {
			orig = first
		}
		dll := cstr(name)
		for i := uint32(0); ; i++ {
			hn := rd(orig + 4*i)
			if hn == 0 {
				break
			}
			fn := fmt.Sprintf("ord%d", hn&0xffff)
			if hn&0x80000000 == 0 {
				fn = cstr(hn + 2)
			}
			out = append(out, Import{Slot: 0x400000 + first + 4*i, Name: dll + "!" + fn})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Slot < out[j].Slot })
	return out, nil
})

// Imports lists the import table of the pinned executable.
func Imports(t testing.TB) []Import {
	t.Helper()
	imp, err := peImports()
	if err != nil {
		t.Fatal(err)
	}
	return imp
}

// HeapBase is where the patched CRT allocator of the reference process
// hands out memory. It is only used by Game.exe.
const (
	HeapBase = 0x50000000
	HeapSize = 64 << 20
)

// crtHeap replaces the statically linked MSVC CRT allocator and the Win32
// monotonic clock (platformTicks at 0x416BB0, which jumps through an
// uninitialized WinMM/QPC pointer). These are runtime services, not
// gameplay logic.
var crtHeap = map[uint32]string{
	0x403560: `    mov 4(%esp), %eax   # malloc(size)
    jmp heap_alloc`,
	0x4041D0: `    mov 4(%esp), %eax   # calloc(n, size)
    imul 8(%esp), %eax
    jmp heap_alloc`,
	0x40425D: `    incl heap_frees     # free(p)
    ret`,
	0x416BB0: `    mov $1000, %eax     # platformTicks() -> uint64
    xor %edx, %edx
    ret`,
}

const heapAlloc = `heap_alloc:
    test %eax, %eax
    jnz 1f
    inc %eax
1:  add $15, %eax
    and $-16, %eax
    mov heap_ptr, %ecx
    add %ecx, %eax
    cmp $heap_end, %eax
    ja 2f
    mov %eax, heap_ptr
    mov %ecx, %eax
    ret
2:  xor %eax, %eax
    ret
`

// Machine configures the whole-image reference process.
type Machine struct {
	// Emulate replaces an import with reviewed assembly, keyed by
	// DLL!Function. The body must return like the original (stdcall).
	Emulate map[string]string
	// Patch replaces the code at an original address with reviewed
	// assembly. Keep patches to runtime services, never gameplay logic.
	Patch map[uint32]string
}

// Run executes a program against the pinned executable in a fresh process
// and returns the decoded trace. A crash or unsupported import is returned
// as the final record.
func (m Machine) Run(t testing.TB, prog *Program) []Record {
	t.Helper()
	RequireData(t.(*testing.T))
	exe, err := image()
	if err != nil {
		t.Fatal(err)
	}
	imports := Imports(t)
	var stubs, init strings.Builder
	names := make([]string, len(imports))
	for i, imp := range imports {
		names[i] = imp.Name
		if body, ok := m.Emulate[imp.Name]; ok {
			fmt.Fprintf(&stubs, "imp_%d:\n%s\n", i, body)
		} else {
			fmt.Fprintf(&stubs, "imp_%d:\n    mov $%d, %%eax\n    jmp import_trap\n", i, i)
		}
		fmt.Fprintf(&init, "    movl $imp_%d, %#x\n", i, imp.Slot)
	}
	var patches strings.Builder
	patch := map[uint32]string{}
	for a, code := range crtHeap {
		patch[a] = code
	}
	for a, code := range m.Patch {
		patch[a] = code
	}
	stubs.WriteString(heapAlloc)
	var addrs []uint32
	for a := range patch {
		addrs = append(addrs, a)
	}
	sort.Slice(addrs, func(i, j int) bool { return addrs[i] < addrs[j] })
	for i, a := range addrs {
		// Each patch is linked separately and installed as a jump at the
		// original address, so neighboring code and tables stay intact.
		fmt.Fprintf(&stubs, "patch_%d:\n%s\n", i, patch[a])
		fmt.Fprintf(&init, "    movb $0xe9, %#x\n    movl $patch_%d-%#x, %#x\n", a, i, a+5, a+1)
	}
	dir := t.TempDir()
	input := prog.Bytes(Original)
	asm := strings.NewReplacer(
		"IMPORT_STUBS", stubs.String(),
		"IMPORT_INIT", init.String(),
		"PATCHES", patches.String(),
		"ARENA_SIZE", fmt.Sprint(ArenaSize),
		"HEAP_SIZE", fmt.Sprint(HeapSize),
		"INPUT_SIZE", fmt.Sprint(len(input)+64),
		"RECORD_SIZE", fmt.Sprint(maxRead(input)+64),
	).Replace(machineDriver)
	for name, data := range map[string][]byte{"game.exe": exe, "driver.S": []byte(asm), "input.bin": input} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	build := func(name string, args ...string) {
		if status, msg := execute(t.(*testing.T), dir, nil, name, args...); status.Kind != "return" {
			t.Fatalf("%s %v: %s", name, status, msg)
		}
	}
	build("as", "--32", "-o", "driver.o", "driver.S")
	build("ld", "-m", "elf_i386", "--section-start=.image=0x400000", "--section-start=.imagebss=0x5d5000",
		fmt.Sprintf("--section-start=.arena=%#x", ArenaBase), fmt.Sprintf("--section-start=.heap=%#x", HeapBase), "-o", "reference", "driver.o")
	out, status := runWithInput(t, dir, filepath.Join(dir, "reference"), input, nil)
	recs, err := DecodeTrace(out, names)
	if err != nil {
		t.Fatalf("Game.exe trace: %v (%v)", err, status)
	}
	if len(recs) == 0 || (recs[len(recs)-1].Kind != "end" && recs[len(recs)-1].Kind != "import" && recs[len(recs)-1].Kind != "signal") {
		t.Fatalf("Game.exe stopped without a result (%v, %d records)", status, len(recs))
	}
	return recs
}

func maxRead(prog []byte) int {
	n := 0
	for i := 0; i+4 <= len(prog); {
		switch binary.LittleEndian.Uint32(prog[i:]) {
		case cmdWrite:
			l := int(binary.LittleEndian.Uint32(prog[i+8:]))
			i += 12 + (l+3)&^3
		case cmdCall:
			c := int(binary.LittleEndian.Uint32(prog[i+20:]))
			i += 24 + 4*c
		case cmdRead:
			n = max(n, int(binary.LittleEndian.Uint32(prog[i+8:])))
			i += 12
		case cmdFill:
			i += 16
		case cmdMark:
			i += 8
		case cmdCopy:
			i += 16
		case cmdSaveRet:
			i += 8
		case cmdReadReg:
			n = max(n, int(binary.LittleEndian.Uint32(prog[i+12:])))
			i += 16
		case cmdWriteReg:
			l := int(binary.LittleEndian.Uint32(prog[i+12:]))
			i += 16 + (l+3)&^3
		default:
			i += 4
		}
	}
	return n
}
