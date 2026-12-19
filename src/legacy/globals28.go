package legacy

/*
#include <stdint.h>
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Functions that report values of units, players and games to players, as important messages,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

// netSend queues the packet as an important message to the player a1, with sequence numbers for
// seq (as nox_xxx_netSendPacket1_4E5390, or nox_xxx_netSendPacket0_4E5420 without).
func netSend(a1 C.int, b []byte, a5 C.int, seq bool) C.int {
	return nox_xxx_netSendPacket_4E5030(a1, unsafe.Pointer(&b[0]), C.int(len(b)), 0, a5, C.char(bool2int(seq)))
}

// unitCode is the net code of the unit, as nox_xxx_netGetUnitCodeServ_578AC0.
func unitCode(p unsafe.Pointer) uint16 {
	return uint16(nox_xxx_netGetUnitCodeServ_578AC0((*nox_object_t)(p)))
}

// unitPlayerInfo is the player info of the player unit (by its update data).
func unitPlayerInfo(unit unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(asPlayerUpdate(AsObjectP(unit).UpdateData).Player)
}

// unitPlayer is the index of the player of the player unit.
func unitPlayer(unit unsafe.Pointer) C.int {
	return C.int(AsPlayerP(unitPlayerInfo(unit)).PlayerInd)
}

// pkt is a packet of the bytes, then the values (of 16 or 32 bits, by their types).
func pkt(head []byte, vals ...any) []byte {
	b := append([]byte{}, head...)
	for _, v := range vals {
		switch v := v.(type) {
		case uint8:
			b = append(b, v)
		case uint16:
			b = binary.LittleEndian.AppendUint16(b, v)
		case uint32:
			b = binary.LittleEndian.AppendUint32(b, v)
		}
	}
	return b
}

//export sub_4D6A20
func sub_4D6A20(a1, a2 C.int) C.int {
	return netSend(a1, pkt(nil, uint16(4080), (*[21]uint16)(intPtr(a2))[20]), 1, false)
}

//export sub_4D7280
func sub_4D7280(a1 C.int, a2 C.char) C.int {
	return netSend(a1, []byte{0xF0, 24, byte(a2)}, 1, true)
}

//export sub_4D7450
func sub_4D7450(a1 C.int, a2 C.short) C.int {
	return netSend(a1, pkt([]byte{0xF0, 29}, uint16(a2)), 1, false)
}

//export nox_xxx_netCreatureCmd_4D7EE0
func nox_xxx_netCreatureCmd_4D7EE0(player C.int, orderType C.char) C.int {
	return netSend(player, []byte{0xED, byte(orderType)}, 1, true)
}

//export nox_xxx_netNotifyRate_4D7F10
func nox_xxx_netNotifyRate_4D7F10(a1 C.int) C.int {
	return netSend(a1, []byte{0xEC, byte(nox_xxx_rateGet_40A6C0())}, 1, true)
}

//export nox_xxx_netReportObjectPoison_4D7F40
func nox_xxx_netReportObjectPoison_4D7F40(a1 C.int, a2 *C.uint32_t, a3 C.char) C.int {
	b := pkt([]byte{0xDA}, unitCode(unsafe.Pointer(a2)), uint8(a3))
	return netSend(unitPlayer(intPtr(a1)), b, 1, false)
}

//export nox_xxx_netReportAnimFrame_4D81F0
func nox_xxx_netReportAnimFrame_4D81F0(a1 C.int, a2 *C.uint32_t) C.int {
	p := unsafe.Pointer(a2)
	return netSend(a1, pkt([]byte{107}, unitCode(p), (*[34]uint32)(p)[33]), 1, false)
}

//export nox_xxx_netReportXStatus_4D8230
func nox_xxx_netReportXStatus_4D8230(a1 C.int, a2 *C.uint32_t) C.int {
	p := unsafe.Pointer(a2)
	return netSend(a1, pkt([]byte{101}, unitCode(p), (*[6]uint32)(p)[5]), 1, false)
}

//export nox_xxx_netReportPlrStatus_4D8270
func nox_xxx_netReportPlrStatus_4D8270(a1 C.int) C.int {
	p := intPtr(a1)
	return netSend(unitPlayer(p), pkt([]byte{102}, uint32(AsObjectP(p).ObjFlags)), 1, false)
}

//export nox_xxx_netReportCharges_4D82B0
func nox_xxx_netReportCharges_4D82B0(a1 C.int, item *nox_object_t, a3, a4 C.char) C.int {
	return netSend(a1, pkt([]byte{100}, unitCode(unsafe.Pointer(item)), uint8(a3), uint8(a4)), 0, true)
}

//export nox_xxx_netReportDequip_4D8590
func nox_xxx_netReportDequip_4D8590(a1 C.int, object *nox_object_t) C.int {
	return netSend(a1, pkt([]byte{97}, unitCode(unsafe.Pointer(object))), 0, true)
}

//export nox_xxx_netReportTotalHealth_4D85C0
func nox_xxx_netReportTotalHealth_4D85C0(a1 C.int, a2 *C.uint32_t) C.int {
	p := unsafe.Pointer(a2)
	res := C.int(uint32(uintptr(unsafe.Pointer(AsObjectP(p).HealthData))))
	if res != 0 {
		code := unitCode(p)
		h := unsafe.Pointer(AsObjectP(p).HealthData)
		res = netSend(a1, pkt([]byte{0xDD}, code, *(*uint16)(h), (*server.HealthData)(h).Max), 1, true)
	}
	return res
}

//export nox_xxx_netReportUnitCurrentHP_4D8620
func nox_xxx_netReportUnitCurrentHP_4D8620(a1 C.int, a2 *C.uint32_t) C.int {
	p := unsafe.Pointer(a2)
	res := C.int(uint32(uintptr(unsafe.Pointer(AsObjectP(p).HealthData))))
	if res != 0 {
		code := unitCode(p)
		res = netSend(a1, pkt([]byte{65}, code, uint8(*(*uint16)(unsafe.Pointer(AsObjectP(p).HealthData))>>1)), 1, true)
	}
	return res
}

//export nox_xxx_netSendTeam_4D8670
func nox_xxx_netSendTeam_4D8670(a1 C.int, a2 *C.uint32_t) C.int {
	// (By the percent of the health of the unit.)
	p := unsafe.Pointer(a2)
	res := C.int(uint32(uintptr(unsafe.Pointer(AsObjectP(p).HealthData))))
	if res != 0 {
		code := unitCode(p)
		h := unsafe.Pointer(AsObjectP(p).HealthData)
		res = netSend(a1, pkt([]byte{0xC4, 12}, code, uint8(100*int(*(*uint16)(h))/int((*server.HealthData)(h).Max))), 1, true)
	}
	return res
}

//export nox_xxx_netReportHealthDelta_4D8760
func nox_xxx_netReportHealthDelta_4D8760(a1 C.int, a2, a3 C.short) C.short {
	if a3 >= 0 {
		return a3
	}
	return C.short(netSend(a1, pkt([]byte{66}, uint16(a2), uint16(a3)), 1, false))
}

//export nox_xxx_itemReportHealth_4D87A0
func nox_xxx_itemReportHealth_4D87A0(a1 C.int, item *nox_object_t) C.int {
	p := unsafe.Pointer(item)
	res := C.int(uint32(uintptr(unsafe.Pointer(AsObjectP(p).HealthData))))
	if res != 0 && AsObjectP(p).HealthData.Max != 0 {
		code := unitCode(p)
		h := unsafe.Pointer(AsObjectP(p).HealthData)
		res = netSend(a1, pkt([]byte{68}, code, *(*uint16)(h), (*server.HealthData)(h).Max), 0, true)
	}
	return res
}

//export nox_xxx_netReportStamina_4D8800
func nox_xxx_netReportStamina_4D8800(a1, a2 C.int) C.int {
	p := intPtr(a2)
	if uint8(AsObjectP(p).ObjClass)&4 == 0 {
		return a2
	}
	return netSend(a1, []byte{71, (*[92]uint8)(AsObjectP(p).UpdateData)[91]}, 1, true)
}

//export sub_4D8840
func sub_4D8840(a1, a2 C.int) C.int {
	return netSend(a1, []byte{91, (*[441]uint8)(intPtr(a2))[440]}, 1, false)
}

//export sub_4D8870
func sub_4D8870(a1, a2 C.int) C.int {
	p := intPtr(a2)
	if (*[9]uint8)(p)[8]&4 == 0 {
		return a2
	}
	return netSend(a1, pkt([]byte{74}, AsPlayerP(unitPlayerInfo(p)).GoldVal), 1, false)
}

//export nox_xxx_servSendStats_4D8990
func nox_xxx_servSendStats_4D8990(a1, a2 C.int, a3 C.char) C.char {
	p := intPtr(a2)
	res := C.char(uint8(AsObjectP(p).ObjClass))
	if res&4 == 0 {
		return res
	}
	ud := AsObjectP(p).UpdateData
	pi := unsafe.Pointer(asPlayerUpdate(ud).Player)
	b := pkt([]byte{72}, unitCode(p), AsObjectP(p).HealthData.Max, asPlayerUpdate(ud).ManaMax, AsObjectP(p).CarryCapacity,
		binary.LittleEndian.Uint16((*[2237]byte)(pi)[2235:]), binary.LittleEndian.Uint16((*[2241]byte)(pi)[2239:]), uint8(a3))
	return C.char(netSend(a1, b, 1, false))
}

//export nox_xxx_netReportArmorVal_4D8A30
func nox_xxx_netReportArmorVal_4D8A30(a1, a2 C.int) C.int {
	return netSend(a1, pkt([]byte{73}, uint32(a2)), 1, false)
}

//export nox_xxx_netReportDrop_4D8B50
func nox_xxx_netReportDrop_4D8B50(a1 C.int, object *nox_object_t) C.int {
	p := unsafe.Pointer(object)
	return netSend(a1, pkt([]byte{77}, unitCode(p), (*[3]uint16)(p)[2]), 0, true)
}

//export nox_xxx_netSendDMWinner_4D8B90
func nox_xxx_netSendDMWinner_4D8B90(a1 C.int, a2 C.char) C.int {
	var code uint16
	if a1 != 0 {
		if (*[9]uint8)(intPtr(a1))[8]&4 == 0 {
			return a1
		}
		code = unitCode(intPtr(a1))
	}
	return netSend(255, pkt([]byte{88}, code, uint8(a2), gameFrame()), 1, true)
}

// teamOf is the team (at 57) of a1 as 16 bits, or none.
func teamOf(a1 C.int, none uint16) uint16 {
	if a1 == 0 {
		return none
	}
	return uint16(uint8(asTeamP(intPtr(a1)).IDVal))
}

//export nox_xxx_netSendDMTeamWinner_4D8BF0
func nox_xxx_netSendDMTeamWinner_4D8BF0(a1 C.int, a2 C.char) C.int {
	return netSend(255, pkt([]byte{89}, teamOf(a1, 0), uint8(a2), gameFrame()), 1, true)
}

//export nox_xxx_netFlagballWinner_4D8C40
func nox_xxx_netFlagballWinner_4D8C40(a1 C.int) C.int {
	return netSend(255, pkt([]byte{86}, uint16(uint8(asTeamP(intPtr(a1)).IDVal)), uint8(0), gameFrame()), 1, true)
}

//export nox_xxx_netFlagWinner_4D8C40_4D8C80
func nox_xxx_netFlagWinner_4D8C40_4D8C80(a1 C.int, a2 C.char) C.int {
	return netSend(255, pkt([]byte{87}, teamOf(a1, 0xFFFF), uint8(a2), gameFrame()), 1, true)
}

//export nox_xxx_scavengerHuntReport_4D8CD0
func nox_xxx_scavengerHuntReport_4D8CD0(a1 C.int) C.int {
	p := intPtr(a1)
	ud := AsObjectP(p).UpdateData
	if uint8(AsObjectP(p).ObjClass)&4 == 0 {
		return a1
	}
	pi := unsafe.Pointer(asPlayerUpdate(ud).Player)
	return netSend(255, pkt([]byte{85}, unitCode(p), uint16(AsPlayerP(pi).Field2152), uint16(AsPlayerP(pi).Field2156)), 1, false)
}

//export nox_xxx_netReportLesson_4D8EF0
func nox_xxx_netReportLesson_4D8EF0(a1p *nox_object_t) C.int {
	p := unsafe.Pointer(a1p)
	pi := unitPlayerInfo(p)
	return netSend(255, pkt([]byte{78}, uint16(AsObjectP(p).NetCode), uint32(AsPlayerP(pi).Lessons), AsPlayerP(pi).Field2140), 1, true)
}
