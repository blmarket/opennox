package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func nox_xxx_chest_4EDF00(a1 int32, a2 *server.Object) {
	if a1 == 0 || a2 == nil {
		return
	}
	v31 := nox_xxx_inventoryCountObjects_4E7D30((*server.Object)(intPtr(a1)), 0)
	if v31 == 0 {
		return
	}
	p1 := intPtr(a1)

	a1a, freeA1a := alloc.New(float2{})
	defer freeA1a()
	v34, freeV34 := alloc.New(float4{})
	defer freeV34()
	a3, freeA3 := alloc.New([3]float2{})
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
		a1a.field_0 = float32(a2.PosVec.X - AsObjectP(p1).PosVec.X)
		a1a.field_4 = float32(a2.PosVec.Y - AsObjectP(p1).PosVec.Y)
	}
	nox_xxx_utilNormalizeVector_509F20(a1a)
	v3 := float64(sub_4EE2A0((*server.Object)(intPtr(a1)))) + 4.0 + 15.0
	a3[0].field_0 = float32(v3*float64(a1a.field_0) + float64(AsObjectP(p1).PosVec.X))
	a3[0].field_4 = float32(v3*float64(a1a.field_4) + float64(AsObjectP(p1).PosVec.Y))
	v4 := -float64(a1a.field_4)
	v29 := float32(-v4)
	v30 := float32(-a1a.field_0)
	a3[1].field_0 = float32(v4*30.0 + float64(a3[0].field_0))
	a3[1].field_4 = float32(float64(a1a.field_0)*30.0 + float64(a3[0].field_4))
	a3[2].field_0 = float32(float64(v29)*30.0 + float64(a3[0].field_0))
	a3[2].field_4 = float32(float64(v30)*30.0 + float64(a3[0].field_4))

	v5 := float64(a3[0].field_0) - float64(a2.PosVec.X)
	v6 := float64(a3[0].field_4) - float64(a2.PosVec.Y)
	v27 := float32(v6*v6 + v5*v5)
	v7 := float64(a3[1].field_0) - float64(a2.PosVec.X)
	v8 := float64(a3[1].field_4) - float64(a2.PosVec.Y)
	v9 := v8*v8 + v7*v7
	v10 := float64(a3[2].field_0) - float64(a2.PosVec.X)
	v11 := float64(a3[2].field_4) - float64(a2.PosVec.Y)
	v28 := float32(v11*v11 + v10*v10)

	var v12, v13 float32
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

	v34.field_0 = float32(AsObjectP(p1).PosVec.X)
	v34.field_4 = float32(AsObjectP(p1).PosVec.Y)
	v34.field_8 = a3[2].field_0
	v34.field_C = a3[2].field_4
	if nox_xxx_mapTraceRay_535250(v34, nil, nil, 1) == 0 {
		a3[2].field_0 = float32(a2.PosVec.X)
		a3[2].field_4 = float32(a2.PosVec.Y)
	}
	v34.field_8 = a3[1].field_0
	v34.field_C = a3[1].field_4
	if nox_xxx_mapTraceRay_535250(v34, nil, nil, 1) == 0 {
		a3[1].field_0 = float32(a2.PosVec.X)
		a3[1].field_4 = float32(a2.PosVec.Y)
	}
	v34.field_8 = a3[0].field_0
	v34.field_C = a3[0].field_4
	if nox_xxx_mapTraceRay_535250(v34, nil, nil, 1) == 0 {
		a3[0].field_0 = float32(a2.PosVec.X)
		a3[0].field_4 = float32(a2.PosVec.Y)
	}

	if v31 == 1 {
		v23 := nox_xxx_inventoryGetFirst_4E7980((*server.Object)(intPtr(a1)))
		p23 := intPtr(v23)
		if int8(AsObjectP(p23).Weight) != -1 && (uint8(AsObjectP(p23).ObjClass)&2) == 0 {
			AsObjectP(p23).ObjFlags = object.Flags(uint32(AsObjectP(p23).ObjFlags) | 0x40)
			nox_xxx_unit_511810((*nox_object_t)(p23))
			nox_xxx_drop_4ED790((*nox_object_t)(p1), (*nox_object_t)(p23), &a3[0])
		}
	} else {
		v25 := nox_xxx_inventoryGetFirst_4E7980((*server.Object)(intPtr(a1)))
		v26 := 0
		for v25 != 0 {
			v32 := nox_xxx_inventoryGetNext_4E7990((*server.Object)(intPtr(v25)))
			p25 := intPtr(v25)
			if int8(AsObjectP(p25).Weight) != -1 && (uint8(AsObjectP(p25).ObjClass)&2) == 0 {
				AsObjectP(p25).ObjFlags = object.Flags(uint32(AsObjectP(p25).ObjFlags) | 0x40)
				nox_xxx_unit_511810((*nox_object_t)(p25))
				nox_xxx_drop_4ED790((*nox_object_t)(p1), (*nox_object_t)(p25), &a3[v26])
				v26++
				if v26 >= 3 {
					v26 = 0
				}
			}
			v25 = v32
		}
	}
}

