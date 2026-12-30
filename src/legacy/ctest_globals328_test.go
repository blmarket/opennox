package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

func g328SpellBlink1(a1 *server.DurSpell) int32 {
	return int32(nox_xxx_spellBlink1_530380(a1))
}

func g328TeleportCreateWake(a1 *nox_object_t, a2 *float2, a3 *float2) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_spellTeleportCreateWake_530560(a1, a2, a3))
}

func g328Sub5305D0(a1 *server.DurSpell) int32 {
	return int32(sub_5305D0(a1))
}

func g328Sub530650(a1 *server.DurSpell) int32 {
	return int32(sub_530650(a1))
}

func g328CastTele(a1 *server.DurSpell) int32 {
	return int32(nox_xxx_castTele_530820(a1))
}

func g328Sub530880(a1 *server.DurSpell) int32 {
	return int32(sub_530880(a1))
}

func g328CastTTT(a1 *server.DurSpell) int32 {
	return int32(nox_xxx_castTTT_530B70(a1))
}

func g328Sub530CA0(a1 *server.DurSpell) int32 {
	return int32(sub_530CA0(a1))
}

func g328Sub530D30(a1 *server.DurSpell) int32 {
	return int32(sub_530D30(a1))
}
