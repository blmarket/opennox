package legacy

import (
	"context"

	"github.com/opennox/libs/console"
)

var cheatAllowAll int32

func CheatEquipAll(v bool) {
	cheatAllowAll = int32(bool2int(v))
}

func CheatCharmAll(v bool) {
	nox_cheat_charmall = bool2Cint(v)
}

func WrapCommandC(cfnc func(int32, int32, **wchar2_t) int32) console.CommandLegacyFunc {
	return func(ctx context.Context, c *console.Console, tokInd int, tokens []string) bool {
		nox_client_consoleIsServer_823684 = uint32(bool2int(!console.IsClient(ctx)))
		ctokens, free := CWStrSlice(tokens)
		defer free()
		var ptr **wchar2_t
		if len(ctokens) > 0 {
			ptr = &ctokens[0]
		}
		return cfnc(int32(tokInd), int32(len(tokens)), ptr) != 0
	}
}

func Nox_cmd_set_sysop(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_set_sysop(i, n, arr)
}
func Nox_cmd_set_cycle(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_set_cycle(i, n, arr)
}
func Nox_cmd_set_weapons(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_set_weapons(i, n, arr)
}
func Nox_cmd_set_staffs(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_set_staffs(i, n, arr)
}
func Nox_cmd_set_name(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_set_name(i, n, arr)
}
func Nox_cmd_set_mnstrs(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_set_mnstrs(i, n, arr)
}
func Nox_cmd_set_spell(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_set_spell(i, n, arr)
}
func Nox_cmd_ban(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_ban(i, n, arr)
}
func Nox_cmd_allow_user(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_allow_user(i, n, arr)
}
func Nox_cmd_allow_ip(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_allow_ip(i, n, arr)
}
func Nox_cmd_kick(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_kick(i, n, arr)
}
func Nox_cmd_set_players(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_set_players(i, n, arr)
}
func Nox_cmd_set_spellpts(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_set_spellpts(i, n, arr)
}
func Nox_cmd_list_users(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_list_users(i, n, arr)
}
func Nox_cmd_unmute(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_unmute(i, n, arr)
}
func Nox_cmd_mute(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_mute(i, n, arr)
}
func Nox_cmd_offonly1(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_offonly1(i, n, arr)
}
func Nox_cmd_offonly2(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_offonly2(i, n, arr)
}
func Nox_cmd_set_net_debug(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_set_net_debug(i, n, arr)
}
func Nox_cmd_unset_net_debug(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_unset_net_debug(i, n, arr)
}
func Nox_cmd_show_info(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_show_info(i, n, arr)
}
func Nox_cmd_show_mem(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_show_mem(i, n, arr)
}
func Nox_cmd_show_rank(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_show_rank(i, n, arr)
}
func Nox_cmd_show_motd(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_show_motd(i, n, arr)
}
func Nox_cmd_show_seq(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_show_seq(i, n, arr)
}
func Nox_cmd_list_maps(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_list_maps(i, n, arr)
}
func Nox_cmd_cheat_ability(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_cheat_ability(i, n, arr)
}
func Nox_cmd_cheat_level(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_cheat_level(i, n, arr)
}
func Nox_cmd_window(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_window(i, n, arr)
}
func Nox_cmd_set_qual_modem(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_set_qual_modem(i, n, arr)
}
func Nox_cmd_set_qual_isdn(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_set_qual_isdn(i, n, arr)
}
func Nox_cmd_set_qual_cable(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_set_qual_cable(i, n, arr)
}
func Nox_cmd_set_qual_t1(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_set_qual_t1(i, n, arr)
}
func Nox_cmd_set_qual_lan(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_set_qual_lan(i, n, arr)
}
func Nox_cmd_set_time(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_set_time(i, n, arr)
}
func Nox_cmd_set_lessons(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_set_lessons(i, n, arr)
}
func Nox_cmd_menu_options(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_menu_options(i, n, arr)
}
func Nox_cmd_menu_vidopt(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_menu_vidopt(i, n, arr)
}
func Nox_cmd_reenter(i int32, n int32, arr **wchar2_t) int32 {
	return nox_cmd_reenter(i, n, arr)
}
