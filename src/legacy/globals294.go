package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "common__magic__speltree.h"

extern uint32_t dword_5d4594_1599688;
extern uint32_t dword_5d4594_2386212;
extern uint32_t dword_5d4594_2386224;
extern uint32_t dword_5d4594_2386228;
extern void* nox_alloc_monsterList_2386220;
extern void* nox_alloc_tradeItems_2386496;


static void c294_getUnitsInRect_50DFB0(float4* rect, void* data) {
	nox_xxx_getUnitsInRect_517C10(rect, (void (*)(nox_object_t*, void*))sub_50DFB0, data);
}

static uint32_t c294_fn_XFerSpellReward() {
	return (uint32_t)(uintptr_t)&nox_xxx_XFerSpellReward_4F5F30;
}

static uint32_t c294_fn_XFerAbilityReward() {
	return (uint32_t)(uintptr_t)&nox_xxx_XFerAbilityReward_4F6240;
}

static uint32_t c294_fn_XFerFieldGuide() {
	return (uint32_t)(uintptr_t)&nox_xxx_XFerFieldGuide_4F6390;
}

static uint8_t c294_playerClass(nox_playerInfo* pl) {
	return pl->info.playerClass;
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type u32Pair294 struct {
	A, B uint32
}

//export sub_509C30
func sub_509C30(pl *C.nox_playerInfo) {
	if C.dword_5d4594_1599688 == 0 {
		C.nox_common_list_clear_425760((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1599676)))
		C.dword_5d4594_1599688 = 1
	}
	v1 := nativeAlloc[C.nox_playerName_list_item_t]()
	v1.field_24 = pl.field_2068
	C.strcpy(&v1.name[0], &pl.field_2096[0])
	v1.playerClass = C.c294_playerClass(pl)
	C.sub_4257F0((*C.int)(memmap.PtrOff(0x5D4594, 1599676)), (*C.uint32_t)(unsafe.Pointer(v1)))
}

//export nox_xxx_math_509ED0
func nox_xxx_math_509ED0(a1 *C.float2) C.int {
	v2 := C.float((math.Atan2(float64(a1.field_4), float64(a1.field_0))+6.2831855)*40.743664 + 0.5)
	result := int32(C.nox_float2int(v2))
	if result < 0 {
		result += int32((uint32(255-result) >> 8) << 8)
	}
	if result >= 256 {
		result += -256 * int32(uint32(result)>>8)
	}
	return C.int(result)
}

//export nox_xxx_monsterCallDieFn_50A3D0
func nox_xxx_monsterCallDieFn_50A3D0(a1 *C.uint32_t) C.int {
	p1 := unsafe.Pointer(a1)
	v1 := AsObjectP(p1).UpdateData
	if C.nox_common_gameFlags_check_40A5C0(4096) {
		C.sub_50E1E0(C.int(uintptr(p1)))
	}
	for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
		if unsafe.Pointer(C.nox_xxx_playerGetPossess_4DDF30(i)) == p1 {
			C.nox_xxx_playerObserveClear_4DDEF0(i)
		}
	}
	C.nox_xxx_monsterClearActionStack_50A3A0((*C.nox_object_t)(p1))
	nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 31, internCStr("GAME4_1.c"), 117)
	nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 30, internCStr("GAME4_1.c"), 118)
	result := C.nox_xxx_unitIsZombie_534A40(C.int(uintptr(p1)))
	if result == 0 {
		AsObjectP(p1).ObjFlags = object.Flags(uint32(AsObjectP(p1).ObjFlags) &^ uint32(0x80))
		C.nox_xxx_action_4DA9F0((*C.nox_object_t)(p1))
		C.nox_xxx_unitClearBuffs_4FF580((*C.nox_object_t)(p1))
		doDecay := false
		var v5 int
		if int8(asMonsterUpdate(v1).StatusFlags) < 0 {
			v5 = nox_common_randomInt_415FA0(10, 20)
			doDecay = true
		} else if C.nox_common_gameFlags_check_40A5C0(4096) {
			v5 = nox_common_randomInt_415FA0(5, 8)
			doDecay = true
		}
		if doDecay {
			C.nox_xxx_unitSetDecayTime_511660((*C.nox_object_t)(p1), C.int(uint32(C.gameFPS())*uint32(v5)))
		}
		v6 := unsafe.Pointer(AsObjectP(p1).ObjOwner)
		if v6 != nil && uint8(AsObjectP(v6).ObjClass)&4 != 0 {
			v8 := AsObjectP(v6).UpdateData
			AsObjectP(p1).ObjSubClass = object.SubClass(uint32(AsObjectP(p1).ObjSubClass) &^ uint32(0x80))
			plInd := C.int(asPlayerUpdate(v8).Player.PlayerInd)
			C.nox_xxx_netFxShield_0_4D9200(plInd, C.int(uintptr(p1)))
			C.nox_xxx_netUnmarkMinimapObj_417300(plInd, (*C.nox_object_t)(p1), 1)
		}
		AsObjectP(p1).ObjSubClass = object.SubClass(uint32(AsObjectP(p1).ObjSubClass) &^ uint32(0x100))
		C.nox_xxx_unitTransferSlaves_4EC4B0((*C.nox_object_t)(p1))
		C.nox_xxx_unitClearOwner_4EC300((*C.nox_object_t)(p1))
		if uint32(AsObjectP(p1).ObjSubClass)&0x2000 == 0 {
			C.nox_xxx_dropAllItems_4EDA40(a1)
		}
		if !C.nox_common_gameFlags_check_40A5C0(2048) && asMonsterUpdate(v1).Field547 == 2 && asMonsterUpdate(v1).Field546 == 2 {
			if unsafe.Pointer(AsObjectP(p1).Obj130) != nil {
				v11 := unsafe.Pointer(C.nox_xxx_findParentChainPlayer_4EC580((*C.nox_object_t)(unsafe.Pointer(AsObjectP(p1).Obj130))))
				if uint8(AsObjectP(v11).ObjClass)&4 != 0 {
					C.sub_4FC0B0((*C.nox_object_t)(v11), 1)
				}
			}
		}
		if C.nox_common_gameFlags_check_40A5C0(4096) {
			result = 1
			v12 := unsafe.Pointer(AsObjectP(p1).Obj130)
			if v12 != nil {
				pRes := unsafe.Pointer(C.nox_xxx_findParentChainPlayer_4EC580((*C.nox_object_t)(v12)))
				result = C.int(uintptr(pRes))
				if uint8(AsObjectP(pRes).ObjClass)&4 != 0 {
					result = C.sub_4D6170(result)
				}
			}
		} else {
			result = 0
		}
	}
	return result
}

