package legacy

import (
	"fmt"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/server"
)

// Pure-Go implementations of legacy C preamble helper shims.

func callObjDamage(fn *server.DamageFunc, a1, a2, a3, a4, a5 int32) {
	callDamage(fn, intPtr(a1), intPtr(a2), intPtr(a3), a4, a5)
}

func callObjDamage262(fn *server.DamageFunc, a1, a2, a3, a4, a5 int32) {
	callDamage(fn, intPtr(a1), intPtr(a2), intPtr(a3), a4, a5)
}

func callObjDamage263(fn *server.DamageFunc, a1, a2, a3, a4, a5 int32) int32 {
	return callDamage(fn, intPtr(a1), intPtr(a2), intPtr(a3), a4, a5)
}

func nox_window_call_field_94_int(w *nox_window, a1 int32, a2 int32, a3 int32) int32 {
	return int32(nox_window_call_field_94_fnc(w, int(a1), int(a2), int(a3), internCStr("legacy"), 0))
}

func nox_window_call_field_94_ptr(w *nox_window, a1, a2, a3 int32) int32 {
	return int32(nox_window_call_field_94_fnc(w, int(a1), int(a2), int(a3), internCStr("legacy"), 0))
}

func nox_go_window_call_94_277(w *nox_window, a1 int32, a2 int32, a3 int32) int32 {
	return nox_window_call_field_94_int(w, a1, a2, a3)
}
func nox_go_window_call_94_278(w *nox_window, a1 int32, a2 int32, a3 int32) int32 {
	return nox_window_call_field_94_int(w, a1, a2, a3)
}
func nox_go_window_call_94_279(w *nox_window, a1 int32, a2 int32, a3 int32) int32 {
	return nox_window_call_field_94_int(w, a1, a2, a3)
}
func nox_go_window_call_94_280(w *nox_window, a1 int32, a2 int32, a3 int32) int32 {
	return nox_window_call_field_94_int(w, a1, a2, a3)
}
func nox_go_window_call_94_281(w *nox_window, a1 int32, a2 int32, a3 int32) int32 {
	return nox_window_call_field_94_int(w, a1, a2, a3)
}
func nox_go_window_call_94_282(w *nox_window, a1 int32, a2 int32, a3 int32) int32 {
	return nox_window_call_field_94_int(w, a1, a2, a3)
}
func nox_go_window_call_94_283(w *nox_window, a1 int32, a2 int32, a3 int32) int32 {
	return nox_window_call_field_94_int(w, a1, a2, a3)
}
func nox_go_window_call_94_284(w *nox_window, a2 int32, a3 int32, a4 int32) int32 {
	return nox_window_call_field_94_int(w, a2, a3, a4)
}
func nox_go_window_call_94_285(w *nox_window, a2 int32, a3 int32, a4 int32) int32 {
	return nox_window_call_field_94_int(w, a2, a3, a4)
}
func c297_call94(win *nox_window, msg, a3, a4 int32) int32 {
	return nox_window_call_field_94_int(win, msg, a3, a4)
}
func c297_call93(win *nox_window, msg, a3, a4 int32) int32 {
	return int32(nox_window_call_field_93(win, int(msg), int(a3), int(a4)))
}
func c298_call94(win *nox_window, msg, a3, a4 int32) int32 {
	return nox_window_call_field_94_ptr(win, msg, a3, a4)
}
func c299_call94(win *nox_window, msg, a3, a4 int32) int32 {
	return nox_window_call_field_94_ptr(win, msg, a3, a4)
}
func c300_call94(win *nox_window, msg, a3, a4 int32) int32 {
	return nox_window_call_field_94_ptr(win, msg, a3, a4)
}
func c301_call94(win *nox_window, msg, a3, a4 int32) int32 {
	return nox_window_call_field_94_ptr(win, msg, a3, a4)
}
func g302_wnd_call_94(win *nox_window, a2 int32, a3 int32, a4 int32) int32 {
	return nox_window_call_field_94_int(win, a2, a3, a4)
}
func g308_wnd_call94(wnd *nox_window, a int32, b int32, c int32) int32 {
	return nox_window_call_field_94_int(wnd, a, b, c)
}
func g311_wnd_call94(wnd *nox_window, a int32, b int32, c int32) int32 {
	return nox_window_call_field_94_int(wnd, a, b, c)
}
func g312_wnd_call94(w *nox_window, a2 int32, a3 int32, a4 int32) int32 {
	return nox_window_call_field_94_int(w, a2, a3, a4)
}
func g313_wnd_call94(w *nox_window, a2 int32, a3 int32, a4 int32) int32 {
	return nox_window_call_field_94_int(w, a2, a3, a4)
}
func g314_wnd_call94(w *nox_window, a2 int32, a3 int32, a4 int32) int32 {
	return nox_window_call_field_94_int(w, a2, a3, a4)
}
func g316_wnd_call94(w *nox_window, a2 int32, a3 int32, a4 int32) int32 {
	return nox_window_call_field_94_int(w, a2, a3, a4)
}
func g320_call_field_94(win *nox_window, a2 int32, a3, a4 uint32) int32 {
	return int32(nox_window_call_field_94_fnc(win, int(a2), int(int32(a3)), int(int32(a4)), internCStr("globals320.go"), 0))
}
func g321_call_field_94(win *nox_window, a2 int32, a3, a4 uint32) int32 {
	return int32(nox_window_call_field_94_fnc(win, int(a2), int(int32(a3)), int(int32(a4)), internCStr("globals321.go"), 0))
}
func g322_call_field_94(win *nox_window, a2 int32, a3, a4 uint32) int32 {
	return int32(nox_window_call_field_94_fnc(win, int(a2), int(int32(a3)), int(int32(a4)), internCStr("globals322.go"), 0))
}

