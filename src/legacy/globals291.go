package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/fpu"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type mobGenUpdate291 struct {
	_       [64]byte
	Event64 uint32
}

type arrowCollideData291 struct {
	Dmg1 uint32
	Dmg2 uint32
}

func sub_545240(a1 int32, a2 *float32) int8 {
	p1 := intPtr(a1)
	pt := (*float2)(unsafe.Pointer(a2))
	v3 := float64(pt.field_0) - float64(AsObjectP(p1).PosVec.X)
	v4 := float64(pt.field_4) - float64(AsObjectP(p1).PosVec.Y)
	v5 := int(int16(AsObjectP(p1).Direction1))
	var v9 float2
	v9.field_4 = float32(v4)
	v11 := float32(math.Sqrt(v4*float64(v9.field_4)+v3*v3) + 0.001)
	v9.field_0 = float32(v3 / float64(v11))
	v6 := float64(v9.field_4) / float64(v11)
	v9.field_4 = float32(v6)
	if v6*float64(memmap.Float32(0x587000, uintptr(194136+8*v5)))-float64(v9.field_0)*float64(memmap.Float32(0x587000, uintptr(194140+8*v5))) >= 0.0 {
		AsObjectP(p1).Direction2 = server.Dir16(uint16(AsObjectP(p1).Direction2) + 8)
	} else {
		AsObjectP(p1).Direction2 = server.Dir16(uint16(AsObjectP(p1).Direction2) - 8)
	}
	for uint16(AsObjectP(p1).Direction2) >= 256 {
		AsObjectP(p1).Direction2 = server.Dir16(uint16(AsObjectP(p1).Direction2) - 256)
	}
	v7 := sub_534120((*server.Object)(intPtr(a1)), &v9)
	if v7 != 0 {
		v7 = int32(byte(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1))))
	}
	return int8(v7)
}

func sub_545340(a1 int32) int8 {
	p1 := intPtr(a1)
	off1 := uintptr(194136 + 8*int(int16(AsObjectP(p1).Direction1)))
	v1x := memmap.Float32(0x587000, off1)
	v1y := memmap.Float32(0x587000, off1+4)
	ud := AsObjectP(p1).UpdateData
	v2 := int(currentMonsterAction(ud).ArgU32(0))
	off2 := uintptr(194136 + 8*v2)
	v3 := (*float2)(memmap.PtrOff(0x587000, off2))
	if float64(memmap.Float32(0x587000, off2+4))*float64(v1x)-float64(v1y)*float64(v3.field_0) >= 0.0 {
		AsObjectP(p1).Direction2 = server.Dir16(uint16(AsObjectP(p1).Direction2) + 8)
	} else {
		AsObjectP(p1).Direction2 = server.Dir16(uint16(AsObjectP(p1).Direction2) - 8)
	}
	for uint16(AsObjectP(p1).Direction2) >= 256 {
		AsObjectP(p1).Direction2 = server.Dir16(uint16(AsObjectP(p1).Direction2) - 256)
	}
	v4 := sub_534120((*server.Object)(intPtr(a1)), v3)
	if v4 != 0 {
		v4 = int32(byte(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1))))
	}
	return int8(v4)
}

func nox_xxx_mobActionGuard_546010(a1 int32) *int32 {
	p1 := intPtr(a1)
	pushAct := func(act int) *int32 {
		return (*int32)(nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), act, internCStr("GAME5.c"), 0))
	}
	ud := (*server.MonsterUpdateData)(AsObjectP(p1).UpdateData)
	v1 := unsafe.Pointer(ud)
	v2 := unsafe.Pointer(&ud.AIStack[ud.AIStackInd])
	var result *int32
	if sub_534440((*server.Object)(intPtr(a1))) == 0 {
		result = (*int32)(intPtr(int32(sub_545E60((*nox_object_t)(p1)))))
		if result != nil {
			return result
		}
	}
	if asMonsterUpdate(v1).CurrentEnemy != nil {
		if nox_xxx_monsterCanAttackAtWill_534390((*nox_object_t)(p1)) != 0 {
			result = pushAct(15)
			if result != nil {
				v4 := unsafe.Pointer(asMonsterUpdate(v1).CurrentEnemy)
				pr := unsafe.Pointer(result)
				(*server.AIStackItem)(pr).Args[0] = uintptr(math.Float32bits(AsObjectP(v4).PosVec.X))
				(*server.AIStackItem)(pr).Args[1] = uintptr(math.Float32bits(AsObjectP(v4).PosVec.Y))
				(*server.AIStackItem)(pr).Args[2] = uintptr(gameFrame())
			}
			return result
		}
		if sub_5343C0((*server.Object)(intPtr(a1))) != 0 {
			v5 := unsafe.Pointer(asMonsterUpdate(v1).CurrentEnemy)
			v6 := float64((*server.AIStackItem)(v2).ArgF32(0)) - float64(AsObjectP(v5).PosVec.X)
			v7 := float64((*server.AIStackItem)(v2).ArgF32(1)) - float64(AsObjectP(v5).PosVec.Y)
			r := float64(asMonsterUpdate(v1).SightRange)
			if r*r > v7*v7+v6*v6 {
				if nox_xxx_unitIsPlant_534A10((*server.Object)(intPtr(a1))) != 0 {
					v8 := pushAct(63)
					if v8 != nil {
						(*server.AIStackItem)(unsafe.Pointer(v8)).Args[0] = uintptr(math.Float32bits(float32(float64(asMonsterUpdate(v1).SightRange) * 1.05)))
					}
				} else {
					v9 := pushAct(43)
					if v9 != nil {
						(*server.AIStackItem)(unsafe.Pointer(v9)).Args[0] = uintptr(0)
					}
					v10 := pushAct(52)
					if v10 != nil {
						p10 := unsafe.Pointer(v10)
						(*server.AIStackItem)(p10).Args[0] = uintptr(math.Float32bits(float32(float64(asMonsterUpdate(v1).SightRange) * 1.5)))
						(*server.AIStackItem)(p10).Args[2] = uintptr((*server.AIStackItem)(v2).ArgU32(0))
						(*server.AIStackItem)(p10).Args[3] = uintptr((*server.AIStackItem)(v2).ArgU32(1))
					}
					pushAct(40)
				}
				v11 := pushAct(15)
				if v11 != nil {
					v12 := unsafe.Pointer(asMonsterUpdate(v1).CurrentEnemy)
					p11 := unsafe.Pointer(v11)
					(*server.AIStackItem)(p11).Args[0] = uintptr(math.Float32bits(AsObjectP(v12).PosVec.X))
					(*server.AIStackItem)(p11).Args[1] = uintptr(math.Float32bits(AsObjectP(v12).PosVec.Y))
					(*server.AIStackItem)(p11).Args[2] = uintptr(gameFrame())
				}
			}
		}
	}
	if nox_xxx_unitIsMimic_534840((*server.Object)(intPtr(a1))) == 0 {
		result = (*int32)(intPtr(nox_xxx_monsterLookAtDamager_5466B0(a1)))
		if result != nil {
			return result
		}
	}
	if nox_xxx_monsterCanAttackAtWill_534390((*nox_object_t)(p1)) != 0 {
		result = (*int32)(intPtr(sub_5466F0((*nox_object_t)(p1))))
		if result != nil {
			return result
		}
	} else if nox_xxx_unitIsMimic_534840((*server.Object)(intPtr(a1))) == 0 {
		result = (*int32)(intPtr(sub_545DA0(a1)))
		if result != nil {
			return result
		}
	}
	if ((byte(gameFrame()) + uint8(AsObjectP(p1).NetCode)) & 0xF) == 0 {
		v13 := float64((*server.AIStackItem)(v2).ArgF32(0)) - float64(AsObjectP(p1).PosVec.X)
		v14 := float64((*server.AIStackItem)(v2).ArgF32(1)) - float64(AsObjectP(p1).PosVec.Y)
		if v14*v14+v13*v13 > 64.0 {
			if nox_xxx_monsterCanAttackAtWill_534390((*nox_object_t)(p1)) != 0 {
				pushAct(56)
				pushAct(59)
			}
			pushAct(44)
			result = pushAct(7)
			if result != nil {
				pr := unsafe.Pointer(result)
				(*server.AIStackItem)(pr).Args[0] = uintptr((*server.AIStackItem)(v2).ArgU32(0))
				(*server.AIStackItem)(pr).Args[1] = uintptr((*server.AIStackItem)(v2).ArgU32(1))
				(*server.AIStackItem)(pr).Args[2] = uintptr(0)
			}
			return result
		}
		if nox_xxx_unitIsMimic_534840((*server.Object)(intPtr(a1))) != 0 {
			v16 := int((*server.AIStackItem)(v2).ArgU32(2))
			if sub_534120((*server.Object)(intPtr(a1)), (*float2)(memmap.PtrOff(0x587000, uintptr(194136+8*v16)))) == 0 {
				v17 := pushAct(27)
				if v17 != nil {
					(*server.AIStackItem)(unsafe.Pointer(v17)).Args[0] = uintptr(uint32(v16))
				}
			}
		} else {
			if asMonsterUpdate(v1).Field282_1 > 0 {
				v16 := uint32(uintptr(unsafe.Pointer(asMonsterUpdate(v1).CurrentEnemy)))
				if v16 == 0 {
					v16 = asMonsterUpdate(v1).ObjectRefs[0]
					v20 := int(asMonsterUpdate(v1).Field282_1)
					for v19 := 0; v19 < v20; v19++ {
						cand := unsafe.Pointer(uintptr(asMonsterUpdate(v1).ObjectRefs[v19]))
						if uint8(AsObjectP(cand).ObjClass)&4 != 0 {
							v16 = uint32(uintptr(cand))
							break
						}
					}
				}
				p16 := u32Ptr(v16)
				var a2 float2
				a2.field_0 = float32(AsObjectP(p16).PosVec.X - AsObjectP(p1).PosVec.X)
				v21 := float64(AsObjectP(p16).PosVec.Y) - float64(AsObjectP(p1).PosVec.Y)
				v22 := math.Sqrt(v21*v21+float64(a2.field_0)*float64(a2.field_0)) + 0.001
				a2.field_0 = float32(float64(a2.field_0) / v22)
				a2.field_4 = float32(v21 / v22)
				if sub_534120((*server.Object)(intPtr(a1)), &a2) == 0 {
					v17 := pushAct(26)
					if v17 != nil {
						(*server.AIStackItem)(unsafe.Pointer(v17)).Args[0] = uintptr(v16)
					}
				}
			} else {
				v16 := int((*server.AIStackItem)(v2).ArgU32(2))
				if sub_534120((*server.Object)(intPtr(a1)), (*float2)(memmap.PtrOff(0x587000, uintptr(194136+8*v16)))) == 0 {
					pushAct(56)
					v17 := pushAct(27)
					if v17 != nil {
						(*server.AIStackItem)(unsafe.Pointer(v17)).Args[0] = uintptr(uint32(v16))
					}
				}
			}
		}
	}
	if nox_xxx_unitIsMimic_534840((*server.Object)(intPtr(a1))) != 0 ||
		gameFrame()-asMonsterUpdate(v1).Field137 <= gameFPS()>>1 ||
		(AsObjectP(p1).PosVec.X == AsObjectP(p1).PrevPos.X && AsObjectP(p1).PosVec.Y == AsObjectP(p1).PrevPos.Y) {
		result = (*int32)(intPtr(nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p1), 29)))
		if result == nil {
			result = (*int32)(intPtr(nox_xxx_mobHealSomeone_5411A0((*nox_object_t)(p1))))
		}
	} else {
		result = pushAct(25)
		if result != nil {
			pr := unsafe.Pointer(result)
			(*server.AIStackItem)(pr).Args[0] = uintptr(math.Float32bits(AsObjectP(p1).PrevPos.X))
			(*server.AIStackItem)(pr).Args[1] = uintptr(math.Float32bits(AsObjectP(p1).PrevPos.Y))
		}
	}
	return result
}