//export sub_50D2A0
func sub_50D2A0(a1, a2 C.int) C.int {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	mud := asMonsterUpdate(AsObjectP(p1).UpdateData)
	pair := (*u32Pair294)(p2)
	mud.Field92 = pair.A
	mud.Field93 = pair.B
	result := C.sub_547F20(a1, (*C.float)(p2))
	mud.Field74 = uint32(result)
	mud.Field91 = 0
	return result
}

//export sub_50D2E0
func sub_50D2E0(a1 C.int) C.int {
	p1 := intPtr(a1)
	v1 := AsObjectP(p1).UpdateData
	mud := asMonsterUpdate(v1)
	v2 := int32(mud.Field74)
	if v2 != 0 && mud.Field2 == 0 {
		v3 := int32(mud.Field91)
		v4 := u32Ptr(monsterWaypoints(v1)[v3])
		wp := asWaypoint(v4)
		v5 := float64(wp.PosVec.X) - float64(AsObjectP(p1).PosVec.X)
		v6 := float64(wp.PosVec.Y) - float64(AsObjectP(p1).PosVec.Y)
		if v6*v6+v5*v5 < 64.0 {
			if v3 == v2-1 {
				mud.Field74 = 0
				return 1
			}
			mud.Field91 = uint32(v3 + 1)
			v4 = u32Ptr(monsterWaypoints(v1)[v3+1])
		}
		v8 := unsafe.Pointer(&(*C.nox_waypoint_t)(v4).pos)
		C.nox_xxx_creatureSetDetailedPath_50D220((*C.nox_object_t)(p1), (*C.float2)(v8))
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
	if nox_xxx_creatureActuallyMove_50D3B0((*C.float)(p1)) != 0 && uint8(mud.Field71) == 2 {
		return 1
	}
	return 0
}

//export nox_xxx_creatureActuallyMove_50D3B0
func nox_xxx_creatureActuallyMove_50D3B0(a1 *C.float) C.int {
	p1 := unsafe.Pointer(a1)
	v1 := AsObjectP(p1).UpdateData
	v2 := int32(0)
	pathLen := int32(asMonsterUpdate(v1).Field2)
	if pathLen != 0 {
		var v23 C.float4
		v23.field_0 = C.float(AsObjectP(p1).PosVec.X)
		v23.field_4 = C.float(AsObjectP(p1).PosVec.Y)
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
			v23.field_8 = C.float(pt.X)
			v23.field_C = C.float(pt.Y)
			if C.nox_xxx_mapTraceRay_535250(&v23, nil, nil, C.char(int8(-124))) != 0 {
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
		var v22 C.float2
		var v12 float64
		if v2 <= 0 {
			v22.field_0 = C.float(mud.Path[1].X - mud.Path[0].X)
			v12 = float64(mud.Path[1].Y - mud.Path[0].Y)
		} else {
			v22.field_0 = C.float(asMonsterUpdate(v1).Path[v2].X - asMonsterUpdate(v1).Path[v2-1].X)
			v12 = float64(asMonsterUpdate(v1).Path[v2].Y - asMonsterUpdate(v1).Path[v2-1].Y)
		}
		v22.field_4 = C.float(v12)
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

//export nox_xxx_creatureSetMovePath_50D5A0
func nox_xxx_creatureSetMovePath_50D5A0(a1 C.int) C.int {
	p1 := intPtr(a1)
	v1 := AsObjectP(p1).UpdateData
	mud := (*server.MonsterUpdateData)(v1)
	v3 := unsafe.Pointer(&mud.AIStack[mud.AIStackInd].Args[0])
	argPos := (*C.float2)(v3)
	v2 := float64(argPos.field_0) - float64(AsObjectP(p1).PosVec.X)
	v4 := float64(argPos.field_4) - float64(AsObjectP(p1).PosVec.Y)
	if math.Sqrt(v4*v4+v2*v2)+memmap.Float64(0x581450, 10288) <= 8.0 {
		return 1
	}
	var v14 C.float4
	v14.field_0 = C.float(AsObjectP(p1).PosVec.X)
	v14.field_4 = C.float(AsObjectP(p1).PosVec.Y)
	v14.field_8 = argPos.field_0
	v14.field_C = argPos.field_4
	v7 := C.char((uint32(AsObjectP(p1).ObjFlags) >> 12) & 4)
	rayBlocked := C.nox_xxx_mapTraceRay_535250(&v14, nil, nil, v7) == 0
	v9 := asMonsterUpdate(v1).Field2
	if rayBlocked {
		if v9 == 0 {
			if asMonsterUpdate(v1).Field74 == 0 || (uint32(C.gameFrame())-asMonsterUpdate(v1).Field70 > 10 &&
				func() bool {
					v12 := float64(math.Float32frombits(mud.Field92)) - float64(argPos.field_0)
					v13 := float64(math.Float32frombits(mud.Field93)) - float64(argPos.field_4)
					return v13*v13+v12*v12 > 10000.0
				}()) {
				sub_50D2A0(a1, C.int(uintptr(v3)))
			}
			if asMonsterUpdate(v1).Field74 != 0 {
				if sub_50D2E0(a1) != 0 {
					asMonsterUpdate(v1).Field2 = 0
					asMonsterUpdate(v1).Field74 = 0
					return 1
				}
				return 0
			}
			cs := C.CString(" ** Waypoint path failed, doing detailed path\n")
			c294_ai_debug_printf(cs)
			C.free(unsafe.Pointer(cs))
			C.nox_xxx_creatureSetDetailedPath_50D220((*C.nox_object_t)(p1), argPos)
		}
	} else if v9 == 0 || (uint32(C.gameFrame())-asMonsterUpdate(v1).Field70 > 10 &&
		func() bool {
			v10 := float64(asMonsterUpdate(v1).Field68.X) - float64(argPos.field_0)
			v11 := float64(asMonsterUpdate(v1).Field68.Y) - float64(argPos.field_4)
			return v11*v11+v10*v10 > 2500.0
		}()) {
		C.nox_xxx_creatureSetDetailedPath_50D220((*C.nox_object_t)(p1), argPos)
	}
	if asMonsterUpdate(v1).Field74 != 0 {
		if sub_50D2E0(a1) != 0 {
			asMonsterUpdate(v1).Field2 = 0
			asMonsterUpdate(v1).Field74 = 0
			return 1
		}
		return 0
	}
	if asMonsterUpdate(v1).Field2 != 0 && nox_xxx_creatureActuallyMove_50D3B0((*C.float)(p1)) != 0 {
		asMonsterUpdate(v1).Field2 = 0
		return 1
	}
	return 0
}

//export sub_50D960
func sub_50D960() C.int {
	cs := C.CString("MaxOnscreenMonsterCount")
	v34 := C.float(C.nox_xxx_gamedataGetFloat_419D40(cs))
	C.free(unsafe.Pointer(cs))
	v35 := int32(C.nox_float2int(v34))
	v36 := 0
	clear(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 2386232)), 0x80))
	v0 := unsafe.Pointer(C.nox_xxx_getFirstPlayerUnit_4DA7C0())
	if v0 != nil {
		for v0 != nil {
			v1 := AsObjectP(v0).UpdateData
			v2 := unsafe.Pointer(asPlayerUpdate(v1).Player)
			plIdx := uintptr(AsPlayerP(v2).PlayerInd)
			*memmap.PtrUint32(0x5D4594, 2386232+4*plIdx) = 0
			if AsPlayerP(v2).Field4792 != 0 {
				var a2, v39 C.float4
				w := float64(AsPlayerP(v2).Field10)
				h := float64(AsPlayerP(v2).Field12)
				a2.field_0 = C.float(float64(AsObjectP(v0).PosVec.X) - w - 100.0)
				a2.field_4 = C.float(float64(AsObjectP(v0).PosVec.Y) - h - 100.0)
				a2.field_8 = C.float(w + float64(AsObjectP(v0).PosVec.X) + 100.0)
				a2.field_C = C.float(h + float64(AsObjectP(v0).PosVec.Y) + 100.0)
				for v3 := (*C.nox_spawn_t)(u32Ptr(uint32(C.dword_5d4594_2386212))); v3 != nil; v3 = v3.next {
					objP := unsafe.Pointer(v3.obj)
					if C.sub_428220((*C.float2)(unsafe.Pointer(&AsObjectP(objP).PosVec)), &a2) != 0 {
						v39.field_0 = C.float(AsObjectP(v0).PosVec.X)
						v39.field_4 = C.float(AsObjectP(v0).PosVec.Y)
						v39.field_8 = C.float(AsObjectP(objP).PosVec.X)
						v39.field_C = C.float(AsObjectP(objP).PosVec.Y)
						if C.nox_xxx_mapTraceRay_535250(&v39, nil, nil, 69) != 0 {
							v5 := C.sub_50DE60(v3.obj)
							if v5 == nil {
								v6 := (*C.nox_monster_list_t)(C.nox_alloc_class_new_obj_zero((*C.nox_alloc_class)(C.nox_alloc_monsterList_2386220)))
								v5 = v6
								if v6 == nil {
									break
								}
								v6.next = (*C.nox_monster_list_t)(u32Ptr(uint32(C.dword_5d4594_2386224)))
								if C.dword_5d4594_2386224 != 0 {
									(*C.nox_monster_list_t)(u32Ptr(uint32(C.dword_5d4594_2386224))).prev = v6
								}
								C.dword_5d4594_2386224 = C.uint32_t(uintptr(unsafe.Pointer(v6)))
								C.dword_5d4594_2386228++
								v6.obj = v3.obj
							}
							v5.players |= C.uint32_t(1) << AsPlayerP(v2).PlayerInd
							v7 := uintptr(AsPlayerP(v2).PlayerInd)
							*memmap.PtrUint32(0x5D4594, 2386232+4*v7)++
							if int32(memmap.Uint32(0x5D4594, 2386232+4*v7)) > v35 {
								v36 = 1
							}
							v5.dist[v7] = C.float(C.nox_xxx_calcDistance_4E6C00(v3.obj, (*C.nox_object_t)(v0)))
						}
					}
				}
			}
			v0 = unsafe.Pointer(C.nox_xxx_getNextPlayerUnit_4DA7F0((*C.nox_object_t)(v0)))
		}
		if v36 != 0 {
			for i := (*C.nox_monster_list_t)(u32Ptr(uint32(C.dword_5d4594_2386224))); i != nil; i = i.next {
				v9 := 0.0
				v10 := 0
				for idx := 0; idx < 32; idx++ {
					if i.dist[idx] != 0.0 {
						v9 += float64(i.dist[idx])
						v10++
					}
				}
				i.avg_dist = C.float(v9 / float64(v10))
			}
			for j := (*C.nox_monster_list_t)(u32Ptr(uint32(C.dword_5d4594_2386224))); j != nil; j = j.next {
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
						if uint32(uintptr(unsafe.Pointer(j))) == uint32(C.dword_5d4594_2386224) {
							C.dword_5d4594_2386224 = C.uint32_t(uintptr(unsafe.Pointer(k)))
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
				v26 := (*C.nox_monster_list_t)(u32Ptr(uint32(C.dword_5d4594_2386224)))
				v37 := 1
				for v26 != nil && v37 == 1 {
					v27 := v26.next
					if v26.players&(1<<uint(v23)) != 0 {
						C.nox_xxx_delayedDeleteObject_4E5CC0(v26.obj)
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
							C.dword_5d4594_2386224 = C.uint32_t(uintptr(unsafe.Pointer(v26.next)))
						}
						C.nox_alloc_class_free_obj_first((*C.nox_alloc_class)(C.nox_alloc_monsterList_2386220), unsafe.Pointer(v26))
						C.dword_5d4594_2386228--
						if int32(memmap.Uint32(0x5D4594, uintptr(2386232+4*v23))) <= v35 {
							v37 = 0
						}
					}
					v26 = v27
				}
			}
		}
	}
	return C.sub_50DE10()
}

//export sub_50DE80
func sub_50DE80(a1 C.int, a2 *C.float) C.int {
	cs := C.CString("MaxOnscreenMonsterCount")
	v7 := C.float(C.nox_xxx_gamedataGetFloat_419D40(cs))
	C.free(unsafe.Pointer(cs))
	v2 := int32(C.nox_float2int(v7))
	for v3 := unsafe.Pointer(C.nox_xxx_getFirstPlayerUnit_4DA7C0()); v3 != nil; v3 = unsafe.Pointer(C.nox_xxx_getNextPlayerUnit_4DA7F0((*C.nox_object_t)(v3))) {
		v4 := AsObjectP(v3).UpdateData
		v5 := unsafe.Pointer(asPlayerUpdate(v4).Player)
		if AsPlayerP(v5).Field4792 != 0 {
			var a2a C.float4
			w := float64(AsPlayerP(v5).Field10)
			h := float64(AsPlayerP(v5).Field12)
			a2a.field_0 = C.float(float64(AsObjectP(v3).PosVec.X) - w - 100.0)
			a2a.field_4 = C.float(float64(AsObjectP(v3).PosVec.Y) - h - 100.0)
			a2a.field_8 = C.float(w + float64(AsObjectP(v3).PosVec.X) + 100.0)
			a2a.field_C = C.float(h + float64(AsObjectP(v3).PosVec.Y) + 100.0)
			if C.sub_428220((*C.float2)(unsafe.Pointer(a2)), &a2a) != 0 {
				*memmap.PtrUint32(0x5D4594, 2386208) = 0
				C.c294_getUnitsInRect_50DFB0(&a2a, v3)
				if int32(memmap.Uint32(0x5D4594, 2386208)) >= v2 {
					return 0
				}
			}
		}
	}
	return 1
}

//export nox_xxx_shopGetItemCost_50E3D0
func nox_xxx_shopGetItemCost_50E3D0(a1 C.int, a2 *C.nox_trade_session_t, a3 C.float) C.int {
	p3 := u32Ptr(math.Float32bits(float32(a3)))
	v31 := float32(float64(AsObjectP(p3).Worth))
	if memmap.Uint32(0x5D4594, 2386504) == 0 {
		for _, g := range []struct {
			off  uintptr
			name string
		}{
			{2386504, "Diamond"},
			{2386508, "Ruby"},
			{2386512, "Emerald"},
		} {
			cs := C.CString(g.name)
			*memmap.PtrUint32(0x5D4594, g.off) = uint32(C.nox_xxx_getNameId_4E3AA0(cs))
			C.free(unsafe.Pointer(cs))
		}
	}
	var v4 unsafe.Pointer
	if a2 != nil && a2.is_shop != 0 {
		v6 := u32Ptr(uint32(a2.player1))
		if uint8(AsObjectP(v6).ObjClass)&4 != 0 {
			v6 = u32Ptr(uint32(a2.player2))
		}
		v4 = AsObjectP(v6).InitData
	}
	v7 := uint32(AsObjectP(p3).ObjClass)
	if v7&0x100 != 0 {
		v8 := uint32(AsObjectP(p3).ObjSubClass)
		if v8&1 != 0 {
			spellID := *(*uint8)(AsObjectP(p3).UseData.Ptr)
			v31 = float32(float64(uint16(C.nox_xxx_spellPrice_424C40(C.int(spellID)))))
		} else if v8&2 != 0 {
			worth := nox_objectTypeGetWorth((*C.char)(AsObjectP(p3).UseData.Ptr))
			if worth >= 0 {
				v31 = float32(float64(worth))
			}
			if C.nox_common_gameFlags_check_40A5C0(4096) {
				cs := C.CString("QuestGuideWorthMultiplier")
				v31 = float32(float64(C.nox_xxx_gamedataGetFloat_419D40(cs)) * float64(v31))
				C.free(unsafe.Pointer(cs))
			}
		}
	}
	if uint32(AsObjectP(p3).ObjClass)&0x13001000 != 0 {
		v11 := (*server.ModifierInitData)(AsObjectP(p3).InitData)
		for v12 := 0; v12 < 4; v12++ {
			mod := v11.Modifiers[v12]
			if mod != nil {
				v29f := float32(float64(mod.Price20))
				var v13 float64
				if C.nox_common_gameFlags_check_40A5C0(4096) {
					cs := C.CString("QuestModifierWorthMultiplier")
					v13 = float64(C.nox_xxx_gamedataGetFloat_419D40(cs)) * float64(v29f)
					C.free(unsafe.Pointer(cs))
				} else {
					v13 = float64(v29f)
				}
				v31 = float32(v13 + float64(v31))
			}
		}
	}
	v14 := uint32(AsObjectP(p3).ObjClass)
	v30 := v31
	if v14&0x1000000 != 0 && uint8(AsObjectP(p3).ObjSubClass)&0x82 != 0 {
		v15 := (*mapAmmoUse)(AsObjectP(p3).UseData.Ptr)
		if v15.Field2 == 0 && v15.Field0 != 0 {
			var key string
			if C.nox_common_gameFlags_check_40A5C0(4096) {
				key = "DefaultAmmoAmountQuest"
			} else {
				key = "DefaultAmmoAmount"
			}
			cs := C.CString(key)
			v16 := C.float(C.nox_xxx_gamedataGetFloat_419D40(cs))
			C.free(unsafe.Pointer(cs))
			v17 := int32(C.nox_float2int(v16))
			v18 := float64(v17)
			v19 := int32(v15.Field1)
			if v19 > v17 {
				v28 := float32(float64(v31) / v18)
				v31 = float32(float64(v19-v17)*float64(v28) + float64(v31))
			} else {
				v31 = float32(float64(v19) / v18 * float64(v31))
			}
		}
	} else if v14&0x1000 != 0 && uint32(AsObjectP(p3).ObjSubClass)&0x47F0000 != 0 {
		v20 := AsObjectP(p3).UseData.Ptr
		if (*mapWeaponUse)(v20).Limit != 0 {
			v31 = float32(float64((*mapWeaponUse)(v20).Current) / float64((*mapWeaponUse)(v20).Limit) * float64(v31))
		}
	}
	if v4 != nil && a2 != nil && a2.is_shop != 0 && a1 != 0 {
		m := (*server.ShopkeeperInitData)(v4).Field1716
		v31 = v31 * m
		v30 = v30 * m
	}
	v21 := AsObjectP(p3).HealthData
	if v21 != nil && v21.Max != 0 {
		v31 = float32(float64(v21.Cur) / float64(v21.Max) * float64(v31))
	}
	if v4 != nil && a1 == 0 {
		var v22 float64
		if C.nox_common_gameFlags_check_40A5C0(4096) {
			cs := C.CString("QuestSellMultiplier")
			v22 = float64(C.nox_xxx_gamedataGetFloat_419D40(cs))
			C.free(unsafe.Pointer(cs))
		} else {
			v22 = float64((*server.ShopkeeperInitData)(v4).Field1720)
		}
		v23 := uint32(AsObjectP(p3).TypeInd)
		if v23 != memmap.Uint32(0x5D4594, 2386504) && v23 != memmap.Uint32(0x5D4594, 2386512) && v23 != memmap.Uint32(0x5D4594, 2386508) {
			v31 = float32(v22 * float64(v31))
			v30 = float32(v22 * float64(v30))
		}
	}
	if C.nox_common_gameFlags_check_40A5C0(4096) && a1 == 0 && uint32(AsObjectP(p3).ObjClass)&0x3001000 != 0 && (*mapItemUpdate)(AsObjectP(p3).UpdateData).Field4&1 != 0 {
		v30 = 0.0
		v31 = 1.0
	} else if v31 < 1.0 {
		v31 = 1.0
	}
	if v30 < 1.0 {
		v30 = 1.0
	}
	if a1 == 2 {
		cs := C.CString("RepairCoefficient")
		v24 := float64(C.nox_xxx_gamedataGetFloat_419D40(cs)) * float64(v30-v31)
		C.free(unsafe.Pointer(cs))
		v31 = float32(v24)
		if v24 < 1.0 {
			v31 = 1.0
		}
	}
	return C.nox_float2int(C.float(v31))
}

//export nox_xxx_loadShopItems_50E970
func nox_xxx_loadShopItems_50E970(a1 *C.nox_trade_session_t) {
	v2 := u32Ptr(uint32(a1.player1))
	if !(v2 != nil && uint8(AsObjectP(v2).ObjClass)&2 != 0 && uint8(AsObjectP(v2).ObjSubClass)&8 != 0) {
		v2 = u32Ptr(uint32(a1.player2))
		if !(v2 != nil && uint8(AsObjectP(v2).ObjClass)&2 != 0 && uint8(AsObjectP(v2).ObjSubClass)&8 != 0) {
			return
		}
	}
	addObj := func(obj unsafe.Pointer) {
		if obj != nil {
			nox_xxx_addItemToShopSession_50EE00(a1, C.float(math.Float32frombits(uint32(uintptr(obj)))))
		}
	}
	if C.nox_common_gameFlags_check_40A5C0(4096) {
		cs := C.CString("ShopAnkhCutoffStage")
		v40 := C.float(C.nox_xxx_gamedataGetFloat_419D40(cs))
		C.free(unsafe.Pointer(cs))
		v4 := uint32(C.nox_float2int(v40))
		if uint32(C.nox_game_getQuestStage_4E3CC0()) < v4 {
			csA := C.CString("AnkhTradable")
			addObj(unsafe.Pointer(C.nox_xxx_newObjectByTypeID_4E3810(csA)))
			C.free(unsafe.Pointer(csA))
		}
		for off := uintptr(234816); memmap.Uint32(0x587000, off) != 0; off += 4 {
			namePtr := (*C.char)(u32Ptr(memmap.Uint32(0x587000, off)))
			addObj(unsafe.Pointer(C.nox_xxx_newObjectByTypeID_4E3810(namePtr)))
		}
		csR := C.CString("RewardMarker")
		v10 := unsafe.Pointer(C.nox_xxx_newObjectByTypeID_4E3810(csR))
		C.free(unsafe.Pointer(csR))
		if v10 != nil {
			v12 := AsObjectP(v10).InitData
			v14 := C.uint(C.nox_game_getQuestStage_4E3CC0() + 2)
			for _, mask := range []uint32{8, 8, 8, 8, 16, 16, 16, 16, 1, 1, 1, 1, 1, 1, 4, 4, 4} {
				*(*uint32)(v12) = mask
				addObj(unsafe.Pointer(C.nox_server_rewardgen_activateMarker_4F0720(C.int(uintptr(v10)), v14)))
			}
			if nox_common_randomInt_415FA0(0, 100) > 90 {
				*(*uint32)(v12) = 2
				addObj(unsafe.Pointer(C.nox_server_rewardgen_activateMarker_4F0720(C.int(uintptr(v10)), v14)))
			}
			C.nox_xxx_delayedDeleteObject_4E5CC0((*C.nox_object_t)(v10))
		}
	} else {
		v33 := AsObjectP(v2).InitData
		if v33 != nil {
			cnt := int(*(*uint8)(v33))
			if cnt > 0 {
				attrs, free44 := alloc.New(server.ModifierInitData{})
				defer free44()
				fnSpell := uint32(C.c294_fn_XFerSpellReward())
				fnAbil := uint32(C.c294_fn_XFerAbilityReward())
				fnGuide := uint32(C.c294_fn_XFerFieldGuide())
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
						v35 := unsafe.Pointer(C.nox_xxx_newObjectWithTypeInd_4E3450(C.int(it.TypeInd)))
						if v35 != nil {
							if uint32(AsObjectP(v35).ObjClass)&0x13001000 != 0 {
								attrs.Modifiers = it.Mods
								C.nox_xxx_modifSetItemAttrs_4E4990((*C.nox_object_t)(v35), (*C.int)(unsafe.Pointer(attrs)))
							}
							xfer := uint32(uintptr(AsObjectP(v35).Xfer))
							if xfer == fnSpell {
								*(*uint8)(AsObjectP(v35).UseData.Ptr) = byte(it.Param)
							}
							if xfer == fnAbil {
								*(*uint8)(AsObjectP(v35).UseData.Ptr) = byte(it.Param)
							}
							if xfer == fnGuide {
								C.strcpy((*C.char)(AsObjectP(v35).UseData.Ptr), C.nox_xxx_getUnitNameByThingType_4E3A80(C.int(it.Param)))
							}
							addObj(v35)
						}
					}
				}
			}
		}
	}
}

