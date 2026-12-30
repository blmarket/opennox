package legacy

import (
	"math"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type flagUpdate342 struct {
	HomeX     float32 // 0
	HomeY     float32 // 4
	DropFrame uint32  // 8
}

var (
	_ = [1]struct{}{}[unsafe.Offsetof(flagUpdate342{}.HomeY)-4]
	_ = [1]struct{}{}[unsafe.Offsetof(flagUpdate342{}.DropFrame)-8]
)

func nox_xxx_collidePixie_4EA080(a1, a2 int32, a3 *float32) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	v3 := AsObjectP(p1).CollideData
	if a2 != 0 {
		if nox_xxx_unitIsEnemyTo_5330C0((*nox_object_t)(p1), (*nox_object_t)(p2)) != 0 {
			v8 := uint32(AsObjectP(p2).ObjClass)
			if v8&0x20006 != 0 && uint32(AsObjectP(p2).ObjFlags)&0x8020 == 0 {
				v9 := AsObjectP(p1).ObjOwner
				if v9 == nil || byte(v9.ObjClass)&4 != 4 || byte(v9.ObjFlags)&2 != 2 {
					if v8&4 == 0 {
						v15 := int32(*(*uint32)(v3))
						v10 := nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1))
						g342_call_v5(uint32(uintptr(AsObjectP(p2).Damage)), a2, int32(uintptr(unsafe.Pointer(v10))), a1, v15, 11)
						nox_xxx_aud_501960(96, (*nox_object_t)(p1), 0, 0)
						nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
						return
					}
					if nox_xxx_checkInversionEffect_4FA4F0(a2, a1) != 0 {
						nox_xxx_changeOwner_52BE40((*nox_object_t)(p1), (*nox_object_t)(p2))
						return
					}
					if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p2), 27) != 0 &&
						nox_server_testTwoPointsAndDirection_4E6E50((*float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)), int32(int16(uint16(AsObjectP(p2).Direction1))), (*float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))&1 != 0 {
						nox_xxx_changeOwner_52BE40((*nox_object_t)(p1), (*nox_object_t)(p2))
						nox_xxx_aud_501960(122, (*nox_object_t)(p2), 0, 0)
					} else {
						v15 := int32(*(*uint32)(v3))
						v10 := nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1))
						g342_call_v5(uint32(uintptr(AsObjectP(p2).Damage)), a2, int32(uintptr(unsafe.Pointer(v10))), a1, v15, 11)
						nox_xxx_aud_501960(96, (*nox_object_t)(p1), 0, 0)
						nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
						return
					}
				}
			}
		}
	} else if a3 != nil {
		nox_xxx_collideReflect_57B810(a3, int32(uintptr(unsafe.Pointer(&AsObjectP(p1).VelVec))))
		v4 := nox_xxx_math_509ED0((*float2)(unsafe.Pointer(&AsObjectP(p1).VelVec)))
		v5 := float64(AsObjectP(p1).VelVec.X) + float64(AsObjectP(p1).NewPos.X)
		AsObjectP(p1).Direction2 = server.Dir16(uint16(v4))
		AsObjectP(p1).NewPos.X = float32(v5)
		v6 := float64(AsObjectP(p1).VelVec.Y) + float64(AsObjectP(p1).NewPos.Y)
		AsObjectP(p1).NewPos.Y = float32(v6)
		v14 := int32(*(*uint32)(v3))
		v13 := nox_float2int(float32(float32(v6 * 0.043478262)))
		v7 := nox_float2int(float32(float32(float64(AsObjectP(p1).NewPos.X) * 0.043478262)))
		nox_xxx_damageToMap_534BC0(int(v7), int(v13), int(v14), 11, (*nox_object_t)(p1))
	} else {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	}
}

