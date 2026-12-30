package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions that report items (equipped, dropped, picked up), creatures, and mana
// and health of units to players, as important messages. The expected values are those of the
// original C code.

func TestNetReportItems(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	setTestTypes(t, s, "Wolf", "Flag")
	flag := cvar(ctestvar_dword_5d4594_1563276()).restored(t)
	t.Cleanup(s.Players.ResetAll)
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, 0x1000, 0x8000000, r.Uint32()}[r.IntN(5)]))
		net.reset(t, r)
		flag.set32(0, []uint32{0, 0, 1, 2}[r.IntN(4)])
		// An item of a holder (at 492), of random flags and modifiers.
		item := testTradeItem(t, r)
		item.set32(4, uint32(r.IntN(3)))
		holder := testUnit(t, r)
		item.setPtr(492, holder)
		// (Of random flags, of items and units, of players or not.)
		for _, m := range []cmem{item, holder} {
			if r.IntN(4) == 0 {
				m.set32(8, []uint32{1, r.Uint32()}[r.IntN(2)])
			}
		}
		if r.IntN(3) == 0 {
			// (Of no modifiers.)
			item.setPtr(692, newCmem(t, 16))
		}
		// Players, of units (of the players, of items) or none.
		s.Players.ResetAll()
		var pis, units testMems
		for i, n := 0, r.IntN(4); i < n; i++ {
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			unit := testUnit(t, r)
			// (Of the values next to the health, at 556.)
			unit.set32(552, r.Uint32())
			unit.set32(560, r.Uint32())
			if r.IntN(5) == 0 {
				unit.set32(556, 0)
			}
			// (The inventory, at 504, of items at 496.)
			var inv testMems
			for j, m := 0, r.IntN(4); j < m; j++ {
				it := testTradeItem(t, r)
				it.set32(4, uint32(r.IntN(3)))
				it.set32(16, []uint32{0, 0x100, r.Uint32()}[r.IntN(3)])
				it.setPtr(492, unit)
				inv = append(inv, it)
			}
			h, _ := linkList(inv, 496, -1)
			unit.set32(504, h)
			pi.set32(2056, 0)
			if r.IntN(4) != 0 {
				pi.setPtr(2056, unit)
			}
			pis = append(pis, pi)
			units = append(units, unit)
		}
		a1 := int32([]uint32{255, 0, 1, 3, 0x81}[r.IntN(5)])
		u := testUnit(t, r)
		if r.IntN(4) == 0 {
			u.set32(8, []uint32{1, r.Uint32()}[r.IntN(2)])
		}
		if r.IntN(3) == 0 {
			// (Of the mana not to report, at 2251 of the player.)
			ud := cmemAt(unsafe.Pointer(uintptr(u.u32(748))), 280)
			cmemAt(unsafe.Pointer(uintptr(ud.u32(276))), 2252).set8(2251, 0)
		}
		refs := append(append(testMems{item, u}, pis...), units...)
		ref := func(p unsafe.Pointer) uint32 {
			return refs.ref(uint32(uintptr(p)))
		}
		var ret any
		switch r.IntN(11) {
		case 0:
			ret = ref(ctest_sub_4D82F0(a1, item.ptr(0)))
		case 1:
			ret = ref(ctest_nox_xxx_netReportEquip_4D8540(a1, item.ptr(0), int32(r.IntN(2))))
		case 2:
			ret = refs.ref(uint32(ctest_nox_xxx_netReportDequip_4D84C0(a1, (*nox_object_t)(item.ptr(0)))))
		case 3:
			ret = ctest_nox_xxx_netReportAcquireCreature_4D91A0(a1, (*nox_object_t)(u.ptr(0))) != 0
		case 4:
			ret = ctest_nox_xxx_netMonitorCreature_4D9250(a1, u.addr(0)) != 0
		case 5:
			// (Of the data of the unit: the C code reads it, for one of the flag 4.)
			ret = refs.ref(uint32(ctest_nox_xxx_netReportMana_4D8930(a1, u.addr(0))))
		case 6:
			ret = refs.ref(uint32(ctest_nox_xxx_netReportTotalMana_4D88C0(a1, u.addr(0))))
		case 7:
			ret = ctest_nox_xxx_netReportPickup_4D8A60(a1, (*nox_object_t)(item.ptr(0))) != 0
		case 8:
			ret = ctest_nox_xxx_netReportModifiablePickup_4D8AD0(a1, (*nox_object_t)(item.ptr(0))) != 0
		case 9:
			ret = ref(ctest_nox_xxx_netSendPlrHealthToTeam_4D86E0(int32([]int{0, 1, 2, 3, 31}[r.IntN(5)])))
		default:
			pi := newCmem(t, 4800)
			if len(pis) > 0 && r.IntN(4) != 0 {
				pi = pis[r.IntN(len(pis))]
			}
			ctest_sub_4DDE10(a1, (*nox_playerInfo)(pi.ptr(0)))
		}
		res = append(res, ret, flag.u32(0), net.sent(), net.seqs.clone())
	}
	require.Equal(t, "c0c04fc8de2b67fd50b70abcc0f9692169e5bde7", hashResults(res...))
}
