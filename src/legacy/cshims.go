package legacy

import (
	"fmt"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/ccall"
)

// Pure-Go implementations of legacy C preamble helper shims.

func go_nox_drawable_call_draw_func(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(ccall.CallIntPtr2(unsafe.Pointer(dr.draw_func), unsafe.Pointer(vp), unsafe.Pointer(dr)))
}

func go_nox_drawable_call_sprite_func(fnc *[0]byte, dr *nox_drawable, arg int32) {
	var a ccall.Args
	a.P[0] = unsafe.Pointer(dr)
	a.U[1] = uintptr(uint32(arg))
	ccall.Dispatch(unsafe.Pointer(fnc), &a)
}

func nox_call_defendEffect_go(fnc *[0]byte, a1 int32, a2 *uint32, a3, a4, a5 int32, a6 *int2) {
	var a ccall.Args
	a.U[0] = uintptr(uint32(a1))
	a.P[1] = unsafe.Pointer(a2)
	a.U[2] = uintptr(uint32(a3))
	a.U[3] = uintptr(uint32(a4))
	a.U[4] = uintptr(uint32(a5))
	a.P[5] = unsafe.Pointer(a6)
	ccall.Dispatch(unsafe.Pointer(fnc), &a)
}

func callModDefend(fn unsafe.Pointer, a1, a2, a3, a4, a5 int32, a6 float32) float32 {
	var a ccall.Args
	a.U[0] = uintptr(uint32(a1))
	a.U[1] = uintptr(uint32(a2))
	a.U[2] = uintptr(uint32(a3))
	a.U[3] = uintptr(uint32(a4))
	a.U[4] = uintptr(uint32(a5))
	a.P[5] = unsafe.Pointer(&a6)
	ccall.Dispatch(fn, &a)
	return a6
}

func callModDefend262(fn unsafe.Pointer, a1, a2 int32, a3 uint32, a4 int32, a5 uint32, a6 float32) float32 {
	var a ccall.Args
	a.U[0] = uintptr(uint32(a1))
	a.U[1] = uintptr(uint32(a2))
	a.U[2] = uintptr(a3)
	a.U[3] = uintptr(uint32(a4))
	a.U[4] = uintptr(a5)
	a.P[5] = unsafe.Pointer(&a6)
	ccall.Dispatch(fn, &a)
	return a6
}

func callObjDamage(fn unsafe.Pointer, a1, a2, a3, a4, a5 int32) {
	ccall.CallVoidInt5(fn, int(a1), int(a2), int(a3), int(a4), int(a5))
}

func callObjDamage262(fn unsafe.Pointer, a1, a2, a3, a4, a5 int32) {
	ccall.CallVoidInt5(fn, int(a1), int(a2), int(a3), int(a4), int(a5))
}

