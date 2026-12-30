package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the names of the logs, the copies of words, the types of the
// missiles, the uses of the glyphs, and the closes of the window of the sanctuaries. The expected
// values are those of the original C code.

func TestLogsCopiesGlyphsSanctuary(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	testThingTypesNamed(t, GetClient().Cli(), "ArcherBolt", "Glyph", "ArcherArrow", "Bow", "CrossBow")
	icon := newCmem(t, 4)
	oldIcon, old57B370 := Nox_xxx_spellIcon_424A90, Sub_57B370
	var calls []any
	Nox_xxx_spellIcon_424A90 = func(ind int) unsafe.Pointer { calls = append(calls, "icon", ind); return icon.ptr(0) }
	pickup := byte(0)
	Sub_57B370 = func(cl object.Class, sub object.SubClass, typ int) byte {
		calls = append(calls, "57B370", uint32(cl), uint32(sub), typ)
		return pickup
	}
	t.Cleanup(func() { Nox_xxx_spellIcon_424A90, Sub_57B370 = oldIcon, old57B370 })
	logName := cmemmap(0x5D4594, 251636, 16).restored(t)
	types := cmemmap(0x5D4594, 1203828, 32).restored(t)
	v1203840 := cvar(ctestvar_dword_5d4594_1203840()).restored(t)
	v1203836 := cvar(ctestvar_dword_5d4594_1203836()).restored(t)
	glyph := cmemmap(0x5D4594, 2523880, 4).restored(t)
	player := cmemmap(0x852978, 8, 4).restored(t)
	pinfo := cvar(ctestvar_dword_8531A0_2576()).restored(t)
	allow := cvar(ctestvar_nox_cheat_allowall()).restored(t)
	sanct := cvar(ctestvar_dword_5d4594_1305680()).restored(t)
	help := cvar(ctestvar_nox_server_sanctuaryHelp_54276()).restored(t)
	other := cvar(ctestvar_dword_5d4594_1046492()).restored(t)
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		tg.reset()
		calls = nil
		var ret any
		switch r.IntN(5) {
		case 0:
			for i := range logName {
				logName[i] = uint8(r.Uint32())
			}
			p := ctest_sub_413890()
			ret = []any{p == nil, logName.clone()}
		case 1:
			// (Its result for no words to copy is of no value: not of them.)
			src, dst := newCmem(t, 24), newCmem(t, 24)
			for i := range src {
				src[i] = uint8(r.Uint32())
				dst[i] = 0xEE
			}
			n := uint32(r.IntN(21))
			v := ctest_sub_476D70(dst.ptr(0), src.ptr(0), n)
			ret = []any{dst.clone()}
			if n != 0 {
				ret = []any{v, dst.clone()}
			}
		case 2:
			for i := range types {
				types[i] = 0
			}
			for i := 16; i < 32; i += 4 {
				types.set32(i, []uint32{0, 0, 7}[r.IntN(3)])
			}
			v1203840.set32(0, r.Uint32())
			v1203836.set32(0, r.Uint32())
			ret = []any{ctest_sub_4958F0() == icon.addr(0), types.u32(0) == uint32(icon.addr(0)), types[16:32].clone(), v1203840.u32(0), v1203836.u32(0)}
		case 3:
			// The drawable (of its type at 108, class at 112, and subclass at 116), the drawable of
			// the player, and the player of the client (of its class at 2251), or none.
			glyph.set32(0, []uint32{0, 0, 2, 3}[r.IntN(4)])
			d := newCmem(t, 120)
			d.set32(108, uint32(r.IntN(4)))
			d.set32(112, r.Uint32())
			d.set32(116, r.Uint32())
			player.set32(0, 0)
			if r.IntN(5) != 0 {
				player.setPtr(0, newCmem(t, 4))
			}
			pi := newCmem(t, 3684)
			pi[2251] = uint8(r.IntN(4))
			pinfo.set32(0, 0)
			if r.IntN(5) != 0 {
				pinfo.setPtr(0, pi)
			}
			allow.set32(0, []uint32{0, 0, 1}[r.IntN(3)])
			pickup = uint8(r.Uint32())
			var p unsafe.Pointer
			if r.IntN(6) != 0 {
				p = d.ptr(0)
			}
			ret = []any{ctest_sub_57B450((*nox_drawable)(p)), glyph.u32(0)}
		default:
			// The window of the sanctuaries (of its child 4104, of its style at 44), or none, and
			// another one.
			sanct.set32(0, 0)
			if r.IntN(4) != 0 {
				root := tg.add(nil, 0, []uint32{0, 0x10}[r.IntN(2)])
				tg.add(tg.wins[0], 4104, 0)
				cmemAt(tg.wins[1].C(), 48).set32(36, []uint32{0, 4, r.Uint32()}[r.IntN(3)])
				if r.IntN(2) == 0 {
					tg.wins[0].Capture(true)
				}
				sanct.set32(0, root)
			}
			other.set32(0, 0)
			if r.IntN(2) == 0 {
				// (Focusable, of its function.)
				w := tg.g.NewWindowRaw(nil, gui.StatusFlags([]uint32{0, 0x10}[r.IntN(2)]), 0, 0, 10, 10, focusable)
				tg.wins = append(tg.wins, w)
				other.set32(0, uint32(uintptr(w.C())))
				if r.IntN(2) == 0 {
					tg.g.Focus(w)
				}
			}
			help.set32(0, r.Uint32())
			setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, r.Uint32()}[r.IntN(3)]))
			ret = []any{ctest_sub_49C7A0(), sanct.u32(0), help.u32(0)}
		}
		res = append(res, ret, calls, tg.state())
	}
	require.Equal(t, "c0174decbea779ebc456a47c980ebd1410b35754", hashResults(res...))
}
