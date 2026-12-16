package legacy

/*
#include "GAME4_2.h"
*/
import "C"

func g366Monster(a int32) int {
	return int(C.nox_xxx_XFerMonster_528DB0((*C.nox_object_t)(intPtr(C.int(a)))))
}
func g366NPC(a int32) int { return int(C.nox_xxx_XFerNPC_52ADE0((*C.nox_object_t)(intPtr(C.int(a))))) }
