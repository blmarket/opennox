package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME2.c that use globals. The expected values are those of the
// original C code.

func TestGame2Globals(t *testing.T) {
	g122848 := cvar(ctestvar_dword_587000_122848()).restored(t)
	g831092 := cvar(ctestvar_dword_5d4594_831092()).restored(t)
	g126996 := cvar(ctestvar_dword_587000_126996()).restored(t)
	g1046492 := cvar(ctestvar_dword_5d4594_1046492()).restored(t)
	g1047520 := cvar(ctestvar_dword_5d4594_1047520()).restored(t)
	g1046868 := cvar(ctestvar_dword_5d4594_1046868()).restored(t)
	g1046872 := cvar(ctestvar_dword_5d4594_1046872()).restored(t)
	var res []any
	for _, v := range []uint32{0, 1, 2, 0x80000000, 0xFFFFFFFF} {
		g122848.set32(0, v+1)
		ctest_sub_44D960()
		require.Equal(t, int32(0), ctest_sub_44D990())
		g831092.set32(0, v)
		res = append(res, ctest_sub_44D970(), g122848.u32(0))
		g122848.set32(0, v)
		require.Equal(t, int32(v), ctest_sub_44D990())

		g126996.set32(0, v+1)
		ctest_sub_453050()
		require.Equal(t, int32(0), ctest_sub_453070())
		ctest_nox_xxx____setargv_9_453060()
		require.Equal(t, int32(1), ctest_sub_453070())
		g126996.set32(0, v)
		require.Equal(t, int32(v), ctest_sub_453070())

		g1046492.set32(0, v)
		require.Equal(t, bool2int32(v != 0), ctest_sub_459DA0())
		g1047520.set32(0, v)
		require.Equal(t, int32(v), ctest_sub_45D9B0())

		g1046868.set32(0, v)
		g1046872.set32(0, v)
		require.Equal(t, int32(0), ctest_nox_xxx_bookClickSpell_45B1F0())
		require.Equal(t, []uint32{0, 0}, []uint32{g1046868.u32(0), g1046872.u32(0)})
		require.Equal(t, int32(1), ctest_nox_xxx_bookClickCreature_45B200())
		require.Equal(t, []uint32{1, 1}, []uint32{g1046868.u32(0), g1046872.u32(0)})
	}
	require.Equal(t, "7549cd6f98124d1c443f9372e05c473543b74668", hashResults(res...))
}

func TestGame2Windows(t *testing.T) {
	unk1 := cvar(ctestvar_nox_win_unk1()).restored(t)
	btns := cvar(ctestvar_nox_xxx_aClosewoodengat_587000_133480()).restored(t)
	w := newCmem(t, ctestWindowSize)
	unk1.set32(0, 0)
	require.Equal(t, int32(0), ctest_sub_45CFC0())
	unk1.setPtr(0, w)
	for _, f := range []uint32{0, 0x10, 0xFFFFFFEF, 0xFFFFFFFF} {
		w.set32(4, f)
		require.Equal(t, bool2int32(f&0x10 == 0), ctest_sub_45CFC0())
	}
	b := newCmem(t, 204)
	btns.setPtr(0, b)
	for _, v := range []uint8{0, 1, 0x80, 0xFF} {
		b.set8(200, v)
		require.Equal(t, int32(v), ctest_nox_xxx_buttonsGetSelectedRow_45E180())
	}
}

func TestGame2Sounds(t *testing.T) {
	on := cvar(ctestvar_dword_5d4594_1045432()).restored(t)
	free := cvar(ctestvar_dword_5d4594_1045436()).restored(t)
	head := cmemmap(0x5D4594, 840612, 12).restored(t)
	cmemmap(0x5D4594, 840628, 200*1023).restored(t)

	on.set32(0, 0)
	require.Nil(t, ctest_nox_xxx_draw_452270(0))
	require.Equal(t, int32(0), ctest_sub_4522A0(nil))
	require.Nil(t, ctest_sub_452230())
	on.set32(0, 1)
	for _, a := range []int32{-1, 0, 1, 1022, 1023, -0x80000000} {
		var exp []byte
		if a >= 0 && a < 1023 {
			exp = cmemmap(0x5D4594, uintptr(840628+200*a), 4)
		}
		require.Equal(t, ptrOf(exp), ctest_nox_xxx_draw_452270(a))
	}
	a1 := newCmem(t, 68)
	a1.set32(64, 0xABCD)
	require.Equal(t, int32(0xABCD), ctest_sub_4522A0((*soundEvent)(intPtr(a1.addr(0)))))

	var res []any
	for seed := uint64(0); seed < 200; seed++ {
		r := newTestRand(seed)
		fh := newCmem(t, 4)
		fh.set32(0, 0xEE)
		free.setPtr(0, fh)
		on.set32(0, uint32(r.IntN(4)))
		ctest_nox_common_list_clear_425760((*nox_list_item_t)(head.ptr(0)))
		mems := testMems{fh}
		for i := 0; i < r.IntN(5); i++ {
			it := newCmem(t, 288)
			it.set32(4+24, uint32(r.IntN(4)))
			it.set32(4+280, 0xEE)
			ctest_sub_425900(head.ptr(0), it.ptr(4))
			mems = append(mems, it)
		}
		ret := ctest_sub_452230()
		if on.u32(0) != 0 {
			require.Equal(t, head.ptr(0), ret)
		} else {
			require.Nil(t, ret)
		}
		mems = append(mems, head)
		res = append(res, mems.words())
	}
	require.Equal(t, "34fecdf6f776047a235cb4fbf34a1cc18049e467", hashResults(res...))

	// One sound back to the free list.
	fh, it := newCmem(t, 4), newCmem(t, 288)
	free.setPtr(0, fh)
	fh.set32(0, 0x1234)
	ctest_nox_common_list_clear_425760((*nox_list_item_t)(head.ptr(0)))
	ctest_sub_425900(head.ptr(0), it.ptr(4))
	it.set32(4+280, 7)
	require.Equal(t, it.addr(0), ctest_sub_451FE0(it.addr(4)))
	require.Equal(t, []uint32{uint32(it.addr(0)), 0x1234, 0, uint32(head.addr(0))}, []uint32{fh.u32(0), it.u32(0), it.u32(4 + 280), head.u32(0)})
}