func callObjDamage263(fn unsafe.Pointer, a1, a2, a3, a4, a5 int32) int32 {
	return int32(ccall.CallIntInt5(fn, int(a1), int(a2), int(a3), int(a4), int(a5)))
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

func nox_go_call_draw_fn_277(fn unsafe.Pointer, a1 *int32, dr uint32) {
	var a ccall.Args
	a.P[0] = unsafe.Pointer(a1)
	a.U[1] = uintptr(dr)
	ccall.Dispatch(fn, &a)
}

func nox_go_new_wnd_280(name *int8, fn unsafe.Pointer) *nox_window {
	return nox_new_window_from_file(name, fn)
}
func nox_go_new_wnd_282(name *int8, fn unsafe.Pointer) *nox_window {
	return nox_new_window_from_file(name, fn)
}
func nox_go_new_wnd_283(name *int8, fn unsafe.Pointer) *nox_window {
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

func nox_go_call_fn_u32_284(fn uint32, arg uint32) int32 {
	target := *(*unsafe.Pointer)(intPtr(int32(fn)))
	return int32(ccall.CallIntUPtr(target, uintptr(arg)))
}

func nox_go_call_vfn_int_284(fn uint32, arg int32) {
	target := *(*unsafe.Pointer)(intPtr(int32(fn)))
	ccall.CallVoidInt(target, int(arg))
}

func nox_go_call_collide_284(fn uint32, a, b int32, c uint32) {
	ccall.CallVoidUPtr3(intPtr(int32(fn)), uintptr(uint32(a)), uintptr(uint32(b)), uintptr(c))
}

func nox_go_call_pickup_285(fn uint32, a1 int32, a2 *uint32, a3, a4 int32) {
	var args ccall.Args
	args.U[0] = uintptr(uint32(a1))
	args.P[1] = unsafe.Pointer(a2)
	args.U[2] = uintptr(uint32(a3))
	args.U[3] = uintptr(uint32(a4))
	ccall.Dispatch(intPtr(int32(fn)), &args)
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

func nox_go_call_dr300_286(vp unsafe.Pointer, dr uint32) {
	fn := unsafe.Pointer((*nox_drawable)(intPtr(int32(dr))).draw_func)
	var a ccall.Args
	a.P[0] = vp
	a.U[1] = uintptr(dr)
	ccall.Dispatch(fn, &a)
}
func c299_call_draw_300(dr uint32, vp unsafe.Pointer) {
	nox_go_call_dr300_286(vp, dr)
}
func c301_call_draw_300(dr uint32, vp unsafe.Pointer) {
	nox_go_call_dr300_286(vp, dr)
}
func g314_draw_dr300(vp unsafe.Pointer, dr uint32) {
	nox_go_call_dr300_286(vp, dr)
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
	nox_xxx_quickBarInitWindow_4601F0(a1, a2, a3, a4, a5, int32(uintptr(cptr_nox_xxx_quickBarWnd_45EF50)), int32(uintptr(cptr_nox_xxx_quickBarWarriorDraw_45FDE0)))
}
func nox_go_qb_init_fn_286(a1, a2, a3, a4, a5 int32) {
	nox_xxx_quickBarInitWindow_4601F0(a1, a2, a3, a4, a5, int32(uintptr(cptr_nox_xxx_quickBarWnd_45EF50)), int32(uintptr(cptr_nox_xxx_quickBarDrawFn_45FBD0)))
}

func c293_call_draw_fn(fn unsafe.Pointer, vp, dr int32) {
	ccall.CallVoidInt2(fn, int(vp), int(dr))
}

func c294_getUnitsInRect_50DFB0(rect *float4, data unsafe.Pointer) {
	nox_xxx_getUnitsInRect_517C10(rect, cptr_sub_50DFB0, data)
}
func c294_fn_XFerSpellReward() uint32 { return uint32(uintptr(cptr_nox_xxx_XFerSpellReward_4F5F30)) }
func c294_fn_XFerAbilityReward() uint32 {
	return uint32(uintptr(cptr_nox_xxx_XFerAbilityReward_4F6240))
}
func c294_fn_XFerFieldGuide() uint32 { return uint32(uintptr(cptr_nox_xxx_XFerFieldGuide_4F6390)) }
func c294_playerClass(pl *nox_playerInfo) uint8 {
	return uint8(AsPlayerP(unsafe.Pointer(pl)).PlayerClass())
}

func c295_getUnitsInRect_sentry(rect *float4, data unsafe.Pointer) {
	nox_xxx_getUnitsInRect_517C10(rect, cptr_nox_xxx_sentry_511020, data)
}
func c295_getUnitsInRect_5180B0(rect *float4, data unsafe.Pointer) {
	nox_xxx_getUnitsInRect_517C10(rect, cptr_sub_5180B0, data)
}
func c295_call_5180B0_cb(fn unsafe.Pointer, obj int32, arg uint32) {
	ccall.CallVoidUPtr2(fn, uintptr(uint32(obj)), uintptr(arg))
}

func c296_htonl(v uint32) uint32 { return cHtonl(v) }
func c297_htonl(v uint32) uint32 { return cHtonl(v) }

func c297_setScreenParticleDrawFnc(p *nox_screenParticle) {
	p.draw_fnc = (*[0]byte)(cptr_nox_client_screenParticleDraw_489700)
}
func c297_callScreenParticleDrawFnc(rdr *nox_draw_viewport_t, p *nox_screenParticle) {
	ccall.CallVoidPtr2(unsafe.Pointer(p.draw_fnc), unsafe.Pointer(rdr), unsafe.Pointer(p))
}
func c297_callVoidFn(fn *[0]byte) {
	ccall.CallVoidVoid(unsafe.Pointer(fn))
}

func c298_call_4BEDE0_4BA8B0(a1, a2, a3, a4 *int2, a5 int32, a6 float32, a8 int32) {
	sub_4BEDE0(a1, a2, a3, a4, a5, a6, int32(uintptr(cptr_sub_4BA8B0)), a8)
}
func c298_call_curve_cb(fn int32, p0, p1 *int2, arg int32) {
	var a ccall.Args
	a.P[0] = unsafe.Pointer(p0)
	a.P[1] = unsafe.Pointer(p1)
	a.U[2] = uintptr(uint32(arg))
	ccall.Dispatch(intPtr(fn), &a)
}
func c298_new_wnd_advanced() uint32 {
	return uint32(uintptr(unsafe.Pointer(nox_new_window_from_file(internCStr("advanced.wnd"), cptr_nox_xxx_windowAdvancedServProc_4BDDB0))))
}
func c298_new_wnd_4BE330(name *int8) uint32 {
	return uint32(uintptr(unsafe.Pointer(nox_new_window_from_file(name, cptr_sub_4BE330))))
}
func c298_new_wnd_SKey() uint32 {
	return uint32(uintptr(unsafe.Pointer(nox_new_window_from_file(internCStr("SKey.wnd"), cptr_sub_4BFCD0))))
}
func c298_call_item_cb(fn uint32, p *int2, a2, a3, a4, a5 uint32) {
	var a ccall.Args
	a.P[0] = unsafe.Pointer(p)
	a.U[1] = uintptr(a2)
	a.U[2] = uintptr(a3)
	a.U[3] = uintptr(a4)
	a.U[4] = uintptr(a5)
	ccall.Dispatch(intPtr(int32(fn)), &a)
}

func c300_new_wnd_inputcfg() uint32 {
	return uint32(uintptr(unsafe.Pointer(nox_new_window_from_file(internCStr("InputCfg.wnd"), cptr_sub_4CBE70))))
}

func c301_is_lightng(fn uint32) int32 {
	if intPtr(int32(fn)) == cptr_nox_xxx_lightngEffect_4E06F0 {
		return 1
	}
	return 0
}
func c301_is_fire(fn uint32) int32 {
	if intPtr(int32(fn)) == cptr_nox_xxx_fireEffect_4E0550 {
		return 1
	}
	return 0
}
func c301_is_4E0380(fn uint32) int32 {
	if intPtr(int32(fn)) == cptr_sub_4E0380 {
		return 1
	}
	return 0
}

func g303_call_draw_bottle(fn, a1 unsafe.Pointer, a2 uint32) {
	var a ccall.Args
	a.P[0] = a1
	a.U[1] = uintptr(a2)
	ccall.Dispatch(fn, &a)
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
	return int32(ccall.CallIntPtr(fn, a1))
}
func g305_call_xfer(fn, obj unsafe.Pointer) int32 {
	return int32(ccall.CallIntPtr2(fn, obj, nil))
}
func xfer_call_obj(fn, obj unsafe.Pointer) int32 {
	return int32(ccall.CallIntPtr2(fn, obj, nil))
}

func g306_fread(buf unsafe.Pointer, sz uint32) {
	nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*uint8)(buf), sz, internCStr("globals306.go"), 0)
}
func g306_localtime(p *noxSYSTEMTIME) {
	noxGetLocalTime(p)
}

func g310_call_v2_u(fn unsafe.Pointer, a int32, b uint32) {
	ccall.CallVoidUPtr2(fn, uintptr(uint32(a)), uintptr(b))
}
func g310_call_v2_i(fn unsafe.Pointer, a, b int32) {
	ccall.CallVoidInt2(fn, int(a), int(b))
}
func g310_call_v5(fn unsafe.Pointer, a, b, c int32, d uint32, e int32) {
	ccall.CallVoidUPtr5(fn, uintptr(uint32(a)), uintptr(uint32(b)), uintptr(uint32(c)), uintptr(d), uintptr(uint32(e)))
}

func g312_iswspace(c uint16) int32 { return cIswspace(c) }
func g312_call_fn372(win *nox_window, a2, a3, a4 int32) {
	w := win
	if w.field_93 != nil {
		ccall.CallVoidUPtr4(unsafe.Pointer(w.field_93), uintptr(unsafe.Pointer(w)), uintptr(uint32(a2)), uintptr(uint32(a3)), uintptr(uint32(a4)))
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
	var a ccall.Args
	a.P[0] = unsafe.Pointer(p)
	a.U[1] = uintptr(img)
	a.U[2] = uintptr(id)
	ccall.Dispatch(fn, &a)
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
	target := a2
	ccall.CallVoidUPtr5(unsafe.Pointer(target.func_damage), uintptr(unsafe.Pointer(target)), uintptr(uint32(a1)), uintptr(uint32(a1)), uintptr(uint32(dmg)), 9)
}

func g325_fread(p unsafe.Pointer, n uint32) int32 {
	return int32(nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*uint8)(p), n, internCStr("globals325.go"), 0))
}
func mg_crypt_fread(p *uint8, sz uint32) uint32 {
	return nox_xxx_fileReadWrite_426AC0_file3_fread_impl(p, sz, internCStr("mapgen_host.go"), 0)
}

