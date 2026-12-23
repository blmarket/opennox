package legacy

/*
#include <stdint.h>
extern uint32_t dword_8531A0_2576;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the images of the keys of the classes, the types of the spherical shields and of
// the sparks of the lightnings (and their colors), the images of the selection of the colors, and
// the checks of the glyphs of the hovers, ported to Go. They keep their C names and signatures,
// for the C code that calls them.

// loadImgAt loads the image of the name at off of 0x587000 (of any).
func loadImgAt(off uintptr) uint32 {
	return uint32(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970((*C.char)(*memmap.PtrPtr(0x587000, off))))))
}

//export sub_413420
func sub_413420(a1 C.char) C.int {
	// The image of the key a1 in the table of the keys of the classes (of 6, of 20 bytes at 27332
	// of 0x587000: of their keys at 0, names at 4 and images at 8, loaded once, of the flag at
	// 251624), or 0. The keys are unsigned bytes, compared to a1 signed (as the C code does).
	if memmap.Uint32(0x5D4594, 251624) == 0 {
		for off := uintptr(27340); off < 27460; off += 20 {
			*memmap.PtrUint32(0x587000, off) = loadImgAt(off - 4)
		}
		*memmap.PtrUint32(0x5D4594, 251624) = 1
	}
	for i := uintptr(0); i < 6; i++ {
		if C.int(memmap.Uint8(0x587000, 27332+20*i)) == C.int(a1) {
			return C.int(memmap.Int32(0x587000, 27340+20*i))
		}
	}
	return 0
}

//export nox_xxx_spriteShieldLoad_4B7F90
func nox_xxx_spriteShieldLoad_4B7F90() C.int {
	// The types of the spherical shields (of the 8 directions, at 1313748 to 1313780, but the
	// middle one at 1313764, of none), loaded (of the flag at 1313784).
	var res int
	for i, dir := range []string{"NW", "N", "NE", "W", "", "E", "SW", "S", "SE"} {
		if dir == "" {
			continue
		}
		res = nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("SphericalShield" + dir))
		*memmap.PtrUint32(0x5D4594, 1313748+4*uintptr(i)) = uint32(res)
	}
	*memmap.PtrUint32(0x5D4594, 1313764) = 0
	*memmap.PtrUint32(0x5D4594, 1313784) = 1
	return C.int(res)
}

//export nox_xxx_prepareLightningEffects_4BAB30
func nox_xxx_prepareLightningEffects_4BAB30() C.int {
	// The colors of the lightnings, and the types of their sparks (blue, yellow and green, at
	// 1316520).
	for _, c := range []struct {
		off     uintptr
		r, g, b int
	}{
		{1316464, 255, 255, 255},
		{1316488, 128, 128, 255},
		{1316424, 128, 128, 255},
		{1316428, 64, 64, 255},
		{1316516, 200, 200, 255},
		{1316512, 128, 128, 255},
		{1316496, 255, 255, 255},
		{1316468, 255, 255, 0},
		{1316460, 30, 160, 30},
		{1316444, 60, 140, 60},
		{1316504, 40, 225, 40},
		{1316480, 150, 220, 150},
	} {
		*memmap.PtrUint32(0x5D4594, c.off) = uint32(nox_color_rgb_4344A0(c.r, c.g, c.b))
	}
	var res int
	for i, name := range []string{"BlueSpark", "YellowSpark", "GreenSpark"} {
		res = nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr(name))
		*memmap.PtrUint32(0x5D4594, 1316520+4*uintptr(i)) = uint32(res)
	}
	return C.int(res)
}

//export sub_4BFAD0
func sub_4BFAD0() C.int {
	// The images of the selection of the colors (of their names in the tables at 180960 of
	// 0x587000, at 16 of 0x973A20: of 2 sets, of their 26 and 27 images each, at 32 and 256), and
	// the image of the top of the cloak (at 1319052).
	var v0, v1 uintptr
	for i := uintptr(0); i < 8; i += 4 {
		v3 := loadImgAt(180960 + i)
		v4 := (*C.char)(*memmap.PtrPtr(0x587000, 180968+i))
		*memmap.PtrUint32(0x973A20, 16+i) = v3
		*memmap.PtrUint32(0x973A20, 24+i) = uint32(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970(v4))))
		for k := 0; k < 26; k++ {
			*memmap.PtrUint32(0x973A20, 32+v1) = loadImgAt(180976 + v1)
			v1 += 4
		}
		for k := 0; k < 27; k++ {
			*memmap.PtrUint32(0x973A20, 256+v0) = loadImgAt(181184 + v0)
			v0 += 4
		}
	}
	*memmap.PtrUint32(0x5D4594, 1319052) = uint32(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970(internCStr("MaleMedievalCloakTop")))))
	return 1
}

//export nox_xxx_client_57B400
func nox_xxx_client_57B400(a1 C.int) C.int {
	// Whether the drawable a1 can be hovered, of a player (at dword_8531A0_2576): of a type (at
	// 108) other than the glyphs (found once, at 2523876), or of the byte at 2251 of the player of
	// 1.
	v1 := memmap.Uint32(0x5D4594, 2523876)
	if v1 == 0 {
		v1 = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("Glyph")))
		*memmap.PtrUint32(0x5D4594, 2523876) = v1
	}
	if C.dword_8531A0_2576 == 0 {
		return 0
	}
	pl := intPtr(C.int(C.dword_8531A0_2576))
	if AsDrawableP(intPtr(a1)).TypeIDVal != v1 || uint8(AsPlayerP(pl).PlayerClass()) == 1 {
		return 1
	}
	return 0
}