func nox_go_new_wnd_280(name *int8, fn *gui.WindowProcFunc) *nox_window {
	return nox_new_window_from_file(name, fn)
}
func nox_go_new_wnd_282(name *int8, fn *gui.WindowProcFunc) *nox_window {
	return nox_new_window_from_file(name, fn)
}
func nox_go_new_wnd_283(name *int8, fn *gui.WindowProcFunc) *nox_window {
	return nox_new_window_from_file(name, fn)
}

func nox_go_sscanf_int_281(s *int8, out *int32) int32 {
	return cSscanfInt(s, out)
}

func nox_go_item_amount_dlg_281(title *uint16, x, y, a4, a5 int32, a6 unsafe.Pointer, a7, a8 int32, f1, f2 unsafe.Pointer) int32 {
	return nox_gui_itemAmountDialog_4C0430(title, x, y, a4, a5, a6, a7, a8, f1, f2)
}

func nox_go_set_anim_283(a *nox_gui_animation, f12, fout unsafe.Pointer) {
	a.field_12 = (*[0]byte)(f12)
	a.fnc_done_out = (*[0]byte)(fout)
}

func nox_go_fs_fseek_cur_285(f *FILE, off int32) int32 {
	return int32(nox_fs_fseek(f, off, SEEK_CUR))
}
func g316_fseek_start(f *FILE, off int32) int32 {
	return int32(nox_fs_fseek(f, off, SEEK_SET))
}
func g316_fseek_cur(f *FILE, off int32) int32 {
	return int32(nox_fs_fseek(f, off, SEEK_CUR))
}
func mg_fseek_set(f *FILE, off int32) int32 {
	return int32(nox_fs_fseek(f, off, SEEK_SET))
}
func mg_fseek_cur(f *FILE, off int32) int32 {
	return int32(nox_fs_fseek(f, off, SEEK_CUR))
}

func nox_go_qsort_450960_286(base unsafe.Pointer, n uint32) {
	cQsort(base, n, 0x10, sub_450960)
}
func c290_qsort_memdump(base unsafe.Pointer, nmemb uint32) {
	cQsort(base, nmemb, 0x54, sub_413F60)
}
func g323_qsort_spells(base unsafe.Pointer, n uint32) {
	cQsort(base, n, 4, nox_xxx_guiSpellSortFn_45ABC0)
}