func nox_xxx_unitDamageClear_4EE5E0(unitp *nox_object_t, damageAmount int32) {
	if unitp == nil {
		return
	}
	p := unsafe.Pointer(unitp)
	unit := int32(uintptr(p))
	healthData := AsObjectP(p).HealthData
	if healthData == nil {
		return
	}
	if healthData.Max == 0 || (noxflags.HasEngine(noxflags.EngineGodMode) && (uint8(AsObjectP(p).ObjClass)&4) != 0) {
		return
	}
	if (uint8(AsObjectP(p).ObjClass) & 4) != 0 {
		v3 := AsObjectP(p).UpdateData
		if v3 != nil {
			if uint8(asPlayerUpdate(v3).Player.PlayerClass()) == 0 && asPlayerUpdate(v3).HarpoonTarg != nil {
				nox_xxx_harpoonBreakForPlr_537520(unitp)
			}
		}
	}
	curHP := healthData.Cur
	if int32(curHP) > int32(damageAmount) {
		nox_xxx_unitSetHP_4E4560(unitp, uint16(int32(curHP)-int32(damageAmount)))
	} else {
		nox_xxx_unitSetHP_4E4560(unitp, 0)
		v4 := uint32(AsObjectP(p).ObjFlags)
		if (v4 & 0x8000) == 0 {
			AsObjectP(p).ObjFlags = object.Flags(v4 | 0x8000)
			nox_xxx_spellBuffOff_4FF5B0(unitp, 16)
			if nox_xxx_unitIsZombie_534A40((*server.Object)(intPtr(unit))) == 0 {
				nox_xxx_soloMonsterKillReward_4EE500_obj_health((*server.Object)(intPtr(unit)))
			}
			if (uint8(AsObjectP(p).ObjClass) & 2) != 0 {
				nox_xxx_monsterCallDieFn_50A3D0((*uint32)(p))
			} else {
				deleteOverride := uintptr(uint32(uintptr(AsObjectP(p).Death)))
				if deleteOverride != 0 {
					g345_call_delete(uint32(deleteOverride), unit)
				} else {
					nox_xxx_delayedDeleteObject_4E5CC0(unitp)
				}
			}
		}
	}
	if (uint8(AsObjectP(p).ObjClass) & 2) != 0 {
		nox_xxx_mobInformOwnerHP_4EE4C0(unitp)
	}
}

