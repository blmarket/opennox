package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/fpu"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type struct313272 struct {
	f0  uint32
	f4  float32
	f8  float32
	f12 uint32
	f16 float32
	f20 float32
}

var table_313272 = [11]struct313272{
	{f0: 0x0, f4: 0, f8: 0, f12: 0x1, f16: 0, f20: 23},
	{f0: 0x1, f4: 0, f8: 23, f12: 0x0, f16: 0, f20: 0},
	{f0: 0x1, f4: 0, f8: 23, f12: 0x1, f16: 0, f20: 23},
	{f0: 0x1, f4: 0, f8: 11.5, f12: 0x1, f16: 0, f20: 23},
	{f0: 0x1, f4: 0, f8: 23, f12: 0x1, f16: 11.5, f20: 23},
	{f0: 0x1, f4: 11.5, f8: 23, f12: 0x1, f16: 0, f20: 23},
	{f0: 0x1, f4: 0, f8: 23, f12: 0x1, f16: 0, f20: 11.5},
	{f0: 0x1, f4: 0, f8: 11.5, f12: 0x1, f16: 11.5, f20: 23},
	{f0: 0x1, f4: 11.5, f8: 23, f12: 0x1, f16: 11.5, f20: 23},
	{f0: 0x1, f4: 11.5, f8: 23, f12: 0x1, f16: 0, f20: 11.5},
	{f0: 0x1, f4: 0, f8: 11.5, f12: 0x1, f16: 0, f20: 11.5},
}

type monsterGeneratorUpdateData struct {
	Monsters  [5][4]int32
	Rates     [5]byte
	_         byte
	CurCount  byte
	MaxCount  byte
	LastFrame uint32
	Flags     uint32
}

func nox_xxx_updateMonsterGenerator_54E930(a1 *uint32) int8 {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	v1 := uint32(nox_game_getQuestStage_4E3CC0())
	v2 := (*monsterGeneratorUpdateData)(obj1.UpdateData)
	v3 := int(nox_xxx_getQuestStage_51A930())
	if dword_5d4594_2491716 == 0 {
		v14 := float32(nox_xxx_gamedataGetFloat_419D40(internCStr("QuestHardcoreStage")))
		dword_5d4594_2491716 = uint32(nox_float2int(v14))
		v15 := float32(nox_xxx_gamedataGetFloat_419D40(internCStr("QuestHardcoreSpawnRateIncrease")))
		*memmap.PtrUint32(0x5D4594, 2491720) = uint32(nox_float2int(v15))
		*memmap.PtrFloat32(0x5D4594, 2491744) = float32(nox_xxx_gamedataGetFloat_419D40(internCStr("QuestHardcoreSpawnCap")))
		v16 := float32(nox_xxx_gamedataGetFloat_419D40(internCStr("SpawnRateHighValue")))
		*memmap.PtrUint32(0x5D4594, 2491724) = uint32(nox_float2int(v16))
		v17 := float32(nox_xxx_gamedataGetFloat_419D40(internCStr("SpawnRateNormalValue")))
		*memmap.PtrUint32(0x5D4594, 2491728) = uint32(nox_float2int(v17))
		v18 := float32(nox_xxx_gamedataGetFloat_419D40(internCStr("SpawnRateLowValue")))
		*memmap.PtrUint32(0x5D4594, 2491732) = uint32(nox_float2int(v18))
		v19 := float32(nox_xxx_gamedataGetFloat_419D40(internCStr("SpawnRateVeryLowValue")))
		*memmap.PtrUint32(0x5D4594, 2491736) = uint32(nox_float2int(v19))
		v20 := float32(nox_xxx_gamedataGetFloat_419D40(internCStr("SpawnRateVeryVeryLowValue")))
		*memmap.PtrUint32(0x5D4594, 2491740) = uint32(nox_float2int(v20))
	}
	v4 := AsObjectP(p1).Field5
	if v4&0x800 == 0 {
		v4 = uint32(obj1.ObjFlags)
		if v4&0x1000000 != 0 {
			if v4&0x8020 == 0 {
				nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(p1))
				v5 := gameFrame() - v2.LastFrame
				switch v2.Rates[v3] {
				case 0:
					v4 = memmap.Uint32(0x5D4594, 2491724)
				case 1:
					v4 = memmap.Uint32(0x5D4594, 2491728)
				case 2:
					v4 = memmap.Uint32(0x5D4594, 2491732)
				case 3:
					v4 = memmap.Uint32(0x5D4594, 2491736)
				case 4:
					v4 = memmap.Uint32(0x5D4594, 2491740)
				default:
					v4 = uint32(uintptr(p1))
				}
				if int32(v1) >= int32(dword_5d4594_2491716) {
					v6 := memmap.Uint32(0x5D4594, 2491720) * (v1 - uint32(dword_5d4594_2491716) + 1)
					var v7 uint32
					if v6 > v4 {
						v7 = 0
					} else {
						v7 = v4 - v6
					}
					v8 := float64(v4)
					if float64(v7)/v8 < float64(memmap.Float32(0x5D4594, 2491744)) {
						v21 := float32(v8 * float64(memmap.Float32(0x5D4594, 2491744)))
						v7 = uint32(nox_float2int(v21))
					}
					v4 = v7
				}
				if v5 > v4 {
					v4 = (v4 &^ 0xFF) | uint32(v2.CurCount)
					if uint8(v4) < v2.MaxCount {
						if uint8(gameFrame())&8 != 0 {
							v9 := 0
							for i := 0; i < 4; i++ {
								if v2.Monsters[v3][i] != 0 {
									v9++
								}
							}
							v12 := int32(v2.Monsters[v3][nox_common_randomInt_415FA0(0, v9-1)])
							var a2 float2
							v4 = uint32(nox_xxx_mobGeneratorPick_54EBA0(a1, &a2, v12))
							if v4 == 1 {
								res := nox_xxx_mobGeneratorSpawn_54F070(int32(uintptr(p1)), int32(uintptr(unsafe.Pointer(&a2))), v12)
								v4 = uint32(uintptr(unsafe.Pointer(res))) & 0xFF
								v2.LastFrame = gameFrame()
							}
						}
					}
				}
			}
		}
	}
	return int8(int8(v4))
}

