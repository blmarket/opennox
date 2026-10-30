package legacy

/*
#include "defs.h"
*/
import "C"

// Functions of the collides of mimics (of the actions of their attacks of enemies, and their script
// callbacks), ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_collideMimic_4E83D0
func nox_xxx_collideMimic_4E83D0(a1, a2 C.int) *C.uchar {
	// Pushes the attack (43, of the frame) and the chase (15, of the position and the frame) of the
	// enemy a2 (of the classes 6, but of the flag 0x8000 at 16) by the mimic a1, unless of its
	// chase scheduled, and calls its script callback of the collides.
	if a2 != 0 {
		p, q := intPtr(a1), intPtr(a2)
		const from = "nox_xxx_collideMimic_4E83D0"
		if ldU32(q, 16)&0x8000 == 0 && ldU8(q, 8)&6 != 0 && nox_xxx_unitIsEnemyTo_5330C0((*nox_object_t)(p), (*nox_object_t)(q)) != 0 &&
			nox_xxx_monsterIsActionScheduled_50A090(a1, 15) == 0 {
			if v := pushAction(p, 43, from); v != nil {
				stU32(v, 4, gameFrame())
			}
			if v := pushAction(p, 15, from); v != nil {
				stU32(v, 4, ldU32(q, 56))
				stU32(v, 8, ldU32(q, 60))
				stU32(v, 12, gameFrame())
			}
		}
	}
	return nox_xxx_collideMonsterEventProc_4E83B0(a1, a2)
}
