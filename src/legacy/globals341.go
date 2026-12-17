package legacy

/*
#include <string.h>
#include "GAME1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5_2.h"
#include "server__script__script.h"

extern uint32_t dword_5d4594_1567960;
extern uint64_t qword_5d4594_1567940;
extern unsigned int gameex_flags;
extern void sub_4DCBF0(int a1);

static void g341_call_v5(uintptr_t fn, int a, int b, int c, int d, int e) {
	((void (*)(int, int, int, int, int))fn)(a, b, c, d, e);
}
static void g341_call_v1(uintptr_t fn, uint32_t* a) {
	((void (*)(uint32_t*))fn)(a);
}
*/
import "C"
import (
	"math"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_collideExit_4E9090
func nox_xxx_collideExit_4E9090(a1, a2, a3 C.int) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	s := GetServer().S()
	if C.dword_5d4594_1567960 == 0 {
		cs, freeCs := alloc.CString("Glyph")
		C.dword_5d4594_1567960 = C.uint32_t(nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs))))
		freeCs()
	}
	if a2 == 0 || byte(AsObjectP(p2).ObjClass)&4 == 0 {
		return
	}
	v5 := AsObjectP(p2).UpdateData
	v6 := AsObjectP(p1).CollideData
	v19 := (*C.char)(v6)
	if noxflags.HasGame(4096) && (ldU32(v5, 312) != 0 || ldU32(v5, 316) != 0) {
		return
	}
	if byte(AsObjectP(p1).ObjSubClass)&2 != 0 && C.sub_4D75E0() == 0 {
		return
	}
	if C.sub_4DCC90() == 1 {
		return
	}
	if C.sub_4DCC10((*C.nox_object_t)(p2)) == 0 {
		return
	}
	if C.nox_xxx_checkGameFlagPause_413A50() == 1 {
		return
	}
	if ldU8(v6, 0) == 0 && !noxflags.HasGame(4096) {
		return
	}
	if ldU8(ldPtr(v5, 276), 2251) == 1 {
		for i := uintptr(ldU32(p2, 516)); i != 0; i = uintptr(ldU32(unsafe.Pointer(i), 512)) {
			pi := unsafe.Pointer(i)
			if uint32(ldU16(pi, 4)) == uint32(C.dword_5d4594_1567960) && ldU32(pi, 492) == 0 {
				nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(pi))
				v8 := ldU8(v5, 244)
				if v8 != 0 {
					stU8(v5, 244, v8-1)
				}
			}
		}
	}
	C.sub_4DCBF0(1)
	if noxflags.HasGame(2048) {
		cs, freeCs := alloc.CString("WORKING")
		C.nox_setSaveFileName_4DB130((*C.char)(unsafe.Pointer(cs)))
		freeCs()
		C.sub_4DB170(1, p1, 0)
		return
	}
	v9 := C.int(1)
	var v10 *C.char
	if noxflags.HasGame(4096) {
		v10 = C.nox_xxx_getQuestMapFile_4D0F60()
		v19 = v10
	} else {
		v10 = v19
	}
	if noxflags.HasGame(4096) {
		for v11 := C.int(1); v11 < 6; v11++ {
			if C.nox_common_playerIsAbilityActive_4FC250((*C.nox_object_t)(p2), v11) != 0 {
				sub_4FC300((*nox_object_t)(p2), int(v11))
			}
		}
		v13 := uint32(AsObjectP(p1).ObjSubClass)
		if v13&1 != 0 {
			v14 := uint32(C.nox_game_getQuestStage_4E3CC0()) + 1
			C.sub_4D60E0(a2)
			v15 := ldPtr(v5, 276)
			if ldU32(v15, 4696) < v14 {
				stU32(v15, 4696, v14)
				C.sub_4D7450(C.int(ldU8(ldPtr(v5, 276), 2064)), C.short(ldU32(ldPtr(v5, 276), 4696)))
			}
			stU32(v5, 312, uint32(a1))
			stU32(v5, 316, 0)
			C.nox_xxx_playerSetState_4FA020((*C.nox_object_t)(p2), 13)
			C.nox_xxx_playerGoObserver_4E6860((*C.nox_playerInfo)(ldPtr(v5, 276)), 0, 0)
			C.nox_xxx_netInformTextMsg2_4DA180(18, (*C.uint8_t)(unsafe.Pointer(&AsObjectP(p2).NetCode)))
			v9 = C.sub_4E9010()
		} else if v13&2 != 0 {
			stU32(v5, 312, 0)
			stU32(v5, 316, uint32(a1))
			C.sub_4D75F0(C.int(s.Frame()))
			C.nox_xxx_playerSetState_4FA020((*C.nox_object_t)(p2), 13)
			C.nox_xxx_playerGoObserver_4E6860((*C.nox_playerInfo)(ldPtr(v5, 276)), 0, 0)
			for j := nox_xxx_getFirstPlayerUnit_4DA7C0(); j != nil; j = nox_xxx_getNextPlayerUnit_4DA7F0(j) {
				pj := unsafe.Pointer(j)
				if pj != p2 {
					C.nox_xxx_netInformTextMsg_4DA0F0(C.int(ldU8(ldPtr(AsObjectP(pj).UpdateData, 276), 2064)), 19, (*C.int)(unsafe.Pointer(&AsObjectP(p2).NetCode)))
				}
			}
			cs, freeCs := alloc.CString("objcoll.c:PlayerEntersWarp")
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), (*C.char)(unsafe.Pointer(cs)), 0)
			freeCs()
			v9 = C.int(bool2int(bool(C.nox_server_questMaybeWarp_4E8F60())))
		}
		nox_xxx_aud_501960(1003, (*C.nox_object_t)(p1), 0, 0)
		if byte(AsObjectP(p1).ObjSubClass)&2 == 0 && v9 == 0 {
			sub_4E8E60()
		}
		C.strcpy((*C.char)(memmap.PtrOff(0x5D4594, 1567844)), v19)
		if v9 != 1 {
			return
		}
		v10 = v19
	}
	if v10 != nil && *(*byte)(unsafe.Pointer(v10)) != 0 {
		if byte(AsObjectP(p1).ObjSubClass)&2 != 0 {
			v17 := C.nox_game_getQuestStage_4E3CC0()
			v18 := C.nox_server_questNextStageThreshold_4D74F0(v17)
			C.nox_game_setQuestStage_4E3CD0(v18 - 1)
			C.sub_4D76E0(1)
			C.sub_4D60B0()
		}
		C.nox_xxx_mapLoad_4D2450(v10)
	}
}

