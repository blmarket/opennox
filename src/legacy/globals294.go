package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type u32Pair294 struct {
	A, B uint32
}

func sub_509C30(pl *nox_playerInfo) {
	if dword_5d4594_1599688 == 0 {
		nox_common_list_clear_425760((*nox_list_item_t)(memmap.PtrOff(0x5D4594, 1599676)))
		dword_5d4594_1599688 = 1
	}
	v1 := nativeAlloc[nox_playerName_list_item_t]()
	v1.field_24 = pl.field_2068
	cStrcpy(&v1.name[0], &pl.field_2096[0])
	v1.playerClass = c294_playerClass(pl)
	sub_4257F0((*nox_list_item_t)(memmap.PtrOff(0x5D4594, 1599676)), (*uint32)(unsafe.Pointer(v1)))
}

func nox_xxx_math_509ED0(a1 *float2) int32 {
	v2 := float32((math.Atan2(float64(a1.field_4), float64(a1.field_0))+6.2831855)*40.743664 + 0.5)
	result := int32(nox_float2int(v2))
	if result < 0 {
		result += int32((uint32(255-result) >> 8) << 8)
	}
	if result >= 256 {
		result += -256 * int32(uint32(result)>>8)
	}
	return int32(result)
}

func nox_xxx_monsterCallDieFn_50A3D0(a1 *uint32) int32 {
	p1 := unsafe.Pointer(a1)
	v1 := AsObjectP(p1).UpdateData
	if nox_common_gameFlags_check_40A5C0(4096) {
		sub_50E1E0((*server.Object)(p1))
	}
	for i := nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = nox_xxx_getNextPlayerUnit_4DA7F0(i) {
		if unsafe.Pointer(nox_xxx_playerGetPossess_4DDF30(i)) == p1 {
			nox_xxx_playerObserveClear_4DDEF0(i)
		}
	}
	nox_xxx_monsterClearActionStack_50A3A0((*nox_object_t)(p1))
	nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 31, internCStr("GAME4_1.c"), 117)
	nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 30, internCStr("GAME4_1.c"), 118)
	result := nox_xxx_unitIsZombie_534A40((*server.Object)(p1))
	if result == 0 {
		AsObjectP(p1).ObjFlags = object.Flags(uint32(AsObjectP(p1).ObjFlags) &^ uint32(0x80))
		nox_xxx_action_4DA9F0((*nox_object_t)(p1))
		nox_xxx_unitClearBuffs_4FF580((*nox_object_t)(p1))
		doDecay := false
		var v5 int
		if int8(asMonsterUpdate(v1).StatusFlags) < 0 {
			v5 = nox_common_randomInt_415FA0(10, 20)
			doDecay = true
		} else if nox_common_gameFlags_check_40A5C0(4096) {
			v5 = nox_common_randomInt_415FA0(5, 8)
			doDecay = true
		}
		if doDecay {
			nox_xxx_unitSetDecayTime_511660((*nox_object_t)(p1), int32(gameFPS()*uint32(v5)))
		}
		v6 := unsafe.Pointer(AsObjectP(p1).ObjOwner)
		if v6 != nil && uint8(AsObjectP(v6).ObjClass)&4 != 0 {
			v8 := AsObjectP(v6).UpdateData
			AsObjectP(p1).ObjSubClass = object.SubClass(uint32(AsObjectP(p1).ObjSubClass) &^ uint32(0x80))
			plInd := int32(asPlayerUpdate(v8).Player.PlayerInd)
			nox_xxx_netFxShield_0_4D9200(plInd, (*server.Object)(p1))
			nox_xxx_netUnmarkMinimapObj_417300(int(plInd), (*nox_object_t)(p1), 1)
		}
		AsObjectP(p1).ObjSubClass = object.SubClass(uint32(AsObjectP(p1).ObjSubClass) &^ uint32(0x100))
		nox_xxx_unitTransferSlaves_4EC4B0((*nox_object_t)(p1))
		nox_xxx_unitClearOwner_4EC300((*nox_object_t)(p1))
		if uint32(AsObjectP(p1).ObjSubClass)&0x2000 == 0 {
			nox_xxx_dropAllItems_4EDA40(a1)
		}
		if !nox_common_gameFlags_check_40A5C0(2048) && asMonsterUpdate(v1).Field547 == 2 && asMonsterUpdate(v1).Field546 == 2 {
			if unsafe.Pointer(AsObjectP(p1).Obj130) != nil {
				v11 := unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(unsafe.Pointer(AsObjectP(p1).Obj130))))
				if uint8(AsObjectP(v11).ObjClass)&4 != 0 {
					sub_4FC0B0((*nox_object_t)(v11), 1)
				}
			}
		}
		if nox_common_gameFlags_check_40A5C0(4096) {
			result = 1
			v12 := unsafe.Pointer(AsObjectP(p1).Obj130)
			if v12 != nil {
				pRes := unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(v12)))
				result = int32(uintptr(pRes))
				if uint8(AsObjectP(pRes).ObjClass)&4 != 0 {
					result = sub_4D6170(result)
				}
			}
		} else {
			result = 0
		}
	}
	return result
}

func sub_50D2A0(a1, a2 int32) int32 {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	mud := asMonsterUpdate(AsObjectP(p1).UpdateData)
	pair := (*u32Pair294)(p2)
	mud.Field92 = pair.A
	mud.Field93 = pair.B
	result := sub_547F20(a1, (*float32)(p2))
	mud.Field74 = uint32(result)
	mud.Field91 = 0
	return result
}

