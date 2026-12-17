package legacy

/*
#include "client__draw__glowdraw.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the updates of the drawables of the wakes of the teleports, the trails of the
// sparkles, the tails of the magic and of the magic missiles, and the sources of the vortexes (of
// the sprites they spawn), ported to Go. They keep their C names and signatures, for the C code
// that calls them.

// cachedSpriteType caches at off of 0x5D4594 the type of sprites of the name, when none is cached
// (of 0).
func cachedSpriteType(off uintptr, name string) {
	if memmap.Uint32(0x5D4594, off) == 0 {
		*memmap.PtrUint32(0x5D4594, off) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr(name)))
	}
}

//export nox_xxx_updDrawTeleportWake_4CD8D0
func nox_xxx_updDrawTeleportWake_4CD8D0(a1, a2 C.int) C.int {
	// Spawns a blue spark (of the type cached at 1522980) at 5 at most of the position of the
	// drawable a2, of its position (at 432, of 12 bits of fraction) and random direction (at 299),
	// speed (at 440), time of the end (at 448, from the frame at 444) and height (at 296), of no
	// z (at 104).
	const file = "C:\\NoxPost\\src\\client\\Drawable\\Update\\telwake.c"
	cachedSpriteType(1522980, "BlueSpark")
	p := intPtr(a2)
	v2 := int32(ldU32(p, 12)) + int32(nox_common_randomIntMinMax_415FF0(-5, 5, internCStr(file), 32))
	v3 := int32(nox_common_randomIntMinMax_415FF0(-5, 5, internCStr(file), 33))
	dr := nox_xxx_spriteLoadAdd_45A360_drawable(int(memmap.Int32(0x5D4594, 1522980)), int(v2), int(int32(ldU32(p, 16))+v3))
	if dr != nil {
		q := unsafe.Pointer(dr)
		stU32(q, 432, ldU32(q, 12)<<12)
		stU32(q, 436, ldU32(q, 16)<<12)
		stU8(q, 299, uint8(nox_common_randomIntMinMax_415FF0(0, 255, internCStr(file), 43)))
		stU32(q, 440, uint32(nox_common_randomIntMinMax_415FF0(1, 100, internCStr(file), 46)))
		stU32(q, 448, gameFrame()+uint32(nox_common_randomIntMinMax_415FF0(10, 32, internCStr(file), 49)))
		stU32(q, 444, gameFrame())
		stU16(q, 104, 0)
		stU8(q, 296, uint8(nox_common_randomIntMinMax_415FF0(3, 8, internCStr(file), 55)))
		nox_xxx_sprite_45A110_drawable(dr)
	}
	return 1
}

//export nox_xxx_updDrawSparkleTrail_4CDBF0
func nox_xxx_updDrawSparkleTrail_4CDBF0(a1 C.int, a2 *C.uint32_t) C.int {
	// Spawns 5 blue sparks (of the type cached at 1522996) along the move of the drawable a2 (from
	// its previous position at 32, of the signed divisions by 5, of random offsets of 3 at most),
	// of the draw of the pixie dust, of an orange light, of their positions (at 432, of 12 bits of
	// fraction), of no direction (at 299) nor speed (at 440), of a time of the end (at 448, from
	// the frame at 444), of the z of the drawable (at 104 and 106), and of no height (at 296).
	const file = "C:\\NoxPost\\src\\Client\\Drawable\\Update\\sparklup.c"
	p := unsafe.Pointer(a2)
	v10 := int32(ldU32(p, 12) - ldU32(p, 32))
	v11 := int32(ldU32(p, 16) - ldU32(p, 36))
	cachedSpriteType(1522996, "BlueSpark")
	var v8, v12 int32
	for i := 0; i < 5; i++ {
		v3 := int32(ldU32(p, 32)) + v12/5 + int32(nox_common_randomIntMinMax_415FF0(-3, 3, internCStr(file), 28))
		v4 := int32(ldU32(p, 36)) + int32(nox_common_randomIntMinMax_415FF0(-3, 3, internCStr(file), 29)) + v8/5
		if dr := nox_xxx_spriteLoadAdd_45A360_drawable(int(memmap.Int32(0x5D4594, 1522996)), int(v3), int(v4)); dr != nil {
			q := unsafe.Pointer(dr)
			stU32(q, 300, uint32(uintptr(unsafe.Pointer(C.nox_thing_pixie_dust_draw))))
			nox_xxx_spriteChangeLightColor_484BE0((*C.uint32_t)(unsafe.Pointer(&asDrawable(dr).LightFlags)), 255, 200, 75)
			stU32(q, 432, uint32(v3<<12))
			stU32(q, 436, uint32(v4<<12))
			stU8(q, 299, 0)
			stU32(q, 440, 0)
			stU32(q, 448, gameFrame()+uint32(nox_common_randomIntMinMax_415FF0(2, 10, internCStr(file), 51)))
			stU32(q, 444, gameFrame())
			stU16(q, 104, ldU16(p, 104))
			stU16(q, 106, ldU16(p, 106))
			stU8(q, 296, 0)
			nox_xxx_sprite_45A110_drawable(dr)
		}
		v12 += v10
		v8 += v11
	}
	return 1
}

//export nox_xxx_updDrawMagic_4CDD80
func nox_xxx_updDrawMagic_4CDD80(a1 C.int, a2 *C.uint32_t) {
	// Spawns a link of the tail of the magic (of the type cached at 1523000) from the end of the
	// tail of the drawable a2 (at 432) to its position, which becomes the end of the tail, when
	// they are apart of more than 200 (of the unsigned square of the distance), decaying after a
	// second (of the frames). Then spawns 4 blue sparks (of the type cached at 1523004) along the
	// move of the drawable (from its previous position at 32, of the signed divisions by 4, of
	// random offsets of 8 at most), of the draw of the sparkles of the magic, of a blue light, of
	// the position of the drawable (at 432, of 12 bits of fraction), of no direction (at 299) nor
	// speed (at 440), of a time of the end (at 448, from the frame at 444), of the z of the
	// drawable (at 104 and 106), and of no height (at 296).
	const file = "C:\\NoxPost\\src\\Client\\Drawable\\Update\\mtailup.c"
	p := unsafe.Pointer(a2)
	v3 := int32(ldU32(p, 12) - ldU32(p, 432))
	dy := ldU32(p, 16) - ldU32(p, 436)
	if uint32(v3*v3)+dy*dy > 200 {
		v4 := memmap.Uint32(0x5D4594, 1523000)
		if v4 == 0 {
			v4 = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("MagicTailLink")))
			*memmap.PtrUint32(0x5D4594, 1523000) = v4
		}
		v5 := nox_xxx_spriteLoadAdd_45A360_drawable(int(int32(v4)), int(int32(ldU32(p, 432))), int(int32(ldU32(p, 436))))
		q := unsafe.Pointer(v5)
		stU32(q, 432, ldU32(p, 12))
		stU32(q, 436, ldU32(p, 16))
		nox_xxx_sprite_45A110_drawable(v5)
		stU32(p, 432, ldU32(p, 12))
		stU32(p, 436, ldU32(p, 16))
		nox_xxx_spriteTransparentDecay_49B950(v5, int(int32(gameFPS())))
	}
	v13 := int32(ldU32(p, 12) - ldU32(p, 32))
	v14 := int32(ldU32(p, 16) - ldU32(p, 36))
	cachedSpriteType(1523004, "BlueSpark")
	var v6, v7 int32
	for i := 0; i < 4; i++ {
		v8 := int32(ldU32(p, 32)) + v7/4 + int32(nox_common_randomIntMinMax_415FF0(-8, 8, internCStr(file), 66))
		v9 := int32(nox_common_randomIntMinMax_415FF0(-8, 8, internCStr(file), 68))
		if dr := nox_xxx_spriteLoadAdd_45A360_drawable(int(memmap.Int32(0x5D4594, 1523004)), int(v8), int(int32(ldU32(p, 36))+v6/4+v9)); dr != nil {
			q := unsafe.Pointer(dr)
			stU32(q, 300, uint32(uintptr(unsafe.Pointer(C.nox_thing_magic_sparkle_draw))))
			nox_xxx_spriteChangeLightColor_484BE0((*C.uint32_t)(unsafe.Pointer(&asDrawable(dr).LightFlags)), 128, 128, 255)
			stU32(q, 432, ldU32(p, 12)<<12)
			stU32(q, 436, ldU32(p, 16)<<12)
			stU8(q, 299, 0)
			stU32(q, 440, 0)
			stU32(q, 448, gameFrame()+uint32(nox_common_randomIntMinMax_415FF0(10, 20, internCStr(file), 90)))
			stU32(q, 444, gameFrame())
			stU16(q, 104, ldU16(p, 104))
			stU16(q, 106, ldU16(p, 106))
			stU8(q, 296, 0)
			nox_xxx_sprite_45A110_drawable(dr)
		}
		v7 += v13
		v6 += v14
	}
}

//export nox_xxx_updDrawMagicMissile_4CD9E0
func nox_xxx_updDrawMagicMissile_4CD9E0(a1 C.int, a2 *C.uint32_t) C.int {
	// Spawns sparks (of the type cached at 1522984, of the count at 190108 of 0x587000: of none for
	// 0, of one for a negative count) at random points of the move of the drawable a2 (from its
	// previous position at 32, of the signed divisions by 100 of random percents), of their
	// positions (at 432, of 12 bits of fraction), random directions (at 299), no speed (at 440),
	// times of the end (at 448, from the frame at 444), a z of 20 (at 104) and random heights (at
	// 296). Then spawns a link of the tail of the magic missile (of the type cached at 1522992)
	// from the end of the tail of the drawable (at 432) to its position, which becomes the end of
	// the tail, when they are apart of more than 200 (of the unsigned square of the distance),
	// decaying after a third of a second (of the frames).
	const file = "C:\\NoxPost\\src\\Client\\Drawable\\Update\\mmislup.c"
	if memmap.Uint32(0x5D4594, 1522984) == 0 {
		*memmap.PtrUint32(0x5D4594, 1522984) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("Spark")))
		*memmap.PtrUint32(0x5D4594, 1522988) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("Puff")))
		*memmap.PtrUint32(0x5D4594, 1522992) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("MagicMissileTailLink")))
	}
	p := unsafe.Pointer(a2)
	v3 := int32(ldU32(p, 12) - ldU32(p, 32))
	v15 := int32(ldU32(p, 16) - ldU32(p, 36))
	if memmap.Uint32(0x587000, 190108) > 0 {
		for v16 := int32(0); ; {
			v4 := int32(ldU32(p, 32))
			v5 := int32(ldU32(p, 36))
			v6 := v3*int32(nox_common_randomIntMinMax_415FF0(0, 100, internCStr(file), 40))/100 + v4
			v8 := v15*int32(nox_common_randomIntMinMax_415FF0(0, 100, internCStr(file), 41))/100 + v5
			if dr := nox_xxx_spriteLoadAdd_45A360_drawable(int(memmap.Int32(0x5D4594, 1522984)), int(v6), int(v8)); dr != nil {
				q := unsafe.Pointer(dr)
				stU32(q, 432, uint32(v6<<12))
				stU32(q, 436, uint32(v8<<12))
				stU8(q, 299, uint8(nox_common_randomIntMinMax_415FF0(0, 255, internCStr(file), 52)))
				stU32(q, 440, 0)
				stU32(q, 448, gameFrame()+uint32(nox_common_randomIntMinMax_415FF0(3, 10, internCStr(file), 59)))
				stU32(q, 444, gameFrame())
				stU16(q, 104, 20)
				stU8(q, 296, uint8(nox_common_randomIntMinMax_415FF0(0, 6, internCStr(file), 65)))
				nox_xxx_sprite_45A110_drawable(dr)
			}
			v16++
			if v16 >= memmap.Int32(0x587000, 190108) {
				break
			}
		}
	}
	v11 := ldU32(p, 432)
	dx, dy := ldU32(p, 12)-v11, ldU32(p, 16)-ldU32(p, 436)
	if dx*dx+dy*dy > 200 {
		v12 := nox_xxx_spriteLoadAdd_45A360_drawable(int(memmap.Int32(0x5D4594, 1522992)), int(int32(v11)), int(int32(ldU32(p, 436))))
		q := unsafe.Pointer(v12)
		stU32(q, 432, ldU32(p, 12))
		stU32(q, 436, ldU32(p, 16))
		nox_xxx_sprite_45A110_drawable(v12)
		stU32(p, 432, ldU32(p, 12))
		stU32(p, 436, ldU32(p, 16))
		nox_xxx_spriteTransparentDecay_49B950(v12, int(gameFPS()/3))
	}
	return 1
}

//export nox_xxx_updDrawVortexSource_4CC950
func nox_xxx_updDrawVortexSource_4CC950(a1, a2 C.int) C.int {
	// Spawns a white orb of the vortex (of the type cached at 1522952, and its colors at 1522944
	// and 1522948) at 50 of the drawable a2 in a random direction (of the table of the circles at
	// 192088 of 0x587000, of 16 per unit, of the signed divisions), of the direction (at 448), a
	// random turn (at 449, of 2 or 3, negated at random), 1 (at 451), a distance of 50 (at 450),
	// the center (at 440) and the colors (at 432 and 436), into the list of the destroys out of
	// sight. It clears the z of the drawable a2 (at 104) instead of that of the orb.
	const file = "C:\\NoxPost\\src\\client\\Drawable\\Update\\VortexUp.c"
	if memmap.Uint32(0x5D4594, 1522952) == 0 {
		*memmap.PtrUint32(0x5D4594, 1522952) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("WhiteVortexOrb")))
		*memmap.PtrUint32(0x5D4594, 1522944) = uint32(nox_color_rgb_4344A0(200, 200, 200))
		*memmap.PtrUint32(0x5D4594, 1522948) = uint32(nox_color_rgb_4344A0(255, 255, 255))
	}
	v2 := memmap.Uint32(0x5D4594, 1522944)
	v3 := memmap.Int32(0x5D4594, 1522952)
	v9 := memmap.Uint32(0x5D4594, 1522948)
	v4 := nox_common_randomIntMinMax_415FF0(0, 255, internCStr(file), 54)
	p := intPtr(a2)
	x := int32(ldU32(p, 12)) + 50*memmap.Int32(0x587000, uintptr(192088+8*v4))/16
	y := int32(ldU32(p, 16)) + 50*memmap.Int32(0x587000, uintptr(192092+8*v4))/16
	if dr := nox_xxx_spriteLoadAdd_45A360_drawable(int(v3), int(x), int(y)); dr != nil {
		q := unsafe.Pointer(dr)
		stU8(q, 448, uint8(v4))
		stU16(p, 104, 0)
		stU8(q, 449, uint8(nox_common_randomIntMinMax_415FF0(2, 3, internCStr(file), 74)))
		if nox_common_randomIntMinMax_415FF0(0, 100, internCStr(file), 75) > 50 {
			stU8(q, 449, -ldU8(q, 449))
		}
		stU8(q, 451, 1)
		stU8(q, 450, 50)
		stU32(q, 440, ldU32(p, 12))
		stU32(q, 444, ldU32(p, 16))
		stU32(q, 432, v2)
		stU32(q, 436, v9)
		nox_xxx_sprite_45A110_drawable(dr)
		nox_xxx_spriteToSightDestroyList_49BAB0_drawable(dr)
	}
	return 1
}
