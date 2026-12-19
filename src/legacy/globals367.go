package legacy

/*
#include "GAME4_2.h"
extern uint32_t dword_5d4594_2487712;
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

func spellSound367(id C.int, phase int, target C.int) {
	nox_xxx_aud_501960(int32(nox_xxx_spellGetAud44_424800(int(id), phase)), (*nox_object_t)(intPtr(target)), 0, 0)
}

//export nox_xxx_castSpellWinkORrestoreHealth_52BF20
func nox_xxx_castSpellWinkORrestoreHealth_52BF20(id, owner, caster, source C.int, args *C.int) C.int {
	if *args == 0 {
		return 0
	}
	nox_xxx_unitHPsetOnMax_4EE6F0(*args)
	nox_xxx_aud_501960(754, (*nox_object_t)(intPtr(*args)), 0, 0)
	return 1
}

//export sub_52BF50
func sub_52BF50(id, owner, caster, source C.int, args *C.int) C.int {
	if *args == 0 {
		return 0
	}
	p := intPtr(*args)
	if uint8(AsObjectP(p).ObjClass)&4 != 0 {
		nox_xxx_playerManaAdd_4EEB80((*nox_object_t)(p), C.short((*[5]uint16)(AsObjectP(p).UpdateData)[4]))
		nox_xxx_aud_501960(755, (*nox_object_t)(p), 0, 0)
	}
	return 1
}

//export nox_xxx_castPull_52BFA0
func nox_xxx_castPull_52BFA0(id, owner, caster, source, args, level C.int) C.int {
	power := -GetServer().S().Balance.Float("PullPowerCoeff") * float64(level)
	nox_xxx_mapPushUnitsAround_52E040(unsafe.Pointer(&AsObjectP(intPtr(source)).PosVec), 600, 10, C.float(power), nil, 0, 0)
	spellSound367(id, 0, caster)
	return 1
}

//export nox_xxx_castPush_52C000
func nox_xxx_castPush_52C000(id, owner, caster, source, args, level C.int) C.int {
	power := GetServer().S().Balance.Float("PushPowerCoeff") * float64(level)
	nox_xxx_mapPushUnitsAround_52E040(unsafe.Pointer(&AsObjectP(intPtr(source)).PosVec), 600, 10, C.float(power), nil, 0, 0)
	spellSound367(id, 0, caster)
	return 1
}

//export nox_xxx_castFumble_52C060
func nox_xxx_castFumble_52C060(id, owner, caster, source C.int, args *C.int) C.int {
	if *args == 0 {
		return 0
	}
	target := intPtr(*args)
	class, sub := uint32(AsObjectP(target).ObjClass), uint32(AsObjectP(target).ObjSubClass)
	if class&4 != 0 || class&2 != 0 && sub&0x10 != 0 {
		for item := unsafe.Pointer(AsObjectP(target).InvFirstItem); item != nil; {
			next := unsafe.Pointer(AsObjectP(item).InvNextItem)
			kind := uint32(AsObjectP(item).ObjClass)
			if uint32(AsObjectP(item).ObjFlags)&0x100 != 0 && (kind&0x1001000 != 0 || kind&0x2000000 != 0 && uint8(AsObjectP(item).ObjSubClass)&2 != 0) {
				nox_xxx_invForceDropItem_4ED930(*args, (*C.uint32_t)(item))
			}
			item = next
		}
		ball := memmap.PtrUint32(0x5D4594, 2487728)
		if *ball == 0 {
			*ball = uint32(GetServer().S().Types.IndByID("GameBall"))
		}
		for obj := unsafe.Pointer(AsObjectP(target).Field129); obj != nil; obj = unsafe.Pointer(AsObjectP(obj).Field128) {
			if uint32(AsObjectP(obj).TypeInd) != *ball {
				continue
			}
			nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(&AsObjectP(target).PosVec.X)), (*nox_object_t)(obj), 100)
			nox_xxx_unitClearOwner_4EC300((*nox_object_t)(obj))
			nox_xxx_aud_501960(926, (*nox_object_t)(target), 0, 0)
			break
		}
	} else if class&2 == 0 || sub&0x2000 == 0 {
		nox_xxx_dropAllItems_4EDA40((*C.uint32_t)(target))
		nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(&AsObjectP(intPtr(source)).PosVec.X)), (*nox_object_t)(target), 50)
	}
	spellSound367(id, 1, *args)
	return 1
}

func enchant367(target C.int, buff C.int, key string, power C.char) {
	duration := nox_float2int(C.float(GetServer().S().Balance.Float(key)))
	nox_xxx_buffApplyTo_4FF380((*nox_object_t)(intPtr(target)), buff, C.short(duration), power)
}

//export nox_xxx_castConfuse_52C1E0
func nox_xxx_castConfuse_52C1E0(id, owner, caster, source C.int, args *C.int, level C.char) C.int {
	if *args == 0 {
		return 0
	}
	enchant367(*args, 3, "ConfuseEnchantDuration", level)
	sub_4E7540((*nox_object_t)(intPtr(caster)), (*nox_object_t)(intPtr(*args)))
	return 1
}

//export nox_xxx_castStun_52C2C0
func nox_xxx_castStun_52C2C0(id, owner, caster, source C.int, args *C.int, level C.char) C.int {
	if *args == 0 {
		return 0
	}
	p := intPtr(*args)
	class := uint32(AsObjectP(p).ObjClass)
	slow := class&2 != 0 && AsObjectP(p).Mass > 15
	if class&4 != 0 {
		slow = uint8(AsPlayerP(unitPlayerInfo(p)).PlayerClass()) == 0
	}
	buff := C.int(5)
	if slow {
		buff = 4
	}
	enchant367(*args, buff, "StunEnchantDuration", level)
	sub_4E7540((*nox_object_t)(intPtr(caster)), (*nox_object_t)(p))
	return 1
}

func glyphType367() uint32 {
	if C.dword_5d4594_2487712 == 0 {
		C.dword_5d4594_2487712 = C.uint32_t(GetServer().S().Types.IndByID("Glyph"))
	}
	return uint32(C.dword_5d4594_2487712)
}

//export nox_xxx_castBurn_52C3E0
func nox_xxx_castBurn_52C3E0(id, owner, caster, source, args C.int) C.int {
	glyph := glyphType367()
	if args == 0 || source == 0 {
		return 0
	}
	p := intPtr(source)
	dest := unsafe.Pointer(&(*server.SpellAcceptArg)(intPtr(args)).Pos)
	pos := unsafe.Pointer(&AsObjectP(p).PosVec)
	if uint32(AsObjectP(p).TypeInd) != glyph {
		ray := C.float4{field_0: C.float(AsObjectP(p).PosVec.X), field_4: C.float(AsObjectP(p).PosVec.Y), field_8: C.float(*(*float32)(dest)), field_C: C.float((*[2]float32)(dest)[1])}
		if nox_xxx_traceRay_5374B0(&ray) == 0 {
			if uint8(AsObjectP(p).ObjClass)&4 != 0 {
				msg := C.int(2)
				nox_xxx_netInformTextMsg_4DA0F0(unitPlayer(p), 0, &msg)
			}
			return 0
		}
		pos = dest
	}
	flame := memmap.PtrUint32(0x5D4594, 2487732)
	if *flame == 0 {
		*flame = uint32(GetServer().S().Types.IndByID("MediumFlame"))
	}
	if obj := nox_xxx_newObjectWithTypeInd_4E3450(int(*flame)); obj != nil {
		nox_xxx_createAt_4DAA50(obj, (*nox_object_t)(p), C.float(*(*float32)(pos)), C.float((*[2]float32)(pos)[1]))
		nox_xxx_unitSetDecayTime_511660(obj, nox_float2int(C.float(GetServer().S().Balance.Float("BurnDuration"))))
		nox_xxx_netSparkExplosionFx_5231B0((*C.float)(unsafe.Pointer(&AsObjectP(unsafe.Pointer(obj)).PosVec.X)), 64)
	}
	nox_xxx_audCreate_501A30(int32(nox_xxx_spellGetAud44_424800(int(id), 0)), (*C.float2)(dest), 0, 0)
	return 1
}

//export nox_xxx_useShock_52C5A0
func nox_xxx_useShock_52C5A0(id, owner, caster, source C.int, args *C.int, level C.int) C.int {
	if *args == 0 {
		return 0
	}
	glyph := glyphType367()
	if source != 0 && uint32((*[3]uint16)(intPtr(source))[2]) == glyph {
		damage := nox_float2int(C.float(GetServer().S().Balance.FloatInd("ShockTrapDamage", int(level)-1)))
		ccall.CallVoidInt5(AsObjectP(intPtr(*args)).Damage, int(*args), int(caster), int(caster), int(damage), 9)
	} else {
		enchant367(*args, 22, "ShockEnchantDuration", C.char(level))
	}
	return 1
}

//export nox_xxx_castPoison_52C720
func nox_xxx_castPoison_52C720(id, owner, caster, source C.int, args *C.int, level C.int) C.int {
	if *args == 0 {
		return 0
	}
	nox_xxx_activatePoison_4EE7E0(*args, level, level)
	sub_4E7540((*nox_object_t)(intPtr(caster)), (*nox_object_t)(intPtr(*args)))
	return 1
}

//export nox_xxx_castCurePoison_52CDB0
func nox_xxx_castCurePoison_52CDB0(id, owner, caster, source C.int, args *C.int, level C.int) C.int {
	if *args == 0 {
		return 0
	}
	p := intPtr(*args)
	obj := (*nox_object_t)(p)
	if poison := AsObjectP(p).Poison540; poison != 0 {
		if C.int(poison) > level {
			nox_xxx_updatePoison_4EE8F0(obj, level)
			nox_xxx_netPriMsgToPlayer_4DA2C0(obj, internCStr("ExecSpel.c:PoisonCure"), 0)
		} else {
			nox_xxx_removePoison_4EE9D0(obj)
			nox_xxx_netPriMsgToPlayer_4DA2C0(obj, internCStr("ExecSpel.c:PoisonClean"), 0)
		}
	} else if *args == owner {
		sub_4FD030(*args, C.short(nox_xxx_spellManaCost_4249A0(int(id), 1)))
		return 1
	}
	spellSound367(id, 1, *args)
	return 1
}

//export nox_xxx_castTelekinesis_52D330
func nox_xxx_castTelekinesis_52D330(id, owner, caster, source C.int, args *C.int, level C.char) C.int {
	if *args == 0 {
		return 0
	}
	p := intPtr(*args)
	if uint8(AsObjectP(p).ObjClass)&4 != 0 {
		if hand := nox_xxx_newObjectByTypeID_4E3810(internCStr("TelekinesisHand")); hand != nil {
			obj := (*nox_object_t)(p)
			nox_xxx_createAt_4DAA50(hand, obj, C.float(AsObjectP(p).PosVec.X), C.float(AsObjectP(p).PosVec.Y))
			nox_xxx_buffApplyTo_4FF380(obj, 24, C.short(20*gameFPS()), level)
			nox_xxx_spellCancelDurSpell_4FEB10(24, obj)
			nox_xxx_spellCancelDurSpell_4FEB10(43, obj)
			spellSound367(id, 1, *args)
		}
	}
	return 1
}

// The exported callback receives this seven-word layout from legacy callers.
type radialPush struct {
	center               *types.Pointf
	radius, inner, power float32
	source               *nox_object_t
	callback, context    C.int
}

//export nox_xxx_mapPushUnitsAround_52E040
func nox_xxx_mapPushUnitsAround_52E040(pos unsafe.Pointer, radius, inner, power C.float, source *C.nox_object_t, callback, context C.int) {
	center := (*types.Pointf)(pos)
	push := radialPush{center, float32(max(radius, inner)), float32(inner), float32(power) * 10, source, callback, context}
	extent := types.Ptf(float32(radius), float32(radius))
	bounds := types.Rectf{Min: center.Sub(extent), Max: center.Add(extent)}
	GetServer().S().Map.EachObjAndMissileInRect(bounds, func(obj *server.Object) bool {
		push.apply(C.int(uintptr(obj.CObj())))
		return true
	})
}

//export nox_xxx_unitPushAroundFn_52E0E0
func nox_xxx_unitPushAroundFn_52E0E0(unit C.int, args **C.int) {
	(*radialPush)(unsafe.Pointer(args)).apply(unit)
}

func (push radialPush) apply(unit C.int) {
	if nox_xxx_isObjectMovable_52E020(unit) == 0 {
		return
	}
	p := intPtr(unit)
	obj := (*nox_object_t)(p)
	pos := asObjectS(obj).Pos()
	if !GetServer().S().MapTraceRayAt(*push.center, pos, nil, nil, 0) {
		return
	}
	delta := pos.Sub(*push.center)
	dist := math.Sqrt(float64(delta.Y)*float64(delta.Y)+float64(delta.X*delta.X)) + 0.1
	if dist > float64(push.radius) {
		return
	}
	d := float32(dist)
	power := push.power
	if d > push.inner {
		power = float32((1 - float64((d-push.inner)/(push.radius-push.inner))) * float64(power))
	}
	accel := float32(float64(power) / float64(nox_xxx_objectGetMass_4E4A70(unit)))
	if push.callback != 0 {
		ccall.CallVoidInt3(intPtr(push.callback), int(unit), int(math.Float32bits(d)), int(push.context))
	}
	AsObjectP(p).ForceVec.X = AsObjectP(p).ForceVec.X + accel*delta.X/d
	AsObjectP(p).ForceVec.Y = AsObjectP(p).ForceVec.Y + accel*delta.Y/d
	if uint8(AsObjectP(p).ObjClass)&1 == 0 {
		nox_xxx_unitHasCollideOrUpdateFn_537610(obj)
	}
}
