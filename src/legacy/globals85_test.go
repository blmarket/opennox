package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions that copy the settings of games (and their counts of teams) to the
// settings of the server options. The expected values are those of the original C code.

func TestSettingsOfServerOptions(t *testing.T) {
	s := newTestServer(t)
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
	// (Of the settings of games at 371380, and the ones at 371516: the C code copies past the first.)
	ins := []cmem{
		cmemmap(0x5D4594, 371380, 136).restored(t), cmemmap(0x5D4594, 371516, 112).restored(t),
		cmemmap(0x587000, 60072, 4).restored(t),
	}
	outs := []cmem{
		cmemmap(0x5D4594, 599480, 600116-599480).restored(t),
	}
	mode := cvar(ctestvar_dword_5d4594_599496()).restored(t)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 0x2000, 0x2000, 0x3000, r.Uint32()}[r.IntN(5)]))
		for _, m := range append(ins, outs...) {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		// (Of flags of modes at 52, of one of them or not.)
		ins[0].set16(52, []uint16{0, 0x100, 0x20, 0x40, 0x10, 0x400, 0x80, uint16(r.Uint32())}[r.IntN(8)])
		mode.set32(0, r.Uint32())
		// Teams, active (at 64) or not, of a value at 60 or not.
		for i, m := range teams {
			// (Of their indices at 58, of the nexts of the teams.)
			m[58] = uint8(i)
			m[59] = uint8(r.Uint32())
			m.set32(60, []uint32{0, 1, 0x1000000, r.Uint32()}[r.IntN(4)])
			m.set32(64, []uint32{0, 1}[r.IntN(2)])
		}
		ctest_sub_426150()
		res = append(res, outs[0].clone(), mode.clone())
	}
	require.Equal(t, "3d9f528553405f41846602fb4dcddab9c2112894", hashResults(res...))
}
