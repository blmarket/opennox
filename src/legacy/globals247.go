package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_1200776;
extern uint32_t dword_5d4594_1200796;
extern uint32_t dword_5d4594_1098576;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the loads of the types of the sparks (of the particles), of the loads of the
// drawables of the reflective shields, of the images of the shopkeepers, and of the draws of the
// blue rain (of the sprites of its sparks), ported to Go. They keep their C names and signatures,
// for the C code (and the table of the draws) that calls them.

// spriteTypeAt sets the type of sprites of the name at off of 0x5D4594, as its result.
func spriteTypeAt(off uintptr, name *C.char) int {
	v := nox_xxx_getTTByNameSpriteMB_44CFC0(name)
	*memmap.PtrUint32(0x5D4594, off) = uint32(v)
	return v
}

//export sub_494F00
func sub_494F00() C.int {
	// The types of the sparks (at 1200772 to 1200792, but the blue ones in dword_5d4594_1200776,
	// and of the puffs at 1200792), of the 5 names of the table at 161216 of 0x587000 (at
	// 1200812), and of the violet sparks (in dword_5d4594_1200796): 1 of all of them found, else
	// 0 (of the first one not found, the ones past it not loaded).
	spriteTypeAt(1200772, internCStr("Spark"))
	if memmap.Uint32(0x5D4594, 1200772) == 0 {
		return 0
	}
	res := nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("BlueSpark"))
	C.dword_5d4594_1200776 = C.uint32_t(res)
	if res == 0 {
		return 0
	}
	for _, s := range []struct {
		off  uintptr
		name string
	}{
		{1200780, "YellowSpark"},
		{1200784, "CyanSpark"},
		{1200788, "GreenSpark"},
		{1200792, "Puff"},
	} {
		if spriteTypeAt(s.off, internCStr(s.name)) == 0 {
			return 0
		}
	}
	for off := uintptr(0); off < 20; off += 4 {
		if spriteTypeAt(1200812+off, (*C.char)(*memmap.PtrPtr(0x587000, 161216+off))) == 0 {
			return 0
		}
	}
	C.dword_5d4594_1200796 = C.uint32_t(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("VioletSpark")))
	return C.int(bool2int(C.dword_5d4594_1200796 != 0))
}

//export nox_xxx_loadReflSheild_499360
func nox_xxx_loadReflSheild_499360() C.int {
	// The new drawables of the reflective shields (of the 8 directions, at 1217468 to 1217500,
	// but the middle one at 1217484, of none), of the flag 0x1000000 at 120 each: 1 (of the word
	// at 1217504 reset), or 0 of the first one of none (of the flags of the ones before it only).
	for i, dir := range []string{"NW", "N", "NE", "W", "", "E", "SW", "S", "SE"} {
		off := 1217468 + 4*uintptr(i)
		if dir == "" {
			*memmap.PtrUint32(0x5D4594, off) = 0
			continue
		}
		typ := nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("ReflectiveShield" + dir))
		*memmap.PtrUint32(0x5D4594, off) = uint32(uintptr(unsafe.Pointer(nox_new_drawable_for_thing(typ))))
	}
	for off := uintptr(1217468); off < 1217504; off += 4 {
		if off == 1217484 {
			continue
		}
		dr := intPtr(C.int(memmap.Uint32(0x5D4594, off)))
		if dr == nil {
			return 0
		}
		AsDrawableP(dr).ObjFlags = object.Flags(uint32(AsDrawableP(dr).ObjFlags) | 0x1000000)
	}
	*memmap.PtrUint32(0x5D4594, 1217504) = 0
	return 1
}

// shopkeepers247 are the shopkeepers (of the offsets of their types of 0x5D4594, their names and
// the names of their pictures), in the order of the C code.
var shopkeepers247 = []struct {
	off       uintptr
	name, pic string
}{
	{1098396, "Shopkeeper", "ShopKeeperPic"},
	{1098560, "ShopkeeperWarriorsRealm", "ShopKeeperWarriorPic"},
	{1098556, "ShopkeeperConjurerRealm", "ShopKeeperConjurerPic"},
	{1098564, "ShopkeeperWizardRealm", "ShopKeeperWizardPic"},
	{1098572, "ShopkeeperLandOfTheDead", "ShopKeeperLandOfTheDeadPic"},
	{1098568, "ShopkeeperMagicShop", "ShopKeeperMagicShopPic"},
	{1098484, "ShopkeeperPurple", "ShopKeeperPurplePic"},
	{1097292, "ShopkeeperYellow", "ShopKeeperBrownPic"},
}