func nox_xxx_collideWebbing_4EA380(a1, a2 int32) {
	if a2 == 0 {
		return
	}
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	s := GetServer().S()
	nox_xxx_aud_501960(351, (*nox_object_t)(p1), 0, 0)
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	v2 := nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1))
	if g342_call_i5(uint32(uintptr(AsObjectP(p2).Damage)), a2, int32(uintptr(unsafe.Pointer(v2))), a1, 0, 2) != 0 {
		if byte(AsObjectP(p2).ObjClass)&6 != 0 {
			nox_xxx_buffApplyTo_4FF380((*nox_object_t)(p2), 4, int16(4*uint16(s.TickRate())), 3)
		}
		if byte(AsObjectP(p2).ObjClass)&4 != 0 {
			cs, freeCs := alloc.CString("objcoll.c:WebbingSlow")
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), (*int8)(unsafe.Pointer(cs)), 0)
			freeCs()
		}
	}
}

func sub_4EA400(a1, a2 int32) {
	if a2 == 0 {
		return
	}
	p2 := intPtr(a2)
	if uint32(AsObjectP(p2).ObjFlags)&0x8000 != 0 {
		return
	}
	if noxflags.HasGame(32) {
		if byte(AsObjectP(p2).ObjClass)&4 != 0 {
			nox_xxx_pickupFlagCtf_4EA490(a1, a2)
		}
	} else if noxflags.HasGame(64) {
		v3 := memmap.Uint32(0x5D4594, 1567996)
		if v3 == 0 {
			cs, freeCs := alloc.CString("GameBall")
			v3 = objectTypeIndByIDC((*int8)(unsafe.Pointer(cs)))
			freeCs()
			*memmap.PtrUint32(0x5D4594, 1567996) = v3
		}
		if uint32(AsObjectP(p2).TypeInd) == v3 || byte(AsObjectP(p2).ObjClass)&4 != 0 {
			sub_4EA800(a1, a2)
		}
	}
}