func nox_xxx_mobGeneratorPick_54EBA0(a1 *uint32, a2 *float2, a4 int32) int32 {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	v13 := 0
	v16 := (*monsterGeneratorUpdateData)(obj1.UpdateData)
	v3 := nox_xxx_getFirstPlayerUnit_4DA7C0()
	if v3 == nil {
		return 0
	}
	var v18 [32]int
	for ; v3 != nil; v3 = nox_xxx_getNextPlayerUnit_4DA7F0(v3) {
		p3 := unsafe.Pointer(v3)
		v4 := AsObjectP(p3).UpdateData
		if uint32(AsObjectP(p3).ObjFlags)&0x8020 == 0 {
			v5 := unsafe.Pointer(asPlayerUpdate(v4).Player)
			if uint8(AsPlayerP(v5).Field3680)&1 == 0 {
				v6 := v16.Flags
				if v6&1 != 0 {
					if float64(nox_xxx_calcDistance_4E6C00((*nox_object_t)(p1), v3)) <= 300.0 {
						return nox_xxx_mgenSetCreaturePos_54ED50((*server.Object)(p1), a2, nil, a4)
					}
				} else {
					if v6&2 == 0 {
						return 0
					}
					w := int32(AsPlayerP(v5).Field10)
					h := int32(AsPlayerP(v5).Field12)
					v14 := float32(math.Sqrt(float64(h*h + w*w)))
					if float64(nox_xxx_calcDistance_4E6C00((*nox_object_t)(p1), v3)) <= float64(v14) {
						var a1a float4
						a1a.field_0 = float32(obj1.PosVec.X)
						a1a.field_4 = float32(obj1.PosVec.Y)
						a1a.field_8 = float32(AsObjectP(p3).PosVec.X)
						a1a.field_C = float32(AsObjectP(p3).PosVec.Y)
						if nox_xxx_mapTraceRay_535250(&a1a, nil, nil, 69) != 0 {
							v18[v13] = int(asPlayerUpdate(v4).Player.PlayerInd)
							v13++
						}
					}
				}
			}
		}
	}
	if v13 == 0 {
		return 0
	}
	v10 := nox_common_randomInt_415FA0(0, v13-1)
	v11 := AsPlayerP(unsafe.Pointer(nox_common_playerInfoFromNum_417090(v18[v10])))
	return nox_xxx_mgenSetCreaturePos_54ED50((*server.Object)(p1), a2, (*server.Object)(unsafe.Pointer(v11.PlayerUnit)), a4)
}

func nox_xxx_mgenSetCreaturePos_54ED50(a1 *server.Object, a2 *float2, a3 *server.Object, a4 int32) int32 {
	obj1 := a1
	obj4 := AsObjectP(intPtr(a4))
	var a1a float2
	var v10 float4
	if (*monsterGeneratorUpdateData)(obj1.UpdateData).Flags&2 != 0 && a3 != nil {
		a1a.field_0 = float32(a3.PosVec.X - obj1.PosVec.X)
		a1a.field_4 = float32(a3.PosVec.Y - obj1.PosVec.Y)
		if a1a.field_0 == 0.0 {
			a1a.field_0 = float32(float64(a1a.field_0) + 1.0)
		}
		if a1a.field_4 == 0.0 {
			a1a.field_4 = float32(float64(a1a.field_4) + 1.0)
		}
		nox_xxx_utilNormalizeVector_509F20(&a1a)
		a1a.field_0 = float32(float64(a1a.field_0)*45.0 + float64(obj1.PosVec.X))
		a1a.field_4 = float32(float64(a1a.field_4)*45.0 + float64(obj1.PosVec.Y))
		if sub_54EF00(&a1a.field_0) == 0 {
			v10.field_8 = a1a.field_0
			v10.field_0 = float32(obj1.PosVec.X)
			v4 := uint32(obj4.ObjFlags)
			v10.field_C = a1a.field_4
			v5 := int8(1)
			v10.field_4 = float32(obj1.PosVec.Y)
			if v4&0x4000 != 0 {
				v5 = 5
			}
			if nox_xxx_mapTraceRay_535250(&v10, nil, nil, v5) != 0 && nox_xxx_mapTileAllowTeleport_411A90(&a1a) == 0 {
				v6 := a1a.field_4
				a2.field_0 = a1a.field_0
				a2.field_4 = v6
				a1a.field_0 = float32(a3.PosVec.X - float32(a1a.field_0))
				a1a.field_4 = float32(a3.PosVec.Y - float32(a1a.field_4))
				v7 := uint16(nox_xxx_math_509ED0(&a1a))
				obj4.Direction1 = server.Dir16(v7)
				obj4.Direction2 = server.Dir16(v7)
				return 1
			}
		}
	}
	if sub_54EF90(45.0, &obj1.PosVec, (*types.Pointf)(unsafe.Pointer(a2)), (*server.Object)(intPtr(a4))) == 1 {
		if a3 == nil {
			return 1
		}
		v10.field_0 = float32(a3.PosVec.X - obj1.PosVec.X)
		v10.field_4 = float32(a3.PosVec.Y - obj1.PosVec.Y)
		v7 := uint16(nox_xxx_math_509ED0((*float2)(unsafe.Pointer(&v10))))
		obj4.Direction1 = server.Dir16(v7)
		obj4.Direction2 = server.Dir16(v7)
		return 1
	}
	return 0
}

