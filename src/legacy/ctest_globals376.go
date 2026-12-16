package legacy

/*
#include <stdint.h>
#include "defs.h"
#include "noxstring.h"
#include "common/fs/nox_fs.h"
#include "GAME4_3.h"

extern char nox_log_buf[512];
int nox_xxx_netSendLineMessage_4D9EB0(int a1, wchar2_t* a2, ...);
int nox_xxx_printToAll_4D9FD0(char a1, wchar2_t* a2, ...);
int sub_46DC30(int a1, unsigned char a2, wchar2_t* a3, ...);
void nox_xxx_networkLog_printf_413D30(char* fmt, ...);

// The variadic functions take their arguments as 32-bit stack slots (i386 cdecl).
static int ctest376_sendLine(int a1, wchar2_t* fmt, uint32_t a, uint32_t b, uint32_t c, uint32_t d) {
	return nox_xxx_netSendLineMessage_4D9EB0(a1, fmt, a, b, c, d);
}
static int ctest376_printToAll(char a1, wchar2_t* fmt, uint32_t a, uint32_t b, uint32_t c, uint32_t d) {
	return nox_xxx_printToAll_4D9FD0(a1, fmt, a, b, c, d);
}
static int ctest376_sub46DC30(int a1, unsigned char a2, wchar2_t* fmt, uint32_t a, uint32_t b, uint32_t c,
							  uint32_t d) {
	return sub_46DC30(a1, a2, fmt, a, b, c, d);
}
static void ctest376_aiDebug(char* fmt, uint32_t a, uint32_t b, uint32_t c, uint32_t d) {
	nox_ai_debug_printf_5341A0(fmt, a, b, c, d);
}
static void ctest376_netLog(char* fmt, uint32_t a, uint32_t b, uint32_t c, uint32_t d) {
	nox_xxx_networkLog_printf_413D30(fmt, a, b, c, d);
}
static int ctest376_fprintf(FILE* f, char* fmt, uint32_t a, uint32_t b, uint32_t c, uint32_t d) {
	return nox_fs_fprintf(f, fmt, a, b, c, d);
}
*/
import "C"
import "unsafe"

func ctest376Slots(args []any) [4]C.uint32_t {
	s6 := ctest375Slots(args)
	return [4]C.uint32_t{s6[0], s6[1], s6[2], s6[3]}
}

// ctest376SendLine calls nox_xxx_netSendLineMessage_4D9EB0 of the unit, format and arguments.
func ctest376SendLine(unit unsafe.Pointer, format unsafe.Pointer, args ...any) int32 {
	s := ctest376Slots(args)
	return int32(C.ctest376_sendLine(C.int(uintptr(unit)), (*C.wchar2_t)(format), s[0], s[1], s[2], s[3]))
}

// ctest376PrintToAll calls nox_xxx_printToAll_4D9FD0 of the flags, format and arguments.
func ctest376PrintToAll(a1 int8, format unsafe.Pointer, args ...any) int32 {
	s := ctest376Slots(args)
	return int32(C.ctest376_printToAll(C.char(a1), (*C.wchar2_t)(format), s[0], s[1], s[2], s[3]))
}

// ctest376Sub46DC30 calls sub_46DC30 of the window, a2, format and arguments.
func ctest376Sub46DC30(win unsafe.Pointer, a2 uint8, format unsafe.Pointer, args ...any) int32 {
	s := ctest376Slots(args)
	return int32(C.ctest376_sub46DC30(C.int(uintptr(win)), C.uchar(a2), (*C.wchar2_t)(format), s[0], s[1], s[2], s[3]))
}

// ctest376AiDebug calls nox_ai_debug_printf_5341A0 of the format and arguments.
func ctest376AiDebug(format unsafe.Pointer, args ...any) {
	s := ctest376Slots(args)
	C.ctest376_aiDebug((*C.char)(format), s[0], s[1], s[2], s[3])
}

// ctest376NetLog calls nox_xxx_networkLog_printf_413D30 of the format and arguments.
func ctest376NetLog(format unsafe.Pointer, args ...any) {
	s := ctest376Slots(args)
	C.ctest376_netLog((*C.char)(format), s[0], s[1], s[2], s[3])
}

// ctest376LogBuf is the buffer of nox_xxx_networkLog_printf_413D30.
func ctest376LogBuf() cmemBytes {
	return unsafe.Slice((*byte)(unsafe.Pointer(&C.nox_log_buf[0])), 512)
}

// ctest376Fprintf creates the text file of the path, calls nox_fs_fprintf on it of each of the calls
// (of a format and arguments), and closes it. It returns the results of the calls.
func ctest376Fprintf(path unsafe.Pointer, calls ...[]any) []int32 {
	f := C.nox_fs_create_text((*C.char)(path))
	var res []int32
	for _, c := range calls {
		s := ctest376Slots(c[1:])
		res = append(res, int32(C.ctest376_fprintf(f, (*C.char)(c[0].(unsafe.Pointer)), s[0], s[1], s[2], s[3])))
	}
	C.nox_fs_close(f)
	return res
}

type cmemBytes = []byte
