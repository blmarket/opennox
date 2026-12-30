package legacy

import (
	"github.com/opennox/opennox/v1/server"
)

func nox_xxx_lightningSpellDuration_52FFD0(a1 *server.DurSpell, from, to *nox_object_t) {
	GetServer().S().Spells.Dur.NewLightningSub(a1, asObjectS(from), asObjectS(to))
}