func nox_xxx_BuildWaypointPath_547F70(a1 *uint32, a2 int32, a3 *uint32, a4 int32) int32 {
	v4 := unsafe.Pointer(a1)
	if sub_547EE0((*nox_waypoint_t)(v4), 0x80) != 0 && sub_547EE0((*nox_waypoint_t)(intPtr(a2)), 0x80) != 0 {
		dword_5d4594_2490504++
		gen := uint32(dword_5d4594_2490504)
		asWaypoint(v4).Field15 = 0
		asWaypoint(v4).Field16 = 0
		asWaypoint(v4).Field14 = gen
		for v4 != nil {
			var v14 unsafe.Pointer
			for v4 != nil {
				if v4 == intPtr(a2) {
					v8 := 0
					*memmap.PtrUint32(0x5D4594, 2490500) = 0
					v9Off := uintptr(2489476)
					exceeded := false
					for {
						*memmap.PtrUint32(0x5D4594, v9Off) = uint32(uintptr(v4))
						v4 = unsafe.Pointer(uintptr(asWaypoint(v4).Field15))
						v9Off += 4
						v8++
						if v9Off == 2490500 {
							exceeded = true
							break
						}
						if v4 == nil {
							break
						}
					}
					if exceeded {
						cs, free_cs := cStr("BuildWaypointPath: Node list exceeded internal buffer.\n")
						c291_ai_debug_printf(cs)
						free_cs()
					}
					v10 := 0
					if v8 > 0 {
						out := unsafe.Slice((*uint32)(unsafe.Pointer(a3)), v8)
						v12Off := uintptr(2489472 + 4*v8)
						for {
							out[v10] = memmap.Uint32(0x5D4594, v12Off)
							if v10 == int(a4) {
								break
							}
							v10++
							v12Off -= 4
							if v10 >= v8 {
								break
							}
						}
					}
					if v10 != v8 {
						cs, free_cs := cStr("BuildWaypointPath: Node list too long.\n")
						c291_ai_debug_printf(cs)
						free_cs()
						*memmap.PtrUint32(0x5D4594, 2490500) = 1
					}
					return int32(v10)
				}
				cnt := int(asWaypoint(v4).PointsCnt)
				if cnt != 0 {
					for v5 := 0; v5 < cnt; v5++ {
						v7 := unsafe.Pointer(asWaypoint(v4).Points[v5].Waypoint)
						if asWaypoint(v7).Field14 != uint32(dword_5d4594_2490504) {
							if sub_547EE0((*nox_waypoint_t)(v7), 0x80) != 0 {
								asWaypoint(v7).Field15 = uint32(uintptr(v4))
								asWaypoint(v7).Field16 = uint32(uintptr(v14))
								v14 = v7
								asWaypoint(v7).Field14 = uint32(dword_5d4594_2490504)
							}
						}
					}
				}
				v4 = unsafe.Pointer(uintptr(asWaypoint(v4).Field16))
			}
			v4 = v14
		}
	}
	*memmap.PtrUint32(0x5D4594, 2490500) = 2
	return 0
}

func sub_549FA0(a1 int32) int32 {
	p1 := intPtr(a1)
	nox_xxx_aud_501960(487, (*nox_object_t)(p1), 0, 0)
	v1 := (*float2)(unsafe.Pointer(&AsObjectP(p1).PosVec))
	nox_xxx_netSendPointFx_522FF0(int8(int8(-118)), v1)
	var v11 int
	if nox_common_gameFlags_check_40A5C0(2048) {
		v11 = int(nox_common_randomInt_415FA0(20, 30))
	} else {
		v11 = 6
	}
	if v11 > 0 {
		v3 := int(dword_5d4594_2491580)
		var a3 float2
		for v2 := 0; v2 < v11; v2++ {
			namePtr := (*int8)(u32Ptr(memmap.Uint32(0x587000, uintptr(288240+4*v3))))
			v4 := unsafe.Pointer(nox_xxx_newObjectByTypeID_4E3810(namePtr))
			if v4 == nil {
				break
			}
			sub_4ED970(30.0, v1, &a3)
			nox_xxx_createAt_4DAA50((*nox_object_t)(v4), nil, a3.field_0, a3.field_4)
			v8 := float32(nox_common_randomFloat_416030(10.0, 70.0))
			nox_xxx_unitRaise_4E46F0((*nox_object_t)(v4), v8)
			AsObjectP(v4).Field27 = float32(nox_common_randomFloat_416030(-2.0, 0.0))
			v5 := float64(memmap.Uint8(0x587000, uintptr(287332+dword_5d4594_2491580)))
			AsObjectP(v4).ObjFlags = object.Flags(uint32(AsObjectP(v4).ObjFlags) | 0x800000)
			AsObjectP(v4).Field29 = math.Float32bits(float32(v5))
			v9 := float32(nox_common_randomFloat_416030(5.0, 20.0))
			nox_xxx_objectApplyForce_52DF80((*float32)(unsafe.Pointer(v1)), (*nox_object_t)(v4), v9)
			var v6 int
			if nox_common_gameFlags_check_40A5C0(2048) {
				v6 = nox_common_randomInt_415FA0(10, 20)
			} else {
				v6 = nox_common_randomInt_415FA0(5, 10)
			}
			nox_xxx_unitSetDecayTime_511660((*nox_object_t)(v4), int32(gameFPS()*uint32(v6)))
			mod := memmap.Uint32(0x587000, 287344)
			v3 = int((uint32(dword_5d4594_2491580) + 1) % mod)
			dword_5d4594_2491580 = uint32(v3)
		}
	}
	return 1
}

func nox_xxx_monsterDeadTroll_54A270(a1 int32) int32 {
	p1 := intPtr(a1)
	v1 := memmap.Uint32(0x5D4594, 2491584)
	if v1 == 0 {
		cs, free_cs := cStr("SmallToxicCloud")
		v1 = objectTypeIndByIDC(cs)
		free_cs()
		*memmap.PtrUint32(0x5D4594, 2491584) = v1
	}
	v2 := unsafe.Pointer(nox_xxx_newObjectWithTypeInd_4E3450(int(v1)))
	if v2 != nil {
		v3 := AsObjectP(v2).UpdateData
		nox_xxx_createAt_4DAA50((*nox_object_t)(v2), (*nox_object_t)(p1), float32(AsObjectP(p1).PosVec.X), float32(AsObjectP(p1).PosVec.Y))
		nox_xxx_aud_501960(644, (*nox_object_t)(p1), 0, 0)
		cs, free_cs := cStr("SmallToxicCloudLifetime")
		v5 := float32(float64(nox_xxx_gamedataGetFloat_419D40(cs)) * float64(int32(gameFPS())))
		free_cs()
		*(*uint32)(v3) = uint32(nox_float2int(v5))
	}
	return 1
}

