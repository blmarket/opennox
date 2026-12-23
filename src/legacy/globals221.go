package legacy

/*
#include <stdint.h>
extern void* nox_gui_itemAmount_item_1319256;
extern void* nox_gui_itemAmount_dialog_1319228;
extern uint32_t dword_5d4594_1319264;
extern uint32_t dword_587000_183456;
extern uint32_t dword_587000_183460;
extern int nox_win_width;
extern int nox_win_height;
int sub_4B4860(int a1, int a2, int a3, int a4);
int sub_4B51E0(int a1, int a2);
int sub_4B52C0(int a1, int a2);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

// Functions of the sets of the functions of the horizontal sliders, of their draws (of no images,
// and of images), and of the draw of the dialog of the amounts of items, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

//export sub_4B51A0
func sub_4B51A0(a1 C.int) C.int {
	// Sets the functions of the horizontal slider a1 (of any, of 0 for none): its proc, its draw
	// (of images for its flag 0x80 at 4, of its low byte as signed; of no images otherwise) and no
	// tooltip.
	if a1 == 0 {
		return 0
	}
	win := intPtr(a1)
	draw := unsafe.Pointer(C.sub_4B51E0)
	if int8(uint8(AsWindowP(win).Flags)) < 0 {
		draw = unsafe.Pointer(C.sub_4B52C0)
	}
	return C.int(nox_window_set_all_funcs_go((*nox_window)(win), unsafe.Pointer(C.sub_4B4860), draw, nil))
}

//export sub_4B51E0
func sub_4B51E0(a1, a2 C.int) C.int {
	// Draws the horizontal slider a1 of the draw data a2 with no images: its border (of the
	// highlight color at 36) for the flag 8 at 4 of the window and the flag 2 at 0 of the draw
	// data, its background inside it (of the background color at 20, of the disabled one at 44 for
	// no flag 8), and its bar (of 3 high in its middle, of the half height unsigned, and of its
	// width; of the enabled color at 28).
	win, wd := intPtr(a1), asWindowDataP(intPtr(a2))
	bar := wd.EnColorVal
	bg := wd.BgColorVal
	x, y := winPos(win)
	if uint8(AsWindowP(win).Flags)&8 != 0 {
		if uint8(wd.Field0)&2 != 0 && wd.HlColorVal != 0x80000000 {
			nox_client_drawSetColor_434460(int(int32(wd.HlColorVal)))
			nox_client_drawBorderLines_49CC70(int(x), int(y), int(int32(uint32(AsWindowP(win).SizeVal.X))), int(int32(uint32(AsWindowP(win).SizeVal.Y))))
		}
	} else {
		bg = wd.DisColorVal
	}
	if bg != 0x80000000 {
		nox_client_drawSetColor_434460(int(int32(bg)))
		nox_client_drawRectFilledOpaque_49CE30(int(x+1), int(y+1), int(int32(uint32(AsWindowP(win).SizeVal.X)-2)), int(int32(uint32(AsWindowP(win).SizeVal.Y)-2)))
	}
	mid := y + int32(uint32(AsWindowP(win).SizeVal.Y)/2)
	if bar != 0x80000000 {
		nox_client_drawSetColor_434460(int(int32(bar)))
		nox_client_drawRectFilledOpaque_49CE30(int(x), int(mid-1), int(int32(uint32(AsWindowP(win).SizeVal.X))), 3)
	}
	return 1
}

//export sub_4B52C0
func sub_4B52C0(a1, a2 C.int) C.int {
	// Draws the horizontal slider a1 of the draw data a2 with images: its background image (at 24,
	// of the disabled one at 48 for no flag 8 at 4 of the window), of any, at its position.
	win, wd := intPtr(a1), asWindowDataP(intPtr(a2))
	img := unsafe.Pointer(wd.BgImageHnd)
	x, y := winPos(win)
	if uint8(AsWindowP(win).Flags)&8 == 0 {
		img = unsafe.Pointer(wd.DisImageHnd)
	}
	if img != nil {
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(img), int(x), int(y))
	}
	return 1
}

//export sub_4C0030
func sub_4C0030(a1 C.int) C.int {
	// Draws the dialog of the amounts of items (at the offsets of the window a1, of 0 for none): a
	// rectangle of alpha over the screen, its base image (at 1319196, of the one of no tag at
	// 1319216 for no flag of the tag at 1319264), its item (at 1319256, at the offsets plus those
	// of the item at 183456 of 0x587000, by its function at 300 of the viewport at 1319108), and,
	// for the flag 4 at 0 of the draw datas of the children of the dialog (at 1319228, of the ids
	// 3603, 3602, 3604 and 3605), the images of its arrows lit (at 1319204 and 1319200) and of its
	// buttons pressed (at 1319208 and 1319212, of those of no tag at 1319220 and 1319224).
	nox_client_drawRectFilledAlpha_49CF10(0, 0, int(C.nox_win_width), int(C.nox_win_height))
	var px, py C.uint
	nox_gui_getWindowOffs_46AA20((*nox_window)(intPtr(a1)), &px, &py)
	x, y := int(int32(px)), int(int32(py))
	// tagged is the offset of an image, of the one of no tag for no flag of the tag.
	tagged := func(off, noTag uintptr) uintptr {
		if C.dword_5d4594_1319264 == 0 {
			return noTag
		}
		return off
	}
	// drawAt draws the image at the offset of the memory map, at the offsets of the window.
	drawAt := func(off uintptr) {
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(*memmap.PtrPtr(0x5D4594, off)), x, y)
	}
	drawAt(tagged(1319196, 1319216))
	item := C.nox_gui_itemAmount_item_1319256
	AsObjectP(item).ObjSubClass = object.SubClass(uint32(px) + uint32(C.dword_587000_183456))
	AsObjectP(item).ObjFlags = object.Flags(uint32(py) + uint32(C.dword_587000_183460))
	ccall.CallVoidPtr2(AsDrawableP(item).DrawFuncPtr, memmap.PtrOff(0x5D4594, 1319108), item)
	// pressed is the flag 4 of the draw data of the child of the id of the dialog.
	pressed := func(id int) bool {
		return nox_xxx_wndGetChildByID_46B0C0((*nox_window)(C.nox_gui_itemAmount_dialog_1319228), id).draw_data.field_0&4 != 0
	}
	if pressed(3603) {
		drawAt(1319204)
	}
	if pressed(3602) {
		drawAt(1319200)
	}
	if pressed(3604) {
		drawAt(tagged(1319208, 1319220))
	}
	if pressed(3605) {
		drawAt(tagged(1319212, 1319224))
	}
	return 1
}