func nox_xxx_activatePoison_4EE7E0(a1, a2, a3 int32) int32 {
	if a1 == 0 {
		return 0
	}
	p1 := intPtr(a1)
	obj1 := (*nox_object_t)(p1)
	v3 := int32(AsObjectP(p1).Poison540)
	if (uint8(AsObjectP(p1).ObjFlags) & 2) != 0 {
		return 0
	}
	if nox_xxx_testUnitBuffs_4FF350(obj1, 23) != 0 {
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
	v10 := float32(float64(nox_xxx_getPoisonDmg_4E0040((*uint32)(p1))) * 100.0)
	v7 := int32(nox_float2int(float32(v10)))
	if int32(nox_common_randomInt_415FA0(0, 100)) < v7 {
		cs, freeCs := alloc.CString("Health.c:ResistPoison")
		nox_xxx_netPriMsgToPlayer_4DA2C0(obj1, (*int8)(unsafe.Pointer(cs)), 0)
		freeCs()
		return 0
	}
	v8 := v3 + int32(a2)
	if v8 <= int32(a3) {
		if v8 != v3 {
			nox_xxx_setSomePoisonData_4EEA90(a1, int32(v8))
			nox_xxx_aud_501960(100, obj1, 0, 0)
		}
	} else if v3 <= int32(a3) {
		v8 = int32(a3)
		if v8 != v3 {
			nox_xxx_setSomePoisonData_4EEA90(a1, int32(v8))
			nox_xxx_aud_501960(100, obj1, 0, 0)
		}
	} else {
		v8 = v3
	}
	if v3 == 0 && v8 > 0 {
		if v9 := AsObjectP(p1).HealthData; v9 != nil {
			v9.Field16 = GetServer().S().Frame()
		}
	}
	return 1
}

func nox_xxx_playerManaAdd_4EEB80(unitp *nox_object_t, amount int16) uint16 {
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
		nox_xxx_protectMana_56F9E0(int32(asPlayerUpdate(manaData).Player.ProtUnitManaCur), amount)
		result = asPlayerUpdate(manaData).ManaMax
		if asPlayerUpdate(manaData).ManaCur > result {
			r := nox_xxx_protectPlayerHPMana_56F870(int32(asPlayerUpdate(manaData).Player.ProtUnitManaCur), uint16(result))
			result = uint16(uintptr(unsafe.Pointer(r)))
		}
	}
	return uint16(result)
}

func nox_xxx_playerManaSub_4EEBF0(unit, amount int32) *uint32 {
	p := intPtr(unit)
	result := (*uint32)(p)
	if p != nil && (uint8(AsObjectP(p).ObjClass)&4) != 0 {
		resPtr := AsObjectP(p).UpdateData
		result = (*uint32)(resPtr)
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
				result = nox_xxx_protectMana_56F9E0(int32(AsPlayerP(pl).ProtUnitManaCur), int16(-int16(amount)))
			} else {
				result = nox_xxx_protectMana_56F9E0(int32(AsPlayerP(pl).ProtUnitManaCur), int16(-int16(asPlayerUpdate(resPtr).ManaCur)))
			}
		}
	}
	return result
}

func nox_xxx_playerManaRefresh_4EECF0(unit int32) *uint32 {
	p := intPtr(unit)
	result := (*uint32)(p)
	if p != nil && (uint8(AsObjectP(p).ObjClass)&4) != 0 {
		manaData := AsObjectP(p).UpdateData
		v3 := unsafe.Pointer(asPlayerUpdate(manaData).Player)
		asPlayerUpdate(manaData).ManaPrev = asPlayerUpdate(manaData).ManaCur
		v4 := int16(asPlayerUpdate(manaData).ManaMax)
		asPlayerUpdate(manaData).ManaCur = uint16(v4)
		result = nox_xxx_protectMana_56F9E0(int32(AsPlayerP(v3).ProtUnitManaCur), int16(v4))
	}
	return result
}

func nox_xxx_abilGivePlayerAll_4EED40(a1 int32, a2 int8, a3 int32) {
	if a1 == 0 || int8(a2) <= 0 {
		return
	}
	p1 := intPtr(a1)
	pl := (*server.Player)(unsafe.Pointer(asPlayerUpdate(AsObjectP(p1).UpdateData).Player))
	n := int(int8(a2))
	tbl := unsafe.Slice((*int32)(memmap.PtrOff(0x587000, 206108)), n)
	for i, val := range tbl {
		if val != 0 {
			if noxflags.HasGame(4096) || nox_xxx_isQuest_4D6F50() != 0 || sub_4D6F70() != 0 {
				pl.SpellLvl[i] = 0
			} else {
				nox_xxx_abilityRewardServ_4FB9C0_ability(a1, int32(val), a3)
			}
		}
	}
}