func nox_go_qb_init_war_286(a1, a2, a3, a4, a5 int32) {
	nox_xxx_quickBarInitWindow_4601F0(a1, a2, a3, a4, a5, winProc_nox_xxx_quickBarWnd_45EF50, winDraw_nox_xxx_quickBarWarriorDraw_45FDE0)
}
func nox_go_qb_init_fn_286(a1, a2, a3, a4, a5 int32) {
	nox_xxx_quickBarInitWindow_4601F0(a1, a2, a3, a4, a5, winProc_nox_xxx_quickBarWnd_45EF50, winDraw_nox_xxx_quickBarDrawFn_45FBD0)
}

func c294_getUnitsInRect_50DFB0(rect *float4, data unsafe.Pointer) {
	nox_xxx_getUnitsInRect_517C10(rect, func(obj, d unsafe.Pointer) {
		sub_50DFB0((*float32)(obj), (*server.Object)(d))
	}, data)
}
func c294_playerClass(pl *nox_playerInfo) uint8 {
	return uint8(AsPlayerP(unsafe.Pointer(pl)).PlayerClass())
}

func c295_getUnitsInRect_sentry(rect *float4, data unsafe.Pointer) {
	nox_xxx_getUnitsInRect_517C10(rect, func(obj, d unsafe.Pointer) {
		nox_xxx_sentry_511020(int32(uintptr(obj)), (*sentryArgs)(d))
	}, data)
}
func c295_getUnitsInRect_5180B0(rect *float4, data unsafe.Pointer) {
	nox_xxx_getUnitsInRect_517C10(rect, func(obj, d unsafe.Pointer) {
		sub_5180B0(int32(uintptr(obj)), (*radiusArgs)(d))
	}, data)
}

func c296_htonl(v uint32) uint32 { return cHtonl(v) }
func c297_htonl(v uint32) uint32 { return cHtonl(v) }

func c297_setScreenParticleDrawFnc(p *nox_screenParticle) {
	p.draw_fnc = (*[0]byte)(unsafe.Pointer(screenParticleDrawFunc489700))
}
func c297_callScreenParticleDrawFnc(rdr *nox_draw_viewport_t, p *nox_screenParticle) {
	if fn := (*screenParticleDrawFunc)(unsafe.Pointer(p.draw_fnc)); fn != nil {
		_ = fn.Func()(asViewport(rdr), p)
	}
}

func c298_call_4BEDE0_4BA8B0(a1, a2, a3, a4 *int2, a5 int32, a6 float32, a8 int32) {
	sub_4BEDE0(a1, a2, a3, a4, a5, a6, func(p0, p1 *int2, arg int32) {
		_ = sub_4BA8B0(p0, p1, (*int32)(intPtr(arg)))
	}, a8)
}
func c298_new_wnd_advanced() uint32 {
	return uint32(uintptr(unsafe.Pointer(nox_new_window_from_file(internCStr("advanced.wnd"), winProc_nox_xxx_windowAdvancedServProc_4BDDB0))))
}
func c298_new_wnd_4BE330(name *int8) uint32 {
	return uint32(uintptr(unsafe.Pointer(nox_new_window_from_file(name, winProc_sub_4BE330))))
}
func c298_new_wnd_SKey() uint32 {
	return uint32(uintptr(unsafe.Pointer(nox_new_window_from_file(internCStr("SKey.wnd"), winProc_sub_4BFCD0))))
}
func c298_call_item_cb(fn uint32, p *int2, a2, a3, a4, a5 uint32) {
	if cb := (*itemAmountFunc)(intPtr(int32(fn))); cb != nil {
		cb.Func()(p, a2, a3, a4, a5)
	}
}

func c300_new_wnd_inputcfg() uint32 {
	return uint32(uintptr(unsafe.Pointer(nox_new_window_from_file(internCStr("InputCfg.wnd"), winProc_sub_4CBE70))))
}


