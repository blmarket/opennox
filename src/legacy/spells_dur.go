package legacy

import (
	"unsafe"

	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/server"
)

var (
	Nox_xxx_spellCastByPlayer_4FEEF0 func()
)

func nox_xxx_spellCastedFirst_4FE930() unsafe.Pointer { return GetServer().S().Spells.Dur.List.C() }

func nox_xxx_spellCastedNext_4FE940(a1 *server.DurSpell) unsafe.Pointer {
	return (a1).Next.C()
}

func sub_4FE8A0(a1 int) { GetServer().S().Spells.Dur.Sub4FE8A0(a1) }

func nox_xxx_spellCastByPlayer_4FEEF0() { Nox_xxx_spellCastByPlayer_4FEEF0() }

func nox_xxx_spellCancelDurSpell_4FEB10(a1 int, a2 *nox_object_t) {
	GetServer().S().Spells.Dur.CancelFor(spell.ID(a1), asObjectS(a2))
}

func sub_4FE980(a1 *server.DurSpell) { GetServer().S().Spells.Dur.FreeRecursive(a1) }

func sub_4FF310(a1 *nox_object_t) {
	GetServer().S().Spells.Dur.CancelOffensiveFor(asObjectS(a1))
}
