package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_1049508;
extern uint32_t dword_5d4594_1049524;
extern uint32_t dword_5d4594_1062496;
extern uint32_t dword_5d4594_1062492;
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

// Functions of the draws of the shields, of the strings of shadows, of the traps of the quickbar,
// and of the slot of the equipment, ported to Go. They keep their C names and signatures, for the C
// code that calls them.

//export nox_xxx_drawShield_499810
func nox_xxx_drawShield_499810(vp *nox_draw_viewport_t, dr *nox_drawable) C.int {
	// Draws the shield (of the drawables at 1217468, of the index at 297 of the drawable dr, by its
	// function at 300) at the point of dr (at 12, of its height at 104, signed) and the offsets of
	// the shield (at 161776 of 0x587000).
	p := unsafe.Pointer(dr)
	k := uintptr(AsDrawableP(p).AnimDir)
	sh := memmap.PtrPtr(0x5D4594, 1217468+4*k)
	AsDrawableP(*sh).PosVec.X = int(uint32(AsDrawableP(p).PosVec.X) + memmap.Uint32(0x587000, 161776+8*k))
	AsDrawableP(*sh).PosVec.Y = int(uint32(AsDrawableP(p).PosVec.Y) + uint32(int16(AsDrawableP(p).ZVal)) + memmap.Uint32(0x587000, 161780+8*k))
	v3 := *sh
	ccall.CallVoidInt2(AsDrawableP(v3).DrawFuncPtr, int(uintptr(unsafe.Pointer(vp))), int(uintptr(v3)))
	return 0
}

//export sub_4C2A00
func sub_4C2A00(a1, a2, a3, a4 C.int, a5 *C.short) C.int {
	// The string a5 at (a1, a2) of the color a3, over its shadows of the color a4 (of the 4 offsets
	// at 184520 of 0x587000). The result of the draw of the string.
	s := (*wchar2_t)(unsafe.Pointer(a5))
	nox_xxx_drawSetTextColor_434390(int(a4))
	for off := uintptr(184520); off < 184552; off += 8 {
		x, y := a1+C.int(memmap.Uint32(0x587000, off)), a2+C.int(memmap.Uint32(0x587000, off+4))
		nox_xxx_drawString_43F6E0(nil, s, int(x), int(y))
	}
	nox_xxx_drawSetTextColor_434390(int(a3))
	return C.int(nox_xxx_drawString_43F6E0(nil, s, int(a1), int(a2)))
}

//export nox_xxx_quickbarTrapUpDownDraw_45F6F0
func nox_xxx_quickbarTrapUpDownDraw_45F6F0(a1 *C.uint32_t) C.int {
	// The image of the button a1 of the trap (at 368) at its position (of its point of the images
	// at 96): of the trap blinking (of its blinks left at 1049700, signed, of the trap at 1049704),
	// its image at 76, and of the end of the blinks of the traps of 2 at most (unsigned), the image
	// at 60 of the window of the traps (at 1049508) is its one at 76; else its image at 60 (of
	// any). Then the buttons (at 1049524) are of the flag 2 of the window of the spells shown.
	p := unsafe.Pointer(a1)
	trap := int32(uint32(uintptr(unsafe.Pointer(AsDrawableP(p).NextPtr))))
	x, y := winPos(p)
	x, y = x+int32(math.Float32bits(AsDrawableP(p).ZSizeMin)), y+int32(math.Float32bits(AsDrawableP(p).ZSizeMax))
	blinks := memmap.PtrUint32(0x5D4594, 1049700)
	if int32(*blinks) <= 0 || memmap.Int32(0x5D4594, 1049704) != trap {
		if img := unsafe.Pointer(AsWindowP(p).DrawData().BgImageHnd); img != nil {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(img), int(x), int(y))
		}
	} else {
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(unsafe.Pointer(AsWindowP(p).DrawData().HlImageHnd)), int(x), int(y))
		if *blinks--; *blinks == 0 && memmap.Uint32(0x5D4594, 1049704) <= 2 {
			type trapWinImages208 struct {
				_  [60]byte
				Bg uint32
				_  [12]byte
				Hl uint32
			}
			w := (*trapWinImages208)(intPtr(C.int(C.dword_5d4594_1049508)))
			w.Bg = w.Hl
		}
	}
	sub_46AE10(C.int(C.dword_5d4594_1049524), sub_45CFC0())
	return 1
}

//export sub_465D50_draw
func sub_465D50_draw(a1 C.int) C.int {
	// The drawable of the equipment (of sub_4615C0) at the position of the parent (at 396) of the
	// window a1 (of 51 and 81 more), drawn by its function (at 300); else, of no flags at 1062496
	// and 1062492, the image at 1050000 (of 21 and 50 more).
	x, y := winPos(AsWindowP(intPtr(a1)).Parent().C())
	if dr := intPtr(sub_4615C0()); dr != nil {
		AsDrawableP(dr).PosVec.X = int(uint32(x + 51))
		AsDrawableP(dr).PosVec.Y = int(uint32(y + 81))
		ccall.CallVoidPtr2(AsDrawableP(dr).DrawFuncPtr, memmap.PtrOff(0x5D4594, 1049732), dr)
		return 1
	}
	if C.dword_5d4594_1062496 == 0 && C.dword_5d4594_1062492 == 0 {
		img := (*nox_video_bag_image_t)(*memmap.PtrPtr(0x5D4594, 1050000))
		nox_client_drawImageAt_47D2C0(img, int(x+21), int(y+50))
	}
	return 1
}
