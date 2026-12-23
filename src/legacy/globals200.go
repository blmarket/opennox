package legacy

/*
#include "defs.h"
extern int nox_win_width;
extern int nox_win_height;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the draws of the windows (of their rectangles and images), ported to Go. They keep
// their C names and signatures, for the C code that calls them.

// winPos is the position of the window p (of the offsets of its parents).
func winPos(p unsafe.Pointer) (int32, int32) {
	var x, y C.uint
	nox_client_wndGetPosition_46AA60((*C.nox_window)(p), &x, &y)
	return int32(x), int32(y)
}

//export sub_4560D0
func sub_4560D0(a1, a2 C.int) C.int {
	// The image of the draw data a2 (at 24, of any) at the position of the window a1, and of its
	// flag 0x20 (at 4), the image of the selected ones (at 1045648, of any) around it.
	win := intPtr(a1)
	x, y := winPos(win)
	if img := unsafe.Pointer(asWindowDataP(intPtr(a2)).BgImageHnd); img != nil {
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(img), int(x), int(y))
	}
	if uint8(AsWindowP(win).Flags)&0x20 != 0 && memmap.Uint32(0x5D4594, 1045648) != 0 {
		img := *memmap.PtrPtr(0x5D4594, 1045648)
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(img), int(x-4), int(y-4))
	}
	return 1
}

//export sub_479CB0
func sub_479CB0(a1, a2 C.int) C.int {
	// The image of the draw data a2 (at 24) at the offset of the screen from its default size.
	img := (*nox_video_bag_image_t)(unsafe.Pointer(asWindowDataP(intPtr(a2)).BgImageHnd))
	nox_client_drawImageAt_47D2C0(img, int(C.nox_win_width-C.NOX_DEFAULT_WIDTH), int(C.nox_win_height-C.NOX_DEFAULT_HEIGHT))
	return 1
}

//export sub_4A49D0
func sub_4A49D0(a1, a2 C.int) C.int {
	// Of a window a1 of an id (at 0) other than the one at 1307740, a rectangle at its position, of
	// its ends (at 24) less its offsets (at 16).
	win := intPtr(a1)
	if memmap.Uint32(0x5D4594, 1307740) != *(*uint32)(win) {
		x, y := winPos(win)
		w, h := int32(uint32(AsWindowP(win).EndPos.X)-uint32(AsWindowP(win).Off.X)), int32(uint32(AsWindowP(win).EndPos.Y)-uint32(AsWindowP(win).Off.Y))
		nox_client_drawRectFilledAlpha_49CF10(int(x), int(y), int(w), int(h))
	}
	return 1
}

// drawWinImage draws the image of the window p (at 60, of its draw data) at its position, from its
// point of the image (at 96).
func drawWinImage(p unsafe.Pointer) {
	x, y := winPos(p)
	dd := AsWindowP(p).DrawData()
	img := (*nox_video_bag_image_t)(unsafe.Pointer(dd.BgImageHnd))
	nox_client_drawImageAt_47D2C0(img, int(x+int32(dd.ImgPtVal.X)), int(y+int32(dd.ImgPtVal.Y)))
}

//export sub_4AB420
func sub_4AB420(a1 *C.int) C.int {
	drawWinImage(unsafe.Pointer(a1))
	return 1
}

//export sub_4C3410
func sub_4C3410(a1 *C.int) C.int {
	drawWinImage(unsafe.Pointer(a1))
	return 1
}

//export sub_4ADEF0
func sub_4ADEF0(a1 *C.uint32_t, a2 C.int) C.int {
	// A rectangle at the position of the window a1, of its size (at 8).
	p := unsafe.Pointer(a1)
	x, y := winPos(p)
	sz := AsWindowP(p).SizeVal
	nox_client_drawRectFilledAlpha_49CF10(int(x), int(y), int(int32(sz.X)), int(int32(sz.Y)))
	return 1
}
