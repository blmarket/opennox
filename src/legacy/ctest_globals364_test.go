package legacy

import "unsafe"

func g364Update(p unsafe.Pointer)     { nox_xxx_unitUpdateSightMB_5281F0((*nox_object_t)(p)) }
func g364Forget(p unsafe.Pointer) int { return int(sub_528990((*nox_object_t)(p))) }
func g364See(a, b int32)              { nox_xxx_monsterVisionSeeEnemy_5287B0(int32(a), int32(b)) }
func g364Scan(a, b int32)             { nox_xxx_monsterUpdateSeenEnemies_5286D0(int32(b), int32(a)) }
func g364Select(a int32)              { sub_528610(int32(a)) }
func g364Remove(a, b int32) uint32    { return uint32(sub_528910(int32(a), int32(b))) }

func g364Command(unit, source int32, text string) int32 {
	return int32(nox_xxx_monsterCmdSend_528BD0(int32(unit), int32(source), internCStr(text), -2))
}