func nox_xxx_unitUpdateMover_54F740(a1 int32) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	o1 := (*nox_object_t)(p1)
	v2 := obj1.UpdateData
	if (*server.MoverUpdateData)(v2).Field_8 == 0 {
		nox_xxx_unitRemoveFromUpdatable_4DA920(o1)
		return
	}
	if uint32(uintptr(unsafe.Pointer((*server.MoverUpdateData)(v2).Field_7))) == 0 {
		v3 := uint32(nox_xxx_netGetUnitByExtent_4ED020(int32((*server.MoverUpdateData)(v2).Field_8)))
		(*server.MoverUpdateData)(v2).Field_7 = AsObjectP(u32Ptr(v3))
		if v3 == 0 {
			nox_xxx_unitRemoveFromUpdatable_4DA920(o1)
			return
		}
	}
	if (*server.MoverUpdateData)(v2).Field_4 != 0 && (*server.MoverUpdateData)(v2).Field_3 == 0 {
		(*server.MoverUpdateData)(v2).Field_3 = uint32(uintptr(unsafe.Pointer(nox_server_getWaypointById_579C40(int((*server.MoverUpdateData)(v2).Field_4)))))
	}
	if (*server.MoverUpdateData)(v2).Field_6 != 0 && (*server.MoverUpdateData)(v2).Field_5 == 0 {
		(*server.MoverUpdateData)(v2).Field_5 = uint32(uintptr(unsafe.Pointer(nox_server_getWaypointById_579C40(int((*server.MoverUpdateData)(v2).Field_6)))))
	}
	v4 := unsafe.Pointer((*server.MoverUpdateData)(v2).Field_7)
	v5 := uint32(AsObjectP(v4).ObjFlags)
	if v5&4 == 0 || v5&0x20 != 0 {
		(*server.MoverUpdateData)(v2).Field_7 = nil
		nox_xxx_unitRemoveFromUpdatable_4DA920(o1)
		return
	}
	switch (*server.MoverUpdateData)(v2).Field_0 {
	case 0:
		if uint32(obj1.ObjFlags)&0x1000000 != 0 {
			v6 := nox_server_getWaypointById_579C40(int(uint32((*server.MoverUpdateData)(v2).Field_2)))
			if v6 != nil {
				nox_xxx_unitMove_4E7010(o1, (*float2)(unsafe.Pointer(&AsObjectP(unsafe.Pointer((*server.MoverUpdateData)(v2).Field_7)).PosVec)))
				v7 := float64(int32(math.Float32bits((*server.MoverUpdateData)(v2).Field_1)))
				(*server.MoverUpdateData)(v2).Field_0 = 1
				(*server.MoverUpdateData)(v2).Field_3 = uint32(uintptr(unsafe.Pointer(v6)))
				(*server.MoverUpdateData)(v2).Field_5 = 0
				v8 := float32(v7 * 0.25)
				obj1.SpeedBase = v8
				obj1.SpeedCur = v8
			} else {
				(*server.MoverUpdateData)(v2).Field_0 = 3
			}
		}
	case 1:
		if uint32(obj1.ObjFlags)&0x1000000 != 0 {
			if obj1.VelVec.X != 0.0 && obj1.VelVec.Y != 0.0 {
				v9 := unsafe.Pointer(uintptr((*server.MoverUpdateData)(v2).Field_3))
				if float64((asWaypoint(v9).PosVec.Y-obj1.PosVec.Y)*obj1.VelVec.Y+(asWaypoint(v9).PosVec.X-obj1.PosVec.X)*obj1.VelVec.X) <= 0.0 {
					v10 := asWaypoint(v9).PointsCnt
					if v10 != 0 {
						if v10 == 1 {
							(*server.MoverUpdateData)(v2).Field_5 = uint32(uintptr(v9))
							(*server.MoverUpdateData)(v2).Field_3 = uint32(uintptr(unsafe.Pointer(asWaypoint(v9).Points[0].Waypoint)))
						} else {
							var v11 int
							for {
								v11 = nox_common_randomInt_415FA0(0, int(asWaypoint(v9).PointsCnt)-1)
								v9 = unsafe.Pointer(uintptr((*server.MoverUpdateData)(v2).Field_3))
								if uint32(uintptr(unsafe.Pointer(asWaypoint(v9).Points[v11].Waypoint))) != (*server.MoverUpdateData)(v2).Field_5 {
									break
								}
							}
							(*server.MoverUpdateData)(v2).Field_5 = uint32(uintptr(v9))
							(*server.MoverUpdateData)(v2).Field_3 = uint32(uintptr(unsafe.Pointer(asWaypoint(v9).Points[v11].Waypoint)))
						}
					} else {
						(*server.MoverUpdateData)(v2).Field_0 = 3
						nox_xxx_unitMove_4E7010((*nox_object_t)(v4), &(*nox_waypoint_t)(v9).pos)
					}
				}
			}
			if (*server.MoverUpdateData)(v2).Field_0 == 1 {
				nox_xxx_unitMove_4E7010((*nox_object_t)(unsafe.Pointer((*server.MoverUpdateData)(v2).Field_7)), (*float2)(unsafe.Pointer(&obj1.PosVec)))
				v12 := asWaypoint(unsafe.Pointer(uintptr((*server.MoverUpdateData)(v2).Field_3)))
				v13 := float64(v12.PosVec.X - obj1.PosVec.X)
				v14 := float64(v12.PosVec.Y - obj1.PosVec.Y)
				v15 := float32(v14)
				v16 := float32(math.Sqrt(v14*float64(v15)+v13*v13) + 0.1)
				vx := float32(v13 * float64(obj1.SpeedCur) / float64(v16))
				obj1.VelVec.X = vx
				if obj1.VelVec.X == 0.0 {
					AsObjectP(p1).VelVec.X = math.Float32frombits(0x00800000) // FLT_MIN
				}
				vy := float32(float64(v15) * float64(obj1.SpeedCur) / float64(v16))
				obj1.VelVec.Y = vy
				if obj1.VelVec.Y == 0.0 {
					AsObjectP(p1).VelVec.Y = math.Float32frombits(0x00800000) // FLT_MIN
				}
			}
		} else {
			(*server.MoverUpdateData)(v2).Field_0 = 2
		}
	case 2:
		if uint32(obj1.ObjFlags)&0x1000000 != 0 {
			nox_xxx_unitMove_4E7010(o1, (*float2)(unsafe.Pointer(&AsObjectP(v4).PosVec)))
			(*server.MoverUpdateData)(v2).Field_0 = 1
		}
	case 3:
		nox_xxx_unitRemoveFromUpdatable_4DA920(o1)
	}
}

