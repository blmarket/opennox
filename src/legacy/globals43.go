package legacy

/*
#include <string.h>
#include "GAME4_1.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the found units of scripts, the names of players (of the list at 1599676), the
// costs of items of shops, and values of tiles, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export nox_xxx_tileCheckImage_51D540
func nox_xxx_tileCheckImage_51D540(a1 C.int) C.int {
	if a1 < 0 || a1 >= 176 {
		*memmap.PtrUint32(0x973F18, 35912) = 0
		return 0
	}
	*memmap.PtrUint32(0x973F18, 35912) = uint32(a1)
	return 1
}

//export nox_xxx_tile_51D5C0
func nox_xxx_tile_51D5C0(a1 C.int) C.int {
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

//export sub_50EEC0
func sub_50EEC0(a1 *C.nox_trade_item_t) C.int {
	// The cost of the item, and (at 24) the kind of the item (of the table, of flags and masks,
	// at 10308 of 0x581450), or 0.
	item := unsafe.Pointer(a1.item)
	fl := uint32(0x1001000)
	kind := uint32(255)
	tbl := unsafe.Slice((*tradeKind43)(memmap.PtrOff(0x581450, 10308)), 1<<16)
	for i := 0; ; i++ {
		if uint32(AsObjectP(item).ObjClass)&fl != 0 && (tbl[i].SubClass == 0 || tbl[i].SubClass&uint32(AsObjectP(item).ObjSubClass) != 0) {
			break
		}
		fl = tbl[i].Class
		kind--
		if fl == 0 {
			break
		}
	}
	return C.int(uint32(a1.cost) | kind<<24)
}

//export sub_511DC0
func sub_511DC0() C.int {
	// Takes the first of the free found units (of the next at 8).
	p := memmap.PtrUint32(0x5D4594, 2386620)
	res := *p
	if res == 0 {
		return 0
	}
	*p = (*foundUnitNode43)(intPtr(C.int(res))).Next
	return C.int(res)
}

//export nox_xxx_scriptPrepareFoundUnit_511D70
func nox_xxx_scriptPrepareFoundUnit_511D70(obj *nox_object_t) C.int {
	// Adds the found unit to the list at 2386820, of a free one, or of the last one (at 2386824).
	a1 := uint32(uintptr(unsafe.Pointer(obj)))
	list := (*C.uint32_t)(memmap.PtrOff(0x5D4594, 2386820))
	if v := sub_511DC0(); v != 0 {
		*(*uint32)(intPtr(v)) = a1
		return C.sub_511CB0(list, v)
	}
	last := C.int(memmap.Uint32(0x5D4594, 2386824))
	*(*uint32)(intPtr(last)) = a1
	C.sub_511CE0(list, last)
	return C.sub_511CB0(list, last)
}

// playerNames are the names of players (of the list at 1599676).
func playerNames() []*C.nox_playerName_list_item_t {
	var res []*C.nox_playerName_list_item_t
	l := (*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1599676))
	for it := nox_common_list_getFirstSafe_425890(l); it != nil; it = nox_common_list_getNextSafe_4258A0(it) {
		res = append(res, (*C.nox_playerName_list_item_t)(unsafe.Pointer(it)))
	}
	return res
}

//export sub_509CF0
func sub_509CF0(a1 *C.char, a2 C.char, a3 C.int) C.int {
	// Whether no player of the name a1 is of another class a2 or value a3.
	for _, it := range playerNames() {
		if C.strcmp(&it.name[0], a1) == 0 && !(int(a2) == int(it.playerClass) && uint32(a3) == uint32(it.field_24)) {
			return 0
		}
	}
	return 1
}

//export sub_509D80
func sub_509D80(a1 C.int) C.int {
	// Whether a player has the name of the player a1.
	for _, it := range playerNames() {
		if C.strcmp(&it.name[0], (*C.char)(unsafe.Pointer(&(*server.Player)(intPtr(a1)).Field2096Buf[0]))) == 0 {
			return 1
		}
	}
	return 0
}