//export nox_xxx_collideManadrain_4E9490
func nox_xxx_collideManadrain_4E9490(a1, a2 C.int) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	s := GetServer().S()
	if a2 != 0 && byte(AsObjectP(p2).ObjClass)&4 != 0 && ldU16(AsObjectP(p2).UpdateData, 4) != 0 {
		C.nox_xxx_playerManaSub_4EEBF0(a2, C.int(ldU8(AsObjectP(p1).CollideData, 0)))
		if s.Frame()-uint32(int32(int16(ldU16(p1, 542)))) > uint32(int32(s.TickRate())>>1) {
			nox_xxx_aud_501960(228, (*C.nox_object_t)(p1), 0, 0)
			stU16(p1, 542, uint16(s.Frame()))
		}
	}
}

//export nox_xxx_spellFlyCollide_4E9500
func nox_xxx_spellFlyCollide_4E9500(a1, a2 C.int, a3 *C.float) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	v5 := AsObjectP(p1).UpdateData
	if a2 == 0 {
		if a3 != nil {
			C.nox_xxx_collideReflect_57B810(a3, C.int(uintptr(unsafe.Pointer(&AsObjectP(p1).VelVec))))
		}
		return
	}
	if uint32(AsObjectP(p2).ObjFlags)&0x8020 != 0 {
		return
	}
	if byte(AsObjectP(p2).ObjClass)&4 != 0 {
		v6 := AsObjectP(p2).UpdateData
		st88 := ldU8(v6, 88)
		checkShield := false
		skipSword := false
		if st88 == 16 {
			checkShield = true
		} else if st88 == 1 && C.nox_common_mapPlrActionToStateId_4FA2B0((*C.nox_object_t)(p2)) == 45 {
			v10 := ldU8(ldPtr(v6, 276), 3)
			if v10 == 1 || v10 == 2 {
				if C.gameex_flags&0x10 != 0 {
					checkShield = true
				} else {
					skipSword = true
				}
			}
		}
		if checkShield {
			if C.nox_server_testTwoPointsAndDirection_4E6E50((*C.float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)), C.int(int16(uint16(AsObjectP(p2).Direction1))), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PrevPos)))&1 != 0 {
				nox_xxx_aud_501960(878, (*C.nox_object_t)(p2), 0, 0)
				C.nox_xxx_projectileReflect_4E0A70(a1, a2)
				C.nox_xxx_changeOwner_52BE40((*C.nox_object_t)(p1), (*C.nox_object_t)(p2))
				return
			}
		}
		if !skipSword && (st88 == 13 || (st88 == 0 && C.gameex_flags&0x4 != 0)) {
			v7 := ldU32(ldPtr(v6, 276), 4)
			if v7&0x400 != 0 && C.nox_server_testTwoPointsAndDirection_4E6E50((*C.float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)), C.int(int16(uint16(AsObjectP(p2).Direction1))), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PrevPos)))&1 != 0 {
				v8 := nox_common_randomInt_415FA0(18, 20)
				nox_xxx_aud_501960(890, (*C.nox_object_t)(p2), 0, 0)
				C.nox_xxx_projectileReflect_4E0A70(a1, a2)
				C.nox_xxx_changeOwner_52BE40((*C.nox_object_t)(p1), (*C.nox_object_t)(p2))
				C.nox_xxx_playerSetState_4FA020((*C.nox_object_t)(p2), C.int(v8))
				v9 := C.nox_common_mapPlrActionToStateId_4FA2B0((*C.nox_object_t)(p2))
				r1, freeR1 := alloc.New(C.int(0))
				r2, freeR2 := alloc.New(C.int(0))
				C.nox_xxx_animPlayerGetFrameRange_4F9F90(v9, r1, r2)
				stU8(v6, 236, uint8(*r1-1))
				freeR1()
				freeR2()
			}
		}
		if C.nox_xxx_checkInversionEffect_4FA4F0(a2, a1) != 0 {
			C.nox_xxx_changeOwner_52BE40((*C.nox_object_t)(p1), (*C.nox_object_t)(p2))
			return
		}
		if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p2), 27) != 0 &&
			C.nox_server_testTwoPointsAndDirection_4E6E50((*C.float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)), C.int(int16(uint16(AsObjectP(p2).Direction1))), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))&1 != 0 {
			C.nox_xxx_changeOwner_52BE40((*C.nox_object_t)(p1), (*C.nox_object_t)(p2))
			nox_xxx_aud_501960(122, (*C.nox_object_t)(p2), 0, 0)
			return
		}
	}
	if ldU32(v5, 4) == uint32(a2) {
		v12, freeV12 := alloc.New(server.SpellAcceptArg{})
		defer freeV12()
		v12.Obj = (*server.Object)(intPtr(a2))
		C.nox_xxx_spellAccept_4FD400(C.int(ldU32(v5, 12)), (*C.nox_object_t)(ldPtr(v5, 8)), (*C.nox_object_t)(ldPtr(v5, 0)), (*C.nox_object_t)(p1), unsafe.Pointer(v12), C.int(ldU32(v5, 16)))
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	} else {
		C.nox_xxx_projectileReflect_4E0A70(a1, a2)
	}
}

