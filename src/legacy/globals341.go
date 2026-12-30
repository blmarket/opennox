package legacy

import (
	"math"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type spellFlyUpdate341 struct {
	Caster   uint32 // 0
	Target   uint32 // 4
	Owner    uint32 // 8
	SpellID  uint32 // 12
	SpellLvl uint32 // 16
}

var (
	_ = [1]struct{}{}[unsafe.Offsetof(spellFlyUpdate341{}.Target)-4]
	_ = [1]struct{}{}[unsafe.Offsetof(spellFlyUpdate341{}.Owner)-8]
	_ = [1]struct{}{}[unsafe.Offsetof(spellFlyUpdate341{}.SpellID)-12]
	_ = [1]struct{}{}[unsafe.Offsetof(spellFlyUpdate341{}.SpellLvl)-16]
)

func nox_xxx_collideExit_4E9090(a1, a2, a3 int32) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	s := GetServer().S()
	if dword_5d4594_1567960 == 0 {
		cs, freeCs := alloc.CString("Glyph")
		dword_5d4594_1567960 = uint32(nox_xxx_getNameId_4E3AA0((*int8)(unsafe.Pointer(cs))))
		freeCs()
	}
	if a2 == 0 || byte(AsObjectP(p2).ObjClass)&4 == 0 {
		return
	}
	v5 := AsObjectP(p2).UpdateData
	v6 := AsObjectP(p1).CollideData
	v19 := (*int8)(v6)
	if noxflags.HasGame(4096) && (asPlayerUpdate(v5).Field78 != 0 || asPlayerUpdate(v5).Field79 != 0) {
		return
	}
	if byte(AsObjectP(p1).ObjSubClass)&2 != 0 && sub_4D75E0() == 0 {
		return
	}
	if sub_4DCC90() == 1 {
		return
	}
	if sub_4DCC10((*nox_object_t)(p2)) == 0 {
		return
	}
	if nox_xxx_checkGameFlagPause_413A50() == 1 {
		return
	}
	if *(*uint8)(v6) == 0 && !noxflags.HasGame(4096) {
		return
	}
	if uint8(asPlayerUpdate(v5).Player.PlayerClass()) == 1 {
		for it := AsObjectP(p2).Field129; it != nil; it = it.Field128 {
			if uint32(it.TypeInd) == uint32(dword_5d4594_1567960) && it.InvHolder == nil {
				nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(unsafe.Pointer(it)))
				v8 := uint8(asPlayerUpdate(v5).CurTraps)
				if v8 != 0 {
					asPlayerUpdate(v5).CurTraps = asPlayerUpdate(v5).CurTraps&^0xff | uint32(v8-1)
				}
			}
		}
	}
	sub_4DCBF0(1)
	if noxflags.HasGame(2048) {
		cs, freeCs := alloc.CString("WORKING")
		nox_setSaveFileName_4DB130((*int8)(unsafe.Pointer(cs)))
		freeCs()
		sub_4DB170(1, p1, 0)
		return
	}
	v9 := int32(1)
	var v10 *int8
	if noxflags.HasGame(4096) {
		v10 = nox_xxx_getQuestMapFile_4D0F60()
		v19 = v10
	} else {
		v10 = v19
	}
	if noxflags.HasGame(4096) {
		for v11 := int32(1); v11 < 6; v11++ {
			if nox_common_playerIsAbilityActive_4FC250((*nox_object_t)(p2), int(v11)) != 0 {
				sub_4FC300((*nox_object_t)(p2), int(v11))
			}
		}
		v13 := uint32(AsObjectP(p1).ObjSubClass)
		if v13&1 != 0 {
			v14 := uint32(nox_game_getQuestStage_4E3CC0()) + 1
			sub_4D60E0(a2)
			pl := asPlayerUpdate(v5).Player
			if pl.Field4696 < v14 {
				pl.Field4696 = v14
				sub_4D7450(int32(pl.PlayerInd), int16(pl.Field4696))
			}
			asPlayerUpdate(v5).Field78 = uint32(a1)
			asPlayerUpdate(v5).Field79 = 0
			nox_xxx_playerSetState_4FA020((*nox_object_t)(p2), 13)
			nox_xxx_playerGoObserver_4E6860((*nox_playerInfo)(unsafe.Pointer(asPlayerUpdate(v5).Player)), 0, 0)
			nox_xxx_netInformTextMsg2_4DA180(18, (*uint8)(unsafe.Pointer(&AsObjectP(p2).NetCode)))
			v9 = sub_4E9010()
		} else if v13&2 != 0 {
			asPlayerUpdate(v5).Field78 = 0
			asPlayerUpdate(v5).Field79 = uint32(a1)
			sub_4D75F0(int32(s.Frame()))
			nox_xxx_playerSetState_4FA020((*nox_object_t)(p2), 13)
			nox_xxx_playerGoObserver_4E6860((*nox_playerInfo)(unsafe.Pointer(asPlayerUpdate(v5).Player)), 0, 0)
			for j := nox_xxx_getFirstPlayerUnit_4DA7C0(); j != nil; j = nox_xxx_getNextPlayerUnit_4DA7F0(j) {
				pj := unsafe.Pointer(j)
				if pj != p2 {
					nox_xxx_netInformTextMsg_4DA0F0(int32(asPlayerUpdate(AsObjectP(pj).UpdateData).Player.PlayerInd), 19, (*int32)(unsafe.Pointer(&AsObjectP(p2).NetCode)))
				}
			}
			cs, freeCs := alloc.CString("objcoll.c:PlayerEntersWarp")
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), (*int8)(unsafe.Pointer(cs)), 0)
			freeCs()
			v9 = bool2Cint(bool(nox_server_questMaybeWarp_4E8F60()))
		}
		nox_xxx_aud_501960(1003, (*nox_object_t)(p1), 0, 0)
		if byte(AsObjectP(p1).ObjSubClass)&2 == 0 && v9 == 0 {
			sub_4E8E60()
		}
		cStrcpy((*int8)(memmap.PtrOff(0x5D4594, 1567844)), v19)
		if v9 != 1 {
			return
		}
		v10 = v19
	}
	if v10 != nil && *(*byte)(unsafe.Pointer(v10)) != 0 {
		if byte(AsObjectP(p1).ObjSubClass)&2 != 0 {
			v17 := nox_game_getQuestStage_4E3CC0()
			v18 := nox_server_questNextStageThreshold_4D74F0(int(v17))
			nox_game_setQuestStage_4E3CD0(int32(v18 - 1))
			sub_4D76E0(1)
			sub_4D60B0()
		}
		nox_xxx_mapLoad_4D2450(v10)
	}
}

