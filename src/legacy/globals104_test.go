package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that set the modifiers of items (of their init data, for weapons,
// armor and team bases), and mark them. The expected values are those of the original C code.

func TestModifSetItemAttrs(t *testing.T) {
	s := newTestServer(t)
	names := []string{"Wolf", "TeamBase", "Chest"}
	setTestTypes(t, s, names...)
	var inds []uint16
	for _, n := range names {
		inds = append(inds, uint16(s.Types.ByID(n).Ind2()))
	}
	// (The type of the team bases, found once.)
	base := cmemmap(0x5D4594, 1564960, 8).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		switch r.IntN(4) {
		case 0:
			base.set32(0, 0)
		case 1:
			// (Of another type found: below the binary, of no Go memory, as the C code returns it
			// as a pointer, of the stacks of the GC.)
			base.set32(0, []uint32{5, 0x01000000, r.Uint32() & 0x07FFFFFF}[r.IntN(3)])
		}
		// An item (of a type and server, of the classes of weapons, armor and the marks), of its
		// flags at 12, and its init data at 692.
		o := newObject(t)
		setObjServer(t, o, s)
		o.set16(4, inds[r.IntN(len(inds))])
		o.set32(8, []uint32{0, 0x1000, 0x1000000, 0x2000000, 0x10000000, 0x400000, 0x20001000, 4, r.Uint32()}[r.IntN(9)])
		o.set32(12, []uint32{0, 1, 0x10000, 0x4000000, 0x80000, r.Uint32()}[r.IntN(6)])
		o.set32(148, r.Uint32())
		o.set32(152, r.Uint32()&^1)
		for k := 0; k < 32; k++ {
			o.set32(560+4*k, r.Uint32())
		}
		data := newCmem(t, 24)
		for i := range data {
			data[i] = 0xEE
		}
		o.setPtr(692, data)
		// The modifiers (of 4, and a word past them), or none.
		a2 := newCmem(t, 20)
		for i := 0; i < 5; i++ {
			if r.IntN(3) == 0 {
				a2.set32(4*i, []uint32{0x01000000, 0x10000, r.Uint32() & 0xFFFFFF}[r.IntN(3)])
			}
		}
		mems := testMems{o, data, a2}
		ret := mems.ref(uint32(uintptr(ctest_nox_xxx_modifSetItemAttrs_4E4990((*nox_object_t)(o.ptr(0)), (*server.ModifierInitData)(a2.ptr(0))))))
		res = append(res, ret, o.u32(152), o[560:692].clone(), data.clone(), base.u32(0) == uint32(inds[1]), base.u32(4))
	}
	require.Equal(t, "a86c3537f8f525a30fbd88f31677c2c1e62bd463", hashResults(res...))
}
