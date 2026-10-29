package legacy

import (
	"testing"
	"unicode/utf16"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that unpause the game (out of fades), copy the names of the client
// (of wide strings), get and reset values, set the types of fists, and delete the undead killers.
// The expected values are those of the original C code.

func TestFadesNamesFistsKillers(t *testing.T) {
	s := newTestServer(t)
	var pauses []int
	oldPause := Sub_413A00
	Sub_413A00 = func(a1 int) { pauses = append(pauses, a1) }
	t.Cleanup(func() { Sub_413A00 = oldPause })
	fade := 0
	oldFade := Nox_video_inFadeTransition_44E0D0
	Nox_video_inFadeTransition_44E0D0 = func() int { return fade }
	t.Cleanup(func() { Nox_video_inFadeTransition_44E0D0 = oldFade })
	vals := []cmem{
		cmemmap(0x5D4594, 251740, 4).restored(t), cmemmap(0x5D4594, 811376, 64).restored(t),
		cmemmap(0x5D4594, 811060, 4).restored(t), cmemmap(0x5D4594, 2490500, 4).restored(t),
		cmemmap(0x5D4594, 2491792, 20).restored(t),
	}
	// (And the byte before the value at 251740.)
	before := cmemmap(0x5D4594, 251739, 1).restored(t)
	names := []string{"Wolf", "SmallFist", "MediumFist", "LargeFist", "Meteor"}
	var words testMems
	for _, w := range []string{"", "a", "name", "a name of 31 characters, ......"} {
		m := newCmem(t, 2*(len(w)+1))
		for i, c := range utf16.Encode([]rune(w)) {
			m.set16(2*i, c)
		}
		words = append(words, m)
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		// (Types of the fists, of some only.)
		ts := []string{names[0]}
		for _, n := range names[1:] {
			if r.IntN(4) != 0 {
				ts = append(ts, n)
			}
		}
		setTestTypes(t, s, ts...)
		pauses = pauses[:0]
		testDeleted = testDeleted[:0]
		fade = []int{0, 1, 2}[r.IntN(3)]
		for _, m := range vals {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		vals[0].set32(0, []uint32{0, 0, 1, 0x1000000, r.Uint32()}[r.IntN(5)])
		before[0] = uint8(r.Uint32())
		var ret any
		switch r.IntN(5) {
		case 0:
			ctest_sub_413900(int32(r.Uint32()))
		case 1:
			w := words[r.IntN(len(words))]
			ret = ctest_sub_435700(w.ptr(0), int32(r.Uint32())) == vals[1].ptr(0)
		case 2:
			ret = ctest_sub_547F10()
		case 3:
			ctest_sub_551BF0()
		default:
			// An undead killer (of a spell at 700, of the flag 1 at 88, or none), and its time
			// at 136.
			o := newObject(t)
			o.set32(136, s.Frame()-uint32([]int{0, 1, 69, 70, 71, 72, int(r.Uint32())}[r.IntN(7)]))
			d := newCmem(t, 4)
			if r.IntN(3) != 0 {
				sp := newCmem(t, 92)
				sp.set32(88, []uint32{0, 1, 2, 3, r.Uint32()}[r.IntN(5)])
				d.setPtr(0, sp)
			}
			o.setPtr(700, d)
			ctest_nox_xxx_updateUndeadKiller_53E190(o.addr(0))
			ret = len(testDeleted)
		}
		res = append(res, ret, append([]int(nil), pauses...))
		for _, m := range vals {
			res = append(res, m.clone())
		}
	}
	require.Equal(t, "9b03fd7d7ffc59c6d0774ec77e23f994ef55307e", hashResults(res...))
}