func nox_xxx_collideManadrain_4E9490(a1, a2 int32) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	s := GetServer().S()
	if a2 != 0 && byte(AsObjectP(p2).ObjClass)&4 != 0 && asPlayerUpdate(AsObjectP(p2).UpdateData).ManaCur != 0 {
		nox_xxx_playerManaSub_4EEBF0(a2, int32(*(*uint8)(AsObjectP(p1).CollideData)))
		if s.Frame()-uint32(int32(int16(AsObjectP(p1).Field542))) > uint32(int32(s.TickRate())>>1) {
			nox_xxx_aud_501960(228, (*nox_object_t)(p1), 0, 0)
			AsObjectP(p1).Field542 = uint16(s.Frame())
		}
	}
}

func nox_xxx_spellFlyCollide_4E9500(a1, a2 int32, a3 *float32) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	v5 := AsObjectP(p1).UpdateData
	if a2 == 0 {
		if a3 != nil {
			nox_xxx_collideReflect_57B810(a3, int32(uintptr(unsafe.Pointer(&AsObjectP(p1).VelVec))))
		}
		return
	}
	if uint32(AsObjectP(p2).ObjFlags)&0x8020 != 0 {
		return
	}
	if byte(AsObjectP(p2).ObjClass)&4 != 0 {
		v6 := AsObjectP(p2).UpdateData
		st88 := uint8(asPlayerUpdate(v6).State)
		checkShield := false
		skipSword := false
		if st88 == 16 {
			checkShield = true
		} else if st88 == 1 && nox_common_mapPlrActionToStateId_4FA2B0((*nox_object_t)(p2)) == 45 {
			v10 := uint8(asPlayerUpdate(v6).Player.ArmorEquip >> 24)
			if v10 == 1 || v10 == 2 {
				if gameex_flags&0x10 != 0 {
					checkShield = true
				} else {
					skipSword = true
				}
			}
		}
		if checkShield {
			if nox_server_testTwoPointsAndDirection_4E6E50((*float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)), int32(int16(uint16(AsObjectP(p2).Direction1))), (*float2)(unsafe.Pointer(&AsObjectP(p1).PrevPos)))&1 != 0 {
				nox_xxx_aud_501960(878, (*nox_object_t)(p2), 0, 0)
				nox_xxx_projectileReflect_4E0A70(a1, (*server.Object)(intPtr(a2)))
				nox_xxx_changeOwner_52BE40((*nox_object_t)(p1), (*nox_object_t)(p2))
				return
			}
		}
		if !skipSword && (st88 == 13 || (st88 == 0 && gameex_flags&0x4 != 0)) {
			v7 := asPlayerUpdate(v6).Player.WeaponEquip
			if v7&0x400 != 0 && nox_server_testTwoPointsAndDirection_4E6E50((*float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)), int32(int16(uint16(AsObjectP(p2).Direction1))), (*float2)(unsafe.Pointer(&AsObjectP(p1).PrevPos)))&1 != 0 {
				v8 := nox_common_randomInt_415FA0(18, 20)
				nox_xxx_aud_501960(890, (*nox_object_t)(p2), 0, 0)
				nox_xxx_projectileReflect_4E0A70(a1, (*server.Object)(intPtr(a2)))
				nox_xxx_changeOwner_52BE40((*nox_object_t)(p1), (*nox_object_t)(p2))
				nox_xxx_playerSetState_4FA020((*nox_object_t)(p2), int(v8))
				v9 := nox_common_mapPlrActionToStateId_4FA2B0((*nox_object_t)(p2))
				r1, freeR1 := alloc.New(int32(0))
				r2, freeR2 := alloc.New(int32(0))
				nox_xxx_animPlayerGetFrameRange_4F9F90(int(v9), r1, r2)
				asPlayerUpdate(v6).Field59_0 = uint8(*r1 - 1)
				freeR1()
				freeR2()
			}
		}
		if nox_xxx_checkInversionEffect_4FA4F0(a2, a1) != 0 {
			nox_xxx_changeOwner_52BE40((*nox_object_t)(p1), (*nox_object_t)(p2))
			return
		}
		if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p2), 27) != 0 &&
			nox_server_testTwoPointsAndDirection_4E6E50((*float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)), int32(int16(uint16(AsObjectP(p2).Direction1))), (*float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))&1 != 0 {
			nox_xxx_changeOwner_52BE40((*nox_object_t)(p1), (*nox_object_t)(p2))
			nox_xxx_aud_501960(122, (*nox_object_t)(p2), 0, 0)
			return
		}
	}
	ud := (*spellFlyUpdate341)(v5)
	if ud.Target == uint32(a2) {
		v12, freeV12 := alloc.New(server.SpellAcceptArg{})
		defer freeV12()
		v12.Obj = (*server.Object)(intPtr(a2))
		nox_xxx_spellAccept_4FD400(int(ud.SpellID), (*nox_object_t)(u32Ptr(ud.Owner)), (*nox_object_t)(u32Ptr(ud.Caster)), (*nox_object_t)(p1), v12, int(ud.SpellLvl))
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	} else {
		nox_xxx_projectileReflect_4E0A70(a1, (*server.Object)(intPtr(a2)))
	}
}

