package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the messages of the clients to the host (of the equips, trades,
// votes, and failures of the inventory). The expected values are those of the original C code.

func TestClientMessages(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, r.Uint32()}[r.IntN(3)]))
		// A drawable (of its net code at 128, and its flags at 112), or none.
		d := newCmem(t, 132)
		d.set32(128, []uint32{0, 1, 0x7FFF, 0x8000, uint32(r.IntN(0x8000)), r.Uint32()}[r.IntN(6)])
		d.set32(112, []uint32{0, 0x20000000, 0x400000, r.Uint32()}[r.IntN(4)])
		a1 := d.addr(0)
		if r.IntN(8) == 0 {
			a1 = 0
		}
		v := int16(r.Uint32())
		var ret any
		switch r.IntN(14) {
		case 0:
			ret = ctest_nox_xxx_clientDequip_464B70((*client.Drawable)(intPtr(a1)))
		case 1:
			ret = ctest_nox_xxx_clientEquip_4623B0((*client.Drawable)(intPtr(a1)))
		case 2:
			ret = ctest_nox_xxx_send2ServInvenFail_461630(v)
		case 3:
			ret = ctest_nox_xxx_clientReportSecondaryWeapon_4BF010((*client.Drawable)(intPtr(a1)))
		case 4:
			ret = ctest_nox_xxx_clientVote_48D3E0()
		case 5:
			ret = ctest_sub_48D3B0()
		case 6:
			ret = ctest_nox_xxx_clientTrade_4C0CE0()
		case 7:
			ret = ctest_nox_xxx_func_4C0610()
		case 8:
			ret = ctest_nox_xxx_clientTrade_465870(v)
		case 9:
			ret = ctest_nox_xxx_trade_4657B0(v)
		case 10:
			ret = ctest_nox_client_tradeXxxSellAccept_4796D0(v)
		case 11:
			ret = ctest_sub_479840(v)
		case 12:
			ret = ctest_nox_xxx_clientTrade_0_4C08E0((*client.Drawable)(intPtr(a1)))
		default:
			ret = ctest_sub_479700(v, int8(r.Uint32()))
		}
		res = append(res, ret, nl.take(), net.sent(), net.seqs.clone())
	}
	require.Equal(t, "70c5fbac766faf1668b265634e52c8fcafa63f7b", hashResults(res...))
}
