package legacy

import (
	"github.com/opennox/opennox/v1/server"
)

func monsterObjI32(obj *server.Object) int32 {
	return int32(uintptr(obj.CObj()))
}

// Canonical permanent descriptors for server.MonsterDef MeleeStrike/Dead/Die callbacks.
var (
	monsterStrikeFuncOgre = server.NewMonsterDefFunc("nox_xxx_strikeOgre_549220", func(obj *server.Object) int {
		return int(nox_xxx_strikeOgre_549220(obj.CObj()))
	})
	monsterStrikeFuncScorpion = server.NewMonsterDefFunc("nox_xxx_strikeScorpion_5495B0", func(obj *server.Object) int {
		return int(nox_xxx_strikeScorpion_5495B0(obj.CObj()))
	})
	monsterStrikeFuncVileZombie = server.NewMonsterDefFunc("nox_xxx_strikeVileZombie_549700", func(obj *server.Object) int {
		return int(nox_xxx_strikeVileZombie_549700(obj.CObj()))
	})
	monsterStrikeFuncStoneGolem = server.NewMonsterDefFunc("nox_xxx_strikeStoneGolem_5497E0", func(obj *server.Object) int {
		return int(nox_xxx_strikeStoneGolem_5497E0(obj.CObj()))
	})
	monsterStrikeFuncMechGolem = server.NewMonsterDefFunc("nox_xxx_strikeMechGolem_549960", func(obj *server.Object) int {
		return int(nox_xxx_strikeMechGolem_549960(obj.CObj()))
	})
	monsterStrikeFuncWasp = server.NewMonsterDefFunc("nox_xxx_strikeWasp_549980", func(obj *server.Object) int {
		return int(nox_xxx_strikeWasp_549980(obj.CObj()))
	})
	monsterStrikeFuncSpider = server.NewMonsterDefFunc("nox_xxx_strikeSpider_549BC0", func(obj *server.Object) int {
		return int(nox_xxx_strikeSpider_549BC0(obj.CObj()))
	})
	monsterStrikeFuncSpittingSpider = server.NewMonsterDefFunc("nox_xxx_strikeSpittingSpider_549CA0", func(obj *server.Object) int {
		return int(nox_xxx_strikeSpittingSpider_549CA0(obj.CObj()))
	})
	monsterStrikeFuncGhost = server.NewMonsterDefFunc("nox_xxx_strikeGhost_549A60", func(obj *server.Object) int {
		return int(nox_xxx_strikeGhost_549A60(obj.CObj()))
	})
	monsterStrikeFuncBomber = server.NewMonsterDefFunc("nox_xxx_strikeBomber_549BB0", func(_ *server.Object) int {
		return int(nox_xxx_strikeBomber_549BB0())
	})
	monsterStrikeFuncDefault = server.NewMonsterDefFunc("nox_xxx_strikeMonsterDefault_549380", func(obj *server.Object) int {
		return int(nox_xxx_strikeMonsterDefault_549380(obj.CObj()))
	})

	monsterDeadFuncSub549D80 = server.NewMonsterDefFunc("sub_549D80", func(obj *server.Object) int {
		return int(sub_549D80(monsterObjI32(obj)))
	})
	monsterDeadFuncSub549E00 = server.NewMonsterDefFunc("sub_549E00", func(obj *server.Object) int {
		return int(sub_549E00(monsterObjI32(obj)))
	})
	monsterDeadFuncSub549E70 = server.NewMonsterDefFunc("sub_549E70", func(obj *server.Object) int {
		return int(sub_549E70(obj))
	})
	monsterDeadFuncSub549E90 = server.NewMonsterDefFunc("sub_549E90", func(obj *server.Object) int {
		return int(sub_549E90(monsterObjI32(obj)))
	})
	monsterDeadFuncSub549FA0 = server.NewMonsterDefFunc("sub_549FA0", func(obj *server.Object) int {
		return int(sub_549FA0(monsterObjI32(obj)))
	})
	monsterDeadFuncBomber = server.NewMonsterDefFunc("nox_bomberDead_54A150", func(obj *server.Object) int {
		return nox_bomberDead_54A150(asObjectC(obj))
	})
	monsterDeadFuncSub54A250 = server.NewMonsterDefFunc("sub_54A250", func(obj *server.Object) int {
		return int(sub_54A250(obj))
	})
	monsterDeadFuncSub54A310 = server.NewMonsterDefFunc("sub_54A310", func(obj *server.Object) int {
		return int(sub_54A310(monsterObjI32(obj)))
	})
	monsterDeadFuncSub54A750 = server.NewMonsterDefFunc("sub_54A750", func(obj *server.Object) int {
		return int(sub_54A750(monsterObjI32(obj)))
	})
	monsterDeadFuncTroll = server.NewMonsterDefFunc("nox_xxx_monsterDeadTroll_54A270", func(obj *server.Object) int {
		return int(nox_xxx_monsterDeadTroll_54A270(monsterObjI32(obj)))
	})

	monsterDieFuncSub54A890 = server.NewMonsterDefFunc("sub_54A890", func(obj *server.Object) int {
		return int(sub_54A890(obj))
	})
	monsterDieFuncSub54A900 = server.NewMonsterDefFunc("sub_54A900", func(obj *server.Object) int {
		return int(sub_54A900(obj))
	})
	monsterDieFuncSub54A7D0 = server.NewMonsterDefFunc("sub_54A7D0", func(obj *server.Object) int {
		return int(sub_54A7D0(obj))
	})
	monsterDieFuncSub54A850 = server.NewMonsterDefFunc("sub_54A850", func(obj *server.Object) int {
		return int(sub_54A850(obj))
	})
	monsterDieFuncSub54A950 = server.NewMonsterDefFunc("sub_54A950", func(obj *server.Object) int {
		return int(sub_54A950(obj))
	})
)
