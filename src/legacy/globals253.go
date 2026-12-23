package legacy

/*
#include "defs.h"
extern uint32_t dword_5d4594_1098576;
extern uint32_t dword_5d4594_1098596;
extern uint32_t dword_5d4594_1098600;
extern uint32_t dword_5d4594_1098604;
extern uint32_t dword_5d4594_1098616;
extern uint32_t dword_5d4594_1098624;
extern uint32_t dword_5d4594_1098628;
extern void* dword_587000_155144;
extern uint32_t dword_5d4594_1313740;
extern uint32_t dword_5d4594_1316412;
nox_screenParticle* nox_client_newScreenParticle_431540(int a1, int a2, int a3, int a4, int a5, int a6, char a7,
														char a8, char a9, char a10);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the closes of the shop, the frees of all the channels of the audio, the draws of
// the particles of the screen of the books, the cancels of the effects of the summons, and the
// points of the plasma, ported to Go. They keep their C names and signatures, for the C code (and
// the pointer of the draws of the plasma) that calls them.

//export sub_478F80
func sub_478F80() C.int {
	// Closes the shop: clears the grid of the sprites of its scrolls (sub_478F10), its dialog
	// (sub_44D8F0), destroys its window (dword_5d4594_1098576, read before its reset), and resets
	// its globals (of its flag at 1098628 to 1, the others to 0). Of 0.
	sub_478F10()
	sub_44D8F0()
	nox_xxx_windowDestroyMB_46C4E0(winAt(C.dword_5d4594_1098576))
	C.dword_5d4594_1098576 = 0
	C.dword_5d4594_1098624 = 0
	C.dword_5d4594_1098628 = 1
	C.dword_5d4594_1098596 = 0
	C.dword_5d4594_1098600 = 0
	C.dword_5d4594_1098604 = 0
	*memmap.PtrUint32(0x5D4594, 1098608) = 0
	C.dword_5d4594_1098616 = 0
	return 0
}

//export sub_4875F0
func sub_4875F0() C.int {
	// Frees all the channels of the audio (sub_487680, of its list at 12 of dword_587000_155144),
	// taking the next channel before each free, of the lock count of the audio (at 24) taken
	// during them. It is the lock count after (signed), which it sets to 0 if negative.
	type audioState253 struct {
		_         [24]byte
		LockCount uint32
	}
	d := (*audioState253)(C.dword_587000_155144)
	d.LockCount++
	var cur *C.int
	v0 := sub_4875B0((*C.int)(unsafe.Pointer(&cur)))
	for v0 != nil {
		v1 := sub_4875D0(&cur)
		sub_487680(unsafe.Pointer(v0))
		v0 = v1
	}
	d = (*audioState253)(C.dword_587000_155144)
	res := C.int(d.LockCount - 1)
	d.LockCount = uint32(res)
	if res < 0 {
		d.LockCount = 0
	}
	return res
}

//export nox_xxx_draw_499E70
func nox_xxx_draw_499E70(a1, a2, a3, a4, a5, a6, a7 C.int) C.int {
	// Spawns 100 particles of the screen of the kind a1 (nox_client_newScreenParticle_431540): at
	// a2 plus 0 to a4 and a3 for a6 of 2, else at a2 and a3 plus 0 to a5; of a speed of -40 to
	// -20 in y and of -20 to 0 in x for a7 of 1, else of 0 to 20; and of a size of 2 to 5. Of 0.
	const file = "C:\\NoxPost\\src\\client\\Draw\\Fx.c"
	for i := 100; i != 0; i-- {
		var v7, v8 C.int
		if a6 == 2 {
			v7 = a3
			v8 = a2 + C.int(nox_common_randomIntMinMax_415FF0(0, int(a4), internCStr(file), 555))
		} else {
			v8 = a2
			v7 = a3 + C.int(nox_common_randomIntMinMax_415FF0(0, int(a5), internCStr(file), 563))
		}
		v9 := C.char(nox_common_randomIntMinMax_415FF0(2, 5, internCStr(file), 568))
		v10 := C.int(nox_common_randomIntMinMax_415FF0(-40, -20, internCStr(file), 571))
		var v11 C.int
		if a7 == 1 {
			v11 = C.int(nox_common_randomIntMinMax_415FF0(-20, 0, internCStr(file), 573))
		} else {
			v11 = C.int(nox_common_randomIntMinMax_415FF0(0, 20, internCStr(file), 575))
		}
		C.nox_client_newScreenParticle_431540(a1, v8, v7, v11, v10, 1, v9, 0, 0, 1)
	}
	return 0
}

//export sub_4B7EE0
func sub_4B7EE0(a1 C.short) {
	// Cancels the effect of the summon a1: of the first drawable of the list 1 of the type of the
	// summons (cached at 1313744, "SummonEffect") and of a1 as its summon (the word at 438, as
	// unsigned: none of the negative a1), spawns 50 blue sparks (of the type cached in
	// dword_5d4594_1313740) at its position (nox_xxx_makePointFxCli_499610), and deletes its
	// sprite (at 432) and it.
	cachedSpriteType(1313744, "SummonEffect")
	if C.dword_5d4594_1313740 == 0 {
		C.dword_5d4594_1313740 = C.uint32_t(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("BlueSpark")))
	}
	dr := sub_45A060()
	if dr == nil {
		return
	}
	for AsDrawableP(unsafe.Pointer(dr)).TypeIDVal != memmap.Uint32(0x5D4594, 1313744) || C.int(drawableEffectWords(unsafe.Pointer(dr))[3]) != C.int(a1) {
		dr = nox_drawable_next_45A070(dr)
		if dr == nil {
			return
		}
	}
	p := unsafe.Pointer(dr)
	d := AsDrawableP(p)
	nox_xxx_makePointFxCli_499610(C.int(C.dword_5d4594_1313740), 50, 1000, 30, C.int(d.PosVec.X), C.int(d.PosVec.Y))
	nox_xxx_spriteDelete_45A4B0((*nox_drawable)(intPtr(C.int(d.UnionEffect().Field_108))))
	nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
}

//export sub_4BA8B0
func sub_4BA8B0(a1, a2, a3 *C.int) C.char {
	// Stores the point a1 of the plasma (in the table of 3 rows of 30 points of 28 bytes at
	// 1313884, of the row *a3 and the index dword_5d4594_1316412, which it increments) and the
	// point a2 (at the next point). Then of the bit 4 of the frame, of 5 chances of 11, spawns an
	// energy bolt of the cyan sparks (of the type cached at 1316416, nox_xxx_drawEnergyBolt_499710)
	// at a2 on the screen (of the viewport). It is the low byte of the frame (of no bit 4), else
	// the random number (of 0 to 5), else 0 (of the bolt).
	const file = "C:\\NoxPost\\src\\client\\Draw\\Plasma.c"
	pt1, pt2 := (*C.int2)(unsafe.Pointer(a1)), (*C.int2)(unsafe.Pointer(a2))
	v3 := int32(*a3)
	vp := unsafe.Pointer(nox_draw_getViewport_437250())
	cachedSpriteType(1316416, "CyanSpark")
	v6 := 28 * (int32(C.dword_5d4594_1316412) + 30*v3)
	v5 := C.dword_5d4594_1316412 + 1
	*memmap.PtrUint32(0x5D4594, uintptr(1313884+v6)) = uint32(pt1.field_0)
	*memmap.PtrUint32(0x5D4594, uintptr(1313888+v6)) = uint32(pt1.field_4)
	*memmap.PtrUint32(0x5D4594, uintptr(1313912+v6)) = uint32(pt2.field_0)
	*memmap.PtrUint32(0x5D4594, uintptr(1313916+v6)) = uint32(pt2.field_4)
	res := C.char(gameFrame())
	C.dword_5d4594_1316412 = v5
	if gameFrame()&4 != 0 {
		v := nox_common_randomIntMinMax_415FF0(0, 10, internCStr(file), 135)
		res = C.char(v)
		if v > 5 {
			res = C.char(nox_xxx_drawEnergyBolt_499710(C.int(uint32(pt2.field_0)+uint32(asViewportP(vp).World.Min.X)-uint32(asViewportP(vp).Screen.Min.X)),
				C.int(uint32(pt2.field_4)+uint32(asViewportP(vp).World.Min.Y)-uint32(asViewportP(vp).Screen.Min.Y)), 8, C.int(memmap.Int32(0x5D4594, 1316416))))
		}
	}
	return res
}
