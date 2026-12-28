package legacy

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

var (
	Nox_xxx_moveUpdateSpecial_517970 func(obj *server.Object)
)

func nox_xxx_setGameFlags_40A4D0(f uint32) {
	noxflags.SetGame(noxflags.GameFlag(f))
}

func nox_common_gameFlags_unset_40A540(f uint32) {
	noxflags.UnsetGame(noxflags.GameFlag(f))
}

func nox_common_gameFlags_getVal_40A5B0() uint32 {
	return uint32(noxflags.GetGame())
}

func nox_common_gameFlags_check_40A5C0(f uint32) bool {
	return noxflags.HasGame(noxflags.GameFlag(f))
}

func nox_xxx_GetGameplayFlags_417D90() int {
	return int(noxflags.GetGamePlay())
}

func nox_xxx_CheckGameplayFlags_417DA0(v int) bool {
	return noxflags.HasGamePlay(noxflags.GameplayFlag(v))
}

func nox_xxx_SetGameplayFlag_417D50(v int) {
	noxflags.SetGamePlay(noxflags.GameplayFlag(v))
}

func nox_xxx_UnsetGameplayFlags_417D70(v int) {
	noxflags.UnsetGamePlay(noxflags.GameplayFlag(v))
}

func nox_xxx_moveUpdateSpecial_517970(cunit *nox_object_t) {
	Nox_xxx_moveUpdateSpecial_517970(asObjectS(cunit))
}