func nox_xxx_collideBomb_4E96F0(a1, a2 int32) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	v2 := AsObjectP(p1).UpdateData
	if !noxflags.HasGame(2048) || uint8(AsObjectP(unsafe.Pointer(nox_xxx_getFirstPlayerUnit_4DA7C0())).ObjFlags)&2 != 2 {
		nox_xxx_scriptCallByEventBlock_502490(&(*server.MonsterUpdateData)(v2).ScriptCollision, (*server.Object)(p2), (*server.Object)(p1), 21)
		if a2 != 0 && byte(AsObjectP(p2).ObjClass)&6 != 0 && nox_xxx_unitsHaveSameTeam_4EC520((*nox_object_t)(p1), (*nox_object_t)(p2)) == 0 {
			if uint32(AsObjectP(p2).ObjFlags)&0x8000 == 0 {
				asMonsterUpdate(v2).Field544 = AsObjectP(p2)
				nox_xxx_unitDamageClear_4EE5E0((*nox_object_t)(p1), 999)
			}
		}
	}
}

func nox_xxx_collideBoom_4E9770(a1, a2 int32, a3 *float32) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	s := GetServer().S()
	if memmap.Uint32(0x5D4594, 1567964) == 0 {
		*memmap.PtrUint32(0x5D4594, 1567968) = uint32(nox_float2int(float32(float32(s.Balance.Float("MagicMissileDamage")))))
		*memmap.PtrUint32(0x5D4594, 1567972) = uint32(nox_float2int(float32(float32(s.Balance.Float("MagicMissileSplashDamage")))))
		*memmap.PtrFloat32(0x5D4594, 1567976) = float32(s.Balance.Float("MagicMissileRange"))
		*memmap.PtrFloat32(0x5D4594, 1567980) = float32(s.Balance.Float("MagicMissilePushRange"))
		*memmap.PtrFloat32(0x5D4594, 1567984) = float32(s.Balance.Float("MagicMissileForce"))
		*memmap.PtrUint32(0x5D4594, 1567964) = 1
	}
	if noxflags.HasGame(4096) {
		v3 := nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1))
		if v3 != nil && a2 != 0 && byte(AsObjectP(unsafe.Pointer(v3)).ObjClass)&4 != 0 && byte(AsObjectP(p2).ObjClass)&4 != 0 && nox_xxx_unitIsEnemyTo_5330C0(v3, (*nox_object_t)(p2)) == 0 {
			return
		}
	}
	if a1 != 0 {
		nox_xxx_netSendPointFx_522FF0(int8(-122), (*float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))
	}
	if a2 != 0 {
		if byte(AsObjectP(p2).ObjClass)&4 != 0 {
			if nox_xxx_checkInversionEffect_4FA4F0(a2, a1) != 0 {
				nox_xxx_changeOwner_52BE40((*nox_object_t)(p1), (*nox_object_t)(p2))
				return
			}
			if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p2), 27) != 0 &&
				nox_server_testTwoPointsAndDirection_4E6E50((*float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)), int32(int16(uint16(AsObjectP(p2).Direction1))), (*float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))&1 != 0 {
				nox_xxx_changeOwner_52BE40((*nox_object_t)(p1), (*nox_object_t)(p2))
				nox_xxx_aud_501960(122, (*nox_object_t)(p2), 0, 0)
				return
			}
		}
		v9 := int32(memmap.Uint32(0x5D4594, 1567968))
		v8 := nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1))
		g341_call_v5(uint32(uintptr(AsObjectP(p2).Damage)), a2, int32(uintptr(unsafe.Pointer(v8))), a1, v9, 7)
		nox_xxx_sMakeScorch_537AF0((*float32)(unsafe.Pointer(&AsObjectP(p2).PosVec)), 0)
	} else if a3 != nil {
		nox_xxx_collideReflect_57B810(a3, int32(uintptr(unsafe.Pointer(&AsObjectP(p1).VelVec))))
		v12, freeV12 := alloc.New(float2{})
		v12.field_0 = float32(AsObjectP(p1).VelVec.X)
		v12.field_4 = float32(AsObjectP(p1).VelVec.Y)
		v5 := nox_xxx_math_509ED0(v12)
		freeV12()
		AsObjectP(p1).Direction2 = server.Dir16(uint16(v5))
		AsObjectP(p1).VelVec.X = float32(float64(AsObjectP(p1).VelVec.X) * 0.5)
		AsObjectP(p1).VelVec.Y = float32(float64(AsObjectP(p1).VelVec.Y) * 0.5)
		v7 := (*int2)(unsafe.Pointer(uintptr(sub_537760())))
		if v7 != nil {
			nox_xxx_damageToMap_534BC0(int(v7.field_0), int(v7.field_4), int(memmap.Int32(0x5D4594, 1567968)), 7, (*nox_object_t)(p1))
		}
		return
	}
	nox_xxx_mapDamageUnitsAround_4E25B0((*float32)(unsafe.Pointer(&AsObjectP(p1).PosVec)), float32(memmap.Float32(0x5D4594, 1567976)), 5.0, int(memmap.Int32(0x5D4594, 1567972)), 7, (*nox_object_t)(p1), nil)
	nox_xxx_mapPushUnitsAround_52E040(&AsObjectP(p1).PosVec, float32(memmap.Float32(0x5D4594, 1567980)), float32(memmap.Float32(0x5D4594, 1567980)), float32(memmap.Float32(0x5D4594, 1567984)), (*nox_object_t)(p1), 0, 0)
	nox_xxx_aud_501960(84, (*nox_object_t)(p1), 0, 0)
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
}

