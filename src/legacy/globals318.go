package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5_2.h"
#include "common__magic__speltree.h"
#include "common__net_list.h"
#include "server__magic__plyrspel.h"
#include "server__script__script.h"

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
	nox_object_t* target = (nox_object_t*)(uintptr_t)a2;
	target->func_damage(target, (nox_object_t*)(uintptr_t)a1, a1, dmg, 9);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export sub_4F9AB0
func sub_4F9AB0(a1p *C.nox_object_t) C.int {
	obj := asObjectS(a1p)
	path := (*server.PlayerUpdateData)(obj.UpdateData)
	idx := path.WaypointIndex
	if int(idx) >= len(path.Waypoints) {
		return 0
	}
	wp := path.Waypoints[idx]
	if wp == nil {
		return 0
	}
	var v7 C.float2
	v7.field_0 = C.float(wp.PosVec.X - obj.PosVec.X)
	v4 := float64(wp.PosVec.Y - obj.PosVec.Y)
	v7.field_4 = C.float(v4)
	if v4*float64(v7.field_4)+float64(v7.field_0)*float64(v7.field_0) >= 100.0 {
		obj.Direction2 = server.Dir16(C.nox_xxx_math_509ED0(&v7))
		if C.nox_xxx_testUnitBuffs_4FF350(a1p, 3) != 0 {
			obj.Direction2 = server.Dir16(C.nox_xxx_playerConfusedGetDirection_4F7A40(a1p))
		}
		v5 := uintptr(8 * int32(int16(obj.Direction2)))
		spd := obj.SpeedCur
		obj.ForceVec.X += (*memmap.PtrFloat32(0x587000, 194136+v5)) * spd
		obj.ForceVec.Y += (*memmap.PtrFloat32(0x587000, 194140+v5)) * spd
		return 1
	}
	C.nox_xxx_delayedDeleteObject_4E5CC0(asObjectC(wp))
	path.Waypoints[idx] = nil
	return 0
}

//export nox_xxx_playerInputAttack_4F9C70
func nox_xxx_playerInputAttack_4F9C70(a1p *C.nox_object_t) {
	if a1p == nil || C.nox_xxx_playerAimsAtEnemy_4F9DC0(C.int(uintptr(unsafe.Pointer(a1p)))) == 0 {
		return
	}
	obj := asObjectS(a1p)
	ud := (*server.PlayerUpdateData)(obj.UpdateData)
	v2 := ud.Player.WeaponEquip
	if v2 != 0 {
		if (v2&0x47F0000) != 0 && C.nox_common_mapPlrActionToStateId_4FA2B0(a1p) != 29 {
			wep := uintptr(ud.Field26)
			use := (*attackUseData)(AsObjectP(unsafe.Pointer(wep)).UseData.Ptr)
			if use.Field108 != 0 || use.Field109 == 0 {
				obj.Field34 = uint32(C.gameFrame())
				ud.Field59_0 = 0
				C.nox_xxx_playerSetState_4FA020(a1p, 1)
				C.nox_xxx_useByNetCode_53F8E0(C.int(uintptr(unsafe.Pointer(a1p))), C.int(wep))
			} else if C.nox_xxx_playerSubStamina_4F7D30(a1p, 45) != 0 {
				use.Flags |= 2
				obj.Field34 = uint32(C.gameFrame())
				ud.Field59_0 = 0
				C.nox_xxx_playerSetState_4FA020(a1p, 1)
			}
		} else if ud.State != 1 {
			v5 := C.nox_xxx_weaponGetStaminaByType_4F7E80(C.int(v2))
			v6 := int8(v5)
			if C.nox_xxx_playerSubStamina_4F7D30(a1p, v5) != 0 {
				obj.Field34 = uint32(C.gameFrame())
				ud.Field59_0 = 0
				if C.nox_xxx_playerSetState_4FA020(a1p, 1) == 0 {
					C.sub_4F7DB0(C.int(uintptr(unsafe.Pointer(a1p))), C.char(-int32(v6)))
				}
			}
		}
		C.nox_xxx_spellBuffOff_4FF5B0(a1p, 0)
		C.nox_xxx_spellBuffOff_4FF5B0(a1p, 23)
		C.nox_xxx_spellCancelDurSpell_4FEB10(67, a1p)
	} else if ud.State != 1 {
		C.nox_xxx_playerSetState_4FA020(a1p, 1)
	}
}

//export nox_xxx_playerAddGold_4FA590
func nox_xxx_playerAddGold_4FA590(a1 C.int, a2 C.int) *C.uint32_t {
	pl := (*server.PlayerUpdateData)(AsObjectP(intPtr(a1)).UpdateData).Player
	pl.GoldVal += uint32(a2)
	return C.sub_56F920(C.int(pl.ProtPlayerGold), a2)
}

//export nox_xxx_playerSubGold_4FA5D0
func nox_xxx_playerSubGold_4FA5D0(a1 C.int, a2 C.uint) *C.uint32_t {
	pl := (*server.PlayerUpdateData)(AsObjectP(intPtr(a1)).UpdateData).Player
	v4 := pl.GoldVal
	if v4 >= uint32(a2) {
		pl.GoldVal = v4 - uint32(a2)
	} else {
		pl.GoldVal = 0
	}
	return C.sub_56F920(C.int(pl.ProtPlayerGold), C.int(-int32(a2)))
}

