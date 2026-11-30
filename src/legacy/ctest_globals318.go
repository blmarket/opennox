package legacy

/*
#include "GAME4.h"
#include "GAME1.h"
#include "GAME2.h"
#include "GAME3.h"

extern uint32_t dword_5d4594_1569672;
*/
import "C"

func ctest_4F9AB0(a1 *C.nox_object_t) int32 {
	return int32(C.sub_4F9AB0(a1))
}

func ctest_4F9C70(a1 *C.nox_object_t) {
	C.nox_xxx_playerInputAttack_4F9C70(a1)
}

func ctest_4FA620(a1 *C.nox_object_t, a2 int32) {
	C.nox_object_setGold_4FA620(a1, C.int(a2))
}

func ctest_4FB0E0(a1, a2 *C.nox_object_t) int32 {
	return int32(C.nox_xxx_playerDoSchedSpell_4FB0E0(a1, a2))
}

func ctest_4FB1D0(a1, a2 *C.nox_object_t) int32 {
	return int32(C.nox_xxx_playerDoSchedSpellQueue_4FB1D0(a1, a2))
}

func ctest_4FCB80() {
	C.nox_xxx_spellCastByBook_4FCB80()
}

func ctest_4FCF90(a1 *C.nox_object_t, a2, a3 int32) int32 {
	return int32(C.sub_4FCF90(a1, C.int(a2), C.int(a3)))
}

func ctest_4FD030(a1 int32, a2 int16) uint16 {
	return uint16(C.sub_4FD030(C.int(a1), C.short(a2)))
}

func ctest_4FE340(a1 int32, a2 *C.int, a3, a4, a5 int32) int32 {
	return int32(C.nox_xxx_spellByBookInsert_4FE340(C.int(a1), a2, C.int(a3), C.int(a4), C.int(a5)))
}

func ctest_4FF380(unit *C.nox_object_t, buff int32, dur int16, power int8) {
	C.nox_xxx_buffApplyTo_4FF380(unit, C.int(buff), C.short(dur), C.char(power))
}

func ctest_4FF580(unit *C.nox_object_t) {
	C.nox_xxx_unitClearBuffs_4FF580(unit)
}

func ctest_500DA0(a1 int32) int32 {
	return int32(C.nox_xxx_summonStart_500DA0(C.int(a1)))
}

func ctest_500F40(a1 int32, a2 float32) int32 {
	return int32(C.sub_500F40(C.int(a1), C.float(a2)))
}

func ctest_501690(a1 int32) int32 {
	return int32(C.nox_xxx_charmCreature2_501690(C.int(a1)))
}

func ctest_5017F0(unit int32) {
	C.nox_xxx_banishUnit_5017F0(C.int(unit))
}

func ctest_501C00(a1 *C.float, a2 *C.nox_object_t) int8 {
	return int8(C.sub_501C00(a1, a2))
}

func ctest318_getMagicHead() uint32 {
	return uint32(C.dword_5d4594_1569672)
}

func ctest318_setMagicHead(v uint32) {
	C.dword_5d4594_1569672 = C.uint32_t(v)
}
