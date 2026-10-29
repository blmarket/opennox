package legacy

/*
#include "defs.h"
*/
import "C"
import "github.com/opennox/opennox/v1/common/memmap"

// Functions that get values of the server and of the game (names, rules, settings, and lists of
// users), ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_server_currentMapGetFilename_409B30
func nox_server_currentMapGetFilename_409B30() *C.char {
	return (*C.char)(memmap.PtrOff(0x5D4594, 2598188))
}

//export nox_xxx_mapGetMapName_409B40
func nox_xxx_mapGetMapName_409B40() *C.char {
	return (*C.char)(memmap.PtrOff(0x85B3FC, 36))
}

//export sub_409B80
func sub_409B80() *C.char {
	return (*C.char)(memmap.PtrOff(0x5D4594, 3452))
}

//export nox_xxx_servGetPlrLimit_409FA0
func nox_xxx_servGetPlrLimit_409FA0() C.int {
	return C.int(memmap.Uint32(0x5D4594, 3464))
}

//export nox_xxx_servGamedataGet_40A020
func nox_xxx_servGamedataGet_40A020(a1 C.short) C.short {
	return C.short(memmap.Uint16(0x5D4594, uintptr(3488+2*sub_409A70(a1))))
}

//export sub_40A180
func sub_40A180(a1 C.short) C.uchar {
	return C.uchar(memmap.Uint8(0x5D4594, uintptr(3500+sub_409A70(a1))))
}

//export sub_40A220
func sub_40A220() C.int {
	return C.int(memmap.Uint32(0x587000, 4660))
}

//export nox_xxx_set3512_40A340
func nox_xxx_set3512_40A340(a1 C.int) {
	*memmap.PtrUint32(0x5D4594, 3512) = uint32(a1)
}

//export nox_xxx_get3512_40A350
func nox_xxx_get3512_40A350() C.int {
	return C.int(memmap.Uint32(0x5D4594, 3512))
}

//export nox_xxx_serverOptionsGetServername_40A4C0
func nox_xxx_serverOptionsGetServername_40A4C0() *C.char {
	return (*C.char)(memmap.PtrOff(0x5D4594, 1324))
}

//export nox_server_doPlayersAutoRespawn_40A5F0
func nox_server_doPlayersAutoRespawn_40A5F0() C.int {
	if nox_common_gameFlags_check_40A5C0(4096) {
		return 0
	}
	return C.int(memmap.Uint32(0x5D4594, 3584))
}

//export nox_xxx_sysopSetPass_40A610
func nox_xxx_sysopSetPass_40A610(a1 *C.wchar2_t) *C.wchar2_t {
	return C.nox_wcscpy(nox_xxx_sysopGetPass_40A630(), a1)
}

//export nox_xxx_sysopGetPass_40A630
func nox_xxx_sysopGetPass_40A630() *C.wchar2_t {
	return (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 3540))
}

//export sub_40A6B0
func sub_40A6B0() C.int {
	return C.int(memmap.Uint32(0x5D4594, 3588))
}

//export sub_40AA00
func sub_40AA00() C.int {
	// Whether 20 seconds passed since the frame at 3520.
	return C.int(bool2int(20*gameFPS() < gameFrame()-memmap.Uint32(0x5D4594, 3520)))
}

//export sub_40AA20
func sub_40AA20() C.int {
	return C.int(memmap.Uint32(0x5D4594, 3536))
}

//export sub_40AA40
func sub_40AA40() C.int {
	return C.int(memmap.Uint32(0x5D4594, 3476))
}

//export nox_xxx_checkGameFlagPause_413A50
func nox_xxx_checkGameFlagPause_413A50() C.int {
	return C.int(bool2int(bool(nox_common_gameFlags_check_40A5C0(0x40000))))
}

//export sub_416580
func sub_416580() C.int {
	return C.int(memmap.Uint32(0x5D4594, 371688))
}

//export nox_xxx_cliGamedataGet_416590
func nox_xxx_cliGamedataGet_416590(a1 C.int) *C.char {
	// The settings (of 58 bytes, at 371380) a1.
	return (*C.char)(memmap.PtrOff(0x5D4594, uintptr(371380+58*a1)))
}

//export sub_4165B0
func sub_4165B0() *C.char {
	return nox_xxx_cliGamedataGet_416590(sub_416580())
}

//export sub_4165D0
func sub_4165D0(a1 C.int) *C.char {
	*memmap.PtrUint32(0x5D4594, 371688) = uint32(a1)
	return nox_xxx_cliGamedataGet_416590(a1)
}

//export sub_416630
func sub_416630() *C.char {
	return (*C.char)(memmap.PtrOff(0x5D4594, 371516+100))
}

//export sub_416650
func sub_416650() C.int {
	return C.int(memmap.Uint32(0x5D4594, 371700))
}

//export sub_4169C0
func sub_4169C0() C.int {
	return C.int(memmap.Uint32(0x5D4594, 371704))
}

//export sub_4168E0
func sub_4168E0() *C.nox_allowed_user_t {
	// The first of the allowed users (of the list at 371364).
	return (*C.nox_allowed_user_t)(listNext(memmap.PtrOff(0x5D4594, 371364)))
}

//export sub_416900
func sub_416900() *C.nox_banned_user_t {
	// The first of the banned users (of the list at 371500).
	return (*C.nox_banned_user_t)(listNext(memmap.PtrOff(0x5D4594, 371500)))
}