//export nox_object_setGold_4FA620
func nox_object_setGold_4FA620(a1p *C.nox_object_t, a2 C.int) {
	if a1p == nil {
		return
	}
	obj := asObjectS(a1p)
	if obj.ObjClass&4 == 0 {
		return
	}
	pl := obj.UpdateDataPlayer().Player
	if a2 >= 0 || pl.GoldVal >= uint32(-int32(a2)) {
		pl.GoldVal += uint32(a2)
		C.sub_56F920(C.int(pl.ProtPlayerGold), a2)
	} else {
		pl.GoldVal = 0
		C.nox_xxx_playerResetProtectionCRC_56F7D0(C.int(pl.ProtPlayerGold), 0)
	}
}

// A player temporarily uses its monster state while the AI runs.
// Keep both links intact when reusing the allocation after respawn.
func resetBotData(ud *server.PlayerUpdateData) *C.nox_object_Monster_data_t {
	if ud.Bot == nil {
		ud.Bot = (*server.MonsterUpdateData)(unsafe.Pointer(nativeAlloc[C.nox_object_Monster_data_t]()))
		if ud.Bot == nil {
			return nil
		}
	} else {
		*ud.Bot = server.MonsterUpdateData{}
	}
	ud.Bot.BotPlayer = ud
	return (*C.nox_object_Monster_data_t)(unsafe.Pointer(ud.Bot))
}

//export nox_xxx_playerBotCreate_4FA700
func nox_xxx_playerBotCreate_4FA700(a1p *C.nox_object_t) C.int {

	obj := (*server.Object)(unsafe.Pointer(a1p))
	ud := (*server.PlayerUpdateData)(obj.UpdateData)
	v3 := resetBotData(ud)
	if v3 == nil {
		return 0
	}
	s, freeS := alloc.CString("NPC")
	v4 := C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(s)))
	freeS()
	v3.monsterDef = C.nox_xxx_monsterDefByTT_517560(v4)
	v3.retreatLevel = 0.25
	v3.field_335 = 1
	v3.resumeLevel = 0.8
	v3.field_337 = 1
	v3.statusFlags = 186376
	v3.field_361 = 0
	v3.aiStackInd = 0
	v3.aiStack[0].action = 5
	v3.aiAction = 38
	v3.aggression2 = 0.5
	v3.aggression = 0.83
	v3.sightRange = 150.0
	v3.field_329 = 30.0
	v3.field_333 = 255
	v3.field_330 = 1.0
	v3.field_331 = 30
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
	v3.direction = C.uint32_t(obj.Direction1)
	v3.pos.field_0 = C.float(obj.PosVec.X)
	v3.pos.field_4 = C.float(obj.PosVec.Y)
	cls := ud.Player.Info().PlayerClass()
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
	obj := (*server.Object)(unsafe.Pointer(a1))
	ud := (*server.PlayerUpdateData)(obj.UpdateData)
	if ud.Bot == nil {
		nox_xxx_playerBotCreate_4FA700((*C.nox_object_t)(unsafe.Pointer(a1)))
		if ud.Bot == nil {
			obj.Update = unsafe.Pointer(C.g318_fn_4F8100())
			return 0
		}
	}
	res := nox_xxx_respawnPlayerBot_4FAC70(C.int(uintptr(unsafe.Pointer(a1))))
	if res == 0 {
		bot := ud.Bot
		bot.StatusFlags |= 0x100
		C.nox_xxx_mobMorphFromPlayer_4FAAC0(a1)
		C.nox_xxx_unitUpdateMonster_50A5C0((*C.nox_object_t)(unsafe.Pointer(a1)))
		C.nox_xxx_mobMorphToPlayer_4FAAF0(a1)
		ud.State = server.PlayerState(C.nox_xxx_monsterActionToPlrState_4FABC0(C.int(uintptr(unsafe.Pointer(a1)))))
		ud.Field59_0 = bot.Field120_1
		ud.Player.Pos3632Vec = obj.PosVec
		res = C.int(math.Float32bits(obj.PosVec.Y))
	}
	return res
}