func sub_54A4C0(a1 int32) {
	p1 := intPtr(a1)
	nox_xxx_aud_501960(356, (*nox_object_t)(p1), 0, 0)
	v1 := (*float2)(unsafe.Pointer(&AsObjectP(p1).PosVec))
	nox_xxx_netSendPointFx_522FF0(int8(int8(-118)), v1)
	cs, free_cs := cStr("Skull")
	v2 := unsafe.Pointer(nox_xxx_newObjectByTypeID_4E3810(cs))
	free_cs()
	if v2 != nil {
		var a3 float2
		sub_4ED970(20.0, v1, &a3)
		nox_xxx_createAt_4DAA50((*nox_object_t)(v2), nil, a3.field_0, a3.field_4)
		nox_xxx_unitRaise_4E46F0((*nox_object_t)(v2), 40.0)
		v3 := nox_common_randomFloat_416030(-2.0, 0.0)
		AsObjectP(v2).Field27 = float32(v3)
		AsObjectP(v2).Field29 = math.Float32bits(4.0)
		AsObjectP(v2).ObjFlags = object.Flags(uint32(AsObjectP(v2).ObjFlags) | 0x800000)
		v15 := float32(nox_common_randomFloat_416030(5.0, 25.0))
		nox_xxx_objectApplyForce_52DF80((*float32)(unsafe.Pointer(v1)), (*nox_object_t)(v2), v15)
		var v6 int
		if nox_common_gameFlags_check_40A5C0(2048) {
			v5 := nox_common_randomInt_415FA0(10, 20)
			nox_xxx_unitSetDecayTime_511660((*nox_object_t)(v2), int32(gameFPS()*uint32(v5)))
			v6 = int(nox_common_randomInt_415FA0(10, 20))
		} else {
			v7 := nox_common_randomInt_415FA0(2, 5)
			nox_xxx_unitSetDecayTime_511660((*nox_object_t)(v2), int32(gameFPS()*uint32(v7)))
			v6 = int(nox_common_randomInt_415FA0(5, 10))
		}
		if v6 > 0 {
			v8 := int(dword_5d4594_2491588)
			for v18 := 0; v18 < v6; v18++ {
				namePtr := (*int8)(u32Ptr(memmap.Uint32(0x587000, uintptr(288868+4*v8))))
				v9 := unsafe.Pointer(nox_xxx_newObjectByTypeID_4E3810(namePtr))
				if v9 == nil {
					break
				}
				sub_4ED970(20.0, v1, &a3)
				nox_xxx_createAt_4DAA50((*nox_object_t)(v9), nil, a3.field_0, a3.field_4)
				v16 := float32(nox_common_randomFloat_416030(10.0, 35.0))
				nox_xxx_unitRaise_4E46F0((*nox_object_t)(v9), v16)
				v10 := nox_common_randomFloat_416030(-2.0, 0.0)
				AsObjectP(v9).Field27 = float32(v10)
				AsObjectP(v9).Field29 = math.Float32bits(4.0)
				AsObjectP(v9).ObjFlags = object.Flags(uint32(AsObjectP(v9).ObjFlags) | 0x800000)
				v17 := float32(nox_common_randomFloat_416030(5.0, 25.0))
				nox_xxx_objectApplyForce_52DF80((*float32)(unsafe.Pointer(v1)), (*nox_object_t)(v9), v17)
				var v12 int
				if nox_common_gameFlags_check_40A5C0(2048) {
					v12 = nox_common_randomInt_415FA0(10, 20)
				} else {
					v12 = nox_common_randomInt_415FA0(2, 5)
				}
				nox_xxx_unitSetDecayTime_511660((*nox_object_t)(v9), int32(gameFPS()*uint32(v12)))
				mod := memmap.Uint32(0x587000, 287348)
				v8 = int((uint32(dword_5d4594_2491588) + 1) % mod)
				dword_5d4594_2491588 = uint32(v8)
			}
		}
	}
}

func sub_54A990(a1 *float2, a2 float32, a3 *server.Object, a4 *float2) float64 {
	// Match Game.exe 0x54A990 under x87 control word 0x0e7f (_PC_53 | _RC_CHOP).
	c707 := float64(math.Float32frombits(0x3f350481)) // 0x583a18
	result := -1.0
	var v15 int8
	v21 := fpu.F32(fpu.Add(float64(a3.Shape.Box.LeftTop), float64(a3.NewPos.X)))
	v22 := fpu.F32(fpu.Add(float64(a3.Shape.Box.LeftBottom), float64(a3.NewPos.Y)))
	v25 := fpu.F32(fpu.Add(float64(a3.Shape.Box.LeftBottom2), float64(a3.NewPos.X)))
	v26 := fpu.F32(fpu.Add(float64(a3.Shape.Box.LeftTop2), float64(a3.NewPos.Y)))
	v23 := fpu.F32(fpu.Add(float64(a3.Shape.Box.RightTop), float64(a3.NewPos.X)))
	v24 := fpu.F32(fpu.Add(float64(a3.Shape.Box.RightBottom), float64(a3.NewPos.Y)))
	v27 := fpu.F32(fpu.Add(float64(a3.Shape.Box.RightBottom2), float64(a3.NewPos.X)))
	v28 := fpu.F32(fpu.Add(float64(a3.Shape.Box.RightTop2), float64(a3.NewPos.Y)))
	v31 := fpu.F32(fpu.Mul(fpu.Sub(fpu.Add(fpu.Sub(float64(v22), float64(v21)), float64(a1.field_0)), float64(a1.field_4)), c707))
	v29 := fpu.F32(fpu.Mul(fpu.Sub(fpu.Add(fpu.Sub(float64(v26), float64(v25)), float64(a1.field_0)), float64(a1.field_4)), c707))
	v17 := fpu.F32(fpu.Mul(fpu.Sub(fpu.Sub(fpu.Add(float64(v24), float64(v23)), float64(a1.field_0)), float64(a1.field_4)), c707))
	v18 := fpu.F32(fpu.Mul(fpu.Sub(fpu.Sub(fpu.Add(float64(v22), float64(v21)), float64(a1.field_0)), float64(a1.field_4)), c707))
	if v31 <= 0.0 {
		if v29 < 0.0 {
			v15 = 2
		}
	} else {
		v15 = 1
	}
	if v17 >= 0.0 {
		if v18 > 0.0 {
			v15 |= 4
		}
	} else {
		v15 |= 8
	}
	corner := func(cx, cy float32) float64 {
		v30 := fpu.F32(fpu.Sub(float64(a1.field_0), float64(cx)))
		v9 := fpu.Sub(float64(a1.field_4), float64(cy))
		v16 := fpu.F32(v9)
		v10 := fpu.Sqrt(fpu.Add(fpu.Mul(v9, float64(v16)), fpu.Mul(float64(v30), float64(v30))))
		v32 := fpu.F32(v10)
		if v10 == 0.0 {
			v32 = math.Float32frombits(0x3dcccccd) // 0.1f
		}
		res := fpu.Sub(float64(a2), float64(v32))
		if res >= 0.0 {
			a4.field_0 = fpu.F32(fpu.Div(float64(v30), float64(v32)))
			a4.field_4 = fpu.F32(fpu.Div(float64(v16), float64(v32)))
		}
		return res
	}
	switch v15 {
	case 0:
		v19 := fpu.F32(fpu.Sub(float64(a1.field_0), float64(a3.NewPos.X)))
		v20 := fpu.F32(fpu.Sub(float64(a1.field_4), float64(a3.NewPos.Y)))
		if v19 == 0.0 && v20 == 0.0 {
			v8 := int(nox_common_randomInt_415FA0(0, 3))
			v19 = memmap.Float32(0x587000, uintptr(289928+8*v8))
			v20 = memmap.Float32(0x587000, uintptr(289932+8*v8))
		}
		result = fpu.Sqrt(fpu.Add(fpu.Mul(float64(v20), float64(v20)), fpu.Mul(float64(v19), float64(v19))))
		if result == 0.0 {
			result = float64(math.Float32frombits(0x3dcccccd))
		}
		a4.field_0 = fpu.F32(fpu.Div(float64(v19), result))
		a4.field_4 = fpu.F32(fpu.Div(float64(v20), result))
		return result
	case 1:
		result = fpu.Sub(float64(a2), float64(v31))
		a4.field_0 = math.Float32frombits(0x3f350481)
		a4.field_4 = -math.Float32frombits(0x3f350481)
		return result
	case 2:
		result = fpu.Sub(float64(a2), float64(-v29))
		a4.field_0 = -math.Float32frombits(0x3f350481)
		a4.field_4 = math.Float32frombits(0x3f350481)
		return result
	case 4:
		result = fpu.Sub(float64(a2), float64(v18))
		a4.field_0 = -math.Float32frombits(0x3f350481)
		a4.field_4 = -math.Float32frombits(0x3f350481)
		return result
	case 5:
		return corner(v21, v22)
	case 6:
		return corner(v25, v26)
	case 8:
		result = fpu.Sub(float64(a2), float64(-v17))
		a4.field_0 = math.Float32frombits(0x3f350481)
		a4.field_4 = math.Float32frombits(0x3f350481)
		return result
	case 9:
		return corner(v23, v24)
	case 0xA:
		return corner(v27, v28)
	default:
		return result
	}
}

