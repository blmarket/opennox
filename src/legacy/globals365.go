package legacy

/*
#include <stdint.h>
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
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
