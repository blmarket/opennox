package legacy

import (
	"testing"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/audio/music"
	"github.com/opennox/opennox/v1/common/interp"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the pushes of the levels of the musics and the pops of their
// musics, the ends of the pauses of the musics of the game, and the enables of the spells by their
// masks and the checks of the spells of the flag 8. The expected values are those of the original
// C code.

func TestMusicLevelsSpellEnables(t *testing.T) {
	s := newTestServer(t)
	// The spells of the indexes 1 to 140 (of some of them, in the map of the server).
	var ids []spell.ID
	for id := spell.ID(1); id <= 140; id++ {
		ids = append(ids, id)
	}
	defs := setTestSpells(t, s, ids...)
	all := make(map[spell.ID]*server.SpellDef)
	for id, d := range defs {
		all[id] = d
	}
	t.Cleanup(func() { s.Spells.AllowAll = false })
	// The modules of the musics (new ones, of each seed), not made for the tests, and the ticks of
	// their timers.
	oldMusic, oldTicks := MusicModule, interp.PlatformTicks
	interp.PlatformTicks = func() uint64 { return 0 }
	t.Cleanup(func() { MusicModule, interp.PlatformTicks = oldMusic, oldTicks })
	// The stacks of the musics (of 4 of 6 of 16 bytes) at 815772, the depths of the levels (of 4
	// bytes) at 816076, and the memory around them; the depth of the current stack and the level,
	// the flags of the module (inited, of a driver and its state, of no driver), and the flag of
	// the pause of the game (at 251720).
	mem := cmemmap(0x5D4594, 815220, 1080).restored(t)
	depth := cvar(ctestvar_dword_5d4594_816368()).restored(t)
	level := cvar(ctestvar_dword_5d4594_816372()).restored(t)
	inited := cvar(ctestvar_dword_5d4594_816340()).restored(t)
	state := cvar(ctestvar_dword_5d4594_816348()).restored(t)
	driver := cvar(ctestvar_dword_587000_93156()).restored(t)
	drv := cvar(ctestvar_dword_5d4594_816376()).restored(t)
	paused := cvar(ctestvar_dword_5d4594_251720()).restored(t)
	// The pointer to the 3 spells (of 8 bytes) of the checks, at 1048144.
	slots := cmemmap(0x5D4594, 1048144, 4).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		initMusic()
		drv.set32(0, 0)
		inited.set32(0, 0)
		for i := range mem {
			mem[i] = uint8(r.Uint32())
		}
		var ret any
		switch r.IntN(5) {
		case 0:
			// The current music (to push), the depth (of the multiples of 0x10000000 of the sign,
			// of the offsets of none), and the level (of the signs: of small values below 3, and
			// the multiples of 0x40000000 of the offsets of none).
			if r.IntN(4) != 0 {
				MusicModule.SetNextMusic(music.MusicState{MusicIdx: r.Uint32(), Volume: r.Uint32() & 0xFF, Position: r.Uint32(), D: r.Uint32()})
			}
			depth.set32(0, []uint32{0xFFFFFFFD, 0xFFFFFFFF, 0, 1, 2, 3, 4, 5, 6, 7, 0x7FFFFFFF, 0x10000000, 0x80000000, 0xF0000002, r.Uint32()&^0x80000000 | 8}[r.IntN(15)])
			level.set32(0, []uint32{0xFFFFFFFB, 0xFFFFFFFE, 0xFFFFFFFF, 0, 1, 2, 0, 1, 2, 3, 4, 5, 0x7FFFFFFF, 0x80000000, 0xC0000000, 0x2AAAAAAB, r.Uint32()&^0x80000000 | 3}[r.IntN(17)])
			v := ctest_sub_43DB60()
			ret = []any{v, depth.u32(0), level.u32(0), MusicModule.GetCurrentBlock(), mem.clone()}
		case 1:
			// The depth (of none, of the signs and the multiples of 0x10000000 above), and the
			// level (of the multiples of 0x2AAAAAAB, of the offsets of 6 levels).
			depth.set32(0, []uint32{0, 0, 1, 2, 3, 5, 6, 7, 0xFFFFFFFF, 0xFFFFFFFD, 0x80000000, 0x7FFFFFFF, 0x10000001, 0xF0000003}[r.IntN(14)])
			level.set32(0, []uint32{0xFFFFFFFB, 0xFFFFFFFF, 0, 1, 2, 3, 0, 1, 2, 3, 0x2AAAAAAB, 0x80000000, 0xAAAAAAAB}[r.IntN(13)])
			before := MusicModule.GetCurrentBlock()
			ctest_sub_43DAD0()
			ret = []any{before, depth.u32(0), level.u32(0), MusicModule.GetCurrentBlock(), mem.clone()}
		case 2:
			// The pauses of the musics (of 0 to 2, of a module not inited), the module (inited
			// or not, of a driver or not, of a state, of a music or not), and the flag of the
			// pause of the game.
			if r.IntN(2) == 0 {
				MusicModule.SetNextMusic(music.MusicState{MusicIdx: uint32(r.IntN(3)), Volume: uint32(r.IntN(200))})
			}
			k := r.IntN(3)
			for i := 0; i < k; i++ {
				MusicModule.Sub_43DBD0()
			}
			inited.set32(0, []uint32{0, 1, 1, 1}[r.IntN(4)])
			state.set32(0, uint32(r.IntN(6)))
			driver.set32(0, uint32(r.IntN(2)))
			paused.set32(0, []uint32{0, 0, 1, 1, 0xFFFFFFFF, 0x100, r.Uint32()}[r.IntN(7)])
			ctest_sub_4137E0()
			ret = []any{k, paused.u32(0), state.u32(0), MusicModule.GetCurrentBlock()}
			// (Whether the module is still paused: the state 3 is kept only of pauses.)
			inited.set32(0, 1)
			state.set32(0, 3)
			driver.set32(0, 1)
			MusicModule.Update()
			ret = []any{ret, state.u32(0)}
		case 3:
			// The spells (some of them, enabled or not), and the mask (of the bits of the
			// spells 0 to 159, of words of random values, of none or all, and one after them).
			p := r.IntN(8)
			for _, id := range ids {
				delete(defs, id)
				if r.IntN(8) >= p {
					defs[id] = all[id]
				}
				all[id].Enabled = r.IntN(2) == 0
			}
			a1 := newCmem(t, 24)
			mode := r.IntN(4)
			for i := 0; i < 6; i++ {
				switch mode {
				case 0:
					a1.set32(4*i, r.Uint32())
				case 1:
					a1.set32(4*i, 0)
				case 2:
					a1.set32(4*i, 0xFFFFFFFF)
				default:
					a1.set32(4*i, 1<<r.IntN(32)|1<<r.IntN(32))
				}
			}
			if r.IntN(3) == 0 {
				a1.set32(16, a1.u32(16)|0x100)
				if r.IntN(2) == 0 {
					a1.set32(16, a1.u32(16)&^0x100)
				}
			}
			v := ctest_sub_4540E0(a1.addr(0))
			var en []any
			for _, id := range ids {
				en = append(en, all[id].Enabled)
			}
			ret = []any{v, en, a1.clone()}
		default:
			// The spells (some of them, of the flags of 8 or not, of all the classes or not), and
			// the 3 spells of the checks (of none, of the indexes of the spells, and others).
			s.Spells.AllowAll = r.IntN(4) == 0
			for _, id := range ids {
				delete(defs, id)
				if r.IntN(6) != 0 {
					defs[id] = all[id]
				}
				all[id].Def.Flags = things.SpellFlags([]uint32{0, 8, 8, 0x7000008, 0x7000000, 0xFFFFFFF7, 0x10, r.Uint32()}[r.IntN(8)])
			}
			a := newCmem(t, 28)
			for i := 0; i < 7; i++ {
				a.set32(4*i, []uint32{0, 0, uint32(1 + r.IntN(140)), uint32(1 + r.IntN(140)), 0xFFFFFFFF, 0x80000008, r.Uint32()}[r.IntN(7)])
			}
			slots.set32(0, uint32(a.addr(0)))
			v := ctest_sub_45F890()
			ret = []any{v, a.clone()}
		}
		res = append(res, ret)
	}
	require.Equal(t, "c46e51f0f5e1d1e31e5b86448d31201f11b199d6", hashResults(res...))
}
