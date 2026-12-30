package legacy

import (
	"bytes"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of more C functions that report values of units, players and games to players, as
// important messages. The expected values are those of the original C code.

// testJournal is a journal entry of a random name (of up to 63 bytes) and value.
func testJournal(t testing.TB, r *rand.Rand) cmem {
	j := newCmem(t, 76)
	for i := range 64 {
		j[i] = uint8(1 + r.IntN(255))
	}
	// (Or of 64 bytes, of the end in the next field, at 64: the C code copies it too.)
	j[[]int{0, 1, 30, 62, 63, 64}[r.IntN(6)]] = 0
	j.set16(72, uint16(r.IntN(0x10000)))
	return j
}

// maskStrings zeroes the bytes after the strings of the journal messages (of 68 bytes, from 2),
// and the last 2 bytes of the ones to remove: the C code leaves them uninitialized.
func maskStrings(sent []any) {
	for i := 0; i+2 < len(sent); i += 9 {
		b := sent[i+2].([]byte)
		if len(b) != 68 || b[0] != 0xD5 {
			continue
		}
		if n := bytes.IndexByte(b[2:66], 0); n >= 0 {
			for j := 2 + n; j < 66; j++ {
				b[j] = 0
			}
		}
		if b[1] == 2 {
			b[66], b[67] = 0, 0
		}
	}
}

func TestNetReports2(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 0x8000000, r.Uint32()}[r.IntN(3)]))
		net.reset(t, r)
		u := testUnit(t, r)
		a1 := int32([]uint32{255, 0, 1, 3, 0x81}[r.IntN(5)])
		c1, c2, c3 := int8(r.Uint32()), int8(r.Uint32()), int8(r.Uint32())
		i1 := int32([]uint32{0, 1, 2, r.Uint32()}[r.IntN(4)])
		var ret any
		switch r.IntN(25) {
		case 0:
			ret = ctest_nox_xxx_netReportEnchant_4D8F90(a1, u.ptr(0))
		case 1:
			if r.IntN(2) == 0 {
				u.set32(8, r.Uint32())
			}
			ctest_nox_xxx_netReportObjHidden_4D8FD0(a1, u.ptr(0))
		case 2:
			ret = ctest_nox_xxx_netFxShield_0_4D9200(a1, (*server.Object)(intPtr(u.addr(0))))
		case 3:
			ret = ctest_nox_xxx_netSendUnMonitorCrea_4D92A0(a1, (*nox_object_t)(u.ptr(0)))
		case 4:
			ret = ctest_nox_xxx_netReportStatsSpeed_4D9360(a1, (*nox_object_t)(u.ptr(0)), c1, int32(r.Uint32()))
		case 5:
			ret = ctest_nox_xxx_netSendJournalAdd_4D9440(a1, (*nox_playerInfo_journal)(testJournal(t, r).ptr(0)))
		case 6:
			ret = ctest_nox_xxx_netSendJournalRemove_4D94A0(a1, testJournal(t, r).ptr(0))
		case 7:
			ret = ctest_nox_xxx_netSendJournalUpdate_4D9500(a1, (*nox_playerInfo_journal)(intPtr(testJournal(t, r).addr(0))))
		case 8:
			ret = ctest_nox_xxx_netSendChapterEnd_4D9560(a1, c1, i1)
		case 9:
			ret = ctest_nox_xxx_netSendFlagStatus_4D95A0(a1, c1, c2, c3, int16(r.Uint32()))
		case 10:
			ret = ctest_nox_xxx_netSendBallStatus_4D95F0(a1, c1, int16(r.Uint32()))
		case 11:
			ret = ctest_nox_xxx_netReportSpellStat_4D9630(a1, int32(r.Uint32()), c1)
		case 12:
			ret = ctest_nox_xxx_netSendSecondaryWeapon_4D9670(a1, (*nox_object_t)(u.ptr(0)), c1)
		case 13:
			ret = ctest_nox_xxx_netMsgLastQuiver_4D96B0(a1, (*nox_object_t)(u.ptr(0)))
		case 14:
			ret = ctest_nox_xxx_netMsgInventoryLoaded_4D96E0(a1)
		case 15:
			ret = ctest_nox_xxx_netFriendAddRemove_4D97A0(a1, (*nox_object_t)(u.ptr(0)), i1)
		case 16:
			ret = ctest_sub_4D97E0(a1)
		case 17:
			ret = ctest_nox_xxx_netMsgFadeBeginPlayer(a1, i1, int32([]uint32{0, 1, 0x100, r.Uint32()}[r.IntN(4)]))
		case 18:
			ret = ctest_sub_4D9CF0(a1)
		case 19:
			ret = ctest_sub_4D9D20(a1, (*nox_object_t)(u.ptr(0)))
		case 20:
			ret = ctest_sub_4D9D60(a1, (*server.Object)(intPtr(u.addr(0))))
		case 21:
			ret = ctest_sub_4D9DF0(a1, (*server.Object)(intPtr(u.addr(0))), c1)
		case 22:
			ret = ctest_sub_4D9E30(a1, (*server.Object)(intPtr(u.addr(0))), c1)
		case 23:
			ret = ctest_nox_xxx_netGauntlet_4D9E70(a1)
		default:
			b := newCmem(t, 58)
			for i := range b {
				b[i] = uint8(r.Uint32())
			}
			ret = ctest_nox_xxx_netGuiGameSettings_4DD9B0(c1, b.ptr(0), a1)
		}
		sent := net.sent()
		maskStrings(sent)
		res = append(res, ret, sent, net.seqs.clone())
	}
	require.Equal(t, "8491fa52e7befc9475a860307ae3389933b93112", hashResults(res...))
}
