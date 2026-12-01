package legacy

/*
#include <string.h>
#include "defs.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME2.h"
#include "client__gui__window.h"
#include "client__gui__servopts__access.h"

extern uint32_t dword_5d4594_1045460;
extern uint32_t dword_5d4594_1045464;
extern uint32_t dword_5d4594_1045468;
extern uint32_t dword_5d4594_1045516;
extern uint32_t dword_5d4594_1045520;
extern uint32_t dword_5d4594_1045528;
extern uint32_t dword_5d4594_1045532;
extern uint32_t dword_5d4594_1045536;
extern uint32_t dword_5d4594_1045540;
extern uint32_t dword_5d4594_1045544;
extern uint32_t dword_5d4594_1045548;
extern uint32_t dword_5d4594_1045552;
extern uint32_t dword_5d4594_1045556;
extern uint32_t dword_5d4594_1045576;
extern uint32_t dword_5d4594_1045580;
extern uint32_t dword_5d4594_1045584;
extern uint32_t dword_5d4594_1045588;
extern uint32_t dword_5d4594_1045596;
extern uint32_t dword_5d4594_1045684;
extern uint32_t dword_5d4594_1045688;
extern uint32_t dword_5d4594_1045692;
extern uint32_t dword_5d4594_1045432;

static wchar2_t g321_text_buf[64];
static wchar2_t g321_set_buf[64];
static wchar2_t g321_item0[16] = {'A','l','i','c','e',0};
static wchar2_t g321_item1[16] = {'B','o','b',0};
static int g321_sel_arr[4] = {-1, -1, -1, -1};
static int g321_call_log[64];
static int g321_call_cnt = 0;

static int g321_stub_field94(nox_window* win, int msg, int a3, int a4) {
	if (g321_call_cnt < 60) {
		g321_call_log[g321_call_cnt++] = win ? win->id : -1;
		g321_call_log[g321_call_cnt++] = msg;
	}
	if (msg == 16413) {
		return (int)(uintptr_t)g321_text_buf;
	}
	if (msg == 16414) {
		if (a3) {
			nox_wcscpy(g321_set_buf, (const wchar2_t*)(uintptr_t)a3);
		} else {
			g321_set_buf[0] = 0;
		}
		return 1;
	}
	if (msg == 16404) {
		return (int)(uintptr_t)g321_sel_arr;
	}
	if (msg == 16406) {
		if (a3 == 0) return (int)(uintptr_t)g321_item0;
		return (int)(uintptr_t)g321_item1;
	}
	return 0;
}

static void g321_attach_stub(nox_window* w) {
	w->field_94 = g321_stub_field94;
}
static wchar2_t* g321_get_text_buf(void) { return g321_text_buf; }
static wchar2_t* g321_get_set_buf(void) { return g321_set_buf; }
static int* g321_get_sel_arr(void) { return g321_sel_arr; }
static int* g321_get_call_log(void) { return g321_call_log; }
static int g321_get_call_cnt(void) { return g321_call_cnt; }
static void g321_reset_call_cnt(void) { g321_call_cnt = 0; }
*/
import "C"
import "unsafe"

func g321Sub4533D0(a1, a2, a3, a4 int32) int32 {
	return int32(C.sub_4533D0(C.int(a1), C.int(a2), C.int(a3), C.int(a4)))
}

func g321GuiServerAccessLoad(a1 int32) int32 {
	return int32(C.nox_xxx_guiServerAccessLoad_4541D0(C.int(a1)))
}

func g321WindowAccessProc(a1, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(C.nox_xxx_windowAccessProc_454BA0(C.int(a1), C.int(a2), (*C.int)(a3), C.int(a4)))
}

func g321Sub455770() int32 {
	return int32(C.sub_455770())
}

func g321Sub455800() unsafe.Pointer {
	return unsafe.Pointer(C.sub_455800())
}

func g321Sub455950(a1 unsafe.Pointer) {
	C.sub_455950((*C.wchar2_t)(a1))
}

func g321Sub4559B0(a1 unsafe.Pointer) int32 {
	return int32(C.sub_4559B0((*C.wchar2_t)(a1)))
}

func g321Sub456500() int32 {
	return int32(C.sub_456500())
}

func g321AttachStub(w unsafe.Pointer) {
	C.g321_attach_stub((*C.nox_window)(w))
}

func g321SetStubText(s string) {
	buf := (*[64]C.wchar2_t)(unsafe.Pointer(C.g321_get_text_buf()))
	for i := 0; i < len(s) && i < 63; i++ {
		buf[i] = C.wchar2_t(s[i])
	}
	n := len(s)
	if n > 63 {
		n = 63
	}
	buf[n] = 0
}

func g321GetSetBuf() []uint16 {
	buf := (*[64]C.wchar2_t)(unsafe.Pointer(C.g321_get_set_buf()))
	var out []uint16
	for i := 0; i < 64 && buf[i] != 0; i++ {
		out = append(out, uint16(buf[i]))
	}
	return out
}

func g321SetSel(vals ...int32) {
	arr := (*[4]C.int)(unsafe.Pointer(C.g321_get_sel_arr()))
	for i := 0; i < 4; i++ {
		if i < len(vals) {
			arr[i] = C.int(vals[i])
		} else {
			arr[i] = -1
		}
	}
}

func g321ResetLog() {
	C.g321_reset_call_cnt()
}

func g321GetLog() []int32 {
	n := int(C.g321_get_call_cnt())
	log := (*[64]C.int)(unsafe.Pointer(C.g321_get_call_log()))
	out := make([]int32, n)
	for i := 0; i < n; i++ {
		out[i] = int32(log[i])
	}
	return out
}

func g321GetAccessState() ([]byte, []byte) {
	p1 := unsafe.Pointer(C.sub_416630())
	p2 := unsafe.Pointer(C.sub_416640())
	b1 := unsafe.Slice((*byte)(p1), 16)
	b2 := unsafe.Slice((*byte)(p2), 112)
	return b1, b2
}

func g321SetAccessGlobals(root, w520, w528, w532, w536, w540, w556, w576, w580, w584, w588 uint32) {
	C.dword_5d4594_1045516 = C.uint32_t(root)
	C.dword_5d4594_1045520 = C.uint32_t(w520)
	C.dword_5d4594_1045528 = C.uint32_t(w528)
	C.dword_5d4594_1045532 = C.uint32_t(w532)
	C.dword_5d4594_1045536 = C.uint32_t(w536)
	C.dword_5d4594_1045540 = C.uint32_t(w540)
	C.dword_5d4594_1045556 = C.uint32_t(w556)
	C.dword_5d4594_1045576 = C.uint32_t(w576)
	C.dword_5d4594_1045580 = C.uint32_t(w580)
	C.dword_5d4594_1045584 = C.uint32_t(w584)
	C.dword_5d4594_1045588 = C.uint32_t(w588)
}

func g321Get596() uint32 {
	return uint32(C.dword_5d4594_1045596)
}

func g321SetAudioOff() {
	C.dword_5d4594_1045432 = 0
}

func g321Set4533D0Globals(v460, v464, v468 uint32) {
	C.dword_5d4594_1045460 = C.uint32_t(v460)
	C.dword_5d4594_1045464 = C.uint32_t(v464)
	C.dword_5d4594_1045468 = C.uint32_t(v468)
}

func g321Set456500Globals(v684, v688, v692 uint32) {
	C.dword_5d4594_1045684 = C.uint32_t(v684)
	C.dword_5d4594_1045688 = C.uint32_t(v688)
	C.dword_5d4594_1045692 = C.uint32_t(v692)
}
