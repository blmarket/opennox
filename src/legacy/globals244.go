package legacy

/*
#include "defs.h"
extern uint32_t dword_5d4594_1096636;
extern void* dword_5d4594_1096640;
extern void* nox_client_spriteUnderCursorXxx_1096644;
extern uint32_t dword_5d4594_1098616;
void nox_xxx_clientOnCursorHover_477050(int arg0, int a2);
int nox_gui_itemAmountDialog_4C0430(wchar2_t* title, int x, int y, int a4, int a5, void* a6, int a7, int a8,
									void* accept, void* cancel);
int sub_479690(int a1, short a2, short a3, int a4);
void sub_479680();
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions of the enumerations of the hovers of the cursor, the adds of the items to the entries
// of the trades, and the dialogs of the amounts of the sells of the items, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

//export nox_xxx_clientEnumHover_476FA0
func nox_xxx_clientEnumHover_476FA0() {
	// Finds the drawables under the cursor (of nox_xxx_clientOnCursorHover_477050 for the
	// drawables in 96 around the mouse in the world), of the hovered one (and its depth at
	// 1096628) and the one under the cursor (and its depth) reset first. The type of the glyphs
	// (at 1096632, for the callback) is found once.
	if memmap.Uint32(0x5D4594, 1096632) == 0 {
		*memmap.PtrUint32(0x5D4594, 1096632) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("Glyph")))
	}
	// (The mouse is of C memory: the callback reads it by the address it passes as an int.)
	mpos, free := alloc.New(C.nox_point{})
	defer free()
	*mpos = nox_client_getMousePos_4309F0()
	sub_473970((*C.int2)(unsafe.Pointer(mpos)), (*C.int2)(unsafe.Pointer(mpos)))
	C.dword_5d4594_1096640 = nil
	C.nox_client_spriteUnderCursorXxx_1096644 = nil
	*memmap.PtrUint32(0x5D4594, 1096628) = 0
	var v2 C.int4
	v2.field_0 = mpos.x - 96
	v2.field_8 = mpos.x + 96
	v2.field_C = mpos.y + 96
	v2.field_4 = mpos.y - 96
	C.dword_5d4594_1096636 = 0
	nox_xxx_forEachSprite_49AB00(&v2, unsafe.Pointer(C.nox_xxx_clientOnCursorHover_477050), int(uintptr(unsafe.Pointer(mpos))))
}

//export sub_479300
func sub_479300(a1, a2, a3 C.int, a4 C.short, a5 C.int) *C.uint32_t {
	// Adds the item a2 (of the value a3, at 136) to the entry of the trade of the type a1 (or to a
	// free one): of a new drawable of the type for an entry of none (of the flag 0x40000000 at
	// 120, the position a4 at 292 and 294, and for the classes 0x13001000 the descs of the
	// modifiers of the 4 bytes at a5 at 432, of none for 0xFF), of no items. Its result is the
	// count of the items of the entry (read again past the add: of the item for a count of -1),
	// as a pointer, or none.
	v6 := unsafe.Pointer(sub_4793C0(a1))
	if v6 == nil {
		return nil
	}
	entry := (*shopGridSlot281)(v6)
	if entry.Drawable == nil {
		dr := AsDrawableP(unsafe.Pointer(nox_new_drawable_for_thing(int(a1))))
		entry.Drawable = dr
		if dr == nil {
			return nil
		}
		dr.ObjFlags |= object.Flags(0x40000000)
		dr.Field_73_1 = uint16(a4)
		dr.Field_73_2 = uint16(a4)
		if uint32(dr.ObjClass)&0x13001000 != 0 {
			mods := unsafe.Slice((*uint32)(unsafe.Pointer(&dr.Union)), 4)
			for i, id := range unsafe.Slice((*byte)(intPtr(a5)), 4) {
				if id == 0xff {
					mods[i] = 0
				} else {
					mods[i] = uint32(uintptr(nox_xxx_modifGetDescById_413330(int32(id))))
				}
			}
		}
		entry.Count = 0
	}
	// The 32-bit byte offset wraps before the write. Negative counts can
	// overwrite the previous fields, so read the count again afterwards.
	slot := int32(entry.Count*4) / 4
	if slot >= 0 && slot < int32(len(entry.Items)) {
		entry.Items[slot] = uint32(a2)
	} else {
		unsafe.Slice((*uint32)(v6), 35)[slot+2] = uint32(a2)
	}
	res := entry.Count + 1
	entry.Cost = uint32(a3)
	entry.Count = res
	return (*C.uint32_t)(unsafe.Pointer(uintptr(res))) //pointeraudit:ignore The C return type carries the new item count.
}

//export sub_4795E0
func sub_4795E0(a1, a2 C.int) C.int {
	// Opens the dialog of the amount of the sell of the item a1 (of the price a2) at the mouse,
	// unless the sell is open (of its flag at 1098616): of the type of the item (at 108), its
	// count, and its things (at 432) for the classes 0x13001000. Its result is that of the dialog,
	// or the flag, or 0 for no item.
	var v2 unsafe.Pointer
	mpos := nox_client_getMousePos_4309F0()
	res := C.int(C.dword_5d4594_1098616)
	if C.dword_5d4594_1098616 == 1 {
		return res
	}
	res = sub_4676D0(a1)
	if res == 0 {
		return res
	}
	v5 := intPtr(res)
	if uint32(AsDrawableP(v5).ObjClass)&0x13001000 != 0 {
		v2 = unsafe.Pointer(&asDrawable((*nox_drawable)(v5)).Union)
	}
	sub_4C05F0(1, a2)
	v10 := sub_467700(a1)
	v9 := C.int(AsDrawableP(v5).TypeIDVal)
	str := nox_strman_loadString_40F1D0(internCStr("SellLabel"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\GUIShop.c"), 1504)
	res = C.nox_gui_itemAmountDialog_4C0430(str, mpos.x, mpos.y, a1, v9, v2, v10, 0, unsafe.Pointer(C.sub_479690), unsafe.Pointer(C.sub_479680))
	C.dword_5d4594_1098616 = 1
	return res
}