func g320_fade_in_44E320(dur int32) {
	nox_video_fadeInScreen_44DAB0(dur, 1, cptr_sub_44E320)
}
func g320_fade_out_gmcap(dur int32) {
	nox_video_fadeOutScreen_44DB30(dur, 1, cptr_nox_xxx_playGMCAPsmth_44E3E0)
}
func g321_new_access_win(name *int8) *nox_window {
	return nox_new_window_from_file(name, cptr_nox_xxx_windowAccessProc_454BA0)
}

func g323_fn_click_creature() uint32 { return uint32(uintptr(cptr_nox_xxx_bookClickCreature_45B200)) }
func g323_fn_click_spell() uint32    { return uint32(uintptr(cptr_nox_xxx_bookClickSpell_45B1F0)) }

func g324_call_4BEDE0(p1, p2, p3, p4 *int2) {
	sub_4BEDE0(p1, p2, p3, p4, 19, 0.0, int32(uintptr(cptr_sub_45D7D0)), 0)
}

func g326_warcry_stun(pos *float2, a1 unsafe.Pointer) {
	nox_xxx_unitsGetInCircle_517F90(pos, 300.0, cptr_nox_xxx_warcryStunMonsters_539B90, a1)
}
func g327_units_in_circle_trap(pos *float2, r float32, owner int32) {
	nox_xxx_unitsGetInCircle_517F90(pos, r, cptr_nox_xxx_lightningSpellTrapEffect_530020, intPtr(owner))
}
func g327_units_in_circle_can(pos *float2, r float32, src int32) {
	nox_xxx_unitsGetInCircle_517F90(pos, r, cptr_nox_xxx_lightningCanAttackCheck_52FF10, intPtr(src))
}
func g327_call_damage(target *nox_object_t, src uint32, a3 uint32, dmg, dtype int32) {
	obj := target
	ccall.CallVoidUPtr5(unsafe.Pointer(obj.func_damage), uintptr(unsafe.Pointer(obj)), uintptr(src), uintptr(a3), uintptr(uint32(dmg)), uintptr(uint32(dtype)))
}
func g329_units_in_circle_plasma(pos *float2, r float32, src int32) {
	nox_xxx_unitsGetInCircle_517F90(pos, r, cptr_sub_531920, intPtr(src))
}
func g329_call_damage(target *nox_object_t, src uint32, a3 uint32, dmg, dtype int32) {
	g327_call_damage(target, src, a3, dmg, dtype)
}
func g330_units_in_circle_532040(pos *float2, r float32, ud int32) {
	nox_xxx_unitsGetInCircle_517F90(pos, r, cptr_sub_532040, intPtr(ud))
}
func g330_units_in_rect_532390(rect *float4, unit int32) {
	nox_xxx_getUnitsInRect_517C10(rect, cptr_sub_532390, intPtr(unit))
}
func g330_call_melee_cb(fn unsafe.Pointer, a1 int32) int32 {
	return int32(ccall.CallIntInt(fn, int(a1)))
}
func g331_call_collide(a1, a2 int32, a3 *float2) {
	fn := unsafe.Pointer((*nox_object_t)(intPtr(a1)).func_collide)
	var a ccall.Args
	a.U[0] = uintptr(uint32(a1))
	a.U[1] = uintptr(uint32(a2))
	a.P[2] = unsafe.Pointer(a3)
	ccall.Dispatch(fn, &a)
}

