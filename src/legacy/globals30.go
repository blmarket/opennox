package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

// Functions (of more files) that report values of units, players and games to players, as
// important messages, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

func nox_xxx_netReportPlayerStatus_417630(pl *nox_playerInfo) int32 {
	p := unsafe.Pointer(pl)
	return netSend(255, pkt([]byte{106}, uint16(AsPlayerP(p).NetCodeVal), AsPlayerP(p).Field3680&0x423), 0, true)
}

func nox_xxx_netChangeTeamID_419090(a1 *server.Team, a2 int32) {
	if a1 == nil {
		return
	}
	a1.Lessons = int(uint32(a2))
	if nox_common_gameFlags_check_40A5C0(1) {
		netSend(159, pkt([]byte{0xC4, 8}, uint32(uint8(a1.IDVal)), uint32(a1.Lessons)), 1, true)
	}
}

// unitPlayerOf is the index of the player of the unit, if a player unit.
func unitPlayerOf(a1 int32) (int32, bool) {
	if AsObjectP(intPtr(a1)).ObjClass&4 == 0 {
		return 0, false
	}
	return unitPlayer((*server.Object)(intPtr(a1))), true
}

func nox_xxx_netSendRewardNotify_4FAD50(a1 int32, a2 int32, a3 *server.Object, a4 int8) int32 {
	if a1 == 0 {
		return a1
	}
	pl, ok := unitPlayerOf(a1)
	if !ok {
		return a1
	}
	var op byte
	switch a2 {
	case 0:
		op = 30
	case 1:
		op = 31
	case 2:
		op = 32
	default:
		return a2 - 2
	}
	return netSend(pl, pkt([]byte{0xF0, op, byte(a4)}, uint16(a3.NetCode)), 1, false)
}

func sub_4FADD0(a1 int32, a2 *int8, a3 int8) {
	if a1 == 0 {
		return
	}
	pl, ok := unitPlayerOf(a1)
	if !ok || a2 == nil {
		return
	}
	// (Of the length of the name, as a byte.)
	n := uint8(cStrlen(a2))
	if n == 0 || n > 0x30 {
		return
	}
	b := make([]byte, 52)
	b[0], b[1], b[51] = 0xF0, 33, byte(a3)
	copy(b[2:], unsafe.Slice((*byte)(unsafe.Pointer(a2)), n))
	netSend(pl, b, 1, false)
}

func nox_xxx_sendSummonCancelFX_523760(a1 int16) int32 {
	return netSend(255, pkt([]byte{127}, uint16(a1)), 1, false)
}

func nox_xxx_netObjectOutOfSight_528A60(a1 int32, a2 *nox_object_t) int32 {
	return netSend(a1, pkt([]byte{50}, unitCode(a2)), 1, false)
}

func nox_xxx_netObjectInShadows_528A90(a1 int32, a2 *nox_object_t) int32 {
	return netSend(a1, pkt([]byte{51}, unitCode(a2)), 1, false)
}

func nox_xxx_netNotifyPlayerDied_54DF00(a1 *server.Object) {
	netSend(255, pkt([]byte{0xE8}, uint16(a1.NetCode)), 0, true)
}

// flagged is the value, with the bit 0x80 for the flag.
func flagged(val byte, flag int32) byte {
	if flag != 0 {
		val |= 0x80
	}
	return val
}

func nox_xxx_netAbilityReport_4D8060(a1, a2, a3 int32) int32 {
	pl, ok := unitPlayerOf(a1)
	if !ok {
		return a1
	}
	val := uint8(unitPlayerInfo((*server.Object)(intPtr(a1))).SpellLvl[a2])
	return netSend(pl, []byte{0xCD, byte(a2), flagged(val, a3)}, 1, true)
}

func nox_xxx_netReportGuideAward_4D8000(a1 int32, a2, a3 int8, a4 int32) int32 {
	pl, ok := unitPlayerOf(a1)
	if !ok {
		return a1
	}
	return netSend(pl, []byte{0xD1, byte(a2), flagged(byte(a3), a4)}, 1, true)
}

func nox_xxx_netSendSpellAward_4D7F90(a1, a2 int32, a3 int8, a4 int32) int32 {
	pl, ok := unitPlayerOf(a1)
	if !ok {
		return a1
	}
	val := uint8(unitPlayerInfo((*server.Object)(intPtr(a1))).SpellLvl[a2])
	return netSend(pl, []byte{111, byte(a2), val, flagged(byte(a3), a4)}, 1, true)
}
