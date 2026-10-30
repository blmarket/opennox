package legacy

import (
	"strconv"
	"testing"
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the lists of the spells and the objects of the options of the
// servers, the moves of the buttons of the modes of their window, the headings of the ranks, and
// the sets of the settings of the servers. The expected values are those of the original C code.

// tree is the links of the windows of the test GUI (their parents, prevs, nexts and last
// children), as refs.
func (tg *testGUI) tree() []any {
	var res []any
	for _, w := range tg.wins {
		res = append(res, tg.refWin(w.Parent()), tg.refWin(w.Prev()), tg.refWin(w.Next()), tg.refWin(w.Field100()))
	}
	return res
}

// words36 are the words at 36 of the windows of the test GUI (the flags of their draw data).
func (tg *testGUI) words36() []any {
	var res []any
	for _, w := range tg.wins {
		res = append(res, cmemAt(w.C(), 40).u32(36))
	}
	return res
}

func TestServOptsListsRanksSettings(t *testing.T) {
	s := newTestServer(t)
	tg := newTestGUI(t)
	tg.asClient(t)
	// The spells of the indexes 1 to 136 (of some of them, in the map of the server), of the
	// titles "S1" to "S136".
	var ids []spell.ID
	for id := spell.ID(1); id <= 136; id++ {
		ids = append(ids, id)
	}
	defs := setTestSpells(t, s, ids...)
	all := make(map[spell.ID]*server.SpellDef)
	for id, d := range defs {
		d.Title = "S" + strconv.Itoa(int(id))
		all[id] = d
	}
	// The settings: the bytes (at 1045452) and the word (at 1045456) of the flags of the objects,
	// the limits of the lists of the objects (at 1045472), the flags of the spells (of 20 bytes, at
	// 1045488), and the memory around them; the index of the limits (at 1045460).
	settings := cmemmap(0x5D4594, 1045440, 80).restored(t)
	for i := range settings {
		settings[i] = 0
	}
	limIdx := cvar(ctestvar_dword_5d4594_1045460()).restored(t)
	// The list boxes of the spells (at 1045480) and the objects (at 1045464), and the windows of
	// their buttons (at 1045484 and 1045468).
	spellList := cvar(ctestvar_dword_5d4594_1045480()).restored(t)
	spellWin := cvar(ctestvar_dword_5d4594_1045484()).restored(t)
	objList := cvar(ctestvar_dword_5d4594_1045464()).restored(t)
	objWin := cvar(ctestvar_dword_5d4594_1045468()).restored(t)
	// The window of the options of the servers (at 1046492).
	optsWin := cvar(ctestvar_dword_5d4594_1046492()).restored(t)
	// The windows of the headings of the ranks (at 1090060, of 2 columns of 5 rows, interleaved),
	// and the mode of the ranks (at 1090120).
	rankWins := cmemmap(0x5D4594, 1090060, 40).restored(t)
	rankMode := cvar(ctestvar_dword_5d4594_1090120()).restored(t)
	// The empty texts of the headings (of 4 bytes, at 147124 to 147140 and at 147188 of 0x587000,
	// not loaded for the tests), as texts of a char of their own.
	rankTexts := cmemmap(0x587000, 147124, 68).restored(t)
	for i := range rankTexts {
		rankTexts[i] = 0
	}
	for i, off := range []int{0, 4, 8, 12, 16, 64} {
		rankTexts.set16(off, uint16('a'+i))
	}
	// The table of the functions of the settings (at 180016 of 0x587000, of 6 entries here) and
	// its index (at 1316704).
	table := cmemmap(0x587000, 180016, 24).restored(t)
	tableIdx := cvar(ctestvar_dword_5d4594_1316704()).restored(t)
	// The list box (as a window of 40 bytes, of its data at 32), its data (of its items at 24, its
	// count at 44 and its value at 54), and its items (of 524 bytes, of their values at 0 and their
	// titles at 4); the settings of the servers (of 52 bytes) to set.
	lb, lbData, items := newCmem(t, 40), newCmem(t, 56), newCmem(t, 524*40)
	lb.setPtr(32, lbData)
	lbData.setPtr(24, items)
	arg := newCmem(t, 52)
	// The events of the windows of the headings (of the texts of strings, as the strings).
	var calls []any
	fnc94 := func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		a1, a2 := ev.EventArgsC()
		var v any = uint32(a1)
		if a1 >= 0x10000 {
			v = GoWStringP(unsafe.Pointer(a1))
		}
		calls = append(calls, tg.refWin(win), ev.EventCode(), v, uint32(a2))
		return nil
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		tg.reset()
		tg.g.ValXXX = r.IntN(2)
		calls = nil
		// newWin adds a window of the id (of the parent, if any), of random flags and word at 36.
		newWin := func(parent *gui.Window, id uint) *gui.Window {
			tg.add(parent, id, []uint32{0, 0x10, 0x10, 0x8, 0x18, 0x1}[r.IntN(6)])
			w := tg.wins[len(tg.wins)-1]
			cmemAt(w.C(), 40).set32(36, []uint32{0, 4, 0xFB, 0xFFFFFFFF, r.Uint32()}[r.IntN(5)])
			return w
		}
		// newButtons adds the windows of the 14 ids from first (of some missing, of miss), some
		// of them as windows of the top before the root, the others as children of the root or
		// of one of them, and some windows of these ids again (of the top after the root, or in
		// the tree), and is the root.
		newButtons := func(first uint, miss func(k int) bool) *gui.Window {
			var top, kids []int
			for k := 0; k < 14; k++ {
				switch {
				case miss(k) && r.IntN(2) == 0:
				case r.IntN(8) == 0:
					top = append(top, k)
				default:
					kids = append(kids, k)
				}
			}
			for _, k := range top {
				newWin(nil, first+uint(k))
			}
			root := newWin(nil, []uint{0, 7, first + 20}[r.IntN(3)])
			par := []*gui.Window{root}
			for _, i := range r.Perm(len(kids)) {
				par = append(par, newWin(par[r.IntN(len(par))], first+uint(kids[i])))
			}
			for i := r.IntN(3); i > 0; i-- {
				id := first + uint(r.IntN(14))
				if r.IntN(2) == 0 {
					newWin(nil, id)
				} else {
					newWin(par[r.IntN(len(par))], id)
				}
			}
			return root
		}
		// fillList sets the list box: its count (of n at most, or below 0), its value, and the
		// values of its items (around the value) and their titles (of none, of the spells, of
		// unknown spells, or of no spells).
		fillList := func(n int) {
			for i := range items {
				items[i] = 0
			}
			cnt := []int16{-1, 0, 1, 2, 3, int16(n), int16(r.IntN(n + 1)), int16(r.IntN(n + 1))}[r.IntN(8)]
			val := []int16{-1, 0, 2, 100, -100, int16(r.Uint32())}[r.IntN(6)]
			lbData.set16(44, uint16(cnt))
			lbData.set16(54, uint16(val))
			for i := 0; i < 40; i++ {
				it := 524 * i
				items.set32(it, []uint32{uint32(int32(val) - 1), uint32(int32(val)), uint32(int32(val)), uint32(int32(val) + 1), 0, 0x80000000, r.Uint32()}[r.IntN(7)])
				var title string
				switch r.IntN(6) {
				case 0, 1:
				case 2:
					title = "S" + strconv.Itoa(1+r.IntN(140))
				case 3:
					title = "S" + strconv.Itoa(1+r.IntN(136))
				case 4:
					// (Of a first char of a low byte of 0.)
					title = []string{"X", "\u5300", "\u0100S1"}[r.IntN(3)]
				default:
					title = "S" + strconv.Itoa(1+r.IntN(136)) + "x"
				}
				for j, c := range []rune(title) {
					items.set16(it+4+2*j, uint16(c))
				}
				if title == "" && r.IntN(2) == 0 {
					// (Of none at 4, of a title after it.)
					items.set16(it+6, 'S')
				}
			}
		}
		var ret any
		switch r.IntN(5) {
		case 0:
			// The settings (random, of the flags of the spells at 24, the bytes of the flags of
			// the objects at 44 and their word at 48), the settings before, the table of the
			// functions (of none, or of the tests, of their results) and its index.
			for i := range arg {
				arg[i] = uint8(r.Uint32())
			}
			for i := range settings {
				settings[i] = uint8(r.Uint32())
			}
			ctest187Reset()
			for i := 0; i < 6; i++ {
				if r.IntN(3) == 0 {
					table.set32(4*i, 0)
				} else {
					table.set32(4*i, uint32(uintptr(ctest187Cb(i))))
				}
				ctest187SetRet(i, []int32{0, 1, -1, int32(r.Uint32())}[r.IntN(4)])
			}
			tableIdx.set32(0, uint32(r.IntN(6)))
			v := ctest_sub_4BDF90(arg.ptr(0))
			ret = []any{v, ctest187Log(), settings.clone(), arg.clone()}
		case 1:
			// The spells (some of them), the flags of the spells, the list box of the spells and
			// the window of their buttons (of all the ids: the C code writes at 36 of none).
			for _, id := range ids {
				delete(defs, id)
				if r.IntN(6) != 0 {
					defs[id] = all[id]
				}
			}
			for i := 0; i < 20; i++ {
				settings.set8(48+i, []uint8{0, 0xFF, uint8(r.Uint32())}[r.IntN(3)])
			}
			fillList(25)
			spellList.setPtr(0, lb)
			root := newButtons(1120, func(int) bool { return false })
			spellWin.set32(0, uint32(uintptr(root.C())))
			v := ctest_sub_454120()
			ret = []any{v, tg.state(), tg.words36()}
		case 2:
			// The flags of the objects (the bytes at 1045452 and the word at 1045456), the index
			// of the limits and the limits, the list box of the objects (of its count of 18 at
			// most: the C code shifts by the indexes above it, undefined from 32), and the window
			// of their buttons (of the ids of the indexes from the limit missing: the C code
			// writes at 36 of none of the shown ones).
			for i := 12; i < 20; i++ {
				settings.set8(i, []uint8{0, 0xFF, uint8(r.Uint32())}[r.IntN(3)])
			}
			idx := []uint32{0, 0, 1, 1, 2, 4}[r.IntN(6)]
			limIdx.set32(0, idx)
			for i := 0; i < 2; i++ {
				settings.set32(32+4*i, uint32([]int32{-1, 0, 1, 2, 5, 10, 14, 17, 18, 20, 31, 32, 100, -0x80000000, int32(r.Uint32())}[r.IntN(15)]))
			}
			lim := int32(settings.u32(32 + 4*int(idx)))
			fillList(18)
			objList.setPtr(0, lb)
			root := newButtons(1520, func(k int) bool { return int32(k) >= lim })
			objWin.set32(0, uint32(uintptr(root.C())))
			v := ctest_sub_453750()
			ret = []any{v, tg.state(), tg.words36()}
		case 3:
			// The window of the options (the root, of an id), the windows of the ids 10161 to
			// 10163 (some missing, or twice; of no children: the C code makes them children of
			// the parent of a1, of loops of the ones of them), of the top before the root, or
			// children of the root or of other windows, and other windows of the top after the
			// root (not found); a1 (one of the ids, of a window found: the C code reads its
			// parent).
			modes := []uint{10161, 10162, 10163}
			a1 := []uint{10161, 10162, 10163, 10161, 10162, 10163, 0, 5}[r.IntN(8)]
			special := a1 >= 10161
			rootID := []uint{0, 5, 7}[r.IntN(3)]
			if special && r.IntN(5) == 0 {
				rootID = a1
			}
			for i := r.IntN(3); i > 0; i-- {
				id := []uint{0, 5, 6, 10161, 10162, 10163}[r.IntN(6)]
				if id == rootID {
					id = 6
				}
				newWin(nil, id)
			}
			root := newWin(nil, rootID)
			par := []*gui.Window{root}
			for i := r.IntN(4); i > 0; i-- {
				par = append(par, newWin(par[r.IntN(len(par))], []uint{0, 5, 6, 7}[r.IntN(4)]))
			}
			for _, id := range modes {
				n := []int{0, 1, 1, 1, 2}[r.IntN(5)]
				if id == a1 && n == 0 && rootID != a1 {
					n = 1
				}
				for ; n > 0; n-- {
					newWin(par[r.IntN(len(par))], id)
				}
			}
			if !special {
				// (Of the id of the root or of another window of the tree.)
				w := par[r.IntN(len(par))]
				a1 = w.ID()
			}
			for i := r.IntN(3); i > 0; i-- {
				newWin(nil, []uint{0, 5, 10161, 10162, 10163}[r.IntN(5)])
			}
			optsWin.set32(0, uint32(uintptr(root.C())))
			v := ctest_sub_459560(int32(a1))
			ret = []any{a1, v, tg.tree(), tg.state()}
		default:
			// The windows of the headings (of the events of the tests, or none), the mode of the
			// ranks, the column, and the count of the empty rows.
			for i := 0; i < 10; i++ {
				if r.IntN(5) == 0 {
					rankWins.set32(4*i, 0)
					continue
				}
				w := tg.g.NewWindowRaw(nil, 0, 0, 0, 10, 10, fnc94)
				tg.wins = append(tg.wins, w)
				rankWins.set32(4*i, uint32(uintptr(w.C())))
			}
			calls = nil
			rankMode.set32(0, []uint32{0, 1, 1, 5, 5, 2, 3, 4, 6, 0x101, 0xFFFFFFFF}[r.IntN(11)])
			a1 := int32(r.IntN(2))
			a2 := []int32{-0x80000000, -1, 0, 0, 1, 1, 2, 3}[r.IntN(8)]
			p := ctest_sub_46F8F0(a1, a2)
			ret = []any{a1, a2, uintptr(p), calls}
		}
		res = append(res, ret)
	}
	require.Equal(t, "fe3e913009b64fa56766e65a31c8c632e3130680", hashResults(res...))
}