func nox_xxx_playerCursorScanFn_54AFB0(a1 int32, a2 *float32) {
	if memmap.Uint32(0x5D4594, 2491604) == 0 {
		cs, free_cs := cStr("Polyp")
		*memmap.PtrUint32(0x5D4594, 2491604) = objectTypeIndByIDC(cs)
		free_cs()
	}
	v2 := intPtr(a1)
	p2 := unsafe.Pointer(a2)
	curPlr := int32(dword_5d4594_2491592)
	if uint32(a1) != uint32(dword_5d4594_2491592) && (uint32(AsObjectP(v2).ObjFlags)&0x8020) == 0 &&
		(nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(v2), 0) == 0 || nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(intPtr(curPlr)), 21) != 0) &&
		((uint32(AsObjectP(v2).ObjClass)&0x80000206) != 0 || uint32(AsObjectP(v2).TypeInd) == memmap.Uint32(0x5D4594, 2491604)) {
		if nox_xxx_mapCheck_537110((*nox_object_t)(v2), (*nox_object_t)(intPtr(curPlr))) != 0 {
			okPlr := true
			if uint8(AsObjectP(v2).ObjClass)&4 != 0 {
				if AsObjectP(v2).NetCode == uint32(nox_player_netCode_85319C) && nox_common_getEngineFlag(NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING) {
					okPlr = false
				} else {
					v3 := unsafe.Pointer(nox_common_playerInfoGetByID_417040(int(AsObjectP(v2).NetCode)))
					if v3 == nil || uint8(AsPlayerP(v3).Field3680)&1 != 0 {
						okPlr = false
					}
				}
			}
			if okPlr {
				if (uint32(AsObjectP(v2).ObjClass)&0x200) != 512 || (byte(uint32(AsObjectP(v2).ObjFlags)>>8)&0x40) != 0 {
					v5 := float64(AsObjectP(v2).PosVec.Y) - float64(AsObjectP(v2).ZVal)
					v14 := float32(v5)
					v17 := float32(v5)
					pt := (*float2)(p2)
					a2x := float32(pt.field_0)
					a2y := float32(pt.field_4)
					updateBest := func() {
						v12 := float64(AsObjectP(v2).ZVal + AsObjectP(v2).PosVec.Y)
						if v12 > float64(memmap.Float32(0x5D4594, 2491600)) {
							*memmap.PtrFloat32(0x5D4594, 2491600) = float32(v12)
							*memmap.PtrUint32(0x5D4594, 2491596) = uint32(uintptr(v2))
						}
					}
					if uint32(AsObjectP(v2).Shape.Kind) == 2 {
						r := AsObjectP(v2).Shape.Circle.R
						v13 := float32(r * r)
						v7 := nox_float2int(v13)
						var a3, a1a float2
						a3.field_0 = float32(AsObjectP(v2).PosVec.X - r)
						a1a.field_0 = float32(r + AsObjectP(v2).PosVec.X)
						if float64(a2y) > float64(v17) {
							v8 := float64(a2x - AsObjectP(v2).PosVec.X)
							v9 := float64(a2y - v17)
							if float64(v7) <= v9*v9+v8*v8 {
								return
							}
							updateBest()
							return
						}
						v10 := float64(a2x)
						if float64(a2y) < float64(v14) {
							v11 := float64(a2y - v14)
							if float64(v7) <= v11*v11+(v10-float64(AsObjectP(v2).PosVec.X))*(v10-float64(AsObjectP(v2).PosVec.X)) {
								return
							}
							updateBest()
							return
						}
						if v10 > float64(a3.field_0) && float64(a2x) < float64(a1a.field_0) {
							updateBest()
							return
						}
					} else if uint32(AsObjectP(v2).Shape.Kind) == 3 {
						var a1a, a3 float2
						a1a.field_0 = float32(AsObjectP(v2).PosVec.X)
						a1a.field_4 = float32(v5)
						a3.field_0 = float32(a2x)
						a3.field_4 = float32(a2y)
						shapePtr := (*float32)(unsafe.Pointer(&AsObjectP(v2).Shape))
						if nox_xxx_map_57B850(&a1a, shapePtr, &a3) != 0 {
							updateBest()
							return
						}
						a1a.field_4 = float32(v5)
						if nox_xxx_map_57B850(&a1a, shapePtr, &a3) != 0 ||
							(AsObjectP(v2).Shape.Box.LeftBottom2+AsObjectP(v2).PosVec.X < a2x && float64(a2x) < float64(AsObjectP(v2).PosVec.X) &&
								v14+AsObjectP(v2).Shape.Box.LeftTop2 < a2y && v17+AsObjectP(v2).Shape.Box.LeftTop2 > a2y) {
							updateBest()
							return
						}
						if float64(a2x) >= float64(AsObjectP(v2).PosVec.X) && AsObjectP(v2).Shape.Box.RightTop+AsObjectP(v2).PosVec.X > a2x &&
							v14+AsObjectP(v2).Shape.Box.RightBottom < a2y && v17+AsObjectP(v2).Shape.Box.RightBottom > a2y {
							updateBest()
							return
						}
					}
				}
			}
		}
	}
}

func nox_xxx_diePolyp_54CB10(a1 int32) {
	p1 := intPtr(a1)
	v1 := memmap.Uint32(0x5D4594, 2491672)
	if v1 == 0 {
		cs, free_cs := cStr("ToxicCloud")
		v1 = objectTypeIndByIDC(cs)
		free_cs()
		*memmap.PtrUint32(0x5D4594, 2491672) = v1
	}
	v2 := unsafe.Pointer(nox_xxx_newObjectWithTypeInd_4E3450(int(v1)))
	if v2 != nil {
		v3 := AsObjectP(v2).UpdateData
		nox_xxx_createAt_4DAA50((*nox_object_t)(v2), nil, float32(AsObjectP(p1).PosVec.X), float32(AsObjectP(p1).PosVec.Y))
		cs, free_cs := cStr("ToxicCloudLifetime")
		v4 := float32(float64(nox_xxx_gamedataGetFloat_419D40(cs)) * float64(int32(gameFPS())))
		free_cs()
		*(*uint32)(v3) = uint32(nox_float2int(v4))
	}
	nox_xxx_aud_501960(284, (*nox_object_t)(p1), 0, 0)
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
}

func nox_xxx_diePlayer_54D2B0(a1 int32) int32 {
	v1 := a1
	p1 := intPtr(v1)
	var v2 int32
	v3 := AsObjectP(p1).UpdateData
	if memmap.Uint32(0x5D4594, 2491688) == 0 {
		cs, free_cs := cStr("AnkhTradable")
		*memmap.PtrUint32(0x5D4594, 2491688) = objectTypeIndByIDC(cs)
		free_cs()
	}
	if nox_common_gameFlags_check_40A5C0(2048) {
		sub_4DB170(0, nil, 0)
	}
	v24 := int32(uint32(uintptr(unsafe.Pointer(AsObjectP(p1).Obj130))))
	if v24 != 0 {
		v24 = int32(uintptr(unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(intPtr(v24))))))
	}
	v4 := unsafe.Pointer(asPlayerUpdate(v3).Player)
	var v22 unsafe.Pointer
	var v6 int32
	if AsPlayerP(v4).Field3600 != 0 && gameFrame()-uint32((*nox_playerInfo)(v4).field_3608) < uint32(10*gameFPS()) {
		v5 := unsafe.Pointer(nox_common_playerInfoFromNum_417090(int(AsPlayerP(v4).Field3604)))
		v6 = int32(uintptr(v5))
		v22 = v5
		if v5 != nil {
			if (*nox_playerInfo)(v5).active != 0 && AsPlayerP(v5).PlayerUnit != nil {
				v2 = int32(uintptr(unsafe.Pointer(nox_server_getObjectFromNetCode_4ECCB0(int32(AsPlayerP(v5).NetCodeVal)))))
			} else {
				v22 = nil
				v2 = 0
				v6 = 0
			}
			if v24 == v2 {
				v2 = 0
			}
			if v1 == v2 {
				v2 = 0
			}
		}
	}
	report, freeReport := alloc.New(deathReport{})
	defer freeReport()
	if nox_common_gameFlags_check_40A5C0(0x2000) {
		var v7 byte
		if v24 != 0 && uint8(AsObjectP(intPtr(v24)).ObjClass)&4 != 0 {
			report.Killer = uint16(AsObjectP(intPtr(v24)).NetCode)
		}
		v8 := unsafe.Pointer(AsObjectP(p1).Obj130)
		skipV7Check := false
		if v8 != nil {
			v9 := uint32(AsObjectP(v8).ObjClass)
			if v9&2 != 0 {
				report.Kind = 1
				report.Cause = AsObjectP(v8).TypeInd
				skipV7Check = true
			} else if v9&4 != 0 {
				v7 = uint8(asPlayerUpdate(v3).Field76)
				report.Kind = v7
				report.Cause = uint16(asPlayerUpdate(v3).Field75)
			} else {
				v12 := AsObjectP(v8).ObjOwner
				if v12 != nil {
					v13 := uint32(v12.ObjClass)
					if v13&4 != 0 {
						v7 = uint8(asPlayerUpdate(v3).Field76)
						report.Kind = v7
						report.Cause = uint16(asPlayerUpdate(v3).Field75)
					} else if v13&2 != 0 {
						report.Kind = 1
						report.Cause = v12.TypeInd
						skipV7Check = true
					}
				}
			}
		}
		if !skipV7Check && v7 == 0 {
			report.Kind = uint8(asPlayerUpdate(v3).Field76)
			report.Cause = uint16(asPlayerUpdate(v3).Field75)
		}
		if v2 != 0 && uint8(AsObjectP(intPtr(v2)).ObjClass)&4 != 0 {
			report.Assist = uint16(AsObjectP(intPtr(v2)).NetCode)
		}
		report.Victim = uint16(AsObjectP(p1).NetCode)
		nox_xxx_netInformTextMsg2_4DA180(14, (*uint8)(unsafe.Pointer(report)))
		if report.Kind == 2 && report.Cause == 2 {
			sub_4FC0B0((*nox_object_t)(intPtr(v24)), 1)
		}
		v6 = int32(uintptr(v22))
		asPlayerUpdate(v3).Field76 = 0
	}
	if AsObjectP(p1).Field131 == 16 {
		nox_xxx_aud_501960(299, (*nox_object_t)(p1), 0, 0)
	} else if asPlayerUpdate(v3).Player.Info().IsFemale() {
		nox_xxx_aud_501960(331, (*nox_object_t)(p1), 0, 0)
	} else {
		nox_xxx_aud_501960(321, (*nox_object_t)(p1), 0, 0)
	}
	AsObjectP(p1).ObjFlags = object.Flags(uint32(AsObjectP(p1).ObjFlags) | 0x8000)
	nox_xxx_playerSetState_4FA020((*nox_object_t)(p1), 3)
	asPlayerUpdate(v3).Field47_0 = 0
	asPlayerUpdate(v3).SpellCastStart = 0
	clear(asPlayerUpdate(v3).TrapSpells[:])
	asPlayerUpdate(v3).TrapSpellsCnt &^= 0xff
	if nox_xxx_gamePlayIsAnyPlayers_40A8A0() != 0 {
		if nox_common_gameFlags_check_40A5C0(256) {
			nox_xxx_playerUpdateScore_54D980(v1, v24, v2, v6)
		} else if nox_common_gameFlags_check_40A5C0(16) {
			nox_xxx_playerHandleKotrDeath_54DC40(v1, v24)
		} else if nox_common_gameFlags_check_40A5C0(1024) {
			nox_xxx_playerHandleElimDeath_54D7A0(v1, v24)
		}
	}
	if nox_common_gameFlags_check_40A5C0(1024) && nox_xxx_servGamedataGet_40A020(1024) != 0 &&
		int32(asPlayerUpdate(v3).Player.Field2140) >= int32(uint16(nox_xxx_servGamedataGet_40A020(1024))) {
		nox_xxx_playerRemoveSpawnedStuff_4E5AD0((*nox_object_t)(p1))
	}
	AsObjectP(p1).ObjFlags = object.Flags(uint32(AsObjectP(p1).ObjFlags) | 0x10)
	nox_xxx_action_4DA9F0((*nox_object_t)(p1))
	if !nox_common_gameFlags_check_40A5C0(4096) {
		nox_xxx_dropAllItems_4EDA40((*uint32)(p1))
	}
	nox_xxx_netNotifyPlayerDied_54DF00((*server.Object)(intPtr(v1)))
	v17 := unsafe.Pointer(asPlayerUpdate(v3).Player)
	asPlayerUpdate(v3).ManaCur = 0
	nox_xxx_protectMana_56F9E0(int32(AsPlayerP(v17).ProtUnitManaCur), 0)
	nox_xxx_setUnitBuffFlags_4E48F0(v1, 0)
	nox_xxx_playerCancelAbils_4FC180((*nox_object_t)(p1))
	asPlayerUpdate(v3).Player.Field3600 = 0
	nox_xxx_playerCancelSpells_4FEAE0((*nox_object_t)(p1))
	nox_xxx_unitClearBuffs_4FF580((*nox_object_t)(p1))
	if asPlayerUpdate(v3).Trade70 != nil {
		nox_xxx_shopCancelSession_510DC0(asPlayerUpdate(v3).Trade70)
	}
	asPlayerUpdate(v3).Trade70 = nil
	var result int32
	if nox_common_gameFlags_check_40A5C0(4096) {
		result = 1
		v19 := asPlayerUpdate(v3).Field80
		if v19 != 0 {
			asPlayerUpdate(v3).Field80 = v19 - 1
			result = sub_4D6130(v1)
		} else {
			v20 := unsafe.Pointer(asPlayerUpdate(v3).Player)
			asPlayerUpdate(v3).Field137 = gameFrame()
			report.Op = 0xF0
			report.Action = 2
			report.Cause = uint16(AsPlayerP(v20).Field4688)
			report.Killer = uint16(AsPlayerP(v20).Field4668)
			report.Victim = uint16(AsPlayerP(v20).Field4664)
			report.Assist = uint16(AsPlayerP(v20).Field4672)
			report.Kind = 0
			report.Reserved = [3]byte{}
			nox_xxx_netSendPacket0_4E5420(int32(AsPlayerP(v20).PlayerInd), unsafe.Pointer(report), 14, 0, 1)
			sub_4D6000((*nox_object_t)(p1))
			sub_54CBD0(v1)
			cs, free_cs := cStr("QuestGameStartingExtraLives")
			v21 := float32(nox_xxx_gamedataGetFloat_419D40(cs))
			free_cs()
			asPlayerUpdate(v3).Field80 = uint32(nox_float2int(v21))
			resPtr := unsafe.Pointer(asPlayerUpdate(v3).Player)
			result = int32(uintptr(resPtr))
			asPlayerUpdate(v3).LastReported80[AsPlayerP(resPtr).PlayerInd] = uint8(asPlayerUpdate(v3).Field80)
		}
	}
	return result
}

