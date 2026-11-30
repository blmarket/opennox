package legacy

/*
#include "defs.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "common__system__team.h"

extern uint32_t dword_5d4594_251744;
extern uint32_t dword_5d4594_371692;
extern uint32_t dword_5d4594_526276;
extern uint32_t dword_5d4594_527656;
extern int nox_server_gameSettingsUpdated;
*/
import "C"
import "unsafe"

func ctest290Sub413920() int           { return int(C.sub_413920()) }
func ctest290GameLoopMemDump()         { C.nox_xxx_gameLoopMemDump_413E30() }
func ctest290ThingReadAudio(mf, buf unsafe.Pointer) int {
	return int(C.nox_thing_read_audio_415660((*C.nox_memfile)(mf), (*C.char)(buf)))
}
func ctest290Sub415960(s *uint16) int  { return int(C.sub_415960((*C.wchar2_t)(unsafe.Pointer(s)))) }
func ctest290Sub415DA0(s *uint16) int  { return int(C.sub_415DA0((*C.wchar2_t)(unsafe.Pointer(s)))) }
func ctest290Sub4161E0() int           { return int(C.sub_4161E0()) }
func ctest290Sub416690()               { C.sub_416690() }
func ctest290Sub416770(a1 int, a2 *uint16, a3 *byte) unsafe.Pointer {
	return unsafe.Pointer(C.sub_416770(C.int(a1), (*C.wchar2_t)(unsafe.Pointer(a2)), (*C.char)(unsafe.Pointer(a3))))
}
func ctest290Sub4168A0(a1 *uint16) unsafe.Pointer {
	return unsafe.Pointer(C.sub_4168A0((*C.wchar2_t)(unsafe.Pointer(a1))))
}
func ctest290Sub416950() unsafe.Pointer { return unsafe.Pointer(C.sub_416950()) }
func ctest290PlayerByName(s *uint16) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_playerByName_4170D0((*C.wchar2_t)(unsafe.Pointer(s))))
}
func ctest290CliPlayerRespawn(a1 int, a2 int8) {
	C.nox_xxx_cliPlayerRespawn_417680(C.int(a1), C.char(a2))
}
func ctest290MapInfoSetCapflag() int    { return int(C.nox_xxx_mapInfoSetCapflag_417EA0()) }
func ctest290Sub417EC0() bool           { return bool(C.sub_417EC0()) }
func ctest290MapInfoSetFlagball() int8  { return int8(C.nox_xxx_mapInfoSetFlagball_417F30()) }
func ctest290Sub417F50(a1 int) int      { return int(C.sub_417F50(C.int(a1))) }
func ctest290Sub4181F0(a1 int)          { C.sub_4181F0(C.int(a1)) }
func ctest290Sub418390() int            { return int(C.sub_418390()) }
func ctest290Sub4183C0() int            { return int(C.sub_4183C0()) }
func ctest290Sub4184D0(p unsafe.Pointer) { C.sub_4184D0((*C.nox_team_t)(p)) }
func ctest290ListClear(p unsafe.Pointer) { C.nox_common_list_clear_425760((*C.nox_list_item_t)(p)) }

func ctest290Set251744(v uint32) { C.dword_5d4594_251744 = C.uint32_t(v) }
func ctest290Get251744() uint32  { return uint32(C.dword_5d4594_251744) }
func ctest290Set371692(v uint32) { C.dword_5d4594_371692 = C.uint32_t(v) }
func ctest290Get371692() uint32  { return uint32(C.dword_5d4594_371692) }
func ctest290Get526276() uint32  { return uint32(C.dword_5d4594_526276) }
func ctest290Set527656(v uint32) { C.dword_5d4594_527656 = C.uint32_t(v) }
