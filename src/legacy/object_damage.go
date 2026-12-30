package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

// Canonical permanent descriptors for server.Object.Damage and DamageSound callbacks.
var (
	damageFuncDefault     = server.NewDamage("nox_xxx_damageDefaultProc_4E0B30", damageDefaultAdapter)
	damageFuncSkeleton    = server.NewDamage("sub_4E23C0", damageSkeletonAdapter)
	damageFuncPlayer      = server.NewDamage("nox_server_handler_PlayerDamage_4E17B0", damagePlayerAdapter)
	damageFuncStone       = server.NewDamage("sub_4E24B0", damageStoneAdapter)
	damageFuncMechGolem   = server.NewDamage("sub_4E24E0", damageMechGolemAdapter)
	damageFuncFlammable   = server.NewDamage("nox_xxx_damageFlammable_4E2520", damageFlammableAdapter)
	damageFuncBlackPowder = server.NewDamage("nox_xxx_damageBlackPowder_4E2560", damageBlackPowderAdapter)
	damageFuncArmor       = server.NewDamage("nox_xxx_damageArmor_4E1500", damageArmorAdapter)
	damageFuncWeapon      = server.NewDamage("sub_4E14B0", damageWeaponAdapter)
	damageFuncBall        = server.NewDamage("sub_4E14A0", damageBallAdapter)
	damageFuncMonsterGen  = server.NewDamage("nox_xxx_damageMonsterGen_4E27D0", damageMonsterGenAdapter)

	damageSoundFuncDefault = server.NewDamageSound("nox_xxx_soundDefaultDamageSound_532E20", damageSoundDefaultAdapter)
	damageSoundFuncPlayer  = server.NewDamageSound("nox_xxx_soundPlayerDamageSound_5328B0", damageSoundPlayerAdapter)
)

func damageDefaultAdapter(obj, who, a3 *server.Object, dmg int, typ object.DamageType) int {
	return int(nox_xxx_damageDefaultProc_4E0B30(int32(uintptr(obj.CObj())), int32(uintptr(who.CObj())), int32(uintptr(a3.CObj())), int32(dmg), int32(typ)))
}

func damageSkeletonAdapter(obj, who, a3 *server.Object, dmg int, typ object.DamageType) int {
	return int(sub_4E23C0(int32(uintptr(obj.CObj())), int32(uintptr(who.CObj())), int32(uintptr(a3.CObj())), int32(dmg), int32(typ)))
}

func damagePlayerAdapter(obj, who, a3 *server.Object, dmg int, typ object.DamageType) int {
	return int(nox_server_handler_PlayerDamage_4E17B0(int32(uintptr(obj.CObj())), int32(uintptr(who.CObj())), int32(uintptr(a3.CObj())), int32(dmg), int32(typ)))
}

func damageStoneAdapter(obj, who, a3 *server.Object, dmg int, typ object.DamageType) int {
	return int(sub_4E24B0(int32(uintptr(obj.CObj())), int32(uintptr(who.CObj())), int32(uintptr(a3.CObj())), int32(dmg), int32(typ)))
}

func damageMechGolemAdapter(obj, who, a3 *server.Object, dmg int, typ object.DamageType) int {
	return int(sub_4E24E0(int32(uintptr(obj.CObj())), int32(uintptr(who.CObj())), int32(uintptr(a3.CObj())), int32(dmg), int32(typ)))
}

func damageFlammableAdapter(obj, who, a3 *server.Object, dmg int, typ object.DamageType) int {
	return int(nox_xxx_damageFlammable_4E2520(int32(uintptr(obj.CObj())), int32(uintptr(who.CObj())), int32(uintptr(a3.CObj())), int32(dmg), int32(typ)))
}

func damageBlackPowderAdapter(obj, who, a3 *server.Object, dmg int, typ object.DamageType) int {
	return int(nox_xxx_damageBlackPowder_4E2560(int32(uintptr(obj.CObj())), int32(uintptr(who.CObj())), int32(uintptr(a3.CObj())), int32(dmg), int32(typ)))
}

func damageArmorAdapter(obj, who, a3 *server.Object, dmg int, typ object.DamageType) int {
	return int(nox_xxx_damageArmor_4E1500(int32(uintptr(obj.CObj())), int32(uintptr(who.CObj())), int32(uintptr(a3.CObj())), int32(dmg), int32(typ)))
}

func damageWeaponAdapter(obj, who, a3 *server.Object, dmg int, typ object.DamageType) int {
	return int(sub_4E14B0(int32(uintptr(obj.CObj())), int32(uintptr(who.CObj())), int32(uintptr(a3.CObj())), int32(dmg), int32(typ)))
}

func damageBallAdapter(_, _, _ *server.Object, _ int, _ object.DamageType) int {
	return int(sub_4E14A0())
}

func damageMonsterGenAdapter(obj, who, a3 *server.Object, dmg int, typ object.DamageType) int {
	return int(nox_xxx_damageMonsterGen_4E27D0(int32(uintptr(obj.CObj())), int32(uintptr(who.CObj())), int32(uintptr(a3.CObj())), int32(dmg), int32(typ)))
}

func damageSoundDefaultAdapter(obj, src *server.Object) int {
	return Nox_xxx_soundDefaultDamageSound_532E20(obj, src)
}

func damageSoundPlayerAdapter(obj, src *server.Object) int {
	return Nox_xxx_soundPlayerDamageSound_5328B0(obj, src)
}

func init() {
	server.RegisterObjectDamage("DefaultDamage", damageFuncDefault)
	server.RegisterObjectDamage("SkeletonDamage", damageFuncSkeleton)
	server.RegisterObjectDamage("PlayerDamage", damageFuncPlayer)
	server.RegisterObjectDamage("StoneDamage", damageFuncStone)
	server.RegisterObjectDamage("MechGolemDamage", damageFuncMechGolem)
	server.RegisterObjectDamage("FlammableDamage", damageFuncFlammable)
	server.RegisterObjectDamage("BlackPowderDamage", damageFuncBlackPowder)
	server.RegisterObjectDamage("ArmorDamage", damageFuncArmor)
	server.RegisterObjectDamage("WeaponDamage", damageFuncWeapon)
	server.RegisterObjectDamage("BallDamage", damageFuncBall)
	server.RegisterObjectDamage("MonsterGeneratorDamage", damageFuncMonsterGen)

	server.RegisterObjectDamageSound("DefaultDamageSound", damageSoundFuncDefault)
	server.RegisterObjectDamageSound("PlayerDamageSound", damageSoundFuncPlayer)
}

func callDamage(fn *server.DamageFunc, obj, who, src unsafe.Pointer, dmg, typ int32) int32 {
	if fn == nil {
		return 0
	}
	return int32(fn.Func()(AsObjectP(obj), AsObjectP(who), AsObjectP(src), int(dmg), object.DamageType(typ)))
}

func callDamageSound(fn *server.DamageSoundFunc, obj, src unsafe.Pointer) int32 {
	if fn == nil {
		return 0
	}
	return int32(fn.Func()(AsObjectP(obj), AsObjectP(src)))
}
