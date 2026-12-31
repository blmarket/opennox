package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

func ctest290Sub413920() int   { return int(sub_413920()) }
func ctest290GameLoopMemDump() { nox_xxx_gameLoopMemDump_413E30() }
func ctest290ThingReadAudio(mf *nox_memfile, buf unsafe.Pointer) int {
	return int(nox_thing_read_audio_415660(mf, (*int8)(buf)))
}
func ctest290Sub415960(s *uint16) int { return int(sub_415960((*uint16)(unsafe.Pointer(s)))) }
func ctest290Sub415DA0(s *uint16) int { return int(sub_415DA0((*uint16)(unsafe.Pointer(s)))) }
func ctest290Sub4161E0() int          { return int(sub_4161E0()) }
func ctest290Sub416690()              { sub_416690() }
func ctest290Sub416770(a1 int, a2 *uint16, a3 *byte) unsafe.Pointer {
	return unsafe.Pointer(sub_416770(int32(a1), (*uint16)(unsafe.Pointer(a2)), (*int8)(unsafe.Pointer(a3))))
}
func ctest290Sub4168A0(a1 *uint16) unsafe.Pointer {
	return unsafe.Pointer(sub_4168A0((*uint16)(unsafe.Pointer(a1))))
}
func ctest290Sub416950() { sub_416950() }
func ctest290PlayerByName(s *uint16) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_playerByName_4170D0((*uint16)(unsafe.Pointer(s))))
}
func ctest290CliPlayerRespawn(a1 *server.Player, a2 int8) {
	nox_xxx_cliPlayerRespawn_417680(a1, int8(a2))
}
func ctest290MapInfoSetCapflag() int       { return int(nox_xxx_mapInfoSetCapflag_417EA0(true)) }
func ctest290Sub417EC0() bool              { return bool(sub_417EC0()) }
func ctest290MapInfoSetFlagball() int8     { return int8(nox_xxx_mapInfoSetFlagball_417F30(true)) }
func ctest290Sub417F50(a1 int) int         { return int(sub_417F50(int32(a1))) }
func ctest290Sub4181F0(a1 int)             { sub_4181F0(int32(a1)) }
func ctest290Sub418390() int               { return int(sub_418390()) }
func ctest290Sub4183C0() int               { return int(sub_4183C0()) }
func ctest290Sub4184D0(p *nox_team_t)      { sub_4184D0(p) }
func ctest290ListClear(p *nox_list_item_t) { nox_common_list_clear_425760(p) }

func ctest290Set251744(v uint32) { dword_5d4594_251744 = uint32(v) }
func ctest290Get251744() uint32  { return uint32(dword_5d4594_251744) }
func ctest290Set371692(v uint32) { dword_5d4594_371692 = uint32(v) }
func ctest290Get371692() uint32  { return uint32(dword_5d4594_371692) }
func ctest290Get526276() uint32  { return uint32(dword_5d4594_526276) }
func ctest290Set527656(v uint32) { dword_5d4594_527656 = uint32(v) }