//export nox_xxx_collideBomb_4E96F0
func nox_xxx_collideBomb_4E96F0(a1, a2 C.int) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	v2 := AsObjectP(p1).UpdateData
	if !noxflags.HasGame(2048) || ldU8(unsafe.Pointer(nox_xxx_getFirstPlayerUnit_4DA7C0()), 16)&2 != 2 {
		C.nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&(*server.MonsterUpdateData)(v2).ScriptCollision), p2, p1, 21)
		if a2 != 0 && byte(AsObjectP(p2).ObjClass)&6 != 0 && C.nox_xxx_unitsHaveSameTeam_4EC520((*C.nox_object_t)(p1), (*C.nox_object_t)(p2)) == 0 {
			if uint32(AsObjectP(p2).ObjFlags)&0x8000 == 0 {
				stU32(v2, 2176, uint32(a2))
				C.nox_xxx_unitDamageClear_4EE5E0((*C.nox_object_t)(p1), 999)
			}
		}
	}
}

//export nox_xxx_collideBoom_4E9770
func nox_xxx_collideBoom_4E9770(a1, a2 C.int, a3 *C.float) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	s := GetServer().S()
	if memmap.Uint32(0x5D4594, 1567964) == 0 {
		*memmap.PtrUint32(0x5D4594, 1567968) = uint32(nox_float2int(C.float(float32(s.Balance.Float("MagicMissileDamage")))))
		*memmap.PtrUint32(0x5D4594, 1567972) = uint32(nox_float2int(C.float(float32(s.Balance.Float("MagicMissileSplashDamage")))))
		*memmap.PtrFloat32(0x5D4594, 1567976) = float32(s.Balance.Float("MagicMissileRange"))
		*memmap.PtrFloat32(0x5D4594, 1567980) = float32(s.Balance.Float("MagicMissilePushRange"))
		*memmap.PtrFloat32(0x5D4594, 1567984) = float32(s.Balance.Float("MagicMissileForce"))
		*memmap.PtrUint32(0x5D4594, 1567964) = 1
	}
	if noxflags.HasGame(4096) {
		v3 := C.nox_xxx_findParentChainPlayer_4EC580((*C.nox_object_t)(p1))
		if v3 != nil && a2 != 0 && ldU8(unsafe.Pointer(v3), 8)&4 != 0 && byte(AsObjectP(p2).ObjClass)&4 != 0 && C.nox_xxx_unitIsEnemyTo_5330C0(v3, (*C.nox_object_t)(p2)) == 0 {
			return
		}
	}
	if a1 != 0 {
		C.nox_xxx_netSendPointFx_522FF0(C.char(-122), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))
	}
	if a2 != 0 {
		if byte(AsObjectP(p2).ObjClass)&4 != 0 {
			if C.nox_xxx_checkInversionEffect_4FA4F0(a2, a1) != 0 {
				C.nox_xxx_changeOwner_52BE40((*C.nox_object_t)(p1), (*C.nox_object_t)(p2))
				return
			}
			if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p2), 27) != 0 &&
				C.nox_server_testTwoPointsAndDirection_4E6E50((*C.float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)), C.int(int16(uint16(AsObjectP(p2).Direction1))), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))&1 != 0 {
				C.nox_xxx_changeOwner_52BE40((*C.nox_object_t)(p1), (*C.nox_object_t)(p2))
				nox_xxx_aud_501960(122, (*C.nox_object_t)(p2), 0, 0)
				return
			}
		}
		v9 := C.int(memmap.Uint32(0x5D4594, 1567968))
		v8 := C.nox_xxx_findParentChainPlayer_4EC580((*C.nox_object_t)(p1))
		C.g341_call_v5(C.uintptr_t(uintptr(AsObjectP(p2).Damage)), a2, C.int(uintptr(unsafe.Pointer(v8))), a1, v9, 7)
		nox_xxx_sMakeScorch_537AF0((*C.float)(unsafe.Pointer(&AsObjectP(p2).PosVec)), 0)
	} else if a3 != nil {
		C.nox_xxx_collideReflect_57B810(a3, C.int(uintptr(unsafe.Pointer(&AsObjectP(p1).VelVec))))
		v12, freeV12 := alloc.New(C.float2{})
		v12.field_0 = C.float(ldF32(p1, 80))
		v12.field_4 = C.float(ldF32(p1, 84))
		v5 := C.nox_xxx_math_509ED0(v12)
		freeV12()
		stU16(p1, 126, uint16(v5))
		stF32(p1, 80, float32(float64(ldF32(p1, 80))*0.5))
		stF32(p1, 84, float32(float64(ldF32(p1, 84))*0.5))
		v7 := unsafe.Pointer(uintptr(C.sub_537760()))
		if v7 != nil {
			C.nox_xxx_damageToMap_534BC0(C.int(ldU32(v7, 0)), C.int(ldU32(v7, 4)), C.int(memmap.Int32(0x5D4594, 1567968)), 7, (*C.nox_object_t)(p1))
		}
		return
	}
	nox_xxx_mapDamageUnitsAround_4E25B0((*C.float)(unsafe.Pointer(&AsObjectP(p1).PosVec)), C.float(memmap.Float32(0x5D4594, 1567976)), 5.0, int(memmap.Int32(0x5D4594, 1567972)), 7, (*nox_object_t)(p1), nil)
	C.nox_xxx_mapPushUnitsAround_52E040(unsafe.Pointer(&AsObjectP(p1).PosVec), C.float(memmap.Float32(0x5D4594, 1567980)), C.float(memmap.Float32(0x5D4594, 1567980)), C.float(memmap.Float32(0x5D4594, 1567984)), (*C.nox_object_t)(p1), 0, 0)
	nox_xxx_aud_501960(84, (*C.nox_object_t)(p1), 0, 0)
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
}

