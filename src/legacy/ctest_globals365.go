package legacy

/*
#include "GAME4_2.h"
*/
import "C"

func g365Actions(a int32) int { return int(C.nox_xxx_XFer_ActionData_529CE0(C.int(a))) }
func g365Buffs(a int32) int {
	return int(C.nox_xxx_XFer_ReadMonsterBuffs_52AAB0((*C.uint32_t)(intPtr(C.int(a)))))
}
func g365Spawn(a int32) { C.nox_xxx_monsterOnSpawnSpellcaster_529BC0(C.int(a)) }
