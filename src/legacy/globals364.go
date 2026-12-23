package legacy

/*
#include "GAME4_3.h"
*/
import "C"
import (
	"encoding/binary"
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func sightDistanceSq(a, b unsafe.Pointer) float64 {
	dx := float64(AsObjectP(a).PosVec.X - AsObjectP(b).PosVec.X)
	dy := float64(AsObjectP(a).PosVec.Y - AsObjectP(b).PosVec.Y)
	return dx*dx + dy*dy
}

//export nox_xxx_aiLostSight_528560
func nox_xxx_aiLostSight_528560(unit, index C.int) C.int {
	p := intPtr(unit)
	d := AsObjectP(p).UpdateData
	ud := asMonsterUpdate(d)
	target := u32Ptr(ud.ObjectRefs[index])
	lostSightDebug364(C.uint32_t(gameFrame()), nox_xxx_getUnitName_4E39D0((*nox_object_t)(target)), C.int(AsObjectP(target).NetCode))
	nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&ud.ScriptLostEnemy), target, p, 15)
	if cur := unsafe.Pointer(asMonsterUpdate(d).CurrentEnemy); cur == u32Ptr(ud.ObjectRefs[index]) {
		asMonsterUpdate(d).CurrentEnemy = nil
		asMonsterUpdate(d).Field300 = AsObjectP(cur).NetCode
	}
	n := asMonsterUpdate(d).Field282_1 - 1
	asMonsterUpdate(d).Field282_1 = n
	if int(index) >= int(n) {
		return C.int(n)
	}
	copy(ud.ObjectRefs[index:n], ud.ObjectRefs[index+1:n+1])
	// The legacy caller receives the address just past the compacted list.
	return C.int(uintptr(unsafe.Pointer(&ud.ObjectRefs[n])))
}

//export sub_528610
func sub_528610(unit C.int) {
	p := intPtr(unit)
	d := AsObjectP(p).UpdateData
	asMonsterUpdate(d).CurrentEnemy = nil
	best := float32(1e8)
	for i := 0; i < int(asMonsterUpdate(d).Field282_1); i++ {
		target := unsafe.Pointer(uintptr(asMonsterUpdate(d).ObjectRefs[i]))
		if target == unsafe.Pointer(uintptr(asMonsterUpdate(d).Field304)) {
			asMonsterUpdate(d).CurrentEnemy = AsObjectP(target)
			return
		}
		if nox_xxx_unitIsEnemyTo_5330C0((*nox_object_t)(p), (*nox_object_t)(target)) != 0 && nox_xxx_checkIsKillable_528190((*nox_object_t)(target)) != 0 {
			if dist := sightDistanceSq(p, target); dist < float64(best) {
				best = float32(dist)
				asMonsterUpdate(d).CurrentEnemy = AsObjectP(target)
			}
		}
	}
}

//export nox_xxx_monsterUpdateSeenEnemies_5286D0
func nox_xxx_monsterUpdateSeenEnemies_5286D0(candidate, unit C.int) {
	p, t := intPtr(unit), intPtr(candidate)
	if unit == candidate || uint8(AsObjectP(t).ObjClass)&6 == 0 || uint32(AsObjectP(t).ObjFlags)&0x8020 != 0 {
		return
	}
	flags := uint32(asMonsterUpdate(AsObjectP(p).UpdateData).StatusFlags)
	if flags&0x400 == 0 && nox_xxx_unitIsEnemyTo_5330C0((*nox_object_t)(p), (*nox_object_t)(t)) == 0 || sub_528950(unit, candidate) != 0 {
		return
	}
	if flags&0x100 == 0 {
		dx := float64(AsObjectP(t).PosVec.X - AsObjectP(p).PosVec.X)
		dy := AsObjectP(t).PosVec.Y - AsObjectP(p).PosVec.Y
		dist := float32(math.Sqrt(dx*dx+float64(dy)*float64(dy)) + 0.001)
		dir := AsPointf(memmap.PtrOff(0x587000, 194136+8*uintptr(uint16(AsObjectP(p).Direction1))))
		if float64(dy/dist*dir.Y)+dx/float64(dist)*float64(dir.X) < 0.5 {
			return
		}
	}
	if nox_xxx_unitCanInteractWith_5370E0((*nox_object_t)(p), (*nox_object_t)(t), 0) != 0 {
		nox_xxx_monsterVisionSeeEnemy_5287B0(unit, candidate)
	}
}

