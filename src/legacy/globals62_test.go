package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that set the targets of spells and the traps of the GUI of the client,
// and count the teams (of a value at 60). The expected values are those of the original C code.

func TestTargetsTrapsTeams(t *testing.T) {
	s := newTestServer(t)
	spell := cmemmap(0x5D4594, 1047916, 16).restored(t)
	// (And the byte before it.)
	before := cmemmap(0x5D4594, 1047915, 1).restored(t)
	traps := cmemmap(0x5D4594, 1048140, 8).restored(t)
	// (The timeouts of keys: of the input of the main package, not set for the tests.)
	var keys []byte
	old := InputSetKeyTimeoutLegacy
	InputSetKeyTimeoutLegacy = func(key byte) { keys = append(keys, key) }
	t.Cleanup(func() { InputSetKeyTimeoutLegacy = old })
	teams := make([]cmem, len(s.Teams.Arr))
	for i := range teams {
		teams[i] = cmemAt(unsafe.Pointer(&s.Teams.Arr[i]), 80)
	}
	saved := make([][]byte, len(teams))
	for i, m := range teams {
		saved[i] = m.clone()
	}
	t.Cleanup(func() {
		for i, m := range teams {
			copy(m, saved[i])
		}
	})
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		keys = keys[:0]
		for _, m := range []cmem{spell, traps} {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		spell.set32(0, []uint32{0, 0, 1, 0x1000000, r.Uint32()}[r.IntN(5)])
		before[0] = uint8(r.Uint32())
		trap := traps.u32(4)
		var ret any
		switch r.IntN(3) {
		case 0:
			ret = ctest_nox_xxx_guiSpellTargetClickSet_45D9D0(int32(r.Uint32()))
		case 1:
			ret = ctest_nox_client_trapSetSelect_4604B0(int32([]int{-1, 0, 1, 2, 3, int(r.Uint32())}[r.IntN(6)]))
		default:
			// Teams, active (at 64) or not, of a value at 60 or not.
			for i, m := range teams {
				// (Of their indices at 58, of the nexts of the teams.)
				m[58] = uint8(i)
				m[59] = uint8(r.Uint32())
				m.set32(60, []uint32{0, 1, 0x1000000, r.Uint32()}[r.IntN(4)])
				m.set32(64, []uint32{0, 1}[r.IntN(2)])
			}
			ret = ctest_sub_417DE0()
		}
		// (The pointer of the trap, of its offset, if set.)
		tr := cmem(traps.clone())
		if v := traps.u32(4); v != trap {
			tr.set32(4, memOff(0x5D4594, unsafe.Pointer(uintptr(v))))
		}
		res = append(res, ret, spell.clone(), []byte(tr), append([]byte(nil), keys...))
	}
	require.Equal(t, "5d761ef3481903583d72188809bcc174b5368b7b", hashResults(res...))
}
