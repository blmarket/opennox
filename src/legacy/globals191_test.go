package legacy

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the crowns of the kings of the realms, and the toggles of the flags
// of the teams. The expected values are those of the original C code.

func TestCrownsTeamFlags(t *testing.T) {
	s := newTestServer(t)
	snd := traceSounds(t, s)
	setTestTypes(t, s, "Wolf", "Crown")
	types := []uint16{0, uint16(s.Types.IndByID("Wolf")), uint16(s.Types.IndByID("Crown"))}
	t.Cleanup(func() { s.Objs.List = nil })
	t.Cleanup(s.Players.ResetAll)
	oldPlay := noxflags.GetGamePlay()
	t.Cleanup(func() {
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(oldPlay)
		testDeleted = nil
	})
	// The flag of the paths of the AI (of their objects indexed), not exported.
	calc := reflect.ValueOf(&s.AI.Paths).Elem().FieldByName("calculated")
	calcPtr := (*bool)(unsafe.Pointer(calc.UnsafeAddr()))
	t.Cleanup(func() { *calcPtr = false })
	teams := make([]cmem, len(s.Teams.Arr))
	saved := make([][]byte, len(teams))
	for i := range teams {
		teams[i] = cmemAt(unsafe.Pointer(&s.Teams.Arr[i]), 80)
		saved[i] = teams[i].clone()
	}
	t.Cleanup(func() {
		for i, m := range teams {
			copy(m, saved[i])
		}
	})
	// The type of the crowns (at 527652, of none at first), the respawns (of their class and
	// list), and the list of the objects of collides or updates (of its first and last).
	crown := cmemmap(0x5D4594, 527652, 4).restored(t)
	respawns := cvar(ctestvar_nox_alloc_respawn_1568020()).restored(t)
	respawnList := cvar(ctestvar_dword_5d4594_1568024()).restored(t)
	first := cvar(ctestvar_dword_5d4594_2488604()).restored(t)
	last := cvar(ctestvar_dword_5d4594_2488608()).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		snd.evs = snd.evs[:0]
		testDeleted = testDeleted[:0]
		*calcPtr = true
		first.set32(0, 0)
		last.set32(0, 0)
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(noxflags.GameplayFlag([]uint32{0, 4, 5, 1}[r.IntN(4)]))
		// The players (of their marks of the minimaps).
		s.Players.ResetAll()
		var pls []cmem
		for i, n := 0, r.IntN(3); i < n; i++ {
			pls = append(pls, cmemAt(s.Players.NewRaw(100+i).C(), 4800))
		}
		// The objects of the server (of their types, classes at 8 (of the deletes of 0x10000000),
		// flags at 16, teams at 52, and data at 748).
		var objs testMems
		for i, n := 0, r.IntN(6); i < n; i++ {
			o := newObject(t)
			setObjServer(t, o, s)
			o.set16(4, types[[]int{1, 1, 2, 2, 2}[r.IntN(5)]])
			o.set32(8, []uint32{0, 0, 1, 0x4000, 0x10000000, 0x10004000, 0x2000, 0x40000, 0x10000001}[r.IntN(9)])
			o.set32(16, []uint32{0, 0x1000000, 0x40, 0x1000040, 0x1}[r.IntN(5)])
			o[52] = uint8([]int{0, 0, 1, 2, r.IntN(4)}[r.IntN(5)])
			ud := newCmem(t, 8)
			ud.set32(4, r.Uint32())
			o.setPtr(748, ud)
			objs = append(objs, o, ud)
		}
		var list testMems
		for i := 0; i < len(objs); i += 2 {
			list = append(list, objs[i])
		}
		h, _ := linkList(list, ctestObjectNext, -1)
		s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
		// The teams (of their ids at 57, the objects of their flags at 72, and of their crowns at 76),
		// active or not.
		for i, m := range teams {
			m[57] = uint8(r.IntN(4))
			m[58] = uint8(i)
			m.set32(64, []uint32{0, 1, 1}[r.IntN(3)])
			m.set32(72, 0)
			m.set32(76, r.Uint32()&0xFFFF)
		}
		var ret any
		switch r.IntN(2) {
		case 0:
			crown.set32(0, uint32([]uint16{0, 0, types[2], types[1]}[r.IntN(4)]))
			// (Of the types of 16 bits: of the crowns of the low bytes, of no types.)
			for _, o := range list {
				if r.IntN(6) == 0 {
					o.set16(4, types[2]|0x100)
				}
			}
			// The respawns (of the objects, or not): the C code reads the first one, of a list that
			// is not empty (of its last of none, not removed).
			hc := newTestClass(t, 60, 6)
			respawns.set32(0, uint32(uintptr(hc)))
			rs := classObjects(hc, 1+r.IntN(4), 60)
			for i, m := range rs {
				m.set32(4, 0)
				if i+1 < len(rs) && len(list) > 0 && r.IntN(4) != 0 {
					m.setPtr(4, list[r.IntN(len(list))])
				}
			}
			h1, _ := linkList(rs, 52, 56)
			respawnList.set32(0, h1)
			v := ctest_nox_xxx_mapInfoSetKotr_4180D0()
			var deleted []any
			for _, p := range testDeleted {
				deleted = append(deleted, objs.ref(uint32(p)))
			}
			ret = []any{v, crown.u32(0), deleted, listOrder(respawnList.u32(0), rs, 52), freeOrder(hc, rs)}
		default:
			// The objects of the flags of the teams, or none.
			for _, m := range teams {
				if len(list) > 0 && r.IntN(2) == 0 {
					m.setPtr(72, list[r.IntN(len(list))])
				}
			}
			ret = ctest_nox_xxx_toggleAllTeamFlags_418690(int32([]int{0, 1, 2, -1}[r.IntN(4)])) == nil
		}
		var tms []any
		for _, m := range teams {
			tms = append(tms, objs.ref(m.u32(72)), objs.ref(m.u32(76)))
		}
		var os []any
		for i := 0; i < len(objs); i += 2 {
			os = append(os, objs[i].u32(16), objs[i+1].u32(4))
		}
		// The marks of the players (of rings of 16 bytes: of the flags, objects, nexts and prevs).
		var marks []any
		for _, pl := range pls {
			for p, i := pl.u32(4580), 0; p != 0 && i < 20; i++ {
				m := cmemAt(unsafe.Pointer(uintptr(p)), 16)
				marks = append(marks, m.u32(0), objs.ref(m.u32(4)))
				if p = m.u32(8); p == pl.u32(4580) {
					break
				}
			}
			marks = append(marks, "end")
		}
		res = append(res, ret, tms, os, marks, snd.take(objs), objs.ref(first.u32(0)), objs.ref(last.u32(0)), *calcPtr)
		// (The marks, freed.)
		for _, o := range list {
			for i := 0; i < 32; i++ {
				s.Players.Nox_xxx_netUnmarkMinimapObj_417300(ntype.PlayerInd(i), (*server.Object)(o.ptr(0)), 0xFFFFFFFF)
			}
		}
	}
	require.Equal(t, "a5842d38842ffdce148fb682913689e8fbdba020", hashResults(res...))
}