//export nox_xxx_fireballCollide_4E9AC0
func nox_xxx_fireballCollide_4E9AC0(a1, a2 C.int) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	v3 := AsObjectP(p1).CollideData
	v4 := true
	if a2 != 0 && nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p2), 27) != 0 &&
		C.nox_server_testTwoPointsAndDirection_4E6E50((*C.float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)), C.int(int16(uint16(AsObjectP(p2).Direction1))), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))&1 != 0 {
		C.nox_xxx_projectileReflect_4E0A70(a1, a2)
		C.nox_xxx_unitClearOwner_4EC300((*C.nox_object_t)(p1))
		C.nox_xxx_unitSetOwner_4EC290((*C.nox_object_t)(p2), (*C.nox_object_t)(p1))
		v4 = false
		nox_xxx_aud_501960(122, (*C.nox_object_t)(p2), 0, 0)
	}
	if noxflags.HasGame(4096) {
		v5 := C.nox_xxx_findParentChainPlayer_4EC580((*C.nox_object_t)(p1))
		if v5 != nil && a2 != 0 && ldU8(unsafe.Pointer(v5), 8)&4 != 0 && byte(AsObjectP(p2).ObjClass)&4 != 0 && C.nox_xxx_unitIsEnemyTo_5330C0(v5, (*C.nox_object_t)(p2)) == 0 {
			return
		}
	}
	if v4 {
		b0 := uint32(ldU8(v3, 0))
		v7 := float32(float64(b0) * 0.66666669)
		C.nox_xxx_mapPushUnitsAround_52E040(unsafe.Pointer(&AsObjectP(p1).PosVec), C.float(v7), 0, 50.0, (*C.nox_object_t)(p1), 0, 0)
		if a2 != 0 {
			v11 := C.int(b0 >> 1)
			v6 := C.nox_xxx_findParentChainPlayer_4EC580((*C.nox_object_t)(p1))
			C.g341_call_v5(C.uintptr_t(uintptr(AsObjectP(p2).Damage)), a2, C.int(uintptr(unsafe.Pointer(v6))), a1, v11, 1)
		}
		v14 := uint32(ldU8(v3, 0))
		v10 := int(v14 >> 1)
		var v9 float32
		if !noxflags.HasGame(2048) {
			v9 = math.Float32frombits(1097859072) // 15.0
		}
		v8 := float32(float64(int32(v14)) * 0.33333334)
		nox_xxx_mapDamageUnitsAround_4E25B0((*C.float)(unsafe.Pointer(&AsObjectP(p1).PosVec)), C.float(v8), C.float(v9), v10, 1, (*nox_object_t)(p1), (*nox_object_t)(p2))
		C.nox_xxx_netSparkExplosionFx_5231B0((*C.float)(unsafe.Pointer(&AsObjectP(p1).PosVec)), C.char(ldU8(v3, 0)))
		nox_xxx_aud_501960(42, (*C.nox_object_t)(p1), 0, 0)
		nox_xxx_sMakeScorch_537AF0((*C.float)(unsafe.Pointer(&AsObjectP(p1).PosVec)), 2)
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	}
}

