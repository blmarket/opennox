package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the found units of scripts, the names of players (of the list at 1599676), the
// costs of items of shops, and values of tiles, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

func nox_xxx_tileCheckImage_51D540(a1 int32) int32 {
	if a1 < 0 || a1 >= 176 {
		*memmap.PtrUint32(0x973F18, 35912) = 0
		return 0
	}
	*memmap.PtrUint32(0x973F18, 35912) = uint32(a1)
	return 1
}

func nox_xxx_tile_51D5C0(a1 int32) int32 {
	if a1 != 1 && a1 != 0 {
		return 0
	}
	*memmap.PtrUint32(0x973F18, 35916) = uint32(a1)
	return 1
}

type tradeKind43 struct {
	SubClass uint32
	Class    uint32
}

type foundUnitNode43 struct {
	_    [8]byte
	Next uint32
}

func sub_50EEC0(a1 *server.TradeItem) int32 {
	// The cost of the item, and (at 24) the kind of the item (of the table, of flags and masks,
	// at 10308 of 0x581450), or 0.
	item := a1.Item
	fl := uint32(0x1001000)
	kind := uint32(255)
	tbl := unsafe.Slice((*tradeKind43)(memmap.PtrOff(0x581450, 10308)), 1<<16)
	for i := 0; ; i++ {
		if uint32(item.ObjClass)&fl != 0 && (tbl[i].SubClass == 0 || tbl[i].SubClass&uint32(item.ObjSubClass) != 0) {
			break
		}
		fl = tbl[i].Class
		kind--
		if fl == 0 {
			break
		}
	}
	return int32(a1.Cost | kind<<24)
}

func sub_511DC0() int32 {
	// Takes the first of the free found units (of the next at 8).
	p := memmap.PtrUint32(0x5D4594, 2386620)
	res := *p
	if res == 0 {
		return 0
	}
	*p = (*foundUnitNode43)(intPtr(int32(res))).Next
	return int32(res)
}

func nox_xxx_scriptPrepareFoundUnit_511D70(obj *nox_object_t) int32 {
	// Adds the found unit to the list at 2386820, of a free one, or of the last one (at 2386824).
	a1 := uint32(uintptr(unsafe.Pointer(obj)))
	list := (*uint32)(memmap.PtrOff(0x5D4594, 2386820))
	if v := sub_511DC0(); v != 0 {
		*(*uint32)(intPtr(v)) = a1
		return sub_511CB0((*legacyChain)(unsafe.Pointer(list)), v)
	}
	last := int32(memmap.Uint32(0x5D4594, 2386824))
	*(*uint32)(intPtr(last)) = a1
	sub_511CE0((*legacyChain)(unsafe.Pointer(list)), last)
	return sub_511CB0((*legacyChain)(unsafe.Pointer(list)), last)
}

// playerNames are the names of players (of the list at 1599676).
func playerNames() []*nox_playerName_list_item_t {
	var res []*nox_playerName_list_item_t
	l := (*nox_list_item_t)(memmap.PtrOff(0x5D4594, 1599676))
	for it := nox_common_list_getFirstSafe_425890(l); it != nil; it = nox_common_list_getNextSafe_4258A0(it) {
		res = append(res, (*nox_playerName_list_item_t)(unsafe.Pointer(it)))
	}
	return res
}

func sub_509CF0(a1 *int8, a2 int8, a3 int32) int32 {
	// Whether no player of the name a1 is of another class a2 or value a3.
	for _, it := range playerNames() {
		if cStrcmp(&it.name[0], a1) == 0 && !(int(a2) == int(it.playerClass) && uint32(a3) == uint32(it.field_24)) {
			return 0
		}
	}
	return 1
}

func sub_509D80(a1 *server.Player) int32 {
	// Whether a player has the name of the player a1.
	for _, it := range playerNames() {
		if cStrcmp(&it.name[0], (*int8)(unsafe.Pointer(&a1.Field2096Buf[0]))) == 0 {
			return 1
		}
	}
	return 0
}
