package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions that delete the undead killers of a spell, and reset the quests and
// the marks of a player for the others. The expected values are those of the original C code.

func TestUndeadQuestResets(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf", "UndeadKiller")
	t.Cleanup(func() { s.Objs.List = nil })
	t.Cleanup(s.Players.ResetAll)
	net := newTestNet(t)
	killer := cmemmap(0x5D4594, 2487928, 4).restored(t)
	stage := cmemmap(0x587000, 202028, 4).restored(t)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		// (Of room for the messages: the C code checks the rates of the players, with a freed one.)
		net.cls.set32(0, uint32(uintptr(newTestClass(t, 416, 64))))
		killer.set32(0, []uint32{0, 0, 1, 2}[r.IntN(4)])
		stage.set32(0, r.Uint32())
		testDeleted = testDeleted[:0]
		// Players, of units (of data of marks), or not.
		s.Players.ResetAll()
		var units testMems
		var uds testMems
		for i, n := 0, r.IntN(4); i < n; i++ {
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			pi.set32(2092, []uint32{0, 1, 1}[r.IntN(3)])
			pi.set32(2056, 0)
			if r.IntN(4) != 0 {
				unit := newObject(t)
				unit.set32(8, 4)
				unit.set16(36, uint16(r.Uint32()))
				ud := newCmem(t, 600)
				for k := 320; k < 560; k++ {
					ud[k] = uint8(r.Uint32())
				}
				ud.setPtr(276, pi)
				unit.setPtr(748, ud)
				pi.setPtr(2056, unit)
				units = append(units, unit)
				uds = append(uds, ud)
			}
		}
		// Objects of the server: undead killers (of spells, at 700), or not.
		var objs testMems
		for i, n := 0, r.IntN(5); i < n; i++ {
			o := newObject(t)
			o.set16(4, uint16(r.IntN(3)))
			d := newCmem(t, 4)
			d.set32(0, uint32(r.IntN(3)))
			o.setPtr(700, d)
			objs = append(objs, o)
		}
		h, _ := linkList(objs, ctestObjectNext, -1)
		s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
		var ret any
		switch r.IntN(2) {
		case 0:
			ret = ctest_nox_xxx_spellTurnUndeadDelete_531420(int32(r.IntN(3)))
		default:
			if len(units) == 0 {
				break
			}
			u := units[r.IntN(len(units))]
			ret = ctest_sub_4D79C0((*nox_object_t)(u.ptr(0)))
		}
		var deleted []any
		for _, p := range testDeleted {
			deleted = append(deleted, objs.ref(uint32(uintptr(p))))
		}
		res = append(res, ret, deleted, killer.u32(0), net.sent(), net.seqs.clone())
		for _, ud := range uds {
			res = append(res, ud[320:560].clone(), cmemAt(unsafe.Pointer(uintptr(ud.u32(276))), 4800)[4652:4696].clone())
		}
	}
	require.Equal(t, "b3417d3ce0ca48ea247e796a51d8361e6acd8406", hashResults(res...))
}