func nox_xxx_playerUpdateScore_54D980(a1, a2, a3, a4 int32) {
	v4 := a1
	p4 := intPtr(v4)
	var v5, v14, v15, v16 unsafe.Pointer
	v17 := AsObjectP(p4).UpdateData
	var v6 unsafe.Pointer
	if nox_xxx_servObjectHasTeam_419130(&AsObjectP(p4).TeamVal) != 0 {
		v14 = unsafe.Pointer(nox_xxx_getTeamByID_418AB0(int(uint8(AsObjectP(p4).TeamVal.ID))))
	}
	if a2 != 0 {
		p2 := intPtr(a2)
		v6 = AsObjectP(p2).UpdateData
		if nox_xxx_servObjectHasTeam_419130(&AsObjectP(p2).TeamVal) != 0 {
			v5 = unsafe.Pointer(nox_xxx_getTeamByID_418AB0(int(uint8(AsObjectP(p2).TeamVal.ID))))
		}
	}
	if a4 != 0 && a3 != 0 {
		p3 := intPtr(a3)
		v16 = AsObjectP(p3).UpdateData
		if nox_xxx_servObjectHasTeam_419130(&AsObjectP(p3).TeamVal) != 0 {
			v15 = unsafe.Pointer(nox_xxx_getTeamByID_418AB0(int(uint8(AsObjectP(p3).TeamVal.ID))))
		}
	}
	var v9 unsafe.Pointer
	doSuicide := false
	if a2 == v4 {
		doSuicide = true
	} else if a2 != 0 {
		p2 := intPtr(a2)
		if uint8(AsObjectP(p2).ObjClass)&4 == 0 {
			nox_xxx_playerIncrementElimDeath_4D8D40((*server.Object)(intPtr(v4)))
			nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p4))
			v9 = v14
		} else if v5 != nil && v5 == v14 {
			nox_xxx_playerSubLessons_4D8EC0(a2, 1)
			nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p2))
			nox_xxx_netChangeTeamID_419090((*server.Team)(v5), int32((*server.Team)(v5).Lessons-1))
			if dword_5d4594_2650652 != 0 && v6 != nil {
				sub_425CA0((*server.Player)(unsafe.Pointer(asPlayerUpdate(v6).Player)), (*server.Player)(unsafe.Pointer(asPlayerUpdate(v6).Player)))
			}
			nox_xxx_playerIncrementElimDeath_4D8D40((*server.Object)(intPtr(v4)))
			nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p4))
			v9 = v14
		} else if v5 == nil && v14 == nil {
			nox_xxx_changeScore_4D8E90(a2, 1)
			nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p2))
			if dword_5d4594_2650652 != 0 && v6 != nil && v17 != nil {
				sub_425CA0((*server.Player)(unsafe.Pointer(asPlayerUpdate(v6).Player)), (*server.Player)(unsafe.Pointer(asPlayerUpdate(v17).Player)))
			}
			nox_xxx_playerIncrementElimDeath_4D8D40((*server.Object)(intPtr(v4)))
			nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p4))
			v9 = v14
		} else {
			nox_xxx_changeScore_4D8E90(a2, 1)
			nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p2))
			nox_xxx_netChangeTeamID_419090((*server.Team)(v5), int32((*server.Team)(v5).Lessons+1))
			if dword_5d4594_2650652 != 0 && v6 != nil && v17 != nil {
				sub_425CA0((*server.Player)(unsafe.Pointer(asPlayerUpdate(v6).Player)), (*server.Player)(unsafe.Pointer(asPlayerUpdate(v17).Player)))
			}
			nox_xxx_playerIncrementElimDeath_4D8D40((*server.Object)(intPtr(v4)))
			nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p4))
			v9 = v14
		}
	} else if a3 != 0 {
		nox_xxx_playerIncrementElimDeath_4D8D40((*server.Object)(intPtr(v4)))
		nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p4))
		v9 = v14
	} else {
		doSuicide = true
	}
	if doSuicide {
		nox_xxx_playerSubLessons_4D8EC0(v4, 1)
		nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p4))
		v9 = v14
		if v14 != nil {
			nox_xxx_netChangeTeamID_419090((*server.Team)(v14), int32((*server.Team)(v14).Lessons-1))
		}
		if dword_5d4594_2650652 != 0 && v6 != nil {
			sub_425CA0((*server.Player)(unsafe.Pointer(asPlayerUpdate(v6).Player)), (*server.Player)(unsafe.Pointer(asPlayerUpdate(v6).Player)))
		}
	}
	if a3 == 0 {
		return
	}
	var v10 unsafe.Pointer
	if v5 != nil {
		if v5 == v15 {
			return
		}
		v10 = v15
	} else {
		v10 = v15
		if v15 == nil {
			nox_xxx_changeScore_4D8E90(a3, 1)
			nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(intPtr(a3)))
			if dword_5d4594_2650652 != 0 && v16 != nil && v17 != nil {
				sub_425CA0((*server.Player)(unsafe.Pointer(asPlayerUpdate(v16).Player)), (*server.Player)(unsafe.Pointer(asPlayerUpdate(v17).Player)))
			}
			return
		}
	}
	if v9 != nil && v9 == v10 {
		return
	}
	if v10 != nil {
		nox_xxx_changeScore_4D8E90(a3, 1)
		nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(intPtr(a3)))
		nox_xxx_netChangeTeamID_419090((*server.Team)(v10), int32((*server.Team)(v10).Lessons+1))
		if dword_5d4594_2650652 != 0 && v16 != nil && v17 != nil {
			sub_425CA0((*server.Player)(unsafe.Pointer(asPlayerUpdate(v16).Player)), (*server.Player)(unsafe.Pointer(asPlayerUpdate(v17).Player)))
		}
		return
	}
	nox_xxx_changeScore_4D8E90(a3, 1)
	nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(intPtr(a3)))
	if dword_5d4594_2650652 != 0 && v16 != nil && v17 != nil {
		sub_425CA0((*server.Player)(unsafe.Pointer(asPlayerUpdate(v16).Player)), (*server.Player)(unsafe.Pointer(asPlayerUpdate(v17).Player)))
	}
}

