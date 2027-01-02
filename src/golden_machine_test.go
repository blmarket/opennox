//go:build linux && 386 && !server

package opennox

import (
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"strings"
	"sync"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/difftest/golden"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// Whole-image comparisons: the same program of writes, calls and reads runs
// against the pinned Game.exe (original routine plus all of its callees) and
// against OpenNox in a fresh worker. Fixtures live in a fixed arena mapped
// at the same address in both processes, so object links need no
// translation. Each subtest holds exactly one comparison.

// objSize is the original object record size. OpenNox appends handles
// after it, which the original never sees.
const objSize = 768

// goldenSide prepares an OpenNox server for the worker and binds every
// original global that OpenNox moved into a Go variable (see
// legacy.GoldenVar). Tests add bindings for server fields themselves.
func goldenSide(t *testing.T, funcs map[uint32]func(*golden.GoCall)) *golden.GoSide {
	t.Helper()
	setupDiffServerClient(t)
	side := &golden.GoSide{Funcs: funcs}
	for _, addr := range legacy.GoldenVarAddrs() {
		p, n := legacy.GoldenVar(addr)
		side.Globals = append(side.Globals, golden.Global{Addr: addr, Data: unsafe.Slice((*byte)(p), n)})
	}
	return side
}

func arenaObj(addr uint32) *server.Object {
	return (*server.Object)(unsafe.Pointer(uintptr(addr)))
}

var objServerHandleOff = sync.OnceValue(func() uintptr {
	f, ok := reflect.TypeOf(server.Object{}).FieldByName("serverHandle")
	if !ok {
		panic("server.Object has no serverHandle field")
	}
	return f.Offset
})

// attachArenaServer binds OpenNox's serverHandle extension field (outside the
// 768-byte original record) on an arena-allocated object so server methods
// like obj.Server().Frame() work in the Go worker.
func attachArenaServer(o *server.Object) *server.Object {
	if o == nil || noxServer == nil {
		return o
	}
	h := reflect.ValueOf(noxServer.S()).Elem().FieldByName("handle").Uint()
	*(*uintptr)(unsafe.Add(unsafe.Pointer(o), objServerHandleOff())) = uintptr(h)
	return o
}

func arenaPt(addr uint32) *types.Pointf {
	return (*types.Pointf)(unsafe.Pointer(uintptr(addr)))
}

func f32(v uint32) float32 { return math.Float32frombits(v) }

// objBytes serializes the original part of an object fixture.
func objBytes(o *server.Object) []byte {
	return append([]byte(nil), unsafe.Slice((*byte)(unsafe.Pointer(o)), objSize)...)
}

// setPtr stores an arena address in a pointer field of a fixture.
func setPtr[T any](field **T, addr uint32) {
	*(*uint32)(unsafe.Pointer(field)) = addr
}

var objFieldNames = sync.OnceValue(func() []string {
	names := make([]string, objSize)
	var walk func(t reflect.Type, base uintptr, prefix string)
	walk = func(t reflect.Type, base uintptr, prefix string) {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			off := base + f.Offset
			if off >= objSize {
				continue
			}
			if f.Type.Kind() == reflect.Struct && f.Type.Size() > 8 {
				walk(f.Type, off, prefix+f.Name+".")
				continue
			}
			for j := uintptr(0); j < f.Type.Size() && off+j < objSize; j++ {
				names[off+j] = fmt.Sprintf("%s%s (+%d)", prefix, f.Name, off)
			}
		}
	}
	walk(reflect.TypeOf(server.Object{}), 0, "")
	return names
})

// objField names object fields for diagnostics.
func objField(who string) golden.Field {
	return func(off int) string {
		if off < objSize {
			return who + "." + objFieldNames()[off]
		}
		return fmt.Sprintf("%s byte %d", who, off)
	}
}

func wordsField(names ...string) golden.Field {
	return func(off int) string {
		if off/4 < len(names) {
			return names[off/4]
		}
		return fmt.Sprintf("word %d", off/4)
	}
}

// callbackMask hides code addresses and OpenNox descriptors of object
// callbacks (offsets 688..764), which name the same routine differently.
var callbackMask = [][2]int{{688, 692}, {696, 700}, {704, 724}, {732, 736}, {744, 748}, {764, 768}}

func u32s(b []byte) []uint32 {
	out := make([]uint32, len(b)/4)
	for i := range out {
		out[i] = binary.LittleEndian.Uint32(b[4*i:])
	}
	return out
}

func joinNames(s []string) string { return strings.Join(s, ",") }

// goldenObserve records what a comparison established for the coverage
// summary (TestGoldenZCoverage). A required comparison that compared
// nothing fails here instead of passing silently.
func goldenObserve(t *testing.T, scenario string, cases int, res golden.Result, transitions ...string) {
	t.Helper()
	if golden.IsWorker() {
		return
	}
	if res.Status != "missing" && res.Calls+res.Reads == 0 {
		t.Fatalf("scenario %s: zero comparisons", scenario)
	}
	scen, err := golden.Scenarios()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range scen {
		if s.ID == scenario {
			golden.Observe(golden.Observation{
				Scenario:    scenario,
				Test:        t.Name(),
				Fixture:     t.Name(),
				Scope:       s.Scope,
				Source:      s.Source,
				PacketIndex: -1,
				Slot:        -1,
				Phase:       "compare",
				Entity:      t.Name(),
				Substep:     -1,
				CallOrdinal: -1,
				Transitions: transitions,
				Cases:       cases,
				Result:      res,
			})
			return
		}
	}
	t.Fatalf("unknown scenario %q", scenario)
}

// goldenObserveDetail records a rich observation with full provenance
// (fixture, source, scope, map generation, frame, batch, event/packet index,
// slot, phase, entity, substep, call ordinal, rejections and dependencies).
func goldenObserveDetail(t *testing.T, obs golden.Observation) {
	t.Helper()
	if golden.IsWorker() {
		return
	}
	if obs.Test == "" {
		obs.Test = t.Name()
	}
	if obs.Fixture == "" {
		obs.Fixture = t.Name()
	}
	if obs.Result.Status != "missing" && obs.Result.Calls+obs.Result.Reads == 0 {
		t.Fatalf("scenario %s: zero comparisons", obs.Scenario)
	}
	golden.Observe(obs)
}
