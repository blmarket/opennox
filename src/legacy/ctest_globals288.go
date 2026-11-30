package legacy

/*
#include "defs.h"
#include "client__system__parsecmd.h"
#include "client__shell__noxworld.h"
#include "GAME1_2.h"

extern uint32_t nox_server_connectionType_3596;
extern unsigned int dword_5d4594_2650652;
extern nox_playerInfo* nox_console_playerWhoSent_823692;
extern unsigned int nox_client_consoleIsServer_823684;

extern unsigned int dword_5d4594_814548;
extern void* dword_5d4594_814984;
extern uint32_t dword_5d4594_814988;
extern uint32_t dword_5d4594_814992;
extern void* dword_5d4594_814996;
extern void* dword_5d4594_815000;
extern nox_window* dword_5d4594_815004;
extern uint32_t nox_wol_wnd_gameList_815012;
extern uint32_t dword_5d4594_815016;
extern uint32_t dword_5d4594_815020;
extern uint32_t dword_5d4594_815024;
extern uint32_t dword_5d4594_815028;
extern uint32_t dword_5d4594_815032;
extern uint32_t nox_game_createOrJoin_815048;
extern uint32_t dword_587000_87408;
extern int dword_587000_87412;
extern uint64_t qword_5d4594_814956;
extern nox_window* nox_wol_wnd_world_814980;

extern int nox_cmd_set_cycle(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_set_weapons(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_set_staffs(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_set_name(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_set_mnstrs(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_set_spell(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_ban(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_kick(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_set_players(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_list_users(int tokInd, int tokCnt, wchar2_t** tokens);
extern int sub_57A0F0(wchar2_t* a1);
extern int sub_57A130(wchar2_t* a1);
extern int nox_cmd_unmute(int tokInd, int tokCnt, wchar2_t** tokens);
extern int sub_57A080(wchar2_t* a1);
extern int sub_57A0C0(wchar2_t* a1);
extern int nox_cmd_mute(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_offonly1(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_offonly2(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_show_motd(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_list_maps(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_cheat_level(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_window(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_set_qual_modem(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_set_qual_isdn(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_set_qual_cable(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_set_qual_t1(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_set_qual_lan(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_set_time(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_set_lessons(int tokInd, int tokCnt, wchar2_t** tokens);
extern int nox_cmd_menu_options(int tokInd, int tokCnt, wchar2_t** tokens);
extern void nox_client_gui_serverInfoBlock_4394D0(int a1);
*/
import "C"
import "unsafe"

