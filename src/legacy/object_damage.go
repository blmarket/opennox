package legacy

import "github.com/opennox/opennox/v1/server"

func init() {
	server.RegisterObjectDamage("DefaultDamage", cptr_nox_xxx_damageDefaultProc_4E0B30)
	server.RegisterObjectDamage("SkeletonDamage", cptr_sub_4E23C0)
	server.RegisterObjectDamage("PlayerDamage", cptr_nox_server_handler_PlayerDamage_4E17B0)
	server.RegisterObjectDamage("StoneDamage", cptr_sub_4E24B0)
	server.RegisterObjectDamage("MechGolemDamage", cptr_sub_4E24E0)
	server.RegisterObjectDamage("FlammableDamage", cptr_nox_xxx_damageFlammable_4E2520)
	server.RegisterObjectDamage("BlackPowderDamage", cptr_nox_xxx_damageBlackPowder_4E2560)
	server.RegisterObjectDamage("ArmorDamage", cptr_nox_xxx_damageArmor_4E1500)
	server.RegisterObjectDamage("WeaponDamage", cptr_sub_4E14B0)
	server.RegisterObjectDamage("BallDamage", cptr_sub_4E14A0)
	server.RegisterObjectDamage("MonsterGeneratorDamage", cptr_nox_xxx_damageMonsterGen_4E27D0)

	server.RegisterObjectDamageSound("DefaultDamageSound", cptr_nox_xxx_soundDefaultDamageSound_532E20)
	server.RegisterObjectDamageSound("PlayerDamageSound", cptr_nox_xxx_soundPlayerDamageSound_5328B0)
}