//export nox_xxx_collideChest_4E9C40
func nox_xxx_collideChest_4E9C40(a1 *C.uint32_t, a2 C.int) {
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
		for i := nox_xxx_inventoryGetFirst_4E7980(a2); i != 0; i = nox_xxx_inventoryGetNext_4E7990(i) {
			pi := intPtr(i)
			if ldU8(pi, 8)&0x40 != 0 && C.GoString(C.nox_xxx_getUnitName_4E39D0((*C.nox_object_t)(pi))) == "SilverKey" {
				nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(pi))
				nox_xxx_aud_501960(234, (*C.nox_object_t)(p1), 0, 0)
				found = true
				break
			}
		}
		if !found {
			if uint64(nox_platform_get_ticks())-uint64(C.qword_5d4594_1567940) > 0x5DC {
				nox_xxx_aud_501960(1012, (*C.nox_object_t)(p1), 0, 0)
				cs, freeCs := alloc.CString("objcoll.c:ChestLockedSilver")
				nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), (*C.char)(unsafe.Pointer(cs)), 0)
				freeCs()
				C.qword_5d4594_1567940 = C.uint64_t(nox_platform_get_ticks())
			}
			return
		}
	}
	if v6 := uintptr(ldU32(p1, 181*4)); v6 != 0 {
		C.g341_call_v1(C.uintptr_t(v6), a1)
	}
	C.nox_xxx_chest_4EDF00(C.int(uintptr(p1)), a2)
	C.nox_xxx_dropAllItems_4EDA40(a1)
}

//export nox_xxx_collideSulphurShot_4E9E50
func nox_xxx_collideSulphurShot_4E9E50(a1, a2, a3 C.int) {
	if a1 != 0 && !noxflags.HasGame(4) {
		C.nox_xxx_netSendPointFx_522FF0(C.char(-120), (*C.float2)(unsafe.Pointer(&AsObjectP(intPtr(a1)).PosVec)))
	}
	C.nox_xxx_collideSulphurShot2_4E9D80(a1, a2, (*C.float)(intPtr(a3)))
}
