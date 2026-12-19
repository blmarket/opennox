package legacy

/*
#include <stdlib.h>
#include "GAME1.h"
#include "client__draw__staticdraw.h"

// A callback for the tests: it records its arguments.
static int ctest_cb_a, ctest_cb_b;
static int ctest_cb(int a, int b) {
	ctest_cb_a = a;
	ctest_cb_b = b;
	return 0;
}
static void* ctest_cb_ptr() { return ctest_cb; }
static int ctest_cb_get(int i) {
	int v = i ? ctest_cb_b : ctest_cb_a;
	if (i) {
		ctest_cb_b = 0;
	} else {
		ctest_cb_a = 0;
	}
	return v;
}
// A callback of 6 arguments for the tests: it logs them (with the two ints at a6), and changes the
// first int at a6.
static int ctest_cb6_log[64 * 7], ctest_cb6_n;
static void ctest_cb6(int a1, int a2, int a3, int a4, int a5, int* a6) {
	if (ctest_cb6_n < 64) {
		int* p = &ctest_cb6_log[7 * ctest_cb6_n];
		p[0] = a1;
		p[1] = a2;
		p[2] = a3;
		p[3] = a4;
		p[4] = a5;
		p[5] = a6[0];
		p[6] = a6[1];
	}
	ctest_cb6_n++;
	a6[0] = a6[0] * 3 + a6[1] + ctest_cb6_n;
}
static void* ctest_cb6_ptr() { return ctest_cb6; }
static int ctest_cb6_get(int i) { return ctest_cb6_log[i]; }
static int ctest_cb6_reset() {
	int n = ctest_cb6_n;
	ctest_cb6_n = 0;
	return n;
}
*/
import "C"
import "unsafe"

// Calls of C functions for the unit tests, which cannot use cgo. They call the functions by their
// C names, so the tests check the C code, and then the Go code that replaces it under the same names.

func ctestCliCanTalkMB(s *uint16) int {
	return int(C.nox_xxx_cliCanTalkMB_4100F0((*C.short)(unsafe.Pointer(s))))
}

func ctestWallSecretNext(p *int32) int32 {
	return int32(C.nox_xxx_wallSecretNext_410790((*C.int)(unsafe.Pointer(p))))
}

func ctestSub4113A0(a *[2]int32, a2 int32) int {
	return int(C.sub_4113A0((*C.int)(unsafe.Pointer(&a[0])), C.int(a2)))
}

func ctestModifNext(p unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_modifNext_4133C0((*C.obj_412ae0_t)(p)))
}

// ctestMemfile calls a thing section reader on data (in C memory), and returns its result and the
// offset it stopped at.
func ctestMemfile(fnc func(f *C.nox_memfile) C.int, data []byte) (int, int) {
	var f C.nox_memfile
	f.data = (*C.char)(unsafe.Pointer(&data[0]))
	f.size = C.int(len(data))
	f.cur = f.data
	f.end = (*C.char)(unsafe.Add(unsafe.Pointer(&data[0]), len(data))) //pointeraudit:ignore The C test file stores a one-past-end pointer.
	res := int(fnc(&f))
	return res, int(uintptr(unsafe.Pointer(f.cur)) - uintptr(unsafe.Pointer(f.data)))
}

func ctestThingReadFLOR(data []byte) (int, int) {
	return ctestMemfile(func(f *C.nox_memfile) C.int { return C.nox_thing_read_FLOR_414DB0(f) }, data)
}

func ctestThingSkipSpells(data []byte) (int, int) {
	return ctestMemfile(func(f *C.nox_memfile) C.int { return C.nox_thing_skip_spells_415100(f) }, data)
}

func ctestThingReadImage(data []byte) (int, int) {
	return ctestMemfile(func(f *C.nox_memfile) C.int { return C.nox_thing_read_image_415240(f) }, data)
}

func ctestThingReadAbility(data []byte) (int, int) {
	return ctestMemfile(func(f *C.nox_memfile) C.int { return C.nox_thing_read_ability_415320(f) }, data)
}

type ctestObj412ae0 = C.obj_412ae0_t

// ctestMemfileAt makes a memfile of data (in C memory, or nil) at the offset off.
func ctestMemfileAt(data []byte, off int) *C.nox_memfile {
	f := (*C.nox_memfile)(C.calloc(1, C.sizeof_nox_memfile))
	if data != nil {
		f.data = (*C.char)(unsafe.Pointer(&data[0]))
		f.size = C.int(len(data))
		f.cur = (*C.char)(unsafe.Add(unsafe.Pointer(&data[0]), off))       //pointeraudit:ignore Native test fixtures can position the cursor at or beyond the logical end.
		f.end = (*C.char)(unsafe.Add(unsafe.Pointer(&data[0]), len(data))) //pointeraudit:ignore The C test file stores a one-past-end pointer.
	}
	return f
}

// ctestMemfileDone frees f and returns its offset.
func ctestMemfileDone(f *C.nox_memfile) int {
	off := int(uintptr(unsafe.Pointer(f.cur)) - uintptr(unsafe.Pointer(f.data)))
	C.free(unsafe.Pointer(f))
	return off
}

