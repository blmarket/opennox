package legacy

/*
#include <stdint.h>
int sub_4CE340(int a1, int a2);
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the updates of the drawables of the sparks of the death balls, of the puffs of the
// clouds, and of the orbs of the heals, the drains of the mana and the charms (of the sprites they
// spawn), ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_updDrawAddRndSpark_4CDFA0
func nox_xxx_updDrawAddRndSpark_4CDFA0(a1 C.int, a2 *C.uint32_t) *C.uint32_t {
	// Spawns sparks of the death balls (of the type cached at 1523008), of the count a2 (of a
	// pointer: of none for 0 or below, returned then), at the position of the drawable a1, of
	// their positions (at 432, of 12 bits of fraction), random directions (at 299), speeds (at
	// 440), times of the end (at 448, from the frame at 444), a z of 22 (at 104) and random
	// heights (at 296). It returns the last sprite loaded (or none).
	if dr, ok := updDrawAddRndSparks(a1, int32(uintptr(unsafe.Pointer(a2)))); ok {
		return (*C.uint32_t)(unsafe.Pointer(dr))
	}
	return a2
}

// updDrawAddRndSparks is nox_xxx_updDrawAddRndSpark_4CDFA0 of the count n of an int (for the Go
// callers of small counts: the Go runtime rejects pointers of small ints in the frames of its
// stacks), of the last sprite loaded, or false for no sparks (of 0 or below).
func updDrawAddRndSparks(a1 C.int, n int32) (*nox_drawable, bool) {
	const file = "C:\\NoxPost\\src\\Client\\Drawable\\Update\\dball.c"
	cachedSpriteType(1523008, "DeathBallSpark")
	if n <= 0 {
		return nil, false
	}
	p := intPtr(a1)
	var dr *nox_drawable
	for {
		dr = nox_xxx_spriteLoadAdd_45A360_drawable(int(memmap.Int32(0x5D4594, 1523008)), int(int32(uint32(AsDrawableP(p).PosVec.X))), int(int32(uint32(AsDrawableP(p).PosVec.Y))))
		if dr != nil {
			q := unsafe.Pointer(dr)
			AsDrawableP(q).UnionEffect().Field_108 = uint32(AsDrawableP(p).PosVec.X) << 12
			AsDrawableP(q).UnionEffect().Field_109 = uint32(AsDrawableP(p).PosVec.Y) << 12
			AsDrawableP(q).Field_74_4 = uint8(nox_common_randomIntMinMax_415FF0(0, 255, internCStr(file), 37))
			AsDrawableP(q).UnionEffect().Field_110 = uint32(nox_common_randomIntMinMax_415FF0(1000, 3000, internCStr(file), 40))
			AsDrawableP(q).UnionEffect().Field_112 = gameFrame() + uint32(nox_common_randomIntMinMax_415FF0(10, 40, internCStr(file), 43))
			AsDrawableP(q).UnionEffect().Field_111 = gameFrame()
			AsDrawableP(q).ZVal = 22
			AsDrawableP(q).VelZ = int8(uint8(nox_common_randomIntMinMax_415FF0(0, 4, internCStr(file), 49)))
			nox_xxx_sprite_45A110_drawable(dr)
		}
		if n--; n == 0 {
			break
		}
	}
	return dr, true
}

//export sub_4CE200
func sub_4CE200(a1, a2, a3, a4 C.int) C.int {
	// Spawns a3 puffs (of none for 0 or below, returned then; else it returns 0) at random
	// distances of a4 at most of the drawable a2 in random directions (of the table of the
	// circles at 192088 of 0x587000, of 16 per unit, of the signed divisions): green smokes (of
	// the type cached at 1523020) of 3 chances of 11, else green puffs (at 1523016), of no z (at
	// 104), into the list 3, of a random rise (at 432), of the update sub_4CE340 (at 460),
	// decaying after 10 to 32 frames, into the list 5 and the list of the destroys out of sight.
	const file = "C:\\NoxPost\\src\\Client\\Drawable\\Update\\cloud.c"
	if memmap.Uint32(0x5D4594, 1523016) == 0 {
		*memmap.PtrUint32(0x5D4594, 1523016) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("GreenPuff")))
		*memmap.PtrUint32(0x5D4594, 1523020) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("GreenSmoke")))
	}
	if a3 <= 0 {
		return a3
	}
	p := intPtr(a2)
	for {
		v5 := nox_common_randomIntMinMax_415FF0(0, 255, internCStr(file), 40)
		v6 := int32(nox_common_randomIntMinMax_415FF0(0, int(a4), internCStr(file), 41))
		x := int32(uint32(AsDrawableP(p).PosVec.X)) + v6*memmap.Int32(0x587000, uintptr(192088+8*v5))/16
		y := int32(uint32(AsDrawableP(p).PosVec.Y)) + v6*memmap.Int32(0x587000, uintptr(192092+8*v5))/16
		typ := memmap.Int32(0x5D4594, 1523020)
		if nox_common_randomIntMinMax_415FF0(0, 10, internCStr(file), 46) >= 3 {
			typ = memmap.Int32(0x5D4594, 1523016)
		}
		if dr := nox_xxx_spriteLoadAdd_45A360_drawable(int(typ), int(x), int(y)); dr != nil {
			q := unsafe.Pointer(dr)
			AsDrawableP(q).ZVal = 0
			nox_xxx_sprite_45A110_drawable(dr)
			drawableEffectBytes(q)[0] = uint8(nox_common_randomIntMinMax_415FF0(1, 3, internCStr(file), 57))
			type drawableCloudUpd222 struct {
				_        [460]byte
				UpdateFn uint32
			}
			(*drawableCloudUpd222)(q).UpdateFn = uint32(uintptr(unsafe.Pointer(C.sub_4CE340)))
			nox_xxx_spriteTransparentDecay_49B950(dr, nox_common_randomIntMinMax_415FF0(10, 32, internCStr(file), 61))
			nox_xxx_spriteToList_49BC80_drawable(dr)
			nox_xxx_spriteToSightDestroyList_49BAB0_drawable(dr)
		}
		if a3--; a3 == 0 {
			return a3
		}
	}
}

// netSpriteByCode is the drawable of the net code (of the static ones for its bit 15).
func netSpriteByCode(code uint32) *nox_drawable {
	if nox_xxx_netTestHighBit_578B70(C.uint(code)) != 0 {
		return nox_xxx_netSpriteByCodeStatic_45A720(int(nox_xxx_netClearHighBit_578B30(C.short(code))))
	}
	return nox_xxx_netSpriteByCodeDynamic_45A6F0(int(nox_xxx_netClearHighBit_578B30(C.short(code))))
}

// upOrbEnds is the target (x, y) (of random offsets of 20 at most, of the lines ln of the file)
// and the source (sx, sy) of an orb of the drawable dr: of the drawables of its net codes at 441
// and 437 (of none, for false, when either is not found, of the lines ln[2:]) when its byte at
// 432 is set, else of the pairs of words at 441 and 437 (of the lines ln[:2]); swapped for rev.
func upOrbEnds(dr unsafe.Pointer, rev bool, file string, ln [4]int) (x, y int32, sx, sy uint16, ok bool) {
	if drawableEffectBytes(dr)[0] != 0 {
		// (The C code checks dr against -432 after its read at 432 of it, of no effect.)
		src := unsafe.Pointer(netSpriteByCode(binary.LittleEndian.Uint32(drawableEffectBytes(dr)[5:])))
		dst := unsafe.Pointer(netSpriteByCode(binary.LittleEndian.Uint32(drawableEffectBytes(dr)[9:])))
		if src == nil || dst == nil {
			return 0, 0, 0, 0, false
		}
		if rev {
			src, dst = dst, src
		}
		x = int32(uint32(AsDrawableP(dst).PosVec.X)) + int32(nox_common_randomIntMinMax_415FF0(-20, 20, internCStr(file), ln[2]))
		y = int32(uint32(AsDrawableP(dst).PosVec.Y)) + int32(nox_common_randomIntMinMax_415FF0(-20, 20, internCStr(file), ln[3]))
		return x, y, uint16(uint32(AsDrawableP(src).PosVec.X)), uint16(uint32(AsDrawableP(src).PosVec.Y)), true
	}
	eff := drawableEffectBytes(dr)
	to, from := 9, 5
	if rev {
		to, from = from, to
	}
	x = int32(binary.LittleEndian.Uint16(eff[to:])) + int32(nox_common_randomIntMinMax_415FF0(-20, 20, internCStr(file), ln[0]))
	y = int32(binary.LittleEndian.Uint16(eff[to+2:])) + int32(nox_common_randomIntMinMax_415FF0(-20, 20, internCStr(file), ln[1]))
	return x, y, binary.LittleEndian.Uint16(eff[from:]), binary.LittleEndian.Uint16(eff[from+2:]), true
}

// spawnUpOrb spawns an orb of the type typ at (x, y) of the drawable dr, kept on the screen of the
// viewport vp (of 1 inside its edges, of the z of dr at 104; of the compares to the size of the
// screen at 32 unsigned for unsigned), of the source (sx, sy) (at 432), of random lifes (at 443
// and 444, of the lines ln1 and ln2 of the file).
func spawnUpOrb(vp, dr unsafe.Pointer, typ, x, y int32, sx, sy uint16, unsigned bool, file string, ln1, ln2 int) {
	v := asViewportP(vp)
	ge := func(a, b uint32) bool {
		if unsigned {
			return a >= b
		}
		return int32(a) >= int32(b)
	}
	z := uint32(int32(int16(AsDrawableP(dr).ZVal)))
	dx := uint32(x) + uint32(v.Screen.Min.X) - uint32(v.World.Min.X)
	dy := uint32(y) + uint32(v.Screen.Min.Y) - uint32(v.World.Min.Y) - z
	if int32(dx) < 0 {
		x = int32(uint32(v.World.Min.X) + uint32(v.Screen.Min.X) + 1)
	}
	if int32(dy) < 0 {
		y = int32(uint32(v.World.Min.Y) - z + uint32(v.Screen.Min.Y) + 1)
	}
	if ge(dx, uint32(v.Size.X)) {
		x = int32(uint32(v.Screen.Max.X) + uint32(v.World.Min.X) - 1)
	}
	if ge(dy, uint32(v.Size.Y)) {
		y = int32(uint32(v.Screen.Max.Y) - z + uint32(v.World.Min.Y) - 1)
	}
	q := unsafe.Pointer(nox_xxx_spriteLoadAdd_45A360_drawable(int(typ), int(x), int(y)))
	if q == nil {
		return
	}
	r := uint8(nox_common_randomIntMinMax_415FF0(6, 12, internCStr(file), ln1))
	drawableEffectWords(q)[0] = sx
	drawableEffectWords(q)[1] = sy
	drawableEffectBytes(q)[11] = r
	drawableEffectBytes(q)[12] = uint8(nox_common_randomIntMinMax_415FF0(3, 10, internCStr(file), ln2))
}

//export sub_4CD450
func sub_4CD450(a1 *C.uint32_t, a2 C.int) C.int {
	// Spawns a heal orb (of the type cached at 1522972) of the drawable a2 of 1 chance of 2, on
	// the viewport a1 (of the unsigned compares to its size).
	const file = "C:\\NoxPost\\src\\client\\Drawable\\Update\\healup.c"
	cachedSpriteType(1522972, "HealOrb")
	if nox_common_randomIntMinMax_415FF0(0, 100, internCStr(file), 20) < 50 {
		dr := intPtr(a2)
		if x, y, sx, sy, ok := upOrbEnds(dr, false, file, [4]int{31, 32, 61, 62}); ok {
			spawnUpOrb(unsafe.Pointer(a1), dr, memmap.Int32(0x5D4594, 1522972), x, y, sx, sy, true, file, 92, 99)
		}
	}
	return 1
}

//export sub_4CD690
func sub_4CD690(a1 *C.uint32_t, a2 C.int) C.int {
	// Spawns a drain mana orb (of the type cached at 1522976) of the drawable a2 of 1 chance of
	// 2, on the viewport a1 (of the signed compares to its size).
	const file = "C:\\NoxPost\\src\\client\\Drawable\\Update\\drainup.c"
	cachedSpriteType(1522976, "DrainManaOrb")
	if nox_common_randomIntMinMax_415FF0(0, 100, internCStr(file), 20) < 50 {
		dr := intPtr(a2)
		if x, y, sx, sy, ok := upOrbEnds(dr, false, file, [4]int{31, 32, 61, 62}); ok {
			spawnUpOrb(unsafe.Pointer(a1), dr, memmap.Int32(0x5D4594, 1522976), x, y, sx, sy, false, file, 93, 100)
		}
	}
	return 1
}

//export sub_4CD150
func sub_4CD150(a1 C.int, a2 *C.uint32_t, a3, a4 C.int) {
	// Spawns an orb of the type a1 of the drawable a3 of 1 chance of 2, on the viewport a2 (of
	// the unsigned compares to its size), from the source to the target of a3 for a4, else
	// back.
	const file = "C:\\NoxPost\\src\\client\\Drawable\\Update\\charmup.c"
	if nox_common_randomIntMinMax_415FF0(0, 100, internCStr(file), 16) >= 50 {
		return
	}
	dr := intPtr(a3)
	ln := [4]int{28, 29, 70, 71}
	if a4 == 0 {
		ln = [4]int{36, 37, 80, 81}
	}
	if x, y, sx, sy, ok := upOrbEnds(dr, a4 == 0, file, ln); ok {
		spawnUpOrb(unsafe.Pointer(a2), dr, int32(a1), x, y, sx, sy, true, file, 112, 119)
	}
}