func g332_fn_538510() unsafe.Pointer { return cptr_sub_538510 }
func g332_fn_5386A0() unsafe.Pointer { return cptr_sub_5386A0 }
func g332_call_damage(target *nox_object_t, src, weap, dmg, dtype uint32) {
	obj := target
	ccall.CallVoidUPtr5(unsafe.Pointer(obj.func_damage), uintptr(unsafe.Pointer(obj)), uintptr(src), uintptr(weap), uintptr(dmg), uintptr(dtype))
}
func g334_fn_53BD10() unsafe.Pointer { return cptr_sub_53BD10 }
func g334_nullsub36_addr() uint32    { return uint32(uintptr(cptr_nullsub_36)) }
func g337_fn_540B60() unsafe.Pointer { return cptr_nox_xxx_unitIsMagicMissile_540B60 }
func g338_xfer_trigger() uint32      { return uint32(uintptr(cptr_nox_xxx_unitTriggerXfer_4F4E50)) }
func g338_xfer_monster() uint32      { return uint32(uintptr(cptr_nox_xxx_XFerMonster_528DB0)) }
func g338_xfer_hole() uint32         { return uint32(uintptr(cptr_nox_xxx_XFerHole_4F51D0)) }
func g338_xfer_mongen() uint32       { return uint32(uintptr(cptr_nox_xxx_XFerMonsterGen_4F7130)) }
func g338_call_death_cb(fn unsafe.Pointer, a1 *uint32) {
	ccall.CallVoidPtr(fn, unsafe.Pointer(a1))
}
func g340_fn_4FAB20() uint32         { return uint32(uintptr(cptr_nox_xxx_updatePlayerMonsterBot_4FAB20)) }
func g340_fn_4F8100() unsafe.Pointer { return cptr_nox_xxx_updatePlayer_4F8100 }
func g340_fn_4E8340() unsafe.Pointer { return cptr_nox_xxx_fnFindCloseDoors_4E8340 }
func g340_call_v5(fn uint32, a, b, c, d, e int32) {
	ccall.CallVoidInt5(intPtr(int32(fn)), int(a), int(b), int(c), int(d), int(e))
}
func g341_call_v5(fn uint32, a, b, c, d, e int32) {
	ccall.CallVoidInt5(intPtr(int32(fn)), int(a), int(b), int(c), int(d), int(e))
}
func g341_call_v1(fn uint32, a *uint32) {
	ccall.CallVoidPtr(intPtr(int32(fn)), unsafe.Pointer(a))
}
func g342_call_i5(fn uint32, a, b, c, d, e int32) int32 {
	return int32(ccall.CallIntInt5(intPtr(int32(fn)), int(a), int(b), int(c), int(d), int(e)))
}
func g342_call_v5(fn uint32, a, b, c, d, e int32) {
	ccall.CallVoidInt5(intPtr(int32(fn)), int(a), int(b), int(c), int(d), int(e))
}
func g343_call_i5(fn uint32, a, b, c, d, e int32) int32 {
	return int32(ccall.CallIntInt5(intPtr(int32(fn)), int(a), int(b), int(c), int(d), int(e)))
}
func g343_call_v4(fn uint32, a int32, b *uint32, c int32, d uint32) {
	var args ccall.Args
	args.U[0] = uintptr(uint32(a))
	args.P[1] = unsafe.Pointer(b)
	args.U[2] = uintptr(uint32(c))
	args.U[3] = uintptr(d)
	ccall.Dispatch(intPtr(int32(fn)), &args)
}
func g344_call_drop(fn uint32, a1 int32, a2 *uint32, a3 *float2) int32 {
	var args ccall.Args
	args.U[0] = uintptr(uint32(a1))
	args.P[1] = unsafe.Pointer(a2)
	args.P[2] = unsafe.Pointer(a3)
	return int32(ccall.Dispatch(intPtr(int32(fn)), &args).UPtr())
}
func g345_call_delete(fn uint32, unit int32) {
	ccall.CallVoidInt(intPtr(int32(fn)), int(unit))
}

