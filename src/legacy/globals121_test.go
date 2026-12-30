package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the notifies of the creates of units (of the bits of the players
// they are not hostile to, of mimics). The expected values are those of the original C code.

func TestUnitPostCreateNotify(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf", "Mimic", "FishSmall", "Rat")
	inds := []uint16{uint16(s.Types.ByID("Wolf").Ind2()), uint16(s.Types.ByID("Mimic").Ind2()), uint16(s.Types.ByID("FishSmall").Ind2()), uint16(s.Types.ByID("Rat").Ind2())}
	t.Cleanup(s.Players.ResetAll)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		setGameFlags(t, []noxflags.GameFlag{0, noxflags.GameModeQuest}[r.IntN(2)])
		obj := func(classes ...uint32) cmem {
			o := newObject(t)
			setObjServer(t, o, s)
			o.set16(4, inds[r.IntN(len(inds))])
			o.set32(8, classes[r.IntN(len(classes))])
			o.set32(12, []uint32{0, 0, 8, 0x20}[r.IntN(4)])
			o[52] = uint8(r.IntN(3))
			o.set32(340, []uint32{0, 0, r.Uint32()}[r.IntN(3)])
			ud := newCmem(t, 2200)
			ud.set32(1440, []uint32{0, 0, r.Uint32()}[r.IntN(3)])
			o.setPtr(748, ud)
			return o
		}
		// The players (of their units, of the players at 276 of their data, or none; of the index
		// 31 for the last, or not).
		s.Players.ResetAll()
		var pls []cmem
		for i, n := 0, r.IntN(4); i < n; i++ {
			pl := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			pl.set32(3680, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
			if i == n-1 && r.IntN(4) == 0 {
				pl[2064] = 31
			}
			if r.IntN(4) != 0 {
				u := obj(4, 4, 2)
				cmemAt(unsafe.Pointer(uintptr(u.u32(748))), 280).setPtr(276, pl)
				pl.setPtr(2056, u)
			}
			pls = append(pls, pl)
		}
		// The unit (of a player, of one of the players, or not), of its owner or not.
		a1 := obj(0, 2, 2, 4, 0x400)
		// (Of the players of the units, of their flags at 3680: of the players, or not.)
		player := func(u cmem) {
			pl := newCmem(t, 4800)
			pl.set32(3680, []uint32{0, 1}[r.IntN(2)])
			if len(pls) > 0 && r.IntN(2) == 0 {
				pl = pls[r.IntN(len(pls))]
			}
			cmemAt(unsafe.Pointer(uintptr(u.u32(748))), 280).setPtr(276, pl)
		}
		player(a1)
		if r.IntN(4) == 0 {
			owner := obj(0, 2, 4)
			player(owner)
			a1.setPtr(508, owner)
		}
		a1.set32(140, r.Uint32())
		a1.set32(144, r.Uint32())
		ret := ctest_nox_xxx_unitPostCreateNotify_4E7F10((*nox_object_t)(a1.ptr(0))) != nil
		res = append(res, ret, a1.u32(140), a1.u32(144))
	}
	require.Equal(t, "9a698c45eaa18b2f3f9536838dfb3f60a795c900", hashResults(res...))
}
