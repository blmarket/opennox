package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that apply the engage and disengage effects of the modifiers of items
// (of their 2 modifiers, by their functions). The expected values are those of the original C
// code.

func TestEngageDisengageEffects(t *testing.T) {
	s := newTestServer(t)
	snd := traceSounds(t, s)
	// (The functions of the effects, of the disengages of enchantments, of their sounds and the
	// effects at 440 of the owners.)
	fns := []uint32{
		0,
		uint32(uintptr(ctestfn_sub_4DFDB0())),
		uint32(uintptr(ctestfn_sub_4DFE10())),
		uint32(uintptr(ctestfn_nox_xxx_modifFireProtection_4DFD40())),
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		snd.evs = snd.evs[:0]
		// An owner (of its effects at 440, and an inventory of none, at 504).
		a2 := newObject(t)
		a2[440] = uint8(r.Uint32())
		// An item, of 2 modifiers (at 8 of its init data at 692), of the functions of engages at
		// 112 and disengages at 116, or none.
		item := newObject(t)
		data := newCmem(t, 16)
		item.setPtr(692, data)
		var mods testMems
		// (Whether the last one calls its function: then the result is of it.)
		called := false
		engage := r.IntN(2) == 0
		for k := 0; k < 2; k++ {
			if r.IntN(4) == 0 {
				continue
			}
			m := newCmem(t, 120)
			m.set32(112, fns[r.IntN(len(fns))])
			m.set32(116, fns[r.IntN(len(fns))])
			data.setPtr(8+4*k, m)
			mods = append(mods, m)
			called = k == 1 && (engage && m.u32(112) != 0 || !engage && m.u32(116) != 0)
		}
		var ret int32
		if engage {
			ret = ctest_nox_xxx_itemApplyEngageEffect_4F2FF0((*nox_object_t)(item.ptr(0)), a2.addr(0))
		} else {
			ret = ctest_nox_xxx_itemApplyDisengageEffect_4F3030((*nox_object_t)(item.ptr(0)), a2.addr(0))
		}
		// (The result is of the last modifier (or none), or of its function: of none of the
		// disengages, which return no values.)
		if called {
			ret = 0
		}
		res = append(res, mods.ref(uint32(ret)), a2[440], snd.take(testMems{a2, item}))
	}
	require.Equal(t, "fe030caa1547a36010185c8bcaa4c6c81c88d7ac", hashResults(res...))
}
