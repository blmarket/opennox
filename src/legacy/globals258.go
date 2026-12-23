package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_1063116;
extern uint32_t dword_5d4594_1307784;
extern uint32_t dword_5d4594_1308096;
extern uint32_t dword_5d4594_1308100;
extern uint32_t dword_5d4594_1308104;
extern uint32_t dword_5d4594_1308108;
extern uint32_t dword_5d4594_1308112;
extern uint32_t dword_5d4594_1308116;
extern uint32_t dword_5d4594_1308120;
extern uint32_t dword_5d4594_1308124;
extern uint32_t dword_5d4594_1308128;
extern uint32_t dword_5d4594_1308132;
extern uint32_t dword_5d4594_1308136;
extern uint32_t dword_5d4594_1308140;
extern uint32_t dword_5d4594_1308144;
extern uint32_t dword_5d4594_1308148;
extern void* dword_5d4594_1308156;
extern void* dword_5d4594_1308160;
extern void* dword_5d4594_1308164;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

type clothClass258 struct {
	_      [15]byte
	Base   [6][3]uint8
	_      [3]byte
	ModMat [4]int32
}

type thingMat258 struct {
	_   [24]byte
	RGB [3]uint8
}

// setClassAndThingMaterials sets the 6 base materials of the class cl (of 3 bytes each at 15) and
// the 4 modifier materials (at 36 in cl) from the 4 thing pointers at ths (of 3 bytes each at 24),
// returning the 4th thing pointer.
func setClassAndThingMaterials(cl, ths unsafe.Pointer) unsafe.Pointer {
	c := (*clothClass258)(cl)
	for i := 0; i < 6; i++ {
		nox_draw_setMaterial_4340A0(i+1, int(c.Base[i][0]), int(c.Base[i][1]), int(c.Base[i][2]))
	}
	var last unsafe.Pointer
	things := unsafe.Slice((*unsafe.Pointer)(ths), 4)
	for k, p := range things {
		last = p
		if last != nil {
			m := (*thingMat258)(last)
			nox_draw_setMaterial_4340A0(int(c.ModMat[k]), int(m.RGB[0]), int(m.RGB[1]), int(m.RGB[2]))
		}
	}
	return last
}

//export sub_4B8E10
func sub_4B8E10(a1 *C.uint32_t, a2 *C.char) *C.uint32_t {
	// Materials of the weapon of the bit a2 in the table a1 (of 27 entries of 6 words).
	type equipRow258 struct {
		Bit  unsafe.Pointer
		Mods [5]uint32
	}
	rows := unsafe.Slice((*equipRow258)(unsafe.Pointer(a1)), 28)
	v3 := 0
	for rows[v3].Bit != unsafe.Pointer(a2) {
		v3++
		if v3 >= 27 {
			return (*C.uint32_t)(unsafe.Pointer(&rows[v3]))
		}
	}
	cl := nox_xxx_getProjectileClassById_413250(int32(sub_415840(int(uintptr(unsafe.Pointer(a2))))))
	if cl == nil {
		return nil
	}
	return (*C.uint32_t)(setClassAndThingMaterials(cl, unsafe.Pointer(&rows[v3].Mods[0])))
}

//export sub_4BF9F0
func sub_4BF9F0(a1, a2, a3, a4, a5, a6, a7 C.int) C.short {
	// Draw of the item of the type a2 of the inventory at (a3, a4), using the image of the quiver
	// if a7 != 0 or the image a6 of the table a5.
	v7 := sub_461600(a2)
	if v7 != 0 {
		dr := intPtr(v7)
		var cl unsafe.Pointer
		if uint32(AsDrawableP(dr).ObjClass)&0x2000000 != 0 {
			cl = nox_xxx_equipClothFindDefByTT_413270(int32(AsDrawableP(dr).TypeIDVal))
		} else {
			cl = nox_xxx_getProjectileClassById_413250(int32(AsDrawableP(dr).TypeIDVal))
		}
		if cl != nil {
			setClassAndThingMaterials(cl, unsafe.Pointer(&asDrawable((*nox_drawable)(dr)).Union))
		}
		var img uint32
		if a7 != 0 {
			img = memmap.Uint32(0x5D4594, 1319052)
		} else {
			img = unsafe.Slice((*uint32)(intPtr(a5)), int(a6)+1)[a6]
		}
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(C.int(img))), int(a3), int(a4))
	}
	return C.short(v7)
}