//export nox_xxx_monsterVisionSeeEnemy_5287B0
func nox_xxx_monsterVisionSeeEnemy_5287B0(unit, candidate C.int) {
	p, t := intPtr(unit), intPtr(candidate)
	d := AsObjectP(p).UpdateData
	if asMonsterUpdate(d).Field282_1 == 16 {
		var far C.int
		var maxDist float32
		for i := 0; i < 16; i++ {
			other := unsafe.Pointer(uintptr(asMonsterUpdate(d).ObjectRefs[i]))
			if dist := sightDistanceSq(p, other); dist > float64(maxDist) {
				maxDist = float32(dist)
				far = C.int(uintptr(other))
			}
		}
		if float64(maxDist) <= sightDistanceSq(p, t) {
			return
		}
		sub_528910(unit, far)
	}
	n := asMonsterUpdate(d).Field282_1
	asMonsterUpdate(d).ObjectRefs[int(n)] = uint32(candidate)
	asMonsterUpdate(d).Field282_1 = n + 1
	obj := (*nox_object_t)(p)
	if gameFrame() > asMonsterUpdate(d).Field134 && nox_xxx_unitIsEnemyTo_5330C0(obj, (*nox_object_t)(t)) != 0 && (nox_xxx_unitIsZombie_534A40(unit) == 0 || uint32(AsObjectP(p).ObjFlags)&0x8000 == 0) {
		if sounds := nox_xxx_monsterGetSoundSet_424300(obj); sounds != nil {
			nox_xxx_aud_501960(int32((*monsterSoundSet)(sounds).recognize_sound), obj, 0, 0)
		}
		fps := int(gameFPS())
		asMonsterUpdate(d).Field134 = gameFrame() + uint32(nox_common_randomInt_415FA0(2*fps, 4*fps))
	}
	nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&(*server.MonsterUpdateData)(d).ScriptEnemySighted), t, p, 14)
}

//export sub_528910
func sub_528910(unit, target C.int) C.int {
	d := AsObjectP(intPtr(unit)).UpdateData
	n := C.int(asMonsterUpdate(d).Field282_1)
	for i := C.int(0); i < n; i++ {
		if asMonsterUpdate(d).ObjectRefs[int(i)] == uint32(target) {
			return nox_xxx_aiLostSight_528560(unit, i)
		}
	}
	return n
}

//export sub_528990
func sub_528990(target *C.nox_object_t) C.int {
	for obj := nox_xxx_getFirstUpdatableObject_4DA8A0(); obj != nil; obj = nox_xxx_getNextUpdatableObject_4DA8B0(obj) {
		p := unsafe.Pointer(obj)
		if uint8(AsObjectP(p).ObjClass)&2 != 0 && uint8(AsObjectP(p).ObjFlags)&0x20 == 0 {
			unit := C.int(uintptr(p))
			sub_528910(unit, C.int(uintptr(unsafe.Pointer(target))))
			sub_528610(unit)
		}
	}
	return 0
}

