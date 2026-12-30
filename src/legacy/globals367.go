package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/funcptr"
	"github.com/opennox/opennox/v1/server"
)

type RadialPushFunc = funcptr.Callback[func(unit int32, distBits uint32, ctx int32)]

func spellSound367(id int32, phase int, target *nox_object_t) {
	nox_xxx_aud_501960(int32(nox_xxx_spellGetAud44_424800(int(id), phase)), target, 0, 0)
}

func nox_xxx_castSpellWinkORrestoreHealth_52BF20(id, owner, caster, source int32, args *int32) int32 {
	if *args == 0 {
		return 0
	}
	nox_xxx_unitHPsetOnMax_4EE6F0(*args)
	nox_xxx_aud_501960(754, (*nox_object_t)(intPtr(*args)), 0, 0)
	return 1
}

func sub_52BF50(id, owner, caster, source int32, args *int32) int32 {
	if *args == 0 {
		return 0
	}
	p := intPtr(*args)
	if uint8(AsObjectP(p).ObjClass)&4 != 0 {
		nox_xxx_playerManaAdd_4EEB80((*nox_object_t)(p), int16(asPlayerUpdate(AsObjectP(p).UpdateData).ManaMax))
		nox_xxx_aud_501960(755, (*nox_object_t)(p), 0, 0)
	}
	return 1
}

func nox_xxx_castPull_52BFA0(id int32, owner int32, caster *nox_object_t, source *server.Object, args int32, level int32) int32 {
	power := -GetServer().S().Balance.Float("PullPowerCoeff") * float64(level)
	nox_xxx_mapPushUnitsAround_52E040(&source.PosVec, 600, 10, float32(power), nil, nil, 0)
	spellSound367(id, 0, caster)
	return 1
}

func nox_xxx_castPush_52C000(id int32, owner int32, caster *nox_object_t, source *server.Object, args int32, level int32) int32 {
	power := GetServer().S().Balance.Float("PushPowerCoeff") * float64(level)
	nox_xxx_mapPushUnitsAround_52E040(&source.PosVec, 600, 10, float32(power), nil, nil, 0)
	spellSound367(id, 0, caster)
	return 1
}

func nox_xxx_castFumble_52C060(id int32, owner int32, caster int32, source *server.Object, args *int32) int32 {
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
				nox_xxx_invForceDropItem_4ED930(*args, (*nox_object_t)(item))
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
			nox_xxx_objectApplyForce_52DF80((*float32)(unsafe.Pointer(&AsObjectP(target).PosVec.X)), (*nox_object_t)(obj), 100)
			nox_xxx_unitClearOwner_4EC300((*nox_object_t)(obj))
			nox_xxx_aud_501960(926, (*nox_object_t)(target), 0, 0)
			break
		}
	} else if class&2 == 0 || sub&0x2000 == 0 {
		nox_xxx_dropAllItems_4EDA40((*uint32)(target))
		nox_xxx_objectApplyForce_52DF80((*float32)(unsafe.Pointer(&source.PosVec.X)), (*nox_object_t)(target), 50)
	}
	spellSound367(id, 1, (*nox_object_t)(intPtr(*args)))
	return 1
}

func enchant367(target *nox_object_t, buff int32, key string, power int8) {
	duration := nox_float2int(float32(GetServer().S().Balance.Float(key)))
	nox_xxx_buffApplyTo_4FF380(target, buff, int16(duration), power)
}

func nox_xxx_castConfuse_52C1E0(id int32, owner int32, caster *nox_object_t, source int32, args *int32, level int8) int32 {
	if *args == 0 {
		return 0
	}
	enchant367((*nox_object_t)(intPtr(*args)), 3, "ConfuseEnchantDuration", level)
	sub_4E7540(caster, (*nox_object_t)(intPtr(*args)))
	return 1
}

func nox_xxx_castStun_52C2C0(id int32, owner int32, caster *nox_object_t, source int32, args *int32, level int8) int32 {
	if *args == 0 {
		return 0
	}
	p := intPtr(*args)
	class := uint32(AsObjectP(p).ObjClass)
	slow := class&2 != 0 && AsObjectP(p).Mass > 15
	if class&4 != 0 {
		slow = uint8(unitPlayerInfo((*server.Object)(p)).PlayerClass()) == 0
	}
	buff := int32(5)
	if slow {
		buff = 4
	}
	enchant367((*nox_object_t)(intPtr(*args)), buff, "StunEnchantDuration", level)
	sub_4E7540(caster, (*nox_object_t)(p))
	return 1
}

func glyphType367() uint32 {
	if dword_5d4594_2487712 == 0 {
		dword_5d4594_2487712 = uint32(GetServer().S().Types.IndByID("Glyph"))
	}
	return uint32(dword_5d4594_2487712)
}