func sub_50D2E0(a1 int32) int32 {
	p1 := intPtr(a1)
	v1 := AsObjectP(p1).UpdateData
	mud := asMonsterUpdate(v1)
	v2 := int32(mud.Field74)
	if v2 != 0 && mud.Field2 == 0 {
		v3 := int32(mud.Field91)
		v4 := u32Ptr(monsterWaypoints((*server.MonsterUpdateData)(v1))[v3])
		wp := asWaypoint(v4)
		v5 := float64(wp.PosVec.X) - float64(AsObjectP(p1).PosVec.X)
		v6 := float64(wp.PosVec.Y) - float64(AsObjectP(p1).PosVec.Y)
		if v6*v6+v5*v5 < 64.0 {
			if v3 == v2-1 {
				mud.Field74 = 0
				return 1
			}
			mud.Field91 = uint32(v3 + 1)
			v4 = u32Ptr(monsterWaypoints((*server.MonsterUpdateData)(v1))[v3+1])
		}
		v8 := unsafe.Pointer(&(*nox_waypoint_t)(v4).pos)
		nox_xxx_creatureSetDetailedPath_50D220((*nox_object_t)(p1), (*float2)(v8))
		if uint8(mud.Field71) == 0 {
			v9 := int(int32(mud.Field2))
			wpPos := (*u32Pair294)(v8)
			if v9 == 0 {
				mud.Field1 = wpPos.A
				mud.Field2 = wpPos.B
			} else {
				*(*u32Pair294)(unsafe.Pointer(&mud.Path[v9-1])) = *wpPos
			}
		}
	}
	if nox_xxx_creatureActuallyMove_50D3B0((*float32)(p1)) != 0 && uint8(mud.Field71) == 2 {
		return 1
	}
	return 0
}

func nox_xxx_creatureActuallyMove_50D3B0(a1 *float32) int32 {
	p1 := unsafe.Pointer(a1)
	v1 := AsObjectP(p1).UpdateData
	v2 := int32(0)
	pathLen := int32(asMonsterUpdate(v1).Field2)
	if pathLen != 0 {
		var v23 float4
		v23.field_0 = float32(AsObjectP(p1).PosVec.X)
		v23.field_4 = float32(AsObjectP(p1).PosVec.Y)
		v4 := int32(asMonsterUpdate(v1).Field67)
		var v16, v18 unsafe.Pointer
		var v19 int32
		v17 := float32(10000000.0)
		if v4 >= pathLen {
			asMonsterUpdate(v1).Field2 = 0
			return 0
		}
		mud := (*server.MonsterUpdateData)(v1)
		for ; v4 < pathLen; v4++ {
			pt := &mud.Path[v4]
			v5 := unsafe.Pointer(pt)
			v23.field_8 = float32(pt.X)
			v23.field_C = float32(pt.Y)
			if nox_xxx_mapTraceRay_535250(&v23, nil, nil, int8(int8(-124))) != 0 {
				v6 := float64(v23.field_8) - float64(AsObjectP(p1).PosVec.X)
				v7 := float64(v23.field_C) - float64(AsObjectP(p1).PosVec.Y)
				v8 := v7*v7 + v6*v6
				if v8 > 64.0 {
					if v16 == nil || float64(v17) > v8 {
						v17 = float32(v8)
						v16 = v5
						v2 = v4
					}
				} else {
					if v4 == pathLen-1 {
						asMonsterUpdate(v1).Field2 = 0
						return 1
					}
					v18 = v5
					v19 = v4
				}
			}
		}
		if v16 == nil {
			if v18 == nil {
				asMonsterUpdate(v1).Field2 = 0
				return 0
			}
			v2 = v19
		}
		*memmap.PtrUint32(0x5D4594, 2386204) = uint32(v2)
		asMonsterUpdate(v1).Field67 = uint32(v2)
		v20 := asMonsterUpdate(v1).Path[v2].X - AsObjectP(p1).PosVec.X
		v11 := float64(asMonsterUpdate(v1).Path[v2].Y - AsObjectP(p1).PosVec.Y)
		v21 := float32(v11)
		v24 := float32(math.Sqrt(v11*float64(v21)+float64(v20*v20)) + memmap.Float64(0x581450, 10288))
		var v22 float2
		var v12 float64
		if v2 <= 0 {
			v22.field_0 = float32(mud.Path[1].X - mud.Path[0].X)
			v12 = float64(mud.Path[1].Y - mud.Path[0].Y)
		} else {
			v22.field_0 = float32(asMonsterUpdate(v1).Path[v2].X - asMonsterUpdate(v1).Path[v2-1].X)
			v12 = float64(asMonsterUpdate(v1).Path[v2].Y - asMonsterUpdate(v1).Path[v2-1].Y)
		}
		v22.field_4 = float32(v12)
		v13 := uint16(nox_xxx_math_509ED0(&v22))
		AsObjectP(p1).Direction1 = server.Dir16(v13)
		AsObjectP(p1).Direction2 = server.Dir16(v13)
		var v15 float64
		if uint32(asMonsterUpdate(v1).StatusFlags)&0x4000 != 0 {
			v15 = float64(asMonsterUpdate(v1).MonsterDef.RunMultiplier96) * float64(AsObjectP(p1).SpeedCur)
		} else {
			v15 = float64(AsObjectP(p1).SpeedCur)
		}
		AsObjectP(p1).ForceVec.X = float32(v15 * float64(v20) / float64(v24))
		AsObjectP(p1).ForceVec.Y = float32(v15 * float64(v21) / float64(v24))
	}
	return 0
}