//export nox_xxx_addItemToShopSession_50EE00
func nox_xxx_addItemToShopSession_50EE00(a1 *C.nox_trade_session_t, a2 C.float) *C.nox_trade_item_t {
	v3 := (*C.nox_trade_item_t)(C.nox_alloc_class_new_obj_zero((*C.nox_alloc_class)(C.nox_alloc_tradeItems_2386496)))
	if v3 != nil {
		v3.item = (*C.nox_object_t)(u32Ptr(math.Float32bits(float32(a2))))
		v3.cost = C.uint32_t(nox_xxx_shopGetItemCost_50E3D0(1, a1, a2))
		v4 := uint32(C.sub_50EEC0(v3))
		if a1.shop_items != nil {
			if v4 <= uint32(C.sub_50EEC0(a1.shop_items)) {
				v3.prev = nil
				v3.next = a1.shop_items
				a1.shop_items.prev = v3
				a1.shop_items = v3
			} else {
				v5 := a1.shop_items
				for i := v5.next; i != nil; i = v5.next {
					if v4 <= uint32(C.sub_50EEC0(i)) {
						break
					}
					v5 = v5.next
				}
				v3.next = v5.next
				if v5.next != nil {
					v5.next.prev = v3
				}
				v5.next = v3
				v3.prev = v5
			}
		} else {
			v3.next = nil
			v3.prev = nil
			a1.shop_items = v3
		}
	}
	return v3
}