func nox_xxx_castBurn_52C3E0(id int32, owner int32, caster int32, source int32, args *server.SpellAcceptArg) int32 {
	glyph := glyphType367()
	if args == nil || source == 0 {
		return 0
	}
	p := intPtr(source)
	dest := &args.Pos
	pos := &AsObjectP(p).PosVec
	if uint32(AsObjectP(p).TypeInd) != glyph {
		ray := float4{field_0: float32(AsObjectP(p).PosVec.X), field_4: float32(AsObjectP(p).PosVec.Y), field_8: float32(dest.X), field_C: float32(dest.Y)}
		if nox_xxx_traceRay_5374B0(&ray) == 0 {
			if uint8(AsObjectP(p).ObjClass)&4 != 0 {
				msg := int32(2)
				nox_xxx_netInformTextMsg_4DA0F0(unitPlayer((*server.Object)(p)), 0, &msg)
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
		nox_xxx_createAt_4DAA50(obj, (*nox_object_t)(p), float32(pos.X), float32(pos.Y))
		nox_xxx_unitSetDecayTime_511660(obj, nox_float2int(float32(GetServer().S().Balance.Float("BurnDuration"))))
		nox_xxx_netSparkExplosionFx_5231B0((*float32)(unsafe.Pointer(&AsObjectP(unsafe.Pointer(obj)).PosVec.X)), 64)
	}
	nox_xxx_audCreate_501A30(int32(nox_xxx_spellGetAud44_424800(int(id), 0)), (*float2)(unsafe.Pointer(dest)), 0, 0)
	return 1
}

func nox_xxx_useShock_52C5A0(id int32, owner int32, caster int32, source *server.Object, args *int32, level int32) int32 {
	if *args == 0 {
		return 0
	}
	glyph := glyphType367()
	if source != nil && uint32(source.TypeInd) == glyph {
		damage := nox_float2int(float32(GetServer().S().Balance.FloatInd("ShockTrapDamage", int(level)-1)))
		callDamage(AsObjectP(intPtr(*args)).Damage, intPtr(*args), intPtr(caster), intPtr(caster), int32(damage), 9)
	} else {
		enchant367((*nox_object_t)(intPtr(*args)), 22, "ShockEnchantDuration", int8(level))
	}
	return 1
}

func nox_xxx_castPoison_52C720(id int32, owner int32, caster *nox_object_t, source int32, args *int32, level int32) int32 {
	if *args == 0 {
		return 0
	}
	nox_xxx_activatePoison_4EE7E0(*args, level, level)
	sub_4E7540(caster, (*nox_object_t)(intPtr(*args)))
	return 1
}

func nox_xxx_castCurePoison_52CDB0(id, owner, caster, source int32, args *int32, level int32) int32 {
	if *args == 0 {
		return 0
	}
	p := intPtr(*args)
	obj := (*nox_object_t)(p)
	if poison := AsObjectP(p).Poison540; poison != 0 {
		if int32(poison) > level {
			nox_xxx_updatePoison_4EE8F0(obj, level)
			nox_xxx_netPriMsgToPlayer_4DA2C0(obj, internCStr("ExecSpel.c:PoisonCure"), 0)
		} else {
			nox_xxx_removePoison_4EE9D0(obj)
			nox_xxx_netPriMsgToPlayer_4DA2C0(obj, internCStr("ExecSpel.c:PoisonClean"), 0)
		}
	} else if *args == owner {
		sub_4FD030(*args, int16(nox_xxx_spellManaCost_4249A0(int(id), 1)))
		return 1
	}
	spellSound367(id, 1, (*nox_object_t)(intPtr(*args)))
	return 1
}

func nox_xxx_castTelekinesis_52D330(id, owner, caster, source int32, args *int32, level int8) int32 {
	if *args == 0 {
		return 0
	}
	p := intPtr(*args)
	if uint8(AsObjectP(p).ObjClass)&4 != 0 {
		if hand := nox_xxx_newObjectByTypeID_4E3810(internCStr("TelekinesisHand")); hand != nil {
			obj := (*nox_object_t)(p)
			nox_xxx_createAt_4DAA50(hand, obj, float32(AsObjectP(p).PosVec.X), float32(AsObjectP(p).PosVec.Y))
			nox_xxx_buffApplyTo_4FF380(obj, 24, int16(20*gameFPS()), level)
			nox_xxx_spellCancelDurSpell_4FEB10(24, obj)
			nox_xxx_spellCancelDurSpell_4FEB10(43, obj)
			spellSound367(id, 1, (*nox_object_t)(intPtr(*args)))
		}
	}
	return 1
}

// The exported callback receives this seven-word layout from legacy callers.
type radialPush struct {
	center               *types.Pointf
	radius, inner, power float32
	source               *nox_object_t
	callback             *RadialPushFunc
	context              int32
}

func nox_xxx_mapPushUnitsAround_52E040(pos *types.Pointf, radius, inner, power float32, source *nox_object_t, callback *RadialPushFunc, context int32) {
	center := pos
	push := radialPush{center, float32(max(radius, inner)), float32(inner), float32(power) * 10, source, callback, context}
	extent := types.Ptf(float32(radius), float32(radius))
	bounds := types.Rectf{Min: center.Sub(extent), Max: center.Add(extent)}
	GetServer().S().Map.EachObjAndMissileInRect(bounds, func(obj *server.Object) bool {
		push.apply(int32(uintptr(obj.CObj())))
		return true
	})
}

func nox_xxx_unitPushAroundFn_52E0E0(unit int32, args *radialPush) {
	args.apply(unit)
}

func (push radialPush) apply(unit int32) {
	if nox_xxx_isObjectMovable_52E020((*server.Object)(intPtr(unit))) == 0 {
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
	accel := float32(float64(power) / float64(nox_xxx_objectGetMass_4E4A70((*server.Object)(intPtr(unit)))))
	if push.callback != nil {
		push.callback.Func()(unit, math.Float32bits(d), push.context)
	}
	AsObjectP(p).ForceVec.X = AsObjectP(p).ForceVec.X + accel*delta.X/d
	AsObjectP(p).ForceVec.Y = AsObjectP(p).ForceVec.Y + accel*delta.Y/d
	if uint8(AsObjectP(p).ObjClass)&1 == 0 {
		nox_xxx_unitHasCollideOrUpdateFn_537610(obj)
	}
}
