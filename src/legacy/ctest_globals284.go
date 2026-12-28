package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

var (
	ctest284_motd_calls int32
	ctest284_motd_hash  uint32
	ctest284_motd_proc  = ccall.Register("ctest284_motd_proc", func(a *ccall.Args) ccall.Ret {
		msg := a.Int32(1)
		a3 := a.Ptr(2)
		a4 := a.Uint32(3)
		ctest284_motd_calls++
		ctest284_motd_hash = ctest284_motd_hash*33 + uint32(msg) + a4
		if msg == 16397 && a3 != nil {
			s := unsafe.Slice((*uint16)(a3), 64)
			for i := 0; i < 64 && s[i] != 0; i++ {
				ctest284_motd_hash = ctest284_motd_hash*33 + uint32(s[i])
			}
		}
		return ccall.RetInt32(1)
	})

	ctest284_collide_calls int32
	ctest284_collide_fn    = ccall.Register("ctest284_collide_fn", func(a *ccall.Args) ccall.Ret {
		add := int32(1)
		if a.Int32(0) != 0 {
			add++
		}
		if a.Int32(1) != 0 {
			add++
		}
		add += int32(a.Uint32(2))
		ctest284_collide_calls += add
		return ccall.RetVoid()
	})
)

// GAME1_3.c wrappers
func ctest_nox_client_xxx_switchChatMap_43B510() {
	nox_client_xxx_switchChatMap_43B510()
}
func ctest_sub_43BC10(a1 unsafe.Pointer, a2 uint8) unsafe.Pointer {
	return unsafe.Pointer(sub_43BC10((*uint16)(a1), a2))
}
func ctest_nox_sprintAddrPort_43BC80(addr *int8, port uint16, dst *int8) int32 {
	return nox_sprintAddrPort_43BC80(addr, port, dst)
}
func ctest_nox_xxx_gui_43E1A0(a1 int32) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_gui_43E1A0(a1))
}
func ctest_sub_43EDB0(a1 unsafe.Pointer) {
	sub_43EDB0(HSAMPLE(a1))
}
func ctest_sub_43EE00(a1 unsafe.Pointer) int32 {
	return sub_43EE00(a1)
}
func ctest_sub_4417E0(a1 unsafe.Pointer, a2 *int8) {
	sub_4417E0((*uint16)(a1), a2)
}
func ctest_nox_xxx_drawMessageLines_445530() int32 {
	return nox_xxx_drawMessageLines_445530()
}
func ctest_nox_xxx_quitDialogYes_445B20() {
	nox_xxx_quitDialogYes_445B20()
}
func ctest_sub_445C20() {
	sub_445C20()
}
func ctest_sub_4466C0(a1, a2, a3, a4 int32) int32 {
	return sub_4466C0(a1, a2, a3, a4)
}
func ctest_nox_xxx_motdAddSomeTextMB_446730(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_motdAddSomeTextMB_446730((*uint8)(a1)))
}
func ctest_nox_xxx_motd_4467F0() {
	nox_xxx_motd_4467F0()
}

// server__network__sdecode.c wrapper
func ctest_nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(a1 int32, data unsafe.Pointer, dsz int32, v8p, unitp, v10p unsafe.Pointer) int32 {
	return nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(
		a1, (*uint8)(data), dsz, (*nox_playerInfo)(v8p), (*nox_object_t)(unitp), v10p,
	)
}

// client__gui__guibook.c wrappers
func ctest_nox_xxx_bookShowMB_45AD70(a1 int32) {
	nox_xxx_bookShowMB_45AD70(a1)
}
func ctest_nox_xxx_bookDrawList_45BD40(a1 int32) int32 {
	return nox_xxx_bookDrawList_45BD40(a1)
}
func ctest_nox_xxx_book_45CF00(a1 unsafe.Pointer) int32 {
	return nox_xxx_book_45CF00((*uint32)(a1))
}
func ctest_nox_xxx_bookDrawFn_45C7D0(a1 unsafe.Pointer) int32 {
	return nox_xxx_bookDrawFn_45C7D0((*uint32)(a1))
}
func ctest_sub_45D870() {
	sub_45D870()
}

// client__draw__lightning.c wrappers
func ctest_nox_xxx_drawLightningStep_4BB070(a1, a2 int32) int32 {
	return nox_xxx_drawLightningStep_4BB070(a1, a2)
}
func ctest_nox_xxx_lightningProc2_4BAE60(a1, a2 unsafe.Pointer, a3 int32, a4 unsafe.Pointer, a5, a6, a7 int32) int32 {
	return nox_xxx_lightningProc2_4BAE60((*int2)(a1), (*int2)(a2), a3, (*int16)(a4), a5, a6, a7)
}
func ctest_nox_thing_lightning_draw(a1, dr unsafe.Pointer) int32 {
	return nox_thing_lightning_draw((*int32)(a1), (*nox_drawable)(dr))
}
func ctest_nox_thing_chain_lightning_bolt_draw(a1, dr unsafe.Pointer) int32 {
	return nox_thing_chain_lightning_bolt_draw((*int32)(a1), (*nox_drawable)(dr))
}
func ctest_nox_thing_energy_bolt_draw(a1, dr unsafe.Pointer) int32 {
	return nox_thing_energy_bolt_draw((*int32)(a1), (*nox_drawable)(dr))
}
func ctest_nox_thing_green_bolt_draw(a1, dr unsafe.Pointer) int32 {
	return nox_thing_green_bolt_draw((*int32)(a1), (*nox_drawable)(dr))
}

