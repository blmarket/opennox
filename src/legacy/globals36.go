package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Functions that report items (equipped, dropped, picked up), creatures, and mana and health of
// units to players, as important messages, ported to Go. They keep their C names and signatures,
// for the C code that calls them.

// itemMods are the bytes (at 4) of the 4 modifiers of the item (at 692), of 0xFF for none, and
// whether it has any.
func itemMods(item *server.Object) ([]byte, bool) {
	mods := (*server.ModifierInitData)(item.InitData)
	b := []byte{0xFF, 0xFF, 0xFF, 0xFF}
	has := false
	for i, m := range mods.Modifiers {
		if m != nil {
			b[i] = uint8(m.Index())
			has = true
		}
	}
	return b, has
}

// holderCode is the code of the holder of the item (at 492), of the bit 0x8000 for a player.
func holderCode(item *server.Object) uint16 {
	h := item.InvHolder
	code := uint16(h.NetCode)
	if uint8(h.ObjClass)&4 != 0 {
		code |= 0x8000
	}
	return code
}

func sub_4D82F0(a1 int32, a2 *uint32) *uint32 {
	// Reports the item (a weapon or armor) of its holder, with its modifiers (if any).
	p := unsafe.Pointer(a2)
	var op, opMods byte
	var eq uint32
	switch fl := uint32(AsObjectP(p).ObjClass); {
	case fl&0x11001000 != 0:
		op, opMods = 80, 81
		eq = uint32(nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(p)))
	case fl&0x2000000 != 0:
		op, opMods = 79, 82
		eq = uint32(nox_xxx_unitArmorInventoryEquipFlags_415C70((*nox_object_t)(p)))
	default:
		return a2
	}
	mods, has := itemMods((*server.Object)(p))
	b := pkt([]byte{op}, holderCode((*server.Object)(p)), eq)
	if has {
		b[0] = opMods
		b = append(b, mods...)
	}
	return (*uint32)(intPtr(netSend(a1, b, 0, true)))
}

func nox_xxx_netReportEquip_4D8540(a1 int32, a2 *uint32, a3 int32) *uint32 {
	netSend(a1, pkt([]byte{96}, unitCode((*nox_object_t)(unsafe.Pointer(a2)))), 0, true)
	if a3 == 0 {
		return nil
	}
	return sub_4D82F0(255, a2)
}

func nox_xxx_netReportDequip_4D84C0(a1 int32, object *nox_object_t) int32 {
	p := unsafe.Pointer(object)
	var op byte
	var eq uint32
	switch fl := uint32(AsObjectP(p).ObjClass); {
	case fl&0x11001000 != 0:
		op = 84
		eq = uint32(nox_xxx_weaponInventoryEquipFlags_415820(object))
	case fl&0x2000000 != 0:
		op = 83
		eq = uint32(nox_xxx_unitArmorInventoryEquipFlags_415C70(object))
	default:
		return int32(uintptr(p))
	}
	return netSend(a1, pkt([]byte{op}, uint16(AsObjectP(unsafe.Pointer(AsObjectP(p).InvHolder)).NetCode), eq), 0, true)
}

func nox_xxx_netReportAcquireCreature_4D91A0(a1 int32, a2p *nox_object_t) int32 {
	p := unsafe.Pointer(a2p)
	b := pkt([]byte{108}, unitCode((*nox_object_t)(p)), AsObjectP(p).TypeInd)
	if nox_common_gameFlags_check_40A5C0(0x8000000) {
		b[4] |= 0x80
	}
	netSend(a1, b, 1, true)
	return nox_xxx_netReportTotalHealth_4D85C0(a1, (*uint32)(p))
}

func nox_xxx_netMonitorCreature_4D9250(a1, a2 int32) int32 {
	p := intPtr(a2)
	netSend(a1, pkt([]byte{0xDB}, unitCode((*nox_object_t)(p)), AsObjectP(p).TypeInd), 1, true)
	return nox_xxx_netReportTotalHealth_4D85C0(a1, (*uint32)(p))
}

