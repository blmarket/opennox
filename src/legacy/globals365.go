package legacy

/*
#include <stdint.h>
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_monsterOnSpawnSpellcaster_529BC0
func nox_xxx_monsterOnSpawnSpellcaster_529BC0(unit C.int) {
	if unit == 0 {
		return
	}
	p := intPtr(unit)
	def := unsafe.Pointer(nox_xxx_monsterDefByTT_517560(C.int(AsObjectP(p).TypeInd)))
	if def == nil {
		return
	}
	d := AsObjectP(p).UpdateData
	if uint8(asMonsterUpdate(d).Field361>>8) == 0 {
		hp := AsObjectP(p).HealthData
		h := uint16(asMonsterDef(def).Health68)
		hp.Cur = h
		hp.Max = h
		hp.Field2 = h
	}
	flags := uint32(asMonsterDef(def).StatusFlags92)
	if uint8(asMonsterUpdate(d).Field361) != 1 {
		// Only the low 22 bits, except the per-instance flags, come from the definition.
		const inherited = (1<<22 - 1) &^ 0x19c40
		flags = uint32(asMonsterUpdate(d).StatusFlags)&^inherited | flags&inherited
	}
	if flags&0x20 == 0 {
		flags &^= 0x1800
	}
	asMonsterUpdate(d).StatusFlags = object.MonsterStatus(flags)
	if uint8(asMonsterUpdate(d).Field335) == 1 {
		asMonsterUpdate(d).RetreatLevel = math.Float32frombits(math.Float32bits(asMonsterDef(def).RetreatRatio80))
	}
	if uint8(asMonsterUpdate(d).Field337) == 1 {
		asMonsterUpdate(d).ResumeLevel = math.Float32frombits(math.Float32bits(asMonsterDef(def).ResumeRatio84))
	}
	if uint8(asMonsterUpdate(d).Field509) == 1 {
		nox_xxx_monsterAutoSpells_54C0C0((*nox_object_t)(p))
	}
}

//export nox_xxx_XFer_ReadMonsterBuffs_52AAB0
func nox_xxx_XFer_ReadMonsterBuffs_52AAB0(ptr *C.uint32_t) C.int {
	unit := C.int(uintptr(unsafe.Pointer(ptr)))
	obj := (*nox_object_t)(unsafe.Pointer(ptr))
	ver := int16(2)
	g349RW(unsafe.Pointer(&ver), 2)
	if ver < 1 || ver > 2 {
		return 0
	}
	count := byte(sub_424CB0(unit))
	g349RW(unsafe.Pointer(&count), 1)
	file := cryptfile.Global()
	if file.ReadOnly() {
		for range count {
			name, _ := file.ReadString8()
			enc, ok := server.ParseEnchant(name)
			if !ok {
				return 0
			}
			level, _ := file.ReadU8()
			duration, _ := file.ReadU32()
			target := asObjectS(obj)
			arg := server.SpellAcceptArg{Obj: target, Pos: target.Pos()}
			nox_xxx_spellAccept_4FD400(int(enc.Spell()), obj, obj, obj, unsafe.Pointer(&arg), int(level))
			AsObjectP(unsafe.Pointer(ptr)).BuffsDur[enc] = uint16(duration)
			if enc == server.ENCHANT_SHIELD && ver >= 2 {
				value, _ := file.ReadU32()
				if shield := sub_4FF2D0(51, unit); shield != 0 {
					asDurSpell(intPtr(shield)).Field72 = int32(value)
				}
			}
		}
		return 1
	}
	for id := sub_424D00(); id != -1; id = sub_424D20(id) {
		if nox_xxx_testUnitBuffs_4FF350(obj, C.char(id)) == 0 {
			continue
		}
		file.WriteString8(server.EnchantID(id).String())
		file.WriteU8(byte(nox_xxx_buffGetPower_4FF570(obj, id)))
		file.WriteU32(uint32(nox_xxx_unitGetBuffTimer_4FF550(obj, id)))
		if id == C.int(server.ENCHANT_SHIELD) {
			value := uint32(100)
			if shield := sub_4FF2D0(51, unit); shield != 0 {
				value = uint32(asDurSpell(intPtr(shield)).Field72)
			}
			file.WriteU32(value)
		}
	}
	return 1
}

//export nox_xxx_XFer_ActionData_529CE0
func nox_xxx_XFer_ActionData_529CE0(unit C.int) C.int {
	d := AsObjectP(intPtr(unit)).UpdateData
	file := cryptfile.Global()
	reading := file.ReadOnly()
	ver := int16(4)
	g349RW(unsafe.Pointer(&ver), 2)
	if ver > 4 {
		return 0
	}
	if ver >= 2 {
		enabled := byte(bool2int(bool(nox_common_gameFlags_check_40A5C0(1)) && !bool(nox_common_gameFlags_check_40A5C0(0x400000))))
		g349RW(unsafe.Pointer(&enabled), 1)
		if enabled == 0 {
			return 1
		}
	}
	frame := gameFrame()
	g349RW(unsafe.Pointer(&frame), 4)
	delta := C.int(gameFrame() - frame)
	ud := (*server.MonsterUpdateData)(d)
	raw := unsafe.Slice((*byte)(d), unsafe.Sizeof(*ud))
	field := func(off int, size uintptr) { g349RW(unsafe.Pointer(&raw[off]), size) }
	adjust := func(off int) { nox_xxx_AssignIfGreater_52A420((*C.int)(unsafe.Pointer(&raw[off])), delta) }
	timer := func(off int) { field(off, 4); adjust(off) }
	var reserved uint32
	g349RW(unsafe.Pointer(&reserved), 4)
	field(8, 4)
	if asMonsterUpdate(d).Field2 > 32 {
		return 0
	}
	field(12, 8*uintptr(asMonsterUpdate(d).Field2))
	field(268, 4)
	field(272, 8)
	field(280, 4)
	field(284, 1)
	if reading {
		adjust(280)
	}
	field(296, 4)
	count := int32(asMonsterUpdate(d).Field74)
	if count > 16 {
		return 0
	}
	reserved = 0
	for i := int32(0); i < count; i++ {

		if reading {
			idx, _ := file.ReadU32()
			monsterWaypoints(d)[i] = uint32(uintptr(unsafe.Pointer(sub_579C80(idx))))
		} else {
			g349RW(u32Ptr(monsterWaypoints(d)[i]), 4)
		}
		reserved++
	}
	field(364, 4)
	field(368, 8)
	field(376, 4)
	field(380, 8)
	var name string
	if reading {
		name, _ = file.ReadString8()
	} else {
		name = sound.ID(asMonsterUpdate(d).Field97).String()
		file.WriteString8(name)
	}
	asMonsterUpdate(d).Field97 = uint32(sound.ByName(name))
	field(396, 8)
	field(404, 4)
	if reading {
		adjust(404)
	}
	for _, off := range []int{481, 482, 483} {
		field(off, 1)
	}
	if ver < 3 {
		g349RW(unsafe.Pointer(&reserved), 4)
	}
	field(496, 4)
	field(500, 8)
	if reading {
		adjust(496)
	}
	// The original writer leaves the waypoint count in this reserved word.
	g349RW(unsafe.Pointer(&reserved), 4)
	timer(536)
	timer(540)
	field(544, 1)
	top := int(int8(uint8(asMonsterUpdate(d).AIStackInd)))
	if top >= 24 {
		return 0
	}
	for i := 0; i <= top; i++ {
		sub_52A440(unit, C.int(uintptr(unsafe.Pointer(&ud.AIStack[i]))), delta)
	}

	// References are saved as script IDs and resolved after the map loads.
	reference := func(off int, netCode bool) {
		if reading {
			field(off, 4)
			return
		}
		var p unsafe.Pointer
		if netCode {
			p = unsafe.Pointer(nox_server_getObjectFromNetCode_4ECCB0(C.int(*(*uint32)(unsafe.Pointer(&raw[off])))))
		} else {
			p = u32Ptr(*(*uint32)(unsafe.Pointer(&raw[off])))
		}
		var id uint32
		if p != nil {
			id = uint32(AsObjectP(p).ScriptIDVal)
		}
		file.WriteU32(id)
	}
	field(1129, 1)
	if asMonsterUpdate(d).Field282_1 > 16 {
		return 0
	}
	for i := 0; i < int(asMonsterUpdate(d).Field282_1); i++ {
		if !reading && memmap.Uint32(0x5D4594, 2487688) == 0 {
			*memmap.PtrUint32(0x5D4594, 2487688) = uint32(GetServer().S().Types.IndByID("NewPlayer"))
		}
		reference(1132+4*i, false)
	}
	reference(1196, false)
	timer(1204)
	field(2096, 4)
	field(2100, 4)
	field(2104, 1)
	field(2105, 1)
	portrait := ud.DialogPortraitBuf[:]
	size := byte(alloc.StrLenS(portrait))
	g349RW(unsafe.Pointer(&size), 1)
	if int(size) >= len(portrait) {
		return 0
	}
	field(2106, uintptr(size))
	asMonsterUpdate(d).DialogPortraitBuf[size] = 0
	if ver < 4 {
		return 1
	}
	field(4, 4)
	field(288, 4)
	field(292, 4)
	reference(392, true)
	field(492, 4)
	for _, off := range []int{508, 512, 516, 520, 528, 532} {
		timer(off)
	}
	field(524, 4)
	timer(548)
	field(1128, 1)
	reference(1200, true)
	timer(1208)
	timer(1212)
	reference(1216, false)
	field(2172, 1)
	if asMonsterUpdate(d).Field543_0 > 8 {
		return 0
	}
	for i := 0; i < int(asMonsterUpdate(d).Field543_0); i++ {
		reference(2140+4*i, true)
	}
	return 1
}
