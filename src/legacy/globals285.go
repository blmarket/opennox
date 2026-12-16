package legacy

/*
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_3.h"
#include "client__gui__gadgets__listbox.h"
#include "client__gui__guirank.h"
#include "common/fs/nox_fs.h"
#include "common__strman.h"
#include "server__dbase__objdb.h"
#include "server__script__builtin.h"
#include "server__script__file.h"
#include "server__system__trade.h"

extern uint32_t dword_5d4594_3835312;
extern unsigned int dword_5d4594_2489420;
extern unsigned int dword_5d4594_2489424;
extern unsigned int dword_5d4594_2489428;

extern uint32_t dword_5d4594_2386552;
extern uint32_t dword_5d4594_2386548;
extern uint32_t dword_5d4594_2386560;
extern void* nox_alloc_tradeItems_2386496;

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_8531A0_2572;
extern uint32_t dword_587000_145672;
extern uint32_t dword_5d4594_1090108;
extern uint32_t dword_5d4594_1090112;
extern uint32_t dword_587000_145668;
extern uint32_t dword_5d4594_1090040;
extern uint32_t dword_587000_145664;
extern uint32_t dword_5d4594_1090044;
extern nox_window* dword_5d4594_1090100;
extern unsigned int nox_player_netCode_85319C;
extern uint32_t dword_5d4594_1090120;
extern int nox_win_width;
extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_yellow_2589772;
extern nox_window* dword_5d4594_1090048;

static void nox_go_call_pickup_285(uint32_t fn, int a1, uint32_t* a2, int a3, int a4) {
	((void (*)(int, uint32_t*, int, int))(uintptr_t)fn)(a1, a2, a3, a4);
}
static int nox_go_window_call_94_285(int w, int a2, int a3, int a4) {
	return nox_window_call_field_94(w, a2, a3, a4);
}
static void nox_go_set_rank_funcs_285(nox_window* w) {
	nox_window_set_all_funcs(w, (void*)sub_46F060, (void*)sub_46F080, 0);
}
static void nox_go_set_rank_proc_285(int w) {
	nox_xxx_wndSetProc_46B2C0(w, (int (*)(int, int, int, int))nox_xxx_Proc_46F070);
}
static int nox_go_fs_fseek_cur_285(FILE* f, long off) {
	return nox_fs_fseek_cur(f, off);
}
static int nox_go_fs_fseek_start_285(FILE* f, long off) {
	return nox_fs_fseek_start(f, off);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func rd285U8(base, off uintptr) uint8   { return *(*uint8)(unsafe.Pointer(base + off)) }
func rd285U16(base, off uintptr) uint16 { return *(*uint16)(unsafe.Pointer(base + off)) }
func rd285U32(base, off uintptr) uint32 { return *(*uint32)(unsafe.Pointer(base + off)) }
func wr285U8(base, off uintptr, v uint8) {
	*(*uint8)(unsafe.Pointer(base + off)) = v
}
func wr285U16(base, off uintptr, v uint16) {
	*(*uint16)(unsafe.Pointer(base + off)) = v
}
func wr285U32(base, off uintptr, v uint32) {
	*(*uint32)(unsafe.Pointer(base + off)) = v
}

func loadStr285(key, file string, line int) *C.wchar2_t {
	ck, freeK := alloc.CString(key)
	defer freeK()
	cf, freeF := alloc.CString(file)
	defer freeF()
	return C.nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(ck)), nil, (*C.char)(unsafe.Pointer(cf)), C.int(line))
}

// ============================================================
// server__script__file.c
// ============================================================

//export nox_script_readWriteYyy_542380
func nox_script_readWriteYyy_542380(f1, f2 *C.FILE, a3 C.int) C.int {
	var a2Buf C.int
	for {
		result := C.nox_script_readInt_542B70(f1)
		switch uint32(result) {
		case 0, 1, 2:
			v6 := C.nox_script_readInt_542B70(f1)
			v7 := C.nox_script_readInt_542B70(f1)
			if v6 != 0 && a3 != 0 && v7 >= 4 {
				v7 = C.int(uint32(v7) + uint32(C.dword_5d4594_2489420) - 4)
			}
			C.nox_script_writeInt_542BB0(result, f2)
			C.nox_script_writeInt_542BB0(v6, f2)
			C.nox_script_writeInt_542BB0(v7, f2)
		case 3:
			v8 := C.nox_script_readInt_542B70(f1)
			v9 := int8(C.nox_script_readInt_542B70(f1))
			if v8 != 0 && a3 != 0 {
				v9 += int8(C.dword_5d4594_2489424)
			}
			C.nox_script_writeInt_542BB0(3, f2)
			C.nox_script_writeInt_542BB0(v8, f2)
			C.nox_script_writeInt_542BB0(C.int(v9), f2)
		case 4:
			v10 := int8(C.nox_script_readInt_542B70(f1))
			C.nox_script_writeInt_542BB0(4, f2)
			C.nox_script_writeInt_542BB0(C.int(v10), f2)
		case 5:
			v16 := C.float(C.nox_script_readFloat_542B90(f1))
			C.nox_script_writeInt_542BB0(5, f2)
			C.nox_script_writeFloat_542BD0(v16, f2)
		case 6:
			v11 := int8(C.nox_script_readInt_542B70(f1))
			if a3 != 0 {
				v11 += int8(C.dword_5d4594_2489424)
			}
			C.nox_script_writeInt_542BB0(6, f2)
			C.nox_script_writeInt_542BB0(C.int(v11), f2)
		case 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18,
			22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39,
			40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57,
			58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 71, 73:
			C.nox_script_writeInt_542BB0(result, f2)
		case 19, 20, 21:
			C.nox_script_writeInt_542BB0(result, f2)
			v12 := int8(C.nox_script_readInt_542B70(f1))
			C.nox_script_writeInt_542BB0(C.int(v12), f2)
		case 0x45:
			v13 := C.nox_script_readInt_542B70(f1)
			if a3 != 0 {
				if bool(C.nox_script_shouldReadMoreXxx(v13)) {
					a2Buf = 0
					C.nox_go_fs_fseek_cur_285(f2, -4)
					C.nox_fs_fread(f2, unsafe.Pointer(&a2Buf), 4)
					C.nox_go_fs_fseek_cur_285(f2, -4)
					a2Buf = C.int(uint32(a2Buf) + uint32(C.dword_5d4594_2489428) - 2)
					C.nox_fs_fwrite(f2, unsafe.Pointer(&a2Buf), 4)
					if bool(C.nox_script_shouldReadEvenMoreXxx(v13)) {
						C.nox_go_fs_fseek_cur_285(f2, -12)
						C.nox_fs_fread(f2, unsafe.Pointer(&a2Buf), 4)
						C.nox_go_fs_fseek_cur_285(f2, -4)
						a2Buf = C.int(uint32(a2Buf) + uint32(C.dword_5d4594_2489428) - 2)
						C.nox_fs_fwrite(f2, unsafe.Pointer(&a2Buf), 4)
						C.nox_go_fs_fseek_cur_285(f2, 8)
					}
				}
			}
			C.nox_script_writeInt_542BB0(69, f2)
			C.nox_script_writeInt_542BB0(v13, f2)
		case 0x46:
			v15 := C.nox_script_readInt_542B70(f1)
			if a3 != 0 {
				v15 = C.int(uint32(v15) + uint32(C.dword_5d4594_2489428) - 2)
			}
			C.nox_script_writeInt_542BB0(70, f2)
			C.nox_script_writeInt_542BB0(v15, f2)
		case 0x48:
			return C.nox_script_writeInt_542BB0(72, f2)
		default:
			return result
		}
	}
}

//export nox_script_readWriteVvv_541E40
func nox_script_readWriteVvv_541E40(a1, a2, a3 *C.FILE) C.int {
	buf, freeBuf := alloc.New([4096]byte{})
	defer freeBuf()
	var v4 C.int = 4
	var v5, v7, v8, v9, v10, v11, v12, v13, v14, v15, v16 C.int

	C.nox_fs_fread(a1, unsafe.Pointer(&buf[0]), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&buf[0]), 4)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&buf[0]), 4)
	C.nox_fs_fread(a1, unsafe.Pointer(&v4), 4)
	C.nox_fs_fread(a1, unsafe.Pointer(&buf[0]), v4)
	C.nox_fs_fread(a2, unsafe.Pointer(&v4), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&buf[0]), v4)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&v4), 4)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&buf[0]), v4)
	C.nox_fs_fread(a1, unsafe.Pointer(&v9), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&v9), 4)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&v9), 4)
	C.nox_fs_fread(a1, unsafe.Pointer(&v8), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&v8), 4)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&v8), 4)
	v4 = 4
	C.nox_fs_fread(a1, unsafe.Pointer(&buf[0]), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&buf[0]), v4)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&buf[0]), v4)
	C.nox_fs_fread(a1, unsafe.Pointer(&v7), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&v11), 4)
	v12 = v7 + v11
	C.nox_fs_fwrite(a3, unsafe.Pointer(&v12), 4)
	C.nox_fs_fread(a1, unsafe.Pointer(&v10), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&v10), 4)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&v10), 4)
	v4 = 4
	C.nox_fs_fread(a1, unsafe.Pointer(&buf[0]), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&buf[0]), v4)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&buf[0]), v4)
	C.nox_fs_fread(a1, unsafe.Pointer(&v13), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&v14), 4)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&v13), 4)
	C.nox_fs_fread(a1, unsafe.Pointer(&v15), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&v15), 4)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&v15), 4)
	v4 = 4
	C.nox_fs_fread(a1, unsafe.Pointer(&buf[0]), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&buf[0]), v4)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&buf[0]), v4)
	C.nox_fs_fread(a1, unsafe.Pointer(&v4), 4)
	C.nox_fs_fread(a1, unsafe.Pointer(&buf[0]), v4)
	C.nox_fs_fread(a2, unsafe.Pointer(&v4), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&buf[0]), v4)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&v4), 4)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&buf[0]), v4)
	C.nox_fs_fread(a1, unsafe.Pointer(&v9), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&v9), 4)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&v9), 4)
	C.nox_fs_fread(a1, unsafe.Pointer(&v8), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&v8), 4)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&v8), 4)
	v4 = 4
	C.nox_fs_fread(a1, unsafe.Pointer(&buf[0]), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&buf[0]), v4)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&buf[0]), v4)
	C.nox_fs_fread(a1, unsafe.Pointer(&v7), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&v11), 4)
	C.dword_5d4594_2489420 = C.uint(v7)
	v12 = v11 + v7 - 4
	C.nox_fs_fwrite(a3, unsafe.Pointer(&v12), 4)
	C.nox_fs_fread(a1, unsafe.Pointer(&v10), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&v10), 4)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&v10), 4)
	for i := C.int(0); i < v7; i++ {
		C.nox_fs_fread(a1, unsafe.Pointer(&v5), 4)
		C.nox_fs_fwrite(a3, unsafe.Pointer(&v5), 4)
	}
	for k := 0; k < 4; k++ {
		C.nox_fs_fread(a2, unsafe.Pointer(&v5), 4)
	}
	for i := C.int(4); i < v11; i++ {
		C.nox_fs_fread(a2, unsafe.Pointer(&v5), 4)
		C.nox_fs_fwrite(a3, unsafe.Pointer(&v5), 4)
	}
	v4 = 4
	C.nox_fs_fread(a1, unsafe.Pointer(&buf[0]), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&buf[0]), v4)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&buf[0]), v4)
	C.nox_fs_fread(a1, unsafe.Pointer(&v13), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&v14), 4)
	v16 = v14 + v13 - 4
	C.nox_fs_fwrite(a3, unsafe.Pointer(&v16), 4)
	nox_script_readWriteYyy_542380(a1, a3, 0)
	C.nox_go_fs_fseek_cur_285(a3, -4)
	return nox_script_readWriteYyy_542380(a2, a3, 1)
}

//export nox_script_readWriteXxx_541A50
func nox_script_readWriteXxx_541A50(f1, f2, f3 *C.FILE) C.int {
	v14, freeV14 := alloc.New([4096]byte{})
	defer freeV14()
	var v7 C.int
	var v8, v9, v10, v11, v12, v13 C.int

	C.nox_fs_fread(f1, unsafe.Pointer(&v14[0]), 4)
	C.nox_fs_fread(f2, unsafe.Pointer(&v14[0]), 4)
	C.nox_fs_fwrite(f3, unsafe.Pointer(&v14[0]), 4)
	C.nox_fs_fread(f1, unsafe.Pointer(&v11), 4)
	C.nox_fs_fread(f2, unsafe.Pointer(&v10), 4)
	C.dword_5d4594_2489428 = C.uint(v11)
	v13 = v10 + v11 - 2
	C.nox_fs_fwrite(f3, unsafe.Pointer(&v13), 4)
	result := nox_script_readWriteVvv_541E40(f1, f2, f3)
	for i := C.int(0); i < v11-2; i++ {
		v7 = 4
		C.nox_fs_fread(f1, unsafe.Pointer(&v14[0]), 4)
		C.nox_fs_fwrite(f3, unsafe.Pointer(&v14[0]), v7)
		C.nox_fs_fread(f1, unsafe.Pointer(&v7), 4)
		C.nox_fs_fread(f1, unsafe.Pointer(&v14[0]), v7)
		v14[v7] = 0
		C.nox_fs_fwrite(f3, unsafe.Pointer(&v7), 4)
		C.nox_fs_fwrite(f3, unsafe.Pointer(&v14[0]), v7)
		C.nox_fs_fread(f1, unsafe.Pointer(&v12), 4)
		C.nox_fs_fwrite(f3, unsafe.Pointer(&v12), 4)
		C.nox_fs_fread(f1, unsafe.Pointer(&v8), 4)
		C.nox_fs_fwrite(f3, unsafe.Pointer(&v8), 4)
		C.nox_script_readWriteIii_541D80(f1, f3)
		v7 = 4
		C.nox_fs_fread(f1, unsafe.Pointer(&v14[0]), 4)
		C.nox_fs_fwrite(f3, unsafe.Pointer(&v14[0]), v7)
		C.nox_fs_fread(f1, unsafe.Pointer(&v9), 4)
		C.nox_fs_fwrite(f3, unsafe.Pointer(&v9), 4)
		nox_script_readWriteYyy_542380(f1, f3, 0)
		result = v11 - 2
	}
	for j := C.int(0); j < v10-2; j++ {
		v7 = 4
		C.nox_fs_fread(f2, unsafe.Pointer(&v14[0]), 4)
		C.nox_fs_fwrite(f3, unsafe.Pointer(&v14[0]), v7)
		C.nox_fs_fread(f2, unsafe.Pointer(&v7), 4)
		C.nox_fs_fread(f2, unsafe.Pointer(&v14[0]), v7)
		v14[v7] = 0
		C.nox_fs_fwrite(f3, unsafe.Pointer(&v7), 4)
		C.nox_fs_fwrite(f3, unsafe.Pointer(&v14[0]), v7)
		C.nox_fs_fread(f2, unsafe.Pointer(&v12), 4)
		C.nox_fs_fwrite(f3, unsafe.Pointer(&v12), 4)
		C.nox_fs_fread(f2, unsafe.Pointer(&v8), 4)
		C.nox_fs_fwrite(f3, unsafe.Pointer(&v8), 4)
		C.nox_script_readWriteIii_541D80(f2, f3)
		v7 = 4
		C.nox_fs_fread(f2, unsafe.Pointer(&v14[0]), 4)
		C.nox_fs_fwrite(f3, unsafe.Pointer(&v14[0]), v7)
		C.nox_fs_fread(f2, unsafe.Pointer(&v9), 4)
		C.nox_fs_fwrite(f3, unsafe.Pointer(&v9), 4)
		nox_script_readWriteYyy_542380(f2, f3, 1)
		result = v10 - 2
	}
	return result
}

//export nox_script_readWriteWww_5417C0
func nox_script_readWriteWww_5417C0(a1, a2, a3 *C.FILE) C.size_t {
	v6, freeV6 := alloc.New([1024]byte{})
	defer freeV6()
	C.dword_5d4594_2489420 = 0
	C.dword_5d4594_2489424 = 0
	C.dword_5d4594_2489428 = 0
	C.nox_fs_fread(a1, unsafe.Pointer(&v6[0]), 8)
	C.nox_fs_fread(a2, unsafe.Pointer(&v6[0]), 8)
	C.nox_fs_fwrite(a3, unsafe.Pointer(&v6[0]), 8)
	C.nox_script_readWriteJjj_5418C0(a1, a2, a3)
	nox_script_readWriteXxx_541A50(a1, a2, a3)
	C.nox_fs_fread(a1, unsafe.Pointer(&v6[0]), 4)
	C.nox_fs_fread(a2, unsafe.Pointer(&v6[0]), 4)
	return C.size_t(C.nox_fs_fwrite(a3, unsafe.Pointer(&v6[0]), 4))
}

//export sub_543110
func sub_543110(lpExistingFileName *C.char, a2 *C.int) C.int {
	a2p := uintptr(unsafe.Pointer(a2))
	a2_0 := C.int(*(*int32)(unsafe.Pointer(a2p)))
	a2_1 := C.int(*(*int32)(unsafe.Pointer(a2p + 4)))
	C.sub_542BF0(C.int(C.dword_5d4594_3835312), a2_0, a2_1)

	v19, freeV19 := alloc.New([2048]byte{})
	defer freeV19()
	newName, freeNew := alloc.New([2048]byte{})
	defer freeNew()
	C.strcpy((*C.char)(unsafe.Pointer(&newName[0])), (*C.char)(memmap.PtrOff(0x973F18, 42152)))
	copy(newName[C.strlen((*C.char)(unsafe.Pointer(&newName[0]))):], unsafe.Slice((*byte)(memmap.PtrOff(0x587000, 282608)), 12))
	C.nox_fs_copy(lpExistingFileName, (*C.char)(unsafe.Pointer(&newName[0])))
	v6 := C.nox_fs_open((*C.char)(unsafe.Pointer(&newName[0])))
	if v6 == nil {
		return 0
	}
	v7 := C.nox_fs_open_rw(lpExistingFileName)
	if v7 == nil {
		C.nox_fs_close(v6)
		return 0
	}
	var v12 C.int
	var v13, v14, v15, v17, v18 C.int
	C.nox_fs_fread(v6, unsafe.Pointer(&v19[0]), 8)
	C.nox_fs_fwrite(v7, unsafe.Pointer(&v19[0]), 8)
	C.nox_fs_fread(v6, unsafe.Pointer(&v19[0]), 4)
	C.nox_fs_fwrite(v7, unsafe.Pointer(&v19[0]), 4)
	C.nox_fs_fread(v6, unsafe.Pointer(&v14), 4)
	C.nox_fs_fwrite(v7, unsafe.Pointer(&v14), 4)
	for i := C.int(0); i < v14; i++ {
		C.nox_fs_fread(v6, unsafe.Pointer(&v12), 4)
		C.nox_fs_fread(v6, unsafe.Pointer(&v19[0]), v12)
		v19[v12] = 0
		C.nox_fs_fwrite(v7, unsafe.Pointer(&v12), 4)
		C.nox_fs_fwrite(v7, unsafe.Pointer(&v19[0]), v12)
	}
	C.nox_fs_fread(v6, unsafe.Pointer(&v19[0]), 4)
	C.nox_fs_fwrite(v7, unsafe.Pointer(&v19[0]), 4)
	C.nox_fs_fread(v6, unsafe.Pointer(&v15), 4)
	C.nox_fs_fwrite(v7, unsafe.Pointer(&v15), 4)
	for v10 := C.int(0); v10 < v15; v10++ {
		v12 = 4
		C.nox_fs_fread(v6, unsafe.Pointer(&v19[0]), 4)
		C.nox_fs_fwrite(v7, unsafe.Pointer(&v19[0]), v12)
		C.nox_fs_fread(v6, unsafe.Pointer(&v12), 4)
		C.nox_fs_fread(v6, unsafe.Pointer(&v19[0]), v12)
		v19[v12] = 0
		if v10 > 1 {
			C.sub_5435C0(C.int(uintptr(unsafe.Pointer(v19))), C.int(C.dword_5d4594_3835312), a2_0, a2_1)
			C.strcpy((*C.char)(unsafe.Pointer(&v19[0])), (*C.char)(memmap.PtrOff(0x5D4594, 2489164)))
			v12 = C.int(C.strlen((*C.char)(unsafe.Pointer(&v19[0]))))
		}
		C.nox_fs_fwrite(v7, unsafe.Pointer(&v12), 4)
		C.nox_fs_fwrite(v7, unsafe.Pointer(&v19[0]), v12)
		C.nox_fs_fread(v6, unsafe.Pointer(&v18), 4)
		C.nox_fs_fwrite(v7, unsafe.Pointer(&v18), 4)
		C.nox_fs_fread(v6, unsafe.Pointer(&v17), 4)
		C.nox_fs_fwrite(v7, unsafe.Pointer(&v17), 4)
		C.nox_script_readWriteIii_541D80(v6, v7)
		v12 = 4
		C.nox_fs_fread(v6, unsafe.Pointer(&v19[0]), 4)
		C.nox_fs_fwrite(v7, unsafe.Pointer(&v19[0]), v12)
		v11 := C.nox_fs_ftell(v7)
		C.nox_fs_fread(v6, unsafe.Pointer(&v13), 4)
		C.nox_fs_fwrite(v7, unsafe.Pointer(&v13), 4)
		nox_script_readWriteYyy_542380(v6, v7, 0)
		v13 = C.int(-4 - int32(v11) + int32(C.nox_fs_ftell(v7)))
		C.nox_go_fs_fseek_start_285(v7, v11)
		C.nox_fs_fwrite(v7, unsafe.Pointer(&v13), 4)
		C.nox_go_fs_fseek_cur_285(v7, C.long(v13))
	}
	C.nox_fs_fread(v6, unsafe.Pointer(&v19[0]), 4)
	C.nox_fs_fwrite(v7, unsafe.Pointer(&v19[0]), 4)
	C.nox_fs_close(v6)
	C.nox_fs_close(v7)
	if bool(C.nox_fs_remove((*C.char)(unsafe.Pointer(&newName[0])))) {
		return 1
	}
	return 0
}

// ============================================================
// server__system__trade.c
// ============================================================

//export nox_xxx_createPlayerShopSession_50E8F0
func nox_xxx_createPlayerShopSession_50E8F0(a1, a2 C.int) *C.nox_trade_session_t {
	v2 := false
	var v4 *C.nox_trade_session_t
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		v3 := uintptr(rd285U8(uintptr(rd285U32(uintptr(rd285U32(uintptr(uint32(a1)), 748)), 276)), 2064))
		v4 = (*C.nox_trade_session_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 2386364+4*v3))))
		*memmap.PtrUint32(0x5D4594, 2386364+4*v3) = 0
		if v4 != nil {
			v2 = true
		}
	}
	if !v2 {
		v4 = C.nox_xxx_createShopStruct_50E870()
		if v4 == nil {
			return nil
		}
	}
	v4.player1 = C.uint32_t(a1)
	v4.player2 = C.uint32_t(a2)
	v4.is_shop = 1
	if !v2 {
		C.nox_xxx_loadShopItems_50E970(v4)
	}
	return v4
}

//export sub_50F0F0
func sub_50F0F0(a1 C.int, a2 *C.nox_trade_session_t) C.int {
	pkt, freeV6 := alloc.New(tradePlayerPacket{})
	defer freeV6()
	pkt.Op, pkt.Action = 0xc9, 13
	v2 := uintptr(uint32(a2.player1))
	var v3 uintptr
	if (rd285U8(v2, 8) & 4) != 0 {
		v3 = uintptr(uint32(a2.player1))
		v2 = uintptr(uint32(a2.player2))
	} else {
		v3 = uintptr(uint32(a2.player2))
	}
	v4 := C.sub_4E39F0_obj_db((*C.nox_object_t)(unsafe.Pointer(v2)))
	C.nox_wcsncpy((*C.wchar2_t)(unsafe.Pointer(&pkt.Name[0])), v4, 0x18)
	pkt.Name[24] = 0
	C.strcpy((*C.char)(unsafe.Pointer(&pkt.Account[0])), (*C.char)(unsafe.Pointer(uintptr(rd285U32(v2, 692))+1684)))
	pkt.Unit = rd285U16(v2, 4)
	plIdx := rd285U8(uintptr(rd285U32(uintptr(rd285U32(v3, 748)), 276)), 2064)
	return C.nox_xxx_netSendPacket1_4E5390(C.int(plIdx), C.int(uintptr(unsafe.Pointer(pkt))), C.int(unsafe.Sizeof(*pkt)), 0, 1)
}

//export sub_50F1A0
func sub_50F1A0(a1 C.int, a2 *C.nox_trade_session_t) C.int {
	pkt, freeV8 := alloc.New(tradeNamePacket{})
	defer freeV8()
	pkt.Op, pkt.Action = 0xc9, 12
	v2 := C.int(a2.player1)
	v3 := uintptr(rd285U32(uintptr(uint32(a1)), 748))
	plIdx := C.int(rd285U8(uintptr(rd285U32(v3, 276)), 2064))
	var v6 *C.wchar2_t
	if a1 != v2 {
		v2p := uintptr(uint32(v2))
		if (rd285U8(v2p, 8) & 4) != 0 {
			name := (*C.wchar2_t)(unsafe.Pointer(uintptr(rd285U32(uintptr(rd285U32(v2p, 748)), 276)) + 4704))
			C.nox_wcscpy((*C.wchar2_t)(unsafe.Pointer(&pkt.Name[0])), name)
			return C.nox_xxx_netSendPacket1_4E5390(plIdx, C.int(uintptr(unsafe.Pointer(pkt))), C.int(unsafe.Sizeof(*pkt)), 0, 1)
		}
		v6 = C.sub_4E39F0_obj_db((*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(a2.player2)))))
	} else {
		v4p := uintptr(uint32(a2.player2))
		if (rd285U8(v4p, 8) & 4) != 0 {
			name := (*C.wchar2_t)(unsafe.Pointer(uintptr(rd285U32(uintptr(rd285U32(v4p, 748)), 276)) + 4704))
			C.nox_wcscpy((*C.wchar2_t)(unsafe.Pointer(&pkt.Name[0])), name)
			return C.nox_xxx_netSendPacket1_4E5390(plIdx, C.int(uintptr(unsafe.Pointer(pkt))), C.int(unsafe.Sizeof(*pkt)), 0, 1)
		}
		v6 = C.sub_4E39F0_obj_db((*C.nox_object_t)(unsafe.Pointer(v4p)))
	}
	C.nox_wcsncpy((*C.wchar2_t)(unsafe.Pointer(&pkt.Name[0])), v6, 0x18)
	pkt.Name[24] = 0
	return C.nox_xxx_netSendPacket1_4E5390(plIdx, C.int(uintptr(unsafe.Pointer(pkt))), C.int(unsafe.Sizeof(*pkt)), 0, 1)
}

//export sub_50FD60
func sub_50FD60(a1 *C.nox_trade_item_t, a2 C.int) C.int {
	var v12 [4]int32
	var v13 [4]int32
	v3 := uint32(0)
	for v2 := a1; v2 != nil; v2 = v2.next {
		v5 := int32(rd285U16(uintptr(unsafe.Pointer(v2.item)), 4))
		found := false
		for v4 := uint32(0); v4 < 4; v4++ {
			if v13[v4] == v5 {
				v12[v4]++
				found = true
				break
			}
		}
		if !found {
			v13[v3] = v5
			v12[v3]++
			v3++
		}
	}
	if v3 == 0 {
		return 1
	}
	a2p := uintptr(uint32(a2))
	v9 := int32(rd285U16(a2p, 4))
	for v8 := uint32(0); v8 < v3; v8++ {
		if v13[v8] == v9 && (rd285U32(a2p, 8)&0x13001000) == 0 {
			return 1
		}
	}
	if v3 < 4 {
		return 1
	}
	return 0
}

//export nox_xxx_servShopStart_50EF10_trade
func nox_xxx_servShopStart_50EF10_trade(a1, a2 C.int) *C.nox_trade_session_t {
	a1p := uintptr(uint32(a1))
	a2p := uintptr(uint32(a2))
	v2 := rd285U32(a1p, 8) & 4
	if v2 != 0 {
		v3 := (*C.nox_trade_session_t)(unsafe.Pointer(uintptr(rd285U32(uintptr(rd285U32(a1p, 748)), 280))))
		if v3 != nil {
			if C.int(v3.player2) != a2 {
				v4 := loadStr285("StarterAlreadyTrading", `C:\NoxPost\src\Server\System\Trade.c`, 1836)
				nox_go_netSendLineMsg_285(a1, v4)
			}
			return nil
		}
	}
	v6 := rd285U32(a2p, 8) & 4
	if v6 != 0 {
		v7 := uintptr(rd285U32(a2p, 748))
		if rd285U32(v7, 280) != 0 {
			if v2 != 0 {
				v14, freeV14 := alloc.New([128]uint16{})
				defer freeV14()
				v13 := rd285U32(v7, 276) + 4704
				v8 := loadStr285("OtherAlreadyTrading", `C:\NoxPost\src\Server\System\Trade.c`, 1878)
				nox_go_swprintf_fmt_ptr_285((*C.wchar2_t)(unsafe.Pointer(&v14[0])), v8, C.uint32_t(v13))
				nox_go_netSendLineMsg_285(a1, (*C.wchar2_t)(unsafe.Pointer(&v14[0])))
			}
			return nil
		}
	}
	var v9 *C.nox_trade_session_t
	if v2 != 0 && v6 == 0 {
		v9 = nox_xxx_createPlayerShopSession_50E8F0(a1, a2)
	} else if v2 == 0 && v6 != 0 {
		v9 = nox_xxx_createPlayerShopSession_50E8F0(a2, a1)
	} else {
		v9 = C.nox_xxx_createShopStruct_50E870()
		v9.player1 = C.uint32_t(a1)
		v9.player2 = C.uint32_t(a2)
	}
	if v9 == nil {
		return nil
	}
	v9.start_frame = C.uint32_t(C.gameFrame())
	C.nox_xxx_tradeSetPlayer_50F370(v9, a1)
	C.nox_xxx_tradeSetPlayer_50F370(v9, a2)
	v10 := rd285U8(a1p, 8)
	if v9.is_shop != 0 {
		if (v10 & 4) != 0 {
			sub_50F0F0(a1, v9)
		}
		if (rd285U8(a2p, 8) & 4) != 0 {
			sub_50F0F0(a2, v9)
		}
	} else {
		if (v10 & 4) != 0 {
			sub_50F1A0(a1, v9)
		}
		if (rd285U8(a2p, 8) & 4) != 0 {
			sub_50F1A0(a2, v9)
		}
	}
	if v9.is_shop != 0 {
		v11 := C.int(v9.player1)
		if (rd285U8(uintptr(uint32(v11)), 8) & 4) != 0 {
			C.nox_xxx_servSendShopItems_50F280(v11, v9)
		} else {
			C.nox_xxx_servSendShopItems_50F280(C.int(v9.player2), v9)
		}
		if v9.is_shop != 0 && bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
			v12 := C.int(v9.player1)
			if (rd285U8(uintptr(uint32(v12)), 8) & 4) == 0 {
				v12 = C.int(v9.player2)
			}
			C.nox_xxx_unitFreeze_4E79C0((*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(v12)))), 0)
		}
	}
	return v9
}

//export nox_xxx_tradeP2PAddOffer2_50F820_trade
func nox_xxx_tradeP2PAddOffer2_50F820_trade(a1 *C.nox_trade_session_t, a2 C.int, a3 C.float) C.int {
	if *memmap.PtrUint32(0x5D4594, 2386516) == 0 {
		cs, freeCS := alloc.CString("Gold")
		*memmap.PtrUint32(0x5D4594, 2386516) = uint32(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs))))
		freeCS()
	}
	a3bits := C.int(math.Float32bits(float32(a3)))
	if C.int(a1.player1) == a2 {
		if sub_50FD60(a1.offer1, a3bits) == 0 {
			return 0
		}
	} else {
		if C.int(a1.player2) != a2 {
			return 0
		}
		if sub_50FD60(a1.offer2, a3bits) == 0 {
			return 0
		}
	}
	v6 := (*C.nox_trade_item_t)(C.nox_alloc_class_new_obj_zero((*C.nox_alloc_class)(C.nox_alloc_tradeItems_2386496)))
	if v6 != nil {
		v6.item = (*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(a3bits))))
		v6.next = nil
		v6.prev = nil
		v6.cost = C.uint32_t(C.nox_xxx_shopGetItemCost_50E3D0(1, a1, a3))
		if C.int(a1.player1) == a2 {
			v6.next = a1.offer1
			if a1.offer1 != nil {
				a1.offer1.prev = v6
			}
			a1.offer1 = v6
		} else {
			v6.next = a1.offer2
			if a1.offer2 != nil {
				a1.offer2.prev = v6
			}
			a1.offer2 = v6
		}
		C.sub_50FB90(a1)
		v11 := C.int(a1.player1)
		a1.accept1 = 0
		a1.accept2 = 0
		if (rd285U8(uintptr(uint32(v11)), 8) & 4) != 0 {
			if (rd285U8(uintptr(uint32(a1.player2)), 8)&4) == 0 && int32(a1.gold2) <= int32(a1.gold1) {
				a1.accept2 = 1
			}
		} else if int32(a1.gold1) <= int32(a1.gold2) {
			a1.accept1 = 1
		}
		if (rd285U8(uintptr(uint32(v11)), 8) & 4) != 0 {
			C.nox_xxx_tradeP2PUpdStuff_50FA00(v11, a1)
			C.sub_50FAE0(C.int(a1.player1), a2, C.int(uintptr(unsafe.Pointer(a1))), C.int(uintptr(unsafe.Pointer(v6.item))), C.int(v6.cost))
			C.sub_50F720(C.int(a1.player1), a1)
		}
		v12 := C.int(a1.player2)
		if (rd285U8(uintptr(uint32(v12)), 8) & 4) != 0 {
			C.nox_xxx_tradeP2PUpdStuff_50FA00(v12, a1)
			C.sub_50FAE0(C.int(a1.player2), a2, C.int(uintptr(unsafe.Pointer(a1))), C.int(uintptr(unsafe.Pointer(v6.item))), C.int(v6.cost))
			C.sub_50F720(C.int(a1.player2), a1)
		}
		return 1
	}
	if (rd285U8(uintptr(uint32(a1.player1)), 8) & 4) != 0 {
		v7 := loadStr285("TradeMaxObjectsReached", `C:\NoxPost\src\Server\System\Trade.c`, 2487)
		nox_go_netSendLineMsg_285(C.int(a1.player1), v7)
	}
	if (rd285U8(uintptr(uint32(a1.player2)), 8) & 4) == 0 {
		return 0
	}
	v8 := loadStr285("TradeMaxObjectsReached", `C:\NoxPost\src\Server\System\Trade.c`, 2490)
	nox_go_netSendLineMsg_285(C.int(a1.player2), v8)
	return 0
}

//export sub_5100C0_trade
func sub_5100C0_trade(a1 C.int, a2 *C.nox_trade_session_t, a3 C.int) {
	v3 := a1
	v18 := uintptr(rd285U32(uintptr(uint32(a1)), 748))
	v4 := uint32(C.nox_xxx_playerGetGold_4FA6B0(a1))
	if C.dword_5d4594_2386548 == 0 {
		cs, freeCS := alloc.CString("AnkhTradable")
		C.dword_5d4594_2386548 = C.uint32_t(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs))))
		freeCS()
	}
	result := a2.shop_items
	if result == nil {
		return
	}
	for result.item == nil || int32(rd285U32(uintptr(unsafe.Pointer(result.item)), 36)) != int32(a3) {
		result = result.next
		if result == nil {
			return
		}
	}
	v6 := uintptr(unsafe.Pointer(result.item))
	if v6 == 0 {
		return
	}
	v8 := uint32(C.nox_xxx_shopGetItemCost_50E3D0(1, a2, C.float(math.Float32frombits(uint32(v6)))))
	if v8 > v4 {
		C.sub_5104F0(v3, C.short(v8-v4))
		return
	}
	if (rd285U8(v6, 8) & 0x10) != 0 {
		v9 := C.nox_xxx_inventoryCountObjects_4E7D30(v3, C.int(rd285U16(v6, 4)))
		lim := C.int(3)
		if bool(C.nox_common_gameFlags_check_40A5C0(6144)) {
			lim = 9
		}
		if v9 >= lim {
			v10 := loadStr285("pickup.c:MaxSameItem", `C:\NoxPost\src\Server\System\Trade.c`, 2943)
			nox_go_netSendLineMsg_285(v3, v10)
			return
		}
	}
	if uint32(rd285U16(v6, 4)) == uint32(C.dword_5d4594_2386548) {
		cs, freeCS := alloc.CString("MaxExtraLives")
		v16 := float32(C.nox_xxx_gamedataGetFloat_419D40((*C.char)(unsafe.Pointer(cs))))
		freeCS()
		if int32(rd285U32(v18, 320)) >= int32(v16) {
			msg, freeMsg := alloc.CString("pickup.c:MaxTradableAnkhsReached")
			C.nox_xxx_netPriMsgToPlayer_4DA2C0((*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(v3)))), (*C.char)(unsafe.Pointer(msg)), 0)
			freeMsg()
			C.nox_xxx_aud_501960(925, (*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(v3)))), 0, 0)
			return
		}
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) && (rd285U32(v6, 8)&0x1000) != 0 && (rd285U32(v6, 12)&0x200000) != 0 {
		cs, freeCS := alloc.CString("ForceOfNatureStaffLimit")
		v17 := float32(C.nox_xxx_gamedataGetFloat_419D40((*C.char)(unsafe.Pointer(cs))))
		freeCS()
		if int32(C.nox_xxx_inventoryCountObjects_4E7D30(v3, C.int(rd285U16(v6, 4)))) >= int32(v17) {
			msg, freeMsg := alloc.CString("pickup.c:MaxSameItem")
			C.nox_xxx_netPriMsgToPlayer_4DA2C0((*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(v3)))), (*C.char)(unsafe.Pointer(msg)), 0)
			freeMsg()
			C.nox_xxx_aud_501960(925, (*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(v3)))), 0, 0)
			return
		}
	}
	var v13 uintptr
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) &&
		(C.sub_5105D0(C.int(v6)) != 0 || uint32(rd285U16(v6, 4)) == uint32(C.dword_5d4594_2386548)) {
		v13 = uintptr(unsafe.Pointer(C.nox_xxx_newObjectWithTypeInd_4E3450(C.int(rd285U16(v6, 4)))))
	} else {
		v13 = v6
	}
	v14 := rd285U32(v13, 177*4)
	if (rd285U32(v13, 8)&0x110) != 0 || v14 == 0 {
		C.nox_xxx_inventoryPutImpl_4F3070((*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(v3)))), (*C.nox_object_t)(unsafe.Pointer(v13)), 1)
		C.nox_xxx_aud_501960(307, (*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(v3)))), 2, C.int(rd285U32(uintptr(uint32(v3)), 36)))
	} else {
		C.nox_go_call_pickup_285(C.uint32_t(v14), v3, (*C.uint32_t)(unsafe.Pointer(v13)), 1, 1)
	}
	C.sub_510320(C.int(v6), a2)
	if C.sub_510540(C.int(v6)) != 0 {
		C.sub_50E7A0(a2, C.int(v6))
	}
	C.nox_xxx_playerSubGold_4FA5D0(v3, C.uint(v8))
	C.sub_4D8870(C.int(rd285U8(uintptr(rd285U32(v18, 276)), 2064)), v3)
}

//export sub_510640_trade
func sub_510640_trade(a1 C.int, a2 *C.nox_trade_session_t, a3 C.int, a4 *C.float) *C.float {
	v4 := a1
	v20 := uintptr(rd285U32(uintptr(uint32(a1)), 748))
	v19 := uint32(C.nox_xxx_playerGetGold_4FA6B0(a1))
	if C.dword_5d4594_2386552 == 0 {
		cs, freeCS := alloc.CString("AnkhTradable")
		C.dword_5d4594_2386552 = C.uint32_t(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs))))
		freeCS()
	}
	result := unsafe.Pointer(a4)
	limit := uint32(uintptr(unsafe.Pointer(a4)))
	if limit == 0 {
		return (*C.float)(result)
	}
	for v18 := uint32(0); ; {
		resItem := a2.shop_items
		if resItem == nil {
			return nil
		}
		for int32(rd285U16(uintptr(unsafe.Pointer(resItem.item)), 4)) != int32(a3) {
			resItem = resItem.next
			if resItem == nil {
				return nil
			}
		}
		v7 := uintptr(unsafe.Pointer(resItem.item))
		if v7 == 0 {
			return (*C.float)(unsafe.Pointer(resItem))
		}
		v8 := uint32(C.nox_xxx_shopGetItemCost_50E3D0(1, a2, C.float(math.Float32frombits(uint32(v7)))))
		if v8 > v19 {
			return (*C.float)(unsafe.Pointer(uintptr(uint32(C.sub_5104F0(v4, C.short(v8-v19))))))
		}
		if (rd285U8(v7, 8) & 0x10) != 0 {
			v9 := C.nox_xxx_inventoryCountObjects_4E7D30(v4, C.int(rd285U16(v7, 4)))
			lim := C.int(3)
			if bool(C.nox_common_gameFlags_check_40A5C0(6144)) {
				lim = 9
			}
			if v9 >= lim {
				v14 := loadStr285("pickup.c:MaxSameItem", `C:\NoxPost\src\Server\System\Trade.c`, 3108)
				return (*C.float)(unsafe.Pointer(uintptr(uint32(nox_go_netSendLineMsg_285(v4, v14)))))
			}
		}
		if uint32(rd285U16(v7, 4)) == uint32(C.dword_5d4594_2386552) {
			cs, freeCS := alloc.CString("MaxExtraLives")
			v16 := float32(C.nox_xxx_gamedataGetFloat_419D40((*C.char)(unsafe.Pointer(cs))))
			freeCS()
			if int32(rd285U32(v20, 320)) >= int32(v16) {
				msg, freeMsg := alloc.CString("pickup.c:MaxTradableAnkhsReached")
				C.nox_xxx_netPriMsgToPlayer_4DA2C0((*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(v4)))), (*C.char)(unsafe.Pointer(msg)), 0)
				freeMsg()
				C.nox_xxx_aud_501960(925, (*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(v4)))), 0, 0)
				return (*C.float)(unsafe.Pointer(resItem))
			}
		}
		if bool(C.nox_common_gameFlags_check_40A5C0(4096)) && (rd285U32(v7, 8)&0x1000) != 0 && (rd285U32(v7, 12)&0x200000) != 0 {
			cs, freeCS := alloc.CString("ForceOfNatureStaffLimit")
			v17 := float32(C.nox_xxx_gamedataGetFloat_419D40((*C.char)(unsafe.Pointer(cs))))
			freeCS()
			if int32(C.nox_xxx_inventoryCountObjects_4E7D30(v4, C.int(rd285U16(v7, 4)))) >= int32(v17) {
				msg, freeMsg := alloc.CString("pickup.c:MaxSameItem")
				C.nox_xxx_netPriMsgToPlayer_4DA2C0((*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(v4)))), (*C.char)(unsafe.Pointer(msg)), 0)
				freeMsg()
				C.nox_xxx_aud_501960(925, (*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(v4)))), 0, 0)
				return (*C.float)(unsafe.Pointer(resItem))
			}
		}
		var v12 uintptr
		if bool(C.nox_common_gameFlags_check_40A5C0(4096)) &&
			(C.sub_5105D0(C.int(v7)) != 0 || uint32(rd285U16(v7, 4)) == uint32(C.dword_5d4594_2386552)) {
			v12 = uintptr(unsafe.Pointer(C.nox_xxx_newObjectWithTypeInd_4E3450(C.int(rd285U16(v7, 4)))))
		} else {
			v12 = v7
		}
		v13 := rd285U32(v12, 177*4)
		if v13 != 0 {
			C.nox_go_call_pickup_285(C.uint32_t(v13), v4, (*C.uint32_t)(unsafe.Pointer(v12)), 1, 1)
		} else {
			C.nox_xxx_inventoryPutImpl_4F3070((*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(v4)))), (*C.nox_object_t)(unsafe.Pointer(v12)), 1)
		}
		C.sub_510320(C.int(v7), a2)
		if C.sub_510540(C.int(v7)) != 0 {
			C.sub_50E7A0(a2, C.int(v7))
		}
		C.nox_xxx_playerSubGold_4FA5D0(v4, C.uint(v8))
		C.sub_4D8870(C.int(rd285U8(uintptr(rd285U32(v20, 276)), 2064)), v4)
		v18++
		result = unsafe.Pointer(uintptr(v18))
		if v18 >= limit {
			return (*C.float)(result)
		}
	}
}

//export sub_5109C0_trade
func sub_5109C0_trade(a1 *C.int, a2 C.int, a3 *C.uint32_t) *C.uint32_t {
	a1p := uintptr(unsafe.Pointer(a1))
	v3 := uintptr(rd285U32(a1p, 187*4))
	if *memmap.PtrUint32(0x5D4594, 2386556) == 0 {
		cs, freeCS := alloc.CString("Glyph")
		*memmap.PtrUint32(0x5D4594, 2386556) = uint32(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs))))
		freeCS()
	}
	v4 := uintptr(rd285U32(a1p, 126*4))
	result := a3
	if v4 == 0 {
		return result
	}
	for uintptr(rd285U32(v4, 36)) != uintptr(unsafe.Pointer(a3)) {
		v4 = uintptr(rd285U32(v4, 496))
		if v4 == 0 {
			return result
		}
	}
	if C.nox_xxx_ItemIsDroppable_53EBF0(C.int(v4)) == 1 {
		v6 := loadStr285("CantSellQuestItem", `C:\NoxPost\src\Server\System\Trade.c`, 3298)
		nox_go_netSendLineMsg_285(C.int(a1p), v6)
		C.nox_xxx_aud_501960(925, (*C.nox_object_t)(unsafe.Pointer(a1p)), 2, C.int(rd285U32(a1p, 36)))
	} else if uint32(rd285U16(v4, 4)) == *memmap.PtrUint32(0x5D4594, 2386556) {
		v7 := loadStr285("CantSellItem", `C:\NoxPost\src\Server\System\Trade.c`, 3308)
		nox_go_netSendLineMsg_285(C.int(a1p), v7)
		C.nox_xxx_aud_501960(925, (*C.nox_object_t)(unsafe.Pointer(a1p)), 2, C.int(rd285U32(a1p, 36)))
	} else {
		pkt, freePacket := alloc.New(tradeCostPacket{})
		defer freePacket()
		pkt.tradeRequest = tradeRequest{Op: 0xc9, Action: 29, Item: uint16(uintptr(unsafe.Pointer(a3)))}
		cost := C.nox_xxx_shopGetItemCost_50E3D0(0, (*C.nox_trade_session_t)(unsafe.Pointer(uintptr(uint32(a2)))), C.float(math.Float32frombits(uint32(v4))))
		pkt.Cost = uint32(cost)
		r := C.nox_xxx_netSendPacket0_4E5420(C.int(rd285U8(uintptr(rd285U32(v3, 276)), 2064)), unsafe.Pointer(pkt), 8, 0, 1)
		result = (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(r))))
	}
	return result
}

//export sub_510BE0_trade
func sub_510BE0_trade(a1 *C.int, a2 C.int, a3 *C.uint32_t) *C.uint32_t {
	a1p := uintptr(unsafe.Pointer(a1))
	C.nox_xxx_playerGetGold_4FA6B0(C.int(a1p))
	result := (*C.uint32_t)(unsafe.Pointer(uintptr(C.dword_5d4594_2386560)))
	v4 := uintptr(rd285U32(a1p, 187*4))
	if C.dword_5d4594_2386560 == 0 {
		cs, freeCS := alloc.CString("Glyph")
		r := C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs)))
		freeCS()
		C.dword_5d4594_2386560 = C.uint32_t(r)
		result = (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(r))))
	}
	v5 := uintptr(rd285U32(a1p, 126*4))
	if v5 == 0 {
		return result
	}
	result = a3
	for uintptr(rd285U32(v5, 36)) != uintptr(unsafe.Pointer(a3)) {
		v5 = uintptr(rd285U32(v5, 496))
		if v5 == 0 {
			return result
		}
	}
	if C.nox_xxx_ItemIsDroppable_53EBF0(C.int(v5)) == 1 {
		v6 := loadStr285("CantSellQuestItem", `C:\NoxPost\src\Server\System\Trade.c`, 3413)
		nox_go_netSendLineMsg_285(C.int(a1p), v6)
		C.nox_xxx_aud_501960(925, (*C.nox_object_t)(unsafe.Pointer(a1p)), 2, C.int(rd285U32(a1p, 36)))
	} else if uint32(rd285U16(v5, 4)) == uint32(C.dword_5d4594_2386560) {
		v7 := loadStr285("CantSellItem", `C:\NoxPost\src\Server\System\Trade.c`, 3423)
		nox_go_netSendLineMsg_285(C.int(a1p), v7)
		C.nox_xxx_aud_501960(925, (*C.nox_object_t)(unsafe.Pointer(a1p)), 2, C.int(rd285U32(a1p, 36)))
	} else {
		C.sub_4ED0C0((*C.nox_object_t)(unsafe.Pointer(a1p)), (*C.nox_object_t)(unsafe.Pointer(v5)))
		C.nox_xxx_delayedDeleteObject_4E5CC0((*C.nox_object_t)(unsafe.Pointer(v5)))
		v8 := C.nox_xxx_shopGetItemCost_50E3D0(0, (*C.nox_trade_session_t)(unsafe.Pointer(uintptr(uint32(a2)))), C.float(math.Float32frombits(uint32(v5))))
		C.nox_xxx_playerAddGold_4FA590(C.int(a1p), v8)
		C.sub_4D8870(C.int(rd285U8(uintptr(rd285U32(v4, 276)), 2064)), C.int(a1p))
		C.nox_xxx_aud_501960(307, (*C.nox_object_t)(unsafe.Pointer(a1p)), 2, C.int(rd285U32(a1p, 36)))
	}
	return result
}

// ============================================================
// client__gui__guirank.c
// ============================================================

//export nox_xxx_guiDrawRank_46E870
func nox_xxx_guiDrawRank_46E870() C.int {
	var v41, v42, v43, v44 C.int
	C.dword_587000_145668 = 6
	C.sub_46F030()
	v0 := int32(C.nox_xxx_guiFontHeightMB_43F320(nil))
	*memmap.PtrUint32(0x5D4594, 1084036) = 80

	v1 := loadStr285("Flag", `C:\NoxPost\src\client\Gui\guirank.c`, 1641)
	C.nox_xxx_drawGetStringSize_43F840(nil, v1, &v41, &v44, C.nox_win_width)
	v2 := int32(v41)
	if v2 < 18 {
		v2 = 18
		v41 = 18
	}
	*memmap.PtrUint32(0x5D4594, 1084040) = uint32(v2 + 14)

	v3 := loadStr285("Score", `C:\NoxPost\src\client\Gui\guirank.c`, 1649)
	C.nox_xxx_drawGetStringSize_43F840(nil, v3, &v41, &v44, C.nox_win_width)
	v4 := loadStr285("HealthHeading", `C:\NoxPost\src\client\Gui\guirank.c`, 1650)
	C.nox_xxx_drawGetStringSize_43F840(nil, v4, &v42, &v43, C.nox_win_width)
	v5 := int32(v41)
	if int32(v42) > v5 {
		v5 = int32(v42)
		v41 = v42
	}
	*memmap.PtrUint32(0x5D4594, 1084048) = uint32(v5 + 7)

	v6 := loadStr285("Ping", `C:\NoxPost\src\client\Gui\guirank.c`, 1657)
	C.nox_xxx_drawGetStringSize_43F840(nil, v6, &v41, &v44, C.nox_win_width)
	C.nox_xxx_drawGetStringSize_43F840(nil, (*C.wchar2_t)(memmap.PtrOff(0x587000, 145972)), &v42, &v43, C.nox_win_width)
	v7 := int32(v41)
	if int32(v42) > v7 {
		v7 = int32(v42)
		v41 = v42
	}
	*memmap.PtrUint32(0x5D4594, 1084052) = uint32(v7 + 7)

	v8 := loadStr285("Class", `C:\NoxPost\src\client\Gui\guirank.c`, 1667)
	C.nox_xxx_drawGetStringSize_43F840(nil, v8, &v41, &v44, C.nox_win_width)
	v9 := loadStr285("Warrior", `C:\NoxPost\src\client\Gui\guirank.c`, 1668)
	C.nox_xxx_drawGetStringSize_43F840(nil, v9, &v42, &v43, C.nox_win_width)
	if v42 > v41 {
		v41 = v42
	}
	v10 := loadStr285("Wizard", `C:\NoxPost\src\client\Gui\guirank.c`, 1671)
	C.nox_xxx_drawGetStringSize_43F840(nil, v10, &v42, &v43, C.nox_win_width)
	if v42 > v41 {
		v41 = v42
	}
	v11 := loadStr285("Conjurer", `C:\NoxPost\src\client\Gui\guirank.c`, 1674)
	C.nox_xxx_drawGetStringSize_43F840(nil, v11, &v42, &v43, C.nox_win_width)
	if v42 > v41 {
		v41 = v42
	}
	v12 := loadStr285("LivesHeading", `C:\NoxPost\src\client\Gui\guirank.c`, 1677)
	C.nox_xxx_drawGetStringSize_43F840(nil, v12, &v42, &v43, C.nox_win_width)
	v13 := int32(v41)
	if int32(v42) > v13 {
		v13 = int32(v42)
		v41 = v42
	}
	*memmap.PtrUint32(0x5D4594, 1084044) = uint32(v13 + 7)

	var v14 uint32
	for off := uintptr(1084036); off < 1084056; off += 4 {
		v14 += *memmap.PtrUint32(0x5D4594, off)
	}
	C.dword_5d4594_1090040 = C.uint32_t(v14)
	C.dword_5d4594_1090044 = C.uint32_t(439 - v0)
	C.dword_5d4594_1090048 = C.nox_window_new(nil, 1560, 0, C.int(v0+40), 1, 1, nil)
	C.nox_go_set_rank_funcs_285(C.dword_5d4594_1090048)
	w48 := uintptr(unsafe.Pointer(C.dword_5d4594_1090048))
	wr285U32(w48, 56, 0x80000000)
	wr285U32(w48, 64, 0x80000000)
	wr285U32(w48, 72, 0x80000000)
	wr285U32(w48, 80, 0x80000000)
	wr285U32(w48, 88, 0x80000000)

	draw, freeDraw := alloc.New(gui.WindowData{})
	defer freeDraw()
	opts, freeOpts := alloc.New(gui.ScrollListBoxData{})
	defer freeOpts()
	*draw, *opts = rankListData(uint16(v0+1), *memmap.PtrUint32(0x85B3FC, 940))
	C.nox_wcscpy(&(*C.nox_window_data)(draw.C()).text[0], (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1090136)))

	v47 := 3 * v0
	v18 := 3*v0 + 1
	v19 := 2 * (v0 + 1)
	v20 := 2 * v0
	for v17 := uintptr(0); v17 < 2; v17++ {
		v21 := C.nox_gui_newScrollListBox_4A4310(C.dword_5d4594_1090048, 1088, C.int(int32(v17)*int32(C.dword_5d4594_1090040)), C.int(v18),
			C.int(C.dword_5d4594_1090040), C.int(int32(C.dword_5d4594_1090044)-v19), C.int(uintptr(draw.C())), (*C.nox_scrollListBox_data)(unsafe.Pointer(opts)))
		*memmap.PtrUint32(0x5D4594, 1090052+4*v17) = uint32(uintptr(unsafe.Pointer(v21)))
		c0 := *memmap.PtrInt32(0x5D4594, 1084036)
		c1 := *memmap.PtrInt32(0x5D4594, 1084040)
		c2 := *memmap.PtrInt32(0x5D4594, 1084044)
		c3 := *memmap.PtrInt32(0x5D4594, 1084048)
		c4 := *memmap.PtrInt32(0x5D4594, 1084052)
		hBox := C.int(int32(C.dword_5d4594_1090044) - v19)
		v24 := C.nox_gui_newScrollListBox_4A4310(v21, 1088, 0, C.int(v20), C.int(c0), hBox, C.int(uintptr(draw.C())), (*C.nox_scrollListBox_data)(unsafe.Pointer(opts)))
		*memmap.PtrUint32(0x5D4594, 1090060+4*v17) = uint32(uintptr(unsafe.Pointer(v24)))
		v26 := C.nox_gui_newScrollListBox_4A4310(v21, 1088, C.int(c0), C.int(v20), C.int(c1), hBox, C.int(uintptr(draw.C())), (*C.nox_scrollListBox_data)(unsafe.Pointer(opts)))
		*memmap.PtrUint32(0x5D4594, 1090068+4*v17) = uint32(uintptr(unsafe.Pointer(v26)))
		v27w := C.nox_gui_newScrollListBox_4A4310(v21, 1088, C.int(c0+c1), C.int(v20), C.int(c2), hBox, C.int(uintptr(draw.C())), (*C.nox_scrollListBox_data)(unsafe.Pointer(opts)))
		*memmap.PtrUint32(0x5D4594, 1090076+4*v17) = uint32(uintptr(unsafe.Pointer(v27w)))
		v28 := C.nox_gui_newScrollListBox_4A4310(v21, 1088, C.int(c0+c1+c2), C.int(v20), C.int(c3), hBox, C.int(uintptr(draw.C())), (*C.nox_scrollListBox_data)(unsafe.Pointer(opts)))
		*memmap.PtrUint32(0x5D4594, 1090084+4*v17) = uint32(uintptr(unsafe.Pointer(v28)))
		v29w := C.nox_gui_newScrollListBox_4A4310(v21, 1088, C.int(c0+c1+c2+c3), C.int(v20), C.int(c4), hBox, C.int(uintptr(draw.C())), (*C.nox_scrollListBox_data)(unsafe.Pointer(opts)))
		*memmap.PtrUint32(0x5D4594, 1090092+4*v17) = uint32(uintptr(unsafe.Pointer(v29w)))
		C.nox_go_set_rank_proc_285(C.int(uintptr(unsafe.Pointer(v21))))
		C.sub_46B120(v24, v21)
		C.sub_46B120(v26, v21)
		C.sub_46B120(v27w, v21)
		C.sub_46B120(v28, v21)
		C.sub_46B120(v29w, v21)
	}

	label, freeLabel := alloc.New(gui.StaticTextData{})
	defer freeLabel()
	draw.Style = gui.StyleStaticText
	draw.TextColorVal = uint32(C.nox_color_yellow_2589772)
	label.Text = (*uint16)(unsafe.Pointer(loadStr285("yourrank", `C:\NoxPost\src\client\Gui\guirank.c`, 1772)))
	v30 := v0 + 1
	C.dword_5d4594_1090100 = C.nox_gui_newStaticText_489300(C.dword_5d4594_1090048, 1088, 0, C.int(v0),
		C.int(C.dword_5d4594_1090040), C.int(v30), (*C.nox_window_data)(draw.C()), (*C.nox_staticText_data)(unsafe.Pointer(label)))
	draw.TextColorVal = uint32(C.nox_color_white_2523948)
	label.Text = (*uint16)(unsafe.Pointer(loadStr285("WindowDir:Empty", `C:\NoxPost\src\client\Gui\guirank.c`, 1782)))
	C.dword_5d4594_1090112 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_gui_newStaticText_489300(C.dword_5d4594_1090048, 1088, 0, C.int(v20),
		C.int(C.dword_5d4594_1090040), C.int(v30), (*C.nox_window_data)(draw.C()), (*C.nox_staticText_data)(unsafe.Pointer(label))))))
	draw.TextColorVal = *memmap.PtrUint32(0x85B3FC, 940)
	label.Text = (*uint16)(unsafe.Pointer(loadStr285("WindowDir:Empty", `C:\NoxPost\src\client\Gui\guirank.c`, 1790)))
	C.dword_5d4594_1090108 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_gui_newStaticText_489300(C.dword_5d4594_1090048, 1088, 0, C.int(v47),
		C.int(C.dword_5d4594_1090040), C.int(v30), (*C.nox_window_data)(draw.C()), (*C.nox_staticText_data)(unsafe.Pointer(label))))))
	draw.TextColorVal = uint32(C.dword_8531A0_2572)
	label.Text = (*uint16)(unsafe.Pointer(loadStr285("TeamPlayerRank", `C:\NoxPost\src\client\Gui\guirank.c`, 1798)))
	*memmap.PtrUint32(0x5D4594, 1090104) = uint32(uintptr(unsafe.Pointer(C.nox_gui_newStaticText_489300(C.dword_5d4594_1090048, 1088, 0, 0,
		C.int(C.dword_5d4594_1090040), C.int(v30), (*C.nox_window_data)(draw.C()), (*C.nox_staticText_data)(unsafe.Pointer(label))))))
	C.dword_587000_145664 = 1
	return C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1090048)))
}

//export sub_46F080
func sub_46F080(a1, a2 C.int) C.int {
	a1p := uintptr(uint32(a1))
	a2p := uintptr(uint32(a2))
	var v2 uintptr
	if !bool(C.nox_common_gameFlags_check_40A5C0(8)) && C.dword_587000_145668 != 6 {
		if int32(C.dword_587000_145668)-1 < 0 {
			C.dword_5d4594_1090120 = 5
		} else {
			C.dword_5d4594_1090120 = C.dword_587000_145668 - 1
		}
		C.sub_4703F0()
		C.dword_587000_145668 = 6
		if C.dword_5d4594_1090120 == 0 {
			return 1
		}
	}
	var xLeft, yTop C.uint
	C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1p)), &xLeft, &yTop)
	v4 := uintptr(unsafe.Pointer(C.nox_xxx_cliGamedataGet_416590(0)))
	var v34 int32
	if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
		v5 := C.short(C.nox_common_gameFlags_getVal_40A5B0())
		v34 = int32(uint16(C.nox_xxx_servGamedataGet_40A020(v5)))
	} else {
		v34 = int32(rd285U16(v4, 27*2))
	}
	if int8(rd285U8(a1p, 4)) >= 0 {
		if rd285U32(a2p, 20) != 0x80000000 {
			C.nox_client_drawRectFilledAlpha_49CF10(C.int(xLeft), C.int(yTop), C.int(rd285U32(a1p, 8)), C.int(rd285U32(a1p, 12)))
		}
	} else {
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(rd285U32(a2p, 24)))), C.int(xLeft), C.int(yTop))
	}
	if C.dword_587000_145664 != 0 || uint32(C.gameFrame()) > *memmap.PtrUint32(0x5D4594, 1090124)+uint32(C.gameFPS()) {
		C.set_dword_5d4594_3799468(1)
		*memmap.PtrUint32(0x5D4594, 1090124) = uint32(C.gameFrame())
		C.dword_587000_145672 = 0xFFFFFFFF
		v33 := false
		C.sub_46DB80()
		C.sub_46DCC0()
		C.dword_587000_145664 = 0
		v7 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(C.nox_player_netCode_85319C))
		if v7 != nil {
			v2 = uintptr(unsafe.Pointer(C.nox_xxx_getTeamByID_418AB0(C.int(rd285U8(uintptr(unsafe.Pointer(v7)), 4)))))
		}
		if C.dword_8531A0_2576 != 0 {
			v8 := rd285U32(uintptr(C.dword_8531A0_2576), 3680)
			if (v8&1) == 0 || (v8&0x20) != 0 {
				v33 = true
			}
		}
		v9 := uint32(C.dword_5d4594_1090120)
		teamCnt := *memmap.PtrUint8(0x5D4594, 1090116)
		if teamCnt != 0 && (v9 == 2 || v9 == 3) {
			v10 := loadStr285("team", `C:\NoxPost\src\client\Gui\guirank.c`, 1338)
			C.sub_46DC60(C.int(*memmap.PtrInt32(0x5D4594, 1090060)), 9, C.int(uintptr(unsafe.Pointer(v10))))
			C.sub_46DC60(C.int(*memmap.PtrInt32(0x5D4594, 1090068)), 9, C.int(uintptr(memmap.PtrOff(0x587000, 146512))))
			C.sub_46DC60(C.int(*memmap.PtrInt32(0x5D4594, 1090076)), 9, C.int(uintptr(memmap.PtrOff(0x587000, 146516))))
			v11 := loadStr285("score", `C:\NoxPost\src\client\Gui\guirank.c`, 1341)
			C.sub_46DC60(C.int(*memmap.PtrInt32(0x5D4594, 1090084)), 9, C.int(uintptr(unsafe.Pointer(v11))))
			C.sub_46DC60(C.int(*memmap.PtrInt32(0x5D4594, 1090092)), 9, C.int(uintptr(memmap.PtrOff(0x587000, 146564))))
			v13 := C.uchar(a1)
			for v12 := uint8(0); v12 < *memmap.PtrUint8(0x5D4594, 1090116); v12++ {
				v13 = C.sub_46FEB0(C.uchar(v12))
				v14 := uintptr(56 * uint32(v12))
				nox_go_sub_46DC30_1_285(C.int(*memmap.PtrInt32(0x5D4594, 1090060)), v13, (*C.wchar2_t)(memmap.PtrOff(0x587000, 146568)), C.uint32_t(uintptr(memmap.PtrOff(0x5D4594, 1087204+v14))))
				nox_go_sub_46DC30_0_285(C.int(*memmap.PtrInt32(0x5D4594, 1090068)), v13, (*C.wchar2_t)(memmap.PtrOff(0x587000, 146576)))
				nox_go_sub_46DC30_0_285(C.int(*memmap.PtrInt32(0x5D4594, 1090076)), v13, (*C.wchar2_t)(memmap.PtrOff(0x587000, 146580)))
				nox_go_sub_46DC30_1_285(C.int(*memmap.PtrInt32(0x5D4594, 1090084)), v13, (*C.wchar2_t)(memmap.PtrOff(0x587000, 146584)), C.uint32_t(*memmap.PtrUint32(0x5D4594, 1087252+v14)))
				nox_go_sub_46DC30_0_285(C.int(*memmap.PtrInt32(0x5D4594, 1090092)), v13, (*C.wchar2_t)(memmap.PtrOff(0x587000, 146592)))
			}
			nox_go_sub_46DC30_0_285(C.int(*memmap.PtrInt32(0x5D4594, 1090060)), v13, (*C.wchar2_t)(memmap.PtrOff(0x587000, 146596)))
			nox_go_sub_46DC30_0_285(C.int(*memmap.PtrInt32(0x5D4594, 1090068)), v13, (*C.wchar2_t)(memmap.PtrOff(0x587000, 146600)))
			nox_go_sub_46DC30_0_285(C.int(*memmap.PtrInt32(0x5D4594, 1090076)), v13, (*C.wchar2_t)(memmap.PtrOff(0x587000, 146604)))
			nox_go_sub_46DC30_0_285(C.int(*memmap.PtrInt32(0x5D4594, 1090084)), v13, (*C.wchar2_t)(memmap.PtrOff(0x587000, 146608)))
			nox_go_sub_46DC30_0_285(C.int(*memmap.PtrInt32(0x5D4594, 1090092)), v13, (*C.wchar2_t)(memmap.PtrOff(0x587000, 146612)))
			v9 = uint32(C.dword_5d4594_1090120)
		}
		v36 := int32(int16(rd285U16(uintptr(rd285U32(uintptr(*memmap.PtrUint32(0x5D4594, 1090060)), 32)), 46)))
		plCnt := *memmap.PtrUint8(0x5D4594, 1090117)
		if plCnt != 0 && (v9 == 2 || v9 == 4 || v9 == 5) {
			C.sub_46F8F0(0, 0)
			v9 = uint32(C.dword_5d4594_1090120)
			cnt := *memmap.PtrUint8(0x5D4594, 1090117)
			if v9 == 4 && cnt > 3 {
				cnt = 3
			}
			for v32 := uint8(0); v32 < cnt; v32++ {
				v15 := false
				v16 := uintptr(v32 >> 4)
				if v32 == 16 {
					C.sub_46F8F0(1, C.int(v36))
				}
				v17 := uintptr(80 * uint32(v32))
				if bool(C.nox_common_gameFlags_check_40A5C0(1024)) && v34 > 0 &&
					*memmap.PtrInt32(0x5D4594, 1084196+v17) >= v34 {
					v15 = true
				}
				v18 := *memmap.PtrUint32(0x5D4594, 1084208+v17)
				var v40 uint8
				if (v18&1) == 0 || (v18&0x20) != 0 || v15 {
					if *memmap.PtrInt32(0x5D4594, 1084184+v17) == -1 {
						v40 = 3
						if (v18&0x20) != 0 || v15 {
							v40 = 2
						}
					} else {
						v19 := C.sub_46FE60(C.int(*memmap.PtrUint32(0x5D4594, 1084184+v17)))
						v40 = uint8(C.sub_46FEB0(v19))
						if (*memmap.PtrUint8(0x5D4594, 1084208+v17)&0x20) != 0 || v15 {
							v40 -= 2
						}
					}
				} else {
					v40 = 9
				}
				if *memmap.PtrUint32(0x5D4594, 1084192+v17) == uint32(C.nox_player_netCode_85319C) {
					C.dword_587000_145672 = C.uint32_t(int32(int16(rd285U16(uintptr(rd285U32(uintptr(*memmap.PtrUint32(0x5D4594, 1090060+4*v16)), 32)), 46))))
					*memmap.PtrUint32(0x5D4594, 1088996) = uint32(v32 >> 4)
				}
				nox_go_sub_46DC30_1_285(C.int(*memmap.PtrUint32(0x5D4594, 1090060+4*v16)), C.uchar(v40), (*C.wchar2_t)(memmap.PtrOff(0x587000, 146616)), C.uint32_t(uintptr(memmap.PtrOff(0x5D4594, 1084132+v17))))
				clsIdx := uintptr(*memmap.PtrUint8(0x5D4594, 1084188+v17))
				nox_go_sub_46DC30_1_285(C.int(*memmap.PtrUint32(0x5D4594, 1090076+4*v16)), C.uchar(v40), (*C.wchar2_t)(memmap.PtrOff(0x587000, 146624)), C.uint32_t(*memmap.PtrUint32(0x5D4594, 1084056+4*clsIdx)))
				if C.dword_5d4594_1090120 != 5 || *memmap.PtrUint32(0x5D4594, 1084196+v17) > 0 {
					nox_go_sub_46DC30_1_285(C.int(*memmap.PtrUint32(0x5D4594, 1090084+4*v16)), C.uchar(v40), (*C.wchar2_t)(memmap.PtrOff(0x587000, 146632)), C.uint32_t(*memmap.PtrUint32(0x5D4594, 1084196+v17)))
				} else {
					nox_go_sub_46DC30_0_285(C.int(*memmap.PtrUint32(0x5D4594, 1090084+4*v16)), C.uchar(v40), (*C.wchar2_t)(memmap.PtrOff(0x587000, 146640)))
				}
				nox_go_sub_46DC30_1_285(C.int(*memmap.PtrUint32(0x5D4594, 1090092+4*v16)), C.uchar(v40), (*C.wchar2_t)(memmap.PtrOff(0x587000, 146648)), C.uint32_t(*memmap.PtrUint32(0x5D4594, 1084200+v17)))
				if C.dword_5d4594_1090120 == 5 {
					v20 := C.nox_common_playerInfoGetByID_417040(C.int(*memmap.PtrUint32(0x5D4594, 1084192+v17)))
					if v20 != nil {
						nox_go_sub_46DC30_1_285(C.int(*memmap.PtrUint32(0x5D4594, 1090068+4*v16)), C.uchar(v40), (*C.wchar2_t)(memmap.PtrOff(0x587000, 146656)), C.uint32_t(uintptr(unsafe.Pointer(v20))+2096))
					}
				} else {
					var v37 C.uint8_t
					v21 := sub_46FB50(C.int(*memmap.PtrUint32(0x5D4594, 1084204+v17)), &v37)
					C.sub_46DC60(C.int(*memmap.PtrUint32(0x5D4594, 1090068+4*v16)), C.uchar(v37), C.int(uintptr(unsafe.Pointer(v21))))
				}
			}
			v9 = uint32(C.dword_5d4594_1090120)
		} else if v9 == 1 {
			C.sub_46FFD0()
			v9 = uint32(C.dword_5d4594_1090120)
		}
		var v22 *C.wchar2_t
		switch v9 {
		case 1, 2, 4, 5:
			switch v9 {
			case 2:
				v22 = loadStr285("TeamPlayerRank", `C:\NoxPost\src\client\Gui\guirank.c`, 1475)
			case 4:
				v22 = loadStr285("Top3", `C:\NoxPost\src\client\Gui\guirank.c`, 1479)
			case 5:
				v22 = loadStr285("WolRank", `C:\NoxPost\src\client\Gui\guirank.c`, 1483)
			case 1:
				v22 = loadStr285("Noxworld.c:Quest", `C:\NoxPost\src\client\Gui\guirank.c`, 1487)
			}
			if !bool(C.nox_common_gameFlags_check_40A5C0(1)) ||
				!bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
				if C.dword_5d4594_1090120 == 1 {
					v28 := C.nox_gui_getQuestStage_450B10()
					v23 := loadStr285("Noxworld.c:Stage", `C:\NoxPost\src\client\Gui\guirank.c`, 1499)
					nox_go_swprintf_s_d_285((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1086692)), v23, v28)
				} else {
					v29 := C.int(*memmap.PtrUint8(0x5D4594, 1090118))
					v27 := C.int(uint8(C.sub_46FEE0()))
					v24 := loadStr285("yourrank", `C:\NoxPost\src\client\Gui\guirank.c`, 1501)
					nox_go_swprintf_s_d_d_285((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1086692)), v24, v27, v29)
				}
			}
		case 3:
			v25 := C.int(0)
			if v2 != 0 {
				v33 = true
				v25 = C.int(uint8(C.sub_46FF70(C.int(rd285U32(v2, 13*4)))))
			}
			v22 = loadStr285("Teams", `C:\NoxPost\src\client\Gui\guirank.c`, 1519)
			if !bool(C.nox_common_gameFlags_check_40A5C0(1)) ||
				!bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
				v30 := C.int(*memmap.PtrUint8(0x5D4594, 1090116))
				v26 := loadStr285("yourteamrank", `C:\NoxPost\src\client\Gui\guirank.c`, 1525)
				nox_go_swprintf_s_d_d_285((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1086692)), v26, v25, v30)
			}
		default:
			v22 = (*C.wchar2_t)(unsafe.Pointer(a2p))
		}
		if v33 {
			if C.wndIsShown_nox_xxx_wndIsShown_46ACC0(C.dword_5d4594_1090100) != 0 {
				C.nox_window_set_hidden(C.dword_5d4594_1090100, 0)
			}
			C.nox_go_window_call_94_285(C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1090100))), 16385, C.int(uintptr(memmap.PtrOff(0x5D4594, 1086692))), 0)
		} else if C.wndIsShown_nox_xxx_wndIsShown_46ACC0(C.dword_5d4594_1090100) == 0 {
			C.nox_window_set_hidden(C.dword_5d4594_1090100, 1)
		}
		C.nox_go_window_call_94_285(C.int(*memmap.PtrInt32(0x5D4594, 1090104)), 16385, C.int(uintptr(unsafe.Pointer(v22))), 0)
		sub_46FC50()
		sub_46FD80()
	}
	if int32(C.dword_587000_145672) >= 0 {
		C.sub_46FAE0()
	}
	return 1
}

//export sub_46FB50
func sub_46FB50(a1 C.int, a2 *C.uint8_t) *C.wchar2_t {
	dst := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1090024))
	switch a1 {
	case 4:
		v2 := loadStr285("Ball", `C:\NoxPost\src\client\Gui\guirank.c`, 244)
		nox_go_swprintf_lt_s_285(dst, v2)
		*a2 = 4
		return dst
	case 1:
		v4 := loadStr285("King", `C:\NoxPost\src\client\Gui\guirank.c`, 250)
		nox_go_swprintf_lt_s_285(dst, v4)
		*a2 = 4
		return dst
	case 2:
		v5 := loadStr285("Flag", `C:\NoxPost\src\client\Gui\guirank.c`, 256)
		nox_go_swprintf_lt_s_285(dst, v5)
		*a2 = 7
		return dst
	case 3:
		v6 := loadStr285("Flag", `C:\NoxPost\src\client\Gui\guirank.c`, 262)
		nox_go_swprintf_lt_s_285(dst, v6)
		*a2 = 13
		return dst
	default:
		*a2 = 4
		return (*C.wchar2_t)(memmap.PtrOff(0x587000, 147724))
	}
}

//export sub_46FC50
func sub_46FC50() C.char {
	var v2 C.int
	if C.sub_40A220() != 0 && (!bool(C.nox_common_gameFlags_check_40A5C0(1)) || C.sub_40A300() != 0 ||
		C.sub_40A180(C.short(C.nox_common_gameFlags_getVal_40A5B0())) != 0) {
		ok := !bool(C.nox_common_gameFlags_check_40A5C0(1)) || C.sub_40A300() != 0
		if !ok {
			v2 = C.int(C.sub_40A180(C.short(C.nox_common_gameFlags_getVal_40A5B0())))
			ok = (uint8(v2) != 0)
		}
		if ok {
			w := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1090108)))
			if C.wndIsShown_nox_xxx_wndIsShown_46ACC0(w) != 0 {
				C.nox_window_set_hidden(w, 0)
			}
			v3 := int32(C.sub_40A230())
			v7 := (v3 % 60000) / 1000
			v6 := v3 / 60000
			v4 := loadStr285("TimeRemaining", `C:\NoxPost\src\client\Gui\guirank.c`, 352)
			nox_go_swprintf_fmt_2int_285((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1084068)), v4, C.int(v6), C.int(v7))
			v2 = C.nox_go_window_call_94_285(C.int(C.dword_5d4594_1090108), 16385, C.int(uintptr(memmap.PtrOff(0x5D4594, 1084068))), 0)
		}
	} else {
		w := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1090108)))
		v2 = C.wndIsShown_nox_xxx_wndIsShown_46ACC0(w)
		if v2 == 0 {
			v2 = C.nox_window_set_hidden(w, 1)
		}
	}
	return C.char(v2)
}

//export sub_46FD80
func sub_46FD80() C.int {
	w := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1090112)))
	if bool(C.nox_common_gameFlags_check_40A5C0(4224)) {
		result := C.wndIsShown_nox_xxx_wndIsShown_46ACC0(w)
		if result == 0 {
			result = C.nox_window_set_hidden(w, 1)
		}
		return result
	}
	if C.wndIsShown_nox_xxx_wndIsShown_46ACC0(w) != 0 {
		C.nox_window_set_hidden(w, 0)
	}
	var v2 int32
	if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
		v1 := C.short(C.nox_common_gameFlags_getVal_40A5B0())
		v2 = int32(uint16(C.nox_xxx_servGamedataGet_40A020(v1)))
	} else {
		v2 = int32(rd285U16(uintptr(unsafe.Pointer(C.nox_xxx_cliGamedataGet_416590(0))), 27*2))
	}
	v3 := loadStr285("LessonLimit", `C:\NoxPost\src\client\Gui\guirank.c`, 390)
	nox_go_swprintf_fmt_int_285((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1083972)), v3, C.int(v2))
	return C.nox_go_window_call_94_285(C.int(C.dword_5d4594_1090112), 16385, C.int(uintptr(memmap.PtrOff(0x5D4594, 1083972))), 0)
}

func nox_go_swprintf_fmt_ptr_285(dst *C.wchar2_t, fmt *C.wchar2_t, arg C.uint32_t) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), arg)
}

func nox_go_swprintf_fmt_int_285(dst *C.wchar2_t, fmt *C.wchar2_t, a C.int) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a)
}

func nox_go_swprintf_fmt_2int_285(dst *C.wchar2_t, fmt *C.wchar2_t, a C.int, b C.int) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a, b)
}

func nox_go_swprintf_lt_s_285(dst *C.wchar2_t, s *C.wchar2_t) {
	noxSwprintfG(unsafe.Pointer(dst), "<%s", s)
}

func nox_go_swprintf_s_d_285(dst *C.wchar2_t, s *C.wchar2_t, a C.int) {
	noxSwprintfG(unsafe.Pointer(dst), "%s %d", s, a)
}

func nox_go_swprintf_s_d_d_285(dst *C.wchar2_t, s *C.wchar2_t, a C.int, b C.int) {
	noxSwprintfG(unsafe.Pointer(dst), "%s %d / %d", s, a, b)
}

func nox_go_netSendLineMsg_285(pl C.int, msg *C.wchar2_t) C.int {
	return C.int(nox_xxx_netSendLineMessage_4D9EB0(unsafe.Pointer(uintptr(pl)), msg))
}

func nox_go_sub_46DC30_0_285(a1 C.int, a2 C.uchar, a3 *C.wchar2_t) {
	sub_46DC30(C.int(a1), C.uchar(a2), a3)
}

func nox_go_sub_46DC30_1_285(a1 C.int, a2 C.uchar, a3 *C.wchar2_t, arg C.uint32_t) {
	sub_46DC30(C.int(a1), C.uchar(a2), a3, arg)
}

func rankListData(height uint16, color uint32) (gui.WindowData, gui.ScrollListBoxData) {
	return gui.WindowData{Style: gui.StyleScrollListBox, TextColorVal: color,
		BgColorVal: 0x80000000, DisColorVal: 0x80000000, EnColorVal: 0x80000000,
		HlColorVal: 0x80000000, SelColorVal: 0x80000000}, gui.ScrollListBoxData{Count: 64, Line_height: height, Field_2: 1}
}
