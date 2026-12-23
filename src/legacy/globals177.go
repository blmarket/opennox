package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

type summonSpellData struct {
	_         [4]byte
	Spell     uint32
	_         [8]byte
	Caster    *server.Object
	_         [48]byte
	Frame     uint32
	ThingType uint16
	Pos       [8]byte
	Dir       uint8
	_         [2]byte
	Done      uint8
}

// Functions of the updates of the switches, the sounds of the moves of the monsters, the effects
// before the attacks of the players, the ends of the summons, and the uses of the warps of the
// quests, ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_updateSwitch_53B320
func nox_xxx_updateSwitch_53B320(a1 *C.uint32_t) C.char {
	// Updates the switch a1: of the flag 0x1000000 at 16, its flag 0x40 is unset (and of a collide
	// at 696 and the flag 0x40 set, it is added to the list of the objects of collides or updates);
	// else its sync is needed (once, of the flag at 132), and its flag 0x40 is set. Its result is
	// the low byte of the flags, or of the result of the add.
	p := unsafe.Pointer(a1)
	v1 := uint32(AsObjectP(p).ObjFlags)
	if v1&0x1000000 != 0 {
		AsObjectP(p).ObjFlags = object.Flags(v1 &^ 0x40)
		if uint32(uintptr(AsObjectP(p).Collide)) != 0 && v1&0x40 != 0 {
			return nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p))
		}
		return C.char(uint8(v1 &^ 0x40))
	}
	if AsObjectP(p).Field33 == 0 {
		nox_xxx_unitNeedSync_4E44F0((*C.nox_object_t)(p))
		AsObjectP(p).Field33 = 1
	}
	v1 = uint32(AsObjectP(p).ObjFlags) | 0x40
	AsObjectP(p).ObjFlags = object.Flags(v1)
	return C.char(uint8(v1))
}

// moveSound plays the sound of the moves (at 72 of the sound set) of the monster p, of a sound
// set. Its result is the low byte of the address of the sound set.
func moveSound(p unsafe.Pointer) uint8 {
	set := nox_xxx_monsterGetSoundSet_424300((*C.nox_object_t)(p))
	if set != nil {
		nox_xxx_aud_501960(int32((*monsterSoundSet)(set).move_sound), (*nox_object_t)(p), 0, 0)
	}
	return uint8(uintptr(set))
}

//export nox_xxx_monsterMoveAudio_534030
func nox_xxx_monsterMoveAudio_534030(a1 C.int) C.char {
	// Plays the sound of the moves of the monster a1 at the frames of the steps (at 100 and 104 of
	// its def at 484 of its data at 748): of the walks (the subclass 0x30 at 12), of the frame of
	// the walk of the players (of its code at 36), at its change; else of its frame at 481, of no
	// flag at 482. Its result is the low byte of the last value of the C code (of the frame, the
	// def, the flag or the sound set).
	p := intPtr(a1)
	ud := AsObjectP(p).UpdateData
	if uint8(AsObjectP(p).ObjSubClass)&0x30 != 0 {
		var cnt, ln C.int
		nox_xxx_animPlayerGetFrameRange_4F9F90(4, &cnt, &ln)
		d, n := uint32(ln)+1, uint32(cnt)
		v4 := AsObjectP(p).NetCode + gameFrame()
		v5 := v4 / d % n
		if v5 == (v4-1)/d%n {
			return C.char(uint8((v4 - 1) / d / n))
		}
		def := unsafe.Pointer(asMonsterUpdate(ud).MonsterDef)
		if v5 != asMonsterDef(def).MoveSndFrameA100 && v5 != asMonsterDef(def).MoveSndFrameB104 {
			return C.char(uint8(uintptr(def)))
		}
		return C.char(moveSound(p))
	}
	def := unsafe.Pointer(asMonsterUpdate(ud).MonsterDef)
	v7 := uint32(asMonsterUpdate(ud).Field120_1)
	if v7 != asMonsterDef(def).MoveSndFrameA100 && v7 != asMonsterDef(def).MoveSndFrameB104 {
		return C.char(uint8(uintptr(def)))
	}
	if b := asMonsterUpdate(ud).Field120_2; b != 0 {
		return C.char(b)
	}
	return C.char(moveSound(p))
}

