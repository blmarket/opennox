package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the settings and rules of the game (values of the server, and
// tables of them). The expected values are those of the original C code.

func TestGameSettings(t *testing.T) {
	vals := cmemmap(0x5D4594, 3452, 140).restored(t)
	slots := cmemmap(0x5D4594, 371380, 340).restored(t)
	// Tables (of flags and values) at 4664 and 4704, and values at 4652: not loaded for the tests.
	tables := cmemmap(0x587000, 4652, 80).restored(t)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		for _, m := range []cmem{vals, slots, tables} {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		for i := 4664 - 4652; i < len(tables); i += 4 {
			if r.IntN(3) == 0 {
				tables.set32(i, []uint32{0, 1, 0x10, 0x17F0, 0x400}[r.IntN(5)])
			}
		}
		v := int32([]uint32{0, 1, 0x10, 0x17F0, 0x400, 0x800, 0x801, 0x7FFF, 0x8000, r.Uint32()}[r.IntN(10)])
		// (A slot of the server, for the pointers into it.)
		slot := func(p uintptr) any {
			return int64(p) - int64(uintptr(slots.ptr(0)))
		}
		var ret any
		switch r.IntN(12) {
		case 0:
			ret = ctest_nox_xxx_ruleSetNoRespawn_40A5E0(v)
		case 1:
			ret = ctest_sub_40A6A0(v)
		case 2:
			ret = ctest_sub_40AA30(v)
		case 3:
			ret = ctest_sub_40AA60(v)
		case 4:
			ret = ctest_sub_4165F0(int32(r.IntN(4)), int32(r.IntN(4)))
		case 5:
			ret = ctest_nox_xxx_cliSetSettingsAcquired_4169D0(v)
		case 6:
			ret = slot(uintptr(ctest_sub_4169F0()))
		case 7:
			ret = slot(uintptr(ctest_sub_416640()))
		case 8:
			ret = ctest_sub_409B50(newCstr(t, []string{"", "a", "map01", "a longer name of a map"}[r.IntN(4)]).ptr(0))
		case 9:
			ret = ctest_sub_40A3C0(uint32(v))
		case 10:
			ret = ctest_sub_409A70(int16(v))
		default:
			ret = ctest_sub_40A710(v)
		}
		res = append(res, ret, vals.clone(), slots.clone(), tables.clone())
	}
	require.Equal(t, "b30066e97facdc8ecd1d6d1421f2219062ed81c2", hashResults(res...))
}
