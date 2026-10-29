package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
)

// Unit tests of C functions of orders of creatures, stamina, the items of shops (and gems), and
// tables and values of the server. The expected values are those of the original C code.

func TestShopsOrders(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	setTestTypes(t, s, "Wolf", "Diamond", "Emerald", "Ruby", "AnkhTradable")
	t.Cleanup(s.Players.ResetAll)
	gems := cmemmap(0x5D4594, 2386520, 28).restored(t)
	vals := []cmem{cmemmap(0x5D4594, 2388656, 4).restored(t), cmemmap(0x973F18, 35972, 8).restored(t)}
	// Tables at 215824 and 217668: not loaded for the tests.
	tables := []cmem{cmemmap(0x587000, 215824, 4*27).restored(t), cmemmap(0x587000, 217668, 4*10).restored(t)}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 4096, r.Uint32()}[r.IntN(3)]))
		net.reset(t, r)
		for i := 0; i < len(gems); i += 4 {
			gems.set32(i, []uint32{0, 0, 1, 2, 3, 4, 5}[r.IntN(7)])
		}
		for _, m := range append(append([]cmem{}, vals...), tables...) {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		s.Players.ResetAll()
		n := r.IntN(4)
		for i := 0; i < n; i++ {
			s.Players.NewRaw(100 + i)
		}
		u := testUnit(t, r)
		item := testTradeItem(t, r)
		item.set32(4, uint32(r.IntN(6)))
		var ret any
		switch r.IntN(10) {
		case 0:
			if n == 0 {
				s.Players.NewRaw(100)
				n = 1
			}
			// (Of the players: the C code sets the order of one.)
			ind := r.IntN(n)
			ret = ctest_nox_xxx_orderUnitLocal_500C70(int32(ind), int32(r.Uint32()))
			res = append(res, cmemAt(s.Players.ByInd(ntype.PlayerInd(ind)).C(), 4800).u32(3648))
		case 1:
			ctest_sub_4F7DB0(u.addr(0), int8(r.Uint32()))
			res = append(res, cmemAt(unsafe.Pointer(uintptr(u.u32(748))), 400)[91])
		case 2:
			a2 := u.addr(0)
			if r.IntN(4) == 0 {
				a2 = 0
			}
			ret = ctest_sub_500CA0(int32(r.IntN(10)), a2)
		case 3:
			ret = ctest_sub_4FA280(int32([]uint32{0, 1, 2, 3, 4, 1 << 26, 1 << 27, r.Uint32()}[r.IntN(8)]))
		case 4:
			// A shop of items.
			var items testMems
			for i, m := 0, r.IntN(4); i < m; i++ {
				ti := newCmem(t, 16)
				it := testTradeItem(t, r)
				ti.setPtr(0, it)
				ti.set32(4, r.Uint32())
				items = append(items, ti)
			}
			h, _ := linkList(items, 8, 12)
			ts := newCmem(t, 64)
			ts.set32(20, h)
			v := ctest_nox_xxx_servSendShopItems_50F280(u.addr(0), ts.ptr(0))
			// (Of the shop, for no items.)
			ret = selfOr(v, ts.addr(0))
		case 5:
			ret = ctest_sub_5105D0(item.addr(0))
		case 6:
			ret = ctest_sub_510540(item.addr(0))
		case 7:
			ret = ctest_sub_51A940(int32(r.Uint32()))
		case 8:
			ret = ctest_sub_51D100(int32([]uint32{0, 1, 2, r.Uint32()}[r.IntN(4)]))
		default:
			ret = ctest_sub_51D0F0(int8(r.Uint32()))
		}
		res = append(res, ret, gems.clone(), net.sent(), net.seqs.clone())
		for _, m := range vals {
			res = append(res, m.clone())
		}
	}
	require.Equal(t, "5883b517b14f6de06a9424d8d776e3c91e91b751", hashResults(res...))
}
