package legacy

/*
#include "GAME1_1.h"
#include "GAME2.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_3.h"
#include "GAME5_2.h"
#include "common__gamemech__pausefx.h"
#include "server__ability__ability.h"
#include "server__object__health.h"
int nox_common_randomInt_415FA0(int a1, int a2);

static void g345_call_delete(uintptr_t fn, int unit) {
	((void (*)(int))fn)(unit);
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_chest_4EDF00
func nox_xxx_chest_4EDF00(a1, a2 C.int) {
	if a1 == 0 || a2 == 0 {
		return
	}
	v31 := C.nox_xxx_inventoryCountObjects_4E7D30(a1, 0)
	if v31 == 0 {
		return
	}
	p1 := intPtr(a1)
	p2 := intPtr(a2)

	a1a, freeA1a := alloc.New(C.float2{})
	defer freeA1a()
	v34, freeV34 := alloc.New(C.float4{})
	defer freeV34()
	a3, freeA3 := alloc.New([3]C.float2{})
	defer freeA3()

	v2 := uint32(AsObjectP(p1).ObjSubClass)
	if v2&0x100 != 0 {
		a1a.field_0 = -1.0
		a1a.field_4 = -1.0
	} else if v2&0x200 != 0 {
		a1a.field_0 = 1.0
		a1a.field_4 = -1.0
	} else if v2&0x400 != 0 {
		a1a.field_0 = 1.0
		a1a.field_4 = 1.0
	} else if v2&0x800 != 0 {
		a1a.field_0 = -1.0
		a1a.field_4 = 1.0
	} else {
		a1a.field_0 = C.float(AsObjectP(p2).PosVec.X - AsObjectP(p1).PosVec.X)
		a1a.field_4 = C.float(AsObjectP(p2).PosVec.Y - AsObjectP(p1).PosVec.Y)
	}
	C.nox_xxx_utilNormalizeVector_509F20(a1a)
	v3 := float64(C.sub_4EE2A0(a1)) + 4.0 + 15.0
	a3[0].field_0 = C.float(v3*float64(a1a.field_0) + float64(AsObjectP(p1).PosVec.X))
	a3[0].field_4 = C.float(v3*float64(a1a.field_4) + float64(AsObjectP(p1).PosVec.Y))
	v4 := -float64(a1a.field_4)
	v29 := float32(-v4)
	v30 := float32(-a1a.field_0)
	a3[1].field_0 = C.float(v4*30.0 + float64(a3[0].field_0))
	a3[1].field_4 = C.float(float64(a1a.field_0)*30.0 + float64(a3[0].field_4))
	a3[2].field_0 = C.float(float64(v29)*30.0 + float64(a3[0].field_0))
	a3[2].field_4 = C.float(float64(v30)*30.0 + float64(a3[0].field_4))

	v5 := float64(a3[0].field_0) - float64(AsObjectP(p2).PosVec.X)
	v6 := float64(a3[0].field_4) - float64(AsObjectP(p2).PosVec.Y)
	v27 := float32(v6*v6 + v5*v5)
	v7 := float64(a3[1].field_0) - float64(AsObjectP(p2).PosVec.X)
	v8 := float64(a3[1].field_4) - float64(AsObjectP(p2).PosVec.Y)
	v9 := v8*v8 + v7*v7
	v10 := float64(a3[2].field_0) - float64(AsObjectP(p2).PosVec.X)
	v11 := float64(a3[2].field_4) - float64(AsObjectP(p2).PosVec.Y)
	v28 := float32(v11*v11 + v10*v10)

	var v12, v13 C.float
	if float64(v27) >= v9 {
		v13 = a3[1].field_4
		v12 = a3[1].field_0
	} else {
		v12 = a3[0].field_0
		v13 = a3[0].field_4
		a3[0].field_0 = a3[1].field_0
		a3[1].field_0 = v12
		a3[0].field_4 = a3[1].field_4
		v14 := v27
		v27 = float32(v9)
		a3[1].field_4 = v13
		v9 = float64(v14)
	}
	if v9 < float64(v28) {
		v15 := v12
		v12 = a3[2].field_0
		v16 := v13
		v13 = a3[2].field_4
		v9 = float64(v28)
		a3[1].field_0 = a3[2].field_0
		a3[1].field_4 = a3[2].field_4
		a3[2].field_0 = v15
		a3[2].field_4 = v16
	}
	if float64(v27) < v9 {
		v17 := a3[0].field_0
		v18 := a3[0].field_4
		a3[0].field_0 = v12
		a3[0].field_4 = v13
		a3[1].field_0 = v17
		a3[1].field_4 = v18
	}

	v34.field_0 = C.float(AsObjectP(p1).PosVec.X)
	v34.field_4 = C.float(AsObjectP(p1).PosVec.Y)
	v34.field_8 = a3[2].field_0
	v34.field_C = a3[2].field_4
	if C.nox_xxx_mapTraceRay_535250(v34, nil, nil, 1) == 0 {
		a3[2].field_0 = C.float(AsObjectP(p2).PosVec.X)
		a3[2].field_4 = C.float(AsObjectP(p2).PosVec.Y)
	}
	v34.field_8 = a3[1].field_0
	v34.field_C = a3[1].field_4
	if C.nox_xxx_mapTraceRay_535250(v34, nil, nil, 1) == 0 {
		a3[1].field_0 = C.float(AsObjectP(p2).PosVec.X)
		a3[1].field_4 = C.float(AsObjectP(p2).PosVec.Y)
	}
	v34.field_8 = a3[0].field_0
	v34.field_C = a3[0].field_4
	if C.nox_xxx_mapTraceRay_535250(v34, nil, nil, 1) == 0 {
		a3[0].field_0 = C.float(AsObjectP(p2).PosVec.X)
		a3[0].field_4 = C.float(AsObjectP(p2).PosVec.Y)
	}

	if v31 == 1 {
		v23 := C.nox_xxx_inventoryGetFirst_4E7980(a1)
		p23 := intPtr(v23)
		if int8(AsObjectP(p23).Weight) != -1 && (uint8(AsObjectP(p23).ObjClass)&2) == 0 {
			AsObjectP(p23).ObjFlags = object.Flags(uint32(AsObjectP(p23).ObjFlags) | 0x40)
			C.nox_xxx_unit_511810((*C.nox_object_t)(p23))
			nox_xxx_drop_4ED790((*C.nox_object_t)(p1), (*C.nox_object_t)(p23), &a3[0])
		}
	} else {
		v25 := C.nox_xxx_inventoryGetFirst_4E7980(a1)
		v26 := 0
		for v25 != 0 {
			v32 := C.nox_xxx_inventoryGetNext_4E7990(v25)
			p25 := intPtr(v25)
			if int8(AsObjectP(p25).Weight) != -1 && (uint8(AsObjectP(p25).ObjClass)&2) == 0 {
				AsObjectP(p25).ObjFlags = object.Flags(uint32(AsObjectP(p25).ObjFlags) | 0x40)
				C.nox_xxx_unit_511810((*C.nox_object_t)(p25))
				nox_xxx_drop_4ED790((*C.nox_object_t)(p1), (*C.nox_object_t)(p25), &a3[v26])
				v26++
				if v26 >= 3 {
					v26 = 0
				}
			}
			v25 = v32
		}
	}
}

//export nox_xxx_unitDamageClear_4EE5E0
func nox_xxx_unitDamageClear_4EE5E0(unitp *C.nox_object_t, damageAmount C.int) {
	if unitp == nil {
		return
	}
	p := unsafe.Pointer(unitp)
	unit := C.int(uintptr(p))
	healthData := unsafe.Pointer(AsObjectP(p).HealthData)
	if healthData == nil {
		return
	}
	if (*[3]uint16)(healthData)[2] == 0 || (noxflags.HasEngine(noxflags.EngineGodMode) && (uint8(AsObjectP(p).ObjClass)&4) != 0) {
		return
	}
	if (uint8(AsObjectP(p).ObjClass) & 4) != 0 {
		v3 := AsObjectP(p).UpdateData
		if v3 != nil {
			if uint8(asPlayerUpdate(v3).Player.PlayerClass()) == 0 && asPlayerUpdate(v3).HarpoonTarg != nil {
				C.nox_xxx_harpoonBreakForPlr_537520(unitp)
			}
		}
	}
	curHP := *(*uint16)(unsafe.Pointer(AsObjectP(p).HealthData))
	if int32(curHP) > int32(damageAmount) {
		nox_xxx_unitSetHP_4E4560(unitp, C.ushort(int32(curHP)-int32(damageAmount)))
	} else {
		nox_xxx_unitSetHP_4E4560(unitp, 0)
		v4 := uint32(AsObjectP(p).ObjFlags)
		if (v4 & 0x8000) == 0 {
			AsObjectP(p).ObjFlags = object.Flags(v4 | 0x8000)
			C.nox_xxx_spellBuffOff_4FF5B0(unitp, 16)
			if C.nox_xxx_unitIsZombie_534A40(unit) == 0 {
				C.nox_xxx_soloMonsterKillReward_4EE500_obj_health(unit)
			}
			if (uint8(AsObjectP(p).ObjClass) & 2) != 0 {
				C.nox_xxx_monsterCallDieFn_50A3D0((*C.uint32_t)(p))
			} else {
				deleteOverride := uintptr(uint32(uintptr(AsObjectP(p).Death)))
				if deleteOverride != 0 {
					C.g345_call_delete(C.uintptr_t(deleteOverride), unit)
				} else {
					C.nox_xxx_delayedDeleteObject_4E5CC0(unitp)
				}
			}
		}
	}
	if (uint8(AsObjectP(p).ObjClass) & 2) != 0 {
		C.nox_xxx_mobInformOwnerHP_4EE4C0(unitp)
	}
}

//export nox_xxx_activatePoison_4EE7E0
func nox_xxx_activatePoison_4EE7E0(a1, a2, a3 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	p1 := intPtr(a1)
	obj1 := (*C.nox_object_t)(p1)
	v3 := int32(AsObjectP(p1).Poison540)
	if (uint8(AsObjectP(p1).ObjFlags) & 2) != 0 {
		return 0
	}
	if C.nox_xxx_testUnitBuffs_4FF350(obj1, 23) != 0 {
		return 0
	}
	v5 := uint32(AsObjectP(p1).ObjClass)
	if (v5&4) != 0 && (uint8(asPlayerUpdate(AsObjectP(p1).UpdateData).Player.Field3680)&1) == 1 {
		return 0
	}
	if (v5 & 2) != 0 {
		if (uint32(AsObjectP(p1).ObjSubClass) & 0x200) != 0 {
			return 0
		}
	}
	v10 := float32(float64(C.nox_xxx_getPoisonDmg_4E0040((*C.uint32_t)(p1))) * 100.0)
	v7 := int32(nox_float2int(C.float(v10)))
	if int32(C.nox_common_randomInt_415FA0(0, 100)) < v7 {
		cs, freeCs := alloc.CString("Health.c:ResistPoison")
		C.nox_xxx_netPriMsgToPlayer_4DA2C0(obj1, (*C.char)(unsafe.Pointer(cs)), 0)
		freeCs()
		return 0
	}
	v8 := v3 + int32(a2)
	if v8 <= int32(a3) {
		if v8 != v3 {
			C.nox_xxx_setSomePoisonData_4EEA90(a1, C.int(v8))
			C.nox_xxx_aud_501960(100, obj1, 0, 0)
		}
	} else if v3 <= int32(a3) {
		v8 = int32(a3)
		if v8 != v3 {
			C.nox_xxx_setSomePoisonData_4EEA90(a1, C.int(v8))
			C.nox_xxx_aud_501960(100, obj1, 0, 0)
		}
	} else {
		v8 = v3
	}
	if v3 == 0 && v8 > 0 {
		v9 := unsafe.Pointer(AsObjectP(p1).HealthData)
		if v9 != nil {
			(*[5]uint32)(v9)[4] = GetServer().S().Frame()
		}
	}
	return 1
}

//export nox_xxx_playerManaAdd_4EEB80
func nox_xxx_playerManaAdd_4EEB80(unitp *C.nox_object_t, amount C.short) C.ushort {
	p := unsafe.Pointer(unitp)
	result := uint16(uintptr(p))
	if p != nil && (uint8(AsObjectP(p).ObjClass)&4) != 0 {
		manaData := AsObjectP(p).UpdateData
		currentMana := int16(asPlayerUpdate(manaData).ManaCur)
		maxMana := asPlayerUpdate(manaData).ManaMax
		asPlayerUpdate(manaData).ManaPrev = uint16(currentMana)
		newAmount := uint16(int16(amount) + currentMana)
		asPlayerUpdate(manaData).ManaCur = newAmount
		if newAmount > maxMana {
			asPlayerUpdate(manaData).ManaCur = maxMana
		}
		C.nox_xxx_protectMana_56F9E0(C.int(asPlayerUpdate(manaData).Player.ProtUnitManaCur), amount)
		result = asPlayerUpdate(manaData).ManaMax
		if asPlayerUpdate(manaData).ManaCur > result {
			r := C.nox_xxx_protectPlayerHPMana_56F870(C.int(asPlayerUpdate(manaData).Player.ProtUnitManaCur), C.ushort(result))
			result = uint16(uintptr(unsafe.Pointer(r)))
		}
	}
	return C.ushort(result)
}

//export nox_xxx_playerManaSub_4EEBF0
func nox_xxx_playerManaSub_4EEBF0(unit, amount C.int) *C.uint32_t {
	p := intPtr(unit)
	result := (*C.uint32_t)(p)
	if p != nil && (uint8(AsObjectP(p).ObjClass)&4) != 0 {
		resPtr := AsObjectP(p).UpdateData
		result = (*C.uint32_t)(resPtr)
		if !noxflags.HasEngine(noxflags.EngineGodMode) {
			currentMana := asPlayerUpdate(resPtr).ManaCur
			asPlayerUpdate(resPtr).ManaPrev = currentMana
			if int32(currentMana) > int32(amount) {
				asPlayerUpdate(resPtr).ManaCur = uint16(int32(currentMana) - int32(amount))
			} else {
				asPlayerUpdate(resPtr).ManaCur = 0
			}
			pl := unsafe.Pointer(asPlayerUpdate(resPtr).Player)
			if int32(asPlayerUpdate(resPtr).ManaCur) > int32(amount) {
				result = C.nox_xxx_protectMana_56F9E0(C.int(AsPlayerP(pl).ProtUnitManaCur), C.short(-int16(amount)))
			} else {
				result = C.nox_xxx_protectMana_56F9E0(C.int(AsPlayerP(pl).ProtUnitManaCur), C.short(-int16(asPlayerUpdate(resPtr).ManaCur)))
			}
		}
	}
	return result
}

//export nox_xxx_playerManaRefresh_4EECF0
func nox_xxx_playerManaRefresh_4EECF0(unit C.int) *C.uint32_t {
	p := intPtr(unit)
	result := (*C.uint32_t)(p)
	if p != nil && (uint8(AsObjectP(p).ObjClass)&4) != 0 {
		manaData := AsObjectP(p).UpdateData
		v3 := unsafe.Pointer(asPlayerUpdate(manaData).Player)
		asPlayerUpdate(manaData).ManaPrev = asPlayerUpdate(manaData).ManaCur
		v4 := int16(asPlayerUpdate(manaData).ManaMax)
		asPlayerUpdate(manaData).ManaCur = uint16(v4)
		result = C.nox_xxx_protectMana_56F9E0(C.int(AsPlayerP(v3).ProtUnitManaCur), C.short(v4))
	}
	return result
}

//export nox_xxx_abilGivePlayerAll_4EED40
func nox_xxx_abilGivePlayerAll_4EED40(a1 C.int, a2 C.char, a3 C.int) {
	if a1 == 0 || int8(a2) <= 0 {
		return
	}
	p1 := intPtr(a1)
	pl := (*server.Player)(unsafe.Pointer(asPlayerUpdate(AsObjectP(p1).UpdateData).Player))
	n := int(int8(a2))
	tbl := unsafe.Slice((*int32)(memmap.PtrOff(0x587000, 206108)), n)
	for i, val := range tbl {
		if val != 0 {
			if noxflags.HasGame(4096) || C.nox_xxx_isQuest_4D6F50() != 0 || C.sub_4D6F70() != 0 {
				pl.SpellLvl[i] = 0
			} else {
				C.nox_xxx_abilityRewardServ_4FB9C0_ability(a1, C.int(val), a3)
			}
		}
	}
}

func float4Arr(f C.float4) [4]float32 {
	return [4]float32{float32(f.field_0), float32(f.field_4), float32(f.field_8), float32(f.field_C)}
}

//export nox_xxx_plrReadVals_4EEDC0
func nox_xxx_plrReadVals_4EEDC0(a1p *C.nox_object_t, a2 C.int) C.int {
	const maxLevel = 10
	p2 := unsafe.Pointer(a1p)
	v2 := C.int(uintptr(p2))
	v3 := AsObjectP(p2).UpdateData
	v23 := int32(0)
	v4 := unsafe.Pointer(asPlayerUpdate(v3).Player)
	v26 := float4Arr(C.sub_57B350())
	v5 := float4Arr(C.nox_xxx_plrGetMaxVarsPtr_57B360(C.int(uint8(AsPlayerP(v4).PlayerClass()))))
	v25 := float4Arr(C.nox_xxx_plrGetMaxVarsPtr_57B360(0))

	if noxflags.HasGame(0x2000) {
		AsObjectP(p2).HealthData.Max = uint16(nox_float2int(C.float(v5[0])))
		v6 := nox_float2int16_abs(C.float(v5[0]))
		nox_xxx_unitSetHP_4E4560(a1p, C.ushort(v6))
		asPlayerUpdate(v3).ManaMax = uint16(nox_float2int(C.float(v5[1])))
		asPlayerUpdate(v3).ManaCur = uint16(nox_float2int(C.float(v5[1])))
		AsPlayerP(v4).Info().SetField2239(uint32(nox_float2int(C.float(v5[3]))))
		v16 := v5[2]
		AsObjectP(p2).SpeedBase = float32(float64(v5[2]) * 0.000099999997)
		AsPlayerP(v4).Info().SetField2235(uint32(nox_float2int(C.float(v16))))
		if uint8(AsPlayerP(v4).PlayerClass()) == 0 && !noxflags.HasGame(4096) && C.sub_4D6F30() == 0 {
			nox_xxx_abilGivePlayerAll_4EED40(v2, 10, 0)
		}
	} else {
		v7 := int8(AsPlayerP(v4).Level)
		if v7 > maxLevel {
			v7 = maxLevel
		}
		v24 := v7
		v22 := float32(float64(int32(v7) - 1))
		v17 := float32(float64(v5[0]-v26[0])*float64(v22)/(float64(maxLevel)-1) + float64(v26[0]) + 0.5)
		AsObjectP(p2).HealthData.Max = uint16(nox_float2int(C.float(v17)))
		nox_xxx_unitSetHP_4E4560(a1p, C.ushort(AsObjectP(p2).HealthData.Max))
		v8 := float64(v5[1]-v26[1])*float64(v22)/(float64(maxLevel)-1) + float64(v26[1])
		if v8 > float64(v5[1]) {
			v8 = float64(v5[1])
		}
		v18 := float32(v8 + 0.5)
		v9 := uint16(nox_float2int(C.float(v18)))
		asPlayerUpdate(v3).ManaMax = v9
		asPlayerUpdate(v3).ManaCur = v9
		v19 := float32(float64(v5[3]-v26[3])*float64(v22)/(float64(maxLevel)-1) + float64(v26[3]) + 0.5)
		AsPlayerP(v4).Info().SetField2239(uint32(nox_float2int(C.float(v19))))
		v10 := float64(v5[2]-v26[2])*float64(v22)/(float64(maxLevel)-1) + float64(v26[2])
		AsObjectP(p2).SpeedBase = float32(v10 * 0.000099999997)
		v20 := float32(v10 + 0.5)
		AsPlayerP(v4).Info().SetField2235(uint32(nox_float2int(C.float(v20))))
		if uint8(AsPlayerP(v4).PlayerClass()) == 0 {
			nox_xxx_abilGivePlayerAll_4EED40(v2, C.char(v24), a2)
		}
	}

	AsObjectP(p2).Mass = float32(float64(int32(AsPlayerP(v4).Info().Field2239()))/float64(v25[3])*20.0 + 10.0)
	pl := unsafe.Pointer(asPlayerUpdate(v3).Player)
	capVal := uint16(int64((float64(int32(AsPlayerP(v4).Info().Field2239()))/float64(v25[3])*1250.0 + 750.0) * memmap.Float64(0x581450, 10216)))
	(*[1827]uint16)(pl)[1826] = capVal
	AsObjectP(p2).CarryCapacity = uint16(AsPlayerP(pl).Field3652)
	C.sub_56F780(C.int(AsPlayerP(pl).ProtPlayerField2239), C.int(AsPlayerP(v4).Info().Field2239()))
	C.sub_56F780(C.int(AsPlayerP(pl).ProtPlayerField2235), C.int(AsPlayerP(v4).Info().Field2235()))
	C.nox_xxx_protectPlayerHPMana_56F870(C.int(AsPlayerP(pl).ProtUnitManaMax), C.ushort(asPlayerUpdate(v3).ManaMax))
	C.nox_xxx_protectPlayerHPMana_56F870(C.int(AsPlayerP(pl).ProtUnitHPMax), C.ushort(AsObjectP(p2).HealthData.Max))

	for i := unsafe.Pointer(AsObjectP(p2).InvFirstItem); i != nil; i = unsafe.Pointer(AsObjectP(i).InvNextItem) {
		v23 += int32(AsObjectP(i).Weight)
	}
	if v23 > int32(AsObjectP(p2).CarryCapacity) {
		AsPlayerP(v4).Field3656 = 1
	} else {
		AsPlayerP(v4).Field3656 = 0
	}
	v13 := (*server.Player)(unsafe.Pointer(asPlayerUpdate(v3).Player))
	v21 := C.int((*[1158]uint32)(unsafe.Pointer(v13))[1157])
	v14 := C.nox_wcslen((*C.wchar2_t)(unsafe.Pointer(v13.Info())))
	result := C.sub_56FB00((*C.int)(unsafe.Pointer((*server.Player)(unsafe.Pointer(asPlayerUpdate(v3).Player)).Info())), C.uint(2*v14), v21)
	(*[2185]uint8)(v4)[2184] = 1
	return result
}

//export sub_4EF140
func sub_4EF140(a1 C.int) C.int {
	const maxLevel = 10
	p1 := intPtr(a1)
	v1 := unsafe.Pointer(asPlayerUpdate(AsObjectP(p1).UpdateData).Player)
	if noxflags.HasGame(0x2000) {
		v2 := C.int(AsPlayerP(v1).ProtPlayerLevel)
		AsPlayerP(v1).Level = maxLevel
		C.sub_56F820(v2, 0xA)
		return nox_xxx_plrReadVals_4EEDC0((*C.nox_object_t)(p1), 0)
	}
	cs, freeCs := alloc.CString("XPTable")
	defer freeCs()
	var i int
	for i = 0; i <= maxLevel; i++ {
		if float32(C.nox_xxx_gamedataGetFloatTable_419D70((*C.char)(unsafe.Pointer(cs)), C.int(i))) > AsObjectP(p1).Experience {
			break
		}
	}
	v5 := C.int(AsPlayerP(v1).ProtPlayerLevel)
	AsPlayerP(v1).Level = uint8(i - 1)
	C.sub_56F820(v5, C.uchar(i-1))
	return nox_xxx_plrReadVals_4EEDC0((*C.nox_object_t)(p1), 0)
}

//export sub_4EF410
func sub_4EF410(a1 C.int, a2 C.uchar) {
	const maxLevel = 10
	p1 := intPtr(a1)
	v2 := int8(a2)
	v3 := unsafe.Pointer(asPlayerUpdate(AsObjectP(p1).UpdateData).Player)
	if v2 > maxLevel {
		v2 = maxLevel
		a2 = maxLevel
	}
	cs, freeCs := alloc.CString("XPTable")
	defer freeCs()
	AsObjectP(p1).Experience = float32(C.nox_xxx_gamedataGetFloatTable_419D70((*C.char)(unsafe.Pointer(cs)), C.int(v2)))
	v7 := C.float(C.nox_xxx_gamedataGetFloatTable_419D70((*C.char)(unsafe.Pointer(cs)), C.int(v2)))
	C.sub_56F8C0(C.int(AsPlayerP(v3).ProtUnitExperience), v7)
	C.sub_4D81A0(a1)
	v6 := C.int(AsPlayerP(v3).ProtPlayerLevel)
	AsPlayerP(v3).Level = uint8(v2)
	C.sub_56F820(v6, a2)
	nox_xxx_plrReadVals_4EEDC0((*C.nox_object_t)(p1), 0)
	if noxflags.HasGame(2048) && uint8(AsPlayerP(v3).PlayerClass()) == 0 {
		pl3 := (*server.Player)(v3)
		for v4 := C.int(1); v4 < 6; v4++ {
			if pl3.SpellLvl[v4] != 0 {
				C.nox_xxx_book_45DBE0(unsafe.Pointer(uintptr(3)), v4, v4-1)
			}
		}
	}
	if noxflags.HasGame(2048) {
		C.sub_57AF30(a1, 0)
	}
}