func nox_xxx_creatureSetMovePath_50D5A0(a1 int32) int32 {
	p1 := intPtr(a1)
	v1 := AsObjectP(p1).UpdateData
	mud := (*server.MonsterUpdateData)(v1)
	v3 := unsafe.Pointer(&mud.AIStack[mud.AIStackInd].Args[0])
	argPos := (*float2)(v3)
	v2 := float64(argPos.field_0) - float64(AsObjectP(p1).PosVec.X)
	v4 := float64(argPos.field_4) - float64(AsObjectP(p1).PosVec.Y)
	if math.Sqrt(v4*v4+v2*v2)+memmap.Float64(0x581450, 10288) <= 8.0 {
		return 1
	}
	var v14 float4
	v14.field_0 = float32(AsObjectP(p1).PosVec.X)
	v14.field_4 = float32(AsObjectP(p1).PosVec.Y)
	v14.field_8 = argPos.field_0
	v14.field_C = argPos.field_4
	v7 := int8((uint32(AsObjectP(p1).ObjFlags) >> 12) & 4)
	rayBlocked := nox_xxx_mapTraceRay_535250(&v14, nil, nil, v7) == 0
	v9 := asMonsterUpdate(v1).Field2
	if rayBlocked {
		if v9 == 0 {
			if asMonsterUpdate(v1).Field74 == 0 || (gameFrame()-asMonsterUpdate(v1).Field70 > 10 &&
				func() bool {
					v12 := float64(math.Float32frombits(mud.Field92)) - float64(argPos.field_0)
					v13 := float64(math.Float32frombits(mud.Field93)) - float64(argPos.field_4)
					return v13*v13+v12*v12 > 10000.0
				}()) {
				sub_50D2A0(a1, int32(uintptr(v3)))
			}
			if asMonsterUpdate(v1).Field74 != 0 {
				if sub_50D2E0(a1) != 0 {
					asMonsterUpdate(v1).Field2 = 0
					asMonsterUpdate(v1).Field74 = 0
					return 1
				}
				return 0
			}
			cs, free_cs := cStr(" ** Waypoint path failed, doing detailed path\n")
			c294_ai_debug_printf(cs)
			free_cs()
			nox_xxx_creatureSetDetailedPath_50D220((*nox_object_t)(p1), argPos)
		}
	} else if v9 == 0 || (gameFrame()-asMonsterUpdate(v1).Field70 > 10 &&
		func() bool {
			v10 := float64(asMonsterUpdate(v1).Field68.X) - float64(argPos.field_0)
			v11 := float64(asMonsterUpdate(v1).Field68.Y) - float64(argPos.field_4)
			return v11*v11+v10*v10 > 2500.0
		}()) {
		nox_xxx_creatureSetDetailedPath_50D220((*nox_object_t)(p1), argPos)
	}
	if asMonsterUpdate(v1).Field74 != 0 {
		if sub_50D2E0(a1) != 0 {
			asMonsterUpdate(v1).Field2 = 0
			asMonsterUpdate(v1).Field74 = 0
			return 1
		}
		return 0
	}
	if asMonsterUpdate(v1).Field2 != 0 && nox_xxx_creatureActuallyMove_50D3B0((*float32)(p1)) != 0 {
		asMonsterUpdate(v1).Field2 = 0
		return 1
	}
	return 0
}

func sub_50D960() int32 {
	cs, free_cs := cStr("MaxOnscreenMonsterCount")
	v34 := float32(nox_xxx_gamedataGetFloat_419D40(cs))
	free_cs()
	v35 := int32(nox_float2int(v34))
	v36 := 0
	clear(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 2386232)), 0x80))
	v0 := unsafe.Pointer(nox_xxx_getFirstPlayerUnit_4DA7C0())
	if v0 != nil {
		for v0 != nil {
			v1 := AsObjectP(v0).UpdateData
			v2 := unsafe.Pointer(asPlayerUpdate(v1).Player)
			plIdx := uintptr(AsPlayerP(v2).PlayerInd)
			*memmap.PtrUint32(0x5D4594, 2386232+4*plIdx) = 0
			if AsPlayerP(v2).Field4792 != 0 {
				var a2, v39 float4
				w := float64(AsPlayerP(v2).Field10)
				h := float64(AsPlayerP(v2).Field12)
				a2.field_0 = float32(float64(AsObjectP(v0).PosVec.X) - w - 100.0)
				a2.field_4 = float32(float64(AsObjectP(v0).PosVec.Y) - h - 100.0)
				a2.field_8 = float32(w + float64(AsObjectP(v0).PosVec.X) + 100.0)
				a2.field_C = float32(h + float64(AsObjectP(v0).PosVec.Y) + 100.0)
				for v3 := (*nox_spawn_t)(u32Ptr(uint32(dword_5d4594_2386212))); v3 != nil; v3 = v3.next {
					objP := unsafe.Pointer(v3.obj)
					if sub_428220((*float2)(unsafe.Pointer(&AsObjectP(objP).PosVec)), &a2) != 0 {
						v39.field_0 = float32(AsObjectP(v0).PosVec.X)
						v39.field_4 = float32(AsObjectP(v0).PosVec.Y)
						v39.field_8 = float32(AsObjectP(objP).PosVec.X)
						v39.field_C = float32(AsObjectP(objP).PosVec.Y)
						if nox_xxx_mapTraceRay_535250(&v39, nil, nil, 69) != 0 {
							v5 := sub_50DE60(v3.obj)
							if v5 == nil {
								v6 := (*nox_monster_list_t)(nox_alloc_class_new_obj_zero((*nox_alloc_class)(nox_alloc_monsterList_2386220)))
								v5 = v6
								if v6 == nil {
									break
								}
								v6.next = (*nox_monster_list_t)(u32Ptr(uint32(dword_5d4594_2386224)))
								if dword_5d4594_2386224 != 0 {
									(*nox_monster_list_t)(u32Ptr(uint32(dword_5d4594_2386224))).prev = v6
								}
								dword_5d4594_2386224 = uint32(uintptr(unsafe.Pointer(v6)))
								dword_5d4594_2386228++
								v6.obj = v3.obj
							}
							v5.players |= uint32(1) << AsPlayerP(v2).PlayerInd
							v7 := uintptr(AsPlayerP(v2).PlayerInd)
							*memmap.PtrUint32(0x5D4594, 2386232+4*v7)++
							if int32(memmap.Uint32(0x5D4594, 2386232+4*v7)) > v35 {
								v36 = 1
							}
							v5.dist[v7] = float32(nox_xxx_calcDistance_4E6C00(v3.obj, (*nox_object_t)(v0)))
						}
					}
				}
			}
			v0 = unsafe.Pointer(nox_xxx_getNextPlayerUnit_4DA7F0((*nox_object_t)(v0)))
		}
		if v36 != 0 {
			for i := (*nox_monster_list_t)(u32Ptr(uint32(dword_5d4594_2386224))); i != nil; i = i.next {
				v9 := 0.0
				v10 := 0
				for idx := 0; idx < 32; idx++ {
					if i.dist[idx] != 0.0 {
						v9 += float64(i.dist[idx])
						v10++
					}
				}
				i.avg_dist = float32(v9 / float64(v10))
			}
			for j := (*nox_monster_list_t)(u32Ptr(uint32(dword_5d4594_2386224))); j != nil; j = j.next {
				for k := j.next; k != nil; k = k.next {
					if float64(k.avg_dist) > float64(j.avg_dist) {
						v15 := j.next
						if v15 == k {
							v16 := j.prev
							k.prev = v16
							if v16 != nil {
								v16.next = k
							}
							v17 := k.next
							j.next = v17
							if v17 != nil {
								v17.prev = j
							}
							j.prev = k
							k.next = j
						} else {
							v18 := j.prev
							v19 := k.next
							v20 := k.prev
							if v18 != nil {
								v18.next = k
							}
							if v20 != nil {
								v20.next = j
							}
							if v15 != nil {
								v15.prev = k
							}
							if v19 != nil {
								v19.prev = j
							}
							j.prev = v20
							j.next = v19
							k.prev = v18
							k.next = v15
						}
						if uint32(uintptr(unsafe.Pointer(j))) == uint32(dword_5d4594_2386224) {
							dword_5d4594_2386224 = uint32(uintptr(unsafe.Pointer(k)))
						}
						j, k = k, j
					}
				}
			}
			for {
				v22 := int32(0)
				v23 := 0
				for v24 := 0; v24 < 32; v24++ {
					c := int32(memmap.Uint32(0x5D4594, uintptr(2386232+4*v24)))
					if c > v22 {
						v22 = c
						v23 = v24
					}
				}
				if v22 <= v35 {
					break
				}
				v26 := (*nox_monster_list_t)(u32Ptr(uint32(dword_5d4594_2386224)))
				v37 := 1
				for v26 != nil && v37 == 1 {
					v27 := v26.next
					if v26.players&(1<<uint(v23)) != 0 {
						nox_xxx_delayedDeleteObject_4E5CC0(v26.obj)
						for v28 := 0; v28 < 32; v28++ {
							if v26.players&(1<<uint(v28)) != 0 {
								*memmap.PtrUint32(0x5D4594, uintptr(2386232+4*v28))--
							}
						}
						if v26.next != nil {
							v26.next.prev = v26.prev
						}
						if v26.prev != nil {
							v26.prev.next = v26.next
						} else {
							dword_5d4594_2386224 = uint32(uintptr(unsafe.Pointer(v26.next)))
						}
						nox_alloc_class_free_obj_first((*nox_alloc_class)(nox_alloc_monsterList_2386220), unsafe.Pointer(v26))
						dword_5d4594_2386228--
						if int32(memmap.Uint32(0x5D4594, uintptr(2386232+4*v23))) <= v35 {
							v37 = 0
						}
					}
					v26 = v27
				}
			}
		}
	}
	return sub_50DE10()
}

