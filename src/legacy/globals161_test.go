package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the walls of the doors, and the addresses of the servers. The
// expected values are those of the original C code.

func TestDoorWallsServerAddrs(t *testing.T) {
	s := newTestServer(t)
	require.NotZero(t, s.Walls.Init())
	t.Cleanup(s.Walls.Free)
	shown := cvar(ctestvar_dword_5d4594_815056()).restored(t)
	srv := cvar(ctestvar_dword_5d4594_814624()).restored(t)
	addrs := []string{"127.0.0.1", "10.1.2.3", "255.255.255.255", "1.2.3", "0x7f.1", "bad", "", "300.1.1.1", " 1.2.3.4"}
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		var ret any
		if r.IntN(2) == 0 {
			// The walls (of some at the place, or not).
			s.Walls.Reset()
			x, y := []int{0, 1, 5, 255, 256, -1}[r.IntN(6)], []int{0, 2, 7, 255, 256, -1}[r.IntN(6)]
			if r.IntN(2) == 0 {
				nox_xxx_wallCreateAt_410250(x, y)
			}
			a1 := int32(r.Uint32() & 0xFFFF)
			p := ctest_nox_xxx_doorAttachWall_410360(a1, int32(x), int32(y))
			ret = "none"
			if p != nil {
				w := cmemAt(p, 32)
				ret = []any{w[4], w[5], w[6], w.u32(28)}
			}
		} else {
			// The server (of its address at 12), shown or not.
			shown.set32(0, uint32(r.IntN(2)))
			m := newCmem(t, 12+32)
			copy(m[12:], addrs[r.IntN(len(addrs))])
			srv.setPtr(0, m)
			ret = ctest_nox_client_getServerAddr_43B300()
		}
		res = append(res, ret)
	}
	require.Equal(t, "640df61588c659993ed785e2e65ea38f66910200", hashResults(res...))
}
