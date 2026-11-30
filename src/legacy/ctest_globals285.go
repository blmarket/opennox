package legacy

/*
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include "defs.h"
#include "common/fs/nox_fs.h"
#include "server__script__file.h"
#include "server__system__trade.h"
#include "client__gui__guirank.h"

int nox_script_readWriteYyy_542380(FILE* f1, FILE* f2, int a3);
int nox_script_readWriteVvv_541E40(FILE* a1, FILE* a2, FILE* a3);
int nox_script_readWriteXxx_541A50(FILE* f1, FILE* f2, FILE* f3);
size_t nox_script_readWriteWww_5417C0(FILE* a1, FILE* a2, FILE* a3);

nox_trade_session_t* nox_xxx_createPlayerShopSession_50E8F0(int a1, int a2);
int sub_50F0F0(int a1, nox_trade_session_t* a2);
int sub_50F1A0(int a1, nox_trade_session_t* a2);
int sub_50FD60(nox_trade_item_t* a1, int a2);

extern unsigned int dword_5d4594_2489420;
extern unsigned int dword_5d4594_2489424;
extern unsigned int dword_5d4594_2489428;

extern uint32_t dword_5d4594_2386552;
extern uint32_t dword_5d4594_2386548;
extern uint32_t dword_5d4594_2386560;

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_8531A0_2572;
extern uint32_t dword_587000_145672;
extern uint32_t dword_5d4594_1090108;
extern uint32_t dword_5d4594_1090112;
extern uint32_t dword_587000_145668;
extern uint32_t dword_5d4594_1090040;
extern uint32_t dword_587000_145664;
extern uint32_t dword_5d4594_1090044;
extern uint32_t dword_5d4594_1090100;
extern unsigned int nox_player_netCode_85319C;
extern uint32_t dword_5d4594_1090120;
extern nox_window* dword_5d4594_1090048;

static void* ctest_malloc_285(int n) { return calloc(1, (size_t)n); }
static void ctest_free_285(void* p) { free(p); }
static FILE* ctest285_fopen_wb(const char* p) { return nox_fs_open_rw(p); }
static FILE* ctest285_fopen_rb(const char* p) { return nox_fs_open(p); }
static void ctest285_fclose(FILE* f) { if (f) nox_fs_close(f); }
*/
import "C"
import "unsafe"

// server__script__file.c
func ctest_nox_script_readWriteYyy_542380(f1, f2 unsafe.Pointer, a3 int32) int32 {
	return int32(C.nox_script_readWriteYyy_542380((*C.FILE)(f1), (*C.FILE)(f2), C.int(a3)))
}
func ctest_nox_script_readWriteWww_5417C0(a1, a2, a3 unsafe.Pointer) uint32 {
	return uint32(C.nox_script_readWriteWww_5417C0((*C.FILE)(a1), (*C.FILE)(a2), (*C.FILE)(a3)))
}
func ctest_sub_543110(path *C.char, a2 unsafe.Pointer) int32 {
	return int32(C.sub_543110(path, (*C.int)(a2)))
}

// server__system__trade.c
func ctest_sub_50FD60(a1 unsafe.Pointer, a2 int32) int32 {
	return int32(C.sub_50FD60((*C.nox_trade_item_t)(a1), C.int(a2)))
}
func ctest_nox_xxx_servShopStart_50EF10_trade(a1, a2 int32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_servShopStart_50EF10_trade(C.int(a1), C.int(a2)))
}
func ctest_nox_xxx_tradeP2PAddOffer2_50F820_trade(a1 unsafe.Pointer, a2 int32, a3 float32) int32 {
	return int32(C.nox_xxx_tradeP2PAddOffer2_50F820_trade((*C.nox_trade_session_t)(a1), C.int(a2), C.float(a3)))
}
func ctest_sub_5100C0_trade(a1 int32, a2 unsafe.Pointer, a3 int32) {
	C.sub_5100C0_trade(C.int(a1), (*C.nox_trade_session_t)(a2), C.int(a3))
}
func ctest_sub_510640_trade(a1 int32, a2 unsafe.Pointer, a3 int32, a4 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.sub_510640_trade(C.int(a1), (*C.nox_trade_session_t)(a2), C.int(a3), (*C.float)(a4)))
}
func ctest_sub_5109C0_trade(a1 unsafe.Pointer, a2 int32, a3 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.sub_5109C0_trade((*C.int)(a1), C.int(a2), (*C.uint32_t)(a3)))
}
func ctest_sub_510BE0_trade(a1 unsafe.Pointer, a2 int32, a3 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.sub_510BE0_trade((*C.int)(a1), C.int(a2), (*C.uint32_t)(a3)))
}

// client__gui__guirank.c
func ctest_nox_xxx_guiDrawRank_46E870() int32 {
	return int32(C.nox_xxx_guiDrawRank_46E870())
}
func ctest_sub_46F080(a1, a2 int32) int32 {
	return int32(C.sub_46F080(C.int(a1), C.int(a2)))
}
func ctest_sub_46FB50(a1 int32, a2 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.sub_46FB50(C.int(a1), (*C.uint8_t)(a2)))
}
func ctest_sub_46FC50() int8 {
	return int8(C.sub_46FC50())
}
func ctest_sub_46FD80() int32 {
	return int32(C.sub_46FD80())
}

// Helpers
func ctest285Malloc(n int) unsafe.Pointer       { return C.ctest_malloc_285(C.int(n)) }
func ctest285Free(p unsafe.Pointer)             { C.ctest_free_285(p) }
func ctest285FopenWB(p *C.char) unsafe.Pointer  { return unsafe.Pointer(C.ctest285_fopen_wb(p)) }
func ctest285FopenRB(p *C.char) unsafe.Pointer  { return unsafe.Pointer(C.ctest285_fopen_rb(p)) }
func ctest285Fclose(f unsafe.Pointer)           { C.ctest285_fclose((*C.FILE)(f)) }
func ctest285SetScriptOffs(a, b, c uint32) {
	C.dword_5d4594_2489420 = C.uint(a)
	C.dword_5d4594_2489424 = C.uint(b)
	C.dword_5d4594_2489428 = C.uint(c)
}
func ctest285GetScriptOffs() (uint32, uint32, uint32) {
	return uint32(C.dword_5d4594_2489420), uint32(C.dword_5d4594_2489424), uint32(C.dword_5d4594_2489428)
}
func ctest285GetRankState() (uint32, uint32, uint32, uint32, uint32, uint32, uint32) {
	return uint32(uintptr(unsafe.Pointer(C.dword_5d4594_1090048))),
		uint32(C.dword_5d4594_1090040),
		uint32(C.dword_5d4594_1090044),
		uint32(C.dword_587000_145664),
		uint32(C.dword_587000_145668),
		uint32(C.dword_5d4594_1090120),
		uint32(C.dword_587000_145672)
}
func ctest285SetRankGlobals(m120, f664, f668, nc, p2576 uint32) {
	C.dword_5d4594_1090120 = C.uint32_t(m120)
	C.dword_587000_145664 = C.uint32_t(f664)
	C.dword_587000_145668 = C.uint32_t(f668)
	C.nox_player_netCode_85319C = C.uint32_t(nc)
	C.dword_8531A0_2576 = C.uint32_t(p2576)
}
func ctest285SetTradeGlobals(g48, g52, g60 uint32) {
	C.dword_5d4594_2386548 = C.uint32_t(g48)
	C.dword_5d4594_2386552 = C.uint32_t(g52)
	C.dword_5d4594_2386560 = C.uint32_t(g60)
}