func sub_54FFC0(a1 *int2, a2 int32) int32 {
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	a4 := int32(0)
	a5 := int32(0)
	v16 := int32(0)
	v3 := uint32(obj2.ObjFlags)
	v13 := int8(0)
	if v3&0x4000 == 0 || uint32(AsObjectP(p2).Shape.Kind) != 2 || float64(obj2.Shape.Circle.R) > 9.0 {
		v13 = 64
	}
	v4 := int(uint8(sub_57B500(int(a1.field_0), int(a1.field_4), v13)))
	if v4 == 255 {
		return 0
	}
	v6 := int(a1.field_0)
	v7 := int(a1.field_4)
	var a1a, a7 float2
	a1a.field_0 = float32(float64(23 * v6))
	v8 := uint8(table_313272[v4].f0)
	a1a.field_4 = float32(float64(23 * v7))
	if v8 != 0 {
		if memmap.Uint8(0x587000, uintptr(292496+v4))&2 != 0 && sub_57B500(v6-1, v7-1, v13) == -1 {
			a4 = 1
		}
		if memmap.Uint8(0x587000, uintptr(292496+v4))&4 != 0 && sub_57B500(int(a1.field_0)+1, int(a1.field_4)+1, v13) == -1 {
			a5 = 1
		}
		if v4 == 7 || v4 == 10 {
			a5 = 1
		} else if v4 == 8 || v4 == 9 {
			a4 = 1
		}
		v9 := sub_550280(&a1a, float32(table_313272[v4].f4), float32(table_313272[v4].f8),
			a4, a5, (*float2)(unsafe.Pointer(&obj2.NewPos)), &a7)
		if v9 != 0 {
			if byte(obj2.ObjClass)&4 != 0 {
				if v10 := obj2.UpdateData; v10 != nil {
					asPlayerUpdate(v10).Field74 = uint32(uintptr(nox_server_getWallAtGrid_410580(int(a1.field_0), int(a1.field_4))))
				}
			}
			if sub_550380(int32(v4), a2, &a7) != 0 {
				v16 = 1
			}
		}
	}
	if table_313272[v4].f12 != 0 {
		if memmap.Uint8(0x587000, uintptr(292496+v4))&8 != 0 && sub_57B500(int(a1.field_0)-1, int(a1.field_4)+1, v13) == -1 {
			a4 = 1
		}
		if memmap.Uint8(0x587000, uintptr(292496+v4))&1 != 0 && sub_57B500(int(a1.field_0)+1, int(a1.field_4)-1, v13) == -1 {
			a5 = 1
		}
		var v11 int32
		if v4 == 7 || v4 == 8 {
			a4 = 1
			v11 = sub_5502F0(&a1a, float32(table_313272[v4].f16), float32(table_313272[v4].f20), a4, a5, (*float2)(unsafe.Pointer(&obj2.NewPos)), &a7)
		} else if v4 == 9 || v4 == 10 {
			v11 = sub_5502F0(&a1a, float32(table_313272[v4].f16), float32(table_313272[v4].f20), a4, 1, (*float2)(unsafe.Pointer(&obj2.NewPos)), &a7)
		} else {
			v11 = sub_5502F0(&a1a, float32(table_313272[v4].f16), float32(table_313272[v4].f20), a4, a5, (*float2)(unsafe.Pointer(&obj2.NewPos)), &a7)
		}
		if v11 != 0 {
			if byte(obj2.ObjClass)&4 != 0 {
				if v12 := obj2.UpdateData; v12 != nil {
					asPlayerUpdate(v12).Field74 = uint32(uintptr(nox_server_getWallAtGrid_410580(int(a1.field_0), int(a1.field_4))))
				}
			}
			if sub_550380(int32(v4), a2, &a7) != 0 {
				v16 = 1
			}
		}
	}
	return v16
}

func sub_550580(a1 *int2, a2 *float32) int32 {
	// Match Game.exe 0x550580 under x87 control word 0x0e7f (_PC_53 | _RC_CHOP).
	c707 := float64(math.Float32frombits(0x3f3504f3)) // 0x583b80
	c16 := float64(float32(16.263456))
	p2 := unsafe.Pointer(a2)
	obj2 := AsObjectP(p2)
	v2 := int32(0)
	v3 := int(uint8(sub_57B500(int(a1.field_0), int(a1.field_4), 64)))
	if v3 == 255 {
		return 0
	}
	v5 := float64(23 * int(a1.field_0))
	v6 := float64(23 * int(a1.field_4))
	type wallBoxColEntry struct {
		HasA  uint8
		MaskA uint8
		_     [2]byte
		OffA  float32
		LenA  float32
		HasB  uint8
		MaskB uint8
		_     [2]byte
		OffB  float32
		LenB  float32
	}
	v7 := (*wallBoxColEntry)(memmap.PtrOff(0x587000, uintptr(292520+24*v3)))
	var a1a, a2a, a3, a5 float2
	var a4 float4
	a1a.field_0 = fpu.F32(fpu.Mul(fpu.Add(float64(obj2.NewPos.Y), float64(obj2.NewPos.X)), c707))
	a1a.field_4 = fpu.F32(fpu.Mul(fpu.Sub(float64(obj2.NewPos.Y), float64(obj2.NewPos.X)), c707))
	a3.field_0 = fpu.F32(fpu.Mul(fpu.Add(float64(obj2.PrevPos.Y), float64(obj2.PrevPos.X)), c707))
	a3.field_4 = fpu.F32(fpu.Mul(fpu.Sub(float64(obj2.PrevPos.Y), float64(obj2.PrevPos.X)), c707))
	v8 := fpu.Mul(float64(AsObjectP(p2).Shape.Box.W), 0.5)
	a4.field_0 = fpu.F32(fpu.Sub(float64(a1a.field_0), v8))
	v16 := fpu.F32(fpu.Mul(float64(AsObjectP(p2).Shape.Box.H), 0.5))
	a4.field_4 = fpu.F32(fpu.Sub(float64(a1a.field_4), float64(v16)))
	a4.field_8 = fpu.F32(fpu.Add(v8, float64(a1a.field_0)))
	a4.field_C = fpu.F32(fpu.Add(float64(v16), float64(a1a.field_4)))
	a2a.field_0 = fpu.F32(fpu.Mul(fpu.Add(v6, v5), c707))
	a2a.field_4 = fpu.F32(fpu.Mul(fpu.Sub(v6, v5), c707))
	v9 := uint8(sub_550CB0(&a1a, &a2a))
	if v7.HasA != 0 {
		if v9&v7.MaskA == 0 {
			a5.field_0 = fpu.F32(fpu.Add(float64(a2a.field_0), c16))
			v10 := fpu.Sub(float64(a2a.field_4), c16)
			a5.field_4 = fpu.F32(v10)
			a5.field_4 = fpu.F32(fpu.Add(v10, float64(v7.OffA)))
			if sub_550A10(int32(uintptr(p2)), &a1a, &a3, &a4, &a5, float32(v7.LenA)) != 0 {
				v2 = 1
			}
		}
	}
	if v7.HasB != 0 && v9&v7.MaskB == 0 {
		a5 = a2a
		a5.field_0 = fpu.F32(fpu.Add(float64(a2a.field_0), float64(v7.OffB)))
		if sub_550760(int32(uintptr(p2)), &a1a, &a3, &a4, &a5, float32(v7.LenB)) != 0 {
			v2 = 1
		}
	}
	return v2
}