//export sub_50F3A0
func sub_50F3A0(a1 *C.nox_trade_session_t) {
	for i := a1.offer1; i != nil; i = i.next {
		C.nox_xxx_inventoryPutImpl_4F3070((*C.nox_object_t)(u32Ptr(uint32(a1.player1))), i.item, 1)
	}
	C.nox_xxx_playerAddGold_4FA590(C.int(a1.player1), C.int(*(*uint32)(AsObjectP(u32Ptr(uint32(a1.gold_obj1))).InitData)))
	C.sub_50F450(C.int(a1.player1))
	for j := a1.offer2; j != nil; j = j.next {
		C.nox_xxx_inventoryPutImpl_4F3070((*C.nox_object_t)(u32Ptr(uint32(a1.player2))), j.item, 1)
	}
	C.nox_xxx_playerAddGold_4FA590(C.int(a1.player2), C.int(*(*uint32)(AsObjectP(u32Ptr(uint32(a1.gold_obj2))).InitData)))
	C.sub_50F450(C.int(a1.player2))
	C.sub_50F490(a1, C.int(a1.player1))
	C.sub_50F490(a1, C.int(a1.player2))
	C.sub_510000(a1)
}

//export nox_xxx_tradeAccept_50F5A0
func nox_xxx_tradeAccept_50F5A0(a1 *C.nox_trade_session_t, a2 C.int) {
	v2 := a1.player1
	if C.int(v2) == a2 {
		a1.accept1 = 1
	} else if C.int(a1.player2) == a2 {
		a1.accept2 = 1
	}
	if uint8(AsObjectP(u32Ptr(uint32(v2))).ObjClass)&4 != 0 {
		C.sub_50F720(C.int(v2), a1)
	}
	v3 := a1.player2
	if uint8(AsObjectP(u32Ptr(uint32(v3))).ObjClass)&4 != 0 {
		C.sub_50F720(C.int(v3), a1)
	}
	if a1.accept1 == 1 && a1.accept2 == 1 {
		sub_50F790(a1, C.int(a1.player2), a1.offer1)
		sub_50F790(a1, C.int(a1.player1), a1.offer2)
		sub_50F7F0(C.int(a1.player2), C.int(a1.gold_obj1))
		sub_50F7F0(C.int(a1.player1), C.int(a1.gold_obj2))
		C.sub_50F6B0(a1.offer1)
		v7 := a1.offer2
		a1.offer1 = nil
		C.sub_50F6B0(v7)
		a1.offer2 = nil
		*(*uint32)(AsObjectP(u32Ptr(uint32(a1.gold_obj1))).InitData) = 0
		*(*uint32)(AsObjectP(u32Ptr(uint32(a1.gold_obj2))).InitData) = 0
		a1.gold1 = 0
		a1.gold2 = 0
		if a1.is_shop == 1 {
			v6 := a1.player1
			if uint8(AsObjectP(u32Ptr(uint32(v6))).ObjClass)&4 != 0 {
				C.sub_50F6E0(C.int(v6))
			} else {
				C.sub_50F6E0(C.int(a1.player2))
			}
		} else {
			sub_50F3A0(a1)
		}
	}
}