func nox_call_objectType_parseCollide_go(fnc *[0]byte, arg1 *int8, arg2 unsafe.Pointer) int32 {
	return int32(ccall.CallIntPtr2(unsafe.Pointer(fnc), unsafe.Pointer(arg1), arg2))
}
func nox_call_objectType_parseDeath_go(fnc *[0]byte, arg1 *int8, arg2 unsafe.Pointer) int32 {
	return int32(ccall.CallIntPtr2(unsafe.Pointer(fnc), unsafe.Pointer(arg1), arg2))
}
func nox_call_objectType_parseUpdate_go(fnc *[0]byte, arg1 *int8, arg2 unsafe.Pointer) int32 {
	return int32(ccall.CallIntPtr2(unsafe.Pointer(fnc), unsafe.Pointer(arg1), arg2))
}
func nox_call_objectType_parseUse_go(fnc *[0]byte, arg1 *int8, arg2 unsafe.Pointer) int32 {
	return int32(ccall.CallIntPtr2(unsafe.Pointer(fnc), unsafe.Pointer(arg1), arg2))
}
func nox_call_objectType_new_go(fnc *[0]byte, arg1 *nox_object_t) {
	ccall.CallVoidPtr(unsafe.Pointer(fnc), unsafe.Pointer(arg1))
}
func go_nox_drawable_call_parse_func(fnc *[0]byte, a1 *nox_thing, a2 *nox_memfile, a3 unsafe.Pointer) bool {
	return ccall.CallIntPtr3(unsafe.Pointer(fnc), unsafe.Pointer(a1), unsafe.Pointer(a2), a3) != 0
}
func nox_spells_call_intint6_go(f *[0]byte, a1 int32, a2, a3, a4 *nox_object_t, a5 unsafe.Pointer, a6 int32) int32 {
	var a ccall.Args
	a.U[0] = uintptr(uint32(a1))
	a.P[1] = unsafe.Pointer(a2)
	a.P[2] = unsafe.Pointer(a3)
	a.P[3] = unsafe.Pointer(a4)
	a.P[4] = a5
	a.U[5] = uintptr(uint32(a6))
	return int32(ccall.Dispatch(unsafe.Pointer(f), &a).UPtr())
}