func nox_xxx_collisionCheckCircleCircle_550D00(a1, a2 int32) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	var v18 float2
	v18.field_0 = fpu.F32(fpu.Sub(float64(obj2.NewPos.X), float64(obj1.NewPos.X)))
	v18.field_4 = fpu.F32(fpu.Sub(float64(obj2.NewPos.Y), float64(obj1.NewPos.Y)))
	if v18.field_0 == 0.0 && v18.field_4 == 0.0 {
		v4 := uintptr(nox_common_randomInt_415FA0(0, 3))
		v18.field_0 = float32(memmap.Float32(0x587000, 292784+8*v4))
		v18.field_4 = float32(memmap.Float32(0x587000, 292788+8*v4))
	}
	v5 := fpu.Sqrt(fpu.Add(
		fpu.Mul(float64(v18.field_4), float64(v18.field_4)),
		fpu.Mul(float64(v18.field_0), float64(v18.field_0)),
	))
	v22 := fpu.F32(v5)
	if v5 == 0.0 {
		v22 = math.Float32frombits(0x3c23d70a) // 0.01f
	}
	v6 := fpu.Sub(fpu.Add(float64(obj1.Shape.Circle.R), float64(obj2.Shape.Circle.R)), float64(v22))
	v20 := fpu.F32(v6)
	if v6 > 0.0 {
		v7 := 1
		var a1a float4
		rayOK := true
		if uint32(obj1.ObjClass)&0x2204 != 0 && uint32(obj2.ObjClass)&0x2204 != 0 {
			a1a.field_0 = float32(obj1.PosVec.X)
			a1a.field_4 = float32(obj1.PosVec.Y)
			a1a.field_8 = float32(obj2.PosVec.X)
			a1a.field_C = float32(obj2.PosVec.Y)
			rayOK = nox_xxx_mapTraceRay_535250(&a1a, nil, nil, 0) != 0
		}
		if rayOK {
			nox_xxx_collSysAddCollision_548630(a2, uint32(a1), &v18)
			if byte(obj1.ObjFlags)&8 == 8 || byte(obj2.ObjFlags)&8 == 8 {
				v7 = 0
			}
			if (byte(obj1.ObjClass)&6 == 0 || uint32(obj2.ObjFlags)&0x2000 != 0x2000) && v7 != 0 {
				a1a.field_0 = fpu.F32(fpu.Div(float64(v18.field_0), float64(v22)))
				a1a.field_4 = fpu.F32(fpu.Div(float64(v18.field_4), float64(v22)))
				v15 := fpu.F32(fpu.Sub(float64(obj1.VelVec.X), float64(obj2.VelVec.X)))
				v17 := fpu.F32(fpu.Sub(float64(obj1.VelVec.Y), float64(obj2.VelVec.Y)))
				v23 := fpu.F32(nox_xxx_objectGetMass_4E4A70((*server.Object)(intPtr(a1))))
				var v11 float64
				if nox_xxx_objectGetMass_4E4A70((*server.Object)(intPtr(a2))) <= float64(v23) {
					v11 = nox_xxx_objectGetMass_4E4A70((*server.Object)(intPtr(a2)))
				} else {
					v11 = nox_xxx_objectGetMass_4E4A70((*server.Object)(intPtr(a1)))
				}
				v12 := fpu.Mul(float64(math.Float32frombits(uint32(dword_587000_292488))), float64(v20))
				v21 := fpu.F32(-fpu.Mul(v12, float64(a1a.field_0)))
				v24 := fpu.F32(-fpu.Mul(v12, float64(a1a.field_4)))
				if byte(obj1.ObjClass)&6 == 0 || byte(obj2.ObjClass)&6 == 0 {
					const k07 = float32(0.7) // 0x583bd0 = 0x3f333333
					v13 := float64(-a1a.field_4)
					v14 := fpu.Add(fpu.Mul(v13, float64(v15)), fpu.Mul(float64(v17), float64(a1a.field_0)))
					v16 := fpu.F32(v14)
					v21 = fpu.F32(fpu.Sub(float64(v21), fpu.Mul(fpu.Mul(fpu.Mul(v14, v13), v11), float64(k07))))
					v24 = fpu.F32(fpu.Sub(float64(v24), fpu.Mul(fpu.Mul(fpu.Mul(float64(v16), v11), float64(a1a.field_0)), float64(k07))))
				}
				sub_548600((*nox_object_t)(p1), v21, v24)
			}
			if uint32(obj1.ObjFlags)&0x8000000 != 0 {
				nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p1))
				AsObjectP(p1).ObjFlags = object.Flags(uint32(obj1.ObjFlags) & 0xF7FFFFFF)
			}
			if uint32(obj2.ObjFlags)&0x8000000 != 0 {
				nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p2))
				AsObjectP(p2).ObjFlags = object.Flags(uint32(obj2.ObjFlags) & 0xF7FFFFFF)
			}
		}
	}
}

