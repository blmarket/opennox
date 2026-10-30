package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the changes of the healths of the client, the limits of the players,
// and the checks of the saves of the games. The expected values are those of the original C code.

func TestHealthChangesLimitsSaves(t *testing.T) {
	s := newTestServer(t)
	tg := newTestGUI(t)
	tg.asClient(t)
	t.Cleanup(s.Players.ResetAll)
	changes := cvar(ctestvar_nox_alloc_healthChange_1301772()).restored(t)
	list := cvar(ctestvar_dword_5d4594_1301776()).restored(t)
	// The table of the flags of the modes (of 6 at 4704), and their limits (at 3488), and the
	// settings of the client (at 371380).
	modes := cmemmap(0x587000, 4704, 4*6).restored(t)
	limits := cmemmap(0x5D4594, 3488, 2*6).restored(t)
	cli := cmemmap(0x5D4594, 371380, 58).restored(t)
	saving := cvar(ctestvar_dword_5d4594_251744()).restored(t)
	lastSave := cmemmap(0x5D4594, 1563068, 4).restored(t)
	cursor := cmemmap(0x5D4594, 1096672, 4).restored(t)
	var calls []any
	old90, old10 := Sub_4DCC90, Sub_4DCC10
	var busy, can int
	Sub_4DCC90 = func() int { calls = append(calls, "4DCC90"); return busy }
	Sub_4DCC10 = func(a1p *server.Object) int { calls = append(calls, "4DCC10"); return can }
	t.Cleanup(func() { Sub_4DCC90, Sub_4DCC10 = old90, old10 })
	for i, f := range []uint32{0x10, 0x20, 0x40, 0x100, 0x400, 0x1000} {
		modes.set32(4*i, f)
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		frame := r.Uint32()
		s.SetFrame(frame)
		calls = nil
		var ret any
		switch r.IntN(3) {
		case 0:
			// The class of the changes (of 20 bytes, full or not), and the list of them.
			h := newTestClass(t, 20, 4)
			if r.IntN(4) == 0 {
				classObjects(h, 4, 20)
			}
			changes.set32(0, uint32(uintptr(h)))
			old := newCmem(t, 20)
			list.set32(0, 0)
			if r.IntN(2) == 0 {
				list.setPtr(0, old)
			}
			testInputSeq = uint(r.Uint32())
			before := list.u32(0)
			p := ctest_nox_xxx_cliAddHealthChange_49A650(int32(r.Uint32()), int16(r.Uint32()))
			mems := testMems{old}
			var ch any = "none"
			if head := list.u32(0); head != before {
				mems = append(mems, cmemAt(unsafe.Pointer(uintptr(head)), 20))
				ch = mems.words()
			}
			ret = []any{mems.ref(uint32(uintptr(p))), mems.ref(list.u32(0)), ch, mems.ref(old.u32(16))}
		case 1:
			// The players (of their flags at 3680, and their limits at 2136 and 2140), the limits
			// (of the server of the flag 1, or the client), and the player a1, or none.
			setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, 1024, 1025, 0x101, 0x401}[r.IntN(6)]))
			for i := range limits {
				limits[i] = uint8(r.IntN(4))
			}
			cli.set16(54, uint16([]int{0, 1, 3, r.IntN(10)}[r.IntN(4)]))
			s.Players.ResetAll()
			var pls testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				pl := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
				pl.set8(3680, uint8(r.IntN(4)))
				pl.set32(2136, []uint32{0, 1, 2, 5, 0xFFFFFFFF, uint32(r.IntN(10))}[r.IntN(6)])
				pl.set32(2140, []uint32{0, 1, 2, 5, 0xFFFFFFFF, uint32(r.IntN(10))}[r.IntN(6)])
				pls = append(pls, pl)
			}
			var a1 int32
			if k := r.IntN(len(pls) + 1); k < len(pls) {
				a1 = pls[k].addr(0)
			}
			p := ctest_sub_4947E0(a1)
			var vals []uint32
			for _, pl := range pls {
				vals = append(vals, pl.u32(2136), pl.u32(2140))
			}
			ret = []any{p == nil, vals}
		default:
			// The player of the index 31 (of its unit, of its flags at 16), the saves, the cursor,
			// and the frame of the last save.
			setGameFlags(t, noxflags.GameFlag([]uint32{0, 2048, 2048, r.Uint32()}[r.IntN(4)]))
			s.Players.ResetAll()
			n := []int{0, 32, 32, 32}[r.IntN(4)]
			var pi cmem
			for i := 0; i < n; i++ {
				pi = cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			}
			if n == 32 {
				pi.set32(2056, 0)
				if r.IntN(5) != 0 {
					unit := newObject(t)
					unit.set32(16, []uint32{0, 0x4000, r.Uint32()}[r.IntN(3)])
					pi.setPtr(2056, unit)
				}
			}
			busy, can = []int{0, 0, 1}[r.IntN(3)], []int{0, 1, 2}[r.IntN(3)]
			saving.set32(0, []uint32{0, 0, 1}[r.IntN(3)])
			lastSave.set32(0, frame-[]uint32{0, 29, 30, 31, r.Uint32()}[r.IntN(5)])
			cursor.set32(0, []uint32{0, 0, 1}[r.IntN(3)])
			ret = ctest_nox_xxx_game_4DCCB0()
		}
		res = append(res, ret, calls)
	}
	require.Equal(t, "39f2522e28d007d627bed2d05f7145eaae562a4e", hashResults(res...))
}