//export nox_xxx_playerPreAttackEffects_538290
func nox_xxx_playerPreAttackEffects_538290(a1, a2, a3, a4 C.int) C.int {
	// Applies the effects before the attacks (at 52) of the 2 modifiers (at 8 of the init data at
	// 692) of the weapon a3 of the attacker a1, of the target a2 and the damage a4: but of a target
	// of the classes 6 not an enemy of the attacker (but for the gameplay flag 1), or of an attacker
	// of the buffs 23 or 27. Its result is 1 for the buffs, else 0.
	if a3 == 0 {
		return 0
	}
	mods := (*server.ModifierInitData)(AsObjectP(intPtr(a3)).InitData)
	if !bool(nox_xxx_CheckGameplayFlags_417DA0(1)) && a2 != 0 && uint8(AsObjectP(intPtr(a2)).ObjClass)&6 != 0 &&
		nox_xxx_unitIsEnemyTo_5330C0((*nox_object_t)(intPtr(a2)), (*nox_object_t)(intPtr(a1))) == 0 {
		return 0
	}
	if r := nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(intPtr(a1)), 23); r != 0 {
		return r
	}
	if r := nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(intPtr(a1)), 27); r != 0 {
		return r
	}
	for _, m := range mods.Modifiers[2:4] {
		if m == nil {
			continue
		}
		if fn := m.AttackPreHit52.Fnc; fn != nil {
			ccall.CallVoidInt5(fn, int(uintptr(unsafe.Pointer(m))), int(a3), int(a2), int(a1), int(a4))
		}
	}
	return 0
}

//export nox_xxx_summonFinish_5010D0
func nox_xxx_summonFinish_5010D0(a1 C.int) C.int {
	// Ends the summon a1 (of its spell at 4, its caster at 16, its frame at 68): at the frame
	// before it, the creature (of the type at 72, the position at 74 and the direction at 82) is
	// summoned (of a sound), and the flag at 85 is set; but for the casters of players without the
	// scroll of the beast (at 4244 of the player, of the flag 512 of the game) or over the limit of
	// the creatures. Of no caster, or the flags 0x8020 at 16 of it, nothing is done. Its result is 0
	// before the frame, else 1.
	s := (*summonSpellData)(intPtr(a1))
	caster := s.Caster
	if caster == nil || uint32(caster.ObjFlags)&0x8020 != 0 {
		return 1
	}
	if s.Frame-1 != gameFrame() {
		return 0
	}
	ind := int(int32(s.Spell - 74))
	if uint8(caster.ObjClass)&4 != 0 {
		ud := caster.UpdateData
		if nox_common_gameFlags_check_40A5C0(512) && summonGuideLevel(asPlayerUpdate(ud).Player, ind) == 0 {
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(unsafe.Pointer(s.Caster)), internCStr("Summon.c:NeedGuideToSummon"), 0)
			return 1
		}
		if !nox_xxx_checkSummonedCreaturesLimit_500D70((*nox_object_t)(unsafe.Pointer(s.Caster)), ind) {
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(unsafe.Pointer(s.Caster)), internCStr("Summon.c:CreatureControlFailed"), 0)
			return 1
		}
	}
	obj := nox_xxx_unitDoSummonAt_5016C0(int(s.ThingType), (*float32)(unsafe.Pointer(&s.Pos[0])), (*nox_object_t)(unsafe.Pointer(s.Caster)), C.uchar(s.Dir))
	if obj != nil {
		nox_xxx_aud_501960(899, obj, 0, 0)
	}
	s.Done = 1
	return 1
}

//export sub_53F830
func sub_53F830(a1, a2 C.int) C.int {
	// Uses the warp a2 by the player a1: of the warps open (sub_4D75E0), the player is informed
	// of the threshold of the next stage of the quest, else of the warp closed; at most once in 3
	// seconds (of the frame at 256 of the use data at 736 of the warp, or of none), of the warp in
	// sight. Its result is 1.
	p, warp := intPtr(a1), intPtr(a2)
	if uint8(AsObjectP(p).ObjClass)&4 == 0 {
		return 1
	}
	ud := AsObjectP(p).UpdateData
	use := (*readableText)(AsObjectP(warp).UseData.Ptr)
	v5 := use.Field256
	if (gameFrame()-v5 > 3*gameFPS() || v5 == 0) && nox_xxx_mapCheck_537110((*nox_object_t)(p), (*nox_object_t)(warp)) == 1 {
		if sub_4D75E0() != 0 {
			lvl := nox_game_getQuestStage_4E3CC0()
			v := C.int(nox_server_questNextStageThreshold_4D74F0(int(lvl)))
			nox_xxx_netInformTextMsg_4DA0F0(C.int(asPlayerUpdate(ud).Player.PlayerInd), 21, &v)
		} else {
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p), internCStr("GeneralPrint:WarpClosed"), 1)
		}
		use.Field256 = gameFrame()
	}
	return 1
}