func sub_550F80(a1 *float32, a2 int32) {
	// Match Game.exe 0x550F80 under x87 control word 0x0e7f (_PC_53 | _RC_CHOP).
	c707 := float64(math.Float32frombits(0x3f3504f3)) // 0x583b80
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	v3 := 1
	v17 := fpu.F32(fpu.Mul(fpu.Add(float64(obj1.NewPos.X), float64(obj1.NewPos.Y)), c707))
	v18 := fpu.F32(fpu.Mul(fpu.Sub(float64(obj1.NewPos.Y), float64(obj1.NewPos.X)), c707))
	v19 := fpu.F32(fpu.Mul(fpu.Add(float64(obj2.NewPos.X), float64(obj2.NewPos.Y)), c707))
	v20 := fpu.F32(fpu.Mul(fpu.Sub(float64(obj2.NewPos.Y), float64(obj2.NewPos.X)), c707))
	v4 := fpu.Mul(float64(AsObjectP(p1).Shape.Box.W), 0.5)
	v21 := fpu.F32(fpu.Sub(float64(v17), v4))
	v29 := fpu.F32(fpu.Mul(float64(AsObjectP(p1).Shape.Box.H), 0.5))
	v22 := fpu.F32(fpu.Sub(float64(v18), float64(v29)))
	v23 := fpu.F32(fpu.Add(v4, float64(v17)))
	v24 := fpu.F32(fpu.Add(float64(v29), float64(v18)))
	v5 := fpu.Mul(float64(AsObjectP(p2).Shape.Box.W), 0.5)
	v25 := fpu.F32(fpu.Sub(float64(v19), v5))
	v30 := fpu.F32(fpu.Mul(float64(AsObjectP(p2).Shape.Box.H), 0.5))
	v26 := fpu.F32(fpu.Sub(float64(v20), float64(v30)))
	v27 := fpu.F32(fpu.Add(v5, float64(v19)))
	v28 := fpu.F32(fpu.Add(float64(v30), float64(v20)))
	if float64(v21) <= float64(v27) && float64(v22) <= float64(v28) && float64(v23) >= float64(v25) && float64(v24) >= float64(v26) {
		var v16 float2
		v16.field_0 = fpu.F32(fpu.Sub(float64(obj2.NewPos.X), float64(obj1.NewPos.X)))
		v16.field_4 = fpu.F32(fpu.Sub(float64(obj2.NewPos.Y), float64(obj1.NewPos.Y)))
		nox_xxx_collSysAddCollision_548630(a2, uint32(uintptr(p1)), &v16)
		if byte(obj1.ObjFlags)&8 == 8 || byte(obj2.ObjFlags)&8 == 8 {
			v3 = 0
		}
		if byte(obj1.ObjClass)&6 == 0 || uint32(obj2.ObjFlags)&0x2000 == 0 {
			if v3 != 0 {
				var v7, v8, v9, v10 float64
				if float64(v21) <= float64(v25) {
					v7 = float64(v25)
				} else {
					v7 = float64(v21)
				}
				if float64(v23) >= float64(v27) {
					v8 = float64(v27)
				} else {
					v8 = float64(v23)
				}
				if float64(v22) <= float64(v26) {
					v9 = float64(v26)
				} else {
					v9 = float64(v22)
				}
				if float64(v24) >= float64(v28) {
					v10 = float64(v28)
				} else {
					v10 = float64(v24)
				}
				v16.field_0 = fpu.F32(fpu.Sub(v8, v7))
				v16.field_4 = fpu.F32(fpu.Sub(v10, v9))
				var v11 float64
				if float64(v16.field_0) >= float64(v16.field_4) {
					if float64(v18) >= float64(v20) {
						v20 = v16.field_4
					} else {
						v20 = -v16.field_4
					}
					v11 = 0.0
				} else {
					v11 = float64(v16.field_0)
					if float64(v17) < float64(v19) {
						v11 = -v11
					}
					v20 = 0.0
				}
				v12 := float64(math.Float32frombits(uint32(dword_587000_292488)))
				v13 := fpu.Mul(v11, v12)
				v15 := fpu.Mul(float64(v20), v12)
				v19 = fpu.F32(fpu.Mul(fpu.Sub(v13, v15), c707))
				v20 = fpu.F32(fpu.Mul(fpu.Add(v15, v13), c707))
				sub_548600((*nox_object_t)(p1), v19, v20)
			}
		}
		if uint32(obj1.ObjFlags)&0x8000000 != 0 {
			nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p1))
			AsObjectP(p1).ObjFlags = object.Flags(uint32(obj1.ObjFlags) & 0xF7FFFFFF)
		}
		if uint32(obj2.ObjFlags)&0x8000000 != 0 {
			nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p2))
			AsObjectP(p2).ObjFlags = object.Flags(uint32(obj2.ObjFlags) & 0xF7FFFFFF)
		}
	}
}

