package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/binfile"
)

// Unit tests of C functions of the classes of the types of things of the client, the calls of the
// functions of windows, and the shows and hides of windows (of the observers, the flags and the
// selections of characters). The expected values are those of the original C code.

// testThingTypes makes the n types of things of the client of tc (of the indexes 1 to n, of the
// names a, b, ...), as their memory, freed at the end of the test.
func testThingTypes(t testing.TB, tc *client.Client, n int) []cmem {
	var names []string
	for i := 0; i < n; i++ {
		names = append(names, string(rune('a'+i)))
	}
	return testThingTypesNamed(t, tc, names...)
}

// testThingTypesNamed makes the types of things of the names of the client of tc (of the indexes
// from 1), as their memory, freed at the end of the test.
func testThingTypesNamed(t testing.TB, tc *client.Client, names ...string) []cmem {
	tc.Things.Nox_things_free_44C580_B()
	t.Cleanup(tc.Things.Nox_things_free_44C580_B)
	var res []cmem
	for i, name := range names {
		// The name (of a string of 8 bits), and no fields, freed with the file.
		p, _ := alloc.Malloc(uintptr(1 + len(name)))
		data := cmemAt(p, 1+len(name))
		data[0] = uint8(len(name))
		copy(data[1:], name)
		f := binfile.NewMemFile(data.ptr(0), len(data))
		require.NoError(t, tc.Things.ReadType(f, nil))
		f.Free()
		res = append(res, cmemAt(tc.Things.TypeByInd(i+1).C(), int(unsafe.Sizeof(client.ObjectType{}))))
	}
	return res
}

func TestThingClassesWindowCalls(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	types := testThingTypes(t, GetClient().Cli(), 4)
	page := cvar(ctestvar_dword_587000_87408()).restored(t)
	list := cvar(ctestvar_nox_wol_wnd_gameList_815012()).restored(t)
	flags := cvar(ctestvar_dword_5d4594_1045604()).restored(t)
	flagsOn := cmemmap(0x5D4594, 1045608, 4).restored(t)
	sel := cvar(ctestvar_dword_5d4594_1090048()).restored(t)
	selMode := cvar(ctestvar_dword_5d4594_1090120()).restored(t)
	pinfo := cvar(ctestvar_dword_8531A0_2576()).restored(t)
	obs := cvar(ctestvar_dword_5d4594_1193712()).restored(t)
	chars := cvar(ctestvar_dword_5d4594_1321228()).restored(t)
	// The functions of Go that the C code calls, of their calls.
	var calls []any
	old4703F0, old4C3B70, old413A00 := Sub_4703F0, Sub_4C3B70, Sub_413A00
	Sub_4703F0 = func() { calls = append(calls, "4703F0") }
	Sub_4C3B70 = func() { calls = append(calls, "4C3B70") }
	Sub_413A00 = func(a1 int) { calls = append(calls, "413A00", a1) }
	t.Cleanup(func() { Sub_4703F0, Sub_4C3B70, Sub_413A00 = old4703F0, old4C3B70, old413A00 })
	var resp uintptr
	// fnc94 records the events of the windows, and gives resp (of none for 0).
	fnc94 := func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if e, ok := ev.(*gui.StaticTextSetText); ok {
			// Of the text (of a pointer), as the string.
			calls = append(calls, tg.refWin(win), ev.EventCode(), e.Str, e.Val)
		} else {
			a1, a2 := ev.EventArgsC()
			calls = append(calls, tg.refWin(win), ev.EventCode(), tg.ref(uint32(a1)), tg.ref(uint32(a2)))
		}
		if resp == 0 {
			return nil
		}
		return gui.RawEventResp(resp)
	}
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		tg.reset()
		tg.g.ValXXX = r.IntN(2)
		resp = []uintptr{0, 1, 0xFFFFFFFF}[r.IntN(3)]
		// Windows (of flags, and of the function or not), of children.
		n := 1 + r.IntN(3)
		for i := 0; i < n; i++ {
			var fnc gui.WindowFunc
			if r.IntN(3) != 0 {
				fnc = fnc94
			}
			win := tg.g.NewWindowRaw(nil, gui.StatusFlags([]uint32{0, 0x10, 0x10, 0x8, 0x18, 0x1}[r.IntN(6)]), 0, 0, 10, 10, fnc)
			tg.wins = append(tg.wins, win)
		}
		for i := 0; i < r.IntN(4); i++ {
			tg.add(tg.wins[r.IntN(n)], uint(8810+r.IntN(4)), []uint32{0, 0x10, 0x20}[r.IntN(3)])
		}
		// Of the calls after the inits of the windows.
		calls = nil
		win := func() uint32 {
			if k := r.IntN(len(tg.wins) + 1); k < len(tg.wins) {
				return uint32(uintptr(tg.wins[k].C()))
			}
			return 0
		}
		// The classes (at 32) and the subclasses (at 36) of the types.
		for _, typ := range types {
			typ.set32(32, []uint32{0, 0x400000, 0x20000000, 0x20400000, r.Uint32()}[r.IntN(5)])
			typ.set32(36, []uint32{0, 0x8, 0x10, 0x18, 0x4, r.Uint32()}[r.IntN(6)])
		}
		var ret any
		switch r.IntN(10) {
		case 0, 1, 2:
			i := int32([]int{-1, 0, 1, 2, 3, 4, 5, int(r.Uint32())}[r.IntN(8)])
			ret = []any{ctest_sub_44D040(i), ctest_sub_44D060(i), ctest_sub_44D090(i)}
		case 3:
			// The text (of 16 bits, of a zero after it), or none.
			var text int32
			if r.IntN(4) != 0 {
				str := newCmem(t, 8)
				for i := 0; i < r.IntN(4); i++ {
					str.set16(2*i, uint16('a'+r.IntN(26)))
				}
				text = str.addr(0)
			}
			ret = ctest_sub_46AEE0((*nox_window)(intPtr(int32(win()))), text)
		case 4:
			ret = ctest_sub_46DC00((*nox_window)(intPtr(int32(win()))), uint8(r.Uint32()), int32(r.Uint32()))
		case 5:
			page.set32(0, uint32(r.IntN(3)))
			list.set32(0, win())
			ctest_sub_4379C0()
		case 6:
			flags.set32(0, win())
			flagsOn.set32(0, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
			ret = []any{ctest_sub_455C10(), flagsOn.u32(0)}
		case 7:
			sel.set32(0, win())
			selMode.set32(0, uint32(r.IntN(3)))
			ctest_sub_4705B0()
			ret = selMode.u32(0)
		case 8:
			// The player of the client (of its flags at 3680), or none.
			pi := newCmem(t, 3684)
			pi.set32(3680, []uint32{0, 1, 2, 3, r.Uint32()}[r.IntN(5)])
			pinfo.set32(0, 0)
			if r.IntN(4) != 0 {
				pinfo.setPtr(0, pi)
			}
			obs.set32(0, win())
			ret = ctest_nox_xxx_cliToggleObsWindow_4357A0()
		default:
			chars.set32(0, win())
			ctest_sub_4C4260()
		}
		res = append(res, ret, calls, tg.state())
	}
	require.Equal(t, "0fed0473e5792ca5419c7742b4beceae007b1da3", hashResults(res...))
}