//export sub_50F790
func sub_50F790(a1 *C.nox_trade_session_t, a2 C.int, a3 *C.nox_trade_item_t) {
	for i := a3; i != nil; i = i.next {
		if uint8(AsObjectP(intPtr(a2)).ObjClass)&4 != 0 {
			C.nox_xxx_inventoryPutImpl_4F3070((*C.nox_object_t)(intPtr(a2)), i.item, 1)
		} else {
			v4 := nox_xxx_addItemToShopSession_50EE00(a1, C.float(math.Float32frombits(uint32(uintptr(unsafe.Pointer(i.item))))))
			if v4 != nil {
				v5 := a1.player1
				if uint8(AsObjectP(u32Ptr(uint32(v5))).ObjClass)&4 != 0 {
					C.sub_50F2B0(C.int(v5), v4)
				} else {
					C.sub_50F2B0(C.int(a1.player2), v4)
				}
			}
		}
	}
}

//export sub_50F7F0
func sub_50F7F0(a1, a2 C.int) *C.uint32_t {
	if uint8(AsObjectP(intPtr(a1)).ObjClass)&4 != 0 {
		return (*C.uint32_t)(unsafe.Pointer(C.nox_xxx_playerAddGold_4FA590(a1, C.int(*(*uint32)(AsObjectP(intPtr(a2)).InitData)))))
	}
	return (*C.uint32_t)(intPtr(a1))
}