// Helpers
func ctest284Malloc(n int) unsafe.Pointer { return alloc.AllocPinned(1, uintptr(n)) }
func ctest284Free(p unsafe.Pointer)       { alloc.FreePinned(p) }
func ctest284SetWndProc94(w unsafe.Pointer) {
	*(*unsafe.Pointer)(unsafe.Add(w, 148)) = ctest284_motd_proc
}
func ctest284ResetMotd() {
	ctest284_motd_calls = 0
	ctest284_motd_hash = 0
}
func ctest284GetMotdCalls() int32 { return ctest284_motd_calls }
func ctest284GetMotdHash() uint32 { return ctest284_motd_hash }
func ctest284SetCollideFn(obj unsafe.Pointer) {
	*(*unsafe.Pointer)(unsafe.Add(obj, 696)) = ctest284_collide_fn
}
func ctest284GetCollideCalls() int32       { return ctest284_collide_calls }
func ctest284GetDword816412() uint32       { return dword_5d4594_816412 }
func ctest284SetDword816412(v uint32)      { dword_5d4594_816412 = v }
func ctest284GetDword825736() uint32       { return dword_5d4594_825736 }
func ctest284SetDword825736(v uint32)      { dword_5d4594_825736 = v }
func ctest284GetDword826028() uint32       { return dword_5d4594_826028 }
func ctest284SetDword826028(v uint32)      { dword_5d4594_826028 = v }
func ctest284GetDword826032() uint32       { return dword_5d4594_826032 }
func ctest284SetDword826032(v uint32)      { dword_5d4594_826032 = v }
func ctest284GetQuitMenu() unsafe.Pointer  { return unsafe.Pointer(nox_wnd_quitMenu_825760) }
func ctest284SetQuitMenu(p unsafe.Pointer) { nox_wnd_quitMenu_825760 = (*nox_window)(p) }
func ctest284GetWinSize() (int32, int32)   { return nox_win_width, nox_win_height }
func ctest284SetWinSize(w, h int32)        { nox_win_width = w; nox_win_height = h }
func ctest284SetColors(w, b uint32)        { nox_color_white_2523948 = w; nox_color_black_2650656 = b }
func ctest284GetDword8531A0_2576() uint32  { return dword_8531A0_2576 }
func ctest284SetDword8531A0_2576(v uint32) { dword_8531A0_2576 = v }
func ctest284SetBookGlobals(
	cfg, mode, page, idx, w944, w948, w924, w928, b872, b7512, b7516, b7520, b7524, b6652, b6648, b6852 uint32,
	f6636, f6640, v0, v4 float32,
) {
	nox_xxx_aNox_cfg_0_587000_132132 = cfg
	dword_5d4594_1046868 = mode
	dword_5d4594_1046936 = page
	dword_5d4594_1046932 = idx
	dword_5d4594_1046944 = w944
	dword_5d4594_1046948 = w948
	dword_5d4594_1046924 = w924
	dword_5d4594_1046928 = w928
	dword_5d4594_1046872 = b872
	dword_5d4594_1047512 = b7512
	dword_5d4594_1047516 = b7516
	dword_5d4594_1047520 = b7520
	dword_5d4594_1047524 = b7524
	dword_5d4594_1046652 = b6652
	dword_5d4594_1046648 = b6648
	dword_5d4594_1046852 = b6852
	*(*float32)(unsafe.Pointer(&dword_5d4594_1046636)) = f6636
	*(*float32)(unsafe.Pointer(&dword_5d4594_1046640)) = f6640
	obj_5d4594_1046620.field_0 = v0
	obj_5d4594_1046620.field_4 = v4
}
func ctest284GetBookState() (uint32, uint32, float32, float32, float32, float32) {
	return dword_5d4594_1046656, dword_5d4594_1046648,
		*(*float32)(unsafe.Pointer(&dword_5d4594_1046636)),
		*(*float32)(unsafe.Pointer(&dword_5d4594_1046640)),
		obj_5d4594_1046620.field_0,
		obj_5d4594_1046620.field_4
}
func ctest284SetLightningGlobals(steps, d448, d476, d492, d452, d456, d436, d472, d484 uint32) {
	nox_xxx_lightningSteps_587000_178216 = steps
	dword_5d4594_1316448 = d448
	dword_5d4594_1316476 = d476
	dword_5d4594_1316492 = d492
	dword_5d4594_1316452 = d452
	dword_5d4594_1316456 = d456
	dword_5d4594_1316436 = d436
	dword_5d4594_1316472 = d472
	dword_5d4594_1316484 = d484
}
func ctest284GetLightningState() (uint32, uint32, uint32, uint32, uint32) {
	return dword_5d4594_1316448, dword_5d4594_1316476,
		dword_5d4594_1316492, dword_5d4594_1316472,
		dword_5d4594_1316436
}
