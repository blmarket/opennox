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
	if noxflags.HasGame(4096) && (asPlayerUpdate(v5).Field78 != 0 || asPlayerUpdate(v5).Field79 != 0) {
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
	if *(*uint8)(v6) == 0 && !noxflags.HasGame(4096) {
		return
	}
	if uint8(asPlayerUpdate(v5).Player.PlayerClass()) == 1 {
		for it := AsObjectP(p2).Field129; it != nil; it = it.Field128 {
			if uint32(it.TypeInd) == uint32(C.dword_5d4594_1567960) && it.InvHolder == nil {
				nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(unsafe.Pointer(it)))
				v8 := uint8(asPlayerUpdate(v5).CurTraps)
				if v8 != 0 {
					asPlayerUpdate(v5).CurTraps = asPlayerUpdate(v5).CurTraps&^0xff | uint32(v8-1)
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
			pl := asPlayerUpdate(v5).Player
			if pl.Field4696 < v14 {
				pl.Field4696 = v14
				C.sub_4D7450(C.int(pl.PlayerInd), C.short(pl.Field4696))
			}
			asPlayerUpdate(v5).Field78 = uint32(a1)
			asPlayerUpdate(v5).Field79 = 0
			C.nox_xxx_playerSetState_4FA020((*C.nox_object_t)(p2), 13)
			C.nox_xxx_playerGoObserver_4E6860((*C.nox_playerInfo)(unsafe.Pointer(asPlayerUpdate(v5).Player)), 0, 0)
			C.nox_xxx_netInformTextMsg2_4DA180(18, (*C.uint8_t)(unsafe.Pointer(&AsObjectP(p2).NetCode)))
			v9 = C.sub_4E9010()
		} else if v13&2 != 0 {
			asPlayerUpdate(v5).Field78 = 0
			asPlayerUpdate(v5).Field79 = uint32(a1)
			C.sub_4D75F0(C.int(s.Frame()))
			C.nox_xxx_playerSetState_4FA020((*C.nox_object_t)(p2), 13)
			C.nox_xxx_playerGoObserver_4E6860((*C.nox_playerInfo)(unsafe.Pointer(asPlayerUpdate(v5).Player)), 0, 0)
			for j := nox_xxx_getFirstPlayerUnit_4DA7C0(); j != nil; j = nox_xxx_getNextPlayerUnit_4DA7F0(j) {
				pj := unsafe.Pointer(j)
				if pj != p2 {
					C.nox_xxx_netInformTextMsg_4DA0F0(C.int(asPlayerUpdate(AsObjectP(pj).UpdateData).Player.PlayerInd), 19, (*C.int)(unsafe.Pointer(&AsObjectP(p2).NetCode)))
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
	if a2 != 0 && byte(AsObjectP(p2).ObjClass)&4 != 0 && asPlayerUpdate(AsObjectP(p2).UpdateData).ManaCur != 0 {
		C.nox_xxx_playerManaSub_4EEBF0(a2, C.int(*(*uint8)(AsObjectP(p1).CollideData)))
		if s.Frame()-uint32(int32(int16(AsObjectP(p1).Field542))) > uint32(int32(s.TickRate())>>1) {
			nox_xxx_aud_501960(228, (*C.nox_object_t)(p1), 0, 0)
			AsObjectP(p1).Field542 = uint16(s.Frame())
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
		st88 := uint8(asPlayerUpdate(v6).State)
		checkShield := false
		skipSword := false
		if st88 == 16 {
			checkShield = true
		} else if st88 == 1 && C.nox_common_mapPlrActionToStateId_4FA2B0((*C.nox_object_t)(p2)) == 45 {
			v10 := uint8(asPlayerUpdate(v6).Player.ArmorEquip >> 24)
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
			v7 := asPlayerUpdate(v6).Player.WeaponEquip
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
				asPlayerUpdate(v6).Field59_0 = uint8(*r1 - 1)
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
	ud := (*spellFlyUpdate341)(v5)
	if ud.Target == uint32(a2) {
		v12, freeV12 := alloc.New(server.SpellAcceptArg{})
		defer freeV12()
		v12.Obj = (*server.Object)(intPtr(a2))
		C.nox_xxx_spellAccept_4FD400(C.int(ud.SpellID), (*C.nox_object_t)(u32Ptr(ud.Owner)), (*C.nox_object_t)(u32Ptr(ud.Caster)), (*C.nox_object_t)(p1), unsafe.Pointer(v12), C.int(ud.SpellLvl))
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
	if !noxflags.HasGame(2048) || uint8(AsObjectP(unsafe.Pointer(nox_xxx_getFirstPlayerUnit_4DA7C0())).ObjFlags)&2 != 2 {
		C.nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&(*server.MonsterUpdateData)(v2).ScriptCollision), p2, p1, 21)
		if a2 != 0 && byte(AsObjectP(p2).ObjClass)&6 != 0 && C.nox_xxx_unitsHaveSameTeam_4EC520((*C.nox_object_t)(p1), (*C.nox_object_t)(p2)) == 0 {
			if uint32(AsObjectP(p2).ObjFlags)&0x8000 == 0 {
				asMonsterUpdate(v2).Field544 = AsObjectP(p2)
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
		if v3 != nil && a2 != 0 && byte(AsObjectP(unsafe.Pointer(v3)).ObjClass)&4 != 0 && byte(AsObjectP(p2).ObjClass)&4 != 0 && C.nox_xxx_unitIsEnemyTo_5330C0(v3, (*C.nox_object_t)(p2)) == 0 {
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
		v12.field_0 = C.float(AsObjectP(p1).VelVec.X)
		v12.field_4 = C.float(AsObjectP(p1).VelVec.Y)
		v5 := C.nox_xxx_math_509ED0(v12)
		freeV12()
		AsObjectP(p1).Direction2 = server.Dir16(uint16(v5))
		AsObjectP(p1).VelVec.X = float32(float64(AsObjectP(p1).VelVec.X) * 0.5)
		AsObjectP(p1).VelVec.Y = float32(float64(AsObjectP(p1).VelVec.Y) * 0.5)
		v7 := (*C.int2)(unsafe.Pointer(uintptr(C.sub_537760())))
		if v7 != nil {
			C.nox_xxx_damageToMap_534BC0(v7.field_0, v7.field_4, C.int(memmap.Int32(0x5D4594, 1567968)), 7, (*C.nox_object_t)(p1))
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
		if v5 != nil && a2 != 0 && byte(AsObjectP(unsafe.Pointer(v5)).ObjClass)&4 != 0 && byte(AsObjectP(p2).ObjClass)&4 != 0 && C.nox_xxx_unitIsEnemyTo_5330C0(v5, (*C.nox_object_t)(p2)) == 0 {
			return
		}
	}
	if v4 {
		b0 := uint32(*(*uint8)(v3))
		v7 := float32(float64(b0) * 0.66666669)
		C.nox_xxx_mapPushUnitsAround_52E040(unsafe.Pointer(&AsObjectP(p1).PosVec), C.float(v7), 0, 50.0, (*C.nox_object_t)(p1), 0, 0)
		if a2 != 0 {
			v11 := C.int(b0 >> 1)
			v6 := C.nox_xxx_findParentChainPlayer_4EC580((*C.nox_object_t)(p1))
			C.g341_call_v5(C.uintptr_t(uintptr(AsObjectP(p2).Damage)), a2, C.int(uintptr(unsafe.Pointer(v6))), a1, v11, 1)
		}
		v14 := uint32(*(*uint8)(v3))
		v10 := int(v14 >> 1)
		var v9 float32
		if !noxflags.HasGame(2048) {
			v9 = math.Float32frombits(1097859072) // 15.0
		}
		v8 := float32(float64(int32(v14)) * 0.33333334)
		nox_xxx_mapDamageUnitsAround_4E25B0((*C.float)(unsafe.Pointer(&AsObjectP(p1).PosVec)), C.float(v8), C.float(v9), v10, 1, (*nox_object_t)(p1), (*nox_object_t)(p2))
		C.nox_xxx_netSparkExplosionFx_5231B0((*C.float)(unsafe.Pointer(&AsObjectP(p1).PosVec)), C.char(*(*uint8)(v3)))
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
			if uint8(AsObjectP(pi).ObjClass)&0x40 != 0 && C.GoString(C.nox_xxx_getUnitName_4E39D0((*C.nox_object_t)(pi))) == "SilverKey" {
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
	if v6 := uintptr(uint32(uintptr(AsObjectP(p1).Death))); v6 != 0 {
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