func sub_551250(a1 uint32, a2 *float32, a3 int32) {
	v3 := uint32(a1)
	p1 := u32Ptr(v3)
	obj1 := AsObjectP(p1)
	p2 := unsafe.Pointer(a2)
	obj2 := AsObjectP(p2)
	v5 := obj1.UpdateData
	v6 := float64(obj1.NewPos.Y+obj1.NewPos.X) * 0.70710677
	var v29 float2
	v29.field_4 = float32(float64(obj1.NewPos.Y-obj1.NewPos.X) * 0.70710677)
	v7 := float64(obj2.NewPos.Y + obj2.NewPos.X)
	var a1a, a2a, a3a, v37 float4
	a1a.field_4 = v29.field_4
	v30 := float32(v7 * 0.70710677)
	v31 := float32(float64(obj2.NewPos.Y-obj2.NewPos.X) * 0.70710677)
	v8 := float64(AsObjectP(p2).Shape.Box.W) * 0.5
	a3a.field_0 = float32(float64(v30) - v8)
	v38 := float32(float64(AsObjectP(p2).Shape.Box.H) * 0.5)
	a3a.field_4 = float32(v31 - v38)
	a3a.field_8 = float32(v8 + float64(v30))
	a3a.field_C = float32(v38 + v31)
	a1a.field_0 = float32(v6)
	v9 := int(int16((*server.DoorUpdateData)(v5).Direction)) + 128
	if v9 >= 256 {
		v9 = int(int16((*server.DoorUpdateData)(v5).Direction)) - 128
	}
	a1a.field_8 = float32(float64(memmap.Float32(0x587000, uintptr(194136+8*v9)))*32.0 + v6)
	a1a.field_C = float32(float64(memmap.Float32(0x587000, uintptr(194140+8*v9)))*32.0 + float64(v29.field_4))
	if v6 >= float64(a1a.field_8) {
		a2a.field_8 = float32(v6)
		a2a.field_0 = a1a.field_8
	} else {
		a2a.field_0 = float32(v6)
		a2a.field_8 = a1a.field_8
	}
	if float64(v29.field_4) >= float64(a1a.field_C) {
		a2a.field_4 = a1a.field_C
		a2a.field_C = v29.field_4
	} else {
		a2a.field_C = a1a.field_C
		a2a.field_4 = v29.field_4
	}
	if float64(a2a.field_0) <= float64(a3a.field_8) && float64(a2a.field_4) <= float64(a3a.field_C) &&
		float64(a2a.field_8) >= float64(a3a.field_0) && float64(a2a.field_C) >= float64(a3a.field_4) {
		var a4 float2
		if sub_551960(&a1a, &a2a, &a3a, &a4) != 0 {
			v10 := float64(v30 - float32(a4.field_0))
			v11 := float64(v31 - float32(a4.field_4))
			v29.field_4 = float32(v11)
			v12 := math.Sqrt(v11*float64(v29.field_4) + v10*v10)
			v39 := float32(v12)
			if v12 != 0.0 {
				v37.field_0 = float32(v30)
				v37.field_4 = float32(v31)
				v37.field_8 = a4.field_0
				v37.field_C = a4.field_4
				v29.field_0 = float32(v10 / float64(v39))
				v29.field_4 = v29.field_4 / float32(v39)
				var v33 float2
				if sub_5516A0(&v37, &a3a, &v33, 1, 1) == 1 {
					dy := float64(v33.field_4) - float64(v31)
					dx := float64(v33.field_0) - float64(v30)
					v13 := math.Sqrt(dy*dy + dx*dx)
					if v13 != 0.0 {
						v14 := float64(v29.field_0-v29.field_4) * 0.70710677
						v29.field_4 = float32(float64(v29.field_4+v29.field_0) * 0.70710677)
						v29.field_0 = float32(v14)
						v15 := v13 - float64(v39)
						v40 := float32(v15)
						if v15 > 0.0 {
							nox_xxx_collSysAddCollision_548630(int32(uintptr(p2)), a1, &v29)
							(*server.DoorUpdateData)(v5).Field44 = gameFrame()
							if a3 == 1 {
								v41 := -(float32(v29.field_4) * obj2.VelVec.Y) - float32(v29.field_0)*obj2.VelVec.X
								v16 := float64(nox_xxx_objectGetMass_4E4A70((*server.Object)(p2)))
								v17 := math.Float32frombits(uint32(dword_587000_292492))
								v18 := math.Sqrt(v16 * float64(v17) * 4.0)
								v19 := math.Float32frombits(uint32(dword_587000_292492))
								v20 := v18*float64(v41)*0.25 + float64(v40*v19)
								v28 := float32(v20 * float64(v29.field_4))
								v27 := float32(v20 * float64(v29.field_0))
								sub_548600((*nox_object_t)(p2), float32(v27), float32(v28))
							}
							v21 := uint32(obj2.ObjFlags)
							if v21&0x8000000 != 0 {
								if v21&8 == 0 {
									nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p2))
								}
								AsObjectP(p2).ObjFlags = object.Flags(uint32(obj2.ObjFlags) & 0xF7FFFFFF)
							}
							nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p1))
							if nox_xxx_servObjectHasTeam_419130(&obj1.TeamVal) == 0 ||
								(*server.DoorUpdateData)(v5).Angle != (*server.DoorUpdateData)(v5).TargetAngle ||
								nox_xxx_servCompareTeams_419150(&obj1.TeamVal, &obj2.TeamVal) != 0 {
								if a3 == 0 && (*server.DoorUpdateData)(v5).Lock == 0 {
									v23 := unsafe.Pointer(obj1.ObjOwner)
									if v23 == nil || v23 == p2 {
										v24 := v9 + 32
										if v24 >= 256 {
											v24 -= 256
										}
										v25 := float64(v40 * obj2.Mass)
										var v26 float64
										if float64(memmap.Int32(0x587000, uintptr(192088+8*v24)))*float64(obj2.NewPos.Y-obj1.NewPos.Y)-
											float64(memmap.Int32(0x587000, uintptr(192092+8*v24)))*float64(obj2.NewPos.X-obj1.NewPos.X) <= 0.0 {
											v26 = v25 + float64((*server.DoorUpdateData)(v5).Velocity)
										} else {
											v26 = float64((*server.DoorUpdateData)(v5).Velocity) - v25
										}
										(*server.DoorUpdateData)(v5).Velocity = float32(v26)
										sub_548830(int32(uintptr(v5)))
										nox_xxx_unitAddToUpdatable_4DA8D0((*nox_object_t)(p1))
									}
								}
							} else if gameFrame() > AsObjectP(p1).Field34 {
								v22 := int(uint8(AsObjectP(p1).TeamVal.ID))
								AsObjectP(p1).Field34 = gameFrame() + gameFPS()
								nox_xxx_getTeamByID_418AB0(v22)
								nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), internCStr("objcoll.c:GateLockedMechanism"), 0)
							}
						}
					}
				}
			}
		}
	}
}

