package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the updates of opens and breaks of objects (of their statuses), and
// the buffs of the spells of enchantments. The expected values are those of the original C code.

func TestUpdatesOpensBreaksBuffs(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(func() { s.Objs.UpdatableList = nil })
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		// (Of words below the binary, of no Go memory: the updates return them as pointers, of the
		// stacks of the GC.)
		const low = 0x07FFFFFF
		s.SetFrame(r.Uint32() & low)
		s.SetTickRate(uint32([]int{1, 30, 60}[r.IntN(3)]))
		// Objects (of the classes that the Go code of the statuses marks without the server, of
		// the objects of the tests), of their statuses at 20 and flags at 16.
		var objs testMems
		for i := 0; i < 3; i++ {
			o := newObject(t)
			o.set32(8, []uint32{4, 0x400000, 0x20000000, 0x20000002, 0x400004}[r.IntN(5)])
			o.set32(16, []uint32{0, 0x8000, 0x8040, 0x40, r.Uint32() & low}[r.IntN(5)])
			o.set32(20, []uint32{0, 1, 2, 4, 8, 6, 0xC, 0xE, 0x102, r.Uint32() & low}[r.IntN(10)])
			o.set32(136, s.Frame()+uint32([]int{-1, 0, 1}[r.IntN(3)]))
			o.set32(152, r.Uint32())
			o.set32(340, r.Uint32()&r.Uint32())
			for k := 0; k < 32; k++ {
				o.set32(560+4*k, r.Uint32())
			}
			objs = append(objs, o)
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
		var ret any
		switch r.IntN(5) {
		case 0, 1:
			ret = uint32(uintptr(ctest_nox_xxx_updateOpen_53DBB0(a.ptr(0))))
		case 2, 3:
			ret = uint32(uintptr(ctest_nox_xxx_updateBreak_53DB30(a.ptr(0))))
		default:
			// (The spell of an enchantment, or of none.)
			a2 := int32(server.EnchantID(r.IntN(32)).Spell())
			if r.IntN(4) == 0 {
				a2 = int32(r.IntN(140))
			}
			var a1 int32
			if r.IntN(8) != 0 {
				a1 = a.addr(0)
			}
			ret = ctest_sub_540CE0((*nox_object_t)(intPtr(a1)), a2)
		}
		res = append(res, ret, objs.ref(uint32(uintptr(unsafe.Pointer(s.Objs.UpdatableList)))))
		for _, o := range objs {
			res = append(res, o[8:24].clone(), o.u32(136), o.u32(152), o[560:688].clone())
			for _, off := range []int{476, 480, 484, 520} {
				res = append(res, objs.ref(o.u32(off)))
			}
		}
	}
	require.Equal(t, "44a6fc7b3e89a50eb0bc031fbf327932c4e8ca5a", hashResults(res...))
}
