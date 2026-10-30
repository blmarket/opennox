package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of builtins of scripts (of the enemies of the player of the index 31,
// and the startup screens). The expected values are those of the original C code.

func TestScriptEnemiesStartup(t *testing.T) {
	s := newTestServer(t)
	vm := newTestScript(t, s)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	t.Cleanup(s.Players.ResetAll)
	startup := cmemmap(0x5D4594, 2386832, 4).restored(t)
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		testDeleted = nil
		startup.set32(0, 0)
		// The 32 players (of their units at 2056: of the data of their players at 276; of the
		// player of the index 31, and others, or none).
		s.Players.ResetAll()
		var pis testMems
		for i := 0; i < 32; i++ {
			pis = append(pis, cmemAt(s.Players.NewRaw(100+i).C(), 4800))
		}
		var units testMems
		for i, pi := range pis {
			pi.set32(2056, 0)
			pi.set32(3644, 0)
			if i == 31 || r.IntN(8) == 0 {
				unit, ud := newObject(t), newCmem(t, 300)
				unit.set32(8, 4)
				ud.setPtr(276, pi)
				unit.setPtr(748, ud)
				pi.setPtr(2056, unit)
				units = append(units, unit)
			}
		}
		pi, unit := pis[31], cmemAt(unsafe.Pointer(uintptr(pis[31].u32(2056))), ctestObjectSize)
		var ret any
		if r.IntN(2) == 0 {
			// The monsters of the script (of their flags at 12, and their owner), or none.
			clear(vm.objs)
			mon := newObject(t)
			mon.set32(12, []uint32{0, 0x80, r.Uint32() & 0xFFFF}[r.IntN(3)])
			mon.set32(36, r.Uint32()&0xFFFF)
			if r.IntN(2) == 0 {
				s.ObjSetOwner((*server.Object)(unit.ptr(0)), (*server.Object)(mon.ptr(0)))
			}
			vm.objs[10] = (*server.Object)(mon.ptr(0))
			if r.IntN(4) == 0 {
				// (Of no unit of the player.)
				pi.set32(2056, 0)
			}
			vm.stack = vm.stack[:0]
			vm.PushI32(int32(10 + r.IntN(2)))
			ret = []any{ctest_nox_script_BecomeEnemy_516810(), mon.u32(12), units.ref(mon.u32(508)), len(vm.stack)}
		} else {
			// The items of the unit (of their classes at 8, of the next at 496), and the entries of
			// the journal of the player (of their flags at 72, of the next at 64 and the previous at
			// 68).
			var items testMems
			for i, n := 0, r.IntN(5); i < n; i++ {
				it := newObject(t)
				it.set32(8, []uint32{0, 0x40, 0x41, r.Uint32()}[r.IntN(4)])
				items = append(items, it)
			}
			if len(items) != 0 {
				h, _ := linkList(items, 496, -1)
				unit.set32(504, h)
			}
			var ents testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				e := newOwned(76)
				e.set16(72, uint16([]int{0, 2, 4, 8, 0x10, 0xE, r.IntN(0x10000)}[r.IntN(7)]))
				ents = append(ents, e)
			}
			for i, e := range ents {
				if i+1 < len(ents) {
					e.setPtr(64, ents[i+1])
				}
				if i > 0 {
					e.setPtr(68, ents[i-1])
				}
			}
			if len(ents) != 0 {
				pi.setPtr(3644, ents[0])
			}
			ctest_nox_script_StartupScreen_516600_A()
			var left []any
			for e := pi.u32(3644); e != 0; e = cmemAt(unsafe.Pointer(uintptr(e)), 76).u32(64) {
				left = append(left, cmemAt(unsafe.Pointer(uintptr(e)), 76).u16(72))
			}
			var deleted []uint32
			for _, p := range testDeleted {
				deleted = append(deleted, items.ref(uint32(p)))
			}
			ret = []any{startup.u32(0), left, deleted}
		}
		res = append(res, ret, nl.take(), net.sent())
	}
	require.Equal(t, "e08bf11483a73b5d8fc57ef4403ed88a6a8284cd", hashResults(res...))
}
