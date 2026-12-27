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
	"github.com/opennox/opennox/v1/server"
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
	dword_5d4594_1090284 = C.uint32_t(nox_color_rgb_4344A0(255, 0, 0))
	dword_5d4594_1090280 = C.uint32_t(nox_color_rgb_4344A0(100, 0, 0))
	*memmap.PtrUint32(0x5D4594, 1091964) = nox_color_rgb_4344A0(0, 255, 0)
	*memmap.PtrUint32(0x5D4594, 1092992) = nox_color_rgb_4344A0(0, 100, 0)
	arr := &nox_windows_arr_1093036
	arr[0].color_1 = dword_5d4594_1090284
	arr[0].color_2 = dword_5d4594_1090280
	for _, w := range []struct{ i, r1, b1, r2, b2 int }{
		{1, 0, 255, 0, 100},
		{4, 240, 240, 50, 50},
		{5, 255, 255, 50, 50},
		{6, 255, 255, 50, 50},
	} {
		arr[w.i].color_1 = C.uint32_t(nox_color_rgb_4344A0(w.r1, 0, w.b1))
		arr[w.i].color_2 = C.uint32_t(nox_color_rgb_4344A0(w.r2, 0, w.b2))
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
	mod := (*server.Modifier)(c)
	v := uint32(uintptr(c))
	for i := 0; i < 6; i++ {
		col := mod.Colors12[1+i]
		nox_draw_setMaterial_4340A0(1+i, int(col.R), int(col.G), int(col.B))
		v = lowByte(v, col.R)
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
	mod := (*server.Modifier)(c)
	slots := [4]int32{mod.Effectiveness36, mod.Material40, mod.PriEnchant44, mod.SecEnchant48}
	mods := (*server.ModifierInitData)(unsafe.Pointer(&AsDrawableP(unsafe.Pointer(dr)).Union)).Modifiers
	var v uint32
	for i, th := range mods {
		v = uint32(uintptr(unsafe.Pointer(th)))
		if th != nil {
			col := th.Color24
			nox_draw_setMaterial_4340A0(int(slots[i]), int(col.R), int(col.G), int(col.B))
			v = lowByte(v, col.R)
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
	return setDrawableMaterials(dr, nox_xxx_getProjectileClassById_413250(int32(AsDrawableP(unsafe.Pointer(dr)).TypeIDVal)))
}

//export sub_4B96F0
func sub_4B96F0(dr *nox_drawable) *C.uint32_t {
	return setDrawableMaterials(dr, nox_xxx_equipClothFindDefByTT_413270(int32(AsDrawableP(unsafe.Pointer(dr)).TypeIDVal)))
}