//export sub_50FB90
func sub_50FB90(a1 *C.nox_trade_session_t) *C.uint32_t {
	v1 := u32Ptr(uint32(a1.player1))
	isP1 := uint32(AsObjectP(v1).ObjClass) & 4
	if isP1 == 4 && uint8(AsObjectP(u32Ptr(uint32(a1.player2))).ObjClass)&4 == 4 {
		return (*C.uint32_t)(u32Ptr(isP1))
	}
	v3 := AsObjectP(u32Ptr(uint32(a1.gold_obj1))).InitData
	if isP1 != 0 {
		C.nox_xxx_playerAddGold_4FA590(C.int(a1.player1), C.int(*(*int32)(v3)))
	}
	*(*uint32)(v3) = 0
	v4 := u32Ptr(uint32(a1.player2))
	v5 := AsObjectP(u32Ptr(uint32(a1.gold_obj2))).InitData
	if uint8(AsObjectP(v4).ObjClass)&4 != 0 {
		C.nox_xxx_playerAddGold_4FA590(C.int(a1.player2), C.int(*(*int32)(v5)))
	}
	*(*uint32)(v5) = 0
	a1.gold1 = C.uint32_t(C.sub_50FD20(a1, C.int(a1.player1)))
	res := uint32(C.sub_50FD20(a1, C.int(a1.player2)))
	a1.gold2 = C.uint32_t(res)
	v8 := uint32(a1.gold1)
	if res <= v8 {
		if res < v8 {
			v12 := v8 - res
			if uint8(AsObjectP(u32Ptr(uint32(a1.player2))).ObjClass)&4 != 0 {
				v13 := uint32(C.nox_xxx_playerGetGold_4FA6B0(C.int(a1.player2)))
				delta := v12
				if v13 < v12 {
					delta = v13
				}
				a1.gold2 += C.uint32_t(delta)
				g2 := AsObjectP(u32Ptr(uint32(a1.gold_obj2))).InitData
				*(*uint32)(g2) = *(*uint32)(g2) + delta
				return (*C.uint32_t)(unsafe.Pointer(C.nox_xxx_playerSubGold_4FA5D0(C.int(a1.player2), C.uint(delta))))
			}
			a1.gold2 = C.uint32_t(v8)
			g2 := AsObjectP(u32Ptr(uint32(a1.gold_obj2))).InitData
			*(*uint32)(g2) = *(*uint32)(g2) + v12
			return (*C.uint32_t)(g2)
		}
		return (*C.uint32_t)(u32Ptr(res))
	}
	v9 := res - v8
	if uint8(AsObjectP(u32Ptr(uint32(a1.player1))).ObjClass)&4 != 0 {
		v10 := uint32(C.nox_xxx_playerGetGold_4FA6B0(C.int(a1.player1)))
		delta := v9
		if v10 < v9 {
			delta = v10
		}
		a1.gold1 += C.uint32_t(delta)
		g1 := AsObjectP(u32Ptr(uint32(a1.gold_obj1))).InitData
		*(*uint32)(g1) = *(*uint32)(g1) + delta
		return (*C.uint32_t)(unsafe.Pointer(C.nox_xxx_playerSubGold_4FA5D0(C.int(a1.player1), C.uint(delta))))
	}
	a1.gold1 = C.uint32_t(v9 + v8)
	g1 := AsObjectP(u32Ptr(uint32(a1.gold_obj1))).InitData
	*(*uint32)(g1) = *(*uint32)(g1) + v9
	return (*C.uint32_t)(g1)
}