func sub_551960(a1, a2, a3 *float4, a4 *float2) int32 {
	if float64(a2.field_0) < float64(a3.field_0) || float64(a2.field_8) > float64(a3.field_8) ||
		float64(a2.field_4) < float64(a3.field_4) || float64(a2.field_C) > float64(a3.field_C) {
		var a3a [2]float2
		v5 := int(sub_5516A0(a1, a3, &a3a[0], 2, 0)) - 1
		if v5 != 0 {
			if v5 == 1 {
				a4.field_0 = float32(float64(a3a[1].field_0+a3a[0].field_0) * 0.5)
				a4.field_4 = float32(float64(a3a[1].field_4+a3a[0].field_4) * 0.5)
				return 1
			}
			return 0
		}
		v6 := sub_551A90((*float2)(unsafe.Pointer(a1)), a3)
		v7 := float64(a3a[0].field_0)
		var v9 float64
		if v6 != 0 {
			a4.field_0 = float32((v7 + float64(a1.field_0)) * 0.5)
			v9 = float64(a3a[0].field_4 + a1.field_4)
		} else {
			a4.field_0 = float32((v7 + float64(a1.field_8)) * 0.5)
			v9 = float64(a3a[0].field_4 + a1.field_C)
		}
		a4.field_4 = float32(v9 * 0.5)
		return 1
	}
	a4.field_0 = float32(float64(a1.field_8+a1.field_0) * 0.5)
	a4.field_4 = float32(float64(a1.field_C+a1.field_4) * 0.5)
	return 1
}

func sub_551AE0(a1, a2, a3 int32) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	v3 := (*server.ElevatorUpdateData)(obj1.UpdateData)
	if memmap.Uint32(0x5D4594, 2491808) == 0 {
		sub_551BF0()
	}
	if a3 != 0 {
		v4 := uint32(obj2.TypeInd)
		if v4 != memmap.Uint32(0x5D4594, 2491792) && v4 != memmap.Uint32(0x5D4594, 2491796) &&
			v4 != memmap.Uint32(0x5D4594, 2491800) && v4 != memmap.Uint32(0x5D4594, 2491804) {
			v5 := float32(float64(obj2.ZVal) - float64(int32(v3.Field_4)))
			if float64(sub_419A10(v5)) > 10.0 {
				if float64(int32(v3.Field_4)) > float64(obj2.ZVal) {
					if uint32(AsObjectP(p2).Shape.Kind) == 2 {
						sub_54AD50(a2, a1, 0)
					} else if uint32(AsObjectP(p2).Shape.Kind) == 3 {
						sub_550F80((*float32)(p2), a1)
					}
				}
			} else if nox_xxx_map_57B850((*float2)(unsafe.Pointer(&obj1.NewPos)), (*float32)(unsafe.Pointer(&obj1.Shape)), (*float2)(unsafe.Pointer(&obj2.NewPos))) != 0 {
				AsObjectP(p2).ObjFlags = object.Flags((uint32(obj2.ObjFlags) & 0xFFFBFFFF) | 0x100000)
				v6 := float32(float64(int32(v3.Field_4)) + 4.0)
				nox_xxx_unitRaise_4E46F0((*nox_object_t)(p2), v6)
				AsObjectP(p2).Field27 = 0
			}
		}
	}
}

func sub_551C40(a1 *server.Object, a2 int32) {
	obj1 := a1
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	v3 := (*server.ElevatorUpdateData)(obj1.UpdateData)
	if memmap.Uint32(0x5D4594, 2491808) == 0 {
		sub_551BF0()
	}
	if v3.Target != nil {
		v4 := uint32(obj2.TypeInd)
		if v4 != memmap.Uint32(0x5D4594, 2491792) && v4 != memmap.Uint32(0x5D4594, 2491796) &&
			v4 != memmap.Uint32(0x5D4594, 2491800) && v4 != memmap.Uint32(0x5D4594, 2491804) {
			v5 := uint32(AsObjectP(p2).Shape.Kind)
			if v5 == 3 {
				if float64(a1.Shape.Box.W) < float64(AsObjectP(p2).Shape.Box.W) || float64(a1.Shape.Box.H) < float64(AsObjectP(p2).Shape.Box.H) {
					return
				}
			} else if v5 == 2 {
				v6 := float64(obj2.Shape.Circle.R + obj2.Shape.Circle.R)
				if v6 > float64(a1.Shape.Box.W) || v6 > float64(a1.Shape.Box.H) {
					return
				}
			}
			if nox_xxx_map_57B850((*float2)(unsafe.Pointer(&obj1.NewPos)), (*float32)(unsafe.Pointer(&obj1.Shape)), (*float2)(unsafe.Pointer(&obj2.NewPos))) != 0 {
				dest := v3.Target
				v10 := float32(int32((*server.ElevatorUpdateData)(dest.UpdateData).Field_4 - 64))
				v8 := float32(obj2.ZVal - v10)
				if float64(sub_419A10(v8)) > 10.0 {
					if float64(v10) <= -10.0 {
						AsObjectP(p2).ObjFlags = object.Flags(uint32(obj2.ObjFlags) | 0x40000)
						AsObjectP(p2).Pos39.X = math.Float32frombits(math.Float32bits(a1.NewPos.X))
						AsObjectP(p2).Pos39.Y = math.Float32frombits(math.Float32bits(a1.NewPos.Y))
						AsObjectP(p2).Field41 = math.Float32bits(dest.NewPos.X)
						AsObjectP(p2).Field42 = math.Float32bits(dest.NewPos.Y)
					}
				} else {
					v9 := float32(float64(v10) + 4.0)
					AsObjectP(p2).ObjFlags = object.Flags((uint32(obj2.ObjFlags) & 0xFFFBFFFF) | 0x100000)
					nox_xxx_unitRaise_4E46F0((*nox_object_t)(p2), v9)
					AsObjectP(p2).Field27 = 0
				}
			}
		}
	}
}
