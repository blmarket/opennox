package legacy

/*
#include "defs.h"
int sub_466E20(uint32_t* a1);
extern uint32_t nox_wnd_briefing_831232;
extern uint32_t dword_5d4594_831260;
extern uint32_t dword_5d4594_832484;
extern uint32_t dword_5d4594_832492;
extern uint32_t dword_5d4594_832496;
extern uint32_t dword_5d4594_832500;
extern uint32_t dword_5d4594_832504;
extern uint32_t dword_5d4594_832508;
extern uint32_t dword_5d4594_832512;
extern uint32_t dword_5d4594_832516;
extern uint32_t dword_5d4594_832520;
extern uint32_t dword_5d4594_832524;
extern uint32_t dword_5d4594_832528;
extern uint32_t dword_5d4594_832532;
extern uint32_t dword_5d4594_832536;
extern uint32_t dword_5d4594_1049976;
extern uint32_t dword_5d4594_1049992;
extern uint32_t dword_5d4594_1049996;
extern uint32_t dword_5d4594_1062480;
extern uint32_t dword_5d4594_1062492;
extern uint32_t dword_5d4594_1062496;
extern uint32_t dword_5d4594_1062528;
extern uint32_t dword_5d4594_1062524;
extern uint32_t dword_5d4594_1096276;
extern uint32_t dword_5d4594_1096272;
extern uint32_t dword_5d4594_1096284;
extern uint32_t dword_5d4594_1096280;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export sub_4624D0
func sub_4624D0(a1 C.int) C.int {
	// Removal of the item a1 from the inventory of the client (and deletion of its sprite; and if
	// it is the equipped weapon or its ammo, unequipping of the weapon or switching to the
	// secondary weapon).
	v2 := sub_461F90(a1)
	if v2 == 0 {
		return 0
	}
	p := intPtr(v2)
	v3 := unsafe.Pointer(sub_461EF0(a1))
	if v3 == nil {
		return C.int(nox_xxx_spriteDelete_45A4B0((*nox_drawable)(p)))
	}
	cell := *(**C.nox_inventory_cell_t)(v3)
	cell.field_132 = 0
	if C.dword_5d4594_1062492 != C.uint32_t(v2) {
		if nox_xxx_ammoCheck_415880(int(AsDrawableP(p).TypeIDVal))&0xC != 0 && C.dword_5d4594_1062480 != 0 {
			alt := (*C.nox_inventory_cell_t)(intPtr(C.int(C.dword_5d4594_1062480)))
			if nox_xxx_ammoCheck_415880(int(AsDrawableP(unsafe.Pointer(alt.field_0)).TypeIDVal)) == 2 {
				alt.field_136 = 0
				nox_xxx_clientSetAltWeapon_461550(0)
			}
		}
		return C.int(nox_xxx_spriteDelete_45A4B0((*nox_drawable)(p)))
	}
	C.dword_5d4594_1062492 = 0
	if C.dword_5d4594_1062480 != 0 {
		alt := (*C.nox_inventory_cell_t)(intPtr(C.int(C.dword_5d4594_1062480)))
		C.dword_5d4594_1062496 = C.uint32_t(AsDrawableP(p).NetCode32)
		w := unsafe.Pointer(alt.field_0)
		AsDrawableP(w).NetCode32 = uint32(alt.field_4)
		nox_xxx_clientEquip_4623B0(C.int(uintptr(w)))
	} else {
		nox_xxx_clientSetAltWeapon_461550(C.int(uintptr(unsafe.Pointer(cell))))
		cell.field_136 = 1
	}
	return C.int(nox_xxx_spriteDelete_45A4B0((*nox_drawable)(p)))
}

//export sub_4505E0
func sub_4505E0() C.int {
	// Destruction of the window of the briefing and deletion of its sprites.
	if p, _ := ctestvar_dword_5d4594_831236(); *(*uint32)(p) != 0 {
		nox_xxx_windowDestroyMB_46C4E0((*nox_window)(intPtr(C.int(*(*uint32)(p)))))
		*(*uint32)(p) = 0
		C.nox_wnd_briefing_831232 = 0
	}
	C.dword_5d4594_831260 = 0
	C.dword_5d4594_832484 = 0
	for _, g := range []*C.uint32_t{
		&C.dword_5d4594_832504, &C.dword_5d4594_832492, &C.dword_5d4594_832500,
		&C.dword_5d4594_832496, &C.dword_5d4594_832508, &C.dword_5d4594_832512,
		&C.dword_5d4594_832516, &C.dword_5d4594_832520, &C.dword_5d4594_832524,
		&C.dword_5d4594_832528, &C.dword_5d4594_832532,
	} {
		if *g != 0 {
			nox_xxx_spriteDelete_45A4B0((*nox_drawable)(intPtr(C.int(*g))))
		}
		*g = 0
	}
	res := C.int(C.dword_5d4594_832536)
	if res != 0 {
		res = C.int(nox_xxx_spriteDelete_45A4B0((*nox_drawable)(intPtr(res))))
	}
	C.dword_5d4594_832536 = 0
	return res
}

//export sub_466C40
func sub_466C40(a1 C.int) C.int {
	// Creation of the 3 buttons of the inventory (journal, stats and close) in the window a1.
	type btn struct {
		dst        *uint32
		img, lit   uint32
		x, y, w, h C.int
		id         int
	}
	// Pointer-free overlay of C.nox_window_data (332 bytes) so synthetic test handles and
	// scribbled stack buffers never expose non-pointer integers to Go's 32-bit GC.
	type windowDataRaw256 struct {
		_        [8]byte
		Style    uint32
		_        [4]byte
		Win      uint32
		_        [4]byte
		BgImage  uint32
		_        [28]byte
		SelImage uint32
		ImgPX    int32
		ImgPY    int32
		_        [264]byte
	}
	var _ = [1]struct{}{}[unsafe.Sizeof(C.nox_window_data{})-unsafe.Sizeof(windowDataRaw256{})]
	var buf windowDataRaw256
	for _, b := range []btn{
		{(*uint32)(&C.dword_5d4594_1062528), 0, uint32(C.dword_5d4594_1049976), 243, 170, 34, 34, 9105},
		{(*uint32)(&C.dword_5d4594_1062524), uint32(C.dword_5d4594_1049992), uint32(C.dword_5d4594_1049996), 5, 186, 34, 34, 9107},
		{memmap.PtrUint32(0x5D4594, 1062532), 0, memmap.Uint32(0x5D4594, 1049972), 547, 2, 16, 16, 9111},
	} {
		buf = windowDataRaw256{
			Style:    1,
			Win:      uint32(a1),
			BgImage:  b.img,
			SelImage: b.lit,
			ImgPX:    int32(-b.x),
			ImgPY:    int32(-b.y),
		}
		w := nox_gui_newButtonOrCheckbox_4A91A0((*nox_window)(intPtr(a1)), 1161, b.x, b.y, b.w, b.h, (*C.nox_window_data)(unsafe.Pointer(&buf)))
		*b.dst = uint32(uintptr(unsafe.Pointer(w)))
		if w == nil {
			return 0
		}
		nox_xxx_wndSetID_46B080(w, b.id)
		nox_gui_winSetFunc96_46B070(w, unsafe.Pointer(C.sub_466E20))
	}
	return 1
}

//export sub_472310
func sub_472310() *C.uchar {
	// Update of the counts and of the drawable of the ammo of the meters of the client.
	*memmap.PtrUint16(0x5D4594, 1091384) = uint16(sub_467850(C.int(C.dword_5d4594_1096276)))
	*memmap.PtrUint16(0x5D4594, 1090848) = uint16(sub_467850(C.int(C.dword_5d4594_1096272)))
	*memmap.PtrUint16(0x5D4594, 1091384) = uint16(sub_467850(C.int(C.dword_5d4594_1096276)))
	dr := memmap.PtrOff(0x5D4594, 1090316)
	t0 := memmap.Uint32(0x5D4594, 1096268)
	if c := uint16(sub_467850(C.int(t0))); c != 0 {
		*memmap.PtrUint16(0x5D4594, 1090312) = c
		if th := nox_get_thing(int(int32(t0))); th != nil {
			nox_drawable_link_thing((*nox_drawable)(dr), int(th.field_1c))
			*memmap.PtrUint32(0x5D4594, 1090296) = uint32(uintptr(dr))
			*memmap.PtrUint32(0x5D4594, 1090308) = t0
			res := *memmap.PtrUint32(0x5D4594, 1090436) | 0x40000000
			*memmap.PtrUint32(0x5D4594, 1090436) = res
			return (*C.uchar)(intPtr(C.int(res)))
		}
		*memmap.PtrUint32(0x5D4594, 1090296) = 0
		*memmap.PtrUint32(0x5D4594, 1090308) = t0
		return nil
	}
	t1 := uint32(C.dword_5d4594_1096284)
	if c := uint16(sub_467850(C.int(t1))); c != 0 {
		*memmap.PtrUint16(0x5D4594, 1090312) = c
		if th := nox_get_thing(int(int32(t1))); th != nil {
			nox_drawable_link_thing((*nox_drawable)(dr), int(th.field_1c))
			*memmap.PtrUint32(0x5D4594, 1090296) = uint32(uintptr(dr))
			*memmap.PtrUint32(0x5D4594, 1090436) |= 0x40000000
		} else {
			*memmap.PtrUint32(0x5D4594, 1090296) = 0
		}
		*memmap.PtrUint32(0x5D4594, 1090308) = t1
		return (*C.uchar)(intPtr(C.int(t1)))
	}
	t2 := uint32(C.dword_5d4594_1096280)
	c := uint16(sub_467850(C.int(t2)))
	*memmap.PtrUint16(0x5D4594, 1090312) = c
	if c != 0 {
		if th := nox_get_thing(int(int32(t2))); th != nil {
			nox_drawable_link_thing((*nox_drawable)(dr), int(th.field_1c))
			*memmap.PtrUint32(0x5D4594, 1090296) = uint32(uintptr(dr))
			*memmap.PtrUint32(0x5D4594, 1090308) = t2
			res := *memmap.PtrUint32(0x5D4594, 1090436) | 0x40000000
			*memmap.PtrUint32(0x5D4594, 1090436) = res
			return (*C.uchar)(intPtr(C.int(res)))
		}
		*memmap.PtrUint32(0x5D4594, 1090296) = 0
		*memmap.PtrUint32(0x5D4594, 1090308) = t2
		return nil
	}
	*memmap.PtrUint32(0x5D4594, 1090296) = 0
	*memmap.PtrUint32(0x5D4594, 1090308) = 0
	return nil
}

//export sub_48E6A0
func sub_48E6A0(a1 C.char, a2, a3 *C.nox_chat_bubble_t, a4, a5 *C.int) *C.int {
	// Coordinates a4, a5 of the chat bubble a2 next to the chat bubble a3 in the direction a1.
	gap := C.int(2 * nox_xxx_guiFontHeightMB_43F320(nil))
	switch uint8(a1) {
	case 1:
		*a4 = C.int(a3.x) - C.int(a2.width) - gap
		*a5 = C.int(a3.y) - C.int(a2.height) - gap
		return (*C.int)(intPtr(gap))
	case 2:
		*a4 = gap + C.int(a3.x) + C.int(a3.width)
		*a5 = C.int(a3.y) - C.int(a2.height) - gap
		return a5
	case 4:
		*a4 = C.int(a3.x) - C.int(a2.width) - gap
		*a5 = gap + C.int(a3.y) + C.int(a3.height)
		return a5
	case 8:
		*a4 = gap + C.int(a3.x) + C.int(a3.width)
		*a5 = gap + C.int(a3.y) + C.int(a3.height)
		return a5
	case 0x10:
		*a4 = C.int(a2.x)
		*a5 = C.int(a3.y) - C.int(a2.height) - gap
		return a5
	case 0x20:
		*a4 = C.int(a2.x)
		*a5 = gap + C.int(a3.y) + C.int(a3.height)
		return a5
	case 0x40:
		*a4 = C.int(a3.x) - C.int(a2.width) - gap
		*a5 = C.int(a2.y)
		return a4
	case 0x80:
		*a4 = gap + C.int(a3.x) + C.int(a3.width)
		*a5 = C.int(a2.y)
		return a5
	default:
		return (*C.int)(intPtr(gap))
	}
}
