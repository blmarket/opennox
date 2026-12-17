package legacy

/*
#include "GAME4_3.h"
extern uint32_t dword_5d4594_2487804;
*/
import "C"

import (
	"slices"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

func spellOwnsType(owner *nox_object_t, ids []uint32) bool {
	for it := asObjectS(owner).Field129; it != nil; it = it.Field128 {
		if slices.Contains(ids, uint32(it.TypeInd)) {
			return true
		}
	}
	return false
}

func spellTypeID(off uintptr, name string) uint32 {
	id := memmap.PtrUint32(0x5D4594, off)
	if *id == 0 {
		*id = uint32(GetServer().S().Types.IndByID(name))
	}
	return *id
}

// Fists and meteors also check the extra ray flag outside quest mode.
func spellDestination(source, args C.int, falling bool) (types.Pointf, bool) {
	p := intPtr(source)
	dest := (*server.SpellAcceptArg)(intPtr(args)).Pos
	flags := server.MapTraceFlags(9)
	if falling && !bool(nox_common_gameFlags_check_40A5C0(2048)) {
		flags = 73
	}
	ok := GetServer().S().MapTraceRayAt(asObjectS((*nox_object_t)(p)).Pos(), dest, nil, nil, flags)
	if !ok && ldU8(p, 8)&4 != 0 {
		msg := C.int(2)
		nox_xxx_netInformTextMsg_4DA0F0(unitPlayer(p), 0, &msg)
	}
	return dest, ok
}

func spawnFallingSpell(typ uint32, owner, level C.int, dest types.Pointf, damage, speed string) *nox_object_t {
	obj := nox_xxx_newObjectWithTypeInd_4E3450(int(typ))
	if obj != nil {
		p := unsafe.Pointer(obj)
		bal := &GetServer().S().Balance
		amount := nox_float2int(C.float(bal.FloatInd(damage, int(level)-1)))
		stU32(ldPtr(p, 748), 0, uint32(amount))
		nox_xxx_createAt_4DAA50(obj, (*nox_object_t)(intPtr(owner)), C.float(dest.X), C.float(dest.Y))
		if speed != "" {
			stU32(p, 20, ldU32(p, 20)|0x20)
			nox_xxx_unitRaise_4E46F0(obj, 255)
			stF32(p, 108, -float32(bal.Float(speed)))
		}
	}
	return obj
}

//export nox_xxx_castFist_52D3C0
func nox_xxx_castFist_52D3C0(id, owner, caster, source, args, level C.int) C.int {
	ids := (*[5]uint32)(memmap.PtrOff(0x5D4594, 2487740))
	if init := memmap.PtrUint32(0x5D4594, 2487736); *init == 0 {
		for i, name := range []string{"SmallFist", "MediumFist", "LargeFist", "LargeFist", "LargeFist"} {
			ids[i] = uint32(GetServer().S().Types.IndByID(name))
		}
		*init = 1
	}
	player := (*nox_object_t)(intPtr(caster))
	if spellOwnsType(player, ids[:]) {
		nox_xxx_netPriMsgToPlayer_4DA2C0(player, internCStr("ExecSpel.c:TooManyFists"), 0)
		return 0
	}
	dest, ok := spellDestination(source, args, true)
	if !ok || level < 1 || level > 5 {
		return 0
	}
	if obj := spawnFallingSpell(ids[level-1], source, level, dest, "FistOfVengeanceDamage", "FistSpeed"); obj != nil {
		p := unsafe.Pointer(obj)
		stU32(p, 16, ldU32(p, 16)|0x800000)
		stF32(p, 116, 9)
		spellSound367(id, 0, source)
	}
	return 1
}

//export nox_xxx_spellCastCleansingFlame_52D5C0
func nox_xxx_spellCastCleansingFlame_52D5C0(id C.int, owner, caster, source *C.nox_object_t, args unsafe.Pointer, level C.int) C.int {
	ids := (*[10]uint32)(memmap.PtrOff(0x5D4594, 2487760))
	if ids[0] == 0 {
		for i, name := range []string{"SmallFlameCleanse", "SmallFlameCleanse", "MediumFlameCleanse", "FlameCleanse", "LargeFlameCleanse", "SmallBlueFlameCleanse", "SmallBlueFlameCleanse", "MediumBlueFlameCleanse", "BlueFlameCleanse", "LargeBlueFlameCleanse"} {
			ids[i] = uint32(GetServer().S().Types.IndByID(name))
		}
	}
	if owner != nil && spellOwnsType(owner, ids[:]) {
		nox_xxx_netPriMsgToPlayer_4DA2C0(caster, internCStr("plyrspel.c:TooManySpells"), 0)
		return 0
	}
	if !nox_common_gameFlags_check_40A5C0(2048) {
		level = 4
	}
	offset := 0
	if id != 10 {
		offset = 5
	}
	for range 48 {
		n := int(level) - nox_common_randomInt_415FA0(0, 1)
		if n < 1 || n > 5 {
			continue
		}
		flame := nox_xxx_newObjectWithTypeInd_4E3450(int(ids[offset+n-1]))
		if flame != nil {
			launchCleanseFlame(source, flame)
		}
	}
	spellSound367(id, 0, C.int(uintptr(unsafe.Pointer(source))))
	return 1
}

func launchCleanseFlame(source, flame *nox_object_t) {
	p := unsafe.Pointer(flame)
	dir := nox_common_randomInt_415FA0(0, 255)
	stU16(p, 124, uint16(dir))
	distance := float64(ldF32(p, 176)) + float64(ldF32(unsafe.Pointer(source), 176)) + 4
	vec := memmap.PtrOff(0x587000, 194136+uintptr(dir)*8)
	dx, dy := ldF32(vec, 0), ldF32(vec, 4)
	start := asObjectS(source).Pos()
	dest := types.Ptf(float32(float64(start.X)+distance*float64(dx)), float32(float64(start.Y)+distance*float64(dy)))
	if !GetServer().S().MapTraceRayAt(start, dest, nil, nil, 65) {
		nox_xxx_delayedDeleteObject_4E5CC0(flame)
		return
	}
	nox_xxx_createAt_4DAA50(flame, source, C.float(dest.X), C.float(dest.Y))
	stU16(p, 126, ldU16(p, 124))
	asObjectS(flame).VelVec = types.Ptf(4*dx, 4*dy)
	fps := int(gameFPS())
	stU32(p, 136, gameFrame()+uint32(nox_common_randomInt_415FA0(3*fps, 6*fps)))
	stF32(p, 156, start.X)
	stF32(p, 160, start.Y)
	stU32(p, 744, uint32(uintptr(C.nox_xxx_updateFlameCleanse_53D510)))
	nox_xxx_unitAddToUpdatable_4DA8D0(flame)
	stF32(p, 112, 0)
	stU32(p, 8, ldU32(p, 8)|0x40000000)
	nox_xxx_netClientPredictLinear_523530(C.int(uintptr(p)))
}

//export nox_xxx_castMeteorShower_52D8A0
func nox_xxx_castMeteorShower_52D8A0(id, owner, caster, source, args, level C.int) C.int {
	typ := spellTypeID(2487800, "MeteorShower")
	dest, ok := spellDestination(source, args, true)
	if !ok {
		return 0
	}
	if spawnFallingSpell(typ, caster, level, dest, "MeteorDamage", "") != nil {
		spellSound367(id, 0, caster)
	}
	return 1
}

//export nox_xxx_castMeteor_52D9D0
func nox_xxx_castMeteor_52D9D0(id, owner, caster, source, args, level C.int) C.int {
	if C.dword_5d4594_2487804 == 0 {
		C.dword_5d4594_2487804 = C.uint32_t(GetServer().S().Types.IndByID("Meteor"))
	}
	typ := uint32(C.dword_5d4594_2487804)
	player := (*nox_object_t)(intPtr(caster))
	if spellOwnsType(player, []uint32{typ}) {
		nox_xxx_netPriMsgToPlayer_4DA2C0(player, internCStr("ExecSpel.c:TooManyMeteors"), 0)
		return 0
	}
	dest, ok := spellDestination(source, args, true)
	if !ok {
		return 0
	}
	if spawnFallingSpell(typ, caster, level, dest, "MeteorDamage", "MeteorSpeed") != nil {
		nox_xxx_audCreate_501A30(int32(nox_xxx_spellGetAud44_424800(int(id), 0)), (*C.float2)(unsafe.Pointer(&(*server.SpellAcceptArg)(intPtr(args)).Pos)), 0, 0)
	}
	return 1
}

//export nox_xxx_castToxicCloud_52DB60
func nox_xxx_castToxicCloud_52DB60(id, owner, caster, source, args C.int) C.int {
	typ := spellTypeID(2487808, "ToxicCloud")
	dest, ok := spellDestination(source, args, false)
	if !ok {
		return 0
	}
	obj := nox_xxx_newObjectWithTypeInd_4E3450(int(typ))
	if obj != nil {
		data := ldPtr(unsafe.Pointer(obj), 748)
		nox_xxx_createAt_4DAA50(obj, (*nox_object_t)(intPtr(caster)), C.float(dest.X), C.float(dest.Y))
		lifetime := GetServer().S().Balance.Float("ToxicCloudLifetime") * float64(gameFPS())
		stU32(data, 0, uint32(nox_float2int(C.float(lifetime))))
	}
	spellSound367(id, 0, C.int(uintptr(unsafe.Pointer(obj))))
	return 1
}

//export nox_xxx_spellArachna_52DC80
func nox_xxx_spellArachna_52DC80(id, owner, caster, source, args C.int) C.int {
	typ := spellTypeID(2487812, "ArachnaphobiaFocus")
	dest, ok := spellDestination(source, args, false)
	if !ok {
		return 0
	}
	if obj := nox_xxx_newObjectWithTypeInd_4E3450(int(typ)); obj != nil {
		nox_xxx_createAt_4DAA50(obj, (*nox_object_t)(intPtr(caster)), C.float(dest.X), C.float(dest.Y))
	}
	return 1
}

//export sub_52DD50
func sub_52DD50(id, owner, caster, source C.int, args unsafe.Pointer) C.int {
	target := C.int(ldU32(args, 0))
	if target == 0 {
		return 0
	}
	obj := (*nox_object_t)(intPtr(target))
	if nox_xxx_unitGetHP_4EE780(obj) == nox_xxx_unitGetMaxHP_4EE7A0(target) && owner == target {
		sub_4FD030(caster, C.short(nox_xxx_spellManaCost_4249A0(int(id), 1)))
		return 1
	}
	amount := float32(GetServer().S().Balance.Float("LesserHealAmount"))
	if caster != 0 && ldU8(intPtr(caster), 8)&4 != 0 {
		switch ldU8(unitPlayerInfo(intPtr(caster)), 2251) {
		case 0:
			amount *= float32(get_nox_xxx_warriorMaxHealth_587000_312784())
		case 1:
			amount *= float32(get_nox_xxx_wizardMaxHealth_587000_312816())
		case 2:
			amount *= float32(get_nox_xxx_conjurerMaxHealth_587000_312800())
		}
	}
	nox_xxx_unitAdjustHP_4EE460(obj, nox_float2int(C.float(amount)))
	spellSound367(id, 1, C.int(ldU32(args, 0)))
	return 1
}

//export nox_xxx_castEquake_52DE40
func nox_xxx_castEquake_52DE40(id, owner, caster, source, args, level C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 2487700) = uint32(level)
	s := GetServer().S()
	pos := unsafe.Pointer(&AsObjectP(intPtr(source)).PosVec)
	s.Map.EachObjInCircle(AsPointf(pos), float32(s.Balance.Float("EarthquakeRange")), func(it *server.Object) bool {
		nox_xxx_equakeDamage_52DEC0(C.int(uintptr(it.CObj())), source)
		return true
	})
	spellSound367(id, 0, source)
	jiggle := s.Balance.FloatInd("EarthquakeJiggle", int(level)-1)
	nox_xxx_earthquakeSend_4D9110((*C.float)(pos), nox_float2int(C.float(jiggle)))
	return 1
}

//export nox_xxx_equakeDamage_52DEC0
func nox_xxx_equakeDamage_52DEC0(target, source C.int) C.short {
	src := (*nox_object_t)(intPtr(source))
	owner := uintptr(unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580(src)))
	if target == source {
		return C.short(owner)
	}
	p := intPtr(target)
	if flags := ldU32(p, 16); flags&0x4000 != 0 {
		return C.short(flags)
	}
	obj := (*nox_object_t)(p)
	if nox_xxx_unitGetHP_4EE780(obj) == 0 {
		return 0
	}
	dist := float32(nox_xxx_calcDistance_4E6C00(obj, src))
	bal := &GetServer().S().Balance
	factor := float32(1 - float64(dist)/bal.Float("EarthquakeRange"))
	level := memmap.Uint32(0x5D4594, 2487700)
	damage := bal.FloatInd("EarthquakeDamage", int(level)-1) * float64(factor)
	return C.short(ccall.CallIntInt5(ldPtr(p, 716), int(target), int(owner), int(source), int(int64(damage)), 11))
}