func g304a_loadstr(id *int8, line int32) *uint16 {
	return nox_strman_loadString_40F1D0(id, nil, internCStr(`C:\NoxPost\src\Client\Network\cdecode.c`), int(line))
}
func g304b_loadstr(id *int8, line int32) *uint16 {
	return nox_strman_loadString_40F1D0(id, nil, internCStr(`C:\NoxPost\src\Client\Network\cdecode.c`), int(line))
}
func g304b_rand(mn, mx, line int32) int32 {
	return int32(nox_common_randomIntMinMax_415FF0(int(mn), int(mx), internCStr(`C:\NoxPost\src\Client\Network\cdecode.c`), int(line)))
}
func g304b_get_tt(name *int8) int32 {
	return int32(nox_xxx_getTTByNameSpriteMB_44CFC0(name))
}
func g304c_loadstr(id *int8, line int32) *uint16 {
	return nox_strman_loadString_40F1D0(id, nil, internCStr(`C:\NoxPost\src\Client\Network\cdecode.c`), int(line))
}
func g304c_get_tt(name *int8) int32 {
	return int32(nox_xxx_getTTByNameSpriteMB_44CFC0(name))
}

func g305_fread(dst unsafe.Pointer, sz uint32) uint32 {
	return nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*uint8)(dst), sz, internCStr("globals305.go"), 0)
}
func g305_call_fn1(fn, a1 unsafe.Pointer) int32 {
	if cb := (*saveSectionFunc)(fn); cb != nil {
		return cb.Func()(int32(uintptr(a1)))
	}
	return 0
}

func g306_fread(buf unsafe.Pointer, sz uint32) {
	nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*uint8)(buf), sz, internCStr("globals306.go"), 0)
}
func g306_localtime(p *noxSYSTEMTIME) {
	noxGetLocalTime(p)
}

func g312_iswspace(c uint16) int32 { return cIswspace(c) }
func g312_call_fn372(win *nox_window, a2, a3, a4 int32) {
	w := win
	if w.field_93 != nil {
		(*gui.WindowProcFunc)(unsafe.Pointer(w.field_93)).Func()(asWindow(w), uint32(a2), uintptr(uint32(a3)), uintptr(uint32(a4)))
	}
}
func g312_fread(p unsafe.Pointer, n uint32) int32 {
	return int32(nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*uint8)(p), n, internCStr("globals312.go"), 0))
}
func g312_is_readonly() int32 {
	if nox_crypt_IsReadOnly() != 0 {
		return 1
	}
	return 0
}
func g312_powf10(a4 int32) float32 { return cPowf10(a4) }

func g313_call_fn372(win *nox_window, a2, a3, a4 int32) {
	g312_call_fn372(win, a2, a3, a4)
}
func g313_fread(p unsafe.Pointer, n uint32) int32 {
	return int32(nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*uint8)(p), n, internCStr("globals313.go"), 0))
}
func g313_powf10(a4 int32) float32 { return cPowf10(a4) }
func g313_sin_table_val(v0 int32, c1, c2, scale float64) int64 {
	return cSinTableVal(v0, c1, c2, scale)
}

func g315_call_tile_draw(fn unsafe.Pointer, p *int2, img, id uint32) {
	if cb := (*tileDrawFunc)(fn); cb != nil {
		cb.Func()(p, img, id)
	}
}

func g316_iswdigit(c uint16) int32 { return cIswdigit(c) }
func g316_iswalnum(c uint16) int32 { return cIswalnum(c) }
func g316_print_bad_wav(s *int8) {
	fmt.Printf("error: '%s' is bad - cannot read\n", cGoString(s))
}

func g318_inform_msg(pl, code int32) {
	nox_xxx_netInformTextMsg_4DA0F0(pl, 0, &code)
}
func g318_call_dmg716(a2 *nox_object_t, a1 int32, dmg int32) {
	p := unsafe.Pointer(a2)
	callDamage(AsObjectP(p).Damage, p, intPtr(a1), intPtr(a1), dmg, 9)
}