//export sub_466F50
func sub_466F50(a1 *C.uint32_t, a2 *C.int) C.int {
	// Draw of the item being identified in the window a1 with the draw data a2.
	if C.dword_5d4594_1063116 == 0 {
		return 1
	}
	dr := intPtr(C.int(C.dword_5d4594_1063116))
	if fl := uint32(AsDrawableP(dr).ObjClass); fl&0x13001000 != 0 {
		var cl unsafe.Pointer
		if fl&0x11001000 != 0 {
			cl = nox_xxx_getProjectileClassById_413250(int32(AsDrawableP(dr).TypeIDVal))
		} else {
			cl = nox_xxx_equipClothFindDefByTT_413270(int32(AsDrawableP(dr).TypeIDVal))
		}
		if cl != nil {
			setClassAndThingMaterials(cl, unsafe.Pointer(&asDrawable((*nox_drawable)(dr)).Union))
		}
	}
	type identDrawData struct {
		_    [24]byte
		Img  *nox_video_bag_image_t
		_    [32]byte
		OffX int32
		OffY int32
	}
	x, y := winPos(unsafe.Pointer(a1))
	d := (*identDrawData)(unsafe.Pointer(a2))
	nox_client_drawImageAt_47D2C0(d.Img, int(x+d.OffX), int(y+d.OffY))
	return 1
}

//export sub_4A6DC0
func sub_4A6DC0(a1 *C.uint32_t, a2 C.int) C.int {
	// Draw of the character preview and of its clothes in the color selection window a1.
	type colorGridWidget struct {
		_   [32]byte
		Row uint16
		Col uint16
	}
	type toggleFlagWidget struct {
		_     [4]byte
		Flags uint8
	}
	type charClassWidget struct {
		_     [67]byte
		Class uint8
	}
	x, y := winPos(unsafe.Pointer(a1))
	gridColor := func(w C.uint32_t) int {
		p := (*colorGridWidget)(intPtr(C.int(w)))
		off := 1307796 + 3*(uintptr(p.Col)+32*uintptr(p.Row))
		return int(int32(nox_color_rgb_4344A0(int(memmap.Uint8(0x5D4594, off)), int(memmap.Uint8(0x5D4594, off+1)), int(memmap.Uint8(0x5D4594, off+2)))))
	}
	v4 := gridColor(C.dword_5d4594_1308096)
	nox_draw_setMaterial_4341D0(6, v4)
	nox_draw_setMaterial_4341D0(1, gridColor(C.dword_5d4594_1308100))
	if (*toggleFlagWidget)(intPtr(C.int(C.dword_5d4594_1308144))).Flags&8 != 0 {
		nox_draw_setMaterial_4341D0(2, gridColor(C.dword_5d4594_1308108))
	} else {
		nox_draw_setMaterial_4341D0(2, v4)
	}
	nox_draw_setMaterial_4341D0(3, v4)
	if (*toggleFlagWidget)(intPtr(C.int(C.dword_5d4594_1308148))).Flags&8 != 0 {
		nox_draw_setMaterial_4341D0(4, gridColor(C.dword_5d4594_1308112))
	} else {
		nox_draw_setMaterial_4341D0(4, v4)
	}
	if (*toggleFlagWidget)(intPtr(C.int(C.dword_5d4594_1308140))).Flags&8 != 0 {
		nox_draw_setMaterial_4341D0(5, gridColor(C.dword_5d4594_1308104))
	} else {
		nox_draw_setMaterial_4341D0(5, v4)
	}
	cls := uintptr((*charClassWidget)(intPtr(C.int(C.dword_5d4594_1307784))).Class)
	if (*toggleFlagWidget)(intPtr(C.int(C.dword_5d4594_1308136))).Flags&8 != 0 {
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(*memmap.PtrPtr(0x973A20, 16+4*cls)), int(x), int(y))
	} else {
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(*memmap.PtrPtr(0x973A20, 24+4*cls)), int(x), int(y))
	}
	setClothBase := func(cl *clothClass258) {
		for i := 0; i < 6; i++ {
			nox_draw_setMaterial_4340A0(i+1, int(cl.Base[i][0]), int(cl.Base[i][1]), int(cl.Base[i][2]))
		}
	}
	for _, k := range []uintptr{0, 2, 10} {
		switch k {
		case 0:
			cl := (*clothClass258)(C.dword_5d4594_1308164)
			setClothBase(cl)
			nox_draw_setMaterial_4341D0(int(cl.ModMat[1]), gridColor(C.dword_5d4594_1308128))
			nox_draw_setMaterial_4341D0(int(cl.ModMat[0]), gridColor(C.dword_5d4594_1308132))
		case 2:
			cl := (*clothClass258)(C.dword_5d4594_1308156)
			setClothBase(cl)
			nox_draw_setMaterial_4341D0(int(cl.ModMat[1]), gridColor(C.dword_5d4594_1308116))
		case 10:
			cl := (*clothClass258)(C.dword_5d4594_1308160)
			setClothBase(cl)
			nox_draw_setMaterial_4341D0(int(cl.ModMat[1]), gridColor(C.dword_5d4594_1308120))
			nox_draw_setMaterial_4341D0(int(cl.ModMat[2]), gridColor(C.dword_5d4594_1308124))
		}
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(*memmap.PtrPtr(0x973A20, 32+104*cls+4*k)), int(x), int(y))
	}
	return 1
}
