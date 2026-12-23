package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the slots of the bottles, the clicks of the windows, and the sizes of the windows,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

type bottleSlotWin158 struct {
	_    [32]byte
	Slot uint32 // 8, 32
}

var _ = [1]struct{}{}[32-unsafe.Offsetof(bottleSlotWin158{}.Slot)]

//export nox_xxx_guiBottleSlotProc_471B90
func nox_xxx_guiBottleSlotProc_471B90(a1, a2 C.int) C.int {
	// The function of the window of the slot of a bottle (of its id at 32): of the use (5) of the
	// bottle of the slot (of 536 bytes at 1090308), if any.
	switch a2 {
	case 5:
		if v := memmap.Uint32(0x5D4594, 1090308+536*uintptr((*bottleSlotWin158)(intPtr(a1)).Slot)); v != 0 {
			nox_xxx_cliUseCurePoison_4674E0(C.int(v))
		}
		return 1
	case 8, 12, 16:
		return 0
	}
	return 1
}

//export sub_4AB340
func sub_4AB340(a1, a2, a3, a4 C.int) C.int {
	// The function of a window: of the press (57) of the event 21, of the click (5) at the mouse.
	if a2 != 21 {
		return 0
	}
	if a3 == 1 {
		return 1
	}
	if a3 == 57 {
		mpos := nox_client_getMousePos_4309F0()
		nox_window_call_field_93((*nox_window)(intPtr(a1)), 5, int(mpos.x|mpos.y<<16), 0)
	}
	return 0
}

//export sub_46AB20
func sub_46AB20(a1 *C.uint, a2, a3 C.int) C.int {
	// Sets the size of the window a1 (at 8 and 12, and its end at 24 and 28, of its position at 16
	// and 20), of its event (16388).
	if a1 == nil {
		return -2
	}
	w := (*nox_window)(unsafe.Pointer(a1))
	w.end_x = a2 + w.off_x
	v4 := a3 + w.off_y
	w.width = a2
	w.height = a3
	w.end_y = v4
	callField94(w, 16388, int(a2), int(a3))
	return 0
}