func g325_fread(p unsafe.Pointer, n uint32) int32 {
	return int32(nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*uint8)(p), n, internCStr("globals325.go"), 0))
}
func mg_crypt_fread(p *uint8, sz uint32) uint32 {
	return nox_xxx_fileReadWrite_426AC0_file3_fread_impl(p, sz, internCStr("mapgen_host.go"), 0)
}

func g320_fade_in_44E320(dur int32) {
	nox_video_fadeInScreen_44DAB0(dur, 1, sub_44E320)
}
func g320_fade_out_gmcap(dur int32) {
	nox_video_fadeOutScreen_44DB30(dur, 1, func() { _ = nox_xxx_playGMCAPsmth_44E3E0() })
}
func g321_new_access_win(name *int8) *nox_window {
	return nox_new_window_from_file(name, winProc_nox_xxx_windowAccessProc_454BA0)
}

func g323_fn_click_creature() uint32 {
	return uint32(uintptr(unsafe.Pointer(imageRefOnEndBookClickCreature)))
}
func g323_fn_click_spell() uint32 {
	return uint32(uintptr(unsafe.Pointer(imageRefOnEndBookClickSpell)))
}

func g324_call_4BEDE0(p1, p2, p3, p4 *int2) {
	sub_4BEDE0(p1, p2, p3, p4, 19, 0.0, func(a0, a1 *int2, _ int32) {
		_ = sub_45D7D0(a0, a1)
	}, 0)
}

func g326_warcry_stun(pos *float2, a1 unsafe.Pointer) {
	nox_xxx_unitsGetInCircle_517F90(pos, 300.0, func(obj, d unsafe.Pointer) {
		_ = nox_xxx_warcryStunMonsters_539B90(int32(uintptr(obj)), int32(uintptr(d)))
	}, a1)
}
func g327_units_in_circle_trap(pos *float2, r float32, owner int32) {
	nox_xxx_unitsGetInCircle_517F90(pos, r, func(obj, d unsafe.Pointer) {
		nox_xxx_lightningSpellTrapEffect_530020(int32(uintptr(obj)), int32(uintptr(d)))
	}, intPtr(owner))
}
func g327_units_in_circle_can(pos *float2, r float32, src int32) {
	nox_xxx_unitsGetInCircle_517F90(pos, r, func(obj, d unsafe.Pointer) {
		nox_xxx_lightningCanAttackCheck_52FF10(int32(uintptr(obj)), int32(uintptr(d)))
	}, intPtr(src))
}
func g327_call_damage(target *nox_object_t, src uint32, a3 uint32, dmg, dtype int32) {
	p := unsafe.Pointer(target)
	callDamage(AsObjectP(p).Damage, p, intPtr(int32(src)), intPtr(int32(a3)), dmg, dtype)
}
func g329_units_in_circle_plasma(pos *float2, r float32, src int32) {
	nox_xxx_unitsGetInCircle_517F90(pos, r, func(obj, d unsafe.Pointer) {
		sub_531920(int32(uintptr(obj)), int32(uintptr(d)))
	}, intPtr(src))
}
func g329_call_damage(target *nox_object_t, src uint32, a3 uint32, dmg, dtype int32) {
	g327_call_damage(target, src, a3, dmg, dtype)
}
func g330_units_in_circle_532040(pos *float2, r float32, ud int32) {
	nox_xxx_unitsGetInCircle_517F90(pos, r, func(obj, d unsafe.Pointer) {
		_ = sub_532040(int32(uintptr(obj)), (*server.MonsterUpdateData)(d))
	}, intPtr(ud))
}
func g330_units_in_rect_532390(rect *float4, unit int32) {
	nox_xxx_getUnitsInRect_517C10(rect, func(obj, d unsafe.Pointer) {
		sub_532390(int32(uintptr(obj)), (*server.Object)(d))
	}, intPtr(unit))
}

func g332_call_damage(target *nox_object_t, src, weap, dmg, dtype uint32) {
	p := unsafe.Pointer(target)
	callDamage(AsObjectP(p).Damage, p, intPtr(int32(src)), intPtr(int32(weap)), int32(dmg), int32(dtype))
}
