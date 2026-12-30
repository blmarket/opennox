package legacy

import (
	"math/rand/v2"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that report trades to players, as important messages. The expected
// values are those of the original C code.

// testTradeItem is a unit (of testUnit) of random flags, and modifiers (at 692) of none or random
// values.
func testTradeItem(t testing.TB, r *rand.Rand) cmem {
	u := testUnit(t, r)
	u.set32(8, []uint32{0, 0x1000, 0x1000000, 0x2000000, 0x10000000, r.Uint32()}[r.IntN(6)])
	mods := newCmem(t, 16)
	for i := 0; i < 4; i++ {
		if r.IntN(3) != 0 {
			m := newCmem(t, 8)
			m.set32(4, r.Uint32())
			mods.setPtr(4*i, m)
		}
	}
	u.setPtr(692, mods)
	return u
}

// testGold is a unit of gold (of the value at 692).
func testGold(t testing.TB, r *rand.Rand) cmem {
	u := newObject(t)
	v := newCmem(t, 4)
	v.set32(0, r.Uint32())
	u.setPtr(692, v)
	return u
}

func TestTradeReports(t *testing.T) {
	s := newTestServer(t)
	setGameFlags(t, 0)
	net := newTestNet(t)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		u, other := testUnit(t, r), testUnit(t, r)
		item := testTradeItem(t, r)
		ts := newCmem(t, 64)
		third := testUnit(t, r)
		for _, p := range []cmem{other, third} {
			if r.IntN(4) == 0 {
				// (Of random flags, of players or not.)
				p.set32(8, r.Uint32())
			}
		}
		players := []int32{u.addr(0), other.addr(0), third.addr(0)}
		ts.set32(8, uint32(players[r.IntN(3)]))
		ts.set32(12, uint32(players[r.IntN(3)]))
		for _, off := range []int{24, 28} {
			ts.set32(off, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
		}
		ts.set32(40, r.Uint32())
		ts.set32(44, r.Uint32())
		ts.setPtr(48, testGold(t, r))
		ts.setPtr(52, testGold(t, r))
		var ret any
		switch r.IntN(10) {
		case 0:
			ret = ctest_sub_50E820((*server.Object)(intPtr(u.addr(0))), (*server.Object)(intPtr(item.addr(0))))
		case 1:
			ti := newCmem(t, 16)
			ti.setPtr(0, item)
			ti.set32(4, r.Uint32())
			ret = ctest_sub_50F2B0((*server.Object)(intPtr(u.addr(0))), (*server.TradeItem)(ti.ptr(0)))
		case 2:
			ret = ctest_sub_50F450((*server.Object)(intPtr(u.addr(0))))
		case 3:
			ret = ctest_nox_xxx_sendEndTradeMsg_50F560((*server.Object)(intPtr(u.addr(0))))
		case 4:
			ret = ctest_sub_50F6E0((*server.Object)(intPtr(u.addr(0))))
		case 5:
			ret = ctest_sub_50F720((*server.Object)(intPtr(u.addr(0))), (*server.TradeSession)(ts.ptr(0)))
		case 6:
			ret = ctest_nox_xxx_tradeP2PUpdStuff_50FA00((*server.Object)(intPtr(u.addr(0))), (*server.TradeSession)(ts.ptr(0)))
			if ts.u32(8) != uint32(u.addr(0)) && ts.u32(12) != uint32(u.addr(0)) {
				// (Of the values of no player of the trade: the C code leaves them uninitialized.)
				for p := net.tail.u32(0); p != 0; {
					m := cmemAt(unsafe.Pointer(uintptr(p)), 416)
					if m[401] == 14 && m[251] == 0xC9 && m[252] == 6 {
						for i := 253; i < 265; i++ {
							m[i] = 0
						}
					}
					p = m.u32(412)
				}
			}
		case 7:
			ret = ctest_sub_50FF90((*server.Object)(intPtr(u.addr(0))), int32(r.Uint32()), (*server.Object)(intPtr(item.addr(0))))
		case 8:
			ret = ctest_sub_50FAE0((*server.Object)(intPtr(u.addr(0))), (*server.Object)(intPtr(players[r.IntN(3)])), int32(r.Uint32()), (*server.Object)(intPtr(item.addr(0))), int32(r.Uint32()))
		default:
			ret = ctest_sub_5104F0((*server.Object)(intPtr(u.addr(0))), int16(r.Uint32()))
		}
		res = append(res, ret, net.sent(), net.seqs.clone())
	}
	require.Equal(t, "861cd53372017f3c8a9ae0f948fbf4ce85b7da6f", hashResults(res...))
}