func ctest288CmdSetCycle(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_set_cycle(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288CmdSetWeapons(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_set_weapons(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288CmdSetStaffs(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_set_staffs(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288CmdSetName(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_set_name(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288CmdSetMnstrs(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_set_mnstrs(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288CmdSetSpell(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_set_spell(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288CmdBan(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_ban(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288CmdKick(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_kick(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288CmdSetPlayers(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_set_players(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288CmdListUsers(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_list_users(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288Sub57A0F0(s *uint16) int { return int(C.sub_57A0F0((*C.wchar2_t)(unsafe.Pointer(s)))) }
func ctest288Sub57A130(s *uint16) int { return int(C.sub_57A130((*C.wchar2_t)(unsafe.Pointer(s)))) }
func ctest288Sub57A080(s *uint16) int { return int(C.sub_57A080((*C.wchar2_t)(unsafe.Pointer(s)))) }
func ctest288Sub57A0C0(s *uint16) int { return int(C.sub_57A0C0((*C.wchar2_t)(unsafe.Pointer(s)))) }
func ctest288CmdUnmute(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_unmute(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288CmdMute(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_mute(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288HandleClientConsole(pl unsafe.Pointer, a2 int8, a3 *uint16) int {
	return int(C.nox_xxx_serverHandleClientConsole_443E90((*C.nox_playerInfo)(pl), C.char(a2), (*C.wchar2_t)(unsafe.Pointer(a3))))
}
func ctest288CmdOffonly1(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_offonly1(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288CmdOffonly2(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_offonly2(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288CmdShowMotd(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_show_motd(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288CmdListMaps(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_list_maps(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288CmdCheatLevel(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_cheat_level(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288CmdWindow(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_window(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288CmdQualModem() int { return int(C.nox_cmd_set_qual_modem(0, 0, nil)) }
func ctest288CmdQualIsdn() int  { return int(C.nox_cmd_set_qual_isdn(0, 0, nil)) }
func ctest288CmdQualCable() int { return int(C.nox_cmd_set_qual_cable(0, 0, nil)) }
func ctest288CmdQualT1() int    { return int(C.nox_cmd_set_qual_t1(0, 0, nil)) }
func ctest288CmdQualLan() int   { return int(C.nox_cmd_set_qual_lan(0, 0, nil)) }
func ctest288GetQualState() (uint32, uint32) {
	return uint32(C.nox_server_connectionType_3596), uint32(C.dword_5d4594_2650652)
}
func ctest288SetQualState(conn, d2650652 uint32) {
	C.nox_server_connectionType_3596 = C.uint32_t(conn)
	C.dword_5d4594_2650652 = C.uint(d2650652)
}
func ctest288CmdSetTime(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_set_time(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288CmdSetLessons(ti, tc int, toks **uint16) int {
	return int(C.nox_cmd_set_lessons(C.int(ti), C.int(tc), (**C.wchar2_t)(unsafe.Pointer(toks))))
}
func ctest288CmdMenuOptions() int { return int(C.nox_cmd_menu_options(0, 0, nil)) }
func ctest288SetConsoleIsServer(v uint32) {
	C.nox_client_consoleIsServer_823684 = C.uint(v)
}

func ctest288Sub4383A0() int { return int(C.sub_4383A0()) }
func ctest288Sub438770() int { return int(C.sub_438770()) }
func ctest288ServerInfoBlock(a1 int) {
	C.nox_client_gui_serverInfoBlock_4394D0(C.int(a1))
}
func ctest288WindowMultiplayerSub(a1 int, a2 uint32, a3 unsafe.Pointer, a4 int) int {
	return int(C.nox_xxx_windowMultiplayerSub_439E70(C.int(a1), C.uint(a2), (*C.int)(a3), C.int(a4)))
}
func ctest288Sub43A810() { C.sub_43A810() }
func ctest288NewServerLine(srv unsafe.Pointer) {
	C.nox_gui_wol_newServerLine_43B7C0((*C.nox_gui_server_ent_t)(srv))
}

func ctest288SetNoxworldState(state, lan, region, createOrJoin uint32, q814956 uint64) {
	C.dword_5d4594_814548 = C.uint(state)
	C.dword_587000_87408 = C.uint32_t(lan)
	C.dword_587000_87412 = C.int(region)
	C.nox_game_createOrJoin_815048 = C.uint32_t(createOrJoin)
	C.qword_5d4594_814956 = C.uint64_t(q814956)
}
func ctest288GetNoxworldState() (uint32, uint32) {
	return uint32(C.dword_5d4594_814548), uint32(C.dword_587000_87408)
}
func ctest288SetNoxworldWindows(world, w984, w988, w992, w996, w5000, w5004, gl, c1, c2, c3, c4, c5 unsafe.Pointer) {
	C.nox_wol_wnd_world_814980 = (*C.nox_window)(world)
	C.dword_5d4594_814984 = w984
	C.dword_5d4594_814988 = C.uint32_t(uintptr(w988))
	C.dword_5d4594_814992 = C.uint32_t(uintptr(w992))
	C.dword_5d4594_814996 = w996
	C.dword_5d4594_815000 = w5000
	C.dword_5d4594_815004 = (*C.nox_window)(w5004)
	C.nox_wol_wnd_gameList_815012 = C.uint32_t(uintptr(gl))
	C.dword_5d4594_815016 = C.uint32_t(uintptr(c1))
	C.dword_5d4594_815020 = C.uint32_t(uintptr(c2))
	C.dword_5d4594_815024 = C.uint32_t(uintptr(c3))
	C.dword_5d4594_815028 = C.uint32_t(uintptr(c4))
	C.dword_5d4594_815032 = C.uint32_t(uintptr(c5))
}