//export nox_xxx_unitUpdateSightMB_5281F0
func nox_xxx_unitUpdateSightMB_5281F0(obj *C.nox_object_t) {
	p := unsafe.Pointer(obj)
	unit := C.int(uintptr(p))
	d := AsObjectP(p).UpdateData
	if uint32(AsObjectP(p).ObjFlags)&0x8000 != 0 && nox_xxx_unitIsZombie_534A40(unit) == 0 {
		return
	}
	radius := float32(250)
	if nox_common_gameFlags_check_40A5C0(4096) {
		radius = 640
	}
	radius = max(radius, asMonsterUpdate(d).SightRange)
	checkLOS := gameFrame()-asMonsterUpdate(d).Field303 > 2*gameFPS()
	if checkLOS {
		asMonsterUpdate(d).Field303 = gameFrame()
	}
	changed := false
	for i := 0; i < int(asMonsterUpdate(d).Field282_1); {
		t := unsafe.Pointer(uintptr(asMonsterUpdate(d).ObjectRefs[i]))
		other := (*nox_object_t)(t)
		limit := float64(radius) + 30
		if uint32(AsObjectP(t).ObjFlags)&0x8020 != 0 || nox_xxx_unitCanSee_536FB0(obj, other, 0) == 0 ||
			sightDistanceSq(p, t) > float64(float32(limit*limit)) || sightMovementSq(p) > 1000 ||
			checkLOS && nox_xxx_unitCanInteractWith_5370E0(obj, other, 0) == 0 {
			nox_xxx_aiLostSight_528560(unit, C.int(i))
			changed = true
			continue
		}
		i++
	}
	if cur := unsafe.Pointer(asMonsterUpdate(d).CurrentEnemy); cur != nil && nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(cur), 28) != 0 {
		changed = true
	}
	if (asMonsterUpdate(d).CurrentEnemy == nil || gameFrame()-asMonsterUpdate(d).Field301 > 2*gameFPS()) && (asMonsterUpdate(d).Field302 <= gameFrame() || gameFrame() == memmap.Uint32(0x5D4594, 2487684)) {
		GetServer().S().Map.EachObjInCircle(asObjectS(obj).Pos(), radius, func(it *server.Object) bool {
			nox_xxx_monsterUpdateSeenEnemies_5286D0(C.int(uintptr(it.CObj())), unit)
			return true
		})
		asMonsterUpdate(d).Field301 = gameFrame()
		asMonsterUpdate(d).Field303 = gameFrame()
		changed = true
	}
	if changed {
		var prev uint32
		if cur := unsafe.Pointer(asMonsterUpdate(d).CurrentEnemy); cur != nil {
			prev = AsObjectP(cur).NetCode
		}
		sub_528610(unit)
		if cur := unsafe.Pointer(asMonsterUpdate(d).CurrentEnemy); cur != nil && prev != 0 && prev != AsObjectP(cur).NetCode {
			asMonsterUpdate(d).Field300 = prev
		}
	}
	if asMonsterUpdate(d).Field301 == gameFrame() {
		if uint32(asMonsterUpdate(d).StatusFlags)&0x400 != 0 || bool(nox_common_gameFlags_check_40A5C0(0x2000)) || asMonsterUpdate(d).CurrentEnemy != nil {
			asMonsterUpdate(d).Field302 = gameFrame() + uint32(nox_common_randomInt_415FA0(5, 10))
		} else {
			delay := 5 * gameFPS()
			dist := float32(sub_5336D0(obj))
			asMonsterUpdate(d).Field131 = math.Float32bits(dist)
			switch {
			case dist < 0:
				asMonsterUpdate(d).Field302 = gameFrame() + delay
			case dist > radius:
				asMonsterUpdate(d).Field302 = gameFrame() + 10 + uint32(int64(float64(dist-radius)*float64(delay)/(1000-float64(radius))))
			default:
				asMonsterUpdate(d).Field302 = gameFrame() + uint32(nox_common_randomInt_415FA0(5, 10))
			}
		}
	}
}

func sightMovementSq(p unsafe.Pointer) float64 {
	dx := float64(AsObjectP(p).PosVec.X - AsObjectP(p).PrevPos.X)
	dy := float64(AsObjectP(p).PosVec.Y - AsObjectP(p).PrevPos.Y)
	return dx*dx + dy*dy
}

//export nox_xxx_monsterCmdSend_528BD0
func nox_xxx_monsterCmdSend_528BD0(unit, source C.int, command *C.char, arg C.short) C.int {
	p := intPtr(unit)
	text := GoString(command)
	// The wire length includes the terminator and is truncated to one byte.
	size := byte(len(text) + 1)
	packet := make([]byte, 11+int(size))
	packet[0], packet[3], packet[8] = 0xa8, 8, size
	binary.LittleEndian.PutUint16(packet[1:], uint16(nox_xxx_netGetUnitCodeServ_578AC0((*nox_object_t)(p))))
	binary.LittleEndian.PutUint16(packet[4:], uint16(int64(AsObjectP(p).PosVec.X)))
	binary.LittleEndian.PutUint16(packet[6:], uint16(int64(AsObjectP(p).PosVec.Y)))
	binary.LittleEndian.PutUint16(packet[9:], uint16(arg))
	copy(packet[11:], text)
	send := func(player unsafe.Pointer) C.int {
		return C.int(nox_netlist_addToMsgListCli_40EBC0(int(unitPlayer(player)), 1, (*C.uchar)(&packet[0]), len(packet)))
	}
	if source != 0 {
		if uint8(AsObjectP(intPtr(source)).ObjClass)&4 == 0 {
			return source
		}
		return send(intPtr(source))
	}
	for player := nox_xxx_getFirstPlayerUnit_4DA7C0(); player != nil; player = nox_xxx_getNextPlayerUnit_4DA7F0(player) {
		send(unsafe.Pointer(player))
	}
	return 0
}

func lostSightDebug364(frame C.uint32_t, name *C.char, id C.int) {
	nox_ai_debug_printf_5341A0("%d: Lost sight of %s(#%d)\n", frame, name, id)
}
