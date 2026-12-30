package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions that filter the collisions of objects (by their flags, owners, teams
// and enemies), and count the items of lists of players. The expected values are those of the
// original C code.

func TestCollideFilters(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf", "FishSmall", "FishBig", "Rat", "GreenFrog", "WillOWisp")
	t.Cleanup(s.Players.ResetAll)
	old := noxflags.GetGamePlay()
	t.Cleanup(func() {
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(old)
	})
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		s.SetTickRate(uint32([]int{1, 30, 60}[r.IntN(3)]))
		setGameFlags(t, []noxflags.GameFlag{0, noxflags.GameModeQuest}[r.IntN(2)])
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(noxflags.GameplayFlag([]uint32{0, 1, 2}[r.IntN(3)]))
		// Objects (of no players), of kinds, flags, teams, and owners.
		obj := func(classes []uint32) cmem {
			o := newObject(t)
			o.set16(4, uint16(r.IntN(7)))
			o.set32(8, classes[r.IntN(len(classes))])
			o.set32(12, []uint32{0, 0, 0, 1, 2, 8, 0x20, r.Uint32()}[r.IntN(8)])
			fl := uint32(0)
			for _, b := range []uint32{0x11, 1, 2, 0x10, 0x20, 0x40, 0x80, 0x400, 0x4000} {
				if r.IntN(6) == 0 {
					fl |= b
				}
			}
			o.set32(16, fl)
			o.set8(52, uint8(r.IntN(3)))
			o.set32(340, []uint32{0, r.Uint32()}[r.IntN(2)])
			o.set32(692, []uint32{0, r.Uint32()}[r.IntN(2)])
			o.set32(696, []uint32{0, 1, 1, 0x1000000}[r.IntN(4)])
			o.setPtr(748, newCmem(t, 2200))
			return o
		}
		a1 := obj([]uint32{0, 1, 1, 2, 3, 0x400})
		a2 := obj([]uint32{0, 1, 2, 2, 3})
		if r.IntN(4) != 0 {
			owner := obj([]uint32{0, 2, 2, 1})
			a1.setPtr(508, owner)
			if r.IntN(3) == 0 {
				a2.setPtr(508, owner)
			}
		}
		if owner := a1.u32(508); owner != 0 && r.IntN(4) == 0 {
			// (Of the path of the enemies of the owner: of its classes, subclasses and flags.)
			a1.set32(8, 1)
			a1.set32(12, []uint32{0, 1, 2}[r.IntN(3)])
			cmemAt(unsafe.Pointer(uintptr(owner)), 12).set32(8, 2)
			a2.set32(8, 2)
			for _, o := range []cmem{a1, a2} {
				o.set32(16, 0)
				o.set32(696, 1)
			}
		}
		var ret any
		switch r.IntN(3) {
		case 0:
			ret = ctest_sub_54E730(a1.addr(0), a2.addr(0))
		case 1:
			ret = ctest_sub_54E6F0(a2.addr(0), a1.addr(0))
		default:
			// A player (of a list of items at 4580, of a ring by their nexts at 8), and its data.
			s.Players.ResetAll()
			var pi cmem
			for i, n := 0, 1+r.IntN(3); i < n; i++ {
				pi = cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			}
			// (Of other bytes around its index.)
			pi[2063], pi[2065] = uint8(r.Uint32()), uint8(r.Uint32())
			pi.set32(4580, 0)
			if n := []int{0, 1, 2, 3, 60, 61}[r.IntN(6)]; n > 0 {
				items := make(testMems, n)
				for i := range items {
					items[i] = newCmem(t, 12)
				}
				for i := range items {
					items[i].setPtr(8, items[(i+1)%n])
				}
				pi.setPtr(4580, items[0])
			}
			ud := newCmem(t, 280)
			ud.setPtr(276, pi)
			ud.set32(268, s.Frame()-uint32([]int{0, 1, 19, 20, 21, 30, 31, 60, 61, int(r.Uint32())}[r.IntN(10)]))
			ret = []any{ctest_sub_519710((*server.PlayerUpdateData)(ud.ptr(0))), ctest_sub_417270(int32([]int{-1, 0, 32, 1}[r.IntN(4)]))}
		}
		res = append(res, ret)
	}
	require.Equal(t, "bdf4fa38fd8d14e12e84fd18ef2496407b087031", hashResults(res...))
}
