package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the next sounds of the events of the audio, and the random names.
// The expected values are those of the original C code.

func TestAudioEventSoundsRandomNames(t *testing.T) {
	s := newTestServer(t)
	// The count of the random names (at 814516, of none at first).
	count := cmemmap(0x5D4594, 814516, 4).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.Rand.Other.Reset(int(seed))
		var ret any
		switch r.IntN(2) {
		case 0:
			// The event (of its definition at 36: of its flags at 4, of the random ones of 2, and
			// its count of sounds at 192, of 32 at most: its sounds left at 440 are of 32), of
			// its count of sounds left at 568 (signed), and the sounds left.
			ev, def := newCmem(t, 572), newCmem(t, 196)
			ev.setPtr(36, def)
			def.set32(4, []uint32{0, 2, 3, 1, r.Uint32()}[r.IntN(5)])
			def.set32(192, []uint32{0, 1, 2, 3, 5, 31, 32, uint32(r.IntN(33))}[r.IntN(8)])
			// (Of a sound at least of the random ones: the random int of [0, -1] divides by 0.)
			if def.u32(4)&2 != 0 && def.u32(192) == 0 {
				def.set32(192, 1)
			}
			for i := 440; i < 568; i += 4 {
				ev.set32(i, r.Uint32())
			}
			// (Of the counts left of none, of the sign, or of some, up to 32.)
			ev.set32(568, []uint32{0, 0, 0xFFFFFFFF, 0x80000000, 1, 2, 5, 32, uint32(1 + r.IntN(32))}[r.IntN(9)])
			// (Several picks, of the counts left of the previous ones.)
			var picks []any
			for k, n := 0, 1+r.IntN(6); k < n; k++ {
				picks = append(picks, ctest_sub_451E80((*soundInstance)(intPtr(int32(ev.addr(0))))))
			}
			ret = []any{picks, ev[440:].clone(), def.clone()}
		default:
			// (Of the counts of the names of none, or of the ones before: 33 at most.)
			count.set32(0, []uint32{0, 0, 33, 1, 2, uint32(r.IntN(34))}[r.IntN(6)])
			var names []any
			for k, n := 0, 1+r.IntN(4); k < n; k++ {
				names = append(names, GoStringP(ctest_nox_xxx_getRandomName_4358A0()))
			}
			ret = []any{names, count.u32(0)}
		}
		res = append(res, ret)
	}
	require.Equal(t, "18427366bcd607b0270ef4f6c9347a03e410ee2e", hashResults(res...))
}
