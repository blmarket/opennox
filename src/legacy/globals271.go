package legacy

/*
#include "GAME1_1.h"
#include "GAME3_2.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5.h"

extern uint32_t dword_5d4594_2491616;
extern unsigned int dword_5d4594_2650652;
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_mobActionRoam_5457E0
func nox_xxx_mobActionRoam_5457E0(a1 *C.int) C.char {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	u1 := C.int(uintptr(p1))
	o1 := (*nox_object_t)(p1)
	v2 := obj1.UpdateData
	if sub_5343C0(u1) != 0 || nox_xxx_monsterCanAttackAtWill_534390(o1) != 0 {
		if v3 := sub_545E60(o1); v3 != 0 {
			return C.char(int8(v3))
		}
	}
	if uint32(asMonsterUpdate(v2).StatusFlags)&0x20000 != 0 && asMonsterUpdate(v2).CurrentEnemy == nil && nox_xxx_testUnitBuffs_4FF350(o1, 0) != 0 &&
		uint8(gameFrame())&0x1F == 0 && nox_common_randomInt_415FA0(0, 100) < 10 {
		if v4 := pushAction(p1, 66, "nox_xxx_mobActionRoam_5457E0"); v4 != nil {
			(*server.AIStackItem)(v4).Args[0] = uintptr(1125515264)
		}
		if v5 := pushAction(p1, 62, "nox_xxx_mobActionRoam_5457E0"); v5 != nil {
			(*server.AIStackItem)(v5).Args[0] = uintptr(0)
		}
		v6 := pushAction(p1, 1, "nox_xxx_mobActionRoam_5457E0")
		v3 := uint32(uintptr(v6))
		if v6 != nil {
			v3 = gameFrame() + gameFPS()*uint32(nox_common_randomInt_415FA0(3, 10))
			(*server.AIStackItem)(v6).Args[0] = uintptr(v3)
		}
		return C.char(int8(v3))
	}
	if nox_xxx_monsterCanAttackAtWill_534390(o1) != 0 {
		if targ := unsafe.Pointer(asMonsterUpdate(v2).CurrentEnemy); targ != nil {
			v3 := pushAction(p1, 15, "nox_xxx_mobActionRoam_5457E0")
			if v3 != nil {
				(*server.AIStackItem)(v3).Args[0] = uintptr(math.Float32bits(AsObjectP(targ).PosVec.X))
				(*server.AIStackItem)(v3).Args[1] = uintptr(math.Float32bits(AsObjectP(targ).PosVec.Y))
				(*server.AIStackItem)(v3).Args[2] = uintptr(gameFrame())
			}
			return C.char(int8(uintptr(v3)))
		}
		if v3 := sub_5466F0(o1); v3 != 0 {
			return C.char(int8(v3))
		}
	}
	ud := (*server.MonsterUpdateData)(v2)
	action := ud.AIStackHead()
	if action == nil {
		return 0
	}
	v22 := byte(action.Args[2])
	if sub_547EE0(C.int(action.Args[0]), C.uchar(v22)) == 0 {
		action.Args[0] = uintptr(0)
	}
	if action.Args[0] == 0 {
		v9 := uint32(uintptr(unsafe.Pointer(sub_518740((*C.float2)(unsafe.Pointer(&obj1.PosVec)), v22))))
		action.Args[0] = uintptr(v9)
		if v9 == 0 && int8(action.Args[2]) == -128 {
			action.Args[0] = uintptr(uint32(uintptr(unsafe.Pointer(sub_50CB20(o1, (*C.float2)(unsafe.Pointer(&obj1.PosVec)))))))
		}
		if action.Args[0] == 0 {
			v19 := int32(AsObjectP(p1).NetCode)
			v10 := nox_xxx_getUnitName_4E39D0(o1)
			aiDebugPrintf271(internCStr("%d: %s(#%d) Cannot find any waypoints\n"), C.uint32_t(gameFrame()), v10, C.int(v19))
			nox_xxx_monsterPopAction_50A160(o1)
			v11 := pushAction(p1, 1, "nox_xxx_mobActionRoam_5457E0")
			v3 := uint32(uintptr(v11))
			if v11 != nil {
				v3 = gameFrame() + uint32(nox_common_randomInt_415FA0(int(gameFPS()), int(2*gameFPS())))
				(*server.AIStackItem)(v11).Args[0] = uintptr(v3)
			}
			return C.char(int8(v3))
		}
		sub_545B00(C.int(uintptr(v2)), C.int(action.Args[0]))
	}
	v12 := (*server.Waypoint)(unsafe.Pointer(action.Args[0]))
	v13 := float64(v12.PosVec.X - obj1.PosVec.X)
	v14 := float64(v12.PosVec.Y - obj1.PosVec.Y)
	if v14*v14+v13*v13 <= 64.0 {
		v3 := nox_xxx_monsterRoamDeadEnd_545BB0(u1, C.int(action.Args[0]))
		if v3 == 0 {
			return C.char(int8(v3))
		}
		ud.Field70 = 0
	}
	if ud.Field2 == 0 {
		nox_xxx_creatureSetDetailedPath_50D220(o1, (*C.float2)(unsafe.Pointer(&(*server.Waypoint)(unsafe.Pointer(action.Args[0])).PosVec)))
	}
	if byte(ud.Field71) == 2 {
		v20 := int32(AsObjectP(p1).NetCode)
		v15 := nox_xxx_getUnitName_4E39D0(o1)
		aiDebugPrintf271(internCStr("%d: %s(#%d) Cannot compute path to waypoint, choosing other\n"), C.uint32_t(gameFrame()), v15, C.int(v20))
		v16 := sub_545B60(C.int(uintptr(v2)), C.uchar(v22))
		if v16 == 0 {
			v21 := int32(AsObjectP(p1).NetCode)
			v17 := nox_xxx_getUnitName_4E39D0(o1)
			aiDebugPrintf271(internCStr("%d: %s(#%d) No previous waypoint, giving up.\n"), C.uint32_t(gameFrame()), v17, C.int(v21))
			return C.char(int8(nox_xxx_monsterPopAction_50A160(o1)))
		}
		v3 := nox_xxx_monsterRoamDeadEnd_545BB0(u1, v16)
		if v3 == 0 {
			return C.char(int8(v3))
		}
	}
	if C.nox_xxx_creatureActuallyMove_50D3B0((*C.float)(p1)) != 0 {
		ud.Field2 = 0
	}
	return nox_xxx_monsterMoveAudio_534030(u1)
}

//export nox_xxx_monsterRoamDeadEnd_545BB0
func nox_xxx_monsterRoamDeadEnd_545BB0(a1, a2 C.int) C.int {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	v2 := AsObjectP(p1).UpdateData
	ud := (*server.MonsterUpdateData)(v2)
	action := ud.AIStackHead()
	if action == nil {
		return 0
	}
	v3 := byte(action.Args[2])
	ud.Field2 = 0
	if (*server.Waypoint)(p2).PointsCnt != 0 {
		action.Args[0] = uintptr(uint32(sub_545C60(C.int(uintptr(v2)), a2, C.uchar(v3))))
		if (*server.Waypoint)(p2).PointsCnt != 0 {
			if v5 := action.Args[0]; v5 != 0 {
				sub_545B00(C.int(uintptr(v2)), C.int(v5))
				return 1
			}
		}
	}
	v8 := int32(AsObjectP(p1).NetCode)
	v7 := nox_xxx_getUnitName_4E39D0((*nox_object_t)(p1))
	aiDebugPrintf271(internCStr("%d: %s(#%d) Reached dead end, giving up.\n"), C.uint32_t(gameFrame()), v7, C.int(v8))
	nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1))
	return 0
}

//export nox_xxx_monsterMainAIFn_547210
func nox_xxx_monsterMainAIFn_547210(a1p *nox_object_t) {
	p1 := unsafe.Pointer(a1p)
	obj1 := AsObjectP(p1)
	u1 := C.int(uintptr(p1))
	v2 := obj1.UpdateData
	ud := (*server.MonsterUpdateData)(v2)
	stack := ud.GetAIStack()
	if len(stack) == 0 {
		return
	}
	v40 := &stack[len(stack)-1]
	v5 := v40.Action
	if (v5 == 0 || v5 == 4) && (uint8(gameFrame())+byte(obj1.NetCode)-byte(ud.Field137))&0xf != 0 {
		return
	}
	for _, prev := range stack[:len(stack)-1] {
		if prev.Action == 61 {
			return
		}
	}
	if uint32(obj1.ObjFlags)&0x8000 != 0 {
		return
	}
	v44 := nox_xxx_monsterGetSoundSet_424300(a1p)
	if nox_common_gameFlags_check_40A5C0(2048) && nox_xxx_guiCursor_477600() == 0 && uint8(AsObjectP(p1).Field5)&0x10 != 0 &&
		nox_getHostPlayerUnit() != nil && uint8(AsObjectP(unsafe.Pointer(nox_getHostPlayerUnit())).ObjFlags)&2 == 0 &&
		nox_xxx_checkMobAction_50A0D0(a1p, 2) == 0 {
		v7 := AsObjectP(unsafe.Pointer(nox_getHostPlayerUnit())).UpdateData
		v8 := unsafe.Pointer(asPlayerUpdate(v7).Player)
		v9 := float64(int32(AsPlayerP(v8).CursorVec.X)) - float64(obj1.PosVec.X)
		v10 := float64(int32(AsPlayerP(v8).CursorVec.Y)) - float64(obj1.PosVec.Y)
		if v10*v10+v9*v9 < 100.0 && nox_xxx_findObjectAtCursor_54AF40(nox_getHostPlayerUnit()) == a1p {
			v11 := math.Float32bits(AsObjectP(p1).PosVec.Y)
			AsObjectP(p1).PrevPos.X = math.Float32frombits(math.Float32bits(AsObjectP(p1).PosVec.X))
			AsObjectP(p1).ForceVec.Y = 0
			AsObjectP(p1).ForceVec.X = 0
			AsObjectP(p1).Pos24.Y = 0
			AsObjectP(p1).Pos24.X = 0
			AsObjectP(p1).VelVec.Y = 0
			AsObjectP(p1).VelVec.X = 0
			AsObjectP(p1).PrevPos.Y = math.Float32frombits(v11)
			pushAction(p1, 71, "nox_xxx_monsterMainAIFn_547210")
			if v12 := pushAction(p1, 2, "nox_xxx_monsterMainAIFn_547210"); v12 != nil {
				(*server.AIStackItem)(v12).Args[0] = uintptr(gameFPS())
			}
			pushAction(p1, 67, "nox_xxx_monsterMainAIFn_547210")
			if v13 := pushAction(p1, 2, "nox_xxx_monsterMainAIFn_547210"); v13 != nil {
				(*server.AIStackItem)(v13).Args[0] = uintptr(999999)
			}
			if act26 := pushAction(p1, 26, "nox_xxx_monsterMainAIFn_547210"); act26 != nil {
				(*server.AIStackItem)(act26).Args[0] = uintptr(uint32(uintptr(unsafe.Pointer(nox_getHostPlayerUnit()))))
			}
			if asPlayerUpdate(v7).DialogWith == nil && asPlayerUpdate(v7).Trade70 == nil && v44 != nil {
				nox_xxx_aud_501960(int32((*monsterSoundSet)(v44).listen_sound), a1p, 0, 0)
			}
			return
		}
	}
	if nox_xxx_testUnitBuffs_4FF350(a1p, 3) != 0 && nox_xxx_checkMobAction_50A0D0(a1p, 36) == 0 {
		v14 := pushAction(p1, 62, "nox_xxx_monsterMainAIFn_547210")
		v40 = (*server.AIStackItem)(v14)
		if v14 != nil {
			(*server.AIStackItem)(v14).Args[0] = uintptr(3)
		}
		pushAction(p1, 36, "nox_xxx_monsterMainAIFn_547210")
	}
	if nox_xxx_testUnitBuffs_4FF350(a1p, 29) != 0 || C.nox_xxx_mobCastInversion_5408D0(u1) == 0 {
		if nox_xxx_testUnitBuffs_4FF350(a1p, 11) != 0 && nox_xxx_monsterIsMoveing_534320(u1) != 0 &&
			nox_xxx_checkMobAction_50A0D0(a1p, 24) == 0 {
			if v15 := pushAction(p1, 62, "nox_xxx_monsterMainAIFn_547210"); v15 != nil {
				(*server.AIStackItem)(v15).Args[0] = uintptr(11)
			}
			if v16 := pushAction(p1, 24, "nox_xxx_monsterMainAIFn_547210"); v16 != nil {
				(*server.AIStackItem)(v16).Args[0] = uintptr(math.Float32bits(AsObjectP(p1).PosVec.X))
				(*server.AIStackItem)(v16).Args[1] = uintptr(math.Float32bits(AsObjectP(p1).PosVec.Y))
				(*server.AIStackItem)(v16).Args[2] = uintptr(0)
			}
			if v44 != nil {
				nox_xxx_aud_501960(int32((*monsterSoundSet)(v44).flee_sound), a1p, 0, 0)
			}
			return
		}
		if uint8(gameFrame())&0xF == 0 && (sub_5343C0(u1) != 0 || nox_xxx_monsterCanAttackAtWill_534390(a1p) != 0) {
			if nox_xxx_checkMobAction_50A0D0(a1p, 4) != 0 && nox_xxx_mobActionGet_50A020(u1) != 4 &&
				nox_xxx_checkMobAction_50A0D0(a1p, 15) == 0 {
				if v17 := unsafe.Pointer(nox_xxx_enemyAggro_5335D0(a1p, 100.0)); v17 != nil && byte(AsObjectP(v17).ObjClass)&6 != 0 {
					v18 := uint32(asMonsterUpdate(v2).StatusFlags) | 0x200
					v19 := asMonsterUpdate(v2).CurrentEnemy
					asMonsterUpdate(v2).StatusFlags = object.MonsterStatus(v18)
					AsObjectP(p1).Obj130 = v19
					AsObjectP(p1).Field131 = 11
					AsObjectP(p1).Frame134 = gameFrame()
				}
			}
		}
		if sub_534440(u1) == 0 && nox_xxx_monsterIsMoveing_534320(u1) != 0 && sub_5408A0(u1) == 0 &&
			nox_xxx_testUnitBuffs_4FF350(a1p, 3) == 0 && nox_xxx_mobGetMoveAttemptTime_534810(a1p) == 0 {
			if targ := unsafe.Pointer(asMonsterUpdate(v2).CurrentEnemy); targ != nil {
				v20 := float64(nox_xxx_calcDistance_4E6C00(a1p, (*nox_object_t)(targ)))
				if v20 < float64(ud.FleeRange) {
					if uint8(asMonsterUpdate(v2).StatusFlags)&0x20 != 0 && asMonsterUpdate(v2).Field376 != 0 &&
						nox_xxx_testUnitBuffs_4FF350(a1p, 29) == 0 && int32(gameFrame()) >= int32(asMonsterUpdate(v2).Field371) {
						v41 := float32(v20)
						if float64(ud.FleeRange)*0.5 > float64(v41) {
							v43 := [3]uint32{uint32(uintptr(p1)), math.Float32bits(AsObjectP(p1).PosVec.X), math.Float32bits(AsObjectP(p1).PosVec.Y)}
							C.nox_xxx_mobCast_541300(4, (*C.uint32_t)(p1), C.int(uintptr(unsafe.Pointer(&v43[0]))))
							next := gameFrame() + uint32(nox_common_randomInt_415FA0(int(asMonsterUpdate(v2).Field370_0), int(asMonsterUpdate(v2).Field370_2)))
							asMonsterUpdate(v2).Field371 = next
							return
						}
					}
					if nox_xxx_checkMobAction_50A0D0(a1p, 24) == 0 && ud.FleeRange != 0.0 {
						if v23 := pushAction(p1, 28, "nox_xxx_monsterMainAIFn_547210"); v23 != nil {
							(*server.AIStackItem)(v23).Args[0] = uintptr(uint32(int32(int16(obj1.Direction1)) + 128))
						}
						pushAction(p1, 68, "nox_xxx_monsterMainAIFn_547210")
						if v24 := pushAction(p1, 63, "nox_xxx_monsterMainAIFn_547210"); v24 != nil {
							(*server.AIStackItem)(v24).Args[0] = uintptr(math.Float32bits(ud.FleeRange + 30))
						}
						if v25 := pushAction(p1, 24, "nox_xxx_monsterMainAIFn_547210"); v25 != nil {
							v26 := unsafe.Pointer(asMonsterUpdate(v2).CurrentEnemy)
							(*server.AIStackItem)(v25).Args[0] = uintptr(math.Float32bits(AsObjectP(v26).PosVec.X))
							v27 := math.Float32bits(AsObjectP(v26).PosVec.Y)
							(*server.AIStackItem)(v25).Args[2] = uintptr(0)
							(*server.AIStackItem)(v25).Args[1] = uintptr(v27)
						}
						if nox_common_randomInt_415FA0(0, 1) != 0 && v44 != nil {
							nox_xxx_aud_501960(int32((*monsterSoundSet)(v44).flee_sound), a1p, 0, 0)
						}
						return
					}
				}
			}
		}
		if hp := unsafe.Pointer(obj1.HealthData); (*server.HealthData)(hp).Max != 0 && nox_xxx_monsterIsMoveing_534320(u1) != 0 &&
			nox_xxx_mobGetMoveAttemptTime_534810(a1p) == 0 && nox_xxx_checkMobAction_50A0D0(a1p, 24) == 0 &&
			nox_xxx_checkMobAction_50A0D0(a1p, 6) == 0 && nox_xxx_checkMobAction_50A0D0(a1p, 14) == 0 {
			v42 := float32(float64(*(*uint16)(hp)) / float64((*server.HealthData)(hp).Max))
			v28 := uint8(asMonsterUpdate(v2).StatusFlags)&0x20 != 0 && nox_xxx_testUnitBuffs_4FF350(a1p, 29) != 0
			if float64(v42) <= float64(asMonsterUpdate(v2).RetreatLevel) || v28 {
				nox_xxx_monsterPopAttackActions_5471B0(u1)
				pushAction(p1, 68, "nox_xxx_monsterMainAIFn_547210")
				if (uint8(asMonsterUpdate(v2).StatusFlags)&0x80 != 0 || byte(obj1.ObjSubClass)&0x80 != 0) && nox_common_gameFlags_check_40A5C0(2048) {
					pushAction(p1, 14, "nox_xxx_monsterMainAIFn_547210")
				} else {
					pushAction(p1, 6, "nox_xxx_monsterMainAIFn_547210")
				}
				if v44 != nil {
					nox_xxx_aud_501960(int32((*monsterSoundSet)(v44).retreat_sound), a1p, 0, 0)
				}
				nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&ud.ScriptRetreat), nil, p1, 4)
				return
			}
		}
		v30 := v40
		if byte(obj1.ObjSubClass)&0x10 != 0 && asMonsterUpdate(v2).Field514&0x400 != 0 {
			if v40.Action != 16 && v40.Action != 17 && nox_xxx_monsterTestBlockShield_533E70(a1p) != 0 {
				if v40.Action != 1 && v40.Action != 23 {
					nox_xxx_monsterPopAttackActions_5471B0(u1)
					if act := pushAction(p1, 1, "nox_xxx_monsterMainAIFn_547210"); act != nil {
						(*server.AIStackItem)(act).Args[0] = uintptr(gameFrame() + gameFPS())
					}
				}
				return
			}
		}
		if nox_xxx_monsterHasShield_5342C0(u1) != 0 && v30.Action != 16 && v30.Action != 17 &&
			nox_xxx_monsterTestBlockShield_533E70(a1p) != 0 {
			if nox_xxx_checkMobAction_50A0D0(a1p, 21) == 0 {
				nox_xxx_monsterPopAttackActions_5471B0(u1)
				if act := pushAction(p1, 21, "nox_xxx_monsterMainAIFn_547210"); act != nil {
					(*server.AIStackItem)(act).Args[0] = uintptr(gameFrame() + (gameFPS() >> 1))
				}
			}
			return
		}
		if nox_common_gameFlags_check_40A5C0(2048) && sub_534440(u1) == 0 && nox_xxx_testUnitBuffs_4FF350(a1p, 3) == 0 &&
			byte(asMonsterUpdate(v2).MonsterDef.StatusFlags92)&8 != 0 && nox_xxx_checkMobAction_50A0D0(a1p, 9) == 0 &&
			nox_xxx_monsterTestBlockShield_533E70(a1p) != 0 {
			if nox_xxx_monsterCheckDodgeables_547C50(u1) != 0 {
				return
			}
		}
		v31 := v30.Action
		if v31 == 7 || v31 == 37 || v31 == 8 || v31 == 10 || v31 == 24 {
			v32 := float64(math.Float32frombits(ud.Field125) - obj1.PosVec.X)
			v33 := float64(math.Float32frombits(ud.Field126) - obj1.PosVec.Y)
			if v33*v33+v32*v32 > 225.0 {
				asMonsterUpdate(v2).Field124 = gameFrame()
				asMonsterUpdate(v2).Field125 = math.Float32bits(AsObjectP(p1).PosVec.X)
				asMonsterUpdate(v2).Field126 = math.Float32bits(AsObjectP(p1).PosVec.Y)
			} else if gameFrame()-asMonsterUpdate(v2).Field124 > uint32(int32(gameFPS())>>1) {
				v39 := int32(AsObjectP(p1).NetCode)
				v34 := nox_xxx_getUnitName_4E39D0(a1p)
				aiDebugPrintf271(internCStr("%d: %s(#%d) FRUSTRATED\n"), C.uint32_t(gameFrame()), v34, C.int(v39))
				asMonsterUpdate(v2).StatusFlags = object.MonsterStatus(uint32(asMonsterUpdate(v2).StatusFlags) | 0x200000)
				if nox_xxx_checkMobAction_50A0D0(a1p, 6) != 0 || nox_xxx_checkMobAction_50A0D0(a1p, 14) != 0 ||
					nox_xxx_checkMobAction_50A0D0(a1p, 24) != 0 {
					asMonsterUpdate(v2).Field127 = gameFrame()
				}
				if nox_xxx_checkMobAction_50A0D0(a1p, 15) != 0 {
					nox_xxx_monsterCheckDodgeables_547C50(u1)
				} else if nox_common_randomInt_415FA0(0, 100) >= 33 || nox_xxx_monsterCheckDodgeables_547C50(u1) == 0 {
					if v35 := pushAction(p1, 1, "nox_xxx_monsterMainAIFn_547210"); v35 != nil {
						(*server.AIStackItem)(v35).Args[0] = uintptr(gameFrame() + uint32(nox_common_randomInt_415FA0(int(gameFPS()>>1), int(2*gameFPS()))))
					}
				}
				_ = gameFrame()
				asMonsterUpdate(v2).Field124 = gameFrame()
				asMonsterUpdate(v2).Field125 = math.Float32bits(AsObjectP(p1).PosVec.X)
				asMonsterUpdate(v2).Field126 = math.Float32bits(AsObjectP(p1).PosVec.Y)
				return
			}
		}
		if sub_534440(u1) == 0 && sub_5347C0(u1) != 0 && uint8(gameFrame())&0xF == 0 {
			if v36 := intPtr(nox_xxx_mobSearchEdible_544A00(a1p, 75.0)); v36 != nil {
				nox_xxx_inventoryServPlace_4F36F0(a1p, (*nox_object_t)(v36), 1, 1)
				if uint8(AsObjectP(v36).ObjSubClass)&0x90 != 0 {
					nox_xxx_useByNetCode_53F8E0(u1, C.int(uintptr(v36)))
				}
			}
		}
		if uint32(asMonsterUpdate(v2).StatusFlags)&0x20000 != 0 {
			pi := unsafe.Pointer(asPlayerUpdate(unsafe.Pointer(asMonsterUpdate(v2).BotPlayer)).Player)
			if uint8(AsPlayerP(pi).PlayerClass()) == 0 && AsPlayerP(pi).WeaponEquip == 0 && uint8(gameFrame())&0xF == 0 {
				if v37 := intPtr(sub_544AE0(u1, 75.0)); v37 != nil {
					nox_xxx_mobMorphToPlayer_4FAAF0((*C.uint32_t)(p1))
					nox_xxx_inventoryServPlace_4F36F0(a1p, (*nox_object_t)(v37), 1, 1)
					nox_xxx_mobMorphFromPlayer_4FAAC0((*C.uint32_t)(p1))
				}
			}
		}
	}
}

//export sub_547F20
func sub_547F20(a1 C.int, a2 *C.float) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v2 := obj1.UpdateData
	v3 := sub_50CB20((*nox_object_t)(p1), (*C.float2)(unsafe.Pointer(&obj1.PosVec)))
	v4 := sub_50CB20((*nox_object_t)(p1), (*C.float2)(unsafe.Pointer(a2)))
	if v3 != nil && v4 != nil && v3 != v4 {
		return C.nox_xxx_BuildWaypointPath_547F70((*C.uint32_t)(unsafe.Pointer(v3)), C.int(uintptr(unsafe.Pointer(v4))), (*C.uint32_t)(unsafe.Pointer(&(*server.MonsterUpdateData)(v2).Field75)), 16)
	}
	return 0
}

//export sub_548100
func sub_548100(a1 *C.int2, a2 C.int) {
	type secretWallData struct {
		_     [4]byte
		GridX int32
		GridY int32
		_     [8]byte
		Flags byte
		State byte
		Timer byte
	}
	v2 := (*server.Wall)(nox_server_getWallAtGrid_410580(int(a1.field_0), int(a1.field_4)))
	if v2 != nil && byte(v2.Flags4)&4 != 0 && byte(AsObjectP(intPtr(a2)).ObjClass)&6 != 0 {
		v3 := (*secretWallData)(v2.Data)
		if v3.State == 1 && v3.Flags&2 != 0 {
			v3.State = 4
			v3.Timer = 0
			var v9 C.float2
			v9.field_0 = C.float(float64(23*v3.GridX) + 11.5)
			v9.field_4 = C.float(float64(23*v3.GridY) + 11.5)
			v7 := nox_xxx_wallFindOpenSound_410EE0(int(v2.Tile1))
			v8 := nox_xxx_utilFindSound_40AF50(v7)
			nox_xxx_audCreate_501A30(int32(v8), &v9, 0, 0)
		}
	}
}

//export sub_5494C0
func sub_5494C0(a1 *C.float, a2 C.int) {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	if p2 != p1 && (uint8(int32(math.Float32frombits(uint32(obj1.ObjFlags))))&0x11 == 0 || uint8(int32(math.Float32frombits(uint32(obj1.ObjClass))))&6 != 0) {
		if uint8(int32(math.Float32frombits(uint32(obj1.ObjClass))))&6 != 0 || (unsafe.Pointer(obj1.HealthData) != nil && obj1.HealthData.Max != 0) {
			if nox_xxx_unitIsEnemyTo_5330C0((*nox_object_t)(p2), (*nox_object_t)(p1)) != 0 || memmap.Uint32(0x5D4594, 2491568) != 0 {
				v4 := float64(obj1.PosVec.X - obj2.PosVec.X)
				v7 := obj1.PosVec.Y - obj2.PosVec.Y
				v5 := (*types.Pointf)(memmap.PtrOff(0x587000, 194136+8*uintptr(int32(int16(obj2.Direction1)))))
				v8 := float32(math.Sqrt(float64(v7*v7)+v4*v4) + 0.001)
				if float64(v7/v8*v5.Y)+v4/float64(v8)*float64(v5.X) > 0.5 {
					v6 := float64(v8 - (obj1.Shape.Circle.R + obj2.Shape.Circle.R))
					if v6 < float64(*memmap.PtrFloat32(0x5D4594, 2491572)) {
						*memmap.PtrFloat32(0x5D4594, 2491572) = float32(v6)
						*memmap.PtrUint32(0x5D4594, 2491564) = uint32(uintptr(p1))
					}
				}
			}
		}
	}
}

//export sub_54B2D0
func sub_54B2D0(a1 *C.int, a2 C.int, a3 *C.uint32_t) C.int {
	prefab := (*C.nox_mapgen_prefab_t)(unsafe.Pointer(a1))
	if a2 < 0 || int(a2) >= len(prefab.exits) {
		return 0
	}
	exit := &prefab.exits[a2]
	room := (*C.nox_mapgen_room_t)(unsafe.Pointer(a3))
	p3 := unsafe.Pointer(a3)
	v3 := int32(exit.cnt)
	var a4 C.int2
	switch a2 {
	case 0:
		v6 := int32(room.width) - v3
		a4.field_0 = C.int(int32(room.grid_pos.field_0) + int32(room.width)/2)
		a4.field_4 = C.int(int32(room.height) + int32(room.grid_pos.field_4) - 1)
		if v6 >= 0 {
			for a2a := int32(0); a2a <= v6; a2a++ {
				if sub_54B810(C.int(uintptr(unsafe.Pointer(prefab.room))), C.int(uintptr(p3)), (*C.int)(unsafe.Pointer(exit)), &a4, C.int(int32(exit.cnt))) != 0 {
					return 1
				}
				v7 := int32(room.grid_pos.field_0)
				a4.field_0++
				if int32(a4.field_0) > v7+v6 {
					a4.field_0 = C.int(v7)
				}
			}
		}
		v8 := int32(room.height)
		v35 := v8 - v3
		a4.field_4 = C.int(int32(room.grid_pos.field_4) + v8/2)
		if v35 < 0 {
			return 0
		}
		for a2b := int32(0); a2b <= v35; a2b++ {
			a4.field_0 = C.int(int32(room.grid_pos.field_0))
			if sub_54BD90(C.int(uintptr(unsafe.Pointer(prefab.room))), C.int(uintptr(p3)), (*C.int)(unsafe.Pointer(exit)), &a4.field_0, C.int(int32(exit.cnt))) != 0 {
				return 1
			}
			v32 := C.int(int32(exit.cnt))
			a4.field_0 = C.int(int32(a4.field_0) + int32(room.width) - 1)
			if sub_54BD90(C.int(uintptr(unsafe.Pointer(prefab.room))), C.int(uintptr(p3)), (*C.int)(unsafe.Pointer(exit)), &a4.field_0, v32) != 0 {
				return 1
			}
			a4.field_4++
			if int32(a4.field_4) > int32(room.grid_pos.field_4)+v35 {
				a4.field_4 = C.int(int32(room.grid_pos.field_4))
			}
		}
		return 0
	case 1:
		v12 := int32(room.width) - v3
		a4.field_0 = C.int(int32(room.grid_pos.field_0) + int32(room.width)/2)
		a4.field_4 = C.int(int32(room.grid_pos.field_4))
		if v12 >= 0 {
			for a2c := int32(0); a2c <= v12; a2c++ {
				if sub_54B810(C.int(uintptr(p3)), C.int(uintptr(unsafe.Pointer(prefab.room))), &a4.field_0, (*C.int2)(unsafe.Pointer(exit)), C.int(int32(exit.cnt))) != 0 {
					return 1
				}
				v13 := int32(room.grid_pos.field_0)
				a4.field_0++
				if int32(a4.field_0) > v13+v12 {
					a4.field_0 = C.int(v13)
				}
			}
		}
		v14 := int32(room.height)
		v36 := v14 - v3
		a4.field_4 = C.int(int32(room.grid_pos.field_4) + v14/2)
		if v36 < 0 {
			return 0
		}
		for a2d := int32(0); a2d <= v36; a2d++ {
			a4.field_0 = C.int(int32(room.grid_pos.field_0))
			if sub_54BF20(C.int(uintptr(unsafe.Pointer(prefab.room))), C.int(uintptr(p3)), (*C.int)(unsafe.Pointer(exit)), &a4.field_0, C.int(int32(exit.cnt))) != 0 {
				return 1
			}
			v33 := C.int(int32(exit.cnt))
			a4.field_0 = C.int(int32(a4.field_0) + int32(room.width) - 1)
			if sub_54BF20(C.int(uintptr(unsafe.Pointer(prefab.room))), C.int(uintptr(p3)), (*C.int)(unsafe.Pointer(exit)), &a4.field_0, v33) != 0 {
				return 1
			}
			a4.field_4++
			if int32(a4.field_4) > int32(room.grid_pos.field_4)+v36 {
				a4.field_4 = C.int(int32(room.grid_pos.field_4))
			}
		}
		return 0
	case 2:
		v18 := int32(room.width) - v3
		a4.field_0 = C.int(int32(room.grid_pos.field_0))
		a4.field_4 = C.int(int32(room.grid_pos.field_4) + int32(room.height)/2)
		if v18 >= 0 {
			for a2e := int32(0); a2e <= v18; a2e++ {
				if sub_54BB20(C.int(uintptr(unsafe.Pointer(prefab.room))), C.int(uintptr(p3)), (*C.int)(unsafe.Pointer(exit)), (*C.uint32_t)(unsafe.Pointer(&a4)), C.int(int32(exit.cnt))) != 0 {
					return 1
				}
				v19 := int32(room.grid_pos.field_4)
				a4.field_4++
				if int32(a4.field_4) > v19+v18 {
					a4.field_4 = C.int(v19)
				}
			}
		}
		v20 := int32(room.width)
		v37 := v20 - v3
		a4.field_0 = C.int(int32(room.grid_pos.field_0) + v20/2)
		if v37 < 0 {
			return 0
		}
		for a2f := int32(0); a2f <= v37; a2f++ {
			a4.field_4 = C.int(int32(room.grid_pos.field_4))
			if sub_54BD90(C.int(uintptr(p3)), C.int(uintptr(unsafe.Pointer(prefab.room))), &a4.field_0, (*C.int)(unsafe.Pointer(exit)), C.int(int32(exit.cnt))) != 0 {
				return 1
			}
			v22 := C.int(int32(exit.cnt))
			a4.field_4 = C.int(int32(a4.field_4) + int32(room.height) - 1)
			if sub_54BF20(C.int(uintptr(p3)), C.int(uintptr(unsafe.Pointer(prefab.room))), &a4.field_0, (*C.int)(unsafe.Pointer(exit)), v22) != 0 {
				return 1
			}
			a4.field_0++
			if int32(a4.field_0) > int32(room.grid_pos.field_0)+v37 {
				a4.field_0 = C.int(int32(room.grid_pos.field_0))
			}
		}
		return 0
	case 3:
		v24 := int32(room.width)
		a4.field_0 = C.int(int32(room.grid_pos.field_0) + v24 - 1)
		v27 := v24 - v3
		a4.field_4 = C.int(int32(room.grid_pos.field_4) + int32(room.height)/2)
		if v27 >= 0 {
			for a2g := int32(0); a2g <= v27; a2g++ {
				if sub_54BB20(C.int(uintptr(p3)), C.int(uintptr(unsafe.Pointer(prefab.room))), &a4.field_0, (*C.uint32_t)(unsafe.Pointer(exit)), C.int(int32(exit.cnt))) != 0 {
					return 1
				}
				v28 := int32(room.grid_pos.field_4)
				a4.field_4++
				if int32(a4.field_4) > v28+v27 {
					a4.field_4 = C.int(v28)
				}
			}
		}
		v29 := int32(room.width)
		v38 := v29 - v3
		a4.field_0 = C.int(int32(room.grid_pos.field_0) + v29/2)
		if v38 < 0 {
			return 0
		}
		for a2h := int32(0); a2h <= v38; a2h++ {
			a4.field_4 = C.int(int32(room.grid_pos.field_4))
			if sub_54BD90(C.int(uintptr(p3)), C.int(uintptr(unsafe.Pointer(prefab.room))), &a4.field_0, (*C.int)(unsafe.Pointer(exit)), C.int(int32(exit.cnt))) != 0 {
				return 1
			}
			v31 := C.int(int32(exit.cnt))
			a4.field_4 = C.int(int32(a4.field_4) + int32(room.height) - 1)
			if sub_54BF20(C.int(uintptr(p3)), C.int(uintptr(unsafe.Pointer(prefab.room))), &a4.field_0, (*C.int)(unsafe.Pointer(exit)), v31) != 0 {
				return 1
			}
			a4.field_0++
			if int32(a4.field_0) > int32(room.grid_pos.field_0)+v38 {
				a4.field_0 = C.int(int32(room.grid_pos.field_0))
			}
		}
		return 0
	default:
		return 0
	}
}

//export sub_54B810
func sub_54B810(a1, a2 C.int, a3 *C.int, a4 *C.int2, a5 C.int) C.int {
	p3 := (*C.int2)(unsafe.Pointer(a3))
	p4 := a4
	v20 := int32(p4.field_0) - int32(p3.field_0)
	v7 := v20
	if v20 < 0 {
		v7 = -v7
	}
	*memmap.PtrUint32(0x5D4594, 2491608) = 0
	var a2a C.float2
	if v7 != 0 {
		if v7 < 3 {
			return 0
		}
		v10 := int32(p3.field_4)
		v11 := int32(p4.field_4)
		*memmap.PtrUint32(0x5D4594, 2491608) = 0
		v14 := v10 - (v10-v11)/2 - 1
		v15 := C.sub_523E30(2, a5, C.int(v10-v14))
		*memmap.PtrUint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))) = uint32(uintptr(unsafe.Pointer(v15)))
		a2a.field_0 = C.float(float64(int32(p3.field_0)) * 32.526913)
		v16 := float64(v14) * 32.526913
		a2a.field_4 = C.float(v16)
		nox_xxx_mapGenSetRoomPos_521880(v15, &a2a)
		*memmap.PtrUint32(0x5D4594, 2491608)++
		if v20 <= 0 {
			v17 := C.sub_523E30(5, a5, C.int(int32(p3.field_0)-int32(p4.field_0)))
			a2a.field_4 = C.float(v16)
			*memmap.PtrUint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))) = uint32(uintptr(unsafe.Pointer(v17)))
			a2a.field_0 = C.float(float64(int32(p4.field_0)) * 32.526913)
			sub_521A70((*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, 2491612))), (*C.nox_mapgen_room_t)(u32Ptr(uint32(C.dword_5d4594_2491616))), 3)
		} else {
			v17 := C.sub_523E30(4, a5, C.int(int32(p4.field_0)-int32(p3.field_0)))
			*memmap.PtrUint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))) = uint32(uintptr(unsafe.Pointer(v17)))
			a2a.field_4 = C.float(v16)
			a2a.field_0 = C.float(float64(int32(a5)+int32(p3.field_0)) * 32.526913)
			sub_521A70((*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, 2491612))), (*C.nox_mapgen_room_t)(u32Ptr(uint32(C.dword_5d4594_2491616))), 2)
		}
		nox_xxx_mapGenSetRoomPos_521880((*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))))), &a2a)
		*memmap.PtrUint32(0x5D4594, 2491608)++
		v18 := C.sub_523E30(2, a5, C.int(v14-int32(p4.field_4)-1))
		*memmap.PtrUint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))) = uint32(uintptr(unsafe.Pointer(v18)))
		a2a.field_0 = C.float(float64(int32(p4.field_0)) * 32.526913)
		a2a.field_4 = C.float(float64(int32(p4.field_4)+1) * 32.526913)
		nox_xxx_mapGenSetRoomPos_521880(v18, &a2a)
		sub_521A70((*C.nox_mapgen_room_t)(u32Ptr(uint32(C.dword_5d4594_2491616))), (*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, 2491620))), 0)
	} else {
		v8 := C.sub_523E30(2, a5, C.int(int32(p3.field_4)-int32(p4.field_4)-1))
		*memmap.PtrUint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))) = uint32(uintptr(unsafe.Pointer(v8)))
		a2a.field_0 = C.float(float64(int32(p4.field_0)) * 32.526913)
		a2a.field_4 = C.float(float64(int32(p4.field_4)+1) * 32.526913)
		nox_xxx_mapGenSetRoomPos_521880(v8, &a2a)
	}
	*memmap.PtrUint32(0x5D4594, 2491608)++
	return C.sub_54BA60(a1, a2, 0, 1)
}

//export sub_54BB20
func sub_54BB20(a1, a2 C.int, a3 *C.int, a4 *C.uint32_t, a5 C.int) C.int {
	p3 := (*C.int2)(unsafe.Pointer(a3))
	p4 := (*C.int2)(unsafe.Pointer(a4))
	v16 := int32(p4.field_4) - int32(p3.field_4)
	v6 := v16
	if v6 < 0 {
		v6 = -v6
	}
	*memmap.PtrUint32(0x5D4594, 2491608) = 0
	var a2a C.float2
	if v6 != 0 {
		if v6 < 3 {
			return 0
		}
		v9 := int32(p3.field_0)
		v10 := int32(p4.field_0) - v9
		*memmap.PtrUint32(0x5D4594, 2491608) = 0
		v11 := v9 + v10/2
		v12 := int32(a5)
		v13 := C.sub_523E30(4, a5, C.int(v11-v9+v12-1))
		*memmap.PtrUint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))) = uint32(uintptr(unsafe.Pointer(v13)))
		a2a.field_0 = C.float(float64(v9+1) * 32.526913)
		a2a.field_4 = C.float(float64(int32(p3.field_4)) * 32.526913)
		nox_xxx_mapGenSetRoomPos_521880(v13, &a2a)
		*memmap.PtrUint32(0x5D4594, 2491608)++
		if v16 <= 0 {
			r := C.sub_523E30(2, a5, C.int(int32(p3.field_4)-int32(p4.field_4)))
			*memmap.PtrUint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))) = uint32(uintptr(unsafe.Pointer(r)))
			a2a.field_0 = C.float(float64(v11) * 32.526913)
			a2a.field_4 = C.float(float64(int32(p4.field_4)) * 32.526913)
			sub_521A70((*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, 2491612))), (*C.nox_mapgen_room_t)(u32Ptr(uint32(C.dword_5d4594_2491616))), 0)
		} else {
			r := C.sub_523E30(3, a5, C.int(int32(p4.field_4)-int32(p3.field_4)))
			*memmap.PtrUint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))) = uint32(uintptr(unsafe.Pointer(r)))
			a2a.field_0 = C.float(float64(v11) * 32.526913)
			a2a.field_4 = C.float(float64(int32(p3.field_4)+v12) * 32.526913)
			sub_521A70((*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, 2491612))), (*C.nox_mapgen_room_t)(u32Ptr(uint32(C.dword_5d4594_2491616))), 1)
		}
		nox_xxx_mapGenSetRoomPos_521880((*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))))), &a2a)
		*memmap.PtrUint32(0x5D4594, 2491608)++
		v14 := C.sub_523E30(4, a5, C.int(int32(p4.field_0)-v11-v12))
		*memmap.PtrUint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))) = uint32(uintptr(unsafe.Pointer(v14)))
		a2a.field_0 = C.float(float64(v12+v11) * 32.526913)
		a2a.field_4 = C.float(float64(int32(p4.field_4)) * 32.526913)
		nox_xxx_mapGenSetRoomPos_521880(v14, &a2a)
		sub_521A70((*C.nox_mapgen_room_t)(u32Ptr(uint32(C.dword_5d4594_2491616))), (*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, 2491620))), 2)
	} else {
		v7 := C.sub_523E30(4, a5, C.int(int32(p4.field_0)-int32(p3.field_0)-1))
		*memmap.PtrUint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))) = uint32(uintptr(unsafe.Pointer(v7)))
		a2a.field_0 = C.float(float64(int32(p3.field_0)+1) * 32.526913)
		a2a.field_4 = C.float(float64(int32(p3.field_4)) * 32.526913)
		nox_xxx_mapGenSetRoomPos_521880(v7, &a2a)
	}
	*memmap.PtrUint32(0x5D4594, 2491608)++
	return C.sub_54BA60(a1, a2, 2, 3)
}

//export sub_54BD90
func sub_54BD90(a1, a2 C.int, a3, a4 *C.int, a5 C.int) C.int {
	p3 := (*C.int2)(unsafe.Pointer(a3))
	p4 := (*C.int2)(unsafe.Pointer(a4))
	if int32(p4.field_4) > int32(p3.field_4)-int32(a5) {
		return 0
	}
	v6 := int32(p3.field_0)
	v7 := int32(p4.field_0)
	*memmap.PtrUint32(0x5D4594, 2491608) = 0
	v8 := v7 - v6
	v9 := C.sub_523E30(2, a5, C.int(int32(p3.field_4)-int32(p4.field_4)))
	*memmap.PtrUint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))) = uint32(uintptr(unsafe.Pointer(v9)))
	var a2a C.float2
	a2a.field_0 = C.float(float64(v6) * 32.526913)
	a2a.field_4 = C.float(float64(int32(p4.field_4)) * 32.526913)
	nox_xxx_mapGenSetRoomPos_521880(v9, &a2a)
	*memmap.PtrUint32(0x5D4594, 2491608)++
	var v10 C.int
	if v8 <= 0 {
		r := C.sub_523E30(5, a5, C.int(v6-v7-1))
		*memmap.PtrUint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))) = uint32(uintptr(unsafe.Pointer(r)))
		a2a.field_0 = C.float(float64(v7+1) * 32.526913)
		a2a.field_4 = C.float(float64(int32(p4.field_4)) * 32.526913)
		sub_521A70((*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, 2491612))), (*C.nox_mapgen_room_t)(u32Ptr(uint32(C.dword_5d4594_2491616))), 3)
		v10 = 2
	} else {
		r := C.sub_523E30(4, a5, C.int(v7-v6-int32(a5)))
		*memmap.PtrUint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))) = uint32(uintptr(unsafe.Pointer(r)))
		a2a.field_0 = C.float(float64(int32(a5)+v6) * 32.526913)
		a2a.field_4 = C.float(float64(int32(p4.field_4)) * 32.526913)
		sub_521A70((*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, 2491612))), (*C.nox_mapgen_room_t)(u32Ptr(uint32(C.dword_5d4594_2491616))), 2)
		v10 = 3
	}
	nox_xxx_mapGenSetRoomPos_521880((*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))))), &a2a)
	*memmap.PtrUint32(0x5D4594, 2491608)++
	return C.sub_54BA60(a1, a2, 0, v10)
}

//export sub_54BF20
func sub_54BF20(a1, a2 C.int, a3, a4 *C.int, a5 C.int) C.int {
	p3 := (*C.int2)(unsafe.Pointer(a3))
	p4 := (*C.int2)(unsafe.Pointer(a4))
	if int32(p4.field_4) <= int32(p3.field_4) {
		return 0
	}
	v7 := int32(p3.field_0)
	v8 := int32(p4.field_0)
	*memmap.PtrUint32(0x5D4594, 2491608) = 0
	v9 := C.sub_523E30(3, a5, C.int(int32(p4.field_4)-int32(p3.field_4)+int32(a5)-1))
	*memmap.PtrUint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))) = uint32(uintptr(unsafe.Pointer(v9)))
	var a2a C.float2
	a2a.field_0 = C.float(float64(v7) * 32.526913)
	a2a.field_4 = C.float(float64(int32(p3.field_4)+1) * 32.526913)
	nox_xxx_mapGenSetRoomPos_521880(v9, &a2a)
	*memmap.PtrUint32(0x5D4594, 2491608)++
	var v10 C.int
	if v8-v7 <= 0 {
		r := C.sub_523E30(5, a5, C.int(v7-v8-1))
		*memmap.PtrUint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))) = uint32(uintptr(unsafe.Pointer(r)))
		a2a.field_0 = C.float(float64(v8+1) * 32.526913)
		a2a.field_4 = C.float(float64(int32(p4.field_4)) * 32.526913)
		sub_521A70((*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, 2491612))), (*C.nox_mapgen_room_t)(u32Ptr(uint32(C.dword_5d4594_2491616))), 3)
		v10 = 2
	} else {
		r := C.sub_523E30(4, a5, C.int(v8-v7-int32(a5)))
		*memmap.PtrUint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))) = uint32(uintptr(unsafe.Pointer(r)))
		a2a.field_0 = C.float(float64(int32(a5)+v7) * 32.526913)
		a2a.field_4 = C.float(float64(int32(p4.field_4)) * 32.526913)
		sub_521A70((*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, 2491612))), (*C.nox_mapgen_room_t)(u32Ptr(uint32(C.dword_5d4594_2491616))), 2)
		v10 = 3
	}
	nox_xxx_mapGenSetRoomPos_521880((*C.nox_mapgen_room_t)(u32Ptr(memmap.Uint32(0x5D4594, 2491612+4*uintptr(memmap.Uint32(0x5D4594, 2491608))))), &a2a)
	*memmap.PtrUint32(0x5D4594, 2491608)++
	return C.sub_54BA60(a1, a2, 1, v10)
}

//export nox_xxx_createWeapon_54C710
func nox_xxx_createWeapon_54C710(a1 C.int) C.int {
	p1 := intPtr(a1)
	v2 := AsObjectP(p1).InitData
	v3 := nox_xxx_getProjectileClassById_413250(int32(AsObjectP(p1).TypeInd))
	if memmap.Uint32(0x5D4594, 2491660) == 0 {
		*memmap.PtrUint32(0x5D4594, 2491660) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("OblivionHeart")))
		*memmap.PtrUint32(0x5D4594, 2491664) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("OblivionWierdling")))
		*memmap.PtrUint32(0x5D4594, 2491668) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("OblivionOrb")))
	}
	if v3 != nil {
		if v4 := unsafe.Pointer(AsObjectP(p1).HealthData); v4 != nil {
			dur := uint16((*server.Modifier)(v3).Durability52)
			*(*uint16)(v4) = dur
			AsObjectP(p1).HealthData.Max = dur
			if nox_common_gameFlags_check_40A5C0(4096) {
				v20 := float32(nox_xxx_gamedataGetFloat_419D40(internCStr("QuestDurabilityMultiplier")))
				v15 := C.float(float64(*(*uint16)(unsafe.Pointer(AsObjectP(p1).HealthData))) * float64(v20))
				*(*uint16)(unsafe.Pointer(AsObjectP(p1).HealthData)) = uint16(nox_float2int(v15))
				v16 := C.float(float64(AsObjectP(p1).HealthData.Max) * float64(v20))
				AsObjectP(p1).HealthData.Max = uint16(nox_float2int(v16))
			}
		}
	}
	type weaponInitData struct {
		_    [8]byte
		Mod1 uint32
		Mod2 uint32
	}
	v5 := uint32(AsObjectP(p1).TypeInd)
	if v5 == memmap.Uint32(0x5D4594, 2491660) {
		v6 := nox_xxx_modifGetIdByName_413290(internCStr("Lightning4"))
		(*weaponInitData)(v2).Mod1 = uint32(uintptr(nox_xxx_modifGetDescById_413330(v6)))
	} else if v5 == memmap.Uint32(0x5D4594, 2491664) {
		v7 := nox_xxx_modifGetIdByName_413290(internCStr("Vampirism2"))
		(*weaponInitData)(v2).Mod1 = uint32(uintptr(nox_xxx_modifGetDescById_413330(v7)))
		v8 := nox_xxx_modifGetIdByName_413290(internCStr("Lightning3"))
		(*weaponInitData)(v2).Mod2 = uint32(uintptr(nox_xxx_modifGetDescById_413330(v8)))
	}
	if uint32(AsObjectP(p1).ObjClass)&0x1000000 != 0 {
		v9 := uint32(AsObjectP(p1).ObjSubClass)
		if v9&0x82 != 0 {
			ammo := (*mapAmmoUse)(AsObjectP(p1).UseData.Ptr)
			var v11 C.double
			if nox_common_gameFlags_check_40A5C0(4096) {
				v11 = nox_xxx_gamedataGetFloat_419D40(internCStr("DefaultAmmoAmountQuest"))
			} else {
				v11 = nox_xxx_gamedataGetFloat_419D40(internCStr("DefaultAmmoAmount"))
			}
			v17 := C.float(v11)
			v12 := uint8(nox_float2int(v17))
			ammo.Field1 = v12
			ammo.Field2 = 0
			ammo.Field0 = v12
		} else if v9&0xC != 0 {
			(*mapAmmoUse)(AsObjectP(p1).UseData.Ptr).Field0 = 0
		}
	}
	if !nox_common_gameFlags_check_40A5C0(4096) {
		return 0
	}
	result := C.int(uint32(AsObjectP(p1).ObjClass))
	if result&0x1000 != 0 && uint32(AsObjectP(p1).ObjSubClass)&0x47F0000 != 0 {
		v14 := AsObjectP(p1).UseData.Ptr
		v21 := float32(nox_xxx_gamedataGetFloat_419D40(internCStr("QuestStaffChargeMultiplier")))
		if uint32(AsObjectP(p1).ObjSubClass)&0x40000 != 0 {
			v21 = v21 + v21
		}
		v18 := C.float(float64((*mapWeaponUse)(v14).Limit) * float64(v21))
		(*mapWeaponUse)(v14).Limit = uint8(nox_float2int(v18))
		v19 := C.float(float64((*mapWeaponUse)(v14).Current) * float64(v21))
		result = C.int(nox_float2int(v19))
		(*mapWeaponUse)(v14).Current = uint8(result)
	}
	return result
}

//export nox_xxx_playerHandleElimDeath_54D7A0
func nox_xxx_playerHandleElimDeath_54D7A0(a1, a2 C.int) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	var v3 unsafe.Pointer
	var v4, v8 *nox_team_t
	v9 := AsObjectP(p1).UpdateData
	if nox_xxx_servObjectHasTeam_419130(a1+48) != 0 {
		v8 = nox_xxx_getTeamByID_418AB0(int(uint8(AsObjectP(p1).TeamVal.ID)))
	}
	if p2 != nil {
		v3 = obj2.UpdateData
		if nox_xxx_servObjectHasTeam_419130(a2+48) != 0 {
			v4 = nox_xxx_getTeamByID_418AB0(int(uint8(AsObjectP(p2).TeamVal.ID)))
		}
	}
	if a2 == a1 {
		nox_xxx_playerSubLessons_4D8EC0(a1, 1)
		C.nox_xxx_playerIncrementElimDeath_4D8D40(a1)
		nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p1))
		if v8 != nil {
			t8 := (*server.Team)(unsafe.Pointer(v8))
			nox_xxx_netChangeTeamID_419090(C.int(uintptr(unsafe.Pointer(t8))), C.int(t8.Lessons+1))
		}
		if C.dword_5d4594_2650652 != 0 && v3 != nil {
			C.sub_425CA0(C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v3).Player)))), C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v3).Player)))))
		}
		return
	}
	if p2 != nil {
		if byte(obj2.ObjClass)&4 != 0 {
			if v4 != nil {
				if v4 == v8 {
					nox_xxx_playerSubLessons_4D8EC0(a2, 1)
					nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p2))
					if C.dword_5d4594_2650652 != 0 && v3 != nil {
						C.sub_425CA0(C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v3).Player)))), C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v3).Player)))))
					}
					goto label32
				}
			} else if v8 == nil {
				nox_xxx_changeScore_4D8E90(a2, 1)
				nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p2))
				if C.dword_5d4594_2650652 != 0 && v3 != nil && v9 != nil {
					C.sub_425CA0(C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v3).Player)))), C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v9).Player)))))
				}
				goto label32
			}
			nox_xxx_changeScore_4D8E90(a2, 1)
			nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p2))
			if C.dword_5d4594_2650652 != 0 && v3 != nil && v9 != nil {
				C.sub_425CA0(C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v3).Player)))), C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v9).Player)))))
			}
		}
	} else if C.dword_5d4594_2650652 != 0 && v9 != nil {
		C.sub_425CA0(C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v9).Player)))), C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v9).Player)))))
	}
label32:
	C.nox_xxx_playerIncrementElimDeath_4D8D40(a1)
	nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(p1))
	if v8 != nil {
		t8 := (*server.Team)(unsafe.Pointer(v8))
		nox_xxx_netChangeTeamID_419090(C.int(uintptr(unsafe.Pointer(t8))), C.int(t8.Lessons+1))
	}
}

func aiDebugPrintf271(fmt *C.char, frame C.uint32_t, name *C.char, id C.int) {
	nox_ai_debug_printf_5341A0(fmt, frame, name, id)
}
