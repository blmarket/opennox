package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the collides of mimics (of the actions of their attacks of
// enemies, and their script callbacks). The expected values are those of the original C code.

func TestCollideMimic(t *testing.T) {
	s := newTestServer(t)
	vm := newTestScript(t, s)
	setTestTypes(t, s, "Wolf", "WillOWisp", "FishSmall", "Rat")
	inds := []uint16{uint16(s.Types.ByID("Wolf").Ind2()), uint16(s.Types.ByID("WillOWisp").Ind2()), uint16(s.Types.ByID("FishSmall").Ind2()), uint16(s.Types.ByID("Rat").Ind2())}
	acts := []uint32{0, 1, 4, 7, 15, 24, 25, 43, 30, 31}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		// (Words below 16 MB, of no addresses of blocks: the stacks are hashed of their refs.)
		low := func() uint32 { return r.Uint32() & 0xFFFFFF }
		resetTestServer(s)
		s.SetFrame(low())
		setGameFlags(t, []noxflags.GameFlag{0, noxflags.GameModeQuest}[r.IntN(2)])
		// The mimic (of its stack of actions, of 24 items of 24 bytes at 552, its index at 544).
		obj, ud := newTestMonster(t)
		setObjServer(t, obj, s)
		obj.set16(4, inds[r.IntN(len(inds))])
		obj.set32(8, 2)
		obj[52] = uint8(r.IntN(3))
		for i := 0; i < 24; i++ {
			ud.set32(552+24*i, acts[r.IntN(len(acts))])
			for k := 1; k < 5; k++ {
				ud.set32(552+24*i+4*k, low())
			}
			ud.set32(552+24*i+20, 0)
		}
		ud[544] = uint8(int8([]int{-1, 0, 0, 1, 2, 5, 21, 22, 23, 23, 23}[r.IntN(11)]))
		ud.set32(528, acts[r.IntN(len(acts))])
		ud.set32(1440, []uint32{0, 0, low()}[r.IntN(3)])
		// The object of the collide (of the flag 0x8000 at 16, of the classes 6 or not, of its teams,
		// types and enchants), or none.
		a2 := newObject(t)
		setObjServer(t, a2, s)
		a2.set16(4, inds[r.IntN(len(inds))])
		a2.set32(8, []uint32{0, 1, 2, 2, 8, 0x400}[r.IntN(6)])
		a2.set32(12, []uint32{0, 0, 8, 0x20}[r.IntN(4)])
		a2.set32(16, []uint32{0, 0, 0x8000, low()}[r.IntN(4)])
		a2[52] = uint8(r.IntN(3))
		a2.set32(340, []uint32{0, 0, low()}[r.IntN(3)])
		a2.set32(56, low())
		a2.set32(60, low())
		aud := newCmem(t, 2200)
		aud.set32(1440, []uint32{0, 0, low()}[r.IntN(3)])
		a2.setPtr(748, aud)
		p2 := a2.addr(0)
		if r.IntN(8) == 0 {
			p2 = 0
		}
		mems := testMems{ud, obj, a2, aud}
		ret := mems.ref(uint32(uintptr(ctest_nox_xxx_collideMimic_4E83D0(obj.addr(0), p2))))
		var words []any
		for off := 528; off < 1132; off += 4 {
			words = append(words, mems.ref(ud.u32(off)))
		}
		res = append(res, ret, words, vm.refs(mems))
	}
	require.Equal(t, "52a0878bbdf388175bdba7d41c3c65e0da00fa9b", hashResults(res...))
}
