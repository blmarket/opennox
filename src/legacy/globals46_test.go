package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of builtins of scripts (of the player of the index 31, and of owners
// of objects). The expected values are those of the original C code.

// noxScriptBase is NoxScript, by another name (of the field of testScript): its method NoxScript
// would be the field.
type noxScriptBase = NoxScript

// testScript is a script of a stack, and objects by their values, for the builtins.
type testScript struct {
	noxScriptBase
	stack []int32
	objs  map[int]*server.Object
	calls []testScriptCall
}

func (s *testScript) PushI32(v int32) { s.stack = append(s.stack, v) }

func (s *testScript) PopI32() int32 {
	v := s.stack[len(s.stack)-1]
	s.stack = s.stack[:len(s.stack)-1]
	return v
}

func (s *testScript) ScriptToObject(h int) *server.Object { return s.objs[h] }

// testScriptServer is a test server of the script.
type testScriptServer struct {
	*testServer
	vm *testScript
}

func (s *testScriptServer) NoxScriptC() NoxScript { return s.vm }

// newTestScript sets the script of the test server, until the end of the test.
func newTestScript(t testing.TB, s *server.Server) *testScript {
	vm := &testScript{objs: make(map[int]*server.Object)}
	old := GetServer
	GetServer = func() Server { return &testScriptServer{testServer: &testServer{s: s}, vm: vm} }
	t.Cleanup(func() { GetServer = old })
	return vm
}

func TestScriptBuiltinsOwners(t *testing.T) {
	s := newTestServer(t)
	vm := newTestScript(t, s)
	t.Cleanup(s.Players.ResetAll)
	var res []any
	for seed := uint64(0); seed < 1000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		// Players, of the index 31 (of a unit, or none) for some.
		s.Players.ResetAll()
		n := []int{0, 3, 32}[r.IntN(3)]
		var pi cmem
		for i := 0; i < n; i++ {
			pi = cmemAt(s.Players.NewRaw(100+i).C(), 4800)
		}
		var unit cmem
		if n == 32 {
			pi.set32(2056, 0)
			if r.IntN(4) != 0 {
				unit = newObject(t)
				ud := newCmem(t, 300)
				ud.set32(280, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
				ud.set32(284, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
				ud.setPtr(276, pi)
				unit.setPtr(748, ud)
				pi.setPtr(2056, unit)
			}
		}
		// Objects of the script (of no classes), of owners or not.
		clear(vm.objs)
		var objs testMems
		for i := 0; i < 3; i++ {
			o := newObject(t)
			o.set32(12, r.Uint32())
			ud := newCmem(t, 1400)
			o.setPtr(748, ud)
			vm.objs[10+i] = (*server.Object)(o.ptr(0))
			objs = append(objs, o)
		}
		if r.IntN(2) == 0 {
			s.ObjSetOwner((*server.Object)(objs[1].ptr(0)), (*server.Object)(objs[0].ptr(0)))
		}
		vm.stack = vm.stack[:0]
		h := int32(10 + r.IntN(4))
		var ret any
		switch r.IntN(4) {
		case 0:
			if n != 32 || unit != nil {
				ret = ctest_nox_script_IsTalking_5166A0()
			}
		case 1:
			if n != 32 || unit != nil {
				ret = ctest_nox_script_PlayerIsTrading_5166E0()
			}
		case 2:
			vm.PushI32(h)
			ret = ctest_nox_script_MakeEnemy_516760()
		default:
			if n == 32 {
				vm.PushI32(h)
				ret = ctest_nox_script_MakeFriendly_516720()
			}
		}
		all := objs
		if unit != nil {
			all = append(testMems{unit}, objs...)
		}
		// (A copy of the stack: it is reused.)
		res = append(res, ret, append([]int32(nil), vm.stack...))
		for _, o := range objs {
			res = append(res, o.u32(12), all.ref(o.u32(508)), all.ref(o.u32(512)), all.ref(o.u32(516)))
		}
	}
	require.Equal(t, "717b2ef5146e6dbec9fe144b0e6e3883b506a2e2", hashResults(res...))
}