func nox_xxx_pickupFlagCtf_4EA490(a1, a2 int32) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	ud2 := AsObjectP(p2).UpdateData
	v4 := int8(sub_4ECBD0((*server.Object)(intPtr(a1))))
	v16 := byte(AsObjectP(p1).TeamVal.ID)
	if nox_xxx_servCompareTeams_419150(&AsObjectP(p2).TeamVal, &AsObjectP(p1).TeamVal) != 0 {
		v5 := AsObjectP(p1).UpdateData
		fu5 := (*flagUpdate342)(v5)
		thresh := memmap.Float64(0x581450, 10160)
		if math.Abs(float64(AsObjectP(p1).PosVec.X-fu5.HomeX)) > thresh ||
			math.Abs(float64(AsObjectP(p1).PosVec.Y-fu5.HomeY)) > thresh {
			nox_xxx_unitMove_4E7010((*nox_object_t)(p1), (*float2)(v5))
			nc, freeNc := alloc.New(uint32(AsObjectP(p2).NetCode))
			nox_xxx_netInformTextMsg2_4DA180(4, (*uint8)(unsafe.Pointer(nc)))
			freeNc()
			fu5.DropFrame = 0
			sub_4E82C0(uint8(byte(AsObjectP(p2).TeamVal.ID)), 0, int8(v4), 0)
		} else {
			v18, freeV18 := alloc.New(teamNotice{})
			defer freeV18()
			for v6 := uintptr(unsafe.Pointer(AsObjectP(p2).InvFirstItem)); v6 != 0; v6 = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(v6)).InvNextItem)) {
				pv6 := unsafe.Pointer(v6)
				if uint32(AsObjectP(pv6).ObjClass)&0x10000000 != 0 {
					v9 := int32(uint16(nox_xxx_servGamedataGet_40A020(32)))
					fu8 := (*flagUpdate342)(AsObjectP(pv6).UpdateData)
					v19 := int32(sub_4ECBD0((*server.Object)(intPtr(int32(v6)))))
					v17 := uint8(AsObjectP(pv6).TeamVal.ID)
					nox_xxx_changeScore_4D8E90(a2, 1)
					nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p2))
					if nox_xxx_servObjectHasTeam_419130(&AsObjectP(p2).TeamVal) != 0 {
						v10 := unsafe.Pointer(nox_xxx_getTeamByID_418AB0(int(byte(AsObjectP(p2).TeamVal.ID))))
						nox_xxx_netChangeTeamID_419090((*server.Team)(v10), int32(uint32(asTeamP(v10).Lessons)+1))
						if dword_5d4594_2650652 != 0 && ud2 != nil {
							sub_425CA0((*server.Player)(unsafe.Pointer(asPlayerUpdate(ud2).Player)), nil)
						}
					}
					sub_4ED0C0((*nox_object_t)(p2), (*nox_object_t)(pv6))
					nox_xxx_createAt_4DAA50((*nox_object_t)(pv6), nil, float32(fu8.HomeX), float32(fu8.HomeY))
					nox_xxx_unitRaise_4E46F0((*nox_object_t)(pv6), 0.0)
					nox_xxx_netMarkMinimapForAll_4174B0((*nox_object_t)(intPtr(int32(v6))), 1)
					fu8.DropFrame = 0
					sub_4E82C0(uint8(v17), 0, int8(v19), 0)
					v18.Unit.set(AsObjectP(p2).NetCode)
					v18.Team.set(uint32(v19))
					nox_xxx_netInformTextMsg2_4DA180(5, (*uint8)(unsafe.Pointer(v18)))
					if v9 > 0 {
						for v11 := nox_server_teamFirst_418B10(); v11 != nil; v11 = nox_server_teamNext_418B60(v11) {
							if int32(asTeamP(unsafe.Pointer(v11)).Lessons) >= v9 {
								noxflags.SetGame(8)
								nox_xxx_netFlagWinner_4D8C40_4D8C80((*server.Team)(unsafe.Pointer(v11)), 0)
								return
							}
						}
						return
					}
				}
			}
		}
	} else {
		fu20 := (*flagUpdate342)(AsObjectP(p1).UpdateData)
		if AsObjectP(p1).InvHolder == nil {
			v12 := nox_xxx_getTeamByID_418AB0(int(byte(AsObjectP(p1).TeamVal.ID)))
			if v12 != nil && sub_418BC0((*server.Team)(unsafe.Pointer(v12))) != 0 {
				for v13 := uintptr(unsafe.Pointer(AsObjectP(p2).InvFirstItem)); v13 != 0; v13 = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(v13)).InvNextItem)) {
					if uint32(AsObjectP(unsafe.Pointer(v13)).ObjClass)&0x10000000 != 0 {
						nox_xxx_invForceDropItem_4ED930(a2, (*nox_object_t)(unsafe.Pointer(v13)))
						break
					}
				}
				nox_xxx_servFinalizeDelObject_4DADE0((*nox_object_t)(p1))
				v14 := int32(sub_4ECBD0((*server.Object)(intPtr(a1))))
				nox_xxx_inventoryPutImpl_4F3070((*nox_object_t)(p2), (*nox_object_t)(p1), 1)
				asPlayerUpdate(ud2).Player.WeaponEquip |= 1
				sub_4D82F0(255, (*uint32)(p1))
				v18, freeV18 := alloc.New(teamNotice{})
				v18.Unit.set(AsObjectP(p2).NetCode)
				v18.Team.set(uint32(v14))
				nox_xxx_netInformTextMsg2_4DA180(6, (*uint8)(unsafe.Pointer(v18)))
				freeV18()
				nox_xxx_netUnmarkMinimapSpec_417470((*nox_object_t)(intPtr(a1)), 1)
				fu20.DropFrame = 0
				sub_4E82C0(uint8(v16), 1, int8(v4), int16(uint16(AsObjectP(p2).NetCode)))
				sub_4EA7A0((*nox_object_t)(intPtr(a2)))
			} else {
				cs, freeCs := alloc.CString("objcoll.c:FlagNoTeam")
				nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), (*int8)(unsafe.Pointer(cs)), 0)
				freeCs()
			}
		}
	}
}

