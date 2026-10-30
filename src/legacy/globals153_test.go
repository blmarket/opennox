package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the updates of the objects for the new players. The expected values
// are those of the original C code.

func TestObjectsNewPlayer(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(func() { s.Objs.List = nil })
	setTestTypes(t, s, "Sword", "Bow", "Wolf")
	types := []uint16{uint16(s.Types.IndByID("Sword")), uint16(s.Types.IndByID("Bow")), uint16(s.Types.IndByID("Wolf"))}
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		a1 := []int{0, 1, 5, 31, r.IntN(32)}[r.IntN(5)]
		// Objects of the server (of their types at 4, classes at 8, subclasses at 12, flags at 16,
		// statuses at 20, heights at 104, fields at 132, buffs at 340, healths at 556, and the bits
		// of the players at 148, 152 and 560), of the types of the test.
		var objs testMems
		for i, n := 0, r.IntN(5); i < n; i++ {
			o := newObject(t)
			setObjServer(t, o, s)
			o.set16(4, types[r.IntN(len(types))])
			o.set32(8, []uint32{0, 0x400000, 0x20000000, 0x20400000, 0x20400002, 0x400100, r.Uint32()}[r.IntN(7)])
			o.set32(12, []uint32{0, 0x400, 0x1000, r.Uint32() & 0xFFFF}[r.IntN(4)])
			o.set32(16, []uint32{0, 0x1000000, r.Uint32() & 0xFFFF}[r.IntN(3)])
			o.set32(20, []uint32{0, 1, r.Uint32() & 0xFFFF}[r.IntN(3)])
			o.set32(104, []uint32{0, 0x3F800000, 0x80000000}[r.IntN(3)])
			o.set32(132, []uint32{0, 1, r.Uint32() & 0xFFFF}[r.IntN(3)])
			o.set32(340, []uint32{0, 1, r.Uint32() & 0xFFFF}[r.IntN(3)])
			if r.IntN(3) == 0 {
				o.setPtr(556, newCmem(t, 32))
			}
			o.set32(148, r.Uint32())
			o.set32(152, r.Uint32())
			for k := 0; k < 32; k++ {
				o.set32(560+4*k, r.Uint32())
			}
			objs = append(objs, o)
		}
		h, _ := linkList(objs, ctestObjectNext, -1)
		s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
		ctest_sub_4DE410(int32(a1))
		var words []uint32
		for _, o := range objs {
			words = append(words, o.u32(148), o.u32(152))
			for k := 0; k < 32; k++ {
				words = append(words, o.u32(560+4*k))
			}
		}
		res = append(res, a1, words)
	}
	require.Equal(t, "a80e40e8a6fd584141c3c9895e23270af5af6c63", hashResults(res...))
}
