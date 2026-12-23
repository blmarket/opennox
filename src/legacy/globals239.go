package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_1522956;
int sub_4CA720(int a1, int a2);
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the spawns of the sprites of the orbs and of the arcs, of the points and of the
// energy bolts, and of the updates of the drawables of the charges of the death balls and of the
// mana bombs, ported to Go. They keep their C names and signatures, for the C code that calls
// them.

//export sub_499490
func sub_499490(a1 C.int, a2 *C.uint16_t, a3, a4 C.int, a5, a6 C.char) {
	// Spawns an orb of the type a1 at the point at 4 of a2 (of unsigned words) moved of (a3, a4),
	// of the point at 0 of a2 (at 432 and 434), of a5 (at 443), of a random byte of 3 to 10 (at
	// 444), and of a6 (at 445 and 446).
	const file = "C:\\NoxPost\\src\\client\\Draw\\Fx.c"
	p := (*orbEndpoints)(unsafe.Pointer(a2))
	dr := nox_xxx_spriteLoadAdd_45A360_drawable(int(a1), int(a3+C.int(p.X)), int(a4+C.int(p.Y)))
	if dr == nil {
		return
	}
	q := unsafe.Pointer(dr)
	drawableEffectWords(q)[0] = p.TargetX
	drawableEffectWords(q)[1] = p.TargetY
	drawableEffectBytes(q)[11] = uint8(a5)
	drawableEffectBytes(q)[12] = uint8(nox_common_randomIntMinMax_415FF0(3, 10, internCStr(file), 138))
	drawableEffectBytes(q)[14] = uint8(a6)
	drawableEffectBytes(q)[13] = uint8(a6)
	nox_xxx_sprite_45A110_drawable(dr)
}

//export sub_499520
func sub_499520(a1 C.int, a2 *C.short, a3 C.short, a4, a5 C.char) {
	// Spawns an arc of the type a1 at the point at 4 of a2 (of signed words), of the point at 0 of
	// a2 (at 432 and 434), of its own point (at 436 and 438), of a3 (of its low byte at 442, and
	// at 508), of the distance between the points (at 440: of the squares of 32 bits that wrap,
	// and of 0 for negative sums, of the NaN of their roots that the C code converts), of a4 (at
	// 443), of a random byte of 3 to 10 (at 444), of a5 (at 445 and 446), and of the update
	// sub_4CA720 (at 464).
	const file = "C:\\NoxPost\\src\\client\\Draw\\Fx.c"
	ep := (*orbEndpoints)(unsafe.Pointer(a2))
	x := int32(int16(ep.X))
	y := int32(int16(ep.Y))
	dr := nox_xxx_spriteLoadAdd_45A360_drawable(int(a1), int(x), int(y))
	if dr == nil {
		return
	}
	q := unsafe.Pointer(dr)
	drawableEffectWords(q)[0] = ep.TargetX
	drawableEffectWords(q)[1] = ep.TargetY
	drawableEffectWords(q)[2] = uint16(x)
	drawableEffectWords(q)[3] = uint16(y)
	drawableEffectBytes(q)[10] = uint8(a3)
	dx := x - int32(int16(ep.TargetX))
	dy := y - int32(int16(ep.TargetY))
	var dist uint16
	if d := dx*dx + dy*dy; d >= 0 {
		dist = uint16(int64(math.Sqrt(float64(d))))
	}
	drawableEffectWords(q)[4] = dist
	drawableEffectBytes(q)[11] = uint8(a4)
	drawableEffectBytes(q)[12] = uint8(nox_common_randomIntMinMax_415FF0(3, 10, internCStr(file), 182))
	drawableEffectBytes(q)[14] = uint8(a5)
	drawableEffectBytes(q)[13] = uint8(a5)
	type drawableArc239 struct {
		_            [464]byte
		ClientUpdate uint32 // 116, 464
		_            [40]byte
		Angle508     uint16 // 127, 508
	}
	arc := (*drawableArc239)(q)
	arc.ClientUpdate = uint32(uintptr(unsafe.Pointer(C.sub_4CA720)))
	arc.Angle508 = uint16(a3)
	nox_xxx_sprite_45A110_drawable(dr)
}

