package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the units of players, of the game ball. The expected values are
// those of the original C code.

func TestGameBallUnit(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(func() { s.Objs.List = nil })
	t.Cleanup(s.Players.ResetAll)
	setTestTypes(t, s, "Wolf", "GameBall")
	ball := cvar(ctestvar_dword_5d4594_1565616()).restored(t)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 64, r.Uint32()}[r.IntN(3)]))
		ball.set32(0, []uint32{0, 0, 1, 2}[r.IntN(4)])
		// Players, of units (of the players) or none.
		s.Players.ResetAll()
		var pis, units testMems
		for i, n := 0, r.IntN(6); i < n; i++ {
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			pi.set8(3680, uint8(r.IntN(4)))
			unit := newObject(t)
			unit.set32(8, []uint32{4, 4, 4, 0, 1}[r.IntN(5)])
			unit.set32(16, []uint32{0, 0, 0x20, r.Uint32()}[r.IntN(4)])
			unit.set32(36, uint32(100+i))
			ud := newCmem(t, 280)
			ud.setPtr(276, pi)
			unit.setPtr(748, ud)
			if r.IntN(4) != 0 {
				pi.setPtr(2056, unit)
			}
			pis = append(pis, pi)
			units = append(units, unit)
		}
		// Objects of the server, of the game ball (of none of the flag 4) or not.
		var objs testMems
		for i, n := 0, r.IntN(3); i < n; i++ {
			obj := newObject(t)
			obj.set32(4, uint32(r.IntN(3)))
			obj.set32(8, uint32(r.IntN(2)))
			objs = append(objs, obj)
		}
		h, _ := linkList(objs, ctestObjectNext, -1)
		s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
		pi := newCmem(t, 4000)
		if len(pis) > 0 && r.IntN(4) != 0 {
			pi = pis[r.IntN(len(pis))]
		}
		pi.set32(3628, 0)
		if len(units) > 0 && r.IntN(3) != 0 {
			pi.setPtr(3628, units[r.IntN(len(units))])
		}
		ret := ctest_sub_4E6150((*nox_playerInfo)(pi.ptr(0)))
		all := append(append(testMems{}, units...), objs...)
		res = append(res, all.ref(uint32(uintptr(ret))), ball.u32(0))
	}
	require.Equal(t, "e65b27f76ec6624e21f36b0435fd128db8b147fb", hashResults(res...))
}
