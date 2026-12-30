package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Functions that report values of units, players and games to players, as important messages,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

// netSend queues the packet as an important message to the player a1, with sequence numbers for
// seq (as nox_xxx_netSendPacket1_4E5390, or nox_xxx_netSendPacket0_4E5420 without).
func netSend(a1 int32, b []byte, a5 int32, seq bool) int32 {
	return nox_xxx_netSendPacket_4E5030(a1, unsafe.Pointer(&b[0]), int32(len(b)), 0, a5, int8(bool2int(seq)))
}

// unitCode is the net code of the unit, as nox_xxx_netGetUnitCodeServ_578AC0.
func unitCode(p *nox_object_t) uint16 {
	return uint16(nox_xxx_netGetUnitCodeServ_578AC0(p))
}

// unitPlayerInfo is the player info of the player unit (by its update data).
func unitPlayerInfo(unit *server.Object) *server.Player {
	return asPlayerUpdate(unit.UpdateData).Player
}

// unitPlayer is the index of the player of the player unit.
func unitPlayer(unit *server.Object) int32 {
	return int32(unitPlayerInfo(unit).PlayerInd)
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

func sub_4D6A20(a1 int32, a2 *server.Object) int32 {
	return netSend(a1, pkt(nil, uint16(4080), uint16(a2.Extent)), 1, false)
}

func sub_4D7280(a1 int32, a2 int8) int32 {
	return netSend(a1, []byte{0xF0, 24, byte(a2)}, 1, true)
}

func sub_4D7450(a1 int32, a2 int16) int32 {
	return netSend(a1, pkt([]byte{0xF0, 29}, uint16(a2)), 1, false)
}

func nox_xxx_netCreatureCmd_4D7EE0(player int32, orderType int8) int32 {
	return netSend(player, []byte{0xED, byte(orderType)}, 1, true)
}

func nox_xxx_netNotifyRate_4D7F10(a1 int32) int32 {
	return netSend(a1, []byte{0xEC, byte(nox_xxx_rateGet_40A6C0())}, 1, true)
}

func nox_xxx_netReportObjectPoison_4D7F40(a1 *server.Object, a2 *nox_object_t, a3 int8) int32 {
	b := pkt([]byte{0xDA}, unitCode(a2), uint8(a3))
	return netSend(unitPlayer(a1), b, 1, false)
}

func nox_xxx_netReportAnimFrame_4D81F0(a1 int32, a2 *uint32) int32 {
	p := unsafe.Pointer(a2)
	return netSend(a1, pkt([]byte{107}, unitCode((*nox_object_t)(p)), AsObjectP(p).Field33), 1, false)
}

func nox_xxx_netReportXStatus_4D8230(a1 int32, a2 *uint32) int32 {
	p := unsafe.Pointer(a2)
	return netSend(a1, pkt([]byte{101}, unitCode((*nox_object_t)(p)), AsObjectP(p).Field5), 1, false)
}

func nox_xxx_netReportPlrStatus_4D8270(a1 int32) int32 {
	p := intPtr(a1)
	return netSend(unitPlayer((*server.Object)(p)), pkt([]byte{102}, uint32(AsObjectP(p).ObjFlags)), 1, false)
}

func nox_xxx_netReportCharges_4D82B0(a1 int32, item *nox_object_t, a3, a4 int8) int32 {
	return netSend(a1, pkt([]byte{100}, unitCode(item), uint8(a3), uint8(a4)), 0, true)
}

func nox_xxx_netReportDequip_4D8590(a1 int32, object *nox_object_t) int32 {
	return netSend(a1, pkt([]byte{97}, unitCode(object)), 0, true)
}

func nox_xxx_netReportTotalHealth_4D85C0(a1 int32, a2 *uint32) int32 {
	p := unsafe.Pointer(a2)
	res := int32(uint32(uintptr(unsafe.Pointer(AsObjectP(p).HealthData))))
	if res != 0 {
		code := unitCode((*nox_object_t)(p))
		h := unsafe.Pointer(AsObjectP(p).HealthData)
		res = netSend(a1, pkt([]byte{0xDD}, code, *(*uint16)(h), (*server.HealthData)(h).Max), 1, true)
	}
	return res
}

func nox_xxx_netReportUnitCurrentHP_4D8620(a1 int32, a2 *uint32) int32 {
	p := unsafe.Pointer(a2)
	res := int32(uint32(uintptr(unsafe.Pointer(AsObjectP(p).HealthData))))
	if res != 0 {
		code := unitCode((*nox_object_t)(p))
		res = netSend(a1, pkt([]byte{65}, code, uint8(*(*uint16)(unsafe.Pointer(AsObjectP(p).HealthData))>>1)), 1, true)
	}
	return res
}

func nox_xxx_netSendTeam_4D8670(a1 int32, a2 *uint32) int32 {
	// (By the percent of the health of the unit.)
	p := unsafe.Pointer(a2)
	res := int32(uint32(uintptr(unsafe.Pointer(AsObjectP(p).HealthData))))
	if res != 0 {
		code := unitCode((*nox_object_t)(p))
		h := unsafe.Pointer(AsObjectP(p).HealthData)
		res = netSend(a1, pkt([]byte{0xC4, 12}, code, uint8(100*int(*(*uint16)(h))/int((*server.HealthData)(h).Max))), 1, true)
	}
	return res
}

func nox_xxx_netReportHealthDelta_4D8760(a1 int32, a2, a3 int16) int16 {
	if a3 >= 0 {
		return a3
	}
	return int16(netSend(a1, pkt([]byte{66}, uint16(a2), uint16(a3)), 1, false))
}

func nox_xxx_itemReportHealth_4D87A0(a1 int32, item *nox_object_t) int32 {
	p := unsafe.Pointer(item)
	res := int32(uint32(uintptr(unsafe.Pointer(AsObjectP(p).HealthData))))
	if res != 0 && AsObjectP(p).HealthData.Max != 0 {
		code := unitCode((*nox_object_t)(p))
		h := unsafe.Pointer(AsObjectP(p).HealthData)
		res = netSend(a1, pkt([]byte{68}, code, *(*uint16)(h), (*server.HealthData)(h).Max), 0, true)
	}
	return res
}

func nox_xxx_netReportStamina_4D8800(a1, a2 int32) int32 {
	p := intPtr(a2)
	if uint8(AsObjectP(p).ObjClass)&4 == 0 {
		return a2
	}
	return netSend(a1, []byte{71, asPlayerUpdate(AsObjectP(p).UpdateData).Field22_3}, 1, true)
}

func sub_4D8840(a1 int32, a2 *server.Object) int32 {
	return netSend(a1, []byte{91, uint8(a2.Field110)}, 1, false)
}

func sub_4D8870(a1, a2 int32) int32 {
	p := intPtr(a2)
	if AsObjectP(p).ObjClass&4 == 0 {
		return a2
	}
	return netSend(a1, pkt([]byte{74}, unitPlayerInfo((*server.Object)(p)).GoldVal), 1, false)
}

func nox_xxx_servSendStats_4D8990(a1, a2 int32, a3 int8) int8 {
	p := intPtr(a2)
	res := int8(uint8(AsObjectP(p).ObjClass))
	if res&4 == 0 {
		return res
	}
	ud := AsObjectP(p).UpdateData
	pi := asPlayerUpdate(ud).Player
	b := pkt([]byte{72}, unitCode((*nox_object_t)(p)), AsObjectP(p).HealthData.Max, asPlayerUpdate(ud).ManaMax, AsObjectP(p).CarryCapacity,
		uint16(pi.Info().Field2235()), uint16(pi.Info().Field2239()), uint8(a3))
	return int8(netSend(a1, b, 1, false))
}

func nox_xxx_netReportArmorVal_4D8A30(a1, a2 int32) int32 {
	return netSend(a1, pkt([]byte{73}, uint32(a2)), 1, false)
}

func nox_xxx_netReportDrop_4D8B50(a1 int32, object *nox_object_t) int32 {
	p := unsafe.Pointer(object)
	return netSend(a1, pkt([]byte{77}, unitCode((*nox_object_t)(p)), AsObjectP(p).TypeInd), 0, true)
}

func nox_xxx_netSendDMWinner_4D8B90(a1 int32, a2 int8) int32 {
	var code uint16
	if a1 != 0 {
		if AsObjectP(intPtr(a1)).ObjClass&4 == 0 {
			return a1
		}
		code = unitCode((*nox_object_t)(intPtr(a1)))
	}
	return netSend(255, pkt([]byte{88}, code, uint8(a2), gameFrame()), 1, true)
}

// teamOf is the team (at 57) of a1 as 16 bits, or none.
func teamOf(a1 *server.Team, none uint16) uint16 {
	if a1 == nil {
		return none
	}
	return uint16(uint8(a1.IDVal))
}

func nox_xxx_netSendDMTeamWinner_4D8BF0(a1 *server.Team, a2 int8) int32 {
	return netSend(255, pkt([]byte{89}, teamOf(a1, 0), uint8(a2), gameFrame()), 1, true)
}

func nox_xxx_netFlagballWinner_4D8C40(a1 *server.Team) int32 {
	return netSend(255, pkt([]byte{86}, uint16(uint8(a1.IDVal)), uint8(0), gameFrame()), 1, true)
}

func nox_xxx_netFlagWinner_4D8C40_4D8C80(a1 *server.Team, a2 int8) int32 {
	return netSend(255, pkt([]byte{87}, teamOf(a1, 0xFFFF), uint8(a2), gameFrame()), 1, true)
}

func nox_xxx_scavengerHuntReport_4D8CD0(a1 int32) int32 {
	p := intPtr(a1)
	ud := AsObjectP(p).UpdateData
	if uint8(AsObjectP(p).ObjClass)&4 == 0 {
		return a1
	}
	pi := unsafe.Pointer(asPlayerUpdate(ud).Player)
	return netSend(255, pkt([]byte{85}, unitCode((*nox_object_t)(p)), uint16(AsPlayerP(pi).Field2152), uint16(AsPlayerP(pi).Field2156)), 1, false)
}

func nox_xxx_netReportLesson_4D8EF0(a1p *nox_object_t) int32 {
	p := unsafe.Pointer(a1p)
	pi := unitPlayerInfo((*server.Object)(p))
	return netSend(255, pkt([]byte{78}, uint16(AsObjectP(p).NetCode), uint32(pi.Lessons), pi.Field2140), 1, true)
}
