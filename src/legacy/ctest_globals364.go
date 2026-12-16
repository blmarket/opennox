package legacy

/*
#include "GAME4_2.h"
*/
import "C"
import "unsafe"

func g364Update(p unsafe.Pointer)     { C.nox_xxx_unitUpdateSightMB_5281F0((*C.nox_object_t)(p)) }
func g364Forget(p unsafe.Pointer) int { return int(C.sub_528990((*C.nox_object_t)(p))) }
func g364See(a, b int32)              { C.nox_xxx_monsterVisionSeeEnemy_5287B0(C.int(a), C.int(b)) }
func g364Scan(a, b int32)             { C.nox_xxx_monsterUpdateSeenEnemies_5286D0(C.int(b), C.int(a)) }
func g364Select(a int32)              { C.sub_528610(C.int(a)) }
func g364Remove(a, b int32) uint32    { return uint32(C.sub_528910(C.int(a), C.int(b))) }

func g364Command(unit, source int32, text string) int32 {
	return int32(C.nox_xxx_monsterCmdSend_528BD0(C.int(unit), C.int(source), internCStr(text), -2))
}