// ctestMemfileReadInts reads a value of each size and sign at off, and returns them and the
// offsets after each.
func ctestMemfileReadInts(data []byte, off int) ([6]int64, [6]int) {
	var v [6]int64
	var o [6]int
	f := ctestMemfileAt(data, off)
	v[0] = int64(C.nox_memfile_read_i8(f))
	o[0] = int(uintptr(unsafe.Pointer(f.cur)) - uintptr(unsafe.Pointer(f.data)))
	v[1] = int64(C.nox_memfile_read_u8(f))
	o[1] = int(uintptr(unsafe.Pointer(f.cur)) - uintptr(unsafe.Pointer(f.data)))
	v[2] = int64(C.nox_memfile_read_i16(f))
	o[2] = int(uintptr(unsafe.Pointer(f.cur)) - uintptr(unsafe.Pointer(f.data)))
	v[3] = int64(C.nox_memfile_read_u16(f))
	o[3] = int(uintptr(unsafe.Pointer(f.cur)) - uintptr(unsafe.Pointer(f.data)))
	v[4] = int64(C.nox_memfile_read_i32(f))
	o[4] = int(uintptr(unsafe.Pointer(f.cur)) - uintptr(unsafe.Pointer(f.data)))
	v[5] = int64(C.nox_memfile_read_u32(f))
	o[5] = ctestMemfileDone(f)
	return v, o
}

func ctestMemfileSkip(data []byte, off, n int) int {
	f := ctestMemfileAt(data, off)
	C.nox_memfile_skip(f, C.int(n))
	return ctestMemfileDone(f)
}

// ctestMemfileRead reads cnt items of sz bytes at off into dst (in C memory), and returns the
// result and the offset after.
func ctestMemfileRead(dst []byte, sz uint32, cnt int32, data []byte, off int) (int, int) {
	f := ctestMemfileAt(data, off)
	r := int(C.nox_memfile_read(unsafe.Pointer(&dst[0]), C.uint(sz), C.int(cnt), f))
	return r, ctestMemfileDone(f)
}

func ctestMemfileRead64Align(dst []byte, sz, cnt int32, data []byte, off int) (int, int) {
	f := ctestMemfileAt(data, off)
	r := int(C.nox_memfile_read64align_40AD60((*C.char)(unsafe.Pointer(&dst[0])), C.int(sz), C.int(cnt), f))
	return r, ctestMemfileDone(f)
}

// ctestCallback is a C function that records its two int arguments, and ctestCallbackArgs returns
// and resets them.
func ctestCallback() unsafe.Pointer {
	return C.ctest_cb_ptr()
}

func ctestCallbackArgs() (int32, int32) {
	return int32(C.ctest_cb_get(0)), int32(C.ctest_cb_get(1))
}

// ctestCallback6 is a C function of 6 arguments that logs them (with the two ints at its last
// one), and changes the first int at its last one. ctestCallback6Log returns and resets the log.
func ctestCallback6() unsafe.Pointer {
	return C.ctest_cb6_ptr()
}

func ctestCallback6Log() [][7]int32 {
	n := int(C.ctest_cb6_reset())
	res := make([][7]int32, min(n, 64))
	for i := range res {
		for j := range res[i] {
			res[i][j] = int32(C.ctest_cb6_get(C.int(7*i + j)))
		}
	}
	return res
}

// Offsets of fields of nox_object_t.
var (
	ctestObjectSize       = int(unsafe.Sizeof(C.nox_object_t{}))
	ctestObjectNetCode    = int(unsafe.Offsetof(C.nox_object_t{}.net_code))
	ctestObjectTypInd     = int(unsafe.Offsetof(C.nox_object_t{}.typ_ind))
	ctestObjectInitData   = int(unsafe.Offsetof(C.nox_object_t{}.init_data))
	ctestObjectHealthData = int(unsafe.Offsetof(C.nox_object_t{}.health_data))
	ctestObjectUseData    = int(unsafe.Offsetof(C.nox_object_t{}.use_data))
	ctestObjectNext       = int(unsafe.Offsetof(C.nox_object_t{}.object_next))
	ctestObjectPrev       = int(unsafe.Offsetof(C.nox_object_t{}.object_prev))
)

// ctestCalloc allocates n zeroed bytes of C memory, for the C code to free, and ctestFree frees C
// memory that the C code allocated.
func ctestCalloc(n int) unsafe.Pointer {
	return C.calloc(1, C.size_t(n))
}

func ctestFree(p unsafe.Pointer) {
	C.free(p)
}

// Sizes of C structs.
var (
	ctestWindowSize   = int(unsafe.Sizeof(C.nox_window{}))
	ctestDrawableSize = int(unsafe.Sizeof(C.nox_drawable{}))
	ctestPlayerSize   = int(unsafe.Sizeof(C.nox_playerInfo{}))
	ctestRoomSize     = int(unsafe.Sizeof(C.nox_mapgen_room_t{}))
	ctestDecorSize    = int(unsafe.Sizeof(C.nox_mapgen_decor_t{}))
	ctestWndDataSize  = int(unsafe.Sizeof(C.nox_window_data{}))
	ctestTeamMembers  = int(unsafe.Offsetof(C.nox_player_team_t{}.members))
)

// ctestStaticDraws are the draw functions of static sprites.
func ctestStaticDraws() (unsafe.Pointer, unsafe.Pointer) {
	return C.nox_thing_static_draw, C.nox_thing_static_random_draw
}