func sub_50DE80(a1 int32, a2 *float32) int32 {
	cs, free_cs := cStr("MaxOnscreenMonsterCount")
	v7 := float32(nox_xxx_gamedataGetFloat_419D40(cs))
	free_cs()
	v2 := int32(nox_float2int(v7))
	for v3 := unsafe.Pointer(nox_xxx_getFirstPlayerUnit_4DA7C0()); v3 != nil; v3 = unsafe.Pointer(nox_xxx_getNextPlayerUnit_4DA7F0((*nox_object_t)(v3))) {
		v4 := AsObjectP(v3).UpdateData
		v5 := unsafe.Pointer(asPlayerUpdate(v4).Player)
		if AsPlayerP(v5).Field4792 != 0 {
			var a2a float4
			w := float64(AsPlayerP(v5).Field10)
			h := float64(AsPlayerP(v5).Field12)
			a2a.field_0 = float32(float64(AsObjectP(v3).PosVec.X) - w - 100.0)
			a2a.field_4 = float32(float64(AsObjectP(v3).PosVec.Y) - h - 100.0)
			a2a.field_8 = float32(w + float64(AsObjectP(v3).PosVec.X) + 100.0)
			a2a.field_C = float32(h + float64(AsObjectP(v3).PosVec.Y) + 100.0)
			if sub_428220((*float2)(unsafe.Pointer(a2)), &a2a) != 0 {
				*memmap.PtrUint32(0x5D4594, 2386208) = 0
				c294_getUnitsInRect_50DFB0(&a2a, v3)
				if int32(memmap.Uint32(0x5D4594, 2386208)) >= v2 {
					return 0
				}
			}
		}
	}
	return 1
}

