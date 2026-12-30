package legacy

import "unsafe"

func ctest288CmdSetCycle(ti, tc int, toks **uint16) int {
	return int(nox_cmd_set_cycle(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288CmdSetWeapons(ti, tc int, toks **uint16) int {
	return int(nox_cmd_set_weapons(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288CmdSetStaffs(ti, tc int, toks **uint16) int {
	return int(nox_cmd_set_staffs(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288CmdSetName(ti, tc int, toks **uint16) int {
	return int(nox_cmd_set_name(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288CmdSetMnstrs(ti, tc int, toks **uint16) int {
	return int(nox_cmd_set_mnstrs(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288CmdSetSpell(ti, tc int, toks **uint16) int {
	return int(nox_cmd_set_spell(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288CmdBan(ti, tc int, toks **uint16) int {
	return int(nox_cmd_ban(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288CmdKick(ti, tc int, toks **uint16) int {
	return int(nox_cmd_kick(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288CmdSetPlayers(ti, tc int, toks **uint16) int {
	return int(nox_cmd_set_players(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288CmdListUsers(ti, tc int, toks **uint16) int {
	return int(nox_cmd_list_users(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288Sub57A0F0(s *uint16) int { return int(sub_57A0F0((*uint16)(unsafe.Pointer(s)))) }
func ctest288Sub57A130(s *uint16) int { return int(sub_57A130((*uint16)(unsafe.Pointer(s)))) }
func ctest288Sub57A080(s *uint16) int { return int(sub_57A080((*uint16)(unsafe.Pointer(s)))) }
func ctest288Sub57A0C0(s *uint16) int { return int(sub_57A0C0((*uint16)(unsafe.Pointer(s)))) }
func ctest288CmdUnmute(ti, tc int, toks **uint16) int {
	return int(nox_cmd_unmute(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288CmdMute(ti, tc int, toks **uint16) int {
	return int(nox_cmd_mute(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288HandleClientConsole(pl *nox_playerInfo, a2 int8, a3 *uint16) int {
	return int(nox_xxx_serverHandleClientConsole_443E90(pl, int8(a2), (*uint16)(unsafe.Pointer(a3))))
}
func ctest288CmdOffonly1(ti, tc int, toks **uint16) int {
	return int(nox_cmd_offonly1(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288CmdOffonly2(ti, tc int, toks **uint16) int {
	return int(nox_cmd_offonly2(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288CmdShowMotd(ti, tc int, toks **uint16) int {
	return int(nox_cmd_show_motd(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288CmdListMaps(ti, tc int, toks **uint16) int {
	return int(nox_cmd_list_maps(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288CmdCheatLevel(ti, tc int, toks **uint16) int {
	return int(nox_cmd_cheat_level(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288CmdWindow(ti, tc int, toks **uint16) int {
	return int(nox_cmd_window(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288CmdQualModem() int { return int(nox_cmd_set_qual_modem(0, 0, nil)) }
func ctest288CmdQualIsdn() int  { return int(nox_cmd_set_qual_isdn(0, 0, nil)) }
func ctest288CmdQualCable() int { return int(nox_cmd_set_qual_cable(0, 0, nil)) }
func ctest288CmdQualT1() int    { return int(nox_cmd_set_qual_t1(0, 0, nil)) }
func ctest288CmdQualLan() int   { return int(nox_cmd_set_qual_lan(0, 0, nil)) }
func ctest288GetQualState() (uint32, uint32) {
	return uint32(nox_server_connectionType_3596), uint32(dword_5d4594_2650652)
}
func ctest288SetQualState(conn, d2650652 uint32) {
	nox_server_connectionType_3596 = uint32(conn)
	dword_5d4594_2650652 = uint32(d2650652)
}
func ctest288CmdSetTime(ti, tc int, toks **uint16) int {
	return int(nox_cmd_set_time(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288CmdSetLessons(ti, tc int, toks **uint16) int {
	return int(nox_cmd_set_lessons(int32(ti), int32(tc), (**uint16)(unsafe.Pointer(toks))))
}
func ctest288CmdMenuOptions() int { return int(nox_cmd_menu_options(0, 0, nil)) }
func ctest288SetConsoleIsServer(v uint32) {
	nox_client_consoleIsServer_823684 = uint32(v)
}

func ctest288Sub4383A0() int { return int(sub_4383A0()) }
func ctest288Sub438770() int { return int(sub_438770()) }
func ctest288ServerInfoBlock(a1 *Nox_gui_server_ent_t) {
	nox_client_gui_serverInfoBlock_4394D0(a1)
}
func ctest288WindowMultiplayerSub(a1 int, a2 uint32, a3 unsafe.Pointer, a4 int) int {
	return int(nox_xxx_windowMultiplayerSub_439E70(int32(a1), uint32(a2), (*int32)(a3), int32(a4)))
}
func ctest288Sub43A810() { sub_43A810() }
func ctest288NewServerLine(srv *nox_gui_server_ent_t) {
	nox_gui_wol_newServerLine_43B7C0(srv)
}

func ctest288SetNoxworldState(state, lan, region, createOrJoin uint32, q814956 uint64) {
	dword_5d4594_814548 = uint32(state)
	dword_587000_87408 = uint32(lan)
	dword_587000_87412 = int32(region)
	nox_game_createOrJoin_815048 = uint32(createOrJoin)
	qword_5d4594_814956 = uint64(q814956)
}
func ctest288GetNoxworldState() (uint32, uint32) {
	return uint32(dword_5d4594_814548), uint32(dword_587000_87408)
}
func ctest288SetNoxworldWindows(world *nox_window, w984 unsafe.Pointer, w988 unsafe.Pointer, w992 unsafe.Pointer, w996 unsafe.Pointer, w5000 unsafe.Pointer, w5004 *nox_window, gl unsafe.Pointer, c1 unsafe.Pointer, c2 unsafe.Pointer, c3 unsafe.Pointer, c4 unsafe.Pointer, c5 unsafe.Pointer) {
	nox_wol_wnd_world_814980 = world
	dword_5d4594_814984 = w984
	dword_5d4594_814988 = uint32(uintptr(w988))
	dword_5d4594_814992 = uint32(uintptr(w992))
	dword_5d4594_814996 = w996
	dword_5d4594_815000 = w5000
	dword_5d4594_815004 = w5004
	nox_wol_wnd_gameList_815012 = uint32(uintptr(gl))
	dword_5d4594_815016 = uint32(uintptr(c1))
	dword_5d4594_815020 = uint32(uintptr(c2))
	dword_5d4594_815024 = uint32(uintptr(c3))
	dword_5d4594_815028 = uint32(uintptr(c4))
	dword_5d4594_815032 = uint32(uintptr(c5))
}
