package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the clears of the grid of the sprites of the scrolls, the moves of the sprites of
// the effects of the spirals and of the lines to their targets, and the removes of the items of
// the lists of the inventory, ported to Go. They keep their C names and signatures, for the C code
// that calls them.

func sub_478F10() *uint32 {
	// Clears the grid of the sprites of the scrolls (of 6 rows of 10 cells of 140 bytes, at
	// 1098636), deleting the sprites of its cells (at 0), and its scroll (dword_5d4594_1107036).
	// It is the end of the first row (at 1100036).
	for off := uintptr(1098636); off < 1100036; off += 140 {
		for i := uintptr(0); i < 6; i++ {
			p := memmap.PtrOff(0x5D4594, off+1400*i)
			if dr := unsafe.Pointer(uintptr(AsDrawableP(p).Field_0)); dr != nil {
				nox_xxx_spriteDelete_45A4B0((*nox_drawable)(dr))
			}
			AsDrawableP(p).Field_0 = 0
			AsDrawableP(p).Field_1 = 0
			type slot233 struct {
				Dr      unsafe.Pointer // 0
				Field4  uint32         // 4
				Data    [0x80]byte     // 8..135
				Field34 uint32         // 136
			}
			sl := (*slot233)(p)
			clear(sl.Data[:])
			AsDrawableP(p).LightFlags = 0
		}
	}
	dword_5d4594_1107036 = 0
	return (*uint32)(memmap.PtrOff(0x5D4594, 1100036))
}

// abs32 is the absolute value of v, of no overflow: the C code compares abs(v) < n as -n < v < n
// (of none for INT_MIN).
func abs32(v int32) int64 {
	if v < 0 {
		return -int64(v)
	}
	return int64(v)
}

func sub_4CA720(a1, a2 int32) int32 {
	// Moves the drawable a2 of an effect on a spiral (of the table of the points of the circles at
	// 192088 of 0x587000, of 16 times the cosines and the sines) to its center (at 432), of its
	// radius (at 440, signed) shrinking to none in 60 frames (from the start at 316), and of its
	// angle (at 442, of 256 by turn) turning by a half turn in the 60 frames (of the direction at
	// 443). Deletes it (and is 0) at the end of the 60 frames, or at less than 10 of its center (of
	// both coordinates), else is 1.
	p := intPtr(a2)
	v2 := int32(gameFrame() - AsDrawableP(p).AnimStart)
	var v3 int32
	if v2 < 60 {
		v3 = int32(drawableEffectWords((*client.Drawable)(p))[0])
	}
	if v2 >= 60 || abs32(int32(uint32(AsDrawableP(p).PosVec.X)-uint32(uint16(v3)))) < 10 &&
		abs32(int32(uint32(AsDrawableP(p).PosVec.Y)-uint32(drawableEffectWords((*client.Drawable)(p))[1]))) < 10 {
		nox_xxx_spriteDeleteStatic_45A4E0_drawable((*nox_drawable)(p))
		return 0
	}
	r := int32(int16(drawableEffectWords((*client.Drawable)(p))[4]))
	v4 := r - v2*r/60
	v5 := (v2 << 8) / 120
	var v6 int32
	if drawableEffectBytes((*client.Drawable)(p))[11] != 0 {
		v6 = v5 + int32(drawableEffectBytes((*client.Drawable)(p))[10])
	} else {
		v6 = int32(drawableEffectBytes((*client.Drawable)(p))[10]) - v5
	}
	if v6 < 0 {
		v6 += int32(uint32(255-v6) >> 8 << 8)
	}
	if v6 >= 256 {
		v6 -= int32(256 * (uint32(v6) >> 8))
	}
	v7 := v4 * memmap.Int32(0x587000, uintptr(192088+8*v6))
	v8 := int32(drawableEffectWords((*client.Drawable)(p))[1]) + v4*memmap.Int32(0x587000, uintptr(192092+8*v6))/16
	nox_xxx_updateSpritePosition_49AA90((*nox_drawable)(p), int(v3+v7/16), int(v8))
	AsDrawableP(p).Field_8 = uint32(v3 + v7/16)
	AsDrawableP(p).Field_9 = uint32(v8)
	return 1
}

