package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the timeouts of the modes of games, the ends of the bans of users,
// the values of the names of drawables, the shows of the window of the world, and the command of
// the console of the cancels of the abilities. The expected values are those of the original C
// code.

func TestTimeoutsBansCancels(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(s.Players.ResetAll)
	tg := newTestGUI(t)
	tg.asClient(t)
	var ticks uint64
	oldTicks := PlatformTicks
	PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { PlatformTicks = oldTicks })
	var calls []any
	var objs testMems
	old43BE30, old44A400, oldCancel := Sub_43BE30, Sub_44A400, Nox_xxx_playerCancelAbils_4FC180
	shown := 0
	Sub_43BE30 = func() int { calls = append(calls, "43BE30"); return shown }
	Sub_44A400 = func() { calls = append(calls, "44A400") }
	Nox_xxx_playerCancelAbils_4FC180 = func(cu *server.Object) {
		calls = append(calls, "cancel", objs.ref(uint32(uintptr(unsafe.Pointer(cu)))))
	}
	t.Cleanup(func() { Sub_43BE30, Sub_44A400, Nox_xxx_playerCancelAbils_4FC180 = old43BE30, old44A400, oldCancel })
	timeout := cmemmap(0x5D4594, 3468, 8).restored(t)
	// The tables of the flags of the modes (of 6) at 4704, and of the minutes of the timeouts (of
	// them) at 3500: not loaded for the tests.
	modes := cmemmap(0x587000, 4704, 4*6).restored(t)
	mins := cmemmap(0x5D4594, 3500, 6).restored(t)
	bans := cmemmap(0x5D4594, 371500, 12).restored(t)
	table := cmemmap(0x587000, 177488, 8*6).restored(t)
	world := cvar(ctestvar_nox_wol_wnd_world_814980()).restored(t)
	shownFlag := cmemmap(0x5D4594, 815084, 4).restored(t)
	v814548 := cvar(ctestvar_dword_5d4594_814548()).restored(t)
	v815044 := cvar(ctestvar_dword_5d4594_815044()).restored(t)
	names := []string{"Alpha", "Beta", "Gamma"}
	var strs testMems
	for _, n := range append(names, "Delta") {
		strs = append(strs, newCstr(t, n))
	}
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		tg.reset()
		calls, objs = nil, nil
		ticks = []uint64{0, 1, 1000, 0xFFFFFFFF, 0x100000010, r.Uint64()}[r.IntN(6)]
		for i := range timeout {
			timeout[i] = uint8(r.Uint32())
		}
		var ret any
		switch r.IntN(6) {
		case 0:
			for i := 0; i < 6; i++ {
				modes.set32(4*i, []uint32{0x10, 0x20, 0x40, 0x400, 0x1000, r.Uint32() & 0x17F0}[r.IntN(6)])
			}
			for i := range mins {
				mins[i] = uint8(r.Uint32())
			}
			setGameFlags(t, noxflags.GameFlag([]uint32{0, 0x10, 0x20, 0x40, 0x400, 0x1000, 0x10010, r.Uint32()}[r.IntN(8)]))
			ret = ctest_sub_40A250()
		case 1:
			// The banned users (at 371500, for the C code to free), of the ends of their bans (at
			// 64, of 0 for none, before the ticks of 32 bits, or not). The C code counts the users
			// past the ones it removes, and so removes the next of the second that ends, which it
			// reads after: of one that ends, and the last.
			bans.setPtr(0, bans)
			bans.setPtr(4, bans)
			bans.setPtr(8, bans)
			lo := uint64(uint32(ticks))
			n := r.IntN(5)
			ends := map[int]bool{r.IntN(n + 1): true}
			if n > 1 && r.IntN(2) == 0 {
				ends[n-1] = true
			}
			var items testMems
			for i := 0; i < n; i++ {
				it := newOwned(96)
				until := []uint64{0, lo, lo + 1, 1 << 32, r.Uint64() | 1<<32}[r.IntN(5)]
				if ends[i] && lo > 1 {
					until = []uint64{1, lo - 1, 1 + r.Uint64()%(lo-1)}[r.IntN(3)]
				}
				it.set32(64, uint32(until))
				it.set32(68, uint32(until>>32))
				items = append(items, it)
			}
			for i, it := range items {
				it.setPtr(0, bans)
				if i+1 < len(items) {
					it.setPtr(0, items[i+1])
				}
				it.setPtr(4, bans)
				if i > 0 {
					it.setPtr(4, items[i-1])
				}
				it.setPtr(8, bans)
			}
			if len(items) > 0 {
				bans.setPtr(0, items[0])
				bans.setPtr(4, items[len(items)-1])
			}
			ctest_sub_416720()
			// (The items left, freed.)
			all := append(testMems{bans}, items...)
			var left []any
			for p := bans.u32(0); p != uint32(bans.addr(0)); {
				left = append(left, all.ref(p))
				it := cmemAt(unsafe.Pointer(uintptr(p)), 96)
				p = it.u32(0)
				ctestFree(it.ptr(0))
			}
			ret = left
			copy(bans, make([]byte, 12))
		case 2:
			// The names (of 8 bytes, of values at 4) of the table, ending in none.
			n := r.IntN(5)
			for i := 0; i < 6; i++ {
				table.set32(8*i, 0)
				table.set32(8*i+4, r.Uint32())
				if i < n {
					table.setPtr(8*i, strs[r.IntN(len(names))])
				}
			}
			// The drawable (of its flags at 112, and its name at 436, of a pointer to it).
			d := newCmem(t, ctestDrawableSize)
			d.set32(112, []uint32{0, 0x10000000, r.Uint32()}[r.IntN(3)])
			if r.IntN(4) != 0 {
				nm := newCmem(t, 4)
				nm.setPtr(0, strs[r.IntN(len(strs))])
				d.setPtr(436, nm)
			}
			ret = ctest_sub_4B94E0((*nox_drawable)(d.ptr(0)))
		case 3:
			for i, n := 0, 1+r.IntN(3); i < n; i++ {
				tg.add(nil, 0, []uint32{0, 0x10, 0x8}[r.IntN(3)])
			}
			if r.IntN(2) == 0 {
				tg.g.Focus(tg.wins[r.IntN(len(tg.wins))])
			}
			world.set32(0, 0)
			if k := r.IntN(len(tg.wins) + 1); k < len(tg.wins) {
				world.set32(0, uint32(uintptr(tg.wins[k].C())))
			}
			shown = r.IntN(2)
			shownFlag.set32(0, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
			v814548.set32(0, r.Uint32())
			v815044.set32(0, r.Uint32())
			ret = []any{ctest_sub_43A920(), v814548.u32(0), v815044.u32(0), tg.refWin(tg.g.Focused())}
		default:
			// The players (of their units at 2056, or none).
			s.Players.ResetAll()
			for i, n := 0, r.IntN(4); i < n; i++ {
				pl := cmemAt(s.Players.NewRaw(100+i).C(), 2060)
				if r.IntN(4) != 0 {
					o := newObject(t)
					pl.setPtr(2056, o)
					objs = append(objs, o)
				}
			}
			setGameFlags(t, noxflags.GameFlag([]uint32{0, 0x2000, r.Uint32()}[r.IntN(3)]))
			tok := newCmem(t, 8)
			ret = ctest_nox_cmd_cheat_ability(int32(r.IntN(3)), int32(r.IntN(4)), tok.ptr(0))
		}
		res = append(res, ret, calls, timeout.clone())
	}
	require.Equal(t, "689587ed555460e96b0a8f855c535423bb8553b9", hashResults(res...))
}
