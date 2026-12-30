package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that play the hurt sounds of monsters (of their sound sets, at random
// frames), and cancel summons (of their sounds and effects). The expected values are those of the
// original C code.

func TestHurtSoundsSummonCancel(t *testing.T) {
	s := newTestServer(t)
	snd := traceSounds(t, s)
	net := newTestNet(t)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		net.cls.set32(0, uint32(uintptr(newTestClass(t, 416, 64))))
		snd.evs = snd.evs[:0]
		s.SetFrame([]uint32{0, 1, 100, 1000, r.Uint32()}[r.IntN(5)])
		s.SetTickRate(uint32([]int{0, 1, 30, 60}[r.IntN(4)]))
		// (Of a state of the random values, of the draws before.)
		for i, n := 0, r.IntN(64); i < n; i++ {
			s.Rand.Logic.IntClamp(0, 1)
		}
		a1 := newObject(t)
		for i := range a1 {
			a1[i] = uint8(r.Uint32())
		}
		var ret any
		if r.IntN(2) == 0 {
			// A monster (of the class 2, or not), of data (of the frame of the next sound at 532,
			// and a sound set at 488, of a sound at 8, or none).
			a1.set32(8, []uint32{0, 2, 2, 4, r.Uint32()}[r.IntN(5)])
			ud := newCmem(t, 600)
			ud.set32(532, s.Frame()+[]uint32{0, 1, 0xFFFFFFFF, r.Uint32()}[r.IntN(4)])
			set := newCmem(t, 64)
			set.set32(8, uint32(r.IntN(1000)))
			if r.IntN(4) != 0 {
				ud.setPtr(488, set)
			}
			a1.setPtr(748, ud)
			due := a1[8]&2 != 0 && s.Frame() >= ud.u32(532)
			v := ctest_nox_xxx_monsterPlayHurtSound_532800((*nox_object_t)(a1.ptr(0)))
			// (Its result is the low byte of the sound set, if due and of one, or else of the frame
			// or the class.)
			if due && ud.u32(488) != 0 {
				ret = []any{v == int8(set.addr(0)), ud.u32(532) - s.Frame()}
			} else {
				ret = []any{v, ud.u32(532) - s.Frame()}
			}
		} else {
			// A summon (of a position at 74, a code at 83, and its cancel at 85).
			a1[85] = uint8([]int{0, 0, 1, r.IntN(256)}[r.IntN(4)])
			ctest_nox_xxx_summonCancel_5011C0((*summonCancel90)(intPtr(a1.addr(0))))
		}
		res = append(res, ret, snd.take(testMems{a1}), net.sent(), net.seqs.clone())
	}
	require.Equal(t, "645dc8087b2bbe9867f16c557c44846e83cf3f00", hashResults(res...))
}