func nox_xxx_shopGetItemCost_50E3D0(a1 int32, a2 *server.TradeSession, p3 *server.Object) int32 {
	v31 := float32(float64(p3.Worth))
	if memmap.Uint32(0x5D4594, 2386504) == 0 {
		for _, g := range []struct {
			off  uintptr
			name string
		}{
			{2386504, "Diamond"},
			{2386508, "Ruby"},
			{2386512, "Emerald"},
		} {
			cs, free_cs := cStr(g.name)
			*memmap.PtrUint32(0x5D4594, g.off) = objectTypeIndByIDC(cs)
			free_cs()
		}
	}
	var v4 unsafe.Pointer
	if a2 != nil && a2.IsShop != 0 {
		v6 := a2.Player1
		if uint8(v6.ObjClass)&4 != 0 {
			v6 = a2.Player2
		}
		v4 = v6.InitData
	}
	v7 := uint32(p3.ObjClass)
	if v7&0x100 != 0 {
		v8 := uint32(p3.ObjSubClass)
		if v8&1 != 0 {
			spellID := *(*uint8)(p3.UseData.Ptr)
			v31 = float32(float64(uint16(nox_xxx_spellPrice_424C40(int(spellID)))))
		} else if v8&2 != 0 {
			worth := nox_objectTypeGetWorth((*int8)(p3.UseData.Ptr))
			if worth >= 0 {
				v31 = float32(float64(worth))
			}
			if nox_common_gameFlags_check_40A5C0(4096) {
				cs, free_cs := cStr("QuestGuideWorthMultiplier")
				v31 = float32(float64(nox_xxx_gamedataGetFloat_419D40(cs)) * float64(v31))
				free_cs()
			}
		}
	}
	if uint32(p3.ObjClass)&0x13001000 != 0 {
		v11 := (*server.ModifierInitData)(p3.InitData)
		for v12 := 0; v12 < 4; v12++ {
			mod := v11.Modifiers[v12]
			if mod != nil {
				v29f := float32(float64(mod.Price20))
				var v13 float64
				if nox_common_gameFlags_check_40A5C0(4096) {
					cs, free_cs := cStr("QuestModifierWorthMultiplier")
					v13 = float64(nox_xxx_gamedataGetFloat_419D40(cs)) * float64(v29f)
					free_cs()
				} else {
					v13 = float64(v29f)
				}
				v31 = float32(v13 + float64(v31))
			}
		}
	}
	v14 := uint32(p3.ObjClass)
	v30 := v31
	if v14&0x1000000 != 0 && uint8(p3.ObjSubClass)&0x82 != 0 {
		v15 := (*mapAmmoUse)(p3.UseData.Ptr)
		if v15.Field2 == 0 && v15.Field0 != 0 {
			var key string
			if nox_common_gameFlags_check_40A5C0(4096) {
				key = "DefaultAmmoAmountQuest"
			} else {
				key = "DefaultAmmoAmount"
			}
			cs, free_cs := cStr(key)
			v16 := float32(nox_xxx_gamedataGetFloat_419D40(cs))
			free_cs()
			v17 := int32(nox_float2int(v16))
			v18 := float64(v17)
			v19 := int32(v15.Field1)
			if v19 > v17 {
				v28 := float32(float64(v31) / v18)
				v31 = float32(float64(v19-v17)*float64(v28) + float64(v31))
			} else {
				v31 = float32(float64(v19) / v18 * float64(v31))
			}
		}
	} else if v14&0x1000 != 0 && uint32(p3.ObjSubClass)&0x47F0000 != 0 {
		v20 := p3.UseData.Ptr
		if (*mapWeaponUse)(v20).Limit != 0 {
			v31 = float32(float64((*mapWeaponUse)(v20).Current) / float64((*mapWeaponUse)(v20).Limit) * float64(v31))
		}
	}
	if v4 != nil && a2 != nil && a2.IsShop != 0 && a1 != 0 {
		m := (*server.ShopkeeperInitData)(v4).Field1716
		v31 = v31 * m
		v30 = v30 * m
	}
	v21 := p3.HealthData
	if v21 != nil && v21.Max != 0 {
		v31 = float32(float64(v21.Cur) / float64(v21.Max) * float64(v31))
	}
	if v4 != nil && a1 == 0 {
		var v22 float64
		if nox_common_gameFlags_check_40A5C0(4096) {
			cs, free_cs := cStr("QuestSellMultiplier")
			v22 = float64(nox_xxx_gamedataGetFloat_419D40(cs))
			free_cs()
		} else {
			v22 = float64((*server.ShopkeeperInitData)(v4).Field1720)
		}
		v23 := uint32(p3.TypeInd)
		if v23 != memmap.Uint32(0x5D4594, 2386504) && v23 != memmap.Uint32(0x5D4594, 2386512) && v23 != memmap.Uint32(0x5D4594, 2386508) {
			v31 = float32(v22 * float64(v31))
			v30 = float32(v22 * float64(v30))
		}
	}
	if nox_common_gameFlags_check_40A5C0(4096) && a1 == 0 && uint32(p3.ObjClass)&0x3001000 != 0 && (*mapItemUpdate)(p3.UpdateData).Field4&1 != 0 {
		v30 = 0.0
		v31 = 1.0
	} else if v31 < 1.0 {
		v31 = 1.0
	}
	if v30 < 1.0 {
		v30 = 1.0
	}
	if a1 == 2 {
		cs, free_cs := cStr("RepairCoefficient")
		v24 := float64(nox_xxx_gamedataGetFloat_419D40(cs)) * float64(v30-v31)
		free_cs()
		v31 = float32(v24)
		if v24 < 1.0 {
			v31 = 1.0
		}
	}
	return nox_float2int(float32(v31))
}