// manaMsg replaces the important messages of the op of the mana of the unit a2 (of the values at
// the current and optional maximum mana fields), for a unit of a player that reports it (at 2251).
func manaMsg(a1, a2 int32, op byte, total bool) int32 {
	p := intPtr(a2)
	ud := AsObjectP(p).UpdateData
	if uint8(AsObjectP(p).ObjClass)&4 == 0 || ud != nil && uint8(asPlayerUpdate(ud).Player.PlayerClass()) == 0 {
		return a2
	}
	b := pkt([]byte{op}, unitCode((*nox_object_t)(p)))
	b = pkt(b, asPlayerUpdate(ud).ManaCur)
	if total {
		b = pkt(b, asPlayerUpdate(ud).ManaMax)
	}
	return sub_4E5450(a1, (*int8)(unsafe.Pointer(&b[0])), int32(len(b)), 0, 1)
}

func nox_xxx_netReportMana_4D8930(a1, a2 int32) int32 {
	return manaMsg(a1, a2, 69, false)
}

func nox_xxx_netReportTotalMana_4D88C0(a1, a2 int32) int32 {
	return manaMsg(a1, a2, 0xDE, true)
}

func nox_xxx_netReportPickup_4D8A60(a1 int32, item *nox_object_t) int32 {
	p := unsafe.Pointer(item)
	if uint32(AsObjectP(p).ObjClass)&0x13001000 != 0 {
		return nox_xxx_netReportModifiablePickup_4D8AD0(a1, item)
	}
	netSend(a1, pkt([]byte{75}, unitCode((*nox_object_t)(p)), AsObjectP(p).TypeInd), 0, true)
	return nox_xxx_itemReportHealth_4D87A0(a1, item)
}

func nox_xxx_netReportModifiablePickup_4D8AD0(a1 int32, item *nox_object_t) int32 {
	p := unsafe.Pointer(item)
	mods, _ := itemMods((*server.Object)(p))
	netSend(a1, append(pkt([]byte{76}, unitCode((*nox_object_t)(p)), AsObjectP(p).TypeInd), mods...), 0, true)
	return nox_xxx_itemReportHealth_4D87A0(a1, item)
}

func nox_xxx_netSendPlrHealthToTeam_4D86E0(a1 int32) *int8 {
	// Reports the health of the unit of the player a1 to it (and to its team, for 4096).
	pi := nox_common_playerInfoFromNum_417090(int(a1))
	if pi == nil {
		return nil
	}
	u := unsafe.Pointer(AsPlayerP(unsafe.Pointer(pi)).PlayerUnit)
	if u == nil {
		return nil
	}
	if AsObjectP(u).HealthData == nil {
		return (*int8)(u)
	}
	netSend(a1, pkt([]byte{67}, *(*uint16)(unsafe.Pointer(AsObjectP(u).HealthData))), 1, true)
	if !nox_common_gameFlags_check_40A5C0(4096) {
		return nil
	}
	return (*int8)(intPtr(nox_xxx_netSendTeam_4D8670(a1|0x80, (*uint32)(u))))
}

func sub_4DDE10(a1 int32, a2p *nox_playerInfo) {
	// Reports the items of the unit of the player (of the flag 0x100, or flags) to the player a1.
	u := unsafe.Pointer(AsPlayerP(unsafe.Pointer(a2p)).PlayerUnit)
	if u == nil {
		return
	}
	if dword_5d4594_1563276 == 0 {
		dword_5d4594_1563276 = uint32(nox_xxx_getNameId_4E3AA0(internCStr("Flag")))
	}
	for i := unsafe.Pointer(AsObjectP(u).InvFirstItem); i != nil; i = unsafe.Pointer(AsObjectP(i).InvNextItem) {
		if uint32(AsObjectP(i).ObjFlags)&0x100 != 0 || uint32(AsObjectP(i).TypeInd) == uint32(dword_5d4594_1563276) {
			sub_4D82F0(a1, (*uint32)(i))
		}
	}
}