func float4Arr(f float4) [4]float32 {
	return [4]float32{float32(f.field_0), float32(f.field_4), float32(f.field_8), float32(f.field_C)}
}

func nox_xxx_plrReadVals_4EEDC0(a1p *nox_object_t, a2 int32) int32 {
	const maxLevel = 10
	p2 := unsafe.Pointer(a1p)
	v2 := int32(uintptr(p2))
	v3 := AsObjectP(p2).UpdateData
	v23 := int32(0)
	v4 := unsafe.Pointer(asPlayerUpdate(v3).Player)
	v26 := float4Arr(sub_57B350())
	v5 := float4Arr(nox_xxx_plrGetMaxVarsPtr_57B360(int(uint8(AsPlayerP(v4).PlayerClass()))))
	v25 := float4Arr(nox_xxx_plrGetMaxVarsPtr_57B360(0))

	if noxflags.HasGame(0x2000) {
		AsObjectP(p2).HealthData.Max = uint16(nox_float2int(float32(v5[0])))
		v6 := nox_float2int16_abs(float32(v5[0]))
		nox_xxx_unitSetHP_4E4560(a1p, uint16(v6))
		asPlayerUpdate(v3).ManaMax = uint16(nox_float2int(float32(v5[1])))
		asPlayerUpdate(v3).ManaCur = uint16(nox_float2int(float32(v5[1])))
		AsPlayerP(v4).Info().SetField2239(uint32(nox_float2int(float32(v5[3]))))
		v16 := v5[2]
		AsObjectP(p2).SpeedBase = float32(float64(v5[2]) * 0.000099999997)
		AsPlayerP(v4).Info().SetField2235(uint32(nox_float2int(float32(v16))))
		if uint8(AsPlayerP(v4).PlayerClass()) == 0 && !noxflags.HasGame(4096) && sub_4D6F30() == 0 {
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
		AsObjectP(p2).HealthData.Max = uint16(nox_float2int(float32(v17)))
		nox_xxx_unitSetHP_4E4560(a1p, uint16(AsObjectP(p2).HealthData.Max))
		v8 := float64(v5[1]-v26[1])*float64(v22)/(float64(maxLevel)-1) + float64(v26[1])
		if v8 > float64(v5[1]) {
			v8 = float64(v5[1])
		}
		v18 := float32(v8 + 0.5)
		v9 := uint16(nox_float2int(float32(v18)))
		asPlayerUpdate(v3).ManaMax = v9
		asPlayerUpdate(v3).ManaCur = v9
		v19 := float32(float64(v5[3]-v26[3])*float64(v22)/(float64(maxLevel)-1) + float64(v26[3]) + 0.5)
		AsPlayerP(v4).Info().SetField2239(uint32(nox_float2int(float32(v19))))
		v10 := float64(v5[2]-v26[2])*float64(v22)/(float64(maxLevel)-1) + float64(v26[2])
		AsObjectP(p2).SpeedBase = float32(v10 * 0.000099999997)
		v20 := float32(v10 + 0.5)
		AsPlayerP(v4).Info().SetField2235(uint32(nox_float2int(float32(v20))))
		if uint8(AsPlayerP(v4).PlayerClass()) == 0 {
			nox_xxx_abilGivePlayerAll_4EED40(v2, int8(v24), a2)
		}
	}

	AsObjectP(p2).Mass = float32(float64(int32(AsPlayerP(v4).Info().Field2239()))/float64(v25[3])*20.0 + 10.0)
	pl := asPlayerUpdate(v3).Player
	capVal := uint16(int64((float64(int32(AsPlayerP(v4).Info().Field2239()))/float64(v25[3])*1250.0 + 750.0) * memmap.Float64(0x581450, 10216)))
	pl.Field3652 = pl.Field3652&0xFFFF0000 | uint32(capVal)
	AsObjectP(p2).CarryCapacity = uint16(pl.Field3652)
	sub_56F780(int32(pl.ProtPlayerField2239), int32(AsPlayerP(v4).Info().Field2239()))
	sub_56F780(int32(pl.ProtPlayerField2235), int32(AsPlayerP(v4).Info().Field2235()))
	nox_xxx_protectPlayerHPMana_56F870(int32(pl.ProtUnitManaMax), uint16(asPlayerUpdate(v3).ManaMax))
	nox_xxx_protectPlayerHPMana_56F870(int32(pl.ProtUnitHPMax), uint16(AsObjectP(p2).HealthData.Max))

	for i := unsafe.Pointer(AsObjectP(p2).InvFirstItem); i != nil; i = unsafe.Pointer(AsObjectP(i).InvNextItem) {
		v23 += int32(AsObjectP(i).Weight)
	}
	if v23 > int32(AsObjectP(p2).CarryCapacity) {
		AsPlayerP(v4).Field3656 = 1
	} else {
		AsPlayerP(v4).Field3656 = 0
	}
	v13 := asPlayerUpdate(v3).Player
	v21 := int32(v13.ProtPlayerOrigName)
	v14 := nox_wcslen((*uint16)(unsafe.Pointer(v13.Info())))
	result := sub_56FB00((*int32)(unsafe.Pointer(v13.Info())), uint32(2*v14), v21)
	AsPlayerP(v4).StatsPending = 1
	return result
}

func sub_4EF140(a1 int32) int32 {
	const maxLevel = 10
	p1 := intPtr(a1)
	v1 := unsafe.Pointer(asPlayerUpdate(AsObjectP(p1).UpdateData).Player)
	if noxflags.HasGame(0x2000) {
		v2 := int32(AsPlayerP(v1).ProtPlayerLevel)
		AsPlayerP(v1).Level = maxLevel
		sub_56F820(v2, 0xA)
		return nox_xxx_plrReadVals_4EEDC0((*nox_object_t)(p1), 0)
	}
	cs, freeCs := alloc.CString("XPTable")
	defer freeCs()
	var i int
	for i = 0; i <= maxLevel; i++ {
		if float32(nox_xxx_gamedataGetFloatTable_419D70((*int8)(unsafe.Pointer(cs)), int(i))) > AsObjectP(p1).Experience {
			break
		}
	}
	v5 := int32(AsPlayerP(v1).ProtPlayerLevel)
	AsPlayerP(v1).Level = uint8(i - 1)
	sub_56F820(v5, uint8(i-1))
	return nox_xxx_plrReadVals_4EEDC0((*nox_object_t)(p1), 0)
}

func sub_4EF410(a1 int32, a2 uint8) {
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
	AsObjectP(p1).Experience = float32(nox_xxx_gamedataGetFloatTable_419D70((*int8)(unsafe.Pointer(cs)), int(v2)))
	v7 := float32(nox_xxx_gamedataGetFloatTable_419D70((*int8)(unsafe.Pointer(cs)), int(v2)))
	sub_56F8C0(int32(AsPlayerP(v3).ProtUnitExperience), v7)
	sub_4D81A0((*server.Object)(intPtr(a1)))
	v6 := int32(AsPlayerP(v3).ProtPlayerLevel)
	AsPlayerP(v3).Level = uint8(v2)
	sub_56F820(v6, a2)
	nox_xxx_plrReadVals_4EEDC0((*nox_object_t)(p1), 0)
	if noxflags.HasGame(2048) && uint8(AsPlayerP(v3).PlayerClass()) == 0 {
		pl3 := (*server.Player)(v3)
		for v4 := int32(1); v4 < 6; v4++ {
			if pl3.SpellLvl[v4] != 0 {
				nox_xxx_book_45DBE0(unsafe.Pointer(uintptr(3)), v4, v4-1)
			}
		}
	}
	if noxflags.HasGame(2048) {
		sub_57AF30(a1, 0)
	}
}