//export nox_xxx_tradeP2PAddOfferMB_50FE20
func nox_xxx_tradeP2PAddOfferMB_50FE20(a1 *C.nox_trade_session_t, a2 C.int) C.int {
	v2 := C.sub_50FFE0(a1.offer1, a2)
	var v3 uint32
	if v2 != nil {
		v3 = uint32(a1.player1)
	} else {
		v2 = C.sub_50FFE0(a1.offer2, a2)
		if v2 == nil {
			return 0
		}
		v3 = uint32(a1.player2)
	}
	if uint8(AsObjectP(u32Ptr(v3)).ObjClass)&4 != 0 {
		C.nox_xxx_inventoryPutImpl_4F3070((*C.nox_object_t)(u32Ptr(v3)), v2.item, 1)
	} else {
		v5 := nox_xxx_addItemToShopSession_50EE00(a1, C.float(math.Float32frombits(uint32(uintptr(unsafe.Pointer(v2.item))))))
		if v5 != nil {
			v6 := uint32(a1.player1)
			if uint8(AsObjectP(u32Ptr(v6)).ObjClass)&4 == 0 {
				v6 = uint32(a1.player2)
			}
			C.sub_50F2B0(C.int(v6), v5)
		}
	}
	if v2.next != nil {
		v2.next.prev = v2.prev
	}
	if v2.prev != nil {
		v2.prev.next = v2.next
	}
	if uint32(a1.player1) == v3 {
		if a1.offer1 == v2 {
			a1.offer1 = v2.next
		}
	} else if a1.offer2 == v2 {
		a1.offer2 = v2.next
	}
	sub_50FB90(a1)
	a1.accept1 = 0
	a1.accept2 = 0
	v9 := u32Ptr(uint32(a1.player1))
	if uint8(AsObjectP(v9).ObjClass)&4 != 0 {
		if uint8(AsObjectP(u32Ptr(uint32(a1.player2))).ObjClass)&4 == 0 && int32(a1.gold2) <= int32(a1.gold1) {
			a1.accept2 = 1
		}
	} else if int32(a1.gold1) <= int32(a1.gold2) {
		a1.accept1 = 1
	}
	if uint8(AsObjectP(v9).ObjClass)&4 != 0 {
		C.nox_xxx_tradeP2PUpdStuff_50FA00(C.int(a1.player1), a1)
		C.sub_50FF90(C.int(a1.player1), C.int(uintptr(unsafe.Pointer(a1))), C.int(uintptr(unsafe.Pointer(v2.item))))
		C.sub_50F720(C.int(a1.player1), a1)
	}
	v10 := u32Ptr(uint32(a1.player2))
	if uint8(AsObjectP(v10).ObjClass)&4 != 0 {
		C.nox_xxx_tradeP2PUpdStuff_50FA00(C.int(a1.player2), a1)
		C.sub_50FF90(C.int(a1.player2), C.int(uintptr(unsafe.Pointer(a1))), C.int(uintptr(unsafe.Pointer(v2.item))))
		C.sub_50F720(C.int(a1.player2), a1)
	}
	C.nox_alloc_class_free_obj_first((*C.nox_alloc_class)(C.nox_alloc_tradeItems_2386496), unsafe.Pointer(v2))
	return 1
}