func nox_xxx_playerHandleKotrDeath_54DC40(a1, a2 int32) {
	p1 := intPtr(a1)
	var v2, v3 unsafe.Pointer
	v16 := AsObjectP(p1).UpdateData
	if nox_xxx_servObjectHasTeam_419130(&AsObjectP(p1).TeamVal) != 0 {
		v3 = unsafe.Pointer(nox_xxx_getTeamByID_418AB0(int(uint8(AsObjectP(p1).TeamVal.ID))))
	}
	if a2 == 0 {
		return
	}
	p2 := intPtr(a2)
	v5 := AsObjectP(p2).UpdateData
	if nox_xxx_servObjectHasTeam_419130(&AsObjectP(p2).TeamVal) != 0 {
		v2 = unsafe.Pointer(nox_xxx_getTeamByID_418AB0(int(uint8(AsObjectP(p2).TeamVal.ID))))
	}
	if uint8(AsObjectP(p2).ObjClass)&4 == 0 {
		return
	}
	var v9, v14 int32
	if a2 == a1 || (v3 == v2 && v3 != nil) {
		if nox_xxx_unitIsCrown_4E7BE0((*server.Object)(intPtr(a2))) == 0 {
			nox_xxx_playerIncrementElimDeath_4D8D40((*server.Object)(intPtr(a1)))
			nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p1))
			return
		}
		nox_xxx_playerSubLessons_4D8EC0(a2, 1)
		nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p2))
		if v2 != nil {
			nox_xxx_netChangeTeamID_419090((*server.Team)(v2), int32((*server.Team)(v2).Lessons-1))
		}
		if dword_5d4594_2650652 == 0 || v5 == nil {
			nox_xxx_playerIncrementElimDeath_4D8D40((*server.Object)(intPtr(a1)))
			nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p1))
			return
		}
		v9 = int32(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v5).Player))))
		v14 = int32(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v5).Player))))
	} else {
		if v2 == nil || v2 == v3 {
			if nox_xxx_unitIsCrown_4E7BE0((*server.Object)(intPtr(a2))) != 0 || nox_xxx_unitIsCrown_4E7BE0((*server.Object)(intPtr(a1))) != 0 {
				var key string
				if nox_xxx_unitIsCrown_4E7BE0((*server.Object)(intPtr(a2))) != 0 {
					key = "KotRKingKillsPawnPoints"
				} else {
					key = "KotRPawnKillsKingPoints"
				}
				cs, free_cs := cStr(key)
				v15 := float32(nox_xxx_gamedataGetFloat_419D40(cs))
				free_cs()
				v11 := nox_float2int(v15)
				nox_xxx_changeScore_4D8E90(a2, v11)
				nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p2))
				if dword_5d4594_2650652 != 0 && v5 != nil && v16 != nil {
					sub_425CA0((*server.Player)(unsafe.Pointer(asPlayerUpdate(v5).Player)), (*server.Player)(unsafe.Pointer(asPlayerUpdate(v16).Player)))
				}
				if !nox_xxx_CheckGameplayFlags_417DA0(4) && nox_xxx_unitIsCrown_4E7BE0((*server.Object)(intPtr(a1))) != 0 {
					sub_4ED050(a1, a2)
				}
			}
			nox_xxx_playerIncrementElimDeath_4D8D40((*server.Object)(intPtr(a1)))
			nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p1))
			return
		}
		if nox_xxx_unitIsCrown_4E7BE0((*server.Object)(intPtr(a2))) != 0 {
			var key string
			if nox_xxx_unitIsCrown_4E7BE0((*server.Object)(intPtr(a1))) != 0 {
				key = "KotRKingKillsKingPoints"
			} else {
				key = "KotRKingKillsPawnPoints"
			}
			cs, free_cs := cStr(key)
			v12 := float32(nox_xxx_gamedataGetFloat_419D40(cs))
			free_cs()
			v7 := nox_float2int(v12)
			nox_xxx_changeScore_4D8E90(a2, v7)
			nox_xxx_netChangeTeamID_419090((*server.Team)(v2), v7+int32((*server.Team)(v2).Lessons))
			nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p2))
			if dword_5d4594_2650652 != 0 && v5 != nil && v16 != nil {
				sub_425CA0((*server.Player)(unsafe.Pointer(asPlayerUpdate(v5).Player)), (*server.Player)(unsafe.Pointer(asPlayerUpdate(v16).Player)))
			}
			nox_xxx_playerIncrementElimDeath_4D8D40((*server.Object)(intPtr(a1)))
			nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p1))
			return
		}
		if nox_xxx_unitIsCrown_4E7BE0((*server.Object)(intPtr(a1))) == 0 {
			nox_xxx_playerIncrementElimDeath_4D8D40((*server.Object)(intPtr(a1)))
			nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p1))
			return
		}
		cs, free_cs := cStr("KotRPawnKillsKingPoints")
		v13 := float32(nox_xxx_gamedataGetFloat_419D40(cs))
		free_cs()
		v8 := nox_float2int(v13)
		nox_xxx_changeScore_4D8E90(a2, v8)
		nox_xxx_netChangeTeamID_419090((*server.Team)(v2), v8+int32((*server.Team)(v2).Lessons))
		nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p2))
		if dword_5d4594_2650652 == 0 || v5 == nil || v16 == nil {
			nox_xxx_playerIncrementElimDeath_4D8D40((*server.Object)(intPtr(a1)))
			nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p1))
			return
		}
		v9 = int32(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v5).Player))))
		v14 = int32(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v16).Player))))
	}
	sub_425CA0((*server.Player)(intPtr(v9)), (*server.Player)(intPtr(v14)))
	nox_xxx_playerIncrementElimDeath_4D8D40((*server.Object)(intPtr(a1)))
	nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p1))
}

func nox_xxx_dieBarrel_54DFA0(a1 int32) {
	p1 := intPtr(a1)
	v1 := memmap.Uint32(0x5D4594, 2491696)
	if v1 == 0 {
		cs, free_cs := cStr("BarrelBreaking")
		v1 = objectTypeIndByIDC(cs)
		free_cs()
		*memmap.PtrUint32(0x5D4594, 2491696) = v1
	}
	v2 := unsafe.Pointer(nox_xxx_newObjectWithTypeInd_4E3450(int(v1)))
	if v2 != nil {
		nox_xxx_createAt_4DAA50((*nox_object_t)(v2), nil, float32(AsObjectP(p1).PosVec.X), float32(AsObjectP(p1).PosVec.Y))
	}
	nox_xxx_aud_501960(286, (*nox_object_t)(p1), 0, 0)
	nox_xxx_spawnSomeBarrel_4E7470((*nox_object_t)(intPtr(a1)), (*float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
}

func nox_xxx_dieMarker_54E460(a1 int32) {
	p1 := intPtr(a1)
	v1 := unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1)))
	if v1 != nil {
		v2 := AsObjectP(v1).UpdateData
		for v3 := 0; v3 < 4; v3++ {
			if uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v2).Field29[v3]))) == uint32(a1) {
				asPlayerUpdate(v2).Field29[v3] = nil
				break
			}
		}
	}
	nox_xxx_netSendPointFx_522FF0(int8(int8(-118)), (*float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
}

func nox_xxx_dieBoulder_54E4B0(a1 int32) {
	p1 := intPtr(a1)
	nox_xxx_aud_501960(757, (*nox_object_t)(p1), 0, 0)
	v2 := (*float2)(unsafe.Pointer(&AsObjectP(p1).PosVec))
	nox_xxx_netSendPointFx_522FF0(int8(int8(-118)), v2)
	v3 := int(nox_common_randomInt_415FA0(20, 30))
	if v3 <= 0 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
		return
	}
	v5 := int(dword_5d4594_2491704)
	var a3 float2
	for v4 := 0; ; {
		namePtr := (*int8)(u32Ptr(memmap.Uint32(0x587000, uintptr(291512+4*v5))))
		v6 := unsafe.Pointer(nox_xxx_newObjectByTypeID_4E3810(namePtr))
		if v6 == nil {
			return
		}
		sub_4ED970(30.0, v2, &a3)
		nox_xxx_createAt_4DAA50((*nox_object_t)(v6), nil, a3.field_0, a3.field_4)
		v9 := float32(nox_common_randomFloat_416030(10.0, 70.0))
		nox_xxx_unitRaise_4E46F0((*nox_object_t)(v6), v9)
		AsObjectP(v6).Field27 = float32(nox_common_randomFloat_416030(-2.0, 0.0))
		v7 := float64(memmap.Uint8(0x587000, uintptr(290328+dword_5d4594_2491704)))
		AsObjectP(v6).ObjFlags = object.Flags(uint32(AsObjectP(v6).ObjFlags) | 0x800000)
		AsObjectP(v6).Field29 = math.Float32bits(float32(v7))
		v10 := float32(nox_common_randomFloat_416030(5.0, 20.0))
		nox_xxx_objectApplyForce_52DF80((*float32)(unsafe.Pointer(v2)), (*nox_object_t)(v6), v10)
		v8 := nox_common_randomInt_415FA0(45, 75)
		nox_xxx_unitSetDecayTime_511660((*nox_object_t)(v6), int32(gameFPS()*uint32(v8)))
		mod := memmap.Uint32(0x587000, 290340)
		v5 = int((uint32(dword_5d4594_2491704) + 1) % mod)
		v4++
		dword_5d4594_2491704 = uint32(v5)
		if v4 >= v3 {
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
			return
		}
	}
}