func sub_4EA7A0(a1 *nox_object_t) int32 {
	p1 := a1
	var res int32
	for i := 0; i < 32; i++ {
		res = int32(nox_xxx_testUnitBuffs_4FF350(p1, int8(i)))
		if res != 0 {
			res = int32(nox_xxx_getEnchantSpell_424920(int(i)))
			if res != 0 {
				v3 := nox_xxx_getEnchantSpell_424920(int(i))
				res = bool2Cint(nox_xxx_spellHasFlags_424A50(int(v3), 0x80000))
				if res != 0 {
					nox_xxx_spellBuffOff_4FF5B0((*nox_object_t)(p1), int32(i))
					res = 0
				}
			}
		}
	}
	return res
}

func sub_4EA800(a1, a2 int32) int16 {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	v2 := uint32(memmap.Uint16(0x5D4594, 1567992))
	if memmap.Uint32(0x5D4594, 1567992) == 0 {
		cs, freeCs := alloc.CString("GameBall")
		v2 = objectTypeIndByIDC((*int8)(unsafe.Pointer(cs)))
		freeCs()
		*memmap.PtrUint32(0x5D4594, 1567992) = v2
	}
	v3 := p2
	if byte(AsObjectP(p2).ObjClass)&4 != 0 {
		gb := nox_xxx_unitIsGameball_4E7C30((*server.Object)(intPtr(a2)))
		v2 = uint32(gb)
		if gb == 0 {
			return int16(int16(v2))
		}
		v3 = unsafe.Pointer(AsObjectP(p2).Field129)
		if v3 == nil {
			return int16(int16(v2))
		}
		gbID := memmap.Uint32(0x5D4594, 1567992)
		v2 = uint32(uint16(gbID))
		for uint32(AsObjectP(v3).TypeInd) != gbID {
			v3 = unsafe.Pointer(AsObjectP(v3).Field128)
			if v3 == nil {
				return int16(int16(v2))
			}
		}
	}
	if v3 != nil {
		v4 := AsObjectP(v3).UpdateData
		if f0 := *(*unsafe.Pointer)(v4); f0 != nil && byte(AsObjectP(f0).ObjFlags)&0x20 != 0 {
			*(*uint32)(v4) = 0
		}
		v5 := nox_xxx_getTeamByID_418AB0(int(byte(AsObjectP(p1).TeamVal.ID)))
		v6 := nox_server_teamNext_418B60(v5)
		if v6 == nil {
			v6 = nox_server_teamFirst_418B10()
		}
		v2 = uint32(uintptr(unsafe.Pointer(v6)))
		v7 := *(*unsafe.Pointer)(v4)
		if v7 != nil {
			v2 = uint32(uint8(AsObjectP(v7).TeamVal.ID))
			if v2 == uint32(uint8(asTeamP(unsafe.Pointer(v6)).IDVal)) {
				v8 := int32(uint16(nox_xxx_servGamedataGet_40A020(64)))
				nox_xxx_changeScore_4D8E90(int32(uintptr(v7)), 1)
				nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(v7))
				nox_xxx_netChangeTeamID_419090((*server.Team)(unsafe.Pointer(v6)), int32(uint32(asTeamP(unsafe.Pointer(v6)).Lessons)+1))
				if dword_5d4594_2650652 != 0 {
					if v9 := AsObjectP(v7).UpdateData; v9 != nil {
						sub_425CA0((*server.Player)(unsafe.Pointer(asPlayerUpdate(v9).Player)), nil)
					}
				}
				nox_xxx_aud_501960(929, (*nox_object_t)(p1), 0, 0)
				v17, freeV17 := alloc.New(teamNotice{})
				v17.Unit.set(AsObjectP(v7).NetCode)
				v17.Team.set(uint32(uint8(asTeamP(unsafe.Pointer(v6)).IDVal)))
				nox_xxx_netInformTextMsg2_4DA180(9, (*uint8)(unsafe.Pointer(v17)))
				freeV17()
				nox_xxx_netSendPointFx_522FF0(int8(-102), (*float2)(unsafe.Pointer(&AsObjectP(v3).PosVec)))
				if v8 > 0 {
					for v10 := nox_server_teamFirst_418B10(); v10 != nil; v10 = nox_server_teamNext_418B60(v10) {
						if int32(asTeamP(unsafe.Pointer(v10)).Lessons) >= v8 {
							noxflags.SetGame(8)
							nox_xxx_netFlagballWinner_4D8C40((*server.Team)(unsafe.Pointer(v10)))
							break
						}
					}
				}
				if dword_5d4594_1567988 == 0 {
					cs, freeCs := alloc.CString("GameBallStart")
					dword_5d4594_1567988 = uint32(nox_xxx_getNameId_4E3AA0((*int8)(unsafe.Pointer(cs))))
					freeCs()
				}
				v11 := 0
				for i := nox_server_getFirstObject_4DA790(); i != nil; i = nox_server_getNextObject_4DA7A0(i) {
					if uint32(AsObjectP(unsafe.Pointer(i)).TypeInd) == uint32(dword_5d4594_1567988) {
						v11++
					}
				}
				v13 := nox_common_randomInt_415FA0(0, v11-1)
				for j := nox_server_getFirstObject_4DA790(); j != nil; j = nox_server_getNextObject_4DA7A0(j) {
					pj := unsafe.Pointer(j)
					v2 = uint32(AsObjectP(pj).TypeInd)
					if v2 == uint32(dword_5d4594_1567988) {
						if v13 == 0 {
							v15 := AsObjectP(v3).UpdateData
							nox_xxx_unitClearOwner_4EC300((*nox_object_t)(v3))
							sub_4EB9B0((*server.Object)(v3), 0)
							nox_xxx_netChangeTeamMb_419570(unsafe.Pointer(&AsObjectP(v3).TeamVal), int32(AsObjectP(v3).NetCode))
							nox_xxx_unitHPsetOnMax_4EE6F0(int32(uintptr(v3)))
							(*flagBallUpdate)(v15).Start = uint64(nox_platform_get_ticks())
							nox_xxx_unitMove_4E7010((*nox_object_t)(v3), (*float2)(unsafe.Pointer(&AsObjectP(pj).PosVec)))
							sub_4E8290(0, 0)
							v2 = uint32(uint16(nox_xxx_netSendPointFx_522FF0(int8(-127), (*float2)(unsafe.Pointer(&AsObjectP(v3).PosVec)))))
							AsObjectP(v3).VelVec.X = 0
							AsObjectP(v3).VelVec.Y = 0
							AsObjectP(v3).ForceVec.X = 0
							AsObjectP(v3).Pos24.Y = 0
							return int16(int16(v2))
						}
						v13--
					}
				}
			}
		}
	}
	return int16(int16(v2))
}

