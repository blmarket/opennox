package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions that get values of tables (of kinds of maps, of square roots, of allies
// and summons), set the walls and buttons, and pause the game. The expected values are those of the
// original C code.

func TestTablesRootsPauses(t *testing.T) {
	s := newTestServer(t)
	render := noxflags.HasEngine(noxflags.EngineNoRendering)
	t.Cleanup(func() {
		if render {
			noxflags.SetEngine(noxflags.EngineNoRendering)
		} else {
			noxflags.UnsetEngine(noxflags.EngineNoRendering)
		}
	})
	var pauses []int
	old := Sub_413A00
	Sub_413A00 = func(a1 int) { pauses = append(pauses, a1) }
	t.Cleanup(func() { Sub_413A00 = old })
	buf := cvar(ctestvar_dword_5d4594_1193348()).restored(t)
	vals := []cmem{
		cmemmap(0x5D4594, 815092, 4).restored(t), cmemmap(0x5D4594, 1548452, 36).restored(t),
		cmemmap(0x5D4594, 739980, 8).restored(t), cmemmap(0x5D4594, 1049540, 4).restored(t),
		cmemmap(0x5D4594, 251740, 4).restored(t),
		// (Of the allies, of 32 of 16 bytes, and of the summons, of 4 of 32 bytes.)
		// (And the entry past the summons.)
		cmemmap(0x5D4594, 1200916, 32*16).restored(t), cmemmap(0x5D4594, 1321052, 5*32).restored(t),
	}
	// Tables (of kinds of maps, of values, of square roots) at 191836, 254952 and 155956, and the
	// button at 133484: not loaded for the tests.
	tables := []cmem{
		cmemmap(0x587000, 191836, 48).restored(t), cmemmap(0x587000, 254952, 4*16).restored(t),
		cmemmap(0x587000, 155956, 256).restored(t), cmemmap(0x587000, 133484, 4).restored(t),
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		setGameFlags(t, []noxflags.GameFlag{0, 0x40000, noxflags.GameFlag(r.Uint32())}[r.IntN(3)])
		if r.IntN(2) == 0 {
			noxflags.SetEngine(noxflags.EngineNoRendering)
		} else {
			noxflags.UnsetEngine(noxflags.EngineNoRendering)
		}
		pauses = pauses[:0]
		for _, m := range append(append([]cmem{}, vals...), tables...) {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		// (Of the kinds of maps, of a few flags.)
		for i := 0; i < 6; i++ {
			tables[0].set32(8*i, []uint32{0, 1, 2, 0x10, r.Uint32()}[r.IntN(5)])
		}
		vals[1].set32(32, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
		// (Allies and summons in use, of small ids, or not.)
		allies, summons := vals[5], vals[6]
		for i := 0; i < 32; i++ {
			allies.set32(16*i, uint32(r.IntN(8)))
			allies.set32(16*i+12, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
		}
		for i := 0; i < 5; i++ {
			summons.set32(32*i, uint32(r.IntN(8)))
			summons.set32(32*i+8, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
		}
		var ret any
		switch r.IntN(16) {
		case 0:
			ret = ctest_sub_43BDB0()
		case 1:
			ret = ctest_sub_4D0DE0(int32([]uint32{0, 1, 2, 0x10, r.Uint32()}[r.IntN(5)]))
		case 2:
			ret = ctest_sub_523960(int32(r.IntN(16)))
		case 3:
			vals[1].set32(32, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
			ret = ctest_sub_4D0D70()
		case 4:
			p := newCmem(t, 8)
			p.set32(0, r.Uint32())
			p.set32(4, r.Uint32())
			ctest_nox_xxx_mapWall_426A80((*mapPoint)(p.ptr(0)))
		case 5:
			ctest_nox_xxx_clientStoreLastButton_45DAD0(int32(r.Uint32()))
		case 6:
			// (Square roots of the bounds, of their neighbors, and random.)
			var roots []uint32
			for k := 0; k < 16; k++ {
				b := uint32(1) << (2 * k)
				roots = append(roots, ctest_sub_48C730(b-1), ctest_sub_48C730(b), ctest_sub_48C730(b+1))
			}
			ret = append(roots, ctest_sub_48C730(r.Uint32()))
		case 7:
			ret = ctest_sub_48C6B0(int32(r.IntN(0x20000))-0x10000, int32(r.IntN(0x20000))-0x10000)
		case 8:
			v := func() int32 { return int32(r.IntN(0x8000)) - 0x4000 }
			ret = ctest_sub_48C690(v(), v(), v(), v())
		case 9:
			ret = ctest_nox_xxx_unitSpriteCheckAlly_4951F0(int32(r.IntN(8)))
		case 10:
			p := ctest_sub_4C31D0(int32(r.IntN(8)))
			if p == nil {
				ret = "nil"
			} else {
				ret = memOff(0x5D4594, unsafe.Pointer(p))
			}
		case 11:
			dr := newCmem(t, ctestDrawableSize)
			dr.set32(128, uint32(r.IntN(8)))
			ret = ctest_nox_xxx_sprite_4C3220((*nox_drawable)(dr.ptr(0)))
		case 12:
			ret = ctest_sub_4C3260()
		case 13:
			buf.set32(0, 0)
			ret = ctest_sub_431370()
			if p := buf.u32(0); p != 0 {
				res = append(res, cmemAt(unsafe.Pointer(uintptr(p)), 4).clone())
				ctestFree(unsafe.Pointer(uintptr(p)))
			} else {
				res = append(res, "nil")
			}
			buf.set32(0, 0)
		case 14:
			ctest_sub_4138E0(int32(r.Uint32()))
		default:
			ctest_sub_445BA0()
		}
		res = append(res, ret, append([]int(nil), pauses...))
		for _, m := range append(append([]cmem{}, vals...), tables[3]) {
			res = append(res, m.clone())
		}
	}
	require.Equal(t, "3e3bc78640d7f533ebccb314953764149f6fa0da", hashResults(res...))
}