func nox_xxx_fireballCollide_4E9AC0(a1, a2 int32) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	v3 := AsObjectP(p1).CollideData
	v4 := true
	if a2 != 0 && nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p2), 27) != 0 &&
		nox_server_testTwoPointsAndDirection_4E6E50((*float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)), int32(int16(uint16(AsObjectP(p2).Direction1))), (*float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))&1 != 0 {
		nox_xxx_projectileReflect_4E0A70(a1, (*server.Object)(intPtr(a2)))
		nox_xxx_unitClearOwner_4EC300((*nox_object_t)(p1))
		nox_xxx_unitSetOwner_4EC290((*nox_object_t)(p2), (*nox_object_t)(p1))
		v4 = false
		nox_xxx_aud_501960(122, (*nox_object_t)(p2), 0, 0)
	}
	if noxflags.HasGame(4096) {
		v5 := nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1))
		if v5 != nil && a2 != 0 && byte(AsObjectP(unsafe.Pointer(v5)).ObjClass)&4 != 0 && byte(AsObjectP(p2).ObjClass)&4 != 0 && nox_xxx_unitIsEnemyTo_5330C0(v5, (*nox_object_t)(p2)) == 0 {
			return
		}
	}
	if v4 {
		b0 := uint32(*(*uint8)(v3))
		v7 := float32(float64(b0) * 0.66666669)
		nox_xxx_mapPushUnitsAround_52E040(&AsObjectP(p1).PosVec, float32(v7), 0, 50.0, (*nox_object_t)(p1), 0, 0)
		if a2 != 0 {
			v11 := int32(b0 >> 1)
			v6 := nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1))
			g341_call_v5(uint32(uintptr(AsObjectP(p2).Damage)), a2, int32(uintptr(unsafe.Pointer(v6))), a1, v11, 1)
		}
		v14 := uint32(*(*uint8)(v3))
		v10 := int(v14 >> 1)
		var v9 float32
		if !noxflags.HasGame(2048) {
			v9 = math.Float32frombits(1097859072) // 15.0
		}
		v8 := float32(float64(int32(v14)) * 0.33333334)
		nox_xxx_mapDamageUnitsAround_4E25B0((*float32)(unsafe.Pointer(&AsObjectP(p1).PosVec)), float32(v8), float32(v9), v10, 1, (*nox_object_t)(p1), (*nox_object_t)(p2))
		nox_xxx_netSparkExplosionFx_5231B0((*float32)(unsafe.Pointer(&AsObjectP(p1).PosVec)), int8(*(*uint8)(v3)))
		nox_xxx_aud_501960(42, (*nox_object_t)(p1), 0, 0)
		nox_xxx_sMakeScorch_537AF0((*float32)(unsafe.Pointer(&AsObjectP(p1).PosVec)), 2)
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	}
}

