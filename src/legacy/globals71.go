package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/xfer"
)

// Functions that find the items of shops, find the objects of script ids, set the pending owners,
// and delete the objects of maps (but the ones of players), ported to Go. They keep their C names
// and signatures, for the C code that calls them.

type shopItemRec = xfer.ShopItemRec

func nox_xxx_getSomeShopData_5103A0(a1 *nox_trade_session_t, a2 int32) int32 {
	// The index of the item a2 in the shop (of 28 bytes, at 692 of its player, the first at 8 or
	// the second at 12), or -1.
	pl := intPtr(int32(a1.player1))
	if uint8(AsObjectP(pl).ObjClass)&4 != 0 {
		pl = intPtr(int32(a1.player2))
	}
	shop := AsObjectP(pl).InitData
	n := int(*(*uint8)(shop))
	if n == 0 {
		return -1
	}
	sk := (*server.ShopkeeperInitData)(shop)
	items := unsafe.Slice((*shopItemRec)(unsafe.Pointer(&sk.Field4)), n)
	for i := range items {
		if sub_5103F0(a2, int32(uintptr(unsafe.Pointer(&items[i])))) != 0 {
			return int32(i)
		}
	}
	return -1
}

func sub_5103F0(a1, a2 int32) int32 {
	// Whether the item a1 is of the item a2 of a shop: of its type, modifiers (at 12) and kind
	// (at 8, of a value or name).
	if a1 == 0 || a2 == 0 {
		return 0
	}
	o := AsObjectP(intPtr(a1))
	e := (*shopItemRec)(intPtr(a2))
	if uint32(o.TypeInd) != e.TypeInd {
		return 0
	}
	res := int32(1)
	cls := uint32(o.ObjClass)
	if cls&0x13001000 != 0 {
		mods := (*server.ModifierInitData)(o.InitData)
		if e.Mods != mods.Modifiers {
			res = 0
		}
	}
	if cls&0x100 != 0 {
		if sub := uint32(o.ObjSubClass); sub&1 != 0 || sub&4 != 0 {
			if uint32(*(*uint8)(o.UseData.Ptr)) != e.Param {
				return 0
			}
		} else if cStrcmp((*int8)(o.UseData.Ptr), nox_xxx_getUnitNameByThingType_4E3A80(int(e.Param))) != 0 {
			res = 0
		}
	}
	return res
}

func sub_4ECF10(a1 int32) int32 {
	// The object of the script id a1 (at 44, not of the flag 0x20), of the objects (and their
	// inventories), the new objects and the missiles.
	match := func(p unsafe.Pointer) bool {
		o := AsObjectP(p)
		return uint8(o.ObjFlags)&0x20 == 0 && o.ScriptIDVal == int(a1)
	}
	for o := nox_server_getFirstObject_4DA790(); o != nil; o = nox_server_getNextObject_4DA7A0(o) {
		if match(unsafe.Pointer(o)) {
			return int32(uintptr(unsafe.Pointer(o)))
		}
		for it := unsafe.Pointer(AsObjectP(unsafe.Pointer(o)).InvFirstItem); it != nil; it = unsafe.Pointer(AsObjectP(it).InvNextItem) {
			if match(it) {
				return int32(uintptr(it))
			}
		}
	}
	for o := nox_server_getFirstObjectUninited_4DA870(); o != nil; o = nox_server_getNextObjectUninited_4DA880(o) {
		if match(unsafe.Pointer(o)) {
			return int32(uintptr(unsafe.Pointer(o)))
		}
	}
	for o := nox_xxx_getFirstUpdatable2Object_4DA840(); o != nil; o = nox_xxx_getNextUpdatable2Object_4DA850(o) {
		if match(unsafe.Pointer(o)) {
			return int32(uintptr(unsafe.Pointer(o)))
		}
	}
	return 0
}

func sub_516FC0() {
	// Sets the pending owners (of the list at 2386920, of the script ids of the objects and their
	// owners), and frees them.
	for p := (*nox_pending_own_t)(intPtr(int32(dword_5d4594_2386920))); p != nil; p = p.next {
		obj := sub_4ECF10(p.obj_script_id)
		owner := sub_4ECF10(p.owner_script_id)
		if obj != 0 && owner != 0 {
			nox_xxx_unitSetOwner_4EC290((*nox_object_t)(intPtr(obj)), (*nox_object_t)(intPtr(owner)))
		}
	}
	sub_516F30()
}

func sub_4E5BF0(a1 int32) {
	// Deletes the objects (for a1 of 0), or the ones not of players (nor held by players, nor
	// moonglows of players, nor units), and the missiles (but the pixies of players, for a1 of 1).
	id := typeID(1565596, internCStr("Moonglow"))
	for o := nox_server_getFirstObject_4DA790(); o != nil; {
		next := nox_server_getNextObject_4DA7A0(o)
		obj := AsObjectP(unsafe.Pointer(o))
		if a1 == 0 || uint8(obj.ObjClass)&4 == 0 &&
			(obj.InvHolder == nil || uint8(obj.InvHolder.ObjClass)&4 == 0) &&
			(uint32(obj.TypeInd) != id || obj.ObjOwner == nil || uint8(obj.ObjOwner.ObjClass)&4 == 0) &&
			nox_xxx_isUnit_4E5B50(o) == 0 {
			nox_xxx_delayedDeleteObject_4E5CC0(o)
		}
		o = next
	}
	for o := nox_xxx_getFirstUpdatable2Object_4DA840(); o != nil; {
		next := nox_xxx_getNextUpdatable2Object_4DA850(o)
		if a1 != 1 || sub_4E5B80(o) == 0 {
			nox_xxx_delayedDeleteObject_4E5CC0(o)
		}
		o = next
	}
}
