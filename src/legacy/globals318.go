package legacy

/*
#include <math.h>
#include <stdlib.h>
#include <string.h>
#include "defs.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "GAME5_2.h"
#include "common__magic__speltree.h"
#include "common__net_list.h"
#include "server__magic__plyrspel.h"
#include "server__script__script.h"
#include "operators.h"

extern unsigned int dword_5d4594_2650652;
extern uint32_t dword_5d4594_1569672;
extern void* nox_alloc_magicEnt_1569668;
extern int nox_cheat_charmall;

extern uint32_t gameFrame();
extern uint32_t gameFPS();
extern int nox_common_randomInt_415FA0(int min, int max);
extern void* nox_xxx_objectTypeByIndHealthData(int a1);
extern void nox_xxx_updatePlayer_4F8100(nox_object_t* a1);

static void* g318_fn_4F8100() { return (void*)&nox_xxx_updatePlayer_4F8100; }
static void g318_inform_msg(int pl, int code) {
	nox_xxx_netInformTextMsg_4DA0F0(pl, 0, &code);
}
static void g318_call_dmg716(int a2, int a1, int dmg) {
	(*(void (**)(int, int, int, int, int))(a2 + 716))(a2, a1, a1, dmg, 9);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export sub_4F9AB0
func sub_4F9AB0(a1p *C.nox_object_t) C.int {
	p := uintptr(unsafe.Pointer(a1p))
	v1 := uintptr(*(*uint32)(unsafe.Pointer(p + 748)))
	idx := uintptr(*(*uint8)(unsafe.Pointer(v1 + 181)))
	v2 := uintptr(*(*uint32)(unsafe.Pointer(v1 + 4*idx + 168)))
	if v2 == 0 {
		return 0
	}
	var v7 C.float2
	v7.field_0 = C.float(*(*float32)(unsafe.Pointer(v2+56)) - *(*float32)(unsafe.Pointer(p+56)))
	v4 := float64(*(*float32)(unsafe.Pointer(v2+60)) - *(*float32)(unsafe.Pointer(p+60)))
	v7.field_4 = C.float(v4)
	if v4*float64(v7.field_4)+float64(v7.field_0)*float64(v7.field_0) >= 100.0 {
		*(*uint16)(unsafe.Pointer(p + 126)) = uint16(C.nox_xxx_math_509ED0(&v7))
		if C.nox_xxx_testUnitBuffs_4FF350(a1p, 3) != 0 {
			*(*uint16)(unsafe.Pointer(p + 126)) = uint16(C.nox_xxx_playerConfusedGetDirection_4F7A40(a1p))
		}
		v5 := uintptr(8 * int32(*(*int16)(unsafe.Pointer(p + 126))))
		spd := *(*float32)(unsafe.Pointer(p + 544))
		*(*float32)(unsafe.Pointer(p + 88)) += (*memmap.PtrFloat32(0x587000, 194136+v5)) * spd
		*(*float32)(unsafe.Pointer(p + 92)) += (*memmap.PtrFloat32(0x587000, 194140+v5)) * spd
		return 1
	}
	C.nox_xxx_delayedDeleteObject_4E5CC0((*C.nox_object_t)(unsafe.Pointer(v2)))
	*(*uint32)(unsafe.Pointer(v1 + 4*idx + 168)) = 0
	return 0
}

//export nox_xxx_playerInputAttack_4F9C70
func nox_xxx_playerInputAttack_4F9C70(a1p *C.nox_object_t) {
	if a1p == nil || C.nox_xxx_playerAimsAtEnemy_4F9DC0(C.int(uintptr(unsafe.Pointer(a1p)))) == 0 {
		return
	}
	a1 := (*[190]uint32)(unsafe.Pointer(a1p))
	v1 := uintptr(a1[187])
	v2 := *(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v1 + 276))) + 4))
	if v2 != 0 {
		if (v2&0x47F0000) != 0 && C.nox_common_mapPlrActionToStateId_4FA2B0(a1p) != 29 {
			wep := uintptr(*(*uint32)(unsafe.Pointer(v1 + 104)))
			v3 := uintptr(*(*uint32)(unsafe.Pointer(wep + 736)))
			if *(*uint8)(unsafe.Pointer(v3+108)) != 0 || *(*uint8)(unsafe.Pointer(v3+109)) == 0 {
				a1[34] = uint32(C.gameFrame())
				*(*uint8)(unsafe.Pointer(v1 + 236)) = 0
				C.nox_xxx_playerSetState_4FA020(a1p, 1)
				C.nox_xxx_useByNetCode_53F8E0(C.int(uintptr(unsafe.Pointer(a1p))), C.int(wep))
			} else if C.nox_xxx_playerSubStamina_4F7D30(a1p, 45) != 0 {
				*(*uint32)(unsafe.Pointer(v3 + 96)) |= 2
				a1[34] = uint32(C.gameFrame())
				*(*uint8)(unsafe.Pointer(v1 + 236)) = 0
				C.nox_xxx_playerSetState_4FA020(a1p, 1)
			}
		} else if *(*uint8)(unsafe.Pointer(v1 + 88)) != 1 {
			v5 := C.nox_xxx_weaponGetStaminaByType_4F7E80(C.int(v2))
			v6 := int8(v5)
			if C.nox_xxx_playerSubStamina_4F7D30(a1p, v5) != 0 {
				a1[34] = uint32(C.gameFrame())
				*(*uint8)(unsafe.Pointer(v1 + 236)) = 0
				if C.nox_xxx_playerSetState_4FA020(a1p, 1) == 0 {
					C.sub_4F7DB0(C.int(uintptr(unsafe.Pointer(a1p))), C.char(-int32(v6)))
				}
			}
		}
		C.nox_xxx_spellBuffOff_4FF5B0(a1p, 0)
		C.nox_xxx_spellBuffOff_4FF5B0(a1p, 23)
		C.nox_xxx_spellCancelDurSpell_4FEB10(67, a1p)
	} else if *(*uint8)(unsafe.Pointer(v1 + 88)) != 1 {
		C.nox_xxx_playerSetState_4FA020(a1p, 1)
	}
}

//export nox_xxx_playerAddGold_4FA590
func nox_xxx_playerAddGold_4FA590(a1 C.int, a2 C.int) *C.uint32_t {
	v2 := uintptr(*(*uint32)(unsafe.Pointer(uintptr(uint32(a1)) + 748)))
	pi := uintptr(*(*uint32)(unsafe.Pointer(v2 + 276)))
	*(*uint32)(unsafe.Pointer(pi + 2164)) += uint32(a2)
	return C.sub_56F920(C.int(*(*uint32)(unsafe.Pointer(pi + 4588))), a2)
}

//export nox_xxx_playerSubGold_4FA5D0
func nox_xxx_playerSubGold_4FA5D0(a1 C.int, a2 C.uint) *C.uint32_t {
	v2 := uintptr(*(*uint32)(unsafe.Pointer(uintptr(uint32(a1)) + 748)))
	v3 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 276)))
	v4 := *(*uint32)(unsafe.Pointer(v3 + 2164))
	if v4 >= uint32(a2) {
		*(*uint32)(unsafe.Pointer(v3 + 2164)) = v4 - uint32(a2)
	} else {
		*(*uint32)(unsafe.Pointer(v3 + 2164)) = 0
	}
	return C.sub_56F920(C.int(*(*uint32)(unsafe.Pointer(v3 + 4588))), C.int(-int32(a2)))
}

//export nox_object_setGold_4FA620
func nox_object_setGold_4FA620(a1p *C.nox_object_t, a2 C.int) {
	if a1p == nil {
		return
	}
	p := uintptr(unsafe.Pointer(a1p))
	if (*(*uint8)(unsafe.Pointer(p + 8)) & 4) == 0 {
		return
	}
	v3 := uintptr(*(*uint32)(unsafe.Pointer(p + 748)))
	v4 := uintptr(*(*uint32)(unsafe.Pointer(v3 + 276)))
	if a2 >= 0 || *(*uint32)(unsafe.Pointer(v4+2164)) >= uint32(-int32(a2)) {
		*(*uint32)(unsafe.Pointer(v4 + 2164)) += uint32(a2)
		C.sub_56F920(C.int(*(*uint32)(unsafe.Pointer(v4 + 4588))), a2)
	} else {
		*(*uint32)(unsafe.Pointer(v4 + 2164)) = 0
		C.nox_xxx_playerResetProtectionCRC_56F7D0(C.int(*(*uint32)(unsafe.Pointer(v4 + 4588))), 0)
	}
}

//export nox_xxx_playerBotCreate_4FA700
func nox_xxx_playerBotCreate_4FA700(a1p *C.nox_object_t) C.int {
	p := uintptr(unsafe.Pointer(a1p))
	res := C.int(p)
	v2 := uintptr(*(*uint32)(unsafe.Pointer(p + 748)))
	if *(*uint32)(unsafe.Pointer(v2 + 292)) == 0 {
		mem := C.calloc(1, C.sizeof_nox_object_Monster_data_t)
		*(*uint32)(unsafe.Pointer(v2 + 292)) = uint32(uintptr(mem))
		res = C.int(uintptr(mem))
	}
	v3 := (*C.nox_object_Monster_data_t)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v2 + 292)))))
	if v3 == nil {
		return res
	}
	C.memset(unsafe.Pointer(v3), 0, C.sizeof_nox_object_Monster_data_t)
	v3.field_545 = C.uint32_t(v2)
	s, freeS := alloc.CString("NPC")
	v4 := C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(s)))
	freeS()
	v3.monsterDef = C.nox_xxx_monsterDefByTT_517560(v4)
	v3.retreatLevel = 0.25
	*(*uint8)(unsafe.Pointer(&v3.field_335)) = 1
	v3.resumeLevel = 0.8
	*(*uint8)(unsafe.Pointer(&v3.field_337)) = 1
	v3.statusFlags = 186376
	*(*uint8)(unsafe.Pointer(&v3.field_361)) = 0
	v3.aiStackInd = 0
	v3.aiStack[0].action = 5
	v3.aiAction = 38
	v3.aggression2 = 0.5
	v3.aggression = 0.83
	v3.sightRange = 150.0
	v3.field_329 = 30.0
	*(*uint8)(unsafe.Pointer(&v3.field_333)) = 0xFF
	v3.field_330 = 1.0
	*(*uint8)(unsafe.Pointer(&v3.field_331)) = 30
	v3.field_332 = 0.5
	v3.field_338 = 1.0
	v3.scriptLookingForEnemy._func = -1
	v3.scriptEnemySighted._func = -1
	v3.scriptChangeFocus._func = -1
	v3.scriptIsHit._func = -1
	v3.scriptRetreat._func = -1
	v3.scriptDeath._func = -1
	v3.scriptCollision._func = -1
	v3.scriptHearEnemy._func = -1
	v3.scriptEndOfWaypoint._func = -1
	v3.scriptLostEnemy._func = -1
	v3.field_510 = 3
	v3.dialogStartFunc = -1
	v3.dialogEndFunc = -1
	v3.field_0 = C.uint32_t(0xDEADFACE)
	v3.direction = C.uint32_t(*(*uint16)(unsafe.Pointer(p + 124)))
	*(*uint32)(unsafe.Pointer(&v3.pos.field_0)) = *(*uint32)(unsafe.Pointer(p + 56))
	*(*uint32)(unsafe.Pointer(&v3.pos.field_4)) = *(*uint32)(unsafe.Pointer(p + 60))
	cls := *(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v2 + 276))) + 2251))
	switch cls {
	case 0:
		v3.fleeRange = 0.0
		return 0
	case 1:
		v3.fleeRange = 50.0
		v3.field_410 = 0x8000000
		v3.statusFlags |= 0x20
		v3.field_362_0 = 0
		v3.field_364_0 = 0
		v3.field_362_2 = C.uint16_t(C.gameFPS() >> 1)
		v3.field_423 = 0x10000000
		v3.field_408 = 0x10000000
		v3.field_411 = 0x10000000
		v3.field_364_2 = C.uint16_t(C.gameFPS())
		v3.field_384 = 0x20000000
		v3.field_405 = 0x20000000
		v3.field_366_0 = C.uint16_t(3 * uint16(C.gameFPS()))
		v3.field_366_2 = C.uint16_t(30 * uint16(C.gameFPS()))
		v12 := C.nox_common_randomInt_415FA0(0, 100)
		if v12 >= 33 {
			if v12 >= 66 {
				v3.field_415 = 0x40000000
				v3.field_422 = 0x40000000
			} else {
				v3.field_388 = 0x40000000
			}
		} else {
			v3.field_399 = 0x40000000
		}
		v3.field_368_0 = 0
		v3.field_376 = 2147483648
		v3.field_370_0 = 0
		v3.field_368_2 = C.uint16_t(2 * uint16(C.gameFPS()))
		fps := C.gameFPS()
		v3.field_370_2 = C.uint16_t(6 * uint16(fps))
		return C.int(6 * fps)
	case 2:
		v3.fleeRange = 50.0
		v3.field_410 = 0x8000000
		v3.statusFlags |= 0x20
		v3.field_362_0 = 0
		v3.field_430 = 0x10000000
		v3.field_362_2 = C.uint16_t(C.gameFPS() >> 1)
		v3.field_364_0 = 0
		v3.field_364_2 = C.uint16_t(6 * uint16(C.gameFPS()))
		v3.field_432 = 0x20000000
		v3.field_446 = 0x20000000
		v3.field_366_0 = C.uint16_t(3 * uint16(C.gameFPS()))
		v3.field_368_0 = 0
		v3.field_366_2 = C.uint16_t(30 * uint16(C.gameFPS()))
		v3.field_401 = 0x40000000
		v3.field_424 = 0x40000000
		v3.field_456 = 0x40000000
		v3.field_455 = 0x40000000
		v3.field_464 = 0x40000000
		v3.field_376 = 2147483648
		v3.field_370_0 = 0
		v3.field_368_2 = C.uint16_t(2 * uint16(C.gameFPS()))
		fps := C.gameFPS()
		v3.field_370_2 = C.uint16_t(6 * uint16(fps))
		return C.int(fps)
	default:
		return C.int(int32(cls) - 2)
	}
}

//export nox_xxx_updatePlayerMonsterBot_4FAB20
func nox_xxx_updatePlayerMonsterBot_4FAB20(a1 *C.uint32_t) C.int {
	a1u := (*[190]uint32)(unsafe.Pointer(a1))
	v1 := uintptr(a1u[187])
	if *(*uint32)(unsafe.Pointer(v1 + 292)) == 0 {
		nox_xxx_playerBotCreate_4FA700((*C.nox_object_t)(unsafe.Pointer(a1)))
		if *(*uint32)(unsafe.Pointer(v1 + 292)) == 0 {
			a1u[186] = uint32(uintptr(C.g318_fn_4F8100()))
			return 0
		}
	}
	res := nox_xxx_respawnPlayerBot_4FAC70(C.int(uintptr(unsafe.Pointer(a1))))
	if res == 0 {
		v3 := uintptr(*(*uint32)(unsafe.Pointer(v1 + 292)))
		*(*uint32)(unsafe.Pointer(v3 + 1440)) |= 0x100
		C.nox_xxx_mobMorphFromPlayer_4FAAC0(a1)
		C.nox_xxx_unitUpdateMonster_50A5C0((*C.nox_object_t)(unsafe.Pointer(a1)))
		C.nox_xxx_mobMorphToPlayer_4FAAF0(a1)
		v5 := uint8(C.nox_xxx_monsterActionToPlrState_4FABC0(C.int(uintptr(unsafe.Pointer(a1)))))
		v6 := uintptr(*(*uint32)(unsafe.Pointer(v1 + 276)))
		*(*uint8)(unsafe.Pointer(v1 + 88)) = v5
		*(*uint8)(unsafe.Pointer(v1 + 236)) = *(*uint8)(unsafe.Pointer(v3 + 481))
		*(*uint32)(unsafe.Pointer(v6 + 3632)) = a1u[14]
		res = C.int(a1u[15])
		*(*uint32)(unsafe.Pointer(v6 + 3636)) = a1u[15]
	}
	return res
}

//export nox_xxx_respawnPlayerBot_4FAC70
func nox_xxx_respawnPlayerBot_4FAC70(a1 C.int) C.int {
	p := uintptr(uint32(a1))
	a1p := (*C.nox_object_t)(unsafe.Pointer(p))
	v1 := uintptr(*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 748))) + 292)))
	v2 := C.sub_416640()
	hpPtr := uintptr(*(*uint32)(unsafe.Pointer(p + 556)))
	if *(*uint16)(unsafe.Pointer(hpPtr)) == 0 {
		if uint32(C.gameFrame())-*(*uint32)(unsafe.Pointer(v1+548)) < 2*uint32(C.gameFPS()) {
			return 1
		}
		nox_xxx_playerBotCreate_4FA700(a1p)
		C.nox_xxx_playerMakeDefItems_4EF7D0(a1, 1, 0)
		if C.dword_5d4594_2650652 == 0 || *(*uint32)(unsafe.Add(unsafe.Pointer(v2), 58)) != 0 {
			C.nox_xxx_respawnPlayerImpl_53FBC0((*C.float)(unsafe.Pointer(p+56)), C.int(*(*int16)(unsafe.Pointer(p + 124))))
		}
		var v4 C.float2
		C.nox_xxx_mapFindPlayerStart_4F7AB0(&v4, a1p)
		C.nox_xxx_unitMove_4E7010(a1p, &v4)
		C.nox_xxx_aud_501960(148, a1p, 0, 0)
		if bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
			nox_xxx_buffApplyTo_4FF380(a1p, 23, C.short(5*uint16(C.gameFPS())), 5)
		}
	}
	return 0
}

//export nox_xxx_playerDoSchedSpell_4FB0E0
func nox_xxx_playerDoSchedSpell_4FB0E0(a1p *C.nox_object_t, a2p *C.nox_object_t) C.int {
	p := uintptr(unsafe.Pointer(a1p))
	v3 := uintptr(*(*uint32)(unsafe.Pointer(p + 748)))
	cnt := *(*uint8)(unsafe.Pointer(v3 + 212))
	if cnt == 0 {
		return 0
	}
	sp := C.int(*(*uint32)(unsafe.Pointer(v3 + 192)))
	errCode := nox_xxx_checkPlrCantCastSpell_4FD150(a1p, sp, 0)
	v7, freeV7 := alloc.Make([]uint32{}, 3)
	defer freeV7()
	v7[0] = uint32(uintptr(unsafe.Pointer(a2p)))
	v7[1] = math.Float32bits(float32(float64(*(*int32)(unsafe.Pointer(v3 + 220)))))
	v7[2] = math.Float32bits(float32(float64(*(*int32)(unsafe.Pointer(v3 + 224)))))
	if errCode != 0 {
		pl := *(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v3 + 276))) + 2064))
		C.g318_inform_msg(C.int(pl), errCode)
		C.nox_xxx_aud_501960(231, a1p, 0, 0)
	} else {
		C.nox_xxx_castSpellByUser_4FDD20(sp, a1p, unsafe.Pointer(&v7[0]))
	}
	v5 := uintptr(1)
	if cnt > 1 {
		for v5 < uintptr(cnt) {
			*(*uint32)(unsafe.Pointer(v3 + 192 + 4*(v5-1))) = *(*uint32)(unsafe.Pointer(v3 + 192 + 4*v5))
			v5++
		}
	}
	*(*uint32)(unsafe.Pointer(v3 + 4*v5 + 188)) = 0
	*(*uint8)(unsafe.Pointer(v3 + 212)) = cnt - 1
	return 1
}

//export nox_xxx_playerDoSchedSpellQueue_4FB1D0
func nox_xxx_playerDoSchedSpellQueue_4FB1D0(a1p *C.nox_object_t, a2p *C.nox_object_t) C.int {
	p := uintptr(unsafe.Pointer(a1p))
	v3 := uintptr(*(*uint32)(unsafe.Pointer(p + 748)))
	cnt := *(*uint8)(unsafe.Pointer(v3 + 212))
	if cnt == 0 {
		return 0
	}
	sp := C.int(*(*uint32)(unsafe.Pointer(v3 + 4*uintptr(cnt) + 188)))
	errCode := nox_xxx_checkPlrCantCastSpell_4FD150(a1p, sp, 0)
	v5, freeV5 := alloc.Make([]uint32{}, 3)
	defer freeV5()
	v5[0] = uint32(uintptr(unsafe.Pointer(a2p)))
	v5[1] = math.Float32bits(float32(float64(*(*int32)(unsafe.Pointer(v3 + 220)))))
	v5[2] = math.Float32bits(float32(float64(*(*int32)(unsafe.Pointer(v3 + 224)))))
	if errCode != 0 {
		pl := *(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v3 + 276))) + 2064))
		C.g318_inform_msg(C.int(pl), errCode)
		C.nox_xxx_aud_501960(231, a1p, 0, 0)
	} else {
		C.nox_xxx_castSpellByUser_4FDD20(sp, a1p, unsafe.Pointer(&v5[0]))
	}
	*(*uint8)(unsafe.Pointer(v3 + 212)) = cnt - 1
	return 1
}

//export nox_xxx_spellCastByBook_4FCB80
func nox_xxx_spellCastByBook_4FCB80() {
	v0 := (*C.nox_magic_entity_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1569672)))
	unlinkAndFree := func(cur *C.nox_magic_entity_t) *C.nox_magic_entity_t {
		nxt := cur.next
		if nxt != nil {
			nxt.prev = cur.prev
		}
		if cur.prev == nil {
			C.dword_5d4594_1569672 = C.uint32_t(uintptr(unsafe.Pointer(nxt)))
		} else {
			cur.prev.next = nxt
		}
		C.nox_alloc_class_free_obj_first((*C.nox_alloc_class)(C.nox_alloc_magicEnt_1569668), unsafe.Pointer(cur))
		return nxt
	}
	for v0 != nil {
		v1 := uintptr(v0.caster)
		if (*(*uint32)(unsafe.Pointer(v1 + 16)) & 0x8020) != 0 {
			v0 = unlinkAndFree(v0)
			continue
		}
		if int32(C.gameFrame()) < int32(v0.frame) {
			v0 = v0.next
			continue
		}
		v4 := uintptr(0)
		if (*(*uint8)(unsafe.Pointer(v1 + 8)) & 4) != 0 {
			v4 = uintptr(*(*uint32)(unsafe.Pointer(v1 + 748)))
		}
		spBase := unsafe.Pointer(&v0.spells[0])
		v6 := uintptr(v0.spell_ind)
		v24 := *(*uint32)(unsafe.Add(spBase, 4*v6))
		if v0.phoneme_ind == 0 {
			buf, freeBuf := alloc.Make([]byte{}, 2)
			buf[0] = 112
			buf[1] = uint8(v24)
			pl := *(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v4 + 276))) + 2064))
			C.nox_netlist_addToMsgListCli_40EBC0(C.int(pl), 1, (*C.uchar)(unsafe.Pointer(&buf[0])), 2)
			freeBuf()
		}
		v7 := *(*uint32)(v0.phonemes)
		v8 := v24
		if v7 != v24 {
			v19 := C.sub_416640()
			v20 := uint8(C.nox_xxx_spellPhonemes_424A20(C.int(v24), C.int(v0.phoneme_ind)))
			if C.dword_5d4594_2650652 == 0 || *(*uint32)(unsafe.Add(unsafe.Pointer(v19), 62)) != 0 {
				C.sub_4FC960(C.int(v1), C.char(v20))
			}
			v21 := C.nox_xxx_updateSpellRelated_424830(v0.phonemes, C.int(v20))
			v0.phonemes = v21
			if (*(*uint8)(unsafe.Pointer(v1 + 8)) & 4) != 0 {
				*(*uint32)(unsafe.Pointer(v4 + 184)) = uint32(uintptr(v21))
			}
			v0.phoneme_ind++
			v0.frame = C.uint32_t(C.gameFrame()) + v0.delay
			v0 = v0.next
			continue
		}
		v26 := *(*uint32)(unsafe.Add(spBase, 4*(v6+1)))
		if v0.has_trap == 0 {
			if v8 != 34 && v26 != 0 {
				v0.phoneme_ind = 0
				v0.phonemes = C.nox_xxx_spellGetDefArrayPtr_424820()
				v0.frame = C.uint32_t(C.gameFrame()) + v0.delay
				v0.spell_ind++
				v0 = v0.next
				continue
			}
		} else if v24 != 34 {
			if (*(*uint8)(unsafe.Pointer(v1 + 8)) & 4) != 0 {
				v10 := true
				cnt := uintptr(*(*uint8)(unsafe.Pointer(v4 + 212)))
				for i := uintptr(0); i < cnt; i++ {
					if *(*uint32)(unsafe.Pointer(v4 + 192 + 4*i)) == v8 {
						pl := *(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v4 + 276))) + 2064))
						C.g318_inform_msg(C.int(pl), 6)
						v10 = false
					}
				}
				if v10 {
					if sub_4FCF90((*C.nox_object_t)(unsafe.Pointer(v1)), C.int(v8), 2) < 0 {
						pl := *(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v4 + 276))) + 2064))
						C.g318_inform_msg(C.int(pl), 11)
						C.nox_xxx_aud_501960(232, (*C.nox_object_t)(unsafe.Pointer(v1)), 0, 0)
					} else {
						idx := *(*uint8)(unsafe.Pointer(v4 + 212))
						*(*uint8)(unsafe.Pointer(v4 + 212)) = idx + 1
						*(*uint32)(unsafe.Pointer(v4 + 192 + 4*uintptr(idx))) = v24
					}
				}
			}
			if v8 != 34 && v26 != 0 {
				v0.phoneme_ind = 0
				v0.phonemes = C.nox_xxx_spellGetDefArrayPtr_424820()
				v0.frame = C.uint32_t(C.gameFrame()) + v0.delay
				v0.spell_ind++
				v0 = v0.next
				continue
			}
		}
		if (*(*uint32)(unsafe.Pointer(v1 + 8)) & 4) != 0 {
			v15 := uintptr(*(*uint32)(unsafe.Pointer(v4 + 276)))
			*(*uint32)(unsafe.Pointer(v4 + 220)) = *(*uint32)(unsafe.Pointer(v15 + 4*571))
			*(*uint32)(unsafe.Pointer(v4 + 224)) = *(*uint32)(unsafe.Pointer(v15 + 4*572))
			if v0.field_48 != 0 {
				*(*uint32)(unsafe.Pointer(v15 + 4*910)) = uint32(v1)
			} else {
				*(*uint32)(unsafe.Pointer(v15 + 4*910)) = *(*uint32)(unsafe.Pointer(v4 + 288))
			}
			C.nox_xxx_playerSpell_4FB2A0_magic_plyrspel((*C.nox_object_t)(unsafe.Pointer(v1)))
			*(*uint32)(unsafe.Pointer(v4 + 216)) = 0
			*(*uint8)(unsafe.Pointer(v4 + 188)) = 0
			*(*uint8)(unsafe.Pointer(v4 + 212)) = 0
		} else {
			C.nox_xxx_castSpellByUser_4FDD20(C.int(v8), (*C.nox_object_t)(unsafe.Pointer(v1)), nil)
		}
		v0 = unlinkAndFree(v0)
	}
}

//export sub_4FCF90
func sub_4FCF90(a1p *C.nox_object_t, a2 C.int, a3 C.int) C.int {
	p := uintptr(unsafe.Pointer(a1p))
	v3 := (*[64]uint16)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 748)))))
	if (*(*uint8)(unsafe.Pointer(p+8))&4) == 0 || a2 == 0 {
		return -1
	}
	if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_GODMODE)) {
		return 0
	}
	var v5 C.int
	if a2 < 75 || a2 > 114 {
		v5 = C.nox_xxx_spellManaCost_4249A0(a2, a3)
	} else {
		v5 = C.sub_500CA0(a2, C.int(uintptr(unsafe.Pointer(a1p))))
	}
	if int32(v3[2]) >= int32(v5) {
		C.nox_xxx_playerManaSub_4EEBF0(C.int(uintptr(unsafe.Pointer(a1p))), v5)
		return v5
	}
	v3[40] = uint16(C.nox_xxx_spellManaCost_4249A0(a2, 1))
	v3[41] = uint16(C.gameFPS())
	return -1
}

//export sub_4FD030
func sub_4FD030(a1 C.int, a2 C.short) C.ushort {
	p := uintptr(uint32(a1))
	if (*(*uint8)(unsafe.Pointer(p + 8)) & 4) != 0 {
		return C.ushort(C.nox_xxx_playerManaAdd_4EEB80((*C.nox_object_t)(unsafe.Pointer(p)), a2))
	}
	return C.ushort(uint16(a1))
}

//export nox_xxx_checkPlrCantCastSpell_4FD150
func nox_xxx_checkPlrCantCastSpell_4FD150(a1p *C.nox_object_t, a2 C.int, a3 C.int) C.int {
	p := uintptr(unsafe.Pointer(a1p))
	C.nox_xxx_findParentChainPlayer_4EC580(a1p)
	if a3 == 0 {
		if bool(C.nox_common_gameFlags_check_40A5C0(16)) {
			if *memmap.PtrUint32(0x5D4594, 1569704) == 0 {
				s, freeS := alloc.CString("Crown")
				*memmap.PtrUint32(0x5D4594, 1569704) = uint32(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(s))))
				freeS()
			}
			if bool(C.nox_xxx_spellHasFlags_424A50(a2, 0x80000)) {
				for v3 := uintptr(*(*uint32)(unsafe.Pointer(p + 516))); v3 != 0; v3 = uintptr(*(*uint32)(unsafe.Pointer(v3 + 512))) {
					if uint32(*(*uint16)(unsafe.Pointer(v3 + 4))) == *memmap.PtrUint32(0x5D4594, 1569704) {
						if C.nox_xxx_servObjectHasTeam_419130(C.int(p+48)) != 0 {
							return 17
						}
						break
					}
				}
			}
		} else if bool(C.nox_common_gameFlags_check_40A5C0(64)) {
			if *memmap.PtrUint32(0x5D4594, 1569708) == 0 {
				s, freeS := alloc.CString("GameBall")
				*memmap.PtrUint32(0x5D4594, 1569708) = uint32(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(s))))
				freeS()
			}
			if bool(C.nox_xxx_spellHasFlags_424A50(a2, 0x80000)) {
				for v5 := uintptr(*(*uint32)(unsafe.Pointer(p + 516))); v5 != 0; v5 = uintptr(*(*uint32)(unsafe.Pointer(v5 + 512))) {
					if uint32(*(*uint16)(unsafe.Pointer(v5 + 4))) == *memmap.PtrUint32(0x5D4594, 1569708) {
						return 16
					}
				}
			}
		} else if bool(C.nox_common_gameFlags_check_40A5C0(32)) {
			if bool(C.nox_xxx_spellHasFlags_424A50(a2, 0x80000)) {
				for v6 := uintptr(*(*uint32)(unsafe.Pointer(p + 504))); v6 != 0; v6 = uintptr(*(*uint32)(unsafe.Pointer(v6 + 496))) {
					if (*(*uint32)(unsafe.Pointer(v6 + 8)) & 0x10000000) != 0 {
						return 13
					}
				}
			}
		}
	}
	if C.nox_xxx_testUnitBuffs_4FF350(a1p, 29) != 0 {
		return 14
	}
	if C.sub_4D7100(a2) == 0 {
		return 10
	}
	switch a2 {
	case 29:
		if C.nox_xxx_unitIsUnitTT_4E7C80(a1p, C.int(*memmap.PtrInt32(0x5D4594, 1569692))) > 0 ||
			C.nox_xxx_unitIsUnitTT_4E7C80(a1p, C.int(*memmap.PtrInt32(0x5D4594, 1569688))) > 0 ||
			C.nox_xxx_unitIsUnitTT_4E7C80(a1p, C.int(*memmap.PtrInt32(0x5D4594, 1569684))) > 0 {
			return 3
		}
		return 0
	case 31:
		if C.nox_xxx_unitIsUnitTT_4E7C80(a1p, C.int(*memmap.PtrInt32(0x5D4594, 1569696))) > 0 {
			return 3
		}
		return 0
	case 50:
		v7 := C.nox_xxx_unitIsUnitTT_4E7C80(a1p, C.int(*memmap.PtrInt32(0x5D4594, 1569680)))
		v12 := C.nox_xxx_spellGetPower_4FE7B0(a2, a1p) - 1
		s, freeS := alloc.CString("MagicMissileCount")
		v8 := C.nox_xxx_gamedataGetFloatTable_419D70((*C.char)(unsafe.Pointer(s)), v12)
		freeS()
		if int32(v7) < int32(int64(v8)) {
			return 0
		}
		return 3
	case 52:
		if C.nox_xxx_unitIsUnitTT_4E7C80(a1p, C.int(*memmap.PtrInt32(0x5D4594, 1569700))) > 0 {
			return 3
		}
		return 0
	case 58:
		v7 := C.nox_xxx_unitIsUnitTT_4E7C80(a1p, C.int(*memmap.PtrInt32(0x5D4594, 1569676)))
		v11 := C.nox_xxx_spellGetPower_4FE7B0(a2, a1p) - 1
		s, freeS := alloc.CString("PixieCount")
		v8 := C.nox_xxx_gamedataGetFloatTable_419D70((*C.char)(unsafe.Pointer(s)), v11)
		freeS()
		if int32(v7) < int32(int64(v8)) {
			return 0
		}
		return 3
	default:
		return 0
	}
}

//export nox_xxx_createSpellFly_4FDDA0
func nox_xxx_createSpellFly_4FDDA0(a1p *C.nox_object_t, a2p *C.nox_object_t, a3 C.int) *C.uint32_t {
	v3 := uintptr(unsafe.Pointer(a1p))
	a2a := *(*float32)(unsafe.Pointer(v3+176)) + 4.0
	var v21 C.int2
	if a2p == nil {
		flags := C.nox_xxx_spellFlags_424A70(a3)
		if (*(*uint8)(unsafe.Pointer(v3 + 8)) & 4) != 0 {
			pi := uintptr(*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v3 + 748))) + 276)))
			var pt C.float2
			pt.field_0 = C.float(float64(*(*int32)(unsafe.Pointer(pi + 2284))))
			pt.field_4 = C.float(float64(*(*int32)(unsafe.Pointer(pi + 2288))))
			a2p = C.nox_xxx_spellFlySearchTarget_540610(&pt, a1p, C.int(flags), 600.0, 0, a1p)
		} else {
			a2p = C.nox_xxx_spellFlySearchTarget_540610(nil, a1p, C.int(flags), 600.0, 0, a1p)
		}
	}
	v6 := uintptr(8 * int32(*(*int16)(unsafe.Pointer(v3 + 124))))
	var v22 C.float4
	x0 := *(*float32)(unsafe.Pointer(v3 + 56))
	y0 := *(*float32)(unsafe.Pointer(v3 + 60))
	v22.field_0 = C.float(x0)
	v22.field_4 = C.float(y0)
	v22.field_8 = C.float(float64(a2a)*float64(*memmap.PtrFloat32(0x587000, 194136+v6)) + float64(x0) + float64(*(*float32)(unsafe.Pointer(v3 + 80))))
	v22.field_C = C.float(float64(a2a)*float64(*memmap.PtrFloat32(0x587000, 194140+v6)) + float64(y0) + float64(*(*float32)(unsafe.Pointer(v3 + 84))))
	if C.nox_xxx_mapTraceRay_535250(&v22, nil, nil, 5) == 0 {
		return nil
	}
	s, freeS := alloc.CString("Magic")
	v12 := C.nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(s)))
	freeS()
	if v12 == nil {
		return nil
	}
	p12 := uintptr(unsafe.Pointer(v12))
	v13 := (*[8]uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p12 + 748)))))
	v13[4] = uint32(C.nox_xxx_spellGetPower_4FE7B0(a3, a1p))
	C.nox_xxx_createAt_4DAA50(v12, a1p, v22.field_8, v22.field_C)
	v14 := *(*uint16)(unsafe.Pointer(v3 + 124))
	*(*uint16)(unsafe.Pointer(p12 + 124)) = v14
	*(*uint16)(unsafe.Pointer(p12 + 126)) = v14
	v13[0] = uint32(v3)
	v13[1] = uint32(uintptr(unsafe.Pointer(a2p)))
	v13[2] = uint32(v3)
	v13[3] = uint32(a3)
	C.nox_xxx_xferIndexedDirection_509E20(C.int(int16(v14)), &v21)
	v15 := uintptr(8 * int32(*(*int16)(unsafe.Pointer(p12 + 124))))
	spd := *(*float32)(unsafe.Pointer(p12 + 544))
	*(*float32)(unsafe.Pointer(p12 + 80)) = (*memmap.PtrFloat32(0x587000, 194136+v15))*spd + *(*float32)(unsafe.Pointer(v3 + 80))
	*(*float32)(unsafe.Pointer(p12 + 84)) = (*memmap.PtrFloat32(0x587000, 194140+v15))*spd + *(*float32)(unsafe.Pointer(v3 + 84))
	if C.nox_xxx_testUnitBuffs_4FF350(a1p, 21) != 0 {
		v20 := C.nox_xxx_buffGetPower_4FF570(a1p, 21)
		v16 := C.nox_xxx_unitGetBuffTimer_4FF550(a1p, 21)
		nox_xxx_buffApplyTo_4FF380(v12, 21, C.short(v16), C.char(v20))
	}
	v17 := C.nox_xxx_spellGetAud44_424800(a3, 0)
	C.nox_xxx_aud_501960(v17, a1p, 0, 0)
	return (*C.uint32_t)(unsafe.Pointer(v12))
}

//export nox_xxx_collide_4FDF90
func nox_xxx_collide_4FDF90(a1 C.int, a2 C.int) {
	p1 := uintptr(uint32(a1))
	p2 := uintptr(uint32(a2))
	o1 := (*C.nox_object_t)(unsafe.Pointer(p1))
	o2 := (*C.nox_object_t)(unsafe.Pointer(p2))
	if C.nox_xxx_testUnitBuffs_4FF350(o1, 22) != 0 && (*(*uint32)(unsafe.Pointer(p2+16))&0x8008) == 0 &&
		(*(*uint8)(unsafe.Pointer(p2+8))&6) != 0 && C.nox_xxx_unitIsEnemyTo_5330C0(o1, o2) != 0 {
		v2 := C.int(*(*uint8)(unsafe.Pointer(p1 + 430))) - 1
		C.nox_xxx_aud_501960(135, o1, 0, 0)
		C.nox_xxx_spellBuffOff_4FF5B0(o1, 22)
		s, freeS := alloc.CString("ShockDamage")
		v5 := C.nox_xxx_gamedataGetFloatTable_419D70((*C.char)(unsafe.Pointer(s)), v2)
		freeS()
		v3 := C.nox_float2int(C.float(v5))
		C.g318_call_dmg716(a2, a1, v3)
	}
	f2 := *(*uint32)(unsafe.Pointer(p2 + 8))
	if (f2&0x20006) != 0 && (*(*uint32)(unsafe.Pointer(p2+16))&0x8020) == 0 && C.nox_xxx_unitsHaveSameTeam_4EC520(o2, o1) == 0 {
		C.nox_xxx_spellBuffOff_4FF5B0(o1, 0)
	}
	if (*(*uint8)(unsafe.Pointer(p1+8))&4) != 0 && (f2&0x20000) != 0 && (*(*uint32)(unsafe.Pointer(p2+16))&0x8020) == 0 {
		C.nox_xxx_spellBuffOff_4FF5B0(o1, 0)
	}
}

//export nox_xxx_spellByBookInsert_4FE340
func nox_xxx_spellByBookInsert_4FE340(a1 C.int, a2 *C.int, a3 C.int, a4 C.int, a5 C.int) C.int {
	p := uintptr(uint32(a1))
	o := (*C.nox_object_t)(unsafe.Pointer(p))
	if (*(*uint32)(unsafe.Pointer(p + 16)) & 0x8022) != 0 {
		return 0
	}
	a2s := (*[5]int32)(unsafe.Pointer(a2))
	for i := 0; i < 5; i++ {
		if a2s[i] < 0 || a2s[i] >= 137 {
			return 0
		}
	}
	if (*(*uint8)(unsafe.Pointer(p + 8)) & 4) == 0 {
		return 0
	}
	v9 := uintptr(*(*uint32)(unsafe.Pointer(p + 748)))
	if *(*uint32)(unsafe.Pointer(v9 + 280)) != 0 {
		return 0
	}
	pi := uintptr(*(*uint32)(unsafe.Pointer(v9 + 276)))
	for i := 0; i < 5; i++ {
		if *(*uint32)(unsafe.Pointer(pi+4*uintptr(a2s[i])+3696)) == 0 && a2s[i] != 0 {
			return 0
		}
	}
	if *(*uint32)(unsafe.Pointer(v9 + 216)) != 0 {
		return 0
	}
	pl := C.int(*(*uint8)(unsafe.Pointer(pi + 2064)))
	v26 := C.int(0)
	if a3 > 0 {
		for i := int32(0); i < int32(a3); i++ {
			if a2s[i] == 34 {
				v26 = 1
			}
		}
		if v26 != 0 {
			if C.nox_xxx_spellCheckSmth_4FCEF0(a1, a2, a3) == 0 {
				C.g318_inform_msg(pl, 12)
				C.nox_xxx_aud_501960(232, o, 0, 0)
				return 0
			}
			if *(*uint8)(unsafe.Pointer(pi + 2251)) == 2 {
				if !bool(C.nox_xxx_checkSummonedCreaturesLimit_500D70(o, 5)) {
					C.g318_inform_msg(pl, 4)
					C.nox_xxx_aud_501960(231, o, 0, 0)
					return 0
				}
				v16 := C.nox_xxx_unitCountSlaves_4E7CF0(C.int(uintptr(unsafe.Pointer(o))), 2, 0x2000)
				s, freeS := alloc.CString("MaxBomberCount")
				mx := C.nox_xxx_gamedataGetFloat_419D40((*C.char)(unsafe.Pointer(s)))
				freeS()
				if int32(v16) >= int32(int64(mx)) {
					C.g318_inform_msg(pl, 5)
					C.nox_xxx_aud_501960(231, o, 0, 0)
					return 0
				}
			} else {
				s, freeS := alloc.CString("MaxTrapCount")
				mx := C.nox_xxx_gamedataGetFloat_419D40((*C.char)(unsafe.Pointer(s)))
				freeS()
				if int32(*(*uint8)(unsafe.Pointer(v9 + 244))) >= int32(int64(mx)) {
					C.g318_inform_msg(pl, 5)
					C.nox_xxx_aud_501960(231, o, 0, 0)
					return 0
				}
			}
			for i := int32(0); i < int32(a3); i++ {
				if e := C.sub_4FD0E0(o, C.int(a2s[i])); e != 0 {
					C.g318_inform_msg(pl, e)
					C.nox_xxx_aud_501960(231, o, 0, 0)
					return 0
				}
				if e := nox_xxx_checkPlrCantCastSpell_4FD150(o, C.int(a2s[i]), v26); e != 0 {
					C.g318_inform_msg(pl, e)
					C.nox_xxx_aud_501960(231, o, 0, 0)
					return 0
				}
			}
		}
	}
	if v26 == 0 {
		if e := C.sub_4FD0E0(o, C.int(a2s[0])); e != 0 {
			C.g318_inform_msg(pl, e)
			C.nox_xxx_aud_501960(231, o, 0, 0)
			return 0
		}
		if e := nox_xxx_checkPlrCantCastSpell_4FD150(o, C.int(a2s[0]), 0); e != 0 {
			C.g318_inform_msg(pl, e)
			C.nox_xxx_aud_501960(231, o, 0, 0)
			return 0
		}
	}
	C.nox_xxx_playerSetState_4FA020(o, 2)
	*(*uint8)(unsafe.Pointer(v9 + 188)) = 1
	*(*uint32)(unsafe.Pointer(v9 + 216)) = uint32(C.gameFrame())
	v20 := (*C.nox_magic_entity_t)(C.nox_alloc_class_new_obj_zero((*C.nox_alloc_class)(C.nox_alloc_magicEnt_1569668)))
	if v20 == nil {
		return 0
	}
	v20.caster = C.uint32_t(p)
	v20.field_48 = C.uint32_t(a5)
	v20.phoneme_ind = 0
	v20.frame = C.uint32_t(C.gameFrame())
	v20.delay = C.uint32_t(a4)
	v20.phonemes = C.nox_xxx_spellGetDefArrayPtr_424820()
	v20.spell_ind = 0
	v20.has_trap = 0
	for i := int32(0); i < 5; i++ {
		if i >= int32(a3) {
			v20.spells[i] = 0
		} else {
			v20.spells[i] = C.uint32_t(a2s[i])
			if a2s[i] == 34 {
				v20.has_trap = 1
			}
		}
	}
	v20.prev = nil
	old := (*C.nox_magic_entity_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1569672)))
	v20.next = old
	if old != nil {
		old.prev = v20
	}
	C.dword_5d4594_1569672 = C.uint32_t(uintptr(unsafe.Pointer(v20)))
	return 1
}

//export nox_xxx_buffApplyTo_4FF380
func nox_xxx_buffApplyTo_4FF380(unit *C.nox_object_t, buff C.int, dur C.short, power C.char) {
	if *memmap.PtrUint32(0x5D4594, 1569740) == 0 {
		s1, free1 := alloc.CString("Hecubah")
		*memmap.PtrUint32(0x5D4594, 1569740) = uint32(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(s1))))
		free1()
		s2, free2 := alloc.CString("Necromancer")
		*memmap.PtrUint32(0x5D4594, 1569744) = uint32(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(s2))))
		free2()
	}
	if unit == nil {
		return
	}
	p := uintptr(unsafe.Pointer(unit))
	tt := uint32(*(*uint16)(unsafe.Pointer(p + 4)))
	hec := *memmap.PtrUint32(0x5D4594, 1569740)
	nec := *memmap.PtrUint32(0x5D4594, 1569744)
	if tt == hec && buff == 29 {
		return
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) && tt == hec && buff == 3 {
		C.nox_xxx_aud_501960(582, unit, 0, 0)
		return
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) && tt == nec && buff == 3 {
		C.nox_xxx_aud_501960(595, unit, 0, 0)
		return
	}
	if (*(*uint8)(unsafe.Pointer(p+8))&2) != 0 && (*(*uint32)(unsafe.Pointer(p+12))&0x1000) != 0 && buff == 11 && !bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
		if tt == hec {
			C.nox_xxx_aud_501960(582, unit, 0, 0)
		} else if tt == nec {
			C.nox_xxx_aud_501960(595, unit, 0, 0)
		}
		return
	}
	if (*(*uint32)(unsafe.Pointer(p + 16)) & 0x8022) != 0 {
		return
	}
	if C.nox_xxx_testUnitBuffs_4FF350(unit, C.char(buff)) == 0 || C.nox_xxx_unitGetBuffTimer_4FF550(unit, buff) != 0 {
		if buff != 0 {
			C.nox_xxx_spellBuffOff_4FF5B0(unit, 0)
		}
		unit.buffs_dur[buff] = C.uint16_t(dur)
		unit.buffs_power[buff] = C.uint8_t(power)
		C.nox_xxx_setUnitBuffFlags_4E48F0(C.int(uintptr(unsafe.Pointer(unit))), C.int((uint32(1)<<uint(buff))|uint32(unit.buffs)))
		v5 := C.nox_xxx_getEnchantSpell_424920(buff)
		v6 := C.nox_xxx_spellGetAud44_424800(v5, 1)
		C.nox_xxx_aud_501960(v6, unit, 0, 0)
	}
}

//export nox_xxx_unitClearBuffs_4FF580
func nox_xxx_unitClearBuffs_4FF580(unit *C.nox_object_t) {
	C.nox_xxx_setUnitBuffFlags_4E48F0(C.int(uintptr(unsafe.Pointer(unit))), 0)
	for i := 0; i < 32; i++ {
		unit.buffs_dur[i] = 0
		unit.buffs_power[i] = 0
	}
}

//export nox_xxx_summonStart_500DA0
func nox_xxx_summonStart_500DA0(a1 C.int) C.int {
	p := uintptr(uint32(a1))
	v1 := uintptr(*(*uint32)(unsafe.Pointer(p + 16)))
	v2 := C.int(*(*int32)(unsafe.Pointer(p+4)) - 74)
	if v1 == 0 || (*(*uint32)(unsafe.Pointer(v1+16))&0x8020) != 0 || *(*uint32)(unsafe.Pointer(p+20)) != 0 {
		return 1
	}
	o1 := (*C.nox_object_t)(unsafe.Pointer(v1))
	if (*(*uint8)(unsafe.Pointer(v1 + 8)) & 4) != 0 {
		v3 := uintptr(*(*uint32)(unsafe.Pointer(v1 + 748)))
		pi := uintptr(*(*uint32)(unsafe.Pointer(v3 + 276)))
		if bool(C.nox_common_gameFlags_check_40A5C0(4608)) && *(*uint32)(unsafe.Pointer(pi+4*uintptr(v2)+4244)) == 0 {
			s, freeS := alloc.CString("Summon.c:NeedGuideToSummon")
			C.nox_xxx_netPriMsgToPlayer_4DA2C0(o1, (*C.char)(unsafe.Pointer(s)), 0)
			freeS()
			return 1
		}
		if !bool(C.nox_xxx_checkSummonedCreaturesLimit_500D70(o1, v2)) {
			s, freeS := alloc.CString("Summon.c:CreatureControlFailed")
			C.nox_xxx_netPriMsgToPlayer_4DA2C0(o1, (*C.char)(unsafe.Pointer(s)), 0)
			freeS()
			return 1
		}
	}
	v17, free17 := alloc.Make([]byte{}, 16)
	defer free17()
	if sub_500F40(a1, C.float(math.Float32frombits(uint32(uintptr(unsafe.Pointer(&v17[2])))))) == 0 {
		return 1
	}
	v17[10] = *(*uint8)(unsafe.Pointer(v1 + 124))
	v6 := C.nox_xxx_guideNameByN_427230(v2)
	*(*uint16)(unsafe.Pointer(&v17[0])) = uint16(C.nox_xxx_getNameId_4E3AA0(v6))
	cntPtr := memmap.PtrUint16(0x5D4594, 1570276)
	id := *cntPtr
	*cntPtr = id + 1
	*(*uint16)(unsafe.Pointer(&v17[11])) = id
	if *cntPtr >= 0xFDE8 {
		*cntPtr = 0
	}
	v17[13] = 0
	*(*uint32)(unsafe.Pointer(p + 72)) = *(*uint32)(unsafe.Pointer(&v17[0]))
	*(*uint32)(unsafe.Pointer(p + 76)) = *(*uint32)(unsafe.Pointer(&v17[4]))
	*(*uint32)(unsafe.Pointer(p + 80)) = *(*uint32)(unsafe.Pointer(&v17[8]))
	*(*uint16)(unsafe.Pointer(p + 84)) = *(*uint16)(unsafe.Pointer(&v17[12]))
	sz := C.nox_xxx_guideGetUnitSize_427460(v2)
	var v12 C.int
	switch sz {
	case 1, 2, 4:
		idx := C.int(0)
		if sz == 2 {
			idx = 1
		} else if sz == 4 {
			idx = 2
		}
		s, freeS := alloc.CString("SummonDuration")
		v11 := C.nox_xxx_gamedataGetFloatTable_419D70((*C.char)(unsafe.Pointer(s)), idx)
		freeS()
		v12 = C.nox_float2int(C.float(v11))
	default:
		v12 = a1
	}
	*(*uint32)(unsafe.Pointer(p + 68)) = uint32(v12) + uint32(C.gameFrame())
	C.nox_xxx_sendSummonStartFX_5236F0(
		C.short(*(*int16)(unsafe.Pointer(&v17[11]))),
		(*C.float)(unsafe.Pointer(&v17[2])),
		C.char(v17[10]),
		C.short(*(*int16)(unsafe.Pointer(&v17[0]))),
		C.short(v12),
	)
	return 0
}

//export sub_500F40
func sub_500F40(a1 C.int, a2 C.float) C.int {
	if a1 == 0 {
		return 0
	}
	p := uintptr(uint32(a1))
	v3 := uintptr(*(*uint32)(unsafe.Pointer(p + 16)))
	if v3 == 0 || a2 == 0.0 {
		return 0
	}
	dst := uintptr(math.Float32bits(float32(a2)))
	var v19 C.float4
	v19.field_0 = C.float(*(*float32)(unsafe.Pointer(v3 + 56)))
	v19.field_4 = C.float(*(*float32)(unsafe.Pointer(v3 + 60)))
	v19.field_8 = C.float(*(*float32)(unsafe.Pointer(p + 52)))
	v19.field_C = C.float(*(*float32)(unsafe.Pointer(p + 56)))
	if (*(*uint8)(unsafe.Pointer(v3 + 8)) & 4) != 0 {
		dx := float64(v19.field_8) - float64(v19.field_0)
		dy := float64(v19.field_C) - float64(v19.field_4)
		dyf := float32(dy)
		dist := math.Sqrt(dy*float64(dyf) + dx*dx)
		if dist > 50.0 {
			distf := float32(dist)
			v19.field_8 = C.float(dx*50.0/float64(distf) + float64(v19.field_0))
			v19.field_C = C.float(float64(dyf)*50.0/float64(distf) + float64(v19.field_4))
		}
		if C.nox_xxx_mapTraceRay_535250(&v19, nil, nil, 9) != 0 &&
			C.nox_xxx_mapTileAllowTeleport_411A90((*C.float2)(unsafe.Pointer(&v19.field_8))) == 0 {
			*(*float32)(unsafe.Pointer(dst)) = float32(v19.field_8)
			*(*float32)(unsafe.Pointer(dst + 4)) = float32(v19.field_C)
			return 1
		}
		v12 := uintptr(*(*uint32)(unsafe.Pointer(p + 16)))
		if (*(*uint8)(unsafe.Pointer(v12 + 8)) & 4) != 0 {
			v13 := uintptr(*(*uint32)(unsafe.Pointer(v12 + 748)))
			pl := *(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v13 + 276))) + 2064))
			C.g318_inform_msg(C.int(pl), 2)
		}
		return 0
	}
	if C.nox_xxx_mapTraceRay_535250(&v19, nil, nil, 9) != 0 {
		*(*uint32)(unsafe.Pointer(dst)) = *(*uint32)(unsafe.Pointer(p + 52))
		*(*uint32)(unsafe.Pointer(dst + 4)) = *(*uint32)(unsafe.Pointer(p + 56))
	} else {
		v17 := uintptr(*(*uint32)(unsafe.Pointer(p + 16)))
		*(*uint32)(unsafe.Pointer(dst)) = *(*uint32)(unsafe.Pointer(v17 + 56))
		*(*uint32)(unsafe.Pointer(dst + 4)) = *(*uint32)(unsafe.Pointer(v17 + 60))
	}
	return 1
}

//export nox_xxx_charmCreature1_5011F0
func nox_xxx_charmCreature1_5011F0(a1 *C.int) C.int {
	a1u := (*[20]uint32)(unsafe.Pointer(a1))
	o4 := (*C.nox_object_t)(unsafe.Pointer(uintptr(a1u[4])))
	if a1u[5] != 0 {
		s, freeS := alloc.CString("ConfuseEnchantDuration")
		v14 := C.nox_xxx_gamedataGetFloat_419D40((*C.char)(unsafe.Pointer(s)))
		freeS()
		v1 := C.nox_float2int(C.float(v14))
		nox_xxx_buffApplyTo_4FF380((*C.nox_object_t)(unsafe.Pointer(uintptr(a1u[12]))), 3, C.short(v1), C.char(a1u[2]))
		C.sub_4E7540(o4, (*C.nox_object_t)(unsafe.Pointer(uintptr(a1u[12]))))
		return 1
	}
	v3 := C.nox_xxx_spellFlags_424A70(C.int(a1u[1]))
	v4 := C.nox_xxx_spellFlySearchTarget_540610((*C.float2)(unsafe.Pointer(&a1u[13])), o4, C.int(v3), 300.0, 0, o4)
	a1u[12] = uint32(uintptr(unsafe.Pointer(v4)))
	if v4 == nil {
		s, freeS := alloc.CString("Summon.c:CharmNoCreatureCloseEnough")
		C.nox_xxx_netPriMsgToPlayer_4DA2C0(o4, (*C.char)(unsafe.Pointer(s)), 0)
		freeS()
		C.nox_xxx_aud_501960(16, o4, 0, 0)
		return 1
	}
	p4 := uintptr(unsafe.Pointer(v4))
	if (*(*uint8)(unsafe.Pointer(p4+8))&2) != 0 && C.nox_xxx_creatureIsMonitored_500CC0(o4, v4) == 0 {
		v5 := C.nox_xxx_creatureIsCharmableByTT_4272B0(C.int(*(*uint16)(unsafe.Pointer(p4 + 4))))
		p6 := uintptr(a1u[4])
		if (*(*uint8)(unsafe.Pointer(p6+8))&4) != 0 && C.nox_cheat_charmall == 0 {
			if v5 == 0 {
				s, freeS := alloc.CString("Summon.c:CreatureNotCharmable")
				C.nox_xxx_netPriMsgToPlayer_4DA2C0(o4, (*C.char)(unsafe.Pointer(s)), 0)
				freeS()
				a1u[12] = 0
				C.nox_xxx_aud_501960(16, o4, 0, 0)
				return 1
			}
			pi := uintptr(*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p6 + 748))) + 276)))
			if *(*uint32)(unsafe.Pointer(pi + 4*uintptr(v5) + 4244)) == 0 {
				a1u[12] = 0
				s, freeS := alloc.CString("Summon.c:NeedGuideToCharm")
				C.nox_xxx_netPriMsgToPlayer_4DA2C0(o4, (*C.char)(unsafe.Pointer(s)), 0)
				freeS()
				C.nox_xxx_aud_501960(16, o4, 0, 0)
				return 1
			}
		}
		v7 := C.nox_xxx_guideGetUnitSize_427460(v5) - 1
		var v10 uint32
		if v7 <= 0 {
			s, freeS := alloc.CString("CharmSmallDuration")
			v9 := C.nox_xxx_gamedataGetFloatTable_419D70((*C.char)(unsafe.Pointer(s)), C.int(a1u[2])-1)
			freeS()
			v10 = uint32(C.nox_float2int(C.float(v9)))
		} else if v7 == 1 {
			s, freeS := alloc.CString("CharmMediumDuration")
			v9 := C.nox_xxx_gamedataGetFloatTable_419D70((*C.char)(unsafe.Pointer(s)), C.int(a1u[2])-1)
			freeS()
			v10 = uint32(C.nox_float2int(C.float(v9)))
		} else if v7 == 3 {
			s, freeS := alloc.CString("CharmLargeDuration")
			v9 := C.nox_xxx_gamedataGetFloatTable_419D70((*C.char)(unsafe.Pointer(s)), C.int(a1u[2])-1)
			freeS()
			v10 = uint32(C.nox_float2int(C.float(v9)))
		} else {
			v10 = uint32(uintptr(unsafe.Pointer(a1)))
		}
		a1u[17] = v10 + uint32(C.gameFrame())
		nox_xxx_buffApplyTo_4FF380((*C.nox_object_t)(unsafe.Pointer(uintptr(a1u[12]))), 28, C.short(uint16(v10)+1), 5)
		C.nox_xxx_netStartDurationRaySpell_4FF130(C.int(uintptr(unsafe.Pointer(a1))))
		return 0
	}
	a1u[12] = 0
	C.nox_xxx_aud_501960(16, o4, 0, 0)
	return 1
}

//export nox_xxx_charmCreatureFinish_5013E0
func nox_xxx_charmCreatureFinish_5013E0(a1 *C.int) C.int {
	a1u := (*[20]uint32)(unsafe.Pointer(a1))
	o4 := (*C.nox_object_t)(unsafe.Pointer(uintptr(a1u[4])))
	p1 := uintptr(a1u[12])
	if p1 == 0 || (*(*uint32)(unsafe.Pointer(p1+16))&0x8020) != 0 {
		C.nox_xxx_aud_501960(16, o4, 0, 0)
		return 1
	}
	o12 := (*C.nox_object_t)(unsafe.Pointer(p1))
	if C.nox_xxx_calcDistance_4E6C00(o4, o12) > 300.0 {
		if (*(*uint8)(unsafe.Pointer(uintptr(a1u[4]) + 8)) & 4) != 0 {
			s, freeS := alloc.CString("Summon.c:CharmBrokenDistance")
			C.nox_xxx_netPriMsgToPlayer_4DA2C0(o4, (*C.char)(unsafe.Pointer(s)), 0)
			freeS()
		}
		C.nox_xxx_aud_501960(16, o4, 0, 0)
		return 1
	}
	if a1u[17]-1 != uint32(C.gameFrame()) {
		return 0
	}
	if C.nox_cheat_charmall == 0 {
		if (*(*uint32)(unsafe.Pointer(p1 + 12)) & 0x2000) != 0 {
			s, freeS := alloc.CString("Summon.c:CreatureControlImpossible")
			C.nox_xxx_netPriMsgToPlayer_4DA2C0(o4, (*C.char)(unsafe.Pointer(s)), 0)
			freeS()
			C.nox_xxx_aud_501960(16, o4, 0, 0)
			return 1
		}
		if (*(*uint8)(unsafe.Pointer(uintptr(a1u[4]) + 8)) & 4) != 0 {
			v6 := C.nox_xxx_creatureIsCharmableByTT_4272B0(C.int(*(*uint16)(unsafe.Pointer(p1 + 4))))
			if !bool(C.nox_xxx_checkSummonedCreaturesLimit_500D70(o4, v6)) {
				s, freeS := alloc.CString("Summon.c:CreatureControlFailed")
				C.nox_xxx_netPriMsgToPlayer_4DA2C0(o4, (*C.char)(unsafe.Pointer(s)), 0)
				freeS()
				C.nox_xxx_aud_501960(16, o4, 0, 0)
				return 1
			}
		}
	}
	C.nox_xxx_spellBuffOff_4FF5B0(o12, 28)
	if C.nox_xxx_findParentChainPlayer_4EC580(o12) == o4 {
		if (*(*uint8)(unsafe.Pointer(uintptr(a1u[4]) + 8)) & 4) != 0 {
			s, freeS := alloc.CString("Summon.c:CreatureAlreadyOwned")
			C.nox_xxx_netPriMsgToPlayer_4DA2C0(o4, (*C.char)(unsafe.Pointer(s)), 0)
			freeS()
		}
		C.nox_xxx_aud_501960(16, o4, 0, 0)
		return 1
	}
	C.nox_xxx_unitClearOwner_4EC300(o12)
	C.nox_xxx_unitSetOwner_4EC290(o4, o12)
	if C.nox_xxx_servObjectHasTeam_419130(C.int(p1+48)) != 0 {
		C.nox_xxx_netChangeTeamMb_419570(unsafe.Pointer(p1+48), C.int(*(*uint32)(unsafe.Pointer(p1 + 36))))
	}
	v10 := uintptr(*(*uint32)(unsafe.Pointer(p1 + 748)))
	*(*uint32)(unsafe.Pointer(v10 + 1440)) |= 0x80
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		v12 := C.nox_xxx_objectTypeByIndHealthData(C.int(*(*uint16)(unsafe.Pointer(p1 + 4))))
		v13 := uint16(C.nox_xxx_unitGetHP_4EE780(o12))
		v14 := uintptr(*(*uint32)(unsafe.Pointer(v10 + 484)))
		var v15 uint16
		if v14 != 0 {
			v15 = *(*uint16)(unsafe.Pointer(v14 + 72))
		} else {
			v15 = *(*uint16)(unsafe.Add(v12, 4))
		}
		*(*uint16)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p1 + 556))) + 4)) = v15
		if v13 > v15 {
			C.nox_xxx_unitSetHP_4E4560(o12, C.uint16_t(v15))
		}
	}
	if (*(*uint8)(unsafe.Pointer(uintptr(a1u[4]) + 8)) & 4) != 0 {
		v17 := uintptr(*(*uint32)(unsafe.Pointer(uintptr(a1u[4]) + 748)))
		pi := uintptr(*(*uint32)(unsafe.Pointer(v17 + 276)))
		C.nox_xxx_orderUnit_533900(o4, o12, C.int(*(*uint32)(unsafe.Pointer(pi + 3648))))
		*(*uint32)(unsafe.Pointer(p1 + 12)) |= 0x180
		pl := C.int(*(*uint8)(unsafe.Pointer(pi + 2064)))
		C.nox_xxx_netReportAcquireCreature_4D91A0(pl, o12)
		C.nox_xxx_netMarkMinimapObject_417190(pl, o12, 1)
		C.nox_xxx_netSendSimpleObject2_4DF360(pl, o12)
		if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
			C.sub_50E140(C.int(p1))
		}
	} else {
		C.nox_xxx_orderUnit_533900(o4, o12, 4)
	}
	v22 := C.nox_xxx_spellGetAud44_424800(C.int(a1u[1]), 1)
	C.nox_xxx_aud_501960(v22, o4, 0, 0)
	return 1
}

//export nox_xxx_charmCreature2_501690
func nox_xxx_charmCreature2_501690(a1 C.int) C.int {
	res := uintptr(*(*uint32)(unsafe.Pointer(uintptr(uint32(a1)) + 48)))
	if res != 0 && (*(*uint32)(unsafe.Pointer(res+16))&0x8020) == 0 {
		o := (*C.nox_object_t)(unsafe.Pointer(res))
		C.nox_xxx_spellBuffOff_4FF5B0(o, 5)
		C.nox_xxx_spellBuffOff_4FF5B0(o, 28)
		return C.int(res)
	}
	return C.int(res)
}

//export nox_xxx_banishUnit_5017F0
func nox_xxx_banishUnit_5017F0(unit C.int) {
	if *memmap.PtrUint32(0x5D4594, 1570280) == 0 {
		s, freeS := alloc.CString("Glyph")
		*memmap.PtrUint32(0x5D4594, 1570280) = uint32(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(s))))
		freeS()
	}
	if unit == 0 {
		return
	}
	p := uintptr(uint32(unit))
	glyphID := *memmap.PtrUint32(0x5D4594, 1570280)
	for v1 := uintptr(*(*uint32)(unsafe.Pointer(p + 504))); v1 != 0; {
		v2 := uintptr(*(*uint32)(unsafe.Pointer(v1 + 496)))
		if uint32(*(*uint16)(unsafe.Pointer(v1 + 4))) == glyphID {
			C.nox_xxx_delayedDeleteObject_4E5CC0((*C.nox_object_t)(unsafe.Pointer(v1)))
		}
		v1 = v2
	}
	C.nox_xxx_netSendPointFx_522FF0(C.char(int8(129-256)), (*C.float2)(unsafe.Pointer(p+56)))
	ud := uintptr(*(*uint32)(unsafe.Pointer(p + 748)))
	C.nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(ud+1264), nil, unsafe.Pointer(p), 7)
	C.nox_xxx_delayedDeleteObject_4E5CC0((*C.nox_object_t)(unsafe.Pointer(p)))
}

//export sub_501C00
func sub_501C00(a1 *C.float, a2p *C.nox_object_t) C.char {
	var v2 uint8
	if a2p != nil {
		p := uintptr(unsafe.Pointer(a2p))
		v3 := *(*uint32)(unsafe.Pointer(p + 8))
		if (v3 & 4) != 0 {
			pi := uintptr(*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 748))) + 276)))
			v2 = *(*uint8)(unsafe.Pointer(pi + 3668))
			if v2 != 0 {
				return C.char(v2)
			}
		} else if (v3 & 2) != 0 {
			idx := *(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 748)))))
			v4 := C.nox_xxx_polygonGetByIdx_4214A0(C.int(idx))
			if v4 != nil {
				v2 = *(*uint8)(unsafe.Add(unsafe.Pointer(v4), 130))
				if v2 != 0 {
					return C.char(v2)
				}
			}
		}
	}
	a1s := (*[2]C.float)(unsafe.Pointer(a1))
	var v9 C.int2
	v9.field_0 = C.nox_float2int(a1s[0])
	v9.field_4 = C.nox_float2int(a1s[1])
	v7 := C.nox_xxx_polygonIsPlayerInPolygon_4217B0(&v9, 0)
	if v7 != nil {
		b := (uint32(v7.field_0[32]) >> 16) & 0xFF
		return C.char(b)
	}
	return C.char(v2)
}

//export nox_xxx_netUpdateRemotePlr_501CA0
func nox_xxx_netUpdateRemotePlr_501CA0(a1p *C.nox_object_t) {
	p := uintptr(unsafe.Pointer(a1p))
	v2 := uintptr(*(*uint32)(unsafe.Pointer(p + 748)))
	v3 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 276)))
	var v18 uint8
	v4 := uintptr(*(*uint32)(unsafe.Pointer(v3 + 3628)))
	if (*(*uint8)(unsafe.Pointer(v3+3680))&3) == 0 || v4 == 0 {
		if *(*int32)(unsafe.Pointer(v3 + 3664)) == -559023410 {
			C.nox_xxx_questCheckSecretArea_421C70(a1p)
		}
		v5 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 276)))
		v18 = *(*uint8)(unsafe.Pointer(v5 + 3668))
	} else if (*(*uint8)(unsafe.Pointer(v4 + 8)) & 4) != 0 {
		v5 := uintptr(*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v4 + 748))) + 276)))
		v18 = *(*uint8)(unsafe.Pointer(v5 + 3668))
	} else {
		var v17 C.int2
		v17.field_0 = C.nox_float2int(C.float(*(*float32)(unsafe.Pointer(v4 + 56))))
		v17.field_4 = C.nox_float2int(C.float(*(*float32)(unsafe.Pointer(v4 + 60))))
		v8 := C.nox_xxx_polygonIsPlayerInPolygon_4217B0(&v17, 0)
		if v8 != nil {
			v18 = uint8((uint32(v8.field_0[32]) >> 16) & 0xFF)
		}
	}
	nox_xxx_netUpdateRemotePlr_501CA0_B(a1p, unsafe.Pointer(v2), int8(v18))
}
