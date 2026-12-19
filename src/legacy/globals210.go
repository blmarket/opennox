package legacy

/*
#include <stdint.h>
#include "defs.h"
int nox_xxx_wndRadioButtonProc_4A84E0(uint32_t* a1, int a2, int a3, int a4);
int nox_xxx_wndRadioButtonDrawNoImg_4A8820(int a1, int a2);
int nox_xxx_wndRadioButtonDraw_4A8A20(int a1, int a2);
int nox_xxx_wndScrollBoxDraw_4B4BA0(int a1, int a2, unsigned int a3, int a4);
int nox_xxx_wndScrollBoxDraw_4B5540(int a1, int a2);
int nox_xxx_wndScrollBoxDraw_4B5620(uint32_t* a1, int a2);
*/
import "C"
import "unsafe"

// Functions of the sets of the functions of the radio buttons and the scroll boxes, and of their
// draws (of no images, and of images for the radio buttons), ported to Go. They keep their C names
// and signatures, for the C code that calls them.

//export nox_xxx_wndRadioButtonSetAllFn_4A87E0
func nox_xxx_wndRadioButtonSetAllFn_4A87E0(a1 C.int) C.int {
	// Sets the functions of the radio button a1: its proc, its draw (of images for its flag 0x80 at
	// 4, of its low byte as signed; of no images otherwise) and no tooltip.
	win := intPtr(a1)
	draw := unsafe.Pointer(C.nox_xxx_wndRadioButtonDrawNoImg_4A8820)
	if int8(uint8(AsWindowP(win).Flags)) < 0 {
		draw = unsafe.Pointer(C.nox_xxx_wndRadioButtonDraw_4A8A20)
	}
	return C.int(nox_window_set_all_funcs_go((*nox_window)(win), unsafe.Pointer(C.nox_xxx_wndRadioButtonProc_4A84E0), draw, nil))
}

//export nox_xxx_wndScrollBoxSetAllFn_4B5500
func nox_xxx_wndScrollBoxSetAllFn_4B5500(a1 C.int) C.int {
	// Sets the functions of the scroll box a1 (of any, of 0 for none): its proc, its draw (of
	// images for its flag 0x80 at 4, of its low byte as signed; of no images otherwise) and no
	// tooltip.
	if a1 == 0 {
		return 0
	}
	win := intPtr(a1)
	draw := unsafe.Pointer(C.nox_xxx_wndScrollBoxDraw_4B5540)
	if int8(uint8(AsWindowP(win).Flags)) < 0 {
		draw = unsafe.Pointer(C.nox_xxx_wndScrollBoxDraw_4B5620)
	}
	return C.int(nox_window_set_all_funcs_go((*nox_window)(win), unsafe.Pointer(C.nox_xxx_wndScrollBoxDraw_4B4BA0), draw, nil))
}

