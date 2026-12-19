package legacy

/*
#include "defs.h"
extern nox_window_yyy nox_windows_arr_1093036[7];
extern uint32_t dword_5d4594_1090280;
extern uint32_t dword_5d4594_1090284;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the colors of the bars of the health and the mana, and of the materials of the
// projectiles and of the clothes, ported to Go. They keep their C names and signatures, for the C
// code that calls them.

//export nox_xxx_guiHealthManaColorInit_470B00
func nox_xxx_guiHealthManaColorInit_470B00() *C.uchar {
	// The colors of the bars of the health (at 1090284 and 1090280, and at 1091964 and 1092992),
	// of the windows of the bars (of 7, but 2 and 3), and the values of the bars (of 64, of 24
	// bytes, at 1093196 and 1094732) cleared. Its result is the end of the values (of no use to its
	// caller).
	C.dword_5d4594_1090284 = nox_color_rgb_4344A0(255, 0, 0)
	C.dword_5d4594_1090280 = nox_color_rgb_4344A0(100, 0, 0)
	*memmap.PtrUint32(0x5D4594, 1091964) = uint32(nox_color_rgb_4344A0(0, 255, 0))
	*memmap.PtrUint32(0x5D4594, 1092992) = uint32(nox_color_rgb_4344A0(0, 100, 0))
	arr := &C.nox_windows_arr_1093036
	arr[0].color_1 = C.dword_5d4594_1090284
	arr[0].color_2 = C.dword_5d4594_1090280
	for _, w := range []struct{ i, r1, b1, r2, b2 int }{
		{1, 0, 255, 0, 100},
		{4, 240, 240, 50, 50},
		{5, 255, 255, 50, 50},
		{6, 255, 255, 50, 50},
	} {
		arr[w.i].color_1 = nox_color_rgb_4344A0(w.r1, 0, w.b1)
		arr[w.i].color_2 = nox_color_rgb_4344A0(w.r2, 0, w.b2)
	}
	for off := uintptr(1094732); off < 1096268; off += 24 {
		*memmap.PtrUint32(0x5D4594, off-1536) = 0
		*memmap.PtrUint32(0x5D4594, off) = 0
	}
	return (*C.uchar)(memmap.PtrOff(0x5D4594, 1096268))
}

// setClassMaterials sets the materials 1 to 6 of the colors of the class c (of 3 bytes each, at
// 15). Its result is c of its low byte of the last red (as the C code leaves it).
func setClassMaterials(c unsafe.Pointer) uint32 {
	v := uint32(uintptr(c))
	for i := 0; i < 6; i++ {
		r := (*[36]uint8)(c)[15+3*i]
		nox_draw_setMaterial_4340A0(1+i, int(r), int((*[36]uint8)(c)[16+3*i]), int((*[36]uint8)(c)[17+3*i]))
		v = lowByte(v, r)
	}
	return v
}

// setDrawableMaterials sets the materials of the class c of the drawable dr (from c), and the
// materials (at 36 of c, of 4) of the colors of the things of dr (at 432, at 24 of each, or none).
// Its result is the last thing of its low byte of its red, or 0 (as the C code leaves it).
func setDrawableMaterials(dr *nox_drawable, c unsafe.Pointer) *C.uint32_t {
	if c == nil {
		return nil
	}
	setClassMaterials(c)
	p := unsafe.Pointer(dr)
	var v uint32
	for i := 0; i < 4; i++ {
		th := (*[112]unsafe.Pointer)(p)[108+i]
		v = uint32(uintptr(th))
		if th != nil {
			r := (*[27]uint8)(th)[24]
			nox_draw_setMaterial_4340A0(int(int32((*[16]uint32)(c)[9+i])), int(r), int((*[27]uint8)(th)[25]), int((*[27]uint8)(th)[26]))
			v = lowByte(v, r)
		}
	}
	return (*C.uint32_t)(unsafe.Pointer(uintptr(v)))
}

//export sub_4B9650
func sub_4B9650(a1 C.int) *C.uint32_t {
	c := nox_xxx_getProjectileClassById_413250(int32(a1))
	if c == nil {
		return nil
	}
	return (*C.uint32_t)(unsafe.Pointer(uintptr(setClassMaterials(c))))
}

//export sub_4B95D0
func sub_4B95D0(dr *nox_drawable) *C.uint32_t {
	return setDrawableMaterials(dr, nox_xxx_getProjectileClassById_413250(int32((*[28]uint32)(unsafe.Pointer(dr))[27])))
}

//export sub_4B96F0
func sub_4B96F0(dr *nox_drawable) *C.uint32_t {
	return setDrawableMaterials(dr, nox_xxx_equipClothFindDefByTT_413270(int32((*[28]uint32)(unsafe.Pointer(dr))[27])))
}
