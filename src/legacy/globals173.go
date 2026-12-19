package legacy

/*
void nox_xxx_recoilEffect_4E0640(int a1, int a2, int a3, int a4);
int nox_xxx_effectProjectileSpeed_4E09B0(int a1, int a2, int a3, int a4, int a5);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

// Functions of the effects of the attacks and the pre-damages of the items, the effects of the
// shots, and the reads of the items, ported to Go. They keep their C names and signatures, for the
// C code that calls them.

// applyModEffects calls the functions (at off) of the 4 modifiers (of the init data at 692) of the
// item, of the modifier and the arguments a2 to a5.
func applyModEffects(item unsafe.Pointer, off int, a2, a3, a4, a5 int) {
	mods := AsObjectP(item).InitData
	for k := 0; k < 4; k++ {
		m := (*[4]unsafe.Pointer)(mods)[k]
		if m == nil {
			continue
		}
		if fn := (*[17]unsafe.Pointer)(m)[off/4]; fn != nil {
			ccall.CallVoidInt5(fn, int(uintptr(m)), a2, a3, a4, a5)
		}
	}
}

//export nox_xxx_itemApplyAttackEffect_538840
func nox_xxx_itemApplyAttackEffect_538840(a1, a2, a3 C.int) C.int {
	// Applies the effects of the attacks (at 40) of the modifiers of the item a1, of the attacker
	// a2 and the damage a3. Its result is 0, the last count of the C code.
	applyModEffects(intPtr(a1), 40, int(a1), int(a2), 0, int(a3))
	return 0
}

//export nox_xxx_itemApplyPreDamageEffect_4E13B0
func nox_xxx_itemApplyPreDamageEffect_4E13B0(a1, a2, a3, a4 C.int) C.int {
	// Applies the effects of the pre-damages (at 64) of the modifiers of the weapon a3, of the
	// attacker a2, the target a1 and the damage a4. Its result is 0, the last count of the C code.
	applyModEffects(intPtr(a3), 64, int(a3), int(a2), int(a1), int(a4))
	return 0
}

//export nox_xxx_shootApplyEffects_539F40
func nox_xxx_shootApplyEffects_539F40(a1, a2, a3 C.int) C.int {
	// Applies the effects of the 2 modifiers (at 8 of the init data at 692) of the weapon a2 to the
	// projectile a3 shot by a1: the modifier of a recoil (of its function at 52) is set at 12 of
	// the init data of the projectile, else the speed of the projectile (of its function at 40) is
	// applied. Its result is 0, the last count of the C code.
	// (The C code reads the init data of the projectile first.)
	pdata := AsObjectP(intPtr(a3)).InitData
	mods := AsObjectP(intPtr(a2)).InitData
	for k := 0; k < 2; k++ {
		m := (*[4]unsafe.Pointer)(mods)[2+k]
		if m == nil {
			continue
		}
		if (*[14]unsafe.Pointer)(m)[13] == unsafe.Pointer(C.nox_xxx_recoilEffect_4E0640) {
			(*[4]uint32)(pdata)[3] = uint32(uintptr(m))
		} else if (*[14]unsafe.Pointer)(m)[10] == unsafe.Pointer(C.nox_xxx_effectProjectileSpeed_4E09B0) {
			nox_xxx_effectProjectileSpeed_4E09B0(C.int(uintptr(m)), a2, a1, 0, a3)
		}
	}
	return 0
}

//export nox_xxx_useRead_53F7C0
func nox_xxx_useRead_53F7C0(a1, a2 C.int) C.int {
	// Reads the item a2 to the player a1: sends the text (of the use data at 736) of the item in
	// sight, at most once in 3 seconds (of the frame at 256 of the use data, or of none). Its
	// result is 1.
	p, item := intPtr(a1), intPtr(a2)
	if uint8(AsObjectP(p).ObjClass)&4 == 0 {
		return 1
	}
	v2 := AsObjectP(item).UseData.Ptr
	v3 := (*[65]uint32)(v2)[64]
	if (gameFrame()-v3 > 3*gameFPS() || v3 == 0) && nox_xxx_mapCheck_537110((*nox_object_t)(p), (*nox_object_t)(item)) == 1 {
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p), (*C.char)(v2), 1)
		(*[65]uint32)(v2)[64] = gameFrame()
	}
	return 1
}
