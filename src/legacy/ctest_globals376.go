package legacy

/*
#include "defs.h"
#include "common/fs/nox_fs.h"
*/
import "C"
import "unsafe"

// ctest376SendLine calls nox_xxx_netSendLineMessage_4D9EB0 of the unit, format and arguments.
func ctest376SendLine(unit unsafe.Pointer, format unsafe.Pointer, args ...any) int32 {
	return int32(nox_xxx_netSendLineMessage_4D9EB0(unit, format, args...))
}

// ctest376PrintToAll calls nox_xxx_printToAll_4D9FD0 of the flags, format and arguments.
func ctest376PrintToAll(a1 int8, format unsafe.Pointer, args ...any) int32 {
	return int32(nox_xxx_printToAll_4D9FD0(a1, format, args...))
}

// ctest376Sub46DC30 calls sub_46DC30 of the window, a2, format and arguments.
func ctest376Sub46DC30(win unsafe.Pointer, a2 uint8, format unsafe.Pointer, args ...any) int32 {
	return int32(sub_46DC30(C.int(uintptr(win)), C.uchar(a2), format, args...))
}

// ctest376AiDebug calls nox_ai_debug_printf_5341A0 of the format and arguments.
func ctest376AiDebug(format unsafe.Pointer, args ...any) {
	nox_ai_debug_printf_5341A0(format, args...)
}

// ctest376NetLog calls nox_xxx_networkLog_printf_413D30 of the format and arguments.
func ctest376NetLog(format unsafe.Pointer, args ...any) {
	nox_xxx_networkLog_printf_413D30(format, args...)
}

// ctest376LogBuf is the buffer of nox_xxx_networkLog_printf_413D30.
func ctest376LogBuf() cmemBytes {
	return nox_log_buf[:]
}

// ctest376Fprintf creates the text file of the path, calls nox_fs_fprintf on it of each of the calls
// (of a format and arguments), and closes it. It returns the results of the calls.
func ctest376Fprintf(path unsafe.Pointer, calls ...[]any) []int32 {
	f := C.nox_fs_create_text((*C.char)(path))
	var res []int32
	for _, c := range calls {
		res = append(res, int32(nox_fs_fprintf((*FILE)(unsafe.Pointer(f)), c[0], c[1:]...)))
	}
	C.nox_fs_close(f)
	return res
}

type cmemBytes = []byte