//export sub_5108D0
func sub_5108D0(a1, a2, a3 C.int) *C.uint32_t {
	p1 := intPtr(a1)
	v3 := 0
	result := unsafe.Pointer(AsObjectP(p1).InvFirstItem)
	v5 := AsObjectP(p1).UpdateData
	pkt, freePacket := alloc.New(tradeCostPacket{})
	defer freePacket()
	pkt.tradeRequest = tradeRequest{Op: 0xc9, Action: 31, Item: uint16(a3)}

	if result != nil {
		for AsObjectP(result).NetCode != uint32(a3) {
			result = unsafe.Pointer(AsObjectP(result).InvNextItem)
			if result == nil {
				return nil
			}
		}
		if uint32(AsObjectP(result).ObjClass)&0x1000 != 0 && uint32(AsObjectP(result).ObjSubClass)&0x47F0000 != 0 {
			v7 := AsObjectP(result).UseData.Ptr
			v8 := (*mapWeaponUse)(v7).Limit
			if (*mapWeaponUse)(v7).Current < v8 && v8 != 0 {
				v3 = 1
			}
		}
		v9 := AsObjectP(result).HealthData
		if (v9 != nil && v9.Cur != v9.Max && v9.Max != 0) || v3 != 0 {
			pkt.Cost = uint32(nox_xxx_shopGetItemCost_50E3D0(2, (*C.nox_trade_session_t)(intPtr(a2)), C.float(math.Float32frombits(uint32(uintptr(result))))))
			res := C.nox_xxx_netSendPacket0_4E5420(C.int(asPlayerUpdate(v5).Player.PlayerInd), unsafe.Pointer(pkt), 8, 0, 1)
			return (*C.uint32_t)(intPtr(res))
		}
		C.nox_xxx_aud_501960(925, (*C.nox_object_t)(p1), 0, 0)
	}
	return (*C.uint32_t)(result)
}

//export sub_510AE0
func sub_510AE0(a1 *C.int, a2 C.int, a3 *C.uint32_t) *C.uint32_t {
	p1 := unsafe.Pointer(a1)
	result := u32Ptr(uint32(C.nox_xxx_playerGetGold_4FA6B0(C.int(uintptr(p1)))))
	v4 := unsafe.Pointer(AsObjectP(p1).InvFirstItem)
	v5 := AsObjectP(p1).UpdateData
	if v4 != nil {
		result = unsafe.Pointer(a3)
		for unsafe.Pointer(uintptr(AsObjectP(v4).NetCode)) != unsafe.Pointer(a3) {
			v4 = unsafe.Pointer(AsObjectP(v4).InvNextItem)
			if v4 == nil {
				return (*C.uint32_t)(result)
			}
		}
		v6 := nox_xxx_shopGetItemCost_50E3D0(2, (*C.nox_trade_session_t)(intPtr(a2)), C.float(math.Float32frombits(uint32(uintptr(v4)))))
		C.nox_xxx_playerSubGold_4FA5D0(C.int(uintptr(p1)), C.uint(v6))
		C.nox_xxx_unitSetHP_4E4560((*C.nox_object_t)(v4), C.uint16_t(AsObjectP(v4).HealthData.Max))
		plInd := C.int(asPlayerUpdate(v5).Player.PlayerInd)
		C.nox_xxx_itemReportHealth_4D87A0(plInd, (*C.nox_object_t)(v4))
		if uint32(AsObjectP(v4).ObjClass)&0x1000 != 0 && uint32(AsObjectP(v4).ObjSubClass)&0x47F0000 != 0 {
			v8 := AsObjectP(v4).UseData.Ptr
			if C.nox_xxx_rechargeItem_53C520(C.int(uintptr(v4)), 100) != 0 {
				C.nox_xxx_netReportCharges_4D82B0(plInd, (*C.nox_object_t)(v4), C.char((*mapWeaponUse)(v8).Current), C.char((*mapWeaponUse)(v8).Limit))
			}
		}
		C.sub_4D8870(plInd, C.int(uintptr(p1)))
		C.nox_xxx_aud_501960(803, (*C.nox_object_t)(p1), 2, C.int(AsObjectP(p1).NetCode))
	}
	return (*C.uint32_t)(result)
}

//export sub_510D10
func sub_510D10(a1 *C.int, a2, a3 C.int, a4 C.uint) {
	p1 := unsafe.Pointer(a1)
	C.nox_xxx_playerGetGold_4FA6B0(C.int(uintptr(p1)))
	v5 := AsObjectP(p1).UpdateData
	if a4 != 0 {
		for v6 := C.uint(0); ; {
			v7 := unsafe.Pointer(AsObjectP(p1).InvFirstItem)
			if v7 == nil {
				break
			}
			for uint32(AsObjectP(v7).TypeInd) != uint32(a3) {
				v7 = unsafe.Pointer(AsObjectP(v7).InvNextItem)
				if v7 == nil {
					return
				}
			}
			C.sub_4ED0C0((*C.nox_object_t)(p1), (*C.nox_object_t)(v7))
			C.nox_xxx_delayedDeleteObject_4E5CC0((*C.nox_object_t)(v7))
			v8 := nox_xxx_shopGetItemCost_50E3D0(0, (*C.nox_trade_session_t)(intPtr(a2)), C.float(math.Float32frombits(uint32(uintptr(v7)))))
			C.nox_xxx_playerAddGold_4FA590(C.int(uintptr(p1)), v8)
			C.sub_4D8870(C.int(asPlayerUpdate(v5).Player.PlayerInd), C.int(uintptr(p1)))
			v6++
			if v6 >= a4 {
				C.nox_xxx_aud_501960(307, (*C.nox_object_t)(p1), 2, C.int(AsObjectP(p1).NetCode))
				return
			}
		}
	}
}

//export nox_xxx_shopCancelSession_510DC0
func nox_xxx_shopCancelSession_510DC0(a1p unsafe.Pointer) {
	a1 := (*C.nox_trade_session_t)(a1p)
	if a1.is_shop != 0 {
		C.nox_xxx_shopExit_50F4C0(a1)
	} else {
		sub_50F3A0(a1)
	}
}

func c294_ai_debug_printf(s *C.char) {
	nox_ai_debug_printf_5341A0(s)
}
