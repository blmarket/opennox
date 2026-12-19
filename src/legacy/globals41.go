package legacy

/*
#include "defs.h"
static char* nox_go_str_diamond_510540() { return "Diamond"; }
static char* nox_go_str_emerald_510540() { return "Emerald"; }
static char* nox_go_str_ruby_510540() { return "Ruby"; }
static char* nox_go_str_ankh_510540() { return "AnkhTradable"; }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of orders of creatures, stamina, the items of shops (and gems), and tables and values
// of the server, ported to Go. They keep their C names and signatures, for the C code that calls
// them.

//export nox_xxx_orderUnitLocal_500C70
func nox_xxx_orderUnitLocal_500C70(owner, orderType C.int) C.int {
	(*[913]uint32)(unsafe.Pointer(nox_common_playerInfoFromNum_417090(int(owner))))[912] = uint32(orderType)
	return nox_xxx_netCreatureCmd_4D7EE0(owner, C.char(orderType))
}

//export sub_4F7DB0
func sub_4F7DB0(a1 C.int, a2 C.char) {
	// Takes the stamina a2 of the player unit, and reports it.
	p := intPtr(a1)
	if uint8(AsObjectP(p).ObjClass)&4 == 0 {
		return
	}
	ud := AsObjectP(p).UpdateData
	(*[92]uint8)(ud)[91] = (*[92]uint8)(ud)[91] - uint8(a2)
	nox_xxx_netReportStamina_4D8800(unitPlayer(p), a1)
}

//export sub_500CA0
func sub_500CA0(a1, a2 C.int) C.int {
	if a2 == 0 || (*[9]uint8)(intPtr(a2))[8]&4 == 0 {
		return 0
	}
	return C.int(memmap.Uint32(0x587000, uintptr(217668+4*a1)))
}

//export sub_4FA280
func sub_4FA280(a1 C.int) C.int {
	// The value (of the table at 215824) of the first of the bits 2 to 26 of a1, or 0.
	for i := 2; i < 27; i++ {
		if uint32(a1)&(1<<i) != 0 {
			return C.int(memmap.Uint32(0x587000, uintptr(215824+4*i)))
		}
	}
	return 0
}

//export nox_xxx_servSendShopItems_50F280
func nox_xxx_servSendShopItems_50F280(a1 C.int, a2 *C.nox_trade_session_t) C.int {
	res := C.int(uintptr(unsafe.Pointer(a2)))
	for i := a2.shop_items; i != nil; i = i.next {
		res = sub_50F2B0(a1, i)
	}
	return res
}

// typeIn is whether the type (at 4) of the object a1 is one of the ids (at the offs of 0x5D4594).
func typeIn(a1 C.int, offs ...uintptr) C.int {
	typ := uint32((*[3]uint16)(intPtr(a1))[2])
	for _, off := range offs {
		if typ == memmap.Uint32(0x5D4594, off) {
			return 1
		}
	}
	return 0
}

//export sub_5105D0
func sub_5105D0(a1 C.int) C.int {
	// Whether the item is a gem.
	if memmap.Uint32(0x5D4594, 2386536) == 0 {
		*memmap.PtrUint32(0x5D4594, 2386536) = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_diamond_510540()))
		*memmap.PtrUint32(0x5D4594, 2386544) = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_emerald_510540()))
		*memmap.PtrUint32(0x5D4594, 2386540) = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_ruby_510540()))
	}
	return typeIn(a1, 2386536, 2386540, 2386544)
}

//export sub_510540
func sub_510540(a1 C.int) C.int {
	// Whether the item is not a gem or ankh (for 4096).
	if !nox_common_gameFlags_check_40A5C0(4096) {
		return 1
	}
	if memmap.Uint32(0x5D4594, 2386520) == 0 {
		*memmap.PtrUint32(0x5D4594, 2386520) = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_diamond_510540()))
		*memmap.PtrUint32(0x5D4594, 2386528) = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_emerald_510540()))
		*memmap.PtrUint32(0x5D4594, 2386524) = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_ruby_510540()))
		*memmap.PtrUint32(0x5D4594, 2386532) = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_ankh_510540()))
	}
	return 1 - typeIn(a1, 2386520, 2386524, 2386528, 2386532)
}

//export sub_51A940
func sub_51A940(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 2388656) = uint32(a1)
	return a1
}

//export sub_51D100
func sub_51D100(a1 C.int) C.int {
	if a1 != 1 && a1 != 0 {
		return 0
	}
	*memmap.PtrUint32(0x973F18, 35976) = uint32(a1)
	return 1
}

//export sub_51D0F0
func sub_51D0F0(a1 C.char) C.int {
	*memmap.PtrUint8(0x973F18, 35972) = uint8(a1)
	return 1
}
