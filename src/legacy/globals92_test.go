package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the updates and collides that delete objects (of their lifetimes,
// sparks, breaks and deaths), by their delete overrides or not. The expected values are those of
// the original C code.

var testDeathNeedSyncFunc = server.NewDeath("nox_xxx_unitNeedSync_4E44F0", func(obj *server.Object) {
	nox_xxx_unitNeedSync_4E44F0(asObjectC(obj))
})

func TestUpdatesCollidesDeletes(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(func() { s.Objs.UpdatableList = nil })
	// (The override of the deletes, at 724: of the syncs of the objects, at 152.)
	override := testDeathNeedSyncFunc
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		s.SetTickRate(uint32([]int{1, 30, 60}[r.IntN(3)]))
		testDeleted = testDeleted[:0]
		// Objects (of the classes that the Go code of the statuses marks without the server, of
		// the objects of the tests), of their data, teams and owners.
		var objs testMems
		for i := 0; i < 3; i++ {
			o := newObject(t)
			o.set32(8, []uint32{4, 0x400000, 0x20000000, 0x20000002, 0x400004}[r.IntN(5)])
			if i > 0 && r.IntN(4) == 0 {
				// (Of the class 1 of the collides: the others, not of the statuses.)
				o.set32(8, []uint32{1, 0x401}[r.IntN(2)])
			}
			o.set32(16, []uint32{0, 0x8000, 0x40, r.Uint32()}[r.IntN(4)])
			o.set32(20, []uint32{0, 1, 2, 2, 4, 4, 8, 8, 6, r.Uint32()}[r.IntN(10)])
			o.set32(112, r.Uint32())
			o.set32(128, s.Frame()-uint32([]int{0, 1, 2, 29, 30, 31, 100}[r.IntN(7)]))
			o.set32(136, s.Frame()+uint32([]int{-1, 0, 1}[r.IntN(3)]))
			o.set32(152, r.Uint32()&^1)
			for k := 0; k < 8; k++ {
				o[48+k] = uint8(r.IntN(3))
			}
			for k := 0; k < 32; k++ {
				o.set32(560+4*k, r.Uint32())
			}
			ud := newCmem(t, 16)
			ud.set32(0, uint32([]int{0, 1, 2, 29, 30, 99}[r.IntN(6)]))
			ud.set32(4, uint32([]int{-1, 0, 1, 2, 100}[r.IntN(5)]))
			ud.set32(12, uint32([]int{0, 4, 4, 3, r.IntN(8)}[r.IntN(5)]))
			o.setPtr(748, ud)
			if r.IntN(2) == 0 {
				(*server.Object)(o.ptr(0)).Death = override
			}
			objs = append(objs, o)
		}
		// (Of owners of the objects, or none: of the next ones only, as the chains of the owners of
		// the teams are of no cycles.)
		for i, o := range objs[:2] {
			if r.IntN(2) == 0 {
				o.setPtr(508, objs[i+1+r.IntN(2-i)])
			}
		}
		// The list of the updatable objects (of their nexts at 476 and prevs at 480), of the objects
		// or not (at 484).
		s.Objs.UpdatableList = nil
		var prev cmem
		for _, o := range objs {
			o.set32(484, 0)
			if r.IntN(3) == 0 {
				continue
			}
			o.set32(484, 1)
			if prev == nil {
				s.Objs.UpdatableList = (*server.Object)(o.ptr(0))
			} else {
				prev.setPtr(476, o)
				o.setPtr(480, prev)
			}
			prev = o
		}
		// (Of the fillers, of no Go memory: the Go code stores its pointers over them.)
		for _, o := range objs {
			o.set32(520, uint32(ctestFillers[r.IntN(2)]))
		}
		a := objs[0]
		switch r.IntN(8) {
		case 0, 1:
			ctest_nox_xxx_updateLifetime_53B8F0(a.addr(0))
		case 2, 3:
			var a2 int32
			if r.IntN(5) != 0 {
				a2 = objs[r.IntN(3)].addr(0)
			}
			ctest_nox_xxx_collideDie_4E99B0(a.addr(0), a2)
		case 4:
			ctest_nox_xxx_updateSpark_53ADC0(a.addr(0))
		default:
			ctest_nox_xxx_updateBreakAndRemove_53DC30(a.ptr(0))
		}
		var deleted []any
		for _, p := range testDeleted {
			deleted = append(deleted, objs.ref(uint32(p)))
		}
		res = append(res, deleted, objs.ref(uint32(uintptr(unsafe.Pointer(s.Objs.UpdatableList)))))
		for _, o := range objs {
			res = append(res, o[8:24].clone(), o.u32(112), o.u32(136), o.u32(152), o[560:688].clone())
			for _, off := range []int{476, 480, 484, 520} {
				res = append(res, objs.ref(o.u32(off)))
			}
			res = append(res, cmemAt(unsafe.Pointer(uintptr(o.u32(748))), 16).clone())
		}
	}
	require.Equal(t, "8eafaab05526b92788e3e4684b90180c5808c706", hashResults(res...))
}
