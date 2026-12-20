package legacy

/*
#include "GAME4_1.h"
#include "GAME5.h"

extern uint32_t dword_5d4594_2491716;
extern uint32_t dword_587000_292488;
extern uint32_t dword_587000_292492;
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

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

//export nox_xxx_updateMonsterGenerator_54E930
func nox_xxx_updateMonsterGenerator_54E930(a1 *C.uint32_t) C.char {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	v1 := uint32(nox_game_getQuestStage_4E3CC0())
	v2 := (*monsterGeneratorUpdateData)(obj1.UpdateData)
	v3 := int(nox_xxx_getQuestStage_51A930())
	if C.dword_5d4594_2491716 == 0 {
		v14 := C.float(nox_xxx_gamedataGetFloat_419D40(internCStr("QuestHardcoreStage")))
		C.dword_5d4594_2491716 = C.uint32_t(nox_float2int(v14))
		v15 := C.float(nox_xxx_gamedataGetFloat_419D40(internCStr("QuestHardcoreSpawnRateIncrease")))
		*memmap.PtrUint32(0x5D4594, 2491720) = uint32(nox_float2int(v15))
		*memmap.PtrFloat32(0x5D4594, 2491744) = float32(nox_xxx_gamedataGetFloat_419D40(internCStr("QuestHardcoreSpawnCap")))
		v16 := C.float(nox_xxx_gamedataGetFloat_419D40(internCStr("SpawnRateHighValue")))
		*memmap.PtrUint32(0x5D4594, 2491724) = uint32(nox_float2int(v16))
		v17 := C.float(nox_xxx_gamedataGetFloat_419D40(internCStr("SpawnRateNormalValue")))
		*memmap.PtrUint32(0x5D4594, 2491728) = uint32(nox_float2int(v17))
		v18 := C.float(nox_xxx_gamedataGetFloat_419D40(internCStr("SpawnRateLowValue")))
		*memmap.PtrUint32(0x5D4594, 2491732) = uint32(nox_float2int(v18))
		v19 := C.float(nox_xxx_gamedataGetFloat_419D40(internCStr("SpawnRateVeryLowValue")))
		*memmap.PtrUint32(0x5D4594, 2491736) = uint32(nox_float2int(v19))
		v20 := C.float(nox_xxx_gamedataGetFloat_419D40(internCStr("SpawnRateVeryVeryLowValue")))
		*memmap.PtrUint32(0x5D4594, 2491740) = uint32(nox_float2int(v20))
	}
	v4 := AsObjectP(p1).Field5
	if v4&0x800 == 0 {
		v4 = uint32(obj1.ObjFlags)
		if v4&0x1000000 != 0 {
			if v4&0x8020 == 0 {
				nox_xxx_unitNeedSync_4E44F0((*C.nox_object_t)(p1))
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
				if int32(v1) >= int32(C.dword_5d4594_2491716) {
					v6 := memmap.Uint32(0x5D4594, 2491720) * (v1 - uint32(C.dword_5d4594_2491716) + 1)
					var v7 uint32
					if v6 > v4 {
						v7 = 0
					} else {
						v7 = v4 - v6
					}
					v8 := float64(v4)
					if float64(v7)/v8 < float64(memmap.Float32(0x5D4594, 2491744)) {
						v21 := C.float(v8 * float64(memmap.Float32(0x5D4594, 2491744)))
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
							v12 := C.int(v2.Monsters[v3][nox_common_randomInt_415FA0(0, v9-1)])
							var a2 C.float2
							v4 = uint32(nox_xxx_mobGeneratorPick_54EBA0(a1, &a2, v12))
							if v4 == 1 {
								res := C.nox_xxx_mobGeneratorSpawn_54F070(C.int(uintptr(p1)), C.int(uintptr(unsafe.Pointer(&a2))), v12)
								v4 = uint32(uintptr(unsafe.Pointer(res))) & 0xFF
								v2.LastFrame = gameFrame()
							}
						}
					}
				}
			}
		}
	}
	return C.char(int8(v4))
}

//export nox_xxx_mobGeneratorPick_54EBA0
func nox_xxx_mobGeneratorPick_54EBA0(a1 *C.uint32_t, a2 *C.float2, a4 C.int) C.int {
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
		if uint32(math.Float32frombits(uint32(AsObjectP(p3).ObjFlags)))&0x8020 == 0 {
			v5 := unsafe.Pointer(asPlayerUpdate(v4).Player)
			if uint8(AsPlayerP(v5).Field3680)&1 == 0 {
				v6 := v16.Flags
				if v6&1 != 0 {
					if float64(nox_xxx_calcDistance_4E6C00((*nox_object_t)(p1), v3)) <= 300.0 {
						return nox_xxx_mgenSetCreaturePos_54ED50(C.int(uintptr(p1)), a2, 0, a4)
					}
				} else {
					if v6&2 == 0 {
						return 0
					}
					w := int32(AsPlayerP(v5).Field10)
					h := int32(AsPlayerP(v5).Field12)
					v14 := float32(math.Sqrt(float64(h*h + w*w)))
					if float64(nox_xxx_calcDistance_4E6C00((*nox_object_t)(p1), v3)) <= float64(v14) {
						var a1a C.float4
						a1a.field_0 = C.float(obj1.PosVec.X)
						a1a.field_4 = C.float(obj1.PosVec.Y)
						a1a.field_8 = C.float(AsObjectP(p3).PosVec.X)
						a1a.field_C = C.float(AsObjectP(p3).PosVec.Y)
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
	return nox_xxx_mgenSetCreaturePos_54ED50(C.int(uintptr(p1)), a2, C.int(uintptr(unsafe.Pointer(v11.PlayerUnit))), a4)
}

//export nox_xxx_mgenSetCreaturePos_54ED50
func nox_xxx_mgenSetCreaturePos_54ED50(a1 C.int, a2 *C.float2, a3, a4 C.int) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	p3 := intPtr(a3)
	obj4 := AsObjectP(intPtr(a4))
	var a1a C.float2
	var v10 C.float4
	if (*monsterGeneratorUpdateData)(obj1.UpdateData).Flags&2 != 0 && a3 != 0 {
		a1a.field_0 = C.float(AsObjectP(p3).PosVec.X - obj1.PosVec.X)
		a1a.field_4 = C.float(AsObjectP(p3).PosVec.Y - obj1.PosVec.Y)
		if a1a.field_0 == 0.0 {
			a1a.field_0 = C.float(float64(a1a.field_0) + 1.0)
		}
		if a1a.field_4 == 0.0 {
			a1a.field_4 = C.float(float64(a1a.field_4) + 1.0)
		}
		nox_xxx_utilNormalizeVector_509F20(&a1a)
		a1a.field_0 = C.float(float64(a1a.field_0)*45.0 + float64(obj1.PosVec.X))
		a1a.field_4 = C.float(float64(a1a.field_4)*45.0 + float64(obj1.PosVec.Y))
		if sub_54EF00(&a1a.field_0) == 0 {
			v10.field_8 = a1a.field_0
			v10.field_0 = C.float(obj1.PosVec.X)
			v4 := uint32(obj4.ObjFlags)
			v10.field_C = a1a.field_4
			v5 := C.char(1)
			v10.field_4 = C.float(obj1.PosVec.Y)
			if v4&0x4000 != 0 {
				v5 = 5
			}
			if nox_xxx_mapTraceRay_535250(&v10, nil, nil, v5) != 0 && nox_xxx_mapTileAllowTeleport_411A90(&a1a) == 0 {
				v6 := a1a.field_4
				a2.field_0 = a1a.field_0
				a2.field_4 = v6
				a1a.field_0 = C.float(AsObjectP(p3).PosVec.X - float32(a1a.field_0))
				a1a.field_4 = C.float(AsObjectP(p3).PosVec.Y - float32(a1a.field_4))
				v7 := uint16(C.nox_xxx_math_509ED0(&a1a))
				obj4.Direction1 = server.Dir16(v7)
				obj4.Direction2 = server.Dir16(v7)
				return 1
			}
		}
	}
	if sub_54EF90(45.0, a1+56, C.int(uintptr(unsafe.Pointer(a2))), a4) == 1 {
		if a3 == 0 {
			return 1
		}
		v10.field_0 = C.float(AsObjectP(p3).PosVec.X - obj1.PosVec.X)
		v10.field_4 = C.float(AsObjectP(p3).PosVec.Y - obj1.PosVec.Y)
		v7 := uint16(C.nox_xxx_math_509ED0((*C.float2)(unsafe.Pointer(&v10))))
		obj4.Direction1 = server.Dir16(v7)
		obj4.Direction2 = server.Dir16(v7)
		return 1
	}
	return 0
}

//export nox_xxx_unitUpdateMover_54F740
func nox_xxx_unitUpdateMover_54F740(a1 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	o1 := (*nox_object_t)(p1)
	v2 := obj1.UpdateData
	if (*server.MoverUpdateData)(v2).Field_8 == 0 {
		nox_xxx_unitRemoveFromUpdatable_4DA920(o1)
		return
	}
	if uint32(uintptr(unsafe.Pointer((*server.MoverUpdateData)(v2).Field_7))) == 0 {
		v3 := uint32(nox_xxx_netGetUnitByExtent_4ED020(C.int((*server.MoverUpdateData)(v2).Field_8)))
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
				nox_xxx_unitMove_4E7010(o1, (*C.float2)(unsafe.Pointer(&AsObjectP(unsafe.Pointer((*server.MoverUpdateData)(v2).Field_7)).PosVec)))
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
						nox_xxx_unitMove_4E7010((*nox_object_t)(v4), &(*C.nox_waypoint_t)(v9).pos)
					}
				}
			}
			if (*server.MoverUpdateData)(v2).Field_0 == 1 {
				nox_xxx_unitMove_4E7010((*nox_object_t)(unsafe.Pointer((*server.MoverUpdateData)(v2).Field_7)), (*C.float2)(unsafe.Pointer(&obj1.PosVec)))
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
			nox_xxx_unitMove_4E7010(o1, (*C.float2)(unsafe.Pointer(&AsObjectP(v4).PosVec)))
			(*server.MoverUpdateData)(v2).Field_0 = 1
		}
	case 3:
		nox_xxx_unitRemoveFromUpdatable_4DA920(o1)
	}
}

//export sub_54FFC0
func sub_54FFC0(a1 *C.int2, a2 C.int) C.int {
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	a4 := C.int(0)
	a5 := C.int(0)
	v16 := C.int(0)
	v3 := uint32(obj2.ObjFlags)
	v13 := C.char(0)
	if v3&0x4000 == 0 || uint32(AsObjectP(p2).Shape.Kind) != 2 || float64(obj2.Shape.Circle.R) > 9.0 {
		v13 = 64
	}
	v4 := int(uint8(sub_57B500(int(a1.field_0), int(a1.field_4), v13)))
	if v4 == 255 {
		return 0
	}
	v6 := int(a1.field_0)
	v7 := int(a1.field_4)
	var a1a, a7 C.float2
	a1a.field_0 = C.float(float64(23 * v6))
	v8 := uint8(table_313272[v4].f0)
	a1a.field_4 = C.float(float64(23 * v7))
	if v8 != 0 {
		if memmap.Uint8(0x587000, uintptr(292496+v4))&2 != 0 && sub_57B500(v6-1, v7-1, v13) == -1 {
			a4 = 1
		}
		if memmap.Uint8(0x587000, uintptr(292496+v4))&4 != 0 && sub_57B500(int(a1.field_0)+1, int(a1.field_4)+1, v13) == -1 {
			a5 = 1
		}
		var v9 C.int
		if v4 == 7 || v4 == 10 {
			a5 = 1
			v9 = sub_550280(C.int(uintptr(unsafe.Pointer(&a1a))), C.float(table_313272[v4].f4), C.float(table_313272[v4].f8), a4, a5, a2+64, C.int(uintptr(unsafe.Pointer(&a7))))
		} else if v4 == 8 || v4 == 9 {
			a4 = 1
			v9 = sub_550280(C.int(uintptr(unsafe.Pointer(&a1a))), C.float(table_313272[v4].f4), C.float(table_313272[v4].f8), 1, a5, a2+64, C.int(uintptr(unsafe.Pointer(&a7))))
		} else {
			v9 = sub_550280(C.int(uintptr(unsafe.Pointer(&a1a))), C.float(table_313272[v4].f4), C.float(table_313272[v4].f8), a4, a5, a2+64, C.int(uintptr(unsafe.Pointer(&a7))))
		}
		if v9 != 0 {
			if byte(obj2.ObjClass)&4 != 0 {
				if v10 := obj2.UpdateData; v10 != nil {
					asPlayerUpdate(v10).Field74 = uint32(uintptr(nox_server_getWallAtGrid_410580(int(a1.field_0), int(a1.field_4))))
				}
			}
			if sub_550380(C.int(v4), a2, &a7) != 0 {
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
		var v11 C.int
		if v4 == 7 || v4 == 8 {
			a4 = 1
			v11 = sub_5502F0(&a1a, C.float(table_313272[v4].f16), C.float(table_313272[v4].f20), a4, a5, (*C.float2)(unsafe.Pointer(&obj2.NewPos)), &a7)
		} else if v4 == 9 || v4 == 10 {
			v11 = sub_5502F0(&a1a, C.float(table_313272[v4].f16), C.float(table_313272[v4].f20), a4, 1, (*C.float2)(unsafe.Pointer(&obj2.NewPos)), &a7)
		} else {
			v11 = sub_5502F0(&a1a, C.float(table_313272[v4].f16), C.float(table_313272[v4].f20), a4, a5, (*C.float2)(unsafe.Pointer(&obj2.NewPos)), &a7)
		}
		if v11 != 0 {
			if byte(obj2.ObjClass)&4 != 0 {
				if v12 := obj2.UpdateData; v12 != nil {
					asPlayerUpdate(v12).Field74 = uint32(uintptr(nox_server_getWallAtGrid_410580(int(a1.field_0), int(a1.field_4))))
				}
			}
			if sub_550380(C.int(v4), a2, &a7) != 0 {
				v16 = 1
			}
		}
	}
	return v16
}

//export sub_550580
func sub_550580(a1 *C.int2, a2 *C.float) C.int {
	p2 := unsafe.Pointer(a2)
	obj2 := AsObjectP(p2)
	v2 := C.int(0)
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
	var a1a, a2a, a3, a5 C.float2
	var a4 C.float4
	a1a.field_0 = C.float(float64(obj2.NewPos.Y+obj2.NewPos.X) * 0.70710677)
	a1a.field_4 = C.float(float64(obj2.NewPos.Y-obj2.NewPos.X) * 0.70710677)
	a3.field_0 = C.float(float64(obj2.PrevPos.Y+obj2.PrevPos.X) * 0.70710677)
	a3.field_4 = C.float(float64(obj2.PrevPos.Y-obj2.PrevPos.X) * 0.70710677)
	v8 := float64(AsObjectP(p2).Shape.Box.W) * 0.5
	a4.field_0 = C.float(float64(a1a.field_0) - v8)
	v16 := float32(float64(AsObjectP(p2).Shape.Box.H) * 0.5)
	a4.field_4 = a1a.field_4 - C.float(v16)
	a4.field_8 = C.float(v8 + float64(a1a.field_0))
	a4.field_C = C.float(v16) + a1a.field_4
	a2a.field_0 = C.float((v6 + v5) * 0.70710677)
	a2a.field_4 = C.float((v6 - v5) * 0.70710677)
	v9 := uint8(C.sub_550CB0(&a1a, &a2a))
	if v7.HasA != 0 {
		if v9&v7.MaskA == 0 {
			a5.field_0 = C.float(float64(a2a.field_0) + 16.263456)
			v10 := float64(a2a.field_4) - 16.263456
			a5.field_4 = C.float(v10)
			a5.field_4 = C.float(v10 + float64(v7.OffA))
			if C.sub_550A10(C.int(uintptr(p2)), &a1a, &a3, &a4, &a5, C.float(v7.LenA)) != 0 {
				v2 = 1
			}
		}
	}
	if v7.HasB != 0 && v9&v7.MaskB == 0 {
		a5 = a2a
		a5.field_0 = a2a.field_0 + C.float(v7.OffB)
		if C.sub_550760(C.int(uintptr(p2)), &a1a, &a3, &a4, &a5, C.float(v7.LenB)) != 0 {
			v2 = 1
		}
	}
	return v2
}

//export nox_xxx_collisionCheckCircleCircle_550D00
func nox_xxx_collisionCheckCircleCircle_550D00(a1, a2 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	var v18 C.float2
	v18.field_0 = C.float(obj2.NewPos.X - obj1.NewPos.X)
	v18.field_4 = C.float(obj2.NewPos.Y - obj1.NewPos.Y)
	if v18.field_0 == 0.0 && v18.field_4 == 0.0 {
		v4 := uintptr(nox_common_randomInt_415FA0(0, 3))
		v18.field_0 = C.float(memmap.Float32(0x587000, 292784+8*v4))
		v18.field_4 = C.float(memmap.Float32(0x587000, 292788+8*v4))
	}
	v5 := math.Sqrt(float64(v18.field_4*v18.field_4 + v18.field_0*v18.field_0))
	v22 := float32(v5)
	if v5 == 0.0 {
		v22 = 0.0099999998
	}
	v6 := float64(obj1.Shape.Circle.R + obj2.Shape.Circle.R - v22)
	v20 := float32(v6)
	if v6 > 0.0 {
		v7 := 1
		var a1a C.float4
		rayOK := true
		if uint32(obj1.ObjClass)&0x2204 != 0 && uint32(obj2.ObjClass)&0x2204 != 0 {
			a1a.field_0 = C.float(obj1.PosVec.X)
			a1a.field_4 = C.float(obj1.PosVec.Y)
			a1a.field_8 = C.float(obj2.PosVec.X)
			a1a.field_C = C.float(obj2.PosVec.Y)
			rayOK = nox_xxx_mapTraceRay_535250(&a1a, nil, nil, 0) != 0
		}
		if rayOK {
			nox_xxx_collSysAddCollision_548630(a2, C.uint(a1), &v18)
			if byte(obj1.ObjFlags)&8 == 8 || byte(obj2.ObjFlags)&8 == 8 {
				v7 = 0
			}
			if (byte(obj1.ObjClass)&6 == 0 || uint32(obj2.ObjFlags)&0x2000 != 0x2000) && v7 != 0 {
				a1a.field_0 = v18.field_0 / C.float(v22)
				a1a.field_4 = v18.field_4 / C.float(v22)
				v15 := obj1.VelVec.X - obj2.VelVec.X
				v17 := obj1.VelVec.Y - obj2.VelVec.Y
				v23 := float32(nox_xxx_objectGetMass_4E4A70(a1))
				var v11 float64
				if float64(nox_xxx_objectGetMass_4E4A70(a2)) <= float64(v23) {
					v11 = float64(nox_xxx_objectGetMass_4E4A70(a2))
				} else {
					v11 = float64(nox_xxx_objectGetMass_4E4A70(a1))
				}
				v12 := float64(math.Float32frombits(uint32(C.dword_587000_292488)) * v20)
				v21 := float32(-(v12 * float64(a1a.field_0)))
				v24 := float32(-(v12 * float64(a1a.field_4)))
				if byte(obj1.ObjClass)&6 == 0 || byte(obj2.ObjClass)&6 == 0 {
					v13 := float64(-a1a.field_4)
					v14 := v13*float64(v15) + float64(v17)*float64(a1a.field_0)
					v16 := float32(v14)
					v21 = float32(float64(v21) - v14*v13*v11*0.69999999)
					v24 = float32(float64(v24) - float64(v16)*v11*float64(a1a.field_0)*0.69999999)
				}
				sub_548600((*nox_object_t)(p1), C.float(v21), C.float(v24))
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

//export sub_550F80
func sub_550F80(a1 *C.float, a2 C.int) {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	v3 := 1
	v17 := float32(float64(obj1.NewPos.X+obj1.NewPos.Y) * 0.70710677)
	v18 := float32(float64(obj1.NewPos.Y-obj1.NewPos.X) * 0.70710677)
	v19 := float32(float64(obj2.NewPos.X+obj2.NewPos.Y) * 0.70710677)
	v20 := float32(float64(obj2.NewPos.Y-obj2.NewPos.X) * 0.70710677)
	v4 := float64(AsObjectP(p1).Shape.Box.W) * 0.5
	v21 := float32(float64(v17) - v4)
	v29 := float32(float64(AsObjectP(p1).Shape.Box.H) * 0.5)
	v22 := v18 - v29
	v23 := float32(v4 + float64(v17))
	v24 := v29 + v18
	v5 := float64(AsObjectP(p2).Shape.Box.W) * 0.5
	v25 := float32(float64(v19) - v5)
	v30 := float32(float64(AsObjectP(p2).Shape.Box.H) * 0.5)
	v26 := v20 - v30
	v27 := float32(v5 + float64(v19))
	v28 := v30 + v20
	if float64(v21) <= float64(v27) && float64(v22) <= float64(v28) && float64(v23) >= float64(v25) && float64(v24) >= float64(v26) {
		var v16 C.float2
		v16.field_0 = C.float(obj2.NewPos.X - obj1.NewPos.X)
		v16.field_4 = C.float(obj2.NewPos.Y - obj1.NewPos.Y)
		nox_xxx_collSysAddCollision_548630(a2, C.uint(uintptr(p1)), &v16)
		if uint8(int32(math.Float32frombits(uint32(obj1.ObjFlags))))&8 == 8 || byte(obj2.ObjFlags)&8 == 8 {
			v3 = 0
		}
		if uint8(int32(math.Float32frombits(uint32(obj1.ObjClass))))&6 == 0 || uint32(obj2.ObjFlags)&0x2000 == 0 {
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
				v16.field_0 = C.float(v8 - v7)
				v16.field_4 = C.float(v10 - v9)
				var v11 float64
				if float64(v16.field_0) >= float64(v16.field_4) {
					if float64(v18) >= float64(v20) {
						v20 = float32(v16.field_4)
					} else {
						v20 = -float32(v16.field_4)
					}
					v11 = 0.0
				} else {
					v11 = float64(v16.field_0)
					if float64(v17) < float64(v19) {
						v11 = -v11
					}
					v20 = 0.0
				}
				v12 := math.Float32frombits(uint32(C.dword_587000_292488))
				v13 := v11 * float64(v12)
				v14 := math.Float32frombits(uint32(C.dword_587000_292488))
				v15 := float64(v20 * v14)
				v19 = float32((v13 - v15) * 0.70710677)
				v20 = float32((v15 + v13) * 0.70710677)
				sub_548600((*nox_object_t)(p1), C.float(v19), C.float(v20))
			}
		}
		if uint32(int32(math.Float32frombits(uint32(obj1.ObjFlags))))&0x8000000 != 0 {
			nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p1))
			AsObjectP(p1).ObjFlags = object.Flags(uint32(obj1.ObjFlags) & 0xF7FFFFFF)
		}
		if uint32(obj2.ObjFlags)&0x8000000 != 0 {
			nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p2))
			AsObjectP(p2).ObjFlags = object.Flags(uint32(obj2.ObjFlags) & 0xF7FFFFFF)
		}
	}
}

//export sub_551250
func sub_551250(a1 C.uint, a2 *C.float, a3 C.int) {
	v3 := uint32(a1)
	p1 := u32Ptr(v3)
	obj1 := AsObjectP(p1)
	p2 := unsafe.Pointer(a2)
	obj2 := AsObjectP(p2)
	v5 := obj1.UpdateData
	v6 := float64(obj1.NewPos.Y+obj1.NewPos.X) * 0.70710677
	var v29 C.float2
	v29.field_4 = C.float(float64(obj1.NewPos.Y-obj1.NewPos.X) * 0.70710677)
	v7 := float64(obj2.NewPos.Y + obj2.NewPos.X)
	var a1a, a2a, a3a, v37 C.float4
	a1a.field_4 = v29.field_4
	v30 := float32(v7 * 0.70710677)
	v31 := float32(float64(obj2.NewPos.Y-obj2.NewPos.X) * 0.70710677)
	v8 := float64(AsObjectP(p2).Shape.Box.W) * 0.5
	a3a.field_0 = C.float(float64(v30) - v8)
	v38 := float32(float64(AsObjectP(p2).Shape.Box.H) * 0.5)
	a3a.field_4 = C.float(v31 - v38)
	a3a.field_8 = C.float(v8 + float64(v30))
	a3a.field_C = C.float(v38 + v31)
	a1a.field_0 = C.float(v6)
	v9 := int(int16((*server.DoorUpdateData)(v5).Direction)) + 128
	if v9 >= 256 {
		v9 = int(int16((*server.DoorUpdateData)(v5).Direction)) - 128
	}
	a1a.field_8 = C.float(float64(memmap.Float32(0x587000, uintptr(194136+8*v9)))*32.0 + v6)
	a1a.field_C = C.float(float64(memmap.Float32(0x587000, uintptr(194140+8*v9)))*32.0 + float64(v29.field_4))
	if v6 >= float64(a1a.field_8) {
		a2a.field_8 = C.float(v6)
		a2a.field_0 = a1a.field_8
	} else {
		a2a.field_0 = C.float(v6)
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
		var a4 C.float2
		if sub_551960(&a1a, &a2a, &a3a, &a4) != 0 {
			v10 := float64(v30 - float32(a4.field_0))
			v11 := float64(v31 - float32(a4.field_4))
			v29.field_4 = C.float(v11)
			v12 := math.Sqrt(v11*float64(v29.field_4) + v10*v10)
			v39 := float32(v12)
			if v12 != 0.0 {
				v37.field_0 = C.float(v30)
				v37.field_4 = C.float(v31)
				v37.field_8 = a4.field_0
				v37.field_C = a4.field_4
				v29.field_0 = C.float(v10 / float64(v39))
				v29.field_4 = v29.field_4 / C.float(v39)
				var v33 C.float2
				if C.sub_5516A0(&v37, &a3a, &v33, 1, 1) == 1 {
					dy := float64(v33.field_4) - float64(v31)
					dx := float64(v33.field_0) - float64(v30)
					v13 := math.Sqrt(dy*dy + dx*dx)
					if v13 != 0.0 {
						v14 := float64(v29.field_0-v29.field_4) * 0.70710677
						v29.field_4 = C.float(float64(v29.field_4+v29.field_0) * 0.70710677)
						v29.field_0 = C.float(v14)
						v15 := v13 - float64(v39)
						v40 := float32(v15)
						if v15 > 0.0 {
							nox_xxx_collSysAddCollision_548630(C.int(uintptr(p2)), a1, &v29)
							(*server.DoorUpdateData)(v5).Field44 = gameFrame()
							if a3 == 1 {
								v41 := -(float32(v29.field_4) * obj2.VelVec.Y) - float32(v29.field_0)*obj2.VelVec.X
								v16 := float64(nox_xxx_objectGetMass_4E4A70(C.int(uintptr(p2))))
								v17 := math.Float32frombits(uint32(C.dword_587000_292492))
								v18 := math.Sqrt(v16 * float64(v17) * 4.0)
								v19 := math.Float32frombits(uint32(C.dword_587000_292492))
								v20 := v18*float64(v41)*0.25 + float64(v40*v19)
								v28 := float32(v20 * float64(v29.field_4))
								v27 := float32(v20 * float64(v29.field_0))
								sub_548600((*nox_object_t)(p2), C.float(v27), C.float(v28))
							}
							v21 := uint32(obj2.ObjFlags)
							if v21&0x8000000 != 0 {
								if v21&8 == 0 {
									nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p2))
								}
								AsObjectP(p2).ObjFlags = object.Flags(uint32(obj2.ObjFlags) & 0xF7FFFFFF)
							}
							nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p1))
							if nox_xxx_servObjectHasTeam_419130(C.int(v3+48)) == 0 ||
								(*server.DoorUpdateData)(v5).Angle != (*server.DoorUpdateData)(v5).TargetAngle ||
								nox_xxx_servCompareTeams_419150(C.int(v3+48), C.int(uintptr(p2)+48)) != 0 {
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
										sub_548830(C.int(uintptr(v5)))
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

//export sub_551960
func sub_551960(a1, a2, a3 *C.float4, a4 *C.float2) C.int {
	if float64(a2.field_0) < float64(a3.field_0) || float64(a2.field_8) > float64(a3.field_8) ||
		float64(a2.field_4) < float64(a3.field_4) || float64(a2.field_C) > float64(a3.field_C) {
		var a3a [2]C.float2
		v5 := int(C.sub_5516A0(a1, a3, &a3a[0], 2, 0)) - 1
		if v5 != 0 {
			if v5 == 1 {
				a4.field_0 = C.float(float64(a3a[1].field_0+a3a[0].field_0) * 0.5)
				a4.field_4 = C.float(float64(a3a[1].field_4+a3a[0].field_4) * 0.5)
				return 1
			}
			return 0
		}
		v6 := sub_551A90((*C.float2)(unsafe.Pointer(a1)), a3)
		v7 := float64(a3a[0].field_0)
		var v9 float64
		if v6 != 0 {
			a4.field_0 = C.float((v7 + float64(a1.field_0)) * 0.5)
			v9 = float64(a3a[0].field_4 + a1.field_4)
		} else {
			a4.field_0 = C.float((v7 + float64(a1.field_8)) * 0.5)
			v9 = float64(a3a[0].field_4 + a1.field_C)
		}
		a4.field_4 = C.float(v9 * 0.5)
		return 1
	}
	a4.field_0 = C.float(float64(a1.field_8+a1.field_0) * 0.5)
	a4.field_4 = C.float(float64(a1.field_C+a1.field_4) * 0.5)
	return 1
}

//export sub_551AE0
func sub_551AE0(a1, a2, a3 C.int) {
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
			v5 := C.float(float64(obj2.ZVal) - float64(int32(v3.Field_4)))
			if float64(sub_419A10(v5)) > 10.0 {
				if float64(int32(v3.Field_4)) > float64(obj2.ZVal) {
					if uint32(AsObjectP(p2).Shape.Kind) == 2 {
						sub_54AD50(a2, a1, 0)
					} else if uint32(AsObjectP(p2).Shape.Kind) == 3 {
						sub_550F80((*C.float)(p2), a1)
					}
				}
			} else if nox_xxx_map_57B850((*C.float2)(unsafe.Pointer(&obj1.NewPos)), (*C.float)(unsafe.Pointer(&obj1.Shape)), (*C.float2)(unsafe.Pointer(&obj2.NewPos))) != 0 {
				AsObjectP(p2).ObjFlags = object.Flags((uint32(obj2.ObjFlags) & 0xFFFBFFFF) | 0x100000)
				v6 := C.float(float64(int32(v3.Field_4)) + 4.0)
				nox_xxx_unitRaise_4E46F0((*nox_object_t)(p2), v6)
				AsObjectP(p2).Field27 = 0
			}
		}
	}
}

//export sub_551C40
func sub_551C40(a1, a2 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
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
				if float64(AsObjectP(p1).Shape.Box.W) < float64(AsObjectP(p2).Shape.Box.W) || float64(AsObjectP(p1).Shape.Box.H) < float64(AsObjectP(p2).Shape.Box.H) {
					return
				}
			} else if v5 == 2 {
				v6 := float64(obj2.Shape.Circle.R + obj2.Shape.Circle.R)
				if v6 > float64(AsObjectP(p1).Shape.Box.W) || v6 > float64(AsObjectP(p1).Shape.Box.H) {
					return
				}
			}
			if nox_xxx_map_57B850((*C.float2)(unsafe.Pointer(&obj1.NewPos)), (*C.float)(unsafe.Pointer(&obj1.Shape)), (*C.float2)(unsafe.Pointer(&obj2.NewPos))) != 0 {
				dest := v3.Target
				v10 := float32(int32((*server.ElevatorUpdateData)(dest.UpdateData).Field_4 - 64))
				v8 := C.float(obj2.ZVal - v10)
				if float64(sub_419A10(v8)) > 10.0 {
					if float64(v10) <= -10.0 {
						AsObjectP(p2).ObjFlags = object.Flags(uint32(obj2.ObjFlags) | 0x40000)
						AsObjectP(p2).Pos39.X = math.Float32frombits(math.Float32bits(AsObjectP(p1).NewPos.X))
						AsObjectP(p2).Pos39.Y = math.Float32frombits(math.Float32bits(AsObjectP(p1).NewPos.Y))
						AsObjectP(p2).Field41 = math.Float32bits(dest.NewPos.X)
						AsObjectP(p2).Field42 = math.Float32bits(dest.NewPos.Y)
					}
				} else {
					v9 := C.float(float64(v10) + 4.0)
					AsObjectP(p2).ObjFlags = object.Flags((uint32(obj2.ObjFlags) & 0xFFFBFFFF) | 0x100000)
					nox_xxx_unitRaise_4E46F0((*nox_object_t)(p2), v9)
					AsObjectP(p2).Field27 = 0
				}
			}
		}
	}
}