//export nox_xxx_makePointFxCli_499610
func nox_xxx_makePointFxCli_499610(a1, a2, a3, a4, a5, a6 C.int) C.int {
	// Spawns a2 sparks (of none for 0 or below, returned then; else it returns 0) of the type a1
	// at (a5, a6), of their positions (at 432, of 12 bits of fraction), random directions (at
	// 299), speeds of 1 to a3 (at 440), times of the end of a4 to 64 frames (at 448, from the
	// frame at 444), no z (at 104), and random heights (at 296).
	const file = "C:\\NoxPost\\src\\client\\Draw\\Fx.c"
	if a2 <= 0 {
		return a2
	}
	for {
		if dr := nox_xxx_spriteLoadAdd_45A360_drawable(int(a1), int(a5), int(a6)); dr != nil {
			q := unsafe.Pointer(dr)
			AsDrawableP(q).UnionEffect().Field_108 = uint32(AsDrawableP(q).PosVec.X) << 12
			AsDrawableP(q).UnionEffect().Field_109 = uint32(AsDrawableP(q).PosVec.Y) << 12
			AsDrawableP(q).Field_74_4 = uint8(nox_common_randomIntMinMax_415FF0(0, 255, internCStr(file), 227))
			AsDrawableP(q).UnionEffect().Field_110 = uint32(nox_common_randomIntMinMax_415FF0(1, int(a3), internCStr(file), 230))
			AsDrawableP(q).UnionEffect().Field_112 = gameFrame() + uint32(nox_common_randomIntMinMax_415FF0(int(a4), 64, internCStr(file), 233))
			AsDrawableP(q).UnionEffect().Field_111 = gameFrame()
			AsDrawableP(q).ZVal = 0
			AsDrawableP(q).VelZ = int8(uint8(nox_common_randomIntMinMax_415FF0(2, 10, internCStr(file), 239)))
			nox_xxx_sprite_45A110_drawable(dr)
		}
		if a2--; a2 == 0 {
			return a2
		}
	}
}

//export nox_xxx_drawEnergyBolt_499710
func nox_xxx_drawEnergyBolt_499710(a1, a2 C.int, a3 C.short, a4 C.int) C.int {
	// Spawns 2 sparks of the type a4 at (a1, a2), of their positions (at 432, of 12 bits of
	// fraction), random directions (at 299), speeds (at 440), times of the end (at 448, from the
	// frame at 444), z of a3 and more (at 104), and heights (at 296). It returns 0.
	const file = "C:\\NoxPost\\src\\client\\Draw\\Fx.c"
	for i := 2; i != 0; i-- {
		if dr := nox_xxx_spriteLoadAdd_45A360_drawable(int(a4), int(a1), int(a2)); dr != nil {
			q := unsafe.Pointer(dr)
			AsDrawableP(q).UnionEffect().Field_108 = uint32(a1) << 12
			AsDrawableP(q).UnionEffect().Field_109 = uint32(a2) << 12
			AsDrawableP(q).Field_74_4 = uint8(nox_common_randomIntMinMax_415FF0(0, 255, internCStr(file), 268))
			AsDrawableP(q).UnionEffect().Field_110 = uint32(nox_common_randomIntMinMax_415FF0(1, 3000, internCStr(file), 271))
			AsDrawableP(q).UnionEffect().Field_112 = gameFrame() + uint32(nox_common_randomIntMinMax_415FF0(5, 20, internCStr(file), 274))
			AsDrawableP(q).UnionEffect().Field_111 = gameFrame()
			AsDrawableP(q).ZVal = uint16(a3) + uint16(nox_common_randomIntMinMax_415FF0(0, 20, internCStr(file), 279))
			AsDrawableP(q).VelZ = int8(uint8(nox_common_randomIntMinMax_415FF0(0, 4, internCStr(file), 280)))
			nox_xxx_sprite_45A110_drawable(dr)
		}
	}
	return 0
}

//export nox_xxx_updDrawDBallCharge_4CE0C0
func nox_xxx_updDrawDBallCharge_4CE0C0(a1, a2 C.int) C.int {
	// Of 10 tries (each of 50 chances of 101), spawns charm orbs (of the type cached at 1523012)
	// at random directions (of the table of the circles at 192088 of 0x587000, of its low words)
	// of 2 to 8 units of the position of the drawable a2 (of words), targeted to it, moved of
	// random offsets of 20 at most, of random bytes of 6 to 10 (at 443). It returns 1.
	const file = "C:\\NoxPost\\src\\Client\\Drawable\\Update\\dball.c"
	cachedSpriteType(1523012, "CharmOrb")
	p := intPtr(a2)
	var pt [4]uint16
	pt[0] = uint16(AsDrawableP(p).PosVec.X)
	pt[1] = uint16(AsDrawableP(p).PosVec.Y)
	for i := 10; i != 0; i-- {
		v4 := uintptr(nox_common_randomIntMinMax_415FF0(0, 255, internCStr(file), 102))
		v5 := uint16(nox_common_randomIntMinMax_415FF0(2, 8, internCStr(file), 105))
		v6 := uint16(AsDrawableP(p).PosVec.Y) + v5*memmap.Uint16(0x587000, 192092+8*v4)
		pt[2] = uint16(AsDrawableP(p).PosVec.X) + v5*memmap.Uint16(0x587000, 192088+8*v4)
		pt[3] = v6
		if nox_common_randomIntMinMax_415FF0(0, 100, internCStr(file), 112) < 50 {
			v10 := C.char(nox_common_randomIntMinMax_415FF0(6, 10, internCStr(file), 116))
			v9 := C.int(nox_common_randomIntMinMax_415FF0(-20, 20, internCStr(file), 115))
			v7 := C.int(nox_common_randomIntMinMax_415FF0(-20, 20, internCStr(file), 114))
			sub_499490(C.int(memmap.Int32(0x5D4594, 1523012)), (*C.uint16_t)(unsafe.Pointer(&pt[0])), v7, v9, v10, 0)
		}
	}
	return 1
}