func nox_xxx_loadShopItems_50E970(a1 *server.TradeSession) {
	v2 := a1.Player1
	if !(v2 != nil && uint8(v2.ObjClass)&2 != 0 && uint8(v2.ObjSubClass)&8 != 0) {
		v2 = a1.Player2
		if !(v2 != nil && uint8(v2.ObjClass)&2 != 0 && uint8(v2.ObjSubClass)&8 != 0) {
			return
		}
	}
	addObj := func(obj *server.Object) {
		if obj != nil {
			nox_xxx_addItemToShopSession_50EE00(a1, obj)
		}
	}
	if nox_common_gameFlags_check_40A5C0(4096) {
		cs, free_cs := cStr("ShopAnkhCutoffStage")
		v40 := float32(nox_xxx_gamedataGetFloat_419D40(cs))
		free_cs()
		v4 := uint32(nox_float2int(v40))
		if uint32(nox_game_getQuestStage_4E3CC0()) < v4 {
			csA, free_csA := cStr("AnkhTradable")
			addObj(asObjectS(nox_xxx_newObjectByTypeID_4E3810(csA)))
			free_csA()
		}
		for off := uintptr(234816); memmap.Uint32(0x587000, off) != 0; off += 4 {
			namePtr := (*int8)(u32Ptr(memmap.Uint32(0x587000, off)))
			addObj(asObjectS(nox_xxx_newObjectByTypeID_4E3810(namePtr)))
		}
		csR, free_csR := cStr("RewardMarker")
		v10 := asObjectS(nox_xxx_newObjectByTypeID_4E3810(csR))
		free_csR()
		if v10 != nil {
			v12 := v10.InitData
			v14 := uint32(nox_game_getQuestStage_4E3CC0() + 2)
			for _, mask := range []uint32{8, 8, 8, 8, 16, 16, 16, 16, 1, 1, 1, 1, 1, 1, 4, 4, 4} {
				*(*uint32)(v12) = mask
				addObj(AsObjectP(unsafe.Pointer(nox_server_rewardgen_activateMarker_4F0720(int32(uintptr(unsafe.Pointer(v10))), v14))))
			}
			if nox_common_randomInt_415FA0(0, 100) > 90 {
				*(*uint32)(v12) = 2
				addObj(AsObjectP(unsafe.Pointer(nox_server_rewardgen_activateMarker_4F0720(int32(uintptr(unsafe.Pointer(v10))), v14))))
			}
			nox_xxx_delayedDeleteObject_4E5CC0(asObjectC(v10))
		}
	} else {
		v33 := v2.InitData
		if v33 != nil {
			cnt := int(*(*uint8)(v33))
			if cnt > 0 {
				attrs, free44 := alloc.New(server.ModifierInitData{})
				defer free44()
				fnSpell := uint32(c294_fn_XFerSpellReward())
				fnAbil := uint32(c294_fn_XFerAbilityReward())
				fnGuide := uint32(c294_fn_XFerFieldGuide())
				type shopItem294 struct {
					TypeInd uint32
					Count   uint8
					_       [3]byte
					Param   uint32
					Mods    [4]*server.ModifierEff
				}
				sk := (*server.ShopkeeperInitData)(v33)
				items := unsafe.Slice((*shopItem294)(unsafe.Pointer(&sk.Field4)), cnt)
				for v42 := 0; v42 < cnt; v42++ {
					it := &items[v42]
					n := int(it.Count)
					for v41 := 0; v41 < n; v41++ {
						v35 := asObjectS(nox_xxx_newObjectWithTypeInd_4E3450(int(it.TypeInd)))
						if v35 != nil {
							if uint32(v35.ObjClass)&0x13001000 != 0 {
								attrs.Modifiers = it.Mods
								nox_xxx_modifSetItemAttrs_4E4990(asObjectC(v35), attrs)
							}
							xfer := uint32(uintptr(v35.Xfer))
							if xfer == fnSpell {
								*(*uint8)(v35.UseData.Ptr) = byte(it.Param)
							}
							if xfer == fnAbil {
								*(*uint8)(v35.UseData.Ptr) = byte(it.Param)
							}
							if xfer == fnGuide {
								cStrcpy((*int8)(v35.UseData.Ptr), nox_xxx_getUnitNameByThingType_4E3A80(int(it.Param)))
							}
							addObj(v35)
						}
					}
				}
			}
		}
	}
}

func nox_xxx_addItemToShopSession_50EE00(a1 *server.TradeSession, p2 *server.Object) *server.TradeItem {
	v3 := (*server.TradeItem)(nox_alloc_class_new_obj_zero((*nox_alloc_class)(nox_alloc_tradeItems_2386496)))
	if v3 != nil {
		v3.Item = p2
		v3.Cost = uint32(nox_xxx_shopGetItemCost_50E3D0(1, a1, p2))
		v4 := uint32(sub_50EEC0(v3))
		if a1.ShopItems != nil {
			if v4 <= uint32(sub_50EEC0(a1.ShopItems)) {
				v3.Prev = nil
				v3.Next = a1.ShopItems
				a1.ShopItems.Prev = v3
				a1.ShopItems = v3
			} else {
				v5 := a1.ShopItems
				for i := v5.Next; i != nil; i = v5.Next {
					if v4 <= uint32(sub_50EEC0(i)) {
						break
					}
					v5 = v5.Next
				}
				v3.Next = v5.Next
				if v5.Next != nil {
					v5.Next.Prev = v3
				}
				v5.Next = v3
				v3.Prev = v5
			}
		} else {
			v3.Next = nil
			v3.Prev = nil
			a1.ShopItems = v3
		}
	}
	return v3
}

func sub_50F3A0(a1 *server.TradeSession) {
	for i := a1.Offer1; i != nil; i = i.Next {
		nox_xxx_inventoryPutImpl_4F3070(asObjectC(a1.Player1), asObjectC(i.Item), 1)
	}
	nox_xxx_playerAddGold_4FA590((*server.Object)(unsafe.Pointer(a1.Player1)), int32(*(*uint32)(a1.GoldObj1.InitData)))
	sub_50F450(a1.Player1)
	for j := a1.Offer2; j != nil; j = j.Next {
		nox_xxx_inventoryPutImpl_4F3070(asObjectC(a1.Player2), asObjectC(j.Item), 1)
	}
	nox_xxx_playerAddGold_4FA590((*server.Object)(unsafe.Pointer(a1.Player2)), int32(*(*uint32)(a1.GoldObj2.InitData)))
	sub_50F450(a1.Player2)
	a1.DetachPlayer(a1.Player1)
	a1.DetachPlayer(a1.Player2)
	sub_510000(a1)
}

func nox_xxx_tradeAccept_50F5A0(a1 *server.TradeSession, a2 *server.Object) {
	v2 := a1.Player1
	if v2 == a2 {
		a1.Accept1 = 1
	} else if a1.Player2 == a2 {
		a1.Accept2 = 1
	}
	if uint8(v2.ObjClass)&4 != 0 {
		sub_50F720(v2, a1)
	}
	v3 := a1.Player2
	if uint8(v3.ObjClass)&4 != 0 {
		sub_50F720(v3, a1)
	}
	if a1.Accept1 == 1 && a1.Accept2 == 1 {
		sub_50F790(a1, a1.Player2, a1.Offer1)
		sub_50F790(a1, a1.Player1, a1.Offer2)
		sub_50F7F0(a1.Player2, a1.GoldObj1)
		sub_50F7F0(a1.Player1, a1.GoldObj2)
		sub_50F6B0(a1.Offer1)
		v7 := a1.Offer2
		a1.Offer1 = nil
		sub_50F6B0(v7)
		a1.Offer2 = nil
		*(*uint32)(a1.GoldObj1.InitData) = 0
		*(*uint32)(a1.GoldObj2.InitData) = 0
		a1.Gold1 = 0
		a1.Gold2 = 0
		if a1.IsShop == 1 {
			v6 := a1.Player1
			if uint8(v6.ObjClass)&4 != 0 {
				sub_50F6E0(v6)
			} else {
				sub_50F6E0(a1.Player2)
			}
		} else {
			sub_50F3A0(a1)
		}
	}
}

