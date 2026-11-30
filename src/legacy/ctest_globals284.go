package legacy

/*
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include "defs.h"
#include "GAME1_3.h"
#include "client__gui__guibook.h"
#include "client__draw__lightning.h"
#include "client/audio/ail/compat_mss.h"

void sub_43EDB0(HSAMPLE a1);
int nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(int a1, unsigned char* data, int dsz, nox_playerInfo* v8p, nox_object_t* unitp, void* v10p);
int nox_xxx_drawLightningStep_4BB070(int a1, int a2);
int nox_xxx_lightningProc2_4BAE60(int2* a1, int2* a2, int a3, short* a4, int a5, int a6, int a7);

extern uint32_t dword_5d4594_816412;
extern uint32_t dword_5d4594_825736;
extern uint32_t dword_5d4594_826028;
extern uint32_t dword_5d4594_826032;
extern nox_window* nox_wnd_quitMenu_825760;
extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_black_2650656;
extern int nox_win_width;
extern int nox_win_height;

extern uint32_t dword_5d4594_1046852;
extern uint32_t dword_5d4594_1046652;
extern uint32_t dword_5d4594_1047524;
extern uint32_t dword_5d4594_1046944;
extern uint32_t dword_5d4594_1046648;
extern uint32_t dword_5d4594_1046640;
extern uint32_t dword_8531A0_2576;
extern float2 obj_5d4594_1046620;
extern uint32_t dword_5d4594_1046932;
extern uint32_t dword_5d4594_1046948;
extern uint32_t dword_5d4594_1046636;
extern uint32_t dword_5d4594_1046928;
extern uint32_t dword_5d4594_1047512;
extern uint32_t dword_5d4594_1046656;
extern uint32_t dword_5d4594_1046924;
extern uint32_t dword_5d4594_1047520;
extern uint32_t nox_xxx_aNox_cfg_0_587000_132132;
extern uint32_t dword_5d4594_1046936;
extern uint32_t dword_5d4594_1046872;
extern uint32_t dword_5d4594_1047516;
extern uint32_t dword_5d4594_1046868;

extern uint32_t dword_5d4594_1316452;
extern uint32_t dword_5d4594_1316448;
extern uint32_t dword_5d4594_1316456;
extern uint32_t nox_xxx_lightningSteps_587000_178216;
extern uint32_t dword_5d4594_1316484;
extern uint32_t dword_5d4594_1316472;
extern uint32_t dword_5d4594_1316436;
extern uint32_t dword_5d4594_1316476;
extern uint32_t dword_5d4594_1316492;

static int ctest284_motd_calls = 0;
static uint32_t ctest284_motd_hash = 0;
static int ctest284_motd_proc(int w, int msg, int a3, int a4) {
	ctest284_motd_calls++;
	ctest284_motd_hash = ctest284_motd_hash * 33 + (uint32_t)msg + (uint32_t)a4;
	if (msg == 16397 && a3) {
		uint16_t* s = (uint16_t*)(uintptr_t)a3;
		for (int i = 0; s[i] && i < 64; i++) {
			ctest284_motd_hash = ctest284_motd_hash * 33 + s[i];
		}
	}
	return 1;
}
static void ctest284_set_wnd_proc94(void* w) {
	*(void**)((char*)w + 148) = (void*)ctest284_motd_proc;
}
static void ctest284_reset_motd(void) {
	ctest284_motd_calls = 0;
	ctest284_motd_hash = 0;
}
static int ctest284_get_motd_calls(void) { return ctest284_motd_calls; }
static uint32_t ctest284_get_motd_hash(void) { return ctest284_motd_hash; }

static int ctest284_collide_calls = 0;
static void ctest284_collide_fn(int a, int b, uint32_t c) {
	ctest284_collide_calls += 1 + (a != 0) + (b != 0) + (int)c;
}
static void ctest284_set_collide_fn(void* obj) {
	*(void**)((char*)obj + 696) = (void*)ctest284_collide_fn;
}
static int ctest284_get_collide_calls(void) { return ctest284_collide_calls; }

static void* ctest_malloc_284(int n) {
	return calloc(1, (size_t)n);
}
static void ctest_free_284(void* p) {
	free(p);
}
*/
import "C"
import "unsafe"

