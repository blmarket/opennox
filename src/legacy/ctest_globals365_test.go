package legacy

func g365Actions(a int32) int { return int(nox_xxx_XFer_ActionData_529CE0(int32(a))) }
func g365Buffs(a int32) int {
	return int(nox_xxx_XFer_ReadMonsterBuffs_52AAB0((*uint32)(intPtr(int32(a)))))
}
func g365Spawn(a int32) { nox_xxx_monsterOnSpawnSpellcaster_529BC0(int32(a)) }