func nox_xxx_mobGeneratorSpawn_54F070(a1, a2, a3 int32) *uint32 {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	p3 := intPtr(a3)
	v20 := AsObjectP(p1).UpdateData
	nox_xxx_getQuestStage_51A930()
	if memmap.Uint32(0x5D4594, 2491712) == 0 {
		cs, free_cs := cStr("Beholder")
		*memmap.PtrUint32(0x5D4594, 2491712) = objectTypeIndByIDC(cs)
		free_cs()
	}
	res := sub_50DE80(a1, (*float32)(p2))
	result := (*uint32)(intPtr(res))
	if result != nil {
		result = (*uint32)(unsafe.Pointer(nox_xxx_newObjectWithTypeInd_4E3450(int(AsObjectP(p3).TypeInd))))
		v5 := unsafe.Pointer(result)
		if v5 != nil {
			v6 := AsObjectP(v5).UpdateData
			v23 := v6
			nox_xxx_unitCreatureCopyUC_54F2B0(a3, int32(uintptr(v5)))
			v7 := unsafe.Pointer(asMonsterUpdate(v6).MonsterDef)
			hpData := AsObjectP(v5).HealthData
			var v16 float32
			if v7 != nil {
				v15 := float32(float64(sub_4E40F0()) * float64(int32(asMonsterDef(v7).HealthQuest72)))
				hpData.Cur = uint16(nox_float2int(v15))
				v16 = float32(float64(sub_4E40F0()) * float64(int32(asMonsterDef(v7).HealthQuest72)))
			} else {
				v8 := nox_xxx_objectTypeByIndHealthData(int(AsObjectP(v5).TypeInd))
				v17 := float32(float64(sub_4E40F0()) * float64(v8.Cur))
				hpData.Cur = uint16(nox_float2int(v17))
				v16 = float32(float64(sub_4E40F0()) * float64(v8.Max))
			}
			hpData.Max = uint16(nox_float2int(v16))
			if hpData.Cur == 0 {
				hpData.Cur = 1
			}
			if hpData.Max == 0 {
				hpData.Max = 1
			}
			if uint32(AsObjectP(v5).TypeInd) == memmap.Uint32(0x5D4594, 2491712) {
				asMonsterUpdate(v23).Field376 = 0
			}
			if sub_50E030(a1, (*uint32)(v5)) != 0 {
				pos2 := (*float2)(p2)
				nox_xxx_createAt_4DAA50((*nox_object_t)(v5), nil, pos2.field_0, pos2.field_4)
				nox_xxx_scriptCallByEventBlock_502490((*server.ScriptCallback)(unsafe.Pointer(&(*mobGenUpdate291)(v20).Event64)), (*server.Object)(v5), (*server.Object)(p1), 2)
				var v22 int4
				var a1a float2
				v22.field_0 = nox_float2int(float32(AsObjectP(p1).PosVec.X))
				v22.field_4 = nox_float2int(float32(AsObjectP(p1).PosVec.Y)) - 50
				a1a.field_0 = float32(float64(pos2.field_0) - float64(AsObjectP(p1).PosVec.X))
				a1a.field_4 = float32(float32(pos2.field_4) - AsObjectP(p1).PosVec.Y)
				nox_xxx_utilNormalizeVector_509F20(&a1a)
				v18 := float32(float64(a1a.field_0)*30.0 + float64(pos2.field_0))
				v22.field_8 = nox_float2int(v18)
				v19 := float32(float64(a1a.field_4)*30.0 + float64(pos2.field_4))
				v22.field_C = nox_float2int(v19)
				nox_xxx_sendGeneratorSpawnFX_523830(&v22, 10)
				nox_xxx_aud_501960(1002, (*nox_object_t)(v5), 0, 0)
			} else {
				result = (*uint32)(intPtr(int32(nox_xxx_objectFreeMem_4E38A0((*nox_object_t)(v5)))))
			}
		}
	}
	return result
}

func nox_xxx_unitCreatureCopyUC_54F2B0(a1, a2 int32) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	copy(unsafe.Slice((*byte)(AsObjectP(p2).UpdateData), 0x898), unsafe.Slice((*byte)(AsObjectP(p1).UpdateData), 0x898))
	if uint8(AsObjectP(p1).ObjSubClass)&0x10 != 0 {
		v3 := intPtr(nox_xxx_inventoryGetFirst_4E7980((*server.Object)(intPtr(a1))))
		for v3 != nil {
			v5 := unsafe.Pointer(nox_xxx_newObjectWithTypeInd_4E3450(int(AsObjectP(v3).TypeInd)))
			if v5 != nil {
				if uint32(AsObjectP(v5).ObjClass)&0x13001000 != 0 {
					nox_xxx_modifSetItemAttrs_4E4990((*nox_object_t)(v5), (*server.ModifierInitData)(AsObjectP(v3).InitData))
				}
				nox_xxx_inventoryPutImpl_4F3070((*nox_object_t)(p2), (*nox_object_t)(v5), 0)
				if uint32(AsObjectP(v3).ObjFlags)&0x100 != 0 {
					v6 := uint32(AsObjectP(v5).ObjClass)
					if v6&0x1001000 != 0 {
						nox_xxx_NPCEquipWeapon_53A2C0(a2, (*nox_object_t)(v5))
					} else if v6&0x2000000 != 0 {
						nox_xxx_NPCEquipArmor_53E520(a2, (*uint32)(v5))
					}
				}
			}
			v3 = intPtr(nox_xxx_inventoryGetNext_4E7990((*server.Object)(v3)))
		}
	}
	dir := uint16(AsObjectP(p1).Direction1)
	AsObjectP(p2).Direction1 = server.Dir16(dir)
	AsObjectP(p2).Direction2 = server.Dir16(dir)
}

func nox_xxx_createArrowTrapProjectile_54FA80(a1, a2 int32) {
	p1 := intPtr(a1)
	v2 := float64(AsObjectP(p1).Shape.Circle.R) + 4.0
	v3 := 8 * int(int16(AsObjectP(p1).Direction1))
	v10 := float32(v2*float64(memmap.Float32(0x587000, uintptr(194136+v3))) + float64(AsObjectP(p1).PosVec.X))
	v11 := float32(v2*float64(memmap.Float32(0x587000, uintptr(194140+v3))) + float64(AsObjectP(p1).PosVec.Y))
	v5 := unsafe.Pointer(nox_xxx_newObjectWithTypeInd_4E3450(int(a2)))
	if v5 != nil {
		nox_xxx_createAt_4DAA50((*nox_object_t)(v5), (*nox_object_t)(p1), v10, v11)
		v6 := uint16(AsObjectP(p1).Direction1)
		AsObjectP(v5).Direction1 = server.Dir16(v6)
		AsObjectP(v5).Direction2 = server.Dir16(v6)
		d := 8 * int(int16(AsObjectP(p1).Direction1))
		AsObjectP(v5).VelVec.X = memmap.Float32(0x587000, uintptr(194136+d)) * AsObjectP(v5).SpeedCur
		AsObjectP(v5).VelVec.Y = memmap.Float32(0x587000, uintptr(194140+d)) * AsObjectP(v5).SpeedCur
		if memmap.Uint32(0x5D4594, 2491768) == 0 {
			cs1, free_cs1 := cStr("MercArcherArrow")
			*memmap.PtrUint32(0x5D4594, 2491768) = objectTypeIndByIDC(cs1)
			free_cs1()
			cs2, free_cs2 := cStr("ArrowTrap1")
			*memmap.PtrUint32(0x5D4594, 2491772) = objectTypeIndByIDC(cs2)
			free_cs2()
			cs3, free_cs3 := cStr("ArrowTrap2")
			*memmap.PtrUint32(0x5D4594, 2491776) = objectTypeIndByIDC(cs3)
			free_cs3()
		}
		objType := uint32(AsObjectP(p1).TypeInd)
		if objType == memmap.Uint32(0x5D4594, 2491772) || objType == memmap.Uint32(0x5D4594, 2491776) {
			v7 := (*arrowCollideData291)(AsObjectP(v5).CollideData)
			cs, free_cs := cStr("ArrowTrapDamage")
			v9 := float32(nox_xxx_gamedataGetFloat_419D40(cs))
			free_cs()
			dmg := uint32(nox_float2int(v9))
			v7.Dmg1 = dmg
			v7.Dmg2 = dmg
		}
		if uint32(a2) == memmap.Uint32(0x5D4594, 2491768) {
			nox_xxx_aud_501960(889, (*nox_object_t)(p1), 0, 0)
		}
	}
}

