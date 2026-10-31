package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions of the choices of the spells the monsters cast: of the offensive ones, the buffs of
// themselves, the ones of the escapes, and the summons, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

// monsterCastReady is whether the monster a1 (of its data ud) may cast now: of the flag 0x1000000
// at 16, the flag of the casts of its data, the time of its next cast at off of its data not past
// the frame (of an unsigned compare), and of no cast in progress (of the actions 18 to 20).
func monsterCastReady(a1 C.int, ud unsafe.Pointer, off int) bool {
	p := intPtr(a1)
	return ldU32(p, 16)&0x1000000 != 0 && nox_xxx_monsterCanCast_534300((*nox_object_t)(p)) != 0 &&
		gameFrame() >= ldU32(ud, off) && sub_5408A0(a1) == 0
}

// monsterCastSpells stores into spells the spells 1 to 136 (in order) of the bit at 1492 of the
// data ud (of the words of the spells) and of the flag 16, and returns their count.
func monsterCastSpells(ud unsafe.Pointer, bit uint32, spells *[136]C.int) int {
	n := 0
	for i := 1; i < 137; i++ {
		if ldU32(ud, 1492+4*(i-1))&bit != 0 && nox_xxx_spellHasFlags_424A50(i, 16) {
			spells[n] = C.int(i)
			n++
		}
	}
	return n
}

// monsterCastDelay sets the time of the next cast at off of the data ud: the frame and a random
// delay of the bounds (of 16 bits) at off-4 and off-2.
func monsterCastDelay(ud unsafe.Pointer, off int) {
	stU32(ud, off, gameFrame()+uint32(nox_common_randomInt_415FA0(int(ldU16(ud, off-4)), int(ldU16(ud, off-2)))))
}

//export nox_xxx_monsterCastOffensive_540F20
func nox_xxx_monsterCastOffensive_540F20(a1, a2 C.int) C.int {
	// Casts one of the offensive spells (of the bit 0x20000000, at random) of the monster a1 on
	// a2, of its time at 1468.
	ud := ldPtr(intPtr(a1), 748)
	if !monsterCastReady(a1, ud, 1468) {
		return 0
	}
	var spells [136]C.int
	n := monsterCastSpells(ud, 0x20000000, &spells)
	if n == 0 {
		return 0
	}
	sp := spells[nox_common_randomInt_415FA0(0, n-1)]
	nox_xxx_monsterCast_540A30((*nox_object_t)(intPtr(a1)), sp, (*nox_object_t)(intPtr(a2)))
	monsterCastDelay(ud, 1468)
	return 1
}

// monsterCastOnSelf casts one of the spells of the bit (at random) of the monster a1 on itself,
// of its time at off, unless one of them is of a buff of it already.
func monsterCastOnSelf(a1 C.int, off int, bit uint32) C.int {
	ud := ldPtr(intPtr(a1), 748)
	if !monsterCastReady(a1, ud, off) {
		return 0
	}
	var spells [136]C.int
	n := monsterCastSpells(ud, bit, &spells)
	if n == 0 {
		return 0
	}
	for _, sp := range spells[:n] {
		if sub_540CE0(a1, sp) != 0 {
			return 0
		}
	}
	sp := spells[nox_common_randomInt_415FA0(0, n-1)]
	u := (*nox_object_t)(intPtr(a1))
	nox_xxx_monsterCast_540A30(u, sp, u)
	monsterCastDelay(ud, off)
	return 1
}

//export nox_xxx_monsterBuffSelf_540B90
func nox_xxx_monsterBuffSelf_540B90(a1 C.int) C.int {
	// Casts one of the buffs (of the bit 0x10000000) of the monster a1 on itself, of its time at
	// 1460.
	return monsterCastOnSelf(a1, 1460, 0x10000000)
}

//export nox_xxx_mobCastRelated_541050
func nox_xxx_mobCastRelated_541050(a1 C.int) C.int {
	// Casts one of the spells of the escapes (of the bit 0x80000000) of the monster a1 on itself,
	// of its time at 1484.
	return monsterCastOnSelf(a1, 1484, 0x80000000)
}

//export nox_xxx_mobCastRelated2_540D90
func nox_xxx_mobCastRelated2_540D90(a1, a2 C.int) C.int {
	// Casts one of the spells of the bit 0x40000000 (at random) of the monster a1 on a2, of its
	// time at 1476: of the summons (75 to 114), of none in progress and of the limits of the
	// summons, else another spell at random, or none if all are summons.
	ud := ldPtr(intPtr(a1), 748)
	if !monsterCastReady(a1, ud, 1476) {
		return 0
	}
	var spells [136]C.int
	n := 0
	all := true
	for i := 1; i < 137; i++ {
		if ldU32(ud, 1492+4*(i-1))&0x40000000 != 0 && nox_xxx_spellHasFlags_424A50(i, 16) {
			spells[n] = C.int(i)
			n++
			if sub_540D20(C.int(i)) == 0 {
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
		nox_xxx_monsterCast_540A30((*nox_object_t)(intPtr(a1)), sp, (*nox_object_t)(intPtr(a2)))
		monsterCastDelay(ud, 1476)
		return 1
	}
}
