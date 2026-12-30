package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/internal/alloc"
)

// Functions of the sets of the functions of the entry fields and of the progress bars, and of the
// creation of the buttons of the scroll boxes, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

func nox_xxx_wndEdit_488830(a1 int32) int32 {
	// Sets the functions of the entry field a1 (of any, of 0 for none): its proc, its draw (of
	// images for its flag 0x80 at 4, of its low byte as signed; of no images otherwise) and no
	// tooltip.
	if a1 == 0 {
		return 0
	}
	win := intPtr(a1)
	draw := winDraw_nox_xxx_wndEditDrawNoImage_488160
	if int8(uint8(AsWindowP(win).Flags)) < 0 {
		draw = winDraw_nox_xxx_wndEditDrawWithImage_488870
	}
	return int32(nox_window_set_all_funcs_go((*nox_window)(win), winProc_nox_xxx_wndEditProc_487D70, draw, nil))
}

func sub_4CAFB0(a1 int32) int32 {
	// Sets the functions of the progress bar a1 (of any, of 0 for none): no proc, its draw (of
	// images for its flag 0x80 at 4, of its low byte as signed; of no images otherwise) and no
	// tooltip.
	if a1 == 0 {
		return 0
	}
	win := intPtr(a1)
	draw := winDraw_sub_4CAFF0
	if int8(uint8(AsWindowP(win).Flags)) < 0 {
		draw = winDraw_sub_4CB1A0
	}
	return int32(nox_window_set_all_funcs_go((*nox_window)(win), nil, draw, nil))
}

func nox_xxx_wndScrollBoxButtonCreate_4B5640(a1, a2, a3 int32) int32 {
	// Creates the button of the scroll box a1 (of its flags a2, of the flag 0x10 of the hidden
	// windows cleared and the flags 4 and 8 of the draggable and enabled ones set, and of its draw
	// data a3), as a child at its origin: of a draw data (zeroed) of the window a1 at 16, of the
	// style 1 of the push buttons at 8 and of the text color at 68 of a3, and of its colors at 20,
	// 28 and 52 of a3 (of the background and the enabled ones swapped) for no flag 0x80 of the
	// images in the flags, of its images at 24, 32, 40, 48 and 56 of a3 otherwise; of 10 wide and
	// the height of a1 at 12 for the style 0x10 of the horizontal sliders at 8 of a3, of the width
	// of a1 at 8 and 10 high otherwise.
	win, src := intPtr(a1), intPtr(a3)
	v3 := asWindowDataP(src).TextColorVal
	data, free := alloc.New(gui.WindowData{})
	defer free()
	d := unsafe.Pointer(data)
	type winDataRaw230 struct {
		_        [16]byte
		Win      uint32 // 4, 16
		_        [4]byte
		BgImage  uint32 // 6, 24
		_        [4]byte
		EnImage  uint32 // 8, 32
		_        [4]byte
		HlImage  uint32 // 10, 40
		_        [4]byte
		DisImage uint32 // 12, 48
		_        [4]byte
		SelImage uint32 // 14, 56
	}
	dstRaw := (*winDataRaw230)(d)
	srcRaw := (*winDataRaw230)(src)
	status := a2&^0x10 | 0xC
	dstRaw.Win = uint32(a1)
	data.Style = 1
	data.TextColorVal = v3
	if status&0x80 == 0 {
		data.SelColorVal = asWindowDataP(src).SelColorVal
		data.EnColorVal = asWindowDataP(src).BgColorVal
		data.BgColorVal = asWindowDataP(src).EnColorVal
	} else {
		dstRaw.EnImage = srcRaw.EnImage
		dstRaw.DisImage = srcRaw.DisImage
		dstRaw.SelImage = srcRaw.SelImage
		dstRaw.BgImage = srcRaw.BgImage
		dstRaw.HlImage = srcRaw.HlImage
	}
	var btn *nox_window
	if uint8(asWindowDataP(src).Style)&0x10 != 0 {
		btn = nox_gui_newButtonOrCheckbox_4A91A0((*nox_window)(win), status, 0, 0, 10, int32(uint32(AsWindowP(win).SizeVal.Y)), (*nox_window_data)(d))
	} else {
		btn = nox_gui_newButtonOrCheckbox_4A91A0((*nox_window)(win), status, 0, 0, int32(uint32(AsWindowP(win).SizeVal.X)), 10, (*nox_window_data)(d))
	}
	return int32(uintptr(unsafe.Pointer(btn)))
}
