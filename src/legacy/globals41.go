package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of orders of creatures, stamina, the items of shops (and gems), and tables and values
// of the server, ported to Go. They keep their C names and signatures, for the C code that calls
// them.

func nox_xxx_orderUnitLocal_500C70(owner, orderType int32) int32 {
	AsPlayerP(unsafe.Pointer(nox_common_playerInfoFromNum_417090(int(owner)))).SummonOrderAll = uint32(orderType)
	return nox_xxx_netCreatureCmd_4D7EE0(owner, int8(orderType))
}

func sub_4F7DB0(a1 int32, a2 int8) {
	// Takes the stamina a2 of the player unit, and reports it.
	p := intPtr(a1)
	if uint8(AsObjectP(p).ObjClass)&4 == 0 {
		return
	}
	asPlayerUpdate(AsObjectP(p).UpdateData).Field22_3 -= uint8(a2)
	nox_xxx_netReportStamina_4D8800(unitPlayer((*server.Object)(p)), a1)
}

func sub_500CA0(a1 int32, a2 *server.Object) int32 {
	if a2 == nil || a2.ObjClass&4 == 0 {
		return 0
	}
	return int32(memmap.Uint32(0x587000, uintptr(217668+4*a1)))
}

func sub_4FA280(a1 int32) int32 {
	// The value (of the table at 215824) of the first of the bits 2 to 26 of a1, or 0.
	for i := 2; i < 27; i++ {
		if uint32(a1)&(1<<i) != 0 {
			return int32(memmap.Uint32(0x587000, uintptr(215824+4*i)))
		}
	}
	return 0
}

func nox_xxx_servSendShopItems_50F280(a1 *server.Object, a2 *server.TradeSession) int32 {
	res := int32(uintptr(unsafe.Pointer(a2)))
	for i := a2.ShopItems; i != nil; i = i.Next {
		res = sub_50F2B0(a1, i)
	}
	return res
}

// typeIn is whether the type (at 4) of the object a1 is one of the ids (at the offs of 0x5D4594).
func typeIn(a1 *server.Object, offs ...uintptr) int32 {
	typ := uint32(a1.TypeInd)
	for _, off := range offs {
		if typ == memmap.Uint32(0x5D4594, off) {
			return 1
		}
	}
	return 0
}

func sub_5105D0(a1 *server.Object) int32 {
	// Whether the item is a gem.
	if memmap.Uint32(0x5D4594, 2386536) == 0 {
		*memmap.PtrUint32(0x5D4594, 2386536) = objectTypeIndByIDC(internCStr("Diamond"))
		*memmap.PtrUint32(0x5D4594, 2386544) = objectTypeIndByIDC(internCStr("Emerald"))
		*memmap.PtrUint32(0x5D4594, 2386540) = objectTypeIndByIDC(internCStr("Ruby"))
	}
	return typeIn(a1, 2386536, 2386540, 2386544)
}

func sub_510540(a1 *server.Object) int32 {
	// Whether the item is not a gem or ankh (for 4096).
	if !nox_common_gameFlags_check_40A5C0(4096) {
		return 1
	}
	if memmap.Uint32(0x5D4594, 2386520) == 0 {
		*memmap.PtrUint32(0x5D4594, 2386520) = objectTypeIndByIDC(internCStr("Diamond"))
		*memmap.PtrUint32(0x5D4594, 2386528) = objectTypeIndByIDC(internCStr("Emerald"))
		*memmap.PtrUint32(0x5D4594, 2386524) = objectTypeIndByIDC(internCStr("Ruby"))
		*memmap.PtrUint32(0x5D4594, 2386532) = objectTypeIndByIDC(internCStr("AnkhTradable"))
	}
	return 1 - typeIn(a1, 2386520, 2386524, 2386528, 2386532)
}

func sub_51A940(a1 int32) int32 {
	*memmap.PtrUint32(0x5D4594, 2388656) = uint32(a1)
	return a1
}