func sub_50F790(a1 *server.TradeSession, a2 *server.Object, a3 *server.TradeItem) {
	for i := a3; i != nil; i = i.Next {
		if uint8(a2.ObjClass)&4 != 0 {
			nox_xxx_inventoryPutImpl_4F3070(asObjectC(a2), asObjectC(i.Item), 1)
		} else {
			v4 := nox_xxx_addItemToShopSession_50EE00(a1, i.Item)
			if v4 != nil {
				v5 := a1.Player1
				if uint8(v5.ObjClass)&4 != 0 {
					sub_50F2B0(v5, v4)
				} else {
					sub_50F2B0(a1.Player2, v4)
				}
			}
		}
	}
}

func sub_50F7F0(a1, a2 *server.Object) *uint32 {
	if uint8(a1.ObjClass)&4 != 0 {
		return (*uint32)(unsafe.Pointer(nox_xxx_playerAddGold_4FA590((*server.Object)(unsafe.Pointer(a1)), int32(*(*uint32)(a2.InitData)))))
	}
	return (*uint32)(unsafe.Pointer(a1))
}

func sub_50FB90(a1 *server.TradeSession) *uint32 {
	isP1 := uint32(a1.Player1.ObjClass) & 4
	if isP1 == 4 && uint8(a1.Player2.ObjClass)&4 == 4 {
		return (*uint32)(u32Ptr(isP1))
	}
	v3 := a1.GoldObj1.InitData
	if isP1 != 0 {
		nox_xxx_playerAddGold_4FA590((*server.Object)(unsafe.Pointer(a1.Player1)), int32(*(*int32)(v3)))
	}
	*(*uint32)(v3) = 0
	v5 := a1.GoldObj2.InitData
	if uint8(a1.Player2.ObjClass)&4 != 0 {
		nox_xxx_playerAddGold_4FA590((*server.Object)(unsafe.Pointer(a1.Player2)), int32(*(*int32)(v5)))
	}
	*(*uint32)(v5) = 0
	a1.Gold1 = a1.OfferTotal(a1.Player1)
	res := a1.OfferTotal(a1.Player2)
	a1.Gold2 = uint32(res)
	v8 := uint32(a1.Gold1)
	if res <= v8 {
		if res < v8 {
			v12 := v8 - res
			if uint8(a1.Player2.ObjClass)&4 != 0 {
				v13 := uint32(nox_xxx_playerGetGold_4FA6B0(a1.Player2))
				delta := v12
				if v13 < v12 {
					delta = v13
				}
				a1.Gold2 += uint32(delta)
				g2 := a1.GoldObj2.InitData
				*(*uint32)(g2) = *(*uint32)(g2) + delta
				return (*uint32)(unsafe.Pointer(nox_xxx_playerSubGold_4FA5D0((*server.Object)(unsafe.Pointer(a1.Player2)), uint32(delta))))
			}
			a1.Gold2 = uint32(v8)
			g2 := a1.GoldObj2.InitData
			*(*uint32)(g2) = *(*uint32)(g2) + v12
			return (*uint32)(g2)
		}
		return (*uint32)(u32Ptr(res))
	}
	v9 := res - v8
	if uint8(a1.Player1.ObjClass)&4 != 0 {
		v10 := uint32(nox_xxx_playerGetGold_4FA6B0(a1.Player1))
		delta := v9
		if v10 < v9 {
			delta = v10
		}
		a1.Gold1 += uint32(delta)
		g1 := a1.GoldObj1.InitData
		*(*uint32)(g1) = *(*uint32)(g1) + delta
		return (*uint32)(unsafe.Pointer(nox_xxx_playerSubGold_4FA5D0((*server.Object)(unsafe.Pointer(a1.Player1)), uint32(delta))))
	}
	a1.Gold1 = uint32(v9 + v8)
	g1 := a1.GoldObj1.InitData
	*(*uint32)(g1) = *(*uint32)(g1) + v9
	return (*uint32)(g1)
}

func nox_xxx_tradeP2PAddOfferMB_50FE20(a1 *server.TradeSession, a2 int32) int32 {
	v2 := a1.Offer1.FindByNetCode(uint32(a2))
	var v3 *server.Object
	if v2 != nil {
		v3 = a1.Player1
	} else {
		v2 = a1.Offer2.FindByNetCode(uint32(a2))
		if v2 == nil {
			return 0
		}
		v3 = a1.Player2
	}
	if uint8(v3.ObjClass)&4 != 0 {
		nox_xxx_inventoryPutImpl_4F3070(asObjectC(v3), asObjectC(v2.Item), 1)
	} else {
		v5 := nox_xxx_addItemToShopSession_50EE00(a1, v2.Item)
		if v5 != nil {
			v6 := a1.Player1
			if uint8(v6.ObjClass)&4 == 0 {
				v6 = a1.Player2
			}
			sub_50F2B0(v6, v5)
		}
	}
	if v2.Next != nil {
		v2.Next.Prev = v2.Prev
	}
	if v2.Prev != nil {
		v2.Prev.Next = v2.Next
	}
	if a1.Player1 == v3 {
		if a1.Offer1 == v2 {
			a1.Offer1 = v2.Next
		}
	} else if a1.Offer2 == v2 {
		a1.Offer2 = v2.Next
	}
	sub_50FB90(a1)
	a1.Accept1 = 0
	a1.Accept2 = 0
	if uint8(a1.Player1.ObjClass)&4 != 0 {
		if uint8(a1.Player2.ObjClass)&4 == 0 && int32(a1.Gold2) <= int32(a1.Gold1) {
			a1.Accept2 = 1
		}
	} else if int32(a1.Gold1) <= int32(a1.Gold2) {
		a1.Accept1 = 1
	}
	if uint8(a1.Player1.ObjClass)&4 != 0 {
		nox_xxx_tradeP2PUpdStuff_50FA00(a1.Player1, a1)
		sub_50FF90(a1.Player1, v2.Item)
		sub_50F720(a1.Player1, a1)
	}
	if uint8(a1.Player2.ObjClass)&4 != 0 {
		nox_xxx_tradeP2PUpdStuff_50FA00(a1.Player2, a1)
		sub_50FF90(a1.Player2, v2.Item)
		sub_50F720(a1.Player2, a1)
	}
	nox_alloc_class_free_obj_first((*nox_alloc_class)(nox_alloc_tradeItems_2386496), unsafe.Pointer(v2))
	return 1
}

