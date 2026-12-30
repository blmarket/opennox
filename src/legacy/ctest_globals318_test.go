package legacy

import (
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func ctest_4F9AB0(a1 *nox_object_t) int32 {
	return int32(sub_4F9AB0(a1))
}

func ctest_4F9C70(a1 *nox_object_t) {
	nox_xxx_playerInputAttack_4F9C70(a1)
}

func ctest_4FA620(a1 *nox_object_t, a2 int32) {
	nox_object_setGold_4FA620(a1, int32(a2))
}

func ctest_4FB0E0(a1, a2 *nox_object_t) int32 {
	return int32(nox_xxx_playerDoSchedSpell_4FB0E0(a1, a2))
}

func ctest_4FB1D0(a1, a2 *nox_object_t) int32 {
	return int32(nox_xxx_playerDoSchedSpellQueue_4FB1D0(a1, a2))
}

func ctest_4FCB80() {
	nox_xxx_spellCastByBook_4FCB80()
}

func ctest_4FCF90(a1 *nox_object_t, a2, a3 int32) int32 {
	return int32(sub_4FCF90(a1, int32(a2), int32(a3)))
}

func ctest_4FD030(a1 int32, a2 int16) uint16 {
	return uint16(sub_4FD030(int32(a1), int16(a2)))
}

func ctest_4FE340(a1 int32, a2 *int32, a3, a4, a5 int32) int32 {
	return int32(nox_xxx_spellByBookInsert_4FE340(int32(a1), a2, int32(a3), int32(a4), int32(a5)))
}

func ctest_4FF380(unit *nox_object_t, buff int32, dur int16, power int8) {
	nox_xxx_buffApplyTo_4FF380(unit, int32(buff), int16(dur), int8(power))
}

func ctest_4FF580(unit *nox_object_t) {
	nox_xxx_unitClearBuffs_4FF580(unit)
}

func ctest_500DA0(a1 int32) int32 {
	return int32(nox_xxx_summonStart_500DA0(int32(a1)))
}

func ctest_500F40(a1 *server.DurSpell, a2 *types.Pointf) int32 {
	return int32(sub_500F40(a1, a2))
}

func ctest_501690(a1 *server.DurSpell) int32 {
	return int32(nox_xxx_charmCreature2_501690(a1))
}

func ctest_5017F0(unit *server.Object) {
	nox_xxx_banishUnit_5017F0(unit)
}

func ctest_501C00(a1 *float32, a2 *nox_object_t) int8 {
	return int8(sub_501C00(a1, a2))
}

func ctest318_getMagicHead() uint32 {
	return uint32(dword_5d4594_1569672)
}

func ctest318_setMagicHead(v uint32) {
	dword_5d4594_1569672 = uint32(v)
}
