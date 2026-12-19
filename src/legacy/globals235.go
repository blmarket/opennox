package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_1045516;
extern uint32_t dword_5d4594_1309812;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the layouts of the lists of the classes of the access options of the servers and of
// the connection types of the general options of the servers, ported to Go. They keep their C names
// and signatures, for the C code that calls them.

// setListLines4 sets the height (at 12) of the list v1 to 4 lines of the height of its font (at
// 236), plus 1, plus 2, and its end y (at 28) to its offset y (at 20) plus the height.
func setListLines4(v1 unsafe.Pointer) {
	v2 := C.int(nox_xxx_guiFontHeightMB_43F320((*[60]unsafe.Pointer)(v1)[59])) + 1
	(*[8]uint32)(v1)[7] = uint32(C.int((*[8]uint32)(v1)[5]) + 4*v2 + 2)
	(*[8]uint32)(v1)[3] = uint32(4*v2 + 2)
}

//export sub_454640
func sub_454640() C.int {
	// Lays out the list of the classes (the child 10123) of the window of the access options of the
	// servers (at 1045516): sets its height to 4 lines, and its width (at 8) to the widest of the
	// names of the warriors, the wizards and the conjurers (of its font), plus 7, and its end x (at
	// 24) to its offset x (at 16) plus the width. Returns the end x.
	v1 := unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(winAt(C.dword_5d4594_1045516), 10123))
	setListLines4(v1)
	file := internCStr("C:\\NoxPost\\src\\client\\Gui\\ServOpts\\access.c")
	var v9, v10 C.int
	v3 := nox_strman_loadString_40F1D0(internCStr("WARRIOR"), nil, file, 88)
	nox_xxx_drawGetStringSize_43F840((*[60]unsafe.Pointer)(v1)[59], v3, &v9, nil, 0)
	v4 := nox_strman_loadString_40F1D0(internCStr("WIZARD"), nil, file, 89)
	nox_xxx_drawGetStringSize_43F840((*[60]unsafe.Pointer)(v1)[59], v4, &v10, nil, 0)
	if v10 > v9 {
		v9 = v10
	}
	v5 := nox_strman_loadString_40F1D0(internCStr("CONJURER"), nil, file, 94)
	nox_xxx_drawGetStringSize_43F840((*[60]unsafe.Pointer)(v1)[59], v5, &v10, nil, 0)
	v6 := v9
	if v10 > v9 {
		v6 = v10
	}
	v9 = v6 + 7
	(*[7]uint32)(v1)[2] = uint32(v9)
	result := v9 + C.int((*[7]uint32)(v1)[4])
	(*[7]uint32)(v1)[6] = uint32(result)
	return result
}

//export sub_4AD4B0
func sub_4AD4B0() C.int {
	// Lays out the list of the connection types (the child 10317) of the window of the general
	// options of the servers (at 1309812): sets its height to 4 lines, and its width (at 8) to the
	// widest of the strings of the names of the types (at 173540 of 0x587000, of 4; of its font, of
	// no less than 0), plus 7, but no less than the width of the child 10316, and its offset x (at
	// 16) to its end x (at 24) less the width. Returns the width of the child 10316.
	v1 := unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(winAt(C.dword_5d4594_1309812), 10317))
	setListLines4(v1)
	v3 := C.int(0)
	var v9 C.int
	for off := uintptr(173540); off < 173556; off += 4 {
		v5 := nox_strman_loadString_40F1D0((*C.char)(intPtr(C.int(memmap.Uint32(0x587000, off)))), nil,
			internCStr("C:\\NoxPost\\src\\client\\Gui\\ServOpts\\general.c"), 92)
		nox_xxx_drawGetStringSize_43F840((*[60]unsafe.Pointer)(v1)[59], v5, &v9, nil, 0)
		if v9 > v3 {
			v3 = v9
		}
	}
	result := nox_xxx_wndGetChildByID_46B0C0(winAt(C.dword_5d4594_1309812), 10316).width
	v7 := v3 + 7
	if v7 <= result {
		v7 = result
	}
	v8 := C.int((*[7]uint32)(v1)[6])
	(*[7]uint32)(v1)[2] = uint32(v7)
	(*[7]uint32)(v1)[4] = uint32(v8 - v7)
	return result
}