func nox_xxx_collideChest_4E9C40(a1 *uint32, a2 int32) {
	p1 := unsafe.Pointer(a1)
	p2 := intPtr(a2)
	if a2 == 0 || byte(AsObjectP(p2).ObjClass)&4 == 0 {
		return
	}
	if uint32(AsObjectP(p1).ObjFlags)&0x8000 != 0 {
		return
	}
	if noxflags.HasGame(4096) && (uint32(AsObjectP(p1).ObjSubClass)>>8)&0xF != 0 {
		found := false
		for i := nox_xxx_inventoryGetFirst_4E7980((*server.Object)(intPtr(a2))); i != 0; i = nox_xxx_inventoryGetNext_4E7990((*server.Object)(intPtr(i))) {
			pi := intPtr(i)
			if uint8(AsObjectP(pi).ObjClass)&0x40 != 0 && cGoString(nox_xxx_getUnitName_4E39D0((*nox_object_t)(pi))) == "SilverKey" {
				nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(pi))
				nox_xxx_aud_501960(234, (*nox_object_t)(p1), 0, 0)
				found = true
				break
			}
		}
		if !found {
			if uint64(nox_platform_get_ticks())-uint64(qword_5d4594_1567940) > 0x5DC {
				nox_xxx_aud_501960(1012, (*nox_object_t)(p1), 0, 0)
				cs, freeCs := alloc.CString("objcoll.c:ChestLockedSilver")
				nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), (*int8)(unsafe.Pointer(cs)), 0)
				freeCs()
				qword_5d4594_1567940 = uint64(nox_platform_get_ticks())
			}
			return
		}
	}
	if v6 := uintptr(uint32(uintptr(AsObjectP(p1).Death))); v6 != 0 {
		g341_call_v1(uint32(v6), a1)
	}
	nox_xxx_chest_4EDF00(int32(uintptr(p1)), (*server.Object)(intPtr(a2)))
	nox_xxx_dropAllItems_4EDA40(a1)
}

func nox_xxx_collideSulphurShot_4E9E50(a1, a2, a3 int32) {
	if a1 != 0 && !noxflags.HasGame(4) {
		nox_xxx_netSendPointFx_522FF0(int8(-120), (*float2)(unsafe.Pointer(&AsObjectP(intPtr(a1)).PosVec)))
	}
	nox_xxx_collideSulphurShot2_4E9D80(a1, a2, (*float32)(intPtr(a3)))
}
