package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// More functions that report values of units, players and games to players, as important
// messages, ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_netReportEnchant_4D8F90
func nox_xxx_netReportEnchant_4D8F90(a1 C.int, a2 *C.uint32_t) C.int {
	p := unsafe.Pointer(a2)
	return netSend(a1, pkt([]byte{90}, unitCode(p), AsObjectP(p).Buffs), 1, true)
}

//export nox_xxx_netReportObjHidden_4D8FD0
func nox_xxx_netReportObjHidden_4D8FD0(a1 C.int, a2 *C.uint32_t) {
	p := unsafe.Pointer(a2)
	if uint32(AsObjectP(p).ObjClass)&0x800000 == 0 {
		return
	}
	op := byte(56)
	if uint32(AsObjectP(p).ObjFlags)&0x1000000 != 0 {
		op = 55
	}
	netSend(a1, pkt([]byte{op}, unitCode(p)), 1, false)
}

//export nox_xxx_netFxShield_0_4D9200
func nox_xxx_netFxShield_0_4D9200(a1, a2 C.int) C.int {
	b := pkt([]byte{109}, uint16(AsObjectP(intPtr(a2)).NetCode))
	if nox_common_gameFlags_check_40A5C0(0x8000000) {
		b[2] |= 0x80
	}
	return netSend(a1, b, 1, true)
}

//export nox_xxx_netSendUnMonitorCrea_4D92A0
func nox_xxx_netSendUnMonitorCrea_4D92A0(a1 C.int, a2 *C.uint32_t) C.int {
	return netSend(a1, pkt([]byte{0xDC}, unitCode(unsafe.Pointer(a2))), 1, true)
}

//export nox_xxx_netReportStatsSpeed_4D9360
func nox_xxx_netReportStatsSpeed_4D9360(a1 C.int, a2 *C.uint32_t, a3 C.char, a4 C.int) C.int {
	return netSend(a1, pkt([]byte{104}, unitCode(unsafe.Pointer(a2)), uint32(a4), uint8(a3)), 1, false)
}

// journalMsg is the journal message of the op, of the name (of up to 64 bytes, then zeros) and
// the value.
func journalMsg(op byte, name unsafe.Pointer, val uint16) []byte {
	b := make([]byte, 68)
	b[0], b[1] = 0xD5, op
	src := unsafe.Slice((*byte)(name), 64)
	for i := 0; i < 64; i++ {
		if b[2+i] = src[i]; b[2+i] == 0 {
			break
		}
	}
	b[66], b[67] = byte(val), byte(val>>8)
	return b
}

//export nox_xxx_netSendJournalAdd_4D9440
func nox_xxx_netSendJournalAdd_4D9440(a1 C.int, a2p *C.nox_playerInfo_journal) C.int {
	return netSend(a1, journalMsg(1, unsafe.Pointer(&a2p.entry[0]), uint16(a2p.field_3)), 1, false)
}

//export nox_xxx_netSendJournalRemove_4D94A0
func nox_xxx_netSendJournalRemove_4D94A0(a1 C.int, a2 *C.char) C.int {
	return netSend(a1, journalMsg(2, unsafe.Pointer(a2), 0), 1, false)
}

//export nox_xxx_netSendJournalUpdate_4D9500
func nox_xxx_netSendJournalUpdate_4D9500(a1, a2 C.int) C.int {
	j := (*C.nox_playerInfo_journal)(intPtr(a2))
	return netSend(a1, journalMsg(3, unsafe.Pointer(&j.entry[0]), uint16(j.field_3)), 1, false)
}

//export nox_xxx_netSendChapterEnd_4D9560
func nox_xxx_netSendChapterEnd_4D9560(a1 C.int, a2 C.char, a3 C.int) C.int {
	return netSend(a1, []byte{0xD6, byte(a2), byte(bool2int(a3 == 1))}, 1, false)
}

//export nox_xxx_netSendFlagStatus_4D95A0
func nox_xxx_netSendFlagStatus_4D95A0(a1 C.int, a2, a3, a4 C.char, a5 C.short) C.int {
	return netSend(a1, pkt([]byte{0xD8, byte(a3), byte(a2), byte(a4)}, uint16(a5)), 1, true)
}