func sub_550760(a1 int32, a2, a3 *float2, a4 *float4, a5 *float2, a6 float32) int32 {
	// Match Game.exe 0x550760 under x87 control word 0x0e7f (_PC_53 | _RC_CHOP).
	c707 := float64(math.Float32frombits(0x3f3504f3)) // 0x583b80
	const k07 = float32(0.7)                          // 0x583bd0
	p1 := intPtr(a1)
	var v30 float32
	if float64(a4.field_0) <= float64(a5.field_0) {
		v30 = a5.field_0
	} else {
		v30 = a4.field_0
	}
	v8 := fpu.Add(float64(a6), float64(a5.field_0))
	var v27 float32
	if float64(a4.field_8) >= v8 {
		v27 = fpu.F32(v8)
	} else {
		v27 = a4.field_8
	}
	if float64(v30) > v8 || float64(v27) < float64(a5.field_0) {
		return 0
	}
	v9 := fpu.Sub(float64(a2.field_4), float64(a5.field_4))
	v10 := fpu.Sub(float64(a3.field_4), float64(a5.field_4))
	if fpu.Mul(v10, v9) < 0.0 {
		v11 := float64(a5.field_4)
		v32 := fpu.F32(v10)
		var v12 float64
		if v32 >= 0.0 {
			v12 = fpu.Add(v11, 2.0)
		} else {
			v12 = fpu.Sub(v11, 2.0)
		}
		a2.field_4 = fpu.F32(v12)
		AsObjectP(p1).NewPos.X = fpu.F32(fpu.Mul(fpu.Sub(float64(a2.field_0), float64(a2.field_4)), c707))
		AsObjectP(p1).NewPos.Y = fpu.F32(fpu.Mul(fpu.Add(float64(a2.field_0), float64(a2.field_4)), c707))
		a4.field_4 = fpu.F32(fpu.Sub(float64(a2.field_4), fpu.Mul(float64(AsObjectP(p1).Shape.Box.H), 0.5)))
		a4.field_C = fpu.F32(fpu.Add(fpu.Mul(float64(AsObjectP(p1).Shape.Box.H), 0.5), float64(a2.field_4)))
		v9 = fpu.Sub(float64(a2.field_4), float64(a5.field_4))
	}
	if float64(a4.field_4) > float64(a5.field_4) || float64(a4.field_C) < float64(a5.field_4) {
		return 0
	}
	v26 := fpu.F32(fpu.Div(fpu.Sub(float64(v27), float64(v30)), fpu.Sub(float64(a4.field_8), float64(a4.field_0))))
	v31 := fpu.F32(fpu.Mul(fpu.Sub(float64(AsObjectP(p1).VelVec.Y), float64(AsObjectP(p1).VelVec.X)), c707))
	kVal := float64(math.Float32frombits(uint32(dword_587000_292492)))
	var v28 float32
	var v14 float64
	if v9 >= 0.0 {
		v28 = fpu.F32(fpu.Sub(float64(a5.field_4), float64(a4.field_4)))
		v14 = fpu.Mul(kVal, float64(v28))
	} else {
		v28 = fpu.F32(fpu.Sub(float64(a4.field_C), float64(a5.field_4)))
		v14 = -fpu.Mul(kVal, float64(v28))
	}
	v33 := fpu.F32(v14)
	v16 := nox_xxx_objectGetMass_4E4A70((*server.Object)(intPtr(a1)))
	v18 := fpu.Mul(fpu.Add(fpu.Mul(fpu.Mul(fpu.Sqrt(fpu.Mul(fpu.Mul(v16, kVal), 4.0)), float64(-v31)), 0.5), float64(v33)), float64(v26))
	var v23 float2
	v23.field_0 = fpu.F32(fpu.Mul(v18, -c707))
	v23.field_4 = fpu.F32(fpu.Mul(v18, c707))
	var v19 float64
	var v24x float32
	if v28 >= 0.0 {
		v19 = c707
		v24x = -math.Float32frombits(0x3f3504f3)
	} else {
		v19 = -c707
		v24x = math.Float32frombits(0x3f3504f3)
	}
	v20 := fpu.Add(fpu.Mul(float64(v24x), float64(AsObjectP(p1).VelVec.X)), fpu.Mul(v19, float64(AsObjectP(p1).VelVec.Y)))
	if v20 < 0.0 {
		AsObjectP(p1).VelVec.X = fpu.F32(fpu.Sub(float64(AsObjectP(p1).VelVec.X), fpu.Mul(v20, float64(v24x))))
		AsObjectP(p1).VelVec.Y = fpu.F32(fpu.Sub(float64(AsObjectP(p1).VelVec.Y), fpu.Mul(v20, v19)))
	}
	v21 := -v19
	v25x := fpu.F32(v21)
	v29 := fpu.F32(fpu.Add(fpu.Mul(v21, float64(AsObjectP(p1).VelVec.X)), fpu.Mul(float64(v24x), float64(AsObjectP(p1).VelVec.Y))))
	mass := nox_xxx_objectGetMass_4E4A70((*server.Object)(intPtr(a1)))
	v23.field_0 = fpu.F32(fpu.Sub(float64(v23.field_0), fpu.Mul(fpu.Mul(fpu.Mul(mass, float64(v29)), float64(v25x)), float64(k07))))
	v23.field_4 = fpu.F32(fpu.Sub(float64(v23.field_4), fpu.Mul(fpu.Mul(fpu.Mul(mass, float64(v29)), float64(v24x)), float64(k07))))
	sub_548600((*nox_object_t)(p1), v23.field_0, v23.field_4)
	nox_xxx_collSysAddCollision_548630(a1, 0, &v23)
	return 1
}

func sub_550A10(a1 int32, a2, a3 *float2, a4 *float4, a5 *float2, a6 float32) int32 {
	// Match Game.exe 0x550A10 under x87 control word 0x0e7f (_PC_53 | _RC_CHOP).
	c707 := float64(math.Float32frombits(0x3f3504f3)) // 0x583b80
	const k07 = float32(0.7)                          // 0x583bd0
	p1 := intPtr(a1)
	var v8 float64
	if float64(a5.field_4) >= float64(a4.field_4) {
		v8 = float64(a5.field_4)
	} else {
		v8 = float64(a4.field_4)
	}
	v31 := fpu.F32(v8)
	v9 := fpu.Add(float64(a6), float64(a5.field_4))
	var v28 float32
	if float64(a4.field_C) >= v9 {
		v28 = fpu.F32(v9)
	} else {
		v28 = a4.field_C
	}
	if float64(v31) > v9 || float64(v28) < float64(a5.field_4) {
		return 0
	}
	v10 := fpu.Sub(float64(a2.field_0), float64(a5.field_0))
	v11 := fpu.Sub(float64(a3.field_0), float64(a5.field_0))
	if fpu.Mul(v11, v10) < 0.0 {
		v12 := float64(a5.field_0)
		v33 := fpu.F32(v11)
		var v13 float64
		if v33 >= 0.0 {
			v13 = fpu.Add(v12, 2.0)
		} else {
			v13 = fpu.Sub(v12, 2.0)
		}
		a2.field_0 = fpu.F32(v13)
		AsObjectP(p1).NewPos.X = fpu.F32(fpu.Mul(fpu.Sub(float64(a2.field_0), float64(a2.field_4)), c707))
		AsObjectP(p1).NewPos.Y = fpu.F32(fpu.Mul(fpu.Add(float64(a2.field_4), float64(a2.field_0)), c707))
		a4.field_0 = fpu.F32(fpu.Sub(float64(a2.field_0), fpu.Mul(float64(AsObjectP(p1).Shape.Box.W), 0.5)))
		a4.field_8 = fpu.F32(fpu.Add(fpu.Mul(float64(AsObjectP(p1).Shape.Box.W), 0.5), float64(a2.field_0)))
		v10 = fpu.Sub(float64(a2.field_0), float64(a5.field_0))
	}
	if float64(a4.field_0) > float64(a5.field_0) || float64(a4.field_8) < float64(a5.field_0) {
		return 0
	}
	v27 := fpu.F32(fpu.Div(fpu.Sub(float64(v28), float64(v31)), fpu.Sub(float64(a4.field_C), float64(a4.field_4))))
	v32 := fpu.F32(fpu.Mul(fpu.Add(float64(AsObjectP(p1).VelVec.X), float64(AsObjectP(p1).VelVec.Y)), c707))
	kVal := float64(math.Float32frombits(uint32(dword_587000_292492)))
	var v29 float32
	var v15 float64
	if v10 >= 0.0 {
		v29 = fpu.F32(fpu.Sub(float64(a5.field_0), float64(a4.field_0)))
		v15 = fpu.Mul(kVal, float64(v29))
	} else {
		v29 = fpu.F32(fpu.Sub(float64(a4.field_8), float64(a5.field_0)))
		v15 = -fpu.Mul(kVal, float64(v29))
	}
	v34 := fpu.F32(v15)
	v17 := nox_xxx_objectGetMass_4E4A70((*server.Object)(intPtr(a1)))
	v19 := fpu.Mul(fpu.Mul(fpu.Add(fpu.Mul(fpu.Mul(fpu.Sqrt(fpu.Mul(fpu.Mul(v17, kVal), 4.0)), float64(-v32)), 0.5), float64(v34)), float64(v27)), c707)
	var v24 float2
	v24.field_0 = fpu.F32(v19)
	v24.field_4 = fpu.F32(v19)
	var v20 float64
	var v25x float32
	if v29 >= 0.0 {
		v20 = c707
		v25x = math.Float32frombits(0x3f3504f3)
	} else {
		v20 = -c707
		v25x = -math.Float32frombits(0x3f3504f3)
	}
	v21 := fpu.Add(fpu.Mul(float64(v25x), float64(AsObjectP(p1).VelVec.X)), fpu.Mul(v20, float64(AsObjectP(p1).VelVec.Y)))
	if v21 < 0.0 {
		AsObjectP(p1).VelVec.X = fpu.F32(fpu.Sub(float64(AsObjectP(p1).VelVec.X), fpu.Mul(v21, float64(v25x))))
		AsObjectP(p1).VelVec.Y = fpu.F32(fpu.Sub(float64(AsObjectP(p1).VelVec.Y), fpu.Mul(v21, v20)))
	}
	v22 := -v20
	v26x := fpu.F32(v22)
	v30 := fpu.F32(fpu.Add(fpu.Mul(v22, float64(AsObjectP(p1).VelVec.X)), fpu.Mul(float64(v25x), float64(AsObjectP(p1).VelVec.Y))))
	mass := nox_xxx_objectGetMass_4E4A70((*server.Object)(intPtr(a1)))
	v24.field_0 = fpu.F32(fpu.Sub(float64(v24.field_0), fpu.Mul(fpu.Mul(fpu.Mul(mass, float64(v30)), float64(v26x)), float64(k07))))
	v24.field_4 = fpu.F32(fpu.Sub(float64(v24.field_4), fpu.Mul(fpu.Mul(fpu.Mul(mass, float64(v30)), float64(v25x)), float64(k07))))
	sub_548600((*nox_object_t)(p1), v24.field_0, v24.field_4)
	nox_xxx_collSysAddCollision_548630(a1, 0, &v24)
	return 1
}

func sub_550CB0(a1, a2 *float2) int8 {
	v2 := float64(a1.field_4 - a2.field_4)
	if v2 <= 0.0 {
		return 2
	}
	return 4
}

func sub_5516A0(a1, a2 *float4, a3 *float2, a4, a6 int32) int32 {
	v5 := int32(0)
	v9 := int32(0)
	v10 := 0
	if a4 > 0 {
		out := unsafe.Slice(a3, int(a4))
		for {
			if v10 >= 4 {
				break
			}
			v7 := &out[v9]
			var v6 int32
			switch v10 {
			case 0:
				v6 = sub_551780(a1, a2.field_0, a2.field_8, a2.field_4, v7, a6)
			case 1:
				v6 = sub_551870(a1, a2.field_8, a2.field_4, a2.field_C, v7, a6)
			case 2:
				v6 = sub_551780(a1, a2.field_0, a2.field_8, a2.field_C, v7, a6)
			case 3:
				v6 = sub_551870(a1, a2.field_0, a2.field_4, a2.field_C, v7, a6)
			}
			v5 = v9
			if v6 != 0 {
				v5 = v9 + 1
				v9++
			}
			v10++
			if v5 >= a4 {
				break
			}
		}
	}
	return v5
}

func c291_ai_debug_printf(s *int8) {
	nox_ai_debug_printf_5341A0(s)
}
