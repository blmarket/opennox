package legacy

import (
	"math"

	"github.com/opennox/opennox/v1/server"
)

// Functions of the collides of mimics (of the actions of their attacks of enemies, and their script
// callbacks), ported to Go. They keep their C names and signatures, for the C code that calls them.

func nox_xxx_collideMimic_4E83D0(a1, a2 int32) *uint8 {
	// Pushes the attack (43, of the frame) and the chase (15, of the position and the frame) of the
	// enemy a2 (of the classes 6, but of the flag 0x8000 at 16) by the mimic a1, unless of its
	// chase scheduled, and calls its script callback of the collides.
	if a2 != 0 {
		p, q := intPtr(a1), intPtr(a2)
		const from = "nox_xxx_collideMimic_4E83D0"
		if uint32(AsObjectP(q).ObjFlags)&0x8000 == 0 && uint8(AsObjectP(q).ObjClass)&6 != 0 && nox_xxx_unitIsEnemyTo_5330C0((*nox_object_t)(p), (*nox_object_t)(q)) != 0 &&
			nox_xxx_monsterIsActionScheduled_50A090((*server.Object)(intPtr(a1)), 15) == 0 {
			if v := pushAction((*nox_object_t)(p), 43, from); v != nil {
				(*server.AIStackItem)(v).Args[0] = uintptr(gameFrame())
			}
			if v := pushAction((*nox_object_t)(p), 15, from); v != nil {
				(*server.AIStackItem)(v).Args[0] = uintptr(math.Float32bits(AsObjectP(q).PosVec.X))
				(*server.AIStackItem)(v).Args[1] = uintptr(math.Float32bits(AsObjectP(q).PosVec.Y))
				(*server.AIStackItem)(v).Args[2] = uintptr(gameFrame())
			}
		}
	}
	return nox_xxx_collideMonsterEventProc_4E83B0(a1, (*server.Object)(intPtr(a2)))
}