// GAME1_3.c wrappers
func ctest_nox_client_xxx_switchChatMap_43B510() {
	C.nox_client_xxx_switchChatMap_43B510()
}
func ctest_sub_43BC10(a1 unsafe.Pointer, a2 uint8) unsafe.Pointer {
	return unsafe.Pointer(C.sub_43BC10((*C.wchar2_t)(a1), C.uchar(a2)))
}
func ctest_nox_sprintAddrPort_43BC80(addr *C.char, port uint16, dst *C.char) int32 {
	return int32(C.nox_sprintAddrPort_43BC80(addr, C.ushort(port), dst))
}
func ctest_nox_xxx_gui_43E1A0(a1 int32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_gui_43E1A0(C.int(a1)))
}
func ctest_sub_43EDB0(a1 unsafe.Pointer) {
	C.sub_43EDB0(C.HSAMPLE(a1))
}
func ctest_sub_43EE00(a1 unsafe.Pointer) int32 {
	return int32(C.sub_43EE00(a1))
}
func ctest_sub_4417E0(a1 unsafe.Pointer, a2 *C.char) {
	C.sub_4417E0((*C.wchar2_t)(a1), a2)
}
func ctest_nox_xxx_drawMessageLines_445530() int32 {
	return int32(C.nox_xxx_drawMessageLines_445530())
}
func ctest_nox_xxx_quitDialogYes_445B20() {
	C.nox_xxx_quitDialogYes_445B20()
}
func ctest_sub_445C20() {
	C.sub_445C20()
}
func ctest_sub_4466C0(a1, a2, a3, a4 int32) int32 {
	return int32(C.sub_4466C0(C.int(a1), C.int(a2), C.int(a3), C.int(a4)))
}
func ctest_nox_xxx_motdAddSomeTextMB_446730(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_motdAddSomeTextMB_446730((*C.uint8_t)(a1)))
}
func ctest_nox_xxx_motd_4467F0() {
	C.nox_xxx_motd_4467F0()
}

// server__network__sdecode.c wrapper
func ctest_nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(a1 int32, data unsafe.Pointer, dsz int32, v8p, unitp, v10p unsafe.Pointer) int32 {
	return int32(C.nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(
		C.int(a1), (*C.uchar)(data), C.int(dsz), (*C.nox_playerInfo)(v8p), (*C.nox_object_t)(unitp), v10p,
	))
}

// client__gui__guibook.c wrappers
func ctest_nox_xxx_bookShowMB_45AD70(a1 int32) {
	C.nox_xxx_bookShowMB_45AD70(C.int(a1))
}
func ctest_nox_xxx_bookDrawList_45BD40(a1 int32) int32 {
	return int32(C.nox_xxx_bookDrawList_45BD40(C.int(a1)))
}
func ctest_nox_xxx_book_45CF00(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_book_45CF00((*C.uint32_t)(a1)))
}
func ctest_nox_xxx_bookDrawFn_45C7D0(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_bookDrawFn_45C7D0((*C.uint32_t)(a1)))
}
func ctest_sub_45D870() {
	C.sub_45D870()
}

// client__draw__lightning.c wrappers
func ctest_nox_xxx_drawLightningStep_4BB070(a1, a2 int32) int32 {
	return int32(C.nox_xxx_drawLightningStep_4BB070(C.int(a1), C.int(a2)))
}
func ctest_nox_xxx_lightningProc2_4BAE60(a1, a2 unsafe.Pointer, a3 int32, a4 unsafe.Pointer, a5, a6, a7 int32) int32 {
	return int32(C.nox_xxx_lightningProc2_4BAE60((*C.int2)(a1), (*C.int2)(a2), C.int(a3), (*C.short)(a4), C.int(a5), C.int(a6), C.int(a7)))
}
func ctest_nox_thing_lightning_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_lightning_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}
func ctest_nox_thing_chain_lightning_bolt_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_chain_lightning_bolt_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}
func ctest_nox_thing_energy_bolt_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_energy_bolt_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}
func ctest_nox_thing_green_bolt_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_green_bolt_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