//export nox_xxx_wndRadioButtonDrawNoImg_4A8820
func nox_xxx_wndRadioButtonDrawNoImg_4A8820(a1, a2 C.int) C.int {
	// Draws the radio button a1 of the draw data a2 with no images: its box (of 10 by 10, at 4 of
	// the left and 5 above the middle of the window, of its height at 12 halved as unsigned), of
	// its background color (at 20, of the disabled one at 44 for no flag 8 at 4 of the window) and
	// its border (of its enabled color at 28, of the highlight one at 36 for the flag 8 and the
	// flag 2 at 0 of the draw data), its check (of the selected color at 52, for the flag 4), and
	// its text (at 72, of the font at 200 and the text color at 68; of the smoothing for the flag
	// 0x2000): centered in the window (of the half width unsigned and the half height signed) for
	// a first word of the data of the widget (at 32) other than 0, at 14 right of the box
	// otherwise.
	win, d := intPtr(a1), intPtr(a2)
	border := asWindowDataP(d).EnColorVal
	bg := asWindowDataP(d).BgColorVal
	x, y := winPos(win)
	if uint8(AsWindowP(win).Flags)&8 != 0 {
		if uint8(asWindowDataP(d).Field0)&2 != 0 {
			border = asWindowDataP(d).HlColorVal
		}
	} else {
		bg = asWindowDataP(d).DisColorVal
	}
	bx := x + 4
	by := int32(uint32(AsWindowP(win).SizeVal.Y)/2) + y - 5
	fh := int32(nox_xxx_guiFontHeightMB_43F320(asWindowDataP(d).FontPtr))
	if bg != 0x80000000 {
		nox_client_drawSetColor_434460(int(int32(bg)))
		nox_client_drawRectFilledOpaque_49CE30(int(bx), int(by), 10, 10)
	}
	if border != 0x80000000 {
		nox_client_drawSetColor_434460(int(int32(border)))
		nox_client_drawBorderLines_49CC70(int(bx), int(by), 10, 10)
	}
	if uint8(asWindowDataP(d).Field0)&4 != 0 && asWindowDataP(d).SelColorVal != 0x80000000 {
		nox_client_drawSetColor_434460(int(int32(asWindowDataP(d).SelColorVal)))
		nox_client_drawRectFilledOpaque_49CE30(int(bx+1), int(by+1), 8, 8)
	}
	if uint32(AsWindowP(win).Flags)&0x2000 == 0x2000 {
		nox_draw_enableTextSmoothing_43F670(1)
	}
	text := &(*C.nox_window_data)(d).text[0]
	if *(*uint32)(AsWindowP(win).WidgetData) != 0 {
		h := int32(uint32(AsWindowP(win).SizeVal.Y))
		x += int32(uint32(AsWindowP(win).SizeVal.X) / 2)
		y += h / 2
		var sw C.int
		nox_xxx_drawGetStringSize_43F840(asWindowDataP(d).FontPtr, text, &sw, nil, 0)
		if asWindowDataP(d).TextColorVal != 0x80000000 {
			nox_xxx_drawSetTextColor_434390(int(int32(asWindowDataP(d).TextColorVal)))
			maxW := int32(uint32(AsWindowP(win).SizeVal.X))
			th := int32(nox_xxx_guiFontHeightMB_43F320(asWindowDataP(d).FontPtr))
			nox_xxx_drawStringWrap_43FAF0(asWindowDataP(d).FontPtr, text, int(x-int32(sw)/2), int(y-th/2), int(maxW), 0)
		}
	} else if asWindowDataP(d).TextColorVal != 0x80000000 {
		nox_xxx_drawSetTextColor_434390(int(int32(asWindowDataP(d).TextColorVal)))
		nox_xxx_drawStringWrap_43FAF0(asWindowDataP(d).FontPtr, text, int(bx+14), int(by-fh/2+5), int(int32(uint32(AsWindowP(win).SizeVal.X))), 0)
	}
	nox_draw_enableTextSmoothing_43F670(0)
	return 1
}

