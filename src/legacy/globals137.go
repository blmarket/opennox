package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_1309748;
extern uint32_t dword_5d4594_2660652;
extern uint32_t dword_5d4594_1319268;
extern void* nox_gui_itemAmount_dialog_1319228;
extern void* nox_gui_itemAmount_item_1319256;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the shows and hides of the windows of the menus and the amounts of items, the codes
// of the lists of the keys, and the removes of the items of the trades and the sprites, ported to
// Go. They keep their C names and signatures, for the C code that calls them.

//export sub_4AB4D0
func sub_4AB4D0(a1 C.int) C.int {
	// Shows the window of the menu (at 1309748) as modal and focused for a1, or hides it.
	w := winAt(C.dword_5d4594_1309748)
	if a1 != 0 {
		nox_video_stopAllFades_44E040()
		nox_window_set_hidden(w, 0)
		nox_xxx_wndShowModalMB_46A8C0(w)
		sub_46C690(w)
		nox_xxx_windowFocus_46B500(w)
		return nox_xxx_wnd_46ABB0(w, 1)
	}
	nox_window_set_hidden(w, 1)
	nox_xxx_wnd_46C6E0(w)
	nox_xxx_windowFocus_46B500(nil)
	return nox_xxx_wnd_46ABB0(w, 0)
}

//export sub_41DA70
func sub_41DA70(a1 C.int, a2 C.short) C.int {
	// Adds the code a2 to the list a1 of the keys (of 16 bytes, at 58132, of 23 codes at most), or
	// resets the flag at 2660652 for the result of sub_41E300(11).
	off := uintptr(58132 + 16*a1)
	if v3 := memmap.Uint32(0x587000, off); v3 != 0 {
		if v4 := int32(memmap.Uint32(0x587000, off+4)); v4 < 23 {
			unsafe.Slice((*uint16)(intPtr(C.int(v3))), 23)[v4] = uint16(a2)
			*memmap.PtrUint32(0x587000, off+4)++
			return 16 * a1
		}
	}
	res := C.int(sub_41E300(11))
	if res != 0 {
		C.dword_5d4594_2660652 = 0
	}
	return res
}

type tradeSlot137 struct {
	Sprite   uint32
	Count    uint32
	_        [128]byte
	Field136 uint32
}

var (
	_ = [1]struct{}{}[4-unsafe.Offsetof(tradeSlot137{}.Count)]
	_ = [1]struct{}{}[136-unsafe.Offsetof(tradeSlot137{}.Field136)]
)

//export sub_479480
func sub_479480(a1 C.int) *C.char {
	// Removes the item a1 of its entry of the trade, and the entry (of its sprite) for its count (at
	// 4) of 0. Its result is of the count, the delete, or none.
	v2 := sub_4780A0(a1)
	if v2 == nil {
		return nil
	}
	p := unsafe.Pointer(v2)
	slot := (*tradeSlot137)(p)
	sub_4794D0(C.int(uintptr(p)), a1)
	slot.Count--
	if slot.Count != 0 {
		return (*C.char)(intPtr(C.int(slot.Count)))
	}
	res := nox_xxx_spriteDelete_45A4B0((*nox_drawable)(intPtr(C.int(slot.Sprite))))
	slot.Sprite = 0
	slot.Field136 = 0
	return (*C.char)(intPtr(C.int(res)))
}

//export sub_499450
func sub_499450() C.int {
	// Deletes the sprites (of 9, at 1217468), and resets their count (at 1217504). Its result is of
	// the last.
	var res C.int
	for off := uintptr(1217468); off < 1217504; off += 4 {
		v := memmap.Uint32(0x5D4594, off)
		res = C.int(v)
		if v != 0 {
			res = C.int(nox_xxx_spriteDelete_45A4B0((*nox_drawable)(intPtr(C.int(v)))))
		}
		*memmap.PtrUint32(0x5D4594, off) = 0
	}
	*memmap.PtrUint32(0x5D4594, 1217504) = 0
	return res
}

//export sub_4BFD40
func sub_4BFD40() {
	// Hides the dialog of the amounts of items (of its item, deleted) for its flag (at 1319268), or
	// shows it as modal.
	d := (*nox_window)(C.nox_gui_itemAmount_dialog_1319228)
	if C.dword_5d4594_1319268 == 1 {
		nox_window_set_hidden(d, 1)
		nox_xxx_wnd_46ABB0(d, 0)
		nox_xxx_wnd_46C6E0(d)
		if C.nox_gui_itemAmount_item_1319256 != nil {
			nox_xxx_spriteDelete_45A4B0((*nox_drawable)(C.nox_gui_itemAmount_item_1319256))
		}
		C.nox_gui_itemAmount_item_1319256 = nil
		C.dword_5d4594_1319268 = 0
		return
	}
	nox_xxx_wnd_46ABB0(d, 1)
	sub_46C690(d)
	nox_xxx_wndShowModalMB_46A8C0(d)
	C.dword_5d4594_1319268 = 1
}