func nox_xxx_collideSpellPedestal_4EAD20(a1 *server.Object, a2 *nox_object_t) int32 {
	if a2 == nil {
		return 0
	}
	return nox_xxx_spellGrantToPlayer_4FB550(a2, int32(*(*uint32)(a1.CollideData)), 1, 0, 0)
}

func nox_xxx_collideChakram_4EAF00(a1, a2 int32, a3 *float32) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	v4 := AsObjectP(p1).UpdateData
	v23 := true
	v5 := nox_xxx_inventoryGetFirst_4E7980((*server.Object)(intPtr(a1)))
	if v5 == 0 || uint8(AsObjectP(intPtr(v5)).ObjFlags)&0x20 != 0 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
		return
	}
	pv6 := intPtr(v5)
	if a2 == 0 || uint8(AsObjectP(p2).Material)&0x30 != 0 {
		nox_xxx_netSendPointFx_522FF0(int8(-106), (*float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))
	}
	if a2 == 0 {
		if a3 == nil {
			return
		}
		if (*chakramUpdateData)(v4).Bounces != 0 {
			nox_xxx_collideReflect_57B810(a3, int32(uintptr(unsafe.Pointer(&AsObjectP(p1).VelVec))))
		} else {
			sub_4EB3E0(a1)
		}
		v8 := (*chakramUpdateData)(v4).Bounces
		if v8 != 0 {
			(*chakramUpdateData)(v4).Bounces = v8 - 1
		} else if (*chakramUpdateData)(v4).State == 0 {
			(*chakramUpdateData)(v4).State = 2
			v23 = false
		}
		if v9 := (*int2)(unsafe.Pointer(uintptr(sub_537760()))); v9 != nil {
			nox_xxx_damageToMap_534BC0(int(v9.field_0), int(v9.field_4), 1, 0, (*nox_object_t)(p1))
		}
		if (*chakramUpdateData)(v4).State == 1 {
			nox_xxx_drop_4ED790((*nox_object_t)(p1), (*nox_object_t)(pv6), (*float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
			return
		}
		if (*chakramUpdateData)(v4).Bounces == 0 && v23 {
			(*chakramUpdateData)(v4).State = 0
			(*chakramUpdateData)(v4).Target = AsObjectP(p1).ObjOwner
			return
		}
		sub_4EB250(a1)
		return
	}
	if uint32(a2) == uint32(uintptr(unsafe.Pointer(AsObjectP(p1).ObjOwner))) {
		sub_4ED0C0((*nox_object_t)(p1), (*nox_object_t)(pv6))
		nox_xxx_inventoryPutImpl_4F3070((*nox_object_t)(unsafe.Pointer(AsObjectP(p1).ObjOwner)), (*nox_object_t)(pv6), 1)
		v10 := unsafe.Pointer(AsObjectP(p1).ObjOwner)
		if v10 != nil && uint8(AsObjectP(v10).ObjClass)&4 != 0 && asPlayerUpdate(AsObjectP(v10).UpdateData).Field26 == 0 {
			nox_xxx_playerEquipWeapon_53A420((*uint32)(v10), (*nox_object_t)(pv6), 1, 1)
		}
		nox_xxx_aud_501960(892, (*nox_object_t)(p1), 0, 0)
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
		return
	}
	if nox_xxx_unitsHaveSameTeam_4EC520((*nox_object_t)(p1), (*nox_object_t)(p2)) != 0 {
		return
	}
	v11 := unsafe.Pointer(AsObjectP(p1).ObjOwner)
	v12 := nox_xxx_getProjectileClassById_413250(int32(AsObjectP(p1).TypeInd))
	if v11 == nil || uint32(AsObjectP(v11).ObjFlags)&0x8020 != 0 {
		nox_xxx_drop_4ED790((*nox_object_t)(p1), (*nox_object_t)(pv6), (*float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
		return
	}
	if uint32(AsObjectP(p2).ObjFlags)&0x8000 == 0 && v12 != nil {
		v14 := nox_xxx_unitGetStrength_4F9FD0(int32(uintptr(v11)))
		v22, freeV22 := alloc.New(attackData{})
		defer freeV22()
		v22.Position.X = AsObjectP(p1).PosVec.X
		v22.Position.Y = AsObjectP(p1).PosVec.Y
		v22.Item = uint32(a1)
		v22.Damage = float32(nox_xxx_calcBoltDamage_4EF1E0(v14, (*server.Modifier)(v12)))
		v22.DamageType = 0
		v22.Reach = float32(float64(AsObjectP(p1).Shape.Circle.R) + 30.0)
		v22.Attacker = uint32(uintptr(v11))
		v22.Flags = 0
		nox_xxx_itemApplyAttackEffect_538840(a1, int32(uintptr(v11)), int32(uintptr(unsafe.Pointer(v22))))
		nox_xxx_playerPreAttackEffects_538290(a2, int32(uintptr(v11)), a1, int32(uintptr(unsafe.Pointer(v22))))
		dmg := int64(float64(v22.Damage) + math.Float64frombits(uint64(qword_581450_9544)))
		g342_call_v5(uint32(uintptr(AsObjectP(p2).Damage)), a2, int32(uintptr(v11)), a1, int32(uint32(dmg)), 0)
		if uint32(AsObjectP(p2).ObjFlags)&0x8020 == 0 {
			(*chakramUpdateData)(v4).LastHit = AsObjectP(p2)
		}
		if (*chakramUpdateData)(v4).Bounces != 0 {
			nox_xxx_projectileReflect_4E0A70(a1, (*server.Object)(intPtr(a2)))
		} else {
			sub_4EB3E0(a1)
		}
		v17 := (*chakramUpdateData)(v4).Bounces
		v18 := true
		if v17 == 0 && (*chakramUpdateData)(v4).State == 0 {
			(*chakramUpdateData)(v4).State = 2
			v18 = false
		}
		if v17 != 0 {
			(*chakramUpdateData)(v4).Bounces = v17 - 1
		}
		if (*chakramUpdateData)(v4).State == 1 {
			v19 := intPtr(nox_xxx_inventoryGetFirst_4E7980((*server.Object)(intPtr(a1))))
			nox_xxx_aud_501960(893, (*nox_object_t)(p1), 0, 0)
			sub_4ED0C0((*nox_object_t)(p1), (*nox_object_t)(v19))
			nox_xxx_createAt_4DAA50((*nox_object_t)(v19), nil, float32(AsObjectP(p1).PosVec.X), float32(AsObjectP(p1).PosVec.Y))
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
			return
		}
		if (*chakramUpdateData)(v4).Bounces == 0 && v18 {
			(*chakramUpdateData)(v4).Target = AsObjectP(v11)
			(*chakramUpdateData)(v4).State = 0
			return
		}
		sub_4EB250(a1)
	}
}

func sub_4EB3E0(a1 int32) {
	p1 := intPtr(a1)
	vx := AsObjectP(p1).VelVec.X
	vy := AsObjectP(p1).VelVec.Y
	v9 := float32(math.Sqrt(float64(vx)*float64(vx) + float64(vy)*float64(vy)))
	v3 := int32(nox_xxx_math_509ED0((*float2)(unsafe.Pointer(&AsObjectP(p1).VelVec))))
	v4 := int32(nox_common_randomInt_415FA0(-64, 64)) + v3 + 128
	if v4 < 0 {
		v4 += int32((uint32(255-v4) >> 8) << 8)
	}
	if v4 >= 256 {
		v4 += -256 * int32(uint32(v4)>>8)
	}
	v5 := math.Float32bits(AsObjectP(p1).PrevPos.Y)
	AsObjectP(p1).VelVec.X = v9 * memmap.Float32(0x587000, uintptr(194136+8*v4))
	v6 := float64(v9) * float64(memmap.Float32(0x587000, uintptr(194140+8*v4)))
	v7 := math.Float32bits(AsObjectP(p1).PrevPos.X)
	AsObjectP(p1).NewPos.Y = math.Float32frombits(v5)
	AsObjectP(p1).NewPos.X = math.Float32frombits(v7)
	AsObjectP(p1).PosVec.X = math.Float32frombits(v7)
	AsObjectP(p1).VelVec.Y = float32(v6)
	AsObjectP(p1).PosVec.Y = math.Float32frombits(v5)
	nox_xxx_moveUpdateSpecial_517970((*nox_object_t)(p1))
}