//export nox_xxx_wndRadioButtonDraw_4A8A20
func nox_xxx_wndRadioButtonDraw_4A8A20(a1, a2 C.int) C.int {
	// Draws the radio button a1 of the draw data a2 with images (at the position of the window
	// plus the point of the images at 60, of any): its background image (at 24, of the disabled one
	// at 48 for no flag 8 at 4 of the window), then the selected image (at 56) for the flag 4 at 0
	// of the draw data, its enabled image (at 32, of the highlight one at 40 for the flag 8 and the
	// flag 2) otherwise, and its text (at 72, of the font at 200 and the text color at 68; of the
	// smoothing for the flag 0x2000): centered in the window (of the half width signed and the half
	// height unsigned) for a first word of the data of the widget (at 32) other than 0, at 28 right
	// of the window and centered in its height less the height of the font otherwise.
	win, d := intPtr(a1), intPtr(a2)
	img := unsafe.Pointer(asWindowDataP(d).EnImageHnd)
	bgImg := unsafe.Pointer(asWindowDataP(d).BgImageHnd)
	x, y := winPos(win)
	if uint8(AsWindowP(win).Flags)&8 != 0 {
		if uint8(asWindowDataP(d).Field0)&2 != 0 {
			img = unsafe.Pointer(asWindowDataP(d).HlImageHnd)
		}
	} else {
		bgImg = unsafe.Pointer(asWindowDataP(d).DisImageHnd)
	}
	drawImg := func(p unsafe.Pointer) {
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(p), int(x+int32(uint32(asWindowDataP(d).ImgPtVal.X))), int(y+int32(uint32(asWindowDataP(d).ImgPtVal.Y))))
	}
	if bgImg != nil {
		drawImg(bgImg)
	}
	if uint8(asWindowDataP(d).Field0)&4 != 0 {
		if sel := unsafe.Pointer(asWindowDataP(d).SelImageHnd); sel != nil {
			drawImg(sel)
		}
	} else if img != nil {
		drawImg(img)
	}
	if uint32(AsWindowP(win).Flags)&0x2000 == 0x2000 {
		nox_draw_enableTextSmoothing_43F670(1)
	}
	text := &(*C.nox_window_data)(d).text[0]
	if *(*uint32)(AsWindowP(win).WidgetData) != 0 {
		w := int32(uint32(AsWindowP(win).SizeVal.X))
		y += int32(uint32(AsWindowP(win).SizeVal.Y) / 2)
		x += w / 2
		var sw C.int
		nox_xxx_drawGetStringSize_43F840(asWindowDataP(d).FontPtr, text, &sw, nil, 0)
		if asWindowDataP(d).TextColorVal != 0x80000000 {
			nox_xxx_drawSetTextColor_434390(int(int32(asWindowDataP(d).TextColorVal)))
			maxW := int32(uint32(AsWindowP(win).SizeVal.X))
			th := int32(nox_xxx_guiFontHeightMB_43F320(asWindowDataP(d).FontPtr))
			nox_xxx_drawStringWrap_43FAF0(asWindowDataP(d).FontPtr, text, int(x-int32(sw)/2), int(y-th/2), int(maxW), 0)
		}
	} else {
		dh := int32(uint32(AsWindowP(win).SizeVal.Y) - uint32(int32(nox_xxx_guiFontHeightMB_43F320(asWindowDataP(d).FontPtr))))
		tc := asWindowDataP(d).TextColorVal
		y += dh / 2
		x += 28
		if tc != 0x80000000 {
			nox_xxx_drawSetTextColor_434390(int(int32(tc)))
			nox_xxx_drawStringWrap_43FAF0(asWindowDataP(d).FontPtr, text, int(x), int(y), int(int32(uint32(AsWindowP(win).SizeVal.X))), 0)
		}
	}
	nox_draw_enableTextSmoothing_43F670(0)
	return 1
}

//export nox_xxx_wndScrollBoxDraw_4B5540
func nox_xxx_wndScrollBoxDraw_4B5540(a1, a2 C.int) C.int {
	// Draws the scroll box a1 of the draw data a2 with no images: its border (of the highlight
	// color at 36) for the flag 8 at 4 of the window and the flag 2 at 0 of the draw data, its
	// background inside it (of the background color at 20, of the disabled one at 44 for no flag
	// 8), and its bar (of 3 wide in its middle, of the half width unsigned, and of its height less
	// 8 from 4 below its top; of the enabled color at 28, of the selected one at 52 for the flags 8
	// and 2).
	win, d := intPtr(a1), intPtr(a2)
	bar := (*[14]uint32)(d)[7]
	bg := (*[6]uint32)(d)[5]
	x, y := winPos(win)
	if uint8(AsWindowP(win).Flags)&8 != 0 {
		if *(*uint8)(d)&2 != 0 {
			bar = (*[14]uint32)(d)[13]
			if (*[14]uint32)(d)[9] != 0x80000000 {
				nox_client_drawSetColor_434460(int(int32((*[14]uint32)(d)[9])))
				nox_client_drawBorderLines_49CC70(int(x), int(y), int(int32(uint32(AsWindowP(win).SizeVal.X))), int(int32(uint32(AsWindowP(win).SizeVal.Y))))
			}
		}
	} else {
		bg = (*[14]uint32)(d)[11]
	}
	if bg != 0x80000000 {
		nox_client_drawSetColor_434460(int(int32(bg)))
		nox_client_drawRectFilledOpaque_49CE30(int(x+1), int(y+1), int(int32(uint32(AsWindowP(win).SizeVal.X)-2)), int(int32(uint32(AsWindowP(win).SizeVal.Y)-2)))
	}
	mid := x + int32(uint32(AsWindowP(win).SizeVal.X)/2)
	if bar != 0x80000000 {
		nox_client_drawSetColor_434460(int(int32(bar)))
		nox_client_drawRectFilledOpaque_49CE30(int(mid-1), int(y+4), 3, int(int32(uint32(AsWindowP(win).SizeVal.Y)-8)))
	}
	return 1
}