//export nox_xxx_netSendBallStatus_4D95F0
func nox_xxx_netSendBallStatus_4D95F0(a1 C.int, a2 C.char, a3 C.short) C.int {
	return netSend(a1, pkt([]byte{0xD9, byte(a2)}, uint16(a3)), 1, true)
}

//export nox_xxx_netReportSpellStat_4D9630
func nox_xxx_netReportSpellStat_4D9630(a1, a2 C.int, a3 C.char) C.int {
	return netSend(a1, pkt([]byte{0xDF}, uint32(a2), uint8(a3)), 1, false)
}

//export nox_xxx_netSendSecondaryWeapon_4D9670
func nox_xxx_netSendSecondaryWeapon_4D9670(a1 C.int, a2 *C.uint32_t, a3 C.char) C.int {
	return netSend(a1, pkt([]byte{0xE0}, unitCode(unsafe.Pointer(a2)), uint8(a3)), 0, true)
}

//export nox_xxx_netMsgLastQuiver_4D96B0
func nox_xxx_netMsgLastQuiver_4D96B0(a1 C.int, a2 *C.uint32_t) C.int {
	return netSend(a1, pkt([]byte{0xE1}, unitCode(unsafe.Pointer(a2))), 0, true)
}

//export nox_xxx_netMsgInventoryLoaded_4D96E0
func nox_xxx_netMsgInventoryLoaded_4D96E0(a1 C.int) C.int {
	return netSend(a1, []byte{113}, 0, true)
}

//export nox_xxx_netFriendAddRemove_4D97A0
func nox_xxx_netFriendAddRemove_4D97A0(a1 C.int, a2 *C.uint32_t, a3 C.int) C.int {
	op := byte(52)
	if a3 != 1 {
		op = 53
	}
	return netSend(a1, pkt([]byte{op}, unitCode(unsafe.Pointer(a2))), 1, true)
}

//export sub_4D97E0
func sub_4D97E0(a1 C.int) C.int {
	return netSend(a1, []byte{54}, 1, true)
}

//export nox_xxx_netMsgFadeBeginPlayer
func nox_xxx_netMsgFadeBeginPlayer(pl, a1, a2 C.int) C.int {
	return netSend(pl, []byte{0xE4, byte(bool2int(a1 != 0)), byte(bool2int(a2 != 0))}, 1, true)
}

//export sub_4D9CF0
func sub_4D9CF0(a1 C.int) C.int {
	return netSend(a1, []byte{0xF0, 0}, 1, true)
}

//export sub_4D9D20
func sub_4D9D20(a1 C.int, a2p *nox_object_t) C.int {
	return netSend(a1, pkt([]byte{0xF0, 1}, uint16(AsObjectP(unsafe.Pointer(a2p)).NetCode)), 1, true)
}

//export sub_4D9D60
func sub_4D9D60(a1, a2 C.int) C.int {
	p := intPtr(a2)
	return netSend(a1, pkt([]byte{0xF0, 4, uint8(asPlayerUpdate(AsObjectP(p).UpdateData).Field80)}, uint16(AsObjectP(p).NetCode)), 1, false)
}

//export sub_4D9DF0
func sub_4D9DF0(a1, a2 C.int, a3 C.char) C.int {
	return netSend(a1, pkt([]byte{0xF0, 22, byte(a3)}, uint16(AsObjectP(intPtr(a2)).NetCode)), 1, false)
}

//export sub_4D9E30
func sub_4D9E30(a1, a2 C.int, a3 C.char) C.int {
	return netSend(a1, pkt([]byte{0xF0, 23, byte(a3)}, uint16(AsObjectP(intPtr(a2)).NetCode)), 1, false)
}

//export nox_xxx_netGauntlet_4D9E70
func nox_xxx_netGauntlet_4D9E70(a1 C.int) C.int {
	return netSend(a1, []byte{0xF0, 20}, 1, false)
}

//export nox_xxx_netGuiGameSettings_4DD9B0
func nox_xxx_netGuiGameSettings_4DD9B0(a1 C.char, a2 unsafe.Pointer, a3 C.int) C.int {
	b := append([]byte{0xB1, byte(a1)}, unsafe.Slice((*byte)(a2), 0x3A)...)
	return netSend(a3, b, 0, true)
}