//export nox_xxx_getShopPic_4790F0
func nox_xxx_getShopPic_4790F0(a1 C.int) *C.char {
	// The image of the picture of the shopkeeper of the type a1 (of the types of the shopkeepers,
	// loaded once, of the flag at 1107040), of the default one for the other types, set to the
	// window 3805 of the shop (at 60).
	win := unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(winAt(C.dword_5d4594_1098576), 3805))
	if memmap.Uint32(0x5D4594, 1107040) == 0 {
		for _, s := range shopkeepers247 {
			spriteTypeAt(s.off, internCStr(s.name))
		}
		*memmap.PtrUint32(0x5D4594, 1107040) = 1
	}
	pic := "ShopKeeperPic"
	for _, s := range shopkeepers247 {
		if uint32(a1) == memmap.Uint32(0x5D4594, s.off) {
			pic = s.pic
			break
		}
	}
	type shopPicWin247 struct {
		_     [60]byte
		BgImg uint32
	}
	res := (*C.char)(unsafe.Pointer(nox_xxx_gLoadImg_42F970(internCStr(pic))))
	(*shopPicWin247)(win).BgImg = uint32(uintptr(unsafe.Pointer(res)))
	return res
}

//export nox_thing_blue_rain_draw
func nox_thing_blue_rain_draw(a1 C.int, dr *nox_drawable) C.int {
	// Spawns 2 sparks of the blue rain (of the type cached at 1313716) at 10 at most of the
	// position of the drawable dr, of their positions (at 432, of 12 bits of fraction), of no
	// direction (at 299) nor speed (at 440), of a time of the end (at 448, from the frame at
	// 444), of no z (at 106), of a height of -5 (at 296) and of their y on the screen (of the
	// viewport a1, at 20) at 104; of none in the game flag 0x200000.
	const file = "C:\\NoxPost\\src\\client\\Draw\\PartRain.c"
	if noxflags.HasGame(noxflags.GameFlag(0x200000)) {
		return 1
	}
	cachedSpriteType(1313716, "BlueRainSpark")
	p := unsafe.Pointer(dr)
	for i := 0; i < 2; i++ {
		v4 := int32(uint32(AsDrawableP(p).PosVec.X)) + int32(nox_common_randomIntMinMax_415FF0(-10, 10, internCStr(file), 42))
		v6 := int32(uint32(AsDrawableP(p).PosVec.Y)) + int32(nox_common_randomIntMinMax_415FF0(-10, 10, internCStr(file), 43))
		sp := nox_xxx_spriteLoadAdd_45A360_drawable(int(memmap.Int32(0x5D4594, 1313716)), int(v4), int(v6))
		if sp == nil {
			continue
		}
		q := unsafe.Pointer(sp)
		AsDrawableP(q).UnionEffect().Field_108 = uint32(v4 << 12)
		AsDrawableP(q).UnionEffect().Field_109 = uint32(v6 << 12)
		AsDrawableP(q).Field_74_4 = 0
		AsDrawableP(q).UnionEffect().Field_110 = 0
		AsDrawableP(q).UnionEffect().Field_112 = gameFrame() + uint32(nox_common_randomIntMinMax_415FF0(90, 120, internCStr(file), 63))
		AsDrawableP(q).UnionEffect().Field_111 = gameFrame()
		AsDrawableP(q).ZVal2 = 0
		AsDrawableP(q).VelZ = -5
		AsDrawableP(q).ZVal = uint16(v6) - uint16(asViewportP(intPtr(a1)).World.Min.Y)
		nox_xxx_sprite_45A110_drawable(sp)
	}
	return 1
}