func sub_5108D0(a1 *server.Object, a2 *server.TradeSession, a3 int32) *uint32 {
	v3 := 0
	result := a1.InvFirstItem
	v5 := asPlayerUpdate(a1.UpdateData)
	pkt, freePacket := alloc.New(tradeCostPacket{})
	defer freePacket()
	pkt.tradeRequest = tradeRequest{Op: 0xc9, Action: 31, Item: uint16(a3)}

	if result != nil {
		for result.NetCode != uint32(a3) {
			result = result.InvNextItem
			if result == nil {
				return nil
			}
		}
		if uint32(result.ObjClass)&0x1000 != 0 && uint32(result.ObjSubClass)&0x47F0000 != 0 {
			v7 := result.UseData.Ptr
			v8 := (*mapWeaponUse)(v7).Limit
			if (*mapWeaponUse)(v7).Current < v8 && v8 != 0 {
				v3 = 1
			}
		}
		v9 := result.HealthData
		if (v9 != nil && v9.Cur != v9.Max && v9.Max != 0) || v3 != 0 {
			pkt.Cost = uint32(nox_xxx_shopGetItemCost_50E3D0(2, a2, result))
			res := nox_xxx_netSendPacket0_4E5420(int32(v5.Player.PlayerInd), unsafe.Pointer(pkt), 8, 0, 1)
			return (*uint32)(intPtr(res))
		}
		nox_xxx_aud_501960(925, asObjectC(a1), 0, 0)
	}
	return (*uint32)(unsafe.Pointer(result))
}

func sub_510AE0(a1 *server.Object, a2 *server.TradeSession, a3 *uint32) *uint32 {
	p1 := int32(uintptr(unsafe.Pointer(a1)))
	result := u32Ptr(uint32(nox_xxx_playerGetGold_4FA6B0((*server.Object)(intPtr(p1)))))
	v4 := a1.InvFirstItem
	v5 := asPlayerUpdate(a1.UpdateData)
	if v4 != nil {
		result = unsafe.Pointer(a3)
		for unsafe.Pointer(uintptr(v4.NetCode)) != unsafe.Pointer(a3) {
			v4 = v4.InvNextItem
			if v4 == nil {
				return (*uint32)(result)
			}
		}
		v6 := nox_xxx_shopGetItemCost_50E3D0(2, a2, v4)
		nox_xxx_playerSubGold_4FA5D0((*server.Object)(intPtr(p1)), uint32(v6))
		nox_xxx_unitSetHP_4E4560(asObjectC(v4), uint16(v4.HealthData.Max))
		plInd := int32(v5.Player.PlayerInd)
		nox_xxx_itemReportHealth_4D87A0(plInd, asObjectC(v4))
		if uint32(v4.ObjClass)&0x1000 != 0 && uint32(v4.ObjSubClass)&0x47F0000 != 0 {
			v8 := v4.UseData.Ptr
			if nox_xxx_rechargeItem_53C520((*server.Object)(unsafe.Pointer(v4)), 100) != 0 {
				nox_xxx_netReportCharges_4D82B0(plInd, asObjectC(v4), int8((*mapWeaponUse)(v8).Current), int8((*mapWeaponUse)(v8).Limit))
			}
		}
		sub_4D8870(plInd, p1)
		nox_xxx_aud_501960(803, asObjectC(a1), 2, int32(a1.NetCode))
	}
	return (*uint32)(result)
}

func sub_510D10(a1 *server.Object, a2 *server.TradeSession, a3 int32, a4 uint32) {
	p1 := int32(uintptr(unsafe.Pointer(a1)))
	nox_xxx_playerGetGold_4FA6B0((*server.Object)(intPtr(p1)))
	v5 := asPlayerUpdate(a1.UpdateData)
	if a4 != 0 {
		for v6 := uint32(0); ; {
			v7 := a1.InvFirstItem
			if v7 == nil {
				break
			}
			for uint32(v7.TypeInd) != uint32(a3) {
				v7 = v7.InvNextItem
				if v7 == nil {
					return
				}
			}
			sub_4ED0C0(asObjectC(a1), asObjectC(v7))
			nox_xxx_delayedDeleteObject_4E5CC0(asObjectC(v7))
			v8 := nox_xxx_shopGetItemCost_50E3D0(0, a2, v7)
			nox_xxx_playerAddGold_4FA590((*server.Object)(intPtr(p1)), v8)
			sub_4D8870(int32(v5.Player.PlayerInd), p1)
			v6++
			if v6 >= a4 {
				nox_xxx_aud_501960(307, asObjectC(a1), 2, int32(a1.NetCode))
				return
			}
		}
	}
}

func nox_xxx_shopCancelSession_510DC0(a1 *server.TradeSession) {
	if a1.IsShop != 0 {
		nox_xxx_shopExit_50F4C0(a1)
	} else {
		sub_50F3A0(a1)
	}
}

func c294_ai_debug_printf(s *int8) {
	nox_ai_debug_printf_5341A0(s)
}