func sub_4CA650(a1, a2 int32) int32 {
	// Moves the drawable a2 to its target (at 432), of its speed (at 443) along the line to it (of
	// the steps of the speed over its distance, plus one). Deletes it (and is 0) at a distance of
	// 9 at most, or past the target, else is 1.
	p := intPtr(a2)
	v4 := int32(uint32(drawableEffectWords((*client.Drawable)(p))[1]) - uint32(AsDrawableP(p).PosVec.Y))
	v5 := int32(uint32(drawableEffectWords((*client.Drawable)(p))[0]) - uint32(AsDrawableP(p).PosVec.X))
	v7 := int32(sub_48C6B0(int32(v5), int32(v4))) + 1
	v8 := int32(drawableEffectBytes((*client.Drawable)(p))[11])
	v9 := int32(uint32(AsDrawableP(p).PosVec.X))
	v11 := int32(uint32(AsDrawableP(p).PosVec.Y))
	v16 := v9 + v5*v8/v7
	v12 := int32(drawableEffectWords((*client.Drawable)(p))[0])
	v14 := v11 + v4*v8/v7
	if v7 <= 10 || (v9-v12)*(v16-v12)+(v11-int32(drawableEffectWords((*client.Drawable)(p))[1]))*(v14-int32(drawableEffectWords((*client.Drawable)(p))[1])) < 0 {
		nox_xxx_spriteDeleteStatic_45A4E0_drawable((*nox_drawable)(p))
		return 0
	}
	nox_xxx_updateSpritePosition_49AA90((*nox_drawable)(p), int(v16), int(v14))
	return 1
}

func sub_461F90(a1 int32) int32 {
	// Removes the first drawable of the id a1 (at 128) out of its list of the inventory (of the 9
	// lists of array_5D4594_1049872, by 368 and 372), hiding the windows of the bars of the
	// weapons (of sub_470D70) for a stack (of the flag 0x1000 at 112), and the quivers (of the
	// bit 2) and the fan chakrams (of the bit 128) of the weapons of its type (at 108). It is the
	// drawable, or 0.
	arr := &array_5D4594_1049872
	for i := range arr {
		for v3 := intPtr(int32(arr[i])); v3 != nil; v3 = unsafe.Pointer(AsDrawableP(v3).NextPtr) {
			if AsDrawableP(v3).NetCode32 != uint32(a1) {
				continue
			}
			type drawableLinks233 struct {
				_    [368]byte
				Next uint32 // 92, 368
				Prev uint32 // 93, 372
			}
			if v5 := unsafe.Pointer(AsDrawableP(v3).Field_93); v5 != nil {
				(*drawableLinks233)(v5).Next = uint32(uintptr(unsafe.Pointer(AsDrawableP(v3).NextPtr)))
			} else {
				arr[i] = uint32(uint32(uintptr(unsafe.Pointer(AsDrawableP(v3).NextPtr))))
			}
			if v6 := unsafe.Pointer(AsDrawableP(v3).NextPtr); v6 != nil {
				(*drawableLinks233)(v6).Prev = uint32(uintptr(unsafe.Pointer(AsDrawableP(v3).Field_93)))
			}
			if uint32(AsDrawableP(v3).ObjClass)&0x1000 != 0 || nox_xxx_ammoCheck_415880(int(int32(AsDrawableP(v3).TypeIDVal))) == 2 ||
				nox_xxx_ammoCheck_415880(int(int32(AsDrawableP(v3).TypeIDVal))) == 128 {
				sub_470D70()
			}
			return int32(uintptr(v3))
		}
	}
	return 0
}