//export nox_xxx_updDrawManabombCharge_4CCAC0
func nox_xxx_updDrawManabombCharge_4CCAC0(a1 C.int, a2 *C.uint32_t) C.int {
	// Spawns 20 violet sparks (of the type cached at 1522960) at random directions (of the table
	// of the circles at 192088 of 0x587000, of 16 per unit, of the signed divisions) of a quarter
	// of the outer radius of the mana bombs (truncated) to it of the position of the drawable a2,
	// of their positions (at 432, of 12 bits of fraction), times of the end (at 448, from the
	// frame at 444) and random heights (at 296). Of the odd frames of the first 10 frames from the
	// frame at 320, it spawns 2 arcs of the orbs of the mana bombs (of the type in
	// dword_5d4594_1522956, of 0 and 1 at 443) at the radius (of 16 per unit) of each 51st
	// direction from the frame modulo 51, targeted to the drawable (of signed words). Both types
	// are cached when the orbs have none. It returns 1.
	const file = "C:\\NoxPost\\src\\client\\Drawable\\Update\\ManaBomb.c"
	rad := int32(nox_xxx_gamedataGetFloat_419D40(internCStr("ManaBombOutRadius")))
	if C.dword_5d4594_1522956 == 0 {
		C.dword_5d4594_1522956 = C.uint32_t(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("ManaBombOrb")))
		*memmap.PtrUint32(0x5D4594, 1522960) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("VioletSpark")))
	}
	p := unsafe.Pointer(a2)
	for i := 20; i != 0; i-- {
		v5 := rad/4 + int32(nox_common_randomIntMinMax_415FF0(0, int(rad), internCStr(file), 63))
		if v5 > rad {
			v5 = rad
		}
		v6 := uintptr(nox_common_randomIntMinMax_415FF0(0, 255, internCStr(file), 68))
		x := uint32(AsDrawableP(p).PosVec.X) + uint32(v5*memmap.Int32(0x587000, 192088+8*v6)/16)
		y := uint32(AsDrawableP(p).PosVec.Y) + uint32(v5*memmap.Int32(0x587000, 192092+8*v6)/16)
		if dr := nox_xxx_spriteLoadAdd_45A360_drawable(int(memmap.Int32(0x5D4594, 1522960)), int(int32(x)), int(int32(y))); dr != nil {
			q := unsafe.Pointer(dr)
			AsDrawableP(q).UnionEffect().Field_108 = uint32(AsDrawableP(q).PosVec.X) << 12
			AsDrawableP(q).UnionEffect().Field_109 = uint32(AsDrawableP(q).PosVec.Y) << 12
			AsDrawableP(q).Field_74_4 = 0
			AsDrawableP(q).UnionEffect().Field_110 = 0
			AsDrawableP(q).UnionEffect().Field_112 = gameFrame() + uint32(nox_common_randomIntMinMax_415FF0(10, 30, internCStr(file), 88))
			AsDrawableP(q).UnionEffect().Field_111 = gameFrame()
			AsDrawableP(q).ZVal = 0
			AsDrawableP(q).VelZ = int8(uint8(nox_common_randomIntMinMax_415FF0(2, 8, internCStr(file), 94)))
			nox_xxx_sprite_45A110_drawable(dr)
		}
	}
	if gameFrame()&1 != 0 && gameFrame()-AsDrawableP(p).Field_80 < 10 {
		var pt [4]C.short
		pt[0] = C.short(uint16(AsDrawableP(p).PosVec.X))
		pt[1] = C.short(uint16(AsDrawableP(p).PosVec.Y))
		for v10 := gameFrame() % 51; v10 < 256; v10 += 51 {
			pt[2] = pt[0] + C.short(rad/16)*C.short(memmap.Int16(0x587000, uintptr(192088+8*v10)))
			pt[3] = pt[1] + C.short(rad/16)*C.short(memmap.Int16(0x587000, uintptr(192092+8*v10)))
			sub_499520(C.int(C.dword_5d4594_1522956), &pt[0], C.short(v10), 0, 0)
			sub_499520(C.int(C.dword_5d4594_1522956), &pt[0], C.short(v10), 1, 0)
		}
	}
	return 1
}
