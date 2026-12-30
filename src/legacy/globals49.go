package legacy

import "github.com/opennox/opennox/v1/common/memmap"

// Functions that get values of the server and of the game (names, rules, settings, and lists of
// users), ported to Go. They keep their C names and signatures, for the C code that calls them.

func nox_server_currentMapGetFilename_409B30() *int8 {
	return (*int8)(memmap.PtrOff(0x5D4594, 2598188))
}

func nox_xxx_mapGetMapName_409B40() *int8 {
	return (*int8)(memmap.PtrOff(0x85B3FC, 36))
}

func sub_409B80() *int8 {
	return (*int8)(memmap.PtrOff(0x5D4594, 3452))
}

func nox_xxx_servGetPlrLimit_409FA0() int32 {
	return int32(memmap.Uint32(0x5D4594, 3464))
}

func nox_xxx_servGamedataGet_40A020(a1 int16) int16 {
	return int16(memmap.Uint16(0x5D4594, uintptr(3488+2*sub_409A70(a1))))
}

func sub_40A180(a1 int16) uint8 {
	return uint8(memmap.Uint8(0x5D4594, uintptr(3500+sub_409A70(a1))))
}

func sub_40A220() int32 {
	return int32(memmap.Uint32(0x587000, 4660))
}

func nox_xxx_set3512_40A340(a1 int32) {
	*memmap.PtrUint32(0x5D4594, 3512) = uint32(a1)
}

func nox_xxx_get3512_40A350() int32 {
	return int32(memmap.Uint32(0x5D4594, 3512))
}

func nox_xxx_serverOptionsGetServername_40A4C0() *int8 {
	return (*int8)(memmap.PtrOff(0x5D4594, 1324))
}

func nox_server_doPlayersAutoRespawn_40A5F0() int32 {
	if nox_common_gameFlags_check_40A5C0(4096) {
		return 0
	}
	return int32(memmap.Uint32(0x5D4594, 3584))
}

func nox_xxx_sysopSetPass_40A610(a1 *uint16) *uint16 {
	return nox_wcscpy(nox_xxx_sysopGetPass_40A630(), a1)
}

func nox_xxx_sysopGetPass_40A630() *uint16 {
	return (*uint16)(memmap.PtrOff(0x5D4594, 3540))
}

func sub_40A6B0() int32 {
	return int32(memmap.Uint32(0x5D4594, 3588))
}

func sub_40AA00() int32 {
	// Whether 20 seconds passed since the frame at 3520.
	return bool2Cint(20*gameFPS() < gameFrame()-memmap.Uint32(0x5D4594, 3520))
}

func sub_40AA20() int32 {
	return int32(memmap.Uint32(0x5D4594, 3536))
}

func sub_40AA40() int32 {
	return int32(memmap.Uint32(0x5D4594, 3476))
}

func nox_xxx_checkGameFlagPause_413A50() int32 {
	return bool2Cint(nox_common_gameFlags_check_40A5C0(0x40000))
}

func sub_416580() int32 {
	return int32(memmap.Uint32(0x5D4594, 371688))
}

func nox_xxx_cliGamedataGet_416590(a1 int32) *int8 {
	// The settings (of 58 bytes, at 371380) a1.
	return (*int8)(memmap.PtrOff(0x5D4594, uintptr(371380+58*a1)))
}

func sub_4165B0() *int8 {
	return nox_xxx_cliGamedataGet_416590(sub_416580())
}

func sub_4165D0(a1 int32) *int8 {
	*memmap.PtrUint32(0x5D4594, 371688) = uint32(a1)
	return nox_xxx_cliGamedataGet_416590(a1)
}

func sub_416630() *int8 {
	return (*int8)(memmap.PtrOff(0x5D4594, 371516+100))
}

func sub_416650() int32 {
	return int32(memmap.Uint32(0x5D4594, 371700))
}

func sub_4169C0() int32 {
	return int32(memmap.Uint32(0x5D4594, 371704))
}

func sub_4168E0() *nox_allowed_user_t {
	// The first of the allowed users (of the list at 371364).
	return (*nox_allowed_user_t)(listNext((*nox_list_item_t)(memmap.PtrOff(0x5D4594, 371364))))
}

func sub_416900() *nox_banned_user_t {
	// The first of the banned users (of the list at 371500).
	return (*nox_banned_user_t)(listNext((*nox_list_item_t)(memmap.PtrOff(0x5D4594, 371500))))
}
