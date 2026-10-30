package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
)

// Unit tests of C functions of the shows and hides of the windows of the menus and the amounts of
// items, the codes of the lists of the keys, and the removes of the items of the trades and the
// sprites. The expected values are those of the original C code.

// testSprites are the deletes of the sprites (of their addresses) of the test client, and its stops
// of the fades.
var testSprites []any

// Nox_xxx_spriteDelete_45A4B0 records the delete of the sprite dr of the client, of the test.
func (c *testClient) Nox_xxx_spriteDelete_45A4B0(dr *client.Drawable) int {
	testSprites = append(testSprites, "delete", uint32(uintptr(unsafe.Pointer(dr))))
	return 7
}

// Nox_video_stopAllFades44E040 records the stop of the fades of the client, of the test.
func (c *testClient) Nox_video_stopAllFades44E040() {
	testSprites = append(testSprites, "fades")
}

func TestMenusKeysTradesSprites(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	t.Cleanup(func() { testSprites = nil })
	var calls []any
	keysRet := 0
	old41E300 := Sub_41E300
	Sub_41E300 = func(a1 int) int { calls = append(calls, "41E300", a1); return keysRet }
	t.Cleanup(func() { Sub_41E300 = old41E300 })
	menu := cvar(ctestvar_dword_5d4594_1309748()).restored(t)
	// The table (of 16 bytes) of the lists of the codes of the keys at 58132: not loaded for the
	// tests.
	keys := cmemmap(0x587000, 58132, 16*4).restored(t)
	keysFlag := cvar(ctestvar_dword_5d4594_2660652()).restored(t)
	grid := cmemmap(0x5D4594, 1098636, 140*60).restored(t)
	sprites := cmemmap(0x5D4594, 1217468, 40).restored(t)
	amountOn := cvar(ctestvar_dword_5d4594_1319268()).restored(t)
	amount := cvar(ctestvar_nox_gui_itemAmount_dialog_1319228()).restored(t)
	amountItem := cvar(ctestvar_nox_gui_itemAmount_item_1319256()).restored(t)
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		tg.reset()
		tg.g.ValXXX = r.IntN(2)
		calls, testSprites = nil, nil
		keysRet = r.IntN(2)
		// Windows (of flags), of children (of flags), some stacked or focused.
		n := 1 + r.IntN(3)
		for i := 0; i < n; i++ {
			tg.add(nil, 0, []uint32{0, 0x10, 0x8, 0x18, 0x1}[r.IntN(5)])
		}
		for i := 0; i < r.IntN(3); i++ {
			tg.add(tg.wins[r.IntN(n)], 0, []uint32{0, 0x8, 0x10}[r.IntN(3)])
		}
		for i := 0; i < n; i++ {
			if r.IntN(3) == 0 {
				tg.wins[i].StackPush()
			}
		}
		if r.IntN(2) == 0 {
			tg.g.Focus(tg.wins[r.IntN(len(tg.wins))])
		}
		someWin := func() uint32 { return uint32(uintptr(tg.wins[r.IntN(n)].C())) }
		var ret any
		var mems testMems
		switch r.IntN(5) {
		case 0:
			menu.set32(0, someWin())
			ret = ctest_sub_4AB4D0(int32(r.IntN(3)))
		case 1:
			// The lists (of codes of 16 bits, of their counts at 4, of 23 at most), or none. (Not of
			// counts below 0, which the C code writes before the lists.)
			for i := 0; i < 4; i++ {
				keys.set32(16*i, 0)
				keys.set32(16*i+4, []uint32{0, 1, 22, 23, 30, 0x7FFFFFFF}[r.IntN(6)])
				keys.set32(16*i+8, r.Uint32()&0xFFFF)
				keys.set32(16*i+12, r.Uint32()&0xFFFF)
				if r.IntN(4) != 0 {
					l := newCmem(t, 2*23)
					keys.setPtr(16*i, l)
					mems = append(mems, l)
				}
			}
			keysFlag.set32(0, uint32(r.IntN(3)))
			ret = []any{ctest_sub_41DA70(int32(r.IntN(4)), int16(r.Uint32())), append(testMems{keys}, mems...).words(), keysFlag.u32(0)}
		case 2:
			// The entries of the trade (of their sprites, their counts at 4, and the items at 8).
			for i := range grid {
				grid[i] = 0
			}
			for k := 0; k < 60; k++ {
				if r.IntN(4) != 0 {
					continue
				}
				d := newCmem(t, 4)
				grid.setPtr(140*k, d)
				mems = append(mems, d)
				grid.set32(140*k+4, uint32(r.IntN(4)))
				for j := 0; j < 32; j++ {
					grid.set32(140*k+8+4*j, uint32(r.IntN(50)))
				}
				// (Of words below the addresses of memory, not as refs of it by chance.)
				grid.set32(140*k+132, r.Uint32()&0xFFFF)
				grid.set32(140*k+136, r.Uint32()&0xFFFF)
			}
			// (Its result is of the count of the entry, the delete, or none.)
			p := ctest_sub_479480(int32(r.IntN(60)))
			ret = []any{uint32(uintptr(p)), append(testMems{grid}, mems...).words()}
		case 3:
			for i := 0; i < 40; i += 4 {
				sprites.set32(i, 0)
				if r.IntN(2) == 0 {
					d := newCmem(t, 4)
					sprites.setPtr(i, d)
					mems = append(mems, d)
				}
			}
			ret = []any{ctest_sub_499450(), sprites.clone()}
		default:
			amountOn.set32(0, uint32(r.IntN(3)))
			amount.set32(0, someWin())
			amountItem.set32(0, 0)
			if r.IntN(2) == 0 {
				d := newCmem(t, 4)
				amountItem.setPtr(0, d)
				mems = append(mems, d)
			}
			ctest_sub_4BFD40()
			ret = []any{amountOn.u32(0), mems.ref(amountItem.u32(0))}
		}
		// (Of the sprites as their indexes.)
		for i, x := range testSprites {
			if p, ok := x.(uint32); ok {
				testSprites[i] = mems.ref(p)
			}
		}
		res = append(res, ret, calls, testSprites, tg.state())
	}
	require.Equal(t, "2b544b225940eecefba31e7f679b6a988bd8cb68", hashResults(res...))
}