//export nox_xxx_respawnPlayerBot_4FAC70
func nox_xxx_respawnPlayerBot_4FAC70(a1 C.int) C.int {
	p := uintptr(uint32(a1))
	a1p := (*C.nox_object_t)(unsafe.Pointer(p))
	obj := (*server.Object)(unsafe.Pointer(a1p))
	bot := (*server.PlayerUpdateData)(obj.UpdateData).Bot
	v2 := C.sub_416640()
	if obj.HealthData.Cur == 0 {
		if uint32(C.gameFrame())-bot.Field137 < 2*uint32(C.gameFPS()) {
			return 1
		}
		nox_xxx_playerBotCreate_4FA700(a1p)
		C.nox_xxx_playerMakeDefItems_4EF7D0(a1, 1, 0)
		if C.dword_5d4594_2650652 == 0 || (*server.Settings)(unsafe.Pointer(v2)).PlayerSkeletons58 != [4]byte{} {
			C.nox_xxx_respawnPlayerImpl_53FBC0((*C.float)(unsafe.Pointer(&obj.PosVec)), C.int(int16(obj.Direction1)))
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
	ud := (*server.PlayerUpdateData)(asObjectS(a1p).UpdateData)
	cnt := byte(ud.TrapSpellsCnt)
	if cnt == 0 || int(cnt) > len(ud.TrapSpells) {
		return 0
	}
	sp := C.int(ud.TrapSpells[0])
	errCode := nox_xxx_checkPlrCantCastSpell_4FD150(a1p, sp, 0)
	target, freeTarget := alloc.New(server.SpellAcceptArg{})
	defer freeTarget()
	target.Obj = (*server.Object)(unsafe.Pointer(a2p))
	target.Pos.X = float32(ud.Field55)
	target.Pos.Y = float32(ud.Field56)
	if errCode != 0 {
		pl := ud.Player.PlayerInd
		C.g318_inform_msg(C.int(pl), errCode)
		C.nox_xxx_aud_501960(231, a1p, 0, 0)
	} else {
		C.nox_xxx_castSpellByUser_4FDD20(sp, a1p, unsafe.Pointer(target))
	}
	removeScheduledSpell(ud, cnt, true)
	return 1
}

//export nox_xxx_playerDoSchedSpellQueue_4FB1D0
func nox_xxx_playerDoSchedSpellQueue_4FB1D0(a1p *C.nox_object_t, a2p *C.nox_object_t) C.int {
	ud := (*server.PlayerUpdateData)(asObjectS(a1p).UpdateData)
	cnt := byte(ud.TrapSpellsCnt)
	if cnt == 0 || int(cnt) > len(ud.TrapSpells) {
		return 0
	}
	sp := C.int(ud.TrapSpells[cnt-1])
	errCode := nox_xxx_checkPlrCantCastSpell_4FD150(a1p, sp, 0)
	target, freeTarget := alloc.New(server.SpellAcceptArg{})
	defer freeTarget()
	target.Obj = (*server.Object)(unsafe.Pointer(a2p))
	target.Pos.X = float32(ud.Field55)
	target.Pos.Y = float32(ud.Field56)
	if errCode != 0 {
		pl := ud.Player.PlayerInd
		C.g318_inform_msg(C.int(pl), errCode)
		C.nox_xxx_aud_501960(231, a1p, 0, 0)
	} else {
		C.nox_xxx_castSpellByUser_4FDD20(sp, a1p, unsafe.Pointer(target))
	}
	removeScheduledSpell(ud, cnt, false)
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
		caster := AsObjectP(unsafe.Pointer(uintptr(v0.caster)))
		if (caster.ObjFlags & 0x8020) != 0 {
			v0 = unlinkAndFree(v0)
			continue
		}
		if int32(C.gameFrame()) < int32(v0.frame) {
			v0 = v0.next
			continue
		}
		var ud *server.PlayerUpdateData
		if (caster.ObjClass & 4) != 0 {
			ud = caster.UpdateDataPlayer()
		}
		idx := int(v0.spell_ind)
		if idx >= len(v0.spells) {
			v0 = unlinkAndFree(v0)
			continue
		}
		v24 := uint32(v0.spells[idx])
		if v0.phoneme_ind == 0 && ud != nil {
			buf, freeBuf := alloc.New(bytePacket{})
			buf.Op = 112
			buf.Value = uint8(v24)
			pl := ud.Player.PlayerInd
			C.nox_netlist_addToMsgListCli_40EBC0(C.int(pl), 1, (*C.uchar)(unsafe.Pointer(buf)), 2)
			freeBuf()
		}
		v7 := *(*uint32)(v0.phonemes)
		v8 := v24
		if v7 != v24 {
			v19 := C.sub_416640()
			v20 := uint8(C.nox_xxx_spellPhonemes_424A20(C.int(v24), C.int(v0.phoneme_ind)))
			if C.dword_5d4594_2650652 == 0 || (*server.Settings)(unsafe.Pointer(v19)).BroadcastGestures62 != [4]byte{} {
				C.sub_4FC960(C.int(v0.caster), C.char(v20))
			}
			v21 := C.nox_xxx_updateSpellRelated_424830(v0.phonemes, C.int(v20))
			v0.phonemes = v21
			if (caster.ObjClass & 4) != 0 {
				ud.SpellPhonemeLeaf = (*server.PhonemeLeaf)(v21)
			}
			v0.phoneme_ind++
			v0.frame = C.uint32_t(C.gameFrame()) + v0.delay
			v0 = v0.next
			continue
		}
		hasNext := idx+1 < len(v0.spells) && v0.spells[idx+1] != 0
		if v0.has_trap == 0 {
			if v8 != 34 && hasNext {
				v0.phoneme_ind = 0
				v0.phonemes = C.nox_xxx_spellGetDefArrayPtr_424820()
				v0.frame = C.uint32_t(C.gameFrame()) + v0.delay
				v0.spell_ind++
				v0 = v0.next
				continue
			}
		} else if v24 != 34 {
			if (caster.ObjClass & 4) != 0 {
				v10 := true
				cnt := min(int(byte(ud.TrapSpellsCnt)), len(ud.TrapSpells))
				for i := 0; i < cnt; i++ {
					if ud.TrapSpells[i] == v8 {
						pl := ud.Player.PlayerInd
						C.g318_inform_msg(C.int(pl), 6)
						v10 = false
					}
				}
				if v10 && cnt < len(ud.TrapSpells) {
					if sub_4FCF90(asObjectC(caster), C.int(v8), 2) < 0 {
						pl := ud.Player.PlayerInd
						C.g318_inform_msg(C.int(pl), 11)
						C.nox_xxx_aud_501960(232, asObjectC(caster), 0, 0)
					} else {
						appendTrapSpell(ud, v24)
					}
				}
			}
			if v8 != 34 && hasNext {
				v0.phoneme_ind = 0
				v0.phonemes = C.nox_xxx_spellGetDefArrayPtr_424820()
				v0.frame = C.uint32_t(C.gameFrame()) + v0.delay
				v0.spell_ind++
				v0 = v0.next
				continue
			}
		}
		if (caster.ObjClass & 4) != 0 {
			ud.Field55, ud.Field56 = ud.Player.CursorVec.X, ud.Player.CursorVec.Y
			if v0.field_48 != 0 {
				ud.Player.Obj3640 = caster
			} else {
				ud.Player.Obj3640 = ud.CursorObj
			}
			C.nox_xxx_playerSpell_4FB2A0_magic_plyrspel(asObjectC(caster))
			ud.SpellCastStart = 0
			ud.Field47_0 = 0
			ud.TrapSpellsCnt &^= 0xff
		} else {
			C.nox_xxx_castSpellByUser_4FDD20(C.int(v8), asObjectC(caster), nil)
		}
		v0 = unlinkAndFree(v0)
	}
}

//export sub_4FCF90
func sub_4FCF90(a1p *C.nox_object_t, a2 C.int, a3 C.int) C.int {
	p := asObjectS(a1p)
	if (p.ObjClass&4) == 0 || a2 == 0 {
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
	ud := p.UpdateDataPlayer()
	if int32(ud.ManaCur) >= int32(v5) {
		C.nox_xxx_playerManaSub_4EEBF0(C.int(uintptr(unsafe.Pointer(a1p))), v5)
		return v5
	}
	ud.Field20_0 = uint16(C.nox_xxx_spellManaCost_4249A0(a2, 1))
	ud.Field20_1 = uint16(C.gameFPS())
	return -1
}

//export sub_4FD030
func sub_4FD030(a1 C.int, a2 C.short) C.ushort {
	p := AsObjectP(intPtr(a1))
	if (p.ObjClass & 4) != 0 {
		return C.ushort(C.nox_xxx_playerManaAdd_4EEB80(asObjectC(p), a2))
	}
	return C.ushort(uint16(a1))
}

//export nox_xxx_checkPlrCantCastSpell_4FD150
func nox_xxx_checkPlrCantCastSpell_4FD150(a1p *C.nox_object_t, a2 C.int, a3 C.int) C.int {
	p := asObjectS(a1p)
	C.nox_xxx_findParentChainPlayer_4EC580(a1p)
	if a3 == 0 {
		if bool(C.nox_common_gameFlags_check_40A5C0(16)) {
			if *memmap.PtrUint32(0x5D4594, 1569704) == 0 {
				s, freeS := alloc.CString("Crown")
				*memmap.PtrUint32(0x5D4594, 1569704) = uint32(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(s))))
				freeS()
			}
			if bool(C.nox_xxx_spellHasFlags_424A50(a2, 0x80000)) {
				for v3 := p.Field129; v3 != nil; v3 = v3.Field128 {
					if uint32(v3.TypeInd) == *memmap.PtrUint32(0x5D4594, 1569704) {
						if C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(&p.TeamVal)))) != 0 {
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
				for v5 := p.Field129; v5 != nil; v5 = v5.Field128 {
					if uint32(v5.TypeInd) == *memmap.PtrUint32(0x5D4594, 1569708) {
						return 16
					}
				}
			}
		} else if bool(C.nox_common_gameFlags_check_40A5C0(32)) {
			if bool(C.nox_xxx_spellHasFlags_424A50(a2, 0x80000)) {
				for v6 := p.InvFirstItem; v6 != nil; v6 = v6.InvNextItem {
					if (v6.ObjClass & 0x10000000) != 0 {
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
	caster := asObjectS(a1p)
	a2a := caster.Shape.Circle.R + 4.0
	var v21 C.int2
	if a2p == nil {
		flags := C.nox_xxx_spellFlags_424A70(a3)
		if (caster.ObjClass & 4) != 0 {
			pi := caster.UpdateDataPlayer().Player
			var pt C.float2
			pt.field_0 = C.float(float64(pi.CursorVec.X))
			pt.field_4 = C.float(float64(pi.CursorVec.Y))
			a2p = C.nox_xxx_spellFlySearchTarget_540610(&pt, a1p, C.int(flags), 600.0, 0, a1p)
		} else {
			a2p = C.nox_xxx_spellFlySearchTarget_540610(nil, a1p, C.int(flags), 600.0, 0, a1p)
		}
	}
	dir := caster.Direction1.Vec()
	var v22 C.float4
	x0 := caster.PosVec.X
	y0 := caster.PosVec.Y
	v22.field_0 = C.float(x0)
	v22.field_4 = C.float(y0)
	v22.field_8 = C.float(float64(a2a)*float64(dir.X) + float64(x0) + float64(caster.VelVec.X))
	v22.field_C = C.float(float64(a2a)*float64(dir.Y) + float64(y0) + float64(caster.VelVec.Y))
	if C.nox_xxx_mapTraceRay_535250(&v22, nil, nil, 5) == 0 {
		return nil
	}
	s, freeS := alloc.CString("Magic")
	v12 := C.nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(s)))
	freeS()
	if v12 == nil {
		return nil
	}
	projectile := asObjectS(v12)
	data := projectile.UpdateDataSpellProjectile()
	data.Level16 = uint32(C.nox_xxx_spellGetPower_4FE7B0(a3, a1p))
	C.nox_xxx_createAt_4DAA50(v12, a1p, v22.field_8, v22.field_C)
	v14 := caster.Direction1
	projectile.Direction1 = v14
	projectile.Direction2 = v14
	data.Field0 = caster
	data.Field4 = uint32(uintptr(unsafe.Pointer(a2p)))
	data.Field8 = caster
	data.Spell12 = uint32(a3)
	C.nox_xxx_xferIndexedDirection_509E20(C.int(int16(v14)), &v21)
	dir = projectile.Direction1.Vec()
	spd := projectile.SpeedCur
	projectile.VelVec.X = dir.X*spd + caster.VelVec.X
	projectile.VelVec.Y = dir.Y*spd + caster.VelVec.Y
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
	p1 := AsObjectP(intPtr(a1))
	p2 := AsObjectP(intPtr(a2))
	o1 := asObjectC(p1)
	o2 := asObjectC(p2)
	if C.nox_xxx_testUnitBuffs_4FF350(o1, 22) != 0 && (p2.ObjFlags&0x8008) == 0 &&
		(p2.ObjClass&6) != 0 && C.nox_xxx_unitIsEnemyTo_5330C0(o1, o2) != 0 {
		v2 := C.int(p1.BuffsPower[22]) - 1
		C.nox_xxx_aud_501960(135, o1, 0, 0)
		C.nox_xxx_spellBuffOff_4FF5B0(o1, 22)
		s, freeS := alloc.CString("ShockDamage")
		v5 := C.nox_xxx_gamedataGetFloatTable_419D70((*C.char)(unsafe.Pointer(s)), v2)
		freeS()
		v3 := C.nox_float2int(C.float(v5))
		C.g318_call_dmg716(a2, a1, v3)
	}
	f2 := p2.ObjClass
	if (f2&0x20006) != 0 && (p2.ObjFlags&0x8020) == 0 && C.nox_xxx_unitsHaveSameTeam_4EC520(o2, o1) == 0 {
		C.nox_xxx_spellBuffOff_4FF5B0(o1, 0)
	}
	if (p1.ObjClass&4) != 0 && (f2&0x20000) != 0 && (p2.ObjFlags&0x8020) == 0 {
		C.nox_xxx_spellBuffOff_4FF5B0(o1, 0)
	}
}

//export nox_xxx_spellByBookInsert_4FE340
func nox_xxx_spellByBookInsert_4FE340(a1 C.int, a2 *C.int, a3 C.int, a4 C.int, a5 C.int) C.int {
	p := AsObjectP(intPtr(a1))
	o := asObjectC(p)
	if (p.ObjFlags & 0x8022) != 0 {
		return 0
	}
	a2s := unsafe.Slice((*int32)(unsafe.Pointer(a2)), 5)
	if a3 > C.int(len(a2s)) {
		return 0
	}
	for i := 0; i < 5; i++ {
		if a2s[i] < 0 || a2s[i] >= 137 {
			return 0
		}
	}
	if (p.ObjClass & 4) == 0 {
		return 0
	}
	ud := p.UpdateDataPlayer()
	if ud.Trade70 != nil {
		return 0
	}
	pi := ud.Player
	for i := 0; i < 5; i++ {
		if pi.SpellLvl[a2s[i]] == 0 && a2s[i] != 0 {
			return 0
		}
	}
	if ud.SpellCastStart != 0 {
		return 0
	}
	pl := C.int(pi.PlayerInd)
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
			if pi.PlayerClass() == 2 {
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
				if int32(byte(ud.CurTraps)) >= int32(int64(mx)) {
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
	ud.Field47_0 = 1
	ud.SpellCastStart = uint32(C.gameFrame())
	v20 := (*C.nox_magic_entity_t)(C.nox_alloc_class_new_obj_zero((*C.nox_alloc_class)(C.nox_alloc_magicEnt_1569668)))
	if v20 == nil {
		return 0
	}
	v20.caster = C.uint32_t(a1)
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
	p := asObjectS(unit)
	tt := uint32(p.TypeInd)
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
	if (p.ObjClass&2) != 0 && (p.ObjSubClass&0x1000) != 0 && buff == 11 && !bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
		if tt == hec {
			C.nox_xxx_aud_501960(582, unit, 0, 0)
		} else if tt == nec {
			C.nox_xxx_aud_501960(595, unit, 0, 0)
		}
		return
	}
	if (p.ObjFlags & 0x8022) != 0 {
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
	spell := (*server.DurSpell)(intPtr(a1))
	v1 := spell.Caster16
	v2 := C.int(int32(spell.Spell) - 74)
	if v1 == nil || (v1.ObjFlags&0x8020) != 0 || spell.Flag20 != 0 {
		return 1
	}
	o1 := asObjectC(v1)
	if (v1.ObjClass & 4) != 0 {
		pi := v1.UpdateDataPlayer().Player
		if bool(C.nox_common_gameFlags_check_40A5C0(4608)) && !hasBeastScroll(pi, int(v2)) {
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
	summon, free17 := alloc.New(summonRecord{})
	defer free17()
	if sub_500F40(a1, C.float(math.Float32frombits(uint32(uintptr(unsafe.Pointer(&summon.Position[0])))))) == 0 {
		return 1
	}
	summon.Direction = byte(v1.Direction1)
	v6 := C.nox_xxx_guideNameByN_427230(v2)
	summon.TypeID = uint16(C.nox_xxx_getNameId_4E3AA0(v6))
	cntPtr := memmap.PtrUint16(0x5D4594, 1570276)
	id := *cntPtr
	*cntPtr = id + 1
	summon.ID.set(id)
	if *cntPtr >= 0xFDE8 {
		*cntPtr = 0
	}
	summon.Field13 = 0
	*(*summonRecord)(unsafe.Pointer(&spell.Field72)) = *summon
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
	spell.Frame68 = uint32(v12) + uint32(C.gameFrame())
	C.nox_xxx_sendSummonStartFX_5236F0(
		C.short(id),
		(*C.float)(unsafe.Pointer(&summon.Position[0])),
		C.char(summon.Direction),
		C.short(summon.TypeID),
		C.short(v12),
	)
	return 0
}

//export sub_500F40
func sub_500F40(a1 C.int, a2 C.float) C.int {
	if a1 == 0 {
		return 0
	}
	spell := (*server.DurSpell)(intPtr(a1))
	v3 := spell.Caster16
	if v3 == nil || a2 == 0.0 {
		return 0
	}
	dst := (*types.Pointf)(unsafe.Pointer(uintptr(math.Float32bits(float32(a2)))))
	var v19 C.float4
	v19.field_0 = C.float(v3.PosVec.X)
	v19.field_4 = C.float(v3.PosVec.Y)
	v19.field_8 = C.float(spell.Pos2.X)
	v19.field_C = C.float(spell.Pos2.Y)
	if (v3.ObjClass & 4) != 0 {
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
			dst.X = float32(v19.field_8)
			dst.Y = float32(v19.field_C)
			return 1
		}
		v12 := spell.Caster16
		if (v12.ObjClass & 4) != 0 {
			pl := v12.UpdateDataPlayer().Player.PlayerInd
			C.g318_inform_msg(C.int(pl), 2)
		}
		return 0
	}
	if C.nox_xxx_mapTraceRay_535250(&v19, nil, nil, 9) != 0 {
		*dst = spell.Pos2
	} else {
		v17 := spell.Caster16
		*dst = v17.PosVec
	}
	return 1
}

//export nox_xxx_charmCreature1_5011F0
func nox_xxx_charmCreature1_5011F0(a1 *C.int) C.int {
	spell := (*server.DurSpell)(unsafe.Pointer(a1))
	o4 := asObjectC(spell.Caster16)
	if spell.Flag20 != 0 {
		s, freeS := alloc.CString("ConfuseEnchantDuration")
		v14 := C.nox_xxx_gamedataGetFloat_419D40((*C.char)(unsafe.Pointer(s)))
		freeS()
		v1 := C.nox_float2int(C.float(v14))
		nox_xxx_buffApplyTo_4FF380(asObjectC(spell.Target48), 3, C.short(v1), C.char(spell.Level))
		C.sub_4E7540(o4, asObjectC(spell.Target48))
		return 1
	}
	v3 := C.nox_xxx_spellFlags_424A70(C.int(spell.Spell))
	v4 := C.nox_xxx_spellFlySearchTarget_540610((*C.float2)(unsafe.Pointer(&spell.Pos2)), o4, C.int(v3), 300.0, 0, o4)
	spell.Target48 = asObjectS(v4)
	if v4 == nil {
		s, freeS := alloc.CString("Summon.c:CharmNoCreatureCloseEnough")
		C.nox_xxx_netPriMsgToPlayer_4DA2C0(o4, (*C.char)(unsafe.Pointer(s)), 0)
		freeS()
		C.nox_xxx_aud_501960(16, o4, 0, 0)
		return 1
	}
	p4 := asObjectS(v4)
	if (p4.ObjClass&2) != 0 && C.nox_xxx_creatureIsMonitored_500CC0(o4, v4) == 0 {
		v5 := C.nox_xxx_creatureIsCharmableByTT_4272B0(C.int(p4.TypeInd))
		p6 := spell.Caster16
		if (p6.ObjClass&4) != 0 && C.nox_cheat_charmall == 0 {
			if v5 == 0 {
				s, freeS := alloc.CString("Summon.c:CreatureNotCharmable")
				C.nox_xxx_netPriMsgToPlayer_4DA2C0(o4, (*C.char)(unsafe.Pointer(s)), 0)
				freeS()
				spell.Target48 = nil
				C.nox_xxx_aud_501960(16, o4, 0, 0)
				return 1
			}
			pi := p6.UpdateDataPlayer().Player
			if !hasBeastScroll(pi, int(v5)) {
				spell.Target48 = nil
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
			v9 := C.nox_xxx_gamedataGetFloatTable_419D70((*C.char)(unsafe.Pointer(s)), C.int(spell.Level)-1)
			freeS()
			v10 = uint32(C.nox_float2int(C.float(v9)))
		} else if v7 == 1 {
			s, freeS := alloc.CString("CharmMediumDuration")
			v9 := C.nox_xxx_gamedataGetFloatTable_419D70((*C.char)(unsafe.Pointer(s)), C.int(spell.Level)-1)
			freeS()
			v10 = uint32(C.nox_float2int(C.float(v9)))
		} else if v7 == 3 {
			s, freeS := alloc.CString("CharmLargeDuration")
			v9 := C.nox_xxx_gamedataGetFloatTable_419D70((*C.char)(unsafe.Pointer(s)), C.int(spell.Level)-1)
			freeS()
			v10 = uint32(C.nox_float2int(C.float(v9)))
		} else {
			v10 = uint32(uintptr(unsafe.Pointer(a1)))
		}
		spell.Frame68 = v10 + uint32(C.gameFrame())
		nox_xxx_buffApplyTo_4FF380(asObjectC(spell.Target48), 28, C.short(uint16(v10)+1), 5)
		C.nox_xxx_netStartDurationRaySpell_4FF130(C.int(uintptr(unsafe.Pointer(a1))))
		return 0
	}
	spell.Target48 = nil
	C.nox_xxx_aud_501960(16, o4, 0, 0)
	return 1
}

//export nox_xxx_charmCreatureFinish_5013E0
func nox_xxx_charmCreatureFinish_5013E0(a1 *C.int) C.int {
	spell := (*server.DurSpell)(unsafe.Pointer(a1))
	o4 := asObjectC(spell.Caster16)
	p1 := spell.Target48
	if p1 == nil || (p1.ObjFlags&0x8020) != 0 {
		C.nox_xxx_aud_501960(16, o4, 0, 0)
		return 1
	}
	o12 := asObjectC(p1)
	if C.nox_xxx_calcDistance_4E6C00(o4, o12) > 300.0 {
		if (spell.Caster16.ObjClass & 4) != 0 {
			s, freeS := alloc.CString("Summon.c:CharmBrokenDistance")
			C.nox_xxx_netPriMsgToPlayer_4DA2C0(o4, (*C.char)(unsafe.Pointer(s)), 0)
			freeS()
		}
		C.nox_xxx_aud_501960(16, o4, 0, 0)
		return 1
	}
	if spell.Frame68-1 != uint32(C.gameFrame()) {
		return 0
	}
	if C.nox_cheat_charmall == 0 {
		if (p1.ObjSubClass & 0x2000) != 0 {
			s, freeS := alloc.CString("Summon.c:CreatureControlImpossible")
			C.nox_xxx_netPriMsgToPlayer_4DA2C0(o4, (*C.char)(unsafe.Pointer(s)), 0)
			freeS()
			C.nox_xxx_aud_501960(16, o4, 0, 0)
			return 1
		}
		if (spell.Caster16.ObjClass & 4) != 0 {
			v6 := C.nox_xxx_creatureIsCharmableByTT_4272B0(C.int(p1.TypeInd))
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
		if (spell.Caster16.ObjClass & 4) != 0 {
			s, freeS := alloc.CString("Summon.c:CreatureAlreadyOwned")
			C.nox_xxx_netPriMsgToPlayer_4DA2C0(o4, (*C.char)(unsafe.Pointer(s)), 0)
			freeS()
		}
		C.nox_xxx_aud_501960(16, o4, 0, 0)
		return 1
	}
	C.nox_xxx_unitClearOwner_4EC300(o12)
	C.nox_xxx_unitSetOwner_4EC290(o4, o12)
	if C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(&p1.TeamVal)))) != 0 {
		C.nox_xxx_netChangeTeamMb_419570(unsafe.Pointer(&p1.TeamVal), C.int(p1.NetCode))
	}
	v10 := p1.UpdateDataMonster()
	v10.StatusFlags |= 0x80
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		v12 := C.nox_xxx_objectTypeByIndHealthData(C.int(p1.TypeInd))
		v13 := uint16(C.nox_xxx_unitGetHP_4EE780(o12))
		v14 := v10.MonsterDef
		var v15 uint16
		if v14 != nil {
			v15 = uint16(v14.HealthQuest72)
		} else {
			v15 = (*server.HealthData)(v12).Max
		}
		p1.HealthData.Max = v15
		if v13 > v15 {
			C.nox_xxx_unitSetHP_4E4560(o12, C.uint16_t(v15))
		}
	}
	if (spell.Caster16.ObjClass & 4) != 0 {
		pi := spell.Caster16.UpdateDataPlayer().Player
		C.nox_xxx_orderUnit_533900(o4, o12, C.int(pi.SummonOrderAll))
		p1.ObjSubClass |= 0x180
		pl := C.int(pi.PlayerInd)
		C.nox_xxx_netReportAcquireCreature_4D91A0(pl, o12)
		C.nox_xxx_netMarkMinimapObject_417190(pl, o12, 1)
		C.nox_xxx_netSendSimpleObject2_4DF360(pl, o12)
		if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
			C.sub_50E140(C.int(uintptr(unsafe.Pointer(p1))))
		}
	} else {
		C.nox_xxx_orderUnit_533900(o4, o12, 4)
	}
	v22 := C.nox_xxx_spellGetAud44_424800(C.int(spell.Spell), 1)
	C.nox_xxx_aud_501960(v22, o4, 0, 0)
	return 1
}

//export nox_xxx_charmCreature2_501690
func nox_xxx_charmCreature2_501690(a1 C.int) C.int {
	res := (*server.DurSpell)(intPtr(a1)).Target48
	if res != nil && (res.ObjFlags&0x8020) == 0 {
		o := asObjectC(res)
		C.nox_xxx_spellBuffOff_4FF5B0(o, 5)
		C.nox_xxx_spellBuffOff_4FF5B0(o, 28)
		return C.int(uintptr(unsafe.Pointer(res)))
	}
	return C.int(uintptr(unsafe.Pointer(res)))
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
	p := AsObjectP(intPtr(unit))
	glyphID := *memmap.PtrUint32(0x5D4594, 1570280)
	for v1 := p.InvFirstItem; v1 != nil; {
		v2 := v1.InvNextItem
		if uint32(v1.TypeInd) == glyphID {
			C.nox_xxx_delayedDeleteObject_4E5CC0(asObjectC(v1))
		}
		v1 = v2
	}
	C.nox_xxx_netSendPointFx_522FF0(C.char(int8(129-256)), (*C.float2)(unsafe.Pointer(&p.PosVec)))
	ud := p.UpdateDataMonster()
	C.nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&ud.ScriptDeath), nil, unsafe.Pointer(p), 7)
	C.nox_xxx_delayedDeleteObject_4E5CC0(asObjectC(p))
}

//export sub_501C00
func sub_501C00(a1 *C.float, a2p *C.nox_object_t) C.char {
	var v2 uint8
	if a2p != nil {
		p := asObjectS(a2p)
		v3 := p.ObjClass
		if (v3 & 4) != 0 {
			pi := p.UpdateDataPlayer().Player
			v2 = pi.Field3668
			if v2 != 0 {
				return C.char(v2)
			}
		} else if (v3 & 2) != 0 {
			idx := p.UpdateDataMonster().Field0
			v4 := C.nox_xxx_polygonGetByIdx_4214A0(C.int(idx))
			if v4 != nil {
				v2 = (*mapPolygon)(unsafe.Pointer(v4)).Region
				if v2 != 0 {
					return C.char(v2)
				}
			}
		}
	}
	a1s := (*C.float2)(unsafe.Pointer(a1))
	var v9 C.int2
	v9.field_0 = C.nox_float2int(a1s.field_0)
	v9.field_4 = C.nox_float2int(a1s.field_4)
	v7 := C.nox_xxx_polygonIsPlayerInPolygon_4217B0(&v9, 0)
	if v7 != nil {
		b := (*mapPolygon)(unsafe.Pointer(v7)).Region
		return C.char(b)
	}
	return C.char(v2)
}

//export nox_xxx_netUpdateRemotePlr_501CA0
func nox_xxx_netUpdateRemotePlr_501CA0(a1p *C.nox_object_t) {
	v2 := asObjectS(a1p).UpdateDataPlayer()
	v3 := v2.Player
	var v18 uint8
	v4 := v3.CameraFollowObj
	if (v3.Field3680&3) == 0 || v4 == nil {
		if v3.Field3664 == 0xDEADFACE {
			C.nox_xxx_questCheckSecretArea_421C70(a1p)
		}
		v5 := v2.Player
		v18 = v5.Field3668
	} else if (v4.ObjClass & 4) != 0 {
		v5 := v4.UpdateDataPlayer().Player
		v18 = v5.Field3668
	} else {
		var v17 C.int2
		v17.field_0 = C.nox_float2int(C.float(v4.PosVec.X))
		v17.field_4 = C.nox_float2int(C.float(v4.PosVec.Y))
		v8 := C.nox_xxx_polygonIsPlayerInPolygon_4217B0(&v17, 0)
		if v8 != nil {
			v18 = (*mapPolygon)(unsafe.Pointer(v8)).Region
		}
	}
	nox_xxx_netUpdateRemotePlr_501CA0_B(a1p, unsafe.Pointer(v2), int8(v18))
}
