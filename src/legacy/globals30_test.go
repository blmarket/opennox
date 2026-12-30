package legacy

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions (of more files) that report values of units, players and games to
// players, as important messages. The expected values are those of the original C code.

// maskNames zeroes the bytes after the names of the messages of names (of 52 bytes, from 2): the C
// code leaves them uninitialized.
func maskNames(sent []any) {
	for i := 0; i+2 < len(sent); i += 9 {
		b := sent[i+2].([]byte)
		if len(b) != 52 || b[0] != 0xF0 || b[1] != 33 {
			continue
		}
		if n := bytes.IndexByte(b[2:51], 0); n >= 0 {
			for j := 2 + n; j < 51; j++ {
				b[j] = 0
			}
		}
	}
}

// selfOr is "self" for the value of self (an address), or the value.
func selfOr(v, self int32) any {
	if v == self {
		return "self"
	}
	return v
}

func TestNetReports3(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, r.Uint32()}[r.IntN(3)]))
		net.reset(t, r)
		u := testUnit(t, r)
		// (Of the team, at 57, and its neighbors, and of random flags for some.)
		u.set32(56, r.Uint32())
		if r.IntN(4) == 0 {
			u.set32(8, r.Uint32())
		}
		ua := u.addr(0)
		if r.IntN(8) == 0 {
			ua = 0
		}
		a1 := int32([]uint32{255, 0, 1, 3, 0x81}[r.IntN(5)])
		c1, c2 := int8(r.Uint32()), int8(r.Uint32())
		i1 := int32([]uint32{0, 1, 2, r.Uint32()}[r.IntN(4)])
		// (Of the abilities and spells of the player info of the unit.)
		i2 := int32(r.IntN(70))
		var ret any
		switch r.IntN(11) {
		case 0:
			pi := newCmem(t, 4000)
			for i := range pi {
				pi[i] = uint8(r.Uint32())
			}
			ret = ctest_nox_xxx_netReportPlayerStatus_417630((*nox_playerInfo)(pi.ptr(0)))
		case 1:
			ctest_nox_xxx_netChangeTeamID_419090((*server.Team)(intPtr(ua)), int32(r.Uint32()))
			ret = u.u32(52)
		case 2:
			ret = selfOr(ctest_nox_xxx_netSendRewardNotify_4FAD50(ua, int32([]int{0, 1, 2, 3, -1}[r.IntN(5)]), (*server.Object)(intPtr(testUnit(t, r).addr(0))), c1), ua)
		case 3:
			name := newCmem(t, 64)
			for i := range name {
				name[i] = uint8(1 + r.IntN(255))
			}
			name[[]int{0, 1, 2, 47, 48, 49, 60}[r.IntN(7)]] = 0
			p := name.ptr(0)
			if r.IntN(8) == 0 {
				p = nil
			}
			ctest_sub_4FADD0(ua, p, c1)
		case 4:
			ret = ctest_nox_xxx_sendSummonCancelFX_523760(int16(r.Uint32()))
		case 5:
			ret = ctest_nox_xxx_netObjectOutOfSight_528A60(a1, (*nox_object_t)(u.ptr(0)))
		case 6:
			ret = ctest_nox_xxx_netObjectInShadows_528A90(a1, (*nox_object_t)(u.ptr(0)))
		case 7:
			ctest_nox_xxx_netNotifyPlayerDied_54DF00((*server.Object)(intPtr(u.addr(0))))
		case 8:
			ret = selfOr(ctest_nox_xxx_netAbilityReport_4D8060(u.addr(0), i2, i1), u.addr(0))
		case 9:
			ret = selfOr(ctest_nox_xxx_netReportGuideAward_4D8000(u.addr(0), c1, c2, i1), u.addr(0))
		default:
			ret = selfOr(ctest_nox_xxx_netSendSpellAward_4D7F90(u.addr(0), i2, c1, i1), u.addr(0))
		}
		sent := net.sent()
		maskNames(sent)
		res = append(res, ret, sent, net.seqs.clone())
	}
	require.Equal(t, "434583eb9c78bf9bbf3da12e98deab1f8cc44145", hashResults(res...))
}
