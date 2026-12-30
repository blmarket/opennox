package legacy

import (
	"math/rand/v2"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that report values of units, players and games to players, as
// important messages. The expected values are those of the original C code.

// testNet is the list of important messages, of the packets to players.
type testNet struct {
	cls, head, tail, mask, seqs cmem
}

func newTestNet(t testing.TB) *testNet {
	// Also restore out-of-range sequence slots (indices 32-33) written by tests that pass player index up to 33.
	_ = cmemmap(0x5D4594, 1565524+0x40, 4).restored(t)
	return &testNet{
		cls:  cmemmap(0x5D4594, 1565508, 4).restored(t),
		head: cvar(ctestvar_dword_5d4594_1565512()).restored(t),
		tail: cvar(ctestvar_dword_5d4594_1565516()).restored(t),
		mask: cvar(ctestvar_dword_5d4594_2649712()).restored(t),
		seqs: cmemmap(0x5D4594, 1565524, 0x40).restored(t),
	}
}

// reset makes the list of messages empty, of a new class.
func (n *testNet) reset(t testing.TB, r *rand.Rand) {
	n.cls.set32(0, uint32(uintptr(newTestClass(t, 416, 8))))
	n.head.set32(0, 0)
	n.tail.set32(0, 0)
	n.mask.set32(0, r.Uint32()&0x8000000F)
	for i := range n.seqs {
		n.seqs[i] = 0
	}
}

// sent are the messages (from the oldest), by their fields and data.
func (n *testNet) sent() []any {
	var res []any
	for p := n.tail.u32(0); p != 0; {
		m := cmemAt(unsafe.Pointer(uintptr(p)), 416)
		res = append(res, m[250], m[401], m[251:251+int(m[401])].clone(), m[184], m.u32(404), m.u32(180), m.u32(176), m[186:250].clone(), m.u32(0))
		p = m.u32(412)
	}
	return res
}

// testUnit is a unit of random values (of a player, with its info), of the ones of the reports.
func testUnit(t testing.TB, r *rand.Rand) cmem {
	u := newObject(t)
	for _, off := range []int{4, 16, 20, 132, 340, 440, 488} {
		u.set32(off, r.Uint32())
	}
	u.set32(8, []uint32{0, 4, 4, 0x800004, 0x800000, 0x400}[r.IntN(6)])
	u.set32(16, []uint32{0, 0x1000000, r.Uint32()}[r.IntN(3)])
	u.set32(36, []uint32{0, 7, 0x7FFF, 0x8000, uint32(r.IntN(0x10000))}[r.IntN(5)])
	u.set32(40, []uint32{0, 9, 0x8000, uint32(r.IntN(0x10000))}[r.IntN(4)])
	if r.IntN(4) != 0 {
		// (Not of a max of 0: the C code divides by it.)
		h := newCmem(t, 8)
		h.set16(0, uint16(r.IntN(200)))
		h.set16(4, uint16(1+r.IntN(200)))
		u.setPtr(556, h)
	}
	ud := newCmem(t, 400)
	for i := range ud {
		ud[i] = uint8(r.Uint32())
	}
	pi := newCmem(t, 4000)
	for i := range pi {
		pi[i] = uint8(r.Uint32())
	}
	pi.set8(2064, uint8([]int{0, 1, 2, 3, 31}[r.IntN(5)]))
	ud.setPtr(276, pi)
	u.setPtr(748, ud)
	return u
}

func TestNetReports(t *testing.T) {
	s := newTestServer(t)
	setGameFlags(t, 0)
	net := newTestNet(t)
	rate := cmemmap(0x587000, 4728, 4).restored(t)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		net.reset(t, r)
		rate.set32(0, uint32(1+r.IntN(3)))
		u := testUnit(t, r)
		// (Of the team, at 57, and its neighbors.)
		u.set32(56, r.Uint32())
		ua := u.addr(0)
		if r.IntN(8) == 0 {
			ua = 0
		}
		a1 := int32([]uint32{255, 0, 1, 3, 0x81}[r.IntN(5)])
		c1, c2 := int8(r.Uint32()), int8(r.Uint32())
		var ret any
		switch r.IntN(28) {
		case 0:
			ret = ctest_sub_4D6A20(a1, (*server.Object)(intPtr(u.addr(0))))
		case 1:
			ret = ctest_sub_4D7280(a1, c1)
		case 2:
			ret = ctest_sub_4D7450(a1, int16(r.Uint32()))
		case 3:
			ret = ctest_nox_xxx_netCreatureCmd_4D7EE0(a1, c1)
		case 4:
			ret = ctest_nox_xxx_netNotifyRate_4D7F10(a1)
		case 5:
			ret = ctest_nox_xxx_netReportObjectPoison_4D7F40((*server.Object)(intPtr(u.addr(0))), (*nox_object_t)(testUnit(t, r).ptr(0)), c1)
		case 6:
			ret = ctest_nox_xxx_netReportAnimFrame_4D81F0(a1, u.ptr(0))
		case 7:
			ret = ctest_nox_xxx_netReportXStatus_4D8230(a1, u.ptr(0))
		case 8:
			ret = ctest_nox_xxx_netReportPlrStatus_4D8270(u.addr(0))
		case 9:
			ret = ctest_nox_xxx_netReportCharges_4D82B0(a1, (*nox_object_t)(u.ptr(0)), c1, c2)
		case 10:
			ret = ctest_nox_xxx_netReportDequip_4D8590(a1, (*nox_object_t)(u.ptr(0)))
		case 11:
			ret = ctest_nox_xxx_netReportTotalHealth_4D85C0(a1, u.ptr(0)) != 0
		case 12:
			ret = ctest_nox_xxx_netReportUnitCurrentHP_4D8620(a1, u.ptr(0)) != 0
		case 13:
			ret = ctest_nox_xxx_netSendTeam_4D8670(a1, u.ptr(0)) != 0
		case 14:
			ret = ctest_nox_xxx_netReportHealthDelta_4D8760(a1, int16(r.Uint32()), int16([]int{-5, -1, 0, 3, int(int16(r.Uint32()))}[r.IntN(5)]))
		case 15:
			// (Of the health data of the item, at 556, of a max of 0 for some.)
			if h := u.u32(556); h != 0 && r.IntN(3) == 0 {
				cmemAt(unsafe.Pointer(uintptr(h)), 8).set16(4, 0)
			}
			ret = ctest_nox_xxx_itemReportHealth_4D87A0(a1, (*nox_object_t)(u.ptr(0))) != 0
		case 16:
			ret = uint32(ctest_nox_xxx_netReportStamina_4D8800(a1, u.addr(0))) == uint32(u.addr(0))
		case 17:
			ret = ctest_sub_4D8840(a1, (*server.Object)(intPtr(u.addr(0))))
		case 18:
			ret = uint32(ctest_sub_4D8870(a1, u.addr(0))) == uint32(u.addr(0))
		case 19:
			if u.u32(556) == 0 {
				// (Of the health data: the C code reads it.)
				u.setPtr(556, newCmem(t, 8))
			}
			ret = ctest_nox_xxx_servSendStats_4D8990(a1, u.addr(0), c1)
		case 20:
			ret = ctest_nox_xxx_netReportArmorVal_4D8A30(a1, int32(r.Uint32()))
		case 21:
			ret = ctest_nox_xxx_netReportDrop_4D8B50(a1, (*nox_object_t)(u.ptr(0)))
		case 22:
			ret = uint32(ctest_nox_xxx_netSendDMWinner_4D8B90(ua, c1)) == uint32(ua)
		case 23:
			ret = ctest_nox_xxx_netSendDMTeamWinner_4D8BF0((*server.Team)(intPtr(ua)), c1)
		case 24:
			ret = ctest_nox_xxx_netFlagballWinner_4D8C40((*server.Team)(intPtr(u.addr(0))))
		case 25:
			ret = ctest_nox_xxx_netFlagWinner_4D8C40_4D8C80((*server.Team)(intPtr(ua)), c1)
		case 26:
			ret = uint32(ctest_nox_xxx_scavengerHuntReport_4D8CD0(u.addr(0))) == uint32(u.addr(0))
		default:
			ret = ctest_nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(u.ptr(0)))
		}
		res = append(res, ret, net.sent(), net.seqs.clone())
	}
	require.Equal(t, "fe7f51f823467946f74e5de1981ba7c8d90b5976", hashResults(res...))
}