// Helpers
func ctest284Malloc(n int) unsafe.Pointer        { return C.ctest_malloc_284(C.int(n)) }
func ctest284Free(p unsafe.Pointer)              { C.ctest_free_284(p) }
func ctest284SetWndProc94(w unsafe.Pointer)      { C.ctest284_set_wnd_proc94(w) }
func ctest284ResetMotd()                         { C.ctest284_reset_motd() }
func ctest284GetMotdCalls() int32                { return int32(C.ctest284_get_motd_calls()) }
func ctest284GetMotdHash() uint32                { return uint32(C.ctest284_get_motd_hash()) }
func ctest284SetCollideFn(obj unsafe.Pointer)    { C.ctest284_set_collide_fn(obj) }
func ctest284GetCollideCalls() int32             { return int32(C.ctest284_get_collide_calls()) }
func ctest284GetDword816412() uint32             { return uint32(C.dword_5d4594_816412) }
func ctest284SetDword816412(v uint32)            { C.dword_5d4594_816412 = C.uint32_t(v) }
func ctest284GetDword825736() uint32             { return uint32(C.dword_5d4594_825736) }
func ctest284SetDword825736(v uint32)            { C.dword_5d4594_825736 = C.uint32_t(v) }
func ctest284GetDword826028() uint32             { return uint32(C.dword_5d4594_826028) }
func ctest284SetDword826028(v uint32)            { C.dword_5d4594_826028 = C.uint32_t(v) }
func ctest284GetDword826032() uint32             { return uint32(C.dword_5d4594_826032) }
func ctest284SetDword826032(v uint32)            { C.dword_5d4594_826032 = C.uint32_t(v) }
func ctest284GetQuitMenu() unsafe.Pointer        { return unsafe.Pointer(C.nox_wnd_quitMenu_825760) }
func ctest284SetQuitMenu(p unsafe.Pointer)       { C.nox_wnd_quitMenu_825760 = (*C.nox_window)(p) }
func ctest284GetWinSize() (int32, int32)         { return int32(C.nox_win_width), int32(C.nox_win_height) }
func ctest284SetWinSize(w, h int32)              { C.nox_win_width = C.int(w); C.nox_win_height = C.int(h) }
func ctest284SetColors(w, b uint32)              { C.nox_color_white_2523948 = C.uint32_t(w); C.nox_color_black_2650656 = C.uint32_t(b) }
func ctest284GetDword8531A0_2576() uint32        { return uint32(C.dword_8531A0_2576) }
func ctest284SetDword8531A0_2576(v uint32)       { C.dword_8531A0_2576 = C.uint32_t(v) }
func ctest284SetBookGlobals(
	cfg, mode, page, idx, w944, w948, w924, w928, b872, b7512, b7516, b7520, b7524, b6652, b6648, b6852 uint32,
	f6636, f6640, v0, v4 float32,
) {
	C.nox_xxx_aNox_cfg_0_587000_132132 = C.uint32_t(cfg)
	C.dword_5d4594_1046868 = C.uint32_t(mode)
	C.dword_5d4594_1046936 = C.uint32_t(page)
	C.dword_5d4594_1046932 = C.uint32_t(idx)
	C.dword_5d4594_1046944 = C.uint32_t(w944)
	C.dword_5d4594_1046948 = C.uint32_t(w948)
	C.dword_5d4594_1046924 = C.uint32_t(w924)
	C.dword_5d4594_1046928 = C.uint32_t(w928)
	C.dword_5d4594_1046872 = C.uint32_t(b872)
	C.dword_5d4594_1047512 = C.uint32_t(b7512)
	C.dword_5d4594_1047516 = C.uint32_t(b7516)
	C.dword_5d4594_1047520 = C.uint32_t(b7520)
	C.dword_5d4594_1047524 = C.uint32_t(b7524)
	C.dword_5d4594_1046652 = C.uint32_t(b6652)
	C.dword_5d4594_1046648 = C.uint32_t(b6648)
	C.dword_5d4594_1046852 = C.uint32_t(b6852)
	*(*float32)(unsafe.Pointer(&C.dword_5d4594_1046636)) = f6636
	*(*float32)(unsafe.Pointer(&C.dword_5d4594_1046640)) = f6640
	C.obj_5d4594_1046620.field_0 = C.float(v0)
	C.obj_5d4594_1046620.field_4 = C.float(v4)
}
func ctest284GetBookState() (uint32, uint32, float32, float32, float32, float32) {
	return uint32(C.dword_5d4594_1046656), uint32(C.dword_5d4594_1046648),
		*(*float32)(unsafe.Pointer(&C.dword_5d4594_1046636)),
		*(*float32)(unsafe.Pointer(&C.dword_5d4594_1046640)),
		float32(C.obj_5d4594_1046620.field_0),
		float32(C.obj_5d4594_1046620.field_4)
}
func ctest284SetLightningGlobals(steps, d448, d476, d492, d452, d456, d436, d472, d484 uint32) {
	C.nox_xxx_lightningSteps_587000_178216 = C.uint32_t(steps)
	C.dword_5d4594_1316448 = C.uint32_t(d448)
	C.dword_5d4594_1316476 = C.uint32_t(d476)
	C.dword_5d4594_1316492 = C.uint32_t(d492)
	C.dword_5d4594_1316452 = C.uint32_t(d452)
	C.dword_5d4594_1316456 = C.uint32_t(d456)
	C.dword_5d4594_1316436 = C.uint32_t(d436)
	C.dword_5d4594_1316472 = C.uint32_t(d472)
	C.dword_5d4594_1316484 = C.uint32_t(d484)
}
func ctest284GetLightningState() (uint32, uint32, uint32, uint32, uint32) {
	return uint32(C.dword_5d4594_1316448), uint32(C.dword_5d4594_1316476),
		uint32(C.dword_5d4594_1316492), uint32(C.dword_5d4594_1316472),
		uint32(C.dword_5d4594_1316436)
}
