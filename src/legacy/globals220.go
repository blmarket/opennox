package legacy

/*
#include <stdint.h>
extern int nox_win_width;
extern int nox_win_height;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the draws of the windows of the flags of the CTF, of the images at the center of
// the screen, and of the windows of the colors of the selection of the colors, ported to Go. They
// keep their C names and signatures, for the C code that calls them.

//export sub_455CD0
func sub_455CD0(a1 *C.uint8_t, a2 *C.uint32_t) C.int {
	// The image of the draw data a2 (of any) at the position of the window a1 of a flag of the CTF,
	// of the state of the flag (of the bytes at 1045612, by the low byte of the id of the window
	// less 107): of 1, at 32, of 2, at 48, else at 24; and of the flag 0x20 of the window (at 4),
	// the image of the borders of the flags (at 1045632, of any) around it.
	win := unsafe.Pointer(a1)
	d := (*gui.WindowData)(unsafe.Pointer(a2))
	st := memmap.Uint8(0x5D4594, 1045612+uintptr(*(*uint8)(win)-107))
	x, y := winPos(win)
	img := d.BgImageHnd
	switch st {
	case 1:
		img = d.EnImageHnd
	case 2:
		img = d.DisImageHnd
	}
	if img != nil {
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(unsafe.Pointer(img)), int(x), int(y))
	}
	if uint8(AsWindowP(win).Flags)&0x20 != 0 && memmap.Uint32(0x5D4594, 1045632) != 0 {
		img := *memmap.PtrPtr(0x5D4594, 1045632)
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(img), int(x-4), int(y-4))
	}
	return 1
}

//export sub_476E90
func sub_476E90() C.int {
	// The images at the center of the screen (of 8, at 1096564, of their points at 151208 of
	// 0x587000) of a frame (at 1096596), of the frame cleared after 3 frames of the game.
	for i := uintptr(0); i < 8; i++ {
		fr := memmap.PtrUint32(0x5D4594, 1096596+4*i)
		if *fr == 0 {
			continue
		}
		img := *memmap.PtrPtr(0x5D4594, 1096564+4*i)
		x := C.nox_win_width/2 + C.int(memmap.Int32(0x587000, 151208+8*i)) - 16
		y := C.int(memmap.Int32(0x587000, 151212+8*i)) + C.nox_win_height/2 - 41
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(img), int(x), int(y))
		if gameFrame()-*fr > 3 {
			*fr = 0
		}
	}
	return 1
}

//export sub_4A6D20
func sub_4A6D20(a1, a2 C.int) C.int {
	// A rectangle at the position of the window a1, of its ends (at 24) less its offsets (at 16),
	// of the color of the selection (of 3 bytes at 1307796, of rows of 32) of its row (at 32) and
	// its column (at 34).
	win := intPtr(a1)
	x, y := winPos(win)
	cell := uint32(uintptr(AsWindowP(win).WidgetData))
	off := 1307796 + 3*(uintptr(cell>>16)+32*uintptr(cell&0xFFFF))
	w, h := int32(uint32(AsWindowP(win).EndPos.X)-uint32(AsWindowP(win).Off.X)), int32(uint32(AsWindowP(win).EndPos.Y)-uint32(AsWindowP(win).Off.Y))
	cl := nox_color_rgb_4344A0(int(memmap.Uint8(0x5D4594, off)), int(memmap.Uint8(0x5D4594, off+1)), int(memmap.Uint8(0x5D4594, off+2)))
	nox_client_drawSetColor_434460(int(int32(cl)))
	nox_client_drawRectFilledOpaque_49CE30(int(x), int(y), int(w), int(h))
	return 1
}
