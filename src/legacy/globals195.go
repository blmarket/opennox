package legacy

import (
	"github.com/opennox/opennox/v1/server"
)

// Functions of the choices of the spells the monsters cast: of the offensive ones, the buffs of
// themselves, the ones of the escapes, and the summons, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

// monsterCastReady is whether the monster a1 (of its data ud) may cast now: of the flag 0x1000000
// at 16, the flag of the casts of its data, the time of its next cast in that slot not past
// the frame (of an unsigned compare), and of no cast in progress (of the actions 18 to 20).
func monsterCastReady(a1 int32, ud *server.MonsterUpdateData, slot int) bool {
	p := intPtr(a1)
	return uint32(AsObjectP(p).ObjFlags)&0x1000000 != 0 && nox_xxx_monsterCanCast_534300((*nox_object_t)(p)) != 0 &&
		gameFrame() >= monsterCastTimers(ud)[slot].Next && sub_5408A0((*server.Object)(intPtr(a1))) == 0
}

// monsterCastSpells stores into spells the spells 1 to 136 (in order) of the bit at 1492 of the
// data ud (of the words of the spells) and of the flag 16, and returns their count.
func monsterCastSpells(ud *server.MonsterUpdateData, bit uint32, spells *[136]int32) int {
	n := 0
	for i := 1; i < 137; i++ {
		if monsterSpellFlags(ud)[i-1]&bit != 0 && nox_xxx_spellHasFlags_424A50(i, 16) {
			spells[n] = int32(i)
			n++
		}
	}
	return n
}

func monsterCastDelay(ud *server.MonsterUpdateData, slot int) {
	timer := &monsterCastTimers(ud)[slot]
	timer.Next = gameFrame() + uint32(nox_common_randomInt_415FA0(int(timer.Min), int(timer.Max)))
}

func nox_xxx_monsterCastOffensive_540F20(a1 int32, a2 *nox_object_t) int32 {
	// Casts one of the offensive spells (of the bit 0x20000000, at random) of the monster a1 on
	// a2, of its time at 1468.
	ud := AsObjectP(intPtr(a1)).UpdateData
	if !monsterCastReady(a1, (*server.MonsterUpdateData)(ud), 1) {
		return 0
	}
	var spells [136]int32
	n := monsterCastSpells((*server.MonsterUpdateData)(ud), 0x20000000, &spells)
	if n == 0 {
		return 0
	}
	sp := spells[nox_common_randomInt_415FA0(0, n-1)]
	nox_xxx_monsterCast_540A30((*nox_object_t)(intPtr(a1)), sp, a2)
	monsterCastDelay((*server.MonsterUpdateData)(ud), 1)
	return 1
}

// monsterCastOnSelf casts one of the spells of the bit (at random) of the monster a1 on itself,
// of its time in that slot, unless one of them is of a buff of it already.
func monsterCastOnSelf(a1 int32, slot int, bit uint32) int32 {
	ud := AsObjectP(intPtr(a1)).UpdateData
	if !monsterCastReady(a1, (*server.MonsterUpdateData)(ud), slot) {
		return 0
	}
	var spells [136]int32
	n := monsterCastSpells((*server.MonsterUpdateData)(ud), bit, &spells)
	if n == 0 {
		return 0
	}
	for _, sp := range spells[:n] {
		if sub_540CE0((*nox_object_t)(intPtr(a1)), sp) != 0 {
			return 0
		}
	}
	sp := spells[nox_common_randomInt_415FA0(0, n-1)]
	u := (*nox_object_t)(intPtr(a1))
	nox_xxx_monsterCast_540A30(u, sp, u)
	monsterCastDelay((*server.MonsterUpdateData)(ud), slot)
	return 1
}

func nox_xxx_monsterBuffSelf_540B90(a1 int32) int32 {
	// Casts one of the buffs (of the bit 0x10000000) of the monster a1 on itself, of its time at
	// 1460.
	return monsterCastOnSelf(a1, 0, 0x10000000)
}

func nox_xxx_mobCastRelated_541050(a1 int32) int32 {
	// Casts one of the spells of the escapes (of the bit 0x80000000) of the monster a1 on itself,
	// of its time at 1484.
	return monsterCastOnSelf(a1, 3, 0x80000000)
}

func nox_xxx_mobCastRelated2_540D90(a1 int32, a2 *nox_object_t) int32 {
	// Casts one of the spells of the bit 0x40000000 (at random) of the monster a1 on a2, of its
	// time at 1476: of the summons (75 to 114), of none in progress and of the limits of the
	// summons, else another spell at random, or none if all are summons.
	ud := AsObjectP(intPtr(a1)).UpdateData
	if !monsterCastReady(a1, (*server.MonsterUpdateData)(ud), 2) {
		return 0
	}
	var spells [136]int32
	n := 0
	all := true
	for i := 1; i < 137; i++ {
		if monsterSpellFlags((*server.MonsterUpdateData)(ud))[i-1]&0x40000000 != 0 && nox_xxx_spellHasFlags_424A50(i, 16) {
			spells[n] = int32(i)
			n++
			if sub_540D20(int32(i)) == 0 {
				all = false
			}
		}
	}
	if n == 0 {
		return 0
	}
	for {
		sp := spells[nox_common_randomInt_415FA0(0, n-1)]
		if sub_540D20(sp) != 0 {
			if sub_540D40(a1) != 0 || !bool(nox_xxx_checkSummonedCreaturesLimit_500D70((*nox_object_t)(intPtr(a1)), int(sp-74))) {
				if all {
					return 0
				}
				continue
			}
		}
		nox_xxx_monsterCast_540A30((*nox_object_t)(intPtr(a1)), sp, a2)
		monsterCastDelay((*server.MonsterUpdateData)(ud), 2)
		return 1
	}
}
