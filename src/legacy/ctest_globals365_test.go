package legacy

import "github.com/opennox/opennox/v1/server"

func g365Actions(a int32) int {
	return int(nox_xxx_XFer_ActionData_529CE0((*server.Object)(intPtr(int32(a)))))
}
func g365Buffs(a int32) int {
	return int(nox_xxx_XFer_ReadMonsterBuffs_52AAB0((*server.Object)(intPtr(int32(a)))))
}
func g365Spawn(a int32) { nox_xxx_monsterOnSpawnSpellcaster_529BC0(int32(a)) }
