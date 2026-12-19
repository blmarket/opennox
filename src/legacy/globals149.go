package legacy

import "C"
import "unsafe"

// Functions of the codes of the dynamic units of the packets, and the dialogs of the scripts,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_packetDynamicUnitCode_578B40
func nox_xxx_packetDynamicUnitCode_578B40(a1 C.int) C.int {
	// The code (at 36) of the unit of the extent a1 (of the flag 0x8000, off), or none, else a1.
	if a1&0x8000 == 0 {
		return a1
	}
	p := intPtr(nox_xxx_netGetUnitByExtent_4ED020(a1 &^ 0x8000))
	if p == nil {
		return 0
	}
	return C.int((*[10]uint32)(p)[9])
}

//export nox_xxx_script_forcedialog_548CD0
func nox_xxx_script_forcedialog_548CD0(a1p, a2p *nox_object_t) {
	// Calls the script of the start of the dialog (at 2096 of the data) of the monster a2p (of the
	// flag 0x10 at 20), of the player a1p (of no flags 0x8020), if of a script of its end (at 2100).
	a1, a2 := unsafe.Pointer(a1p), unsafe.Pointer(a2p)
	if a1 == nil || a2 == nil || (*[9]uint8)(a1)[8]&4 == 0 || uint8(AsObjectP(a2).ObjClass)&2 == 0 || (*[5]uint32)(a1)[4]&0x8020 != 0 {
		return
	}
	ud := AsObjectP(a2).UpdateData
	if uint8(AsObjectP(a2).Field5)&0x10 == 0 {
		return
	}
	if v3 := int32(uint32(asMonsterUpdate(ud).DialogStartFunc)); v3 != -1 && int32(uint32(asMonsterUpdate(ud).DialogEndFunc)) != -1 {
		nox_script_callByIndex_507310(int(v3), a1, a2)
	}
}

//export nox_xxx_scriptDialog_548D30
func nox_xxx_scriptDialog_548D30(a1p *nox_object_t, a2 C.char) {
	// Unfreezes the unit a1p, and ends its dialog with its partner (at 284 of its data): of the
	// close (1232) to its player, and the answer a2 (at 2105 of the data of the partner, for the
	// kind 1 at 2104, else none), of the call of the script of its end (at 2100).
	a1 := unsafe.Pointer(a1p)
	ud := AsObjectP(a1).UpdateData
	nox_xxx_unitUnFreeze_4E7A60(a1p, 0)
	v5 := unsafe.Pointer(asPlayerUpdate(ud).DialogWith)
	if v5 == nil {
		return
	}
	pd := AsObjectP(v5).UpdateData
	if int32((*[526]uint32)(pd)[524]) == -1 || int32((*[526]uint32)(pd)[525]) == -1 {
		return
	}
	b := [2]byte{0xD0, 0x04}
	nox_xxx_netSendPacket0_4E5420(C.int(asPlayerUpdate(ud).Player.PlayerInd), unsafe.Pointer(&b[0]), 2, 0, 1)
	(*[72]uint32)(ud)[71] = 0
	if (*[2106]uint8)(pd)[2104] == 1 {
		(*[2106]uint8)(pd)[2105] = uint8(a2)
	} else {
		(*[2106]uint8)(pd)[2105] = 0
	}
	nox_script_callByIndex_507310(int((*[526]uint32)(pd)[525]), a1, v5)
}
