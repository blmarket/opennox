package legacy

/*
#include "defs.h"
*/
import "C"

import (
	"fmt"
	"strings"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Variadic functions of noxstring.c, GAME4_3.c, common__log.c, cgo_fs.c and client__gui__guicon.h,
// ported to Go. Go cannot export variadic functions to C, so they are called by the Go code only.
// Their formats are Go strings, or C strings (see noxFmtReader).

// noxLineMsg is the message (0xA8) of a line of text, of the flags (at 3): of chars if the text has
// no char above 0xFF (of the flag 2), or of wchar2_t otherwise (of the flag 4, or if it is in the
// flags already). Its size has the length of the text in a byte, as in the original code.
func noxLineMsg(flags byte, text []uint16) []byte {
	canTalk := true // nox_xxx_cliCanTalkMB_4100F0
	for _, c := range text {
		if c>>8 != 0 {
			canTalk = false
			break
		}
	}
	if canTalk {
		flags |= 2
	} else {
		flags |= 4
	}
	n := byte(len(text) + 1)
	msg := []byte{0xA8, 0, 0, flags, 0, 0, 0, 0, n, 0, 0}
	sz := 1
	if flags&4 != 0 {
		sz = 2
		for _, c := range text {
			msg = append(msg, byte(c), byte(c>>8))
		}
		msg = append(msg, 0, 0)
	} else {
		for _, c := range text {
			msg = append(msg, byte(c))
		}
		msg = append(msg, 0)
	}
	size := sz*int(n) + 11
	if size > len(msg) {
		msg = append(msg, make([]byte, size-len(msg))...)
	}
	return msg[:size]
}

// nox_xxx_netSendLineMessage_4D9EB0 sends the line of text (of the format and args) to the player
// of the unit a1. It returns a1 if it is not a unit of a player.
func nox_xxx_netSendLineMessage_4D9EB0(a1 unsafe.Pointer, format any, args ...any) C.int {
	if a1 == nil || ldU8(a1, 8)&4 == 0 {
		return C.int(uintptr(a1))
	}
	msg := noxLineMsg(0, noxFormat(true, noxFmtReader(true, format), args))
	pi := ldPtr(ldPtr(a1, 748), 276)
	return C.int(nox_netlist_addToMsgListCli_40EBC0(int(ldU8(pi, 2064)), 1, (*C.uchar)(unsafe.Pointer(&msg[0])), len(msg)))
}

// nox_xxx_printToAll_4D9FD0 sends the line of text (of the format and args, and of the flags a1)
// to all the players of units.
func nox_xxx_printToAll_4D9FD0(a1 int8, format any, args ...any) C.int {
	msg := noxLineMsg(byte(a1), noxFormat(true, noxFmtReader(true, format), args))
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		pi := ldPtr(ldPtr(unsafe.Pointer(u), 748), 276)
		nox_netlist_addToMsgListCli_40EBC0(int(ldU8(pi, 2064)), 1, (*C.uchar)(unsafe.Pointer(&msg[0])), len(msg))
	}
	return 0
}

// sub_46DC30 sets the text (of the format and args, into the buffer at 1089000) of the window a1
// (by sub_46DC00).
func sub_46DC30(a1 C.int, a2 C.uchar, format any, args ...any) C.int {
	buf := memmap.PtrOff(0x5D4594, 1089000)
	noxSwprintf(buf, format, args...)
	return sub_46DC00(a1, a2, C.int(uintptr(buf)))
}

// nox_ai_debug_printf_5341A0 logs the text (of the format and args, into the buffer at 2487996) of
// the AI, if it is shown.
func nox_ai_debug_printf_5341A0(format any, args ...any) {
	if !noxflags.HasEngine(noxflags.EngineShowAI) {
		return
	}
	buf := memmap.PtrOff(0x5D4594, 2487996)
	noxSprintf(buf, format, args...)
	nox_ai_debug_print((*C.char)(buf))
}

// nox_log_buf is the buffer of nox_xxx_networkLog_printf_413D30.
var nox_log_buf [512]byte

// nox_xxx_networkLog_printf_413D30 logs the text (of the format and args, into nox_log_buf) of the
// network. The text is cut to the buffer.
func nox_xxx_networkLog_printf_413D30(format any, args ...any) {
	out := noxFormat(false, noxFmtReader(false, format), args)
	n := min(len(out), len(nox_log_buf)-1)
	for i := 0; i < n; i++ {
		nox_log_buf[i] = byte(out[i])
	}
	nox_log_buf[n] = 0
	nox_xxx_networkLog_print((*C.char)(unsafe.Pointer(&nox_log_buf[0])))
}

// nox_gui_console_printBuf is the buffer of nox_gui_console_Printf_450C00.
var nox_gui_console_printBuf [512]uint16

// nox_gui_console_Printf_450C00 prints the text (of the format and args, into
// nox_gui_console_printBuf) to the console. The text is cut to the buffer.
func nox_gui_console_Printf_450C00(cl C.uchar, format any, args ...any) C.int {
	out := noxFormat(true, noxFmtReader(true, format), args)
	n := copy(nox_gui_console_printBuf[:len(nox_gui_console_printBuf)-1], out)
	nox_gui_console_printBuf[n] = 0
	return C.int(nox_gui_console_Print_450B90(cl, (*wchar2_t)(unsafe.Pointer(&nox_gui_console_printBuf[0]))))
}

// nox_fs_fprintf writes the text of the format and args (of the standard C printf, into a buffer of
// 2048 chars) to the file, and returns the result of nox_fs_fputs. Its %S is a wchar2_t string, as
// in the original (Windows) code: glibc, which the C code called, takes it for a 32-bit wchar_t one.
func nox_fs_fprintf(f *FILE, format any, args ...any) int {
	read := noxFmtReader(false, format)
	var sb strings.Builder
	next := 0
	nextArg := func() any {
		if next >= len(args) {
			panic("nox_fs_fprintf: not enough arguments")
		}
		a := args[next]
		next++
		return a
	}
	for i := 0; ; {
		ch := byte(read(i))
		i++
		if ch == 0 {
			break
		}
		if ch != '%' {
			sb.WriteByte(ch)
			continue
		}
		spec := []byte{'%'}
		for {
			ch = byte(read(i))
			i++
			if ch == 0 {
				panic("nox_fs_fprintf: unterminated format")
			}
			if strings.IndexByte("-+ #0123456789.", ch) < 0 {
				break
			}
			spec = append(spec, ch)
		}
		var arg any
		switch ch {
		case '%':
			sb.WriteByte('%')
			continue
		case 's':
			arg = GoStringP(unsafe.Pointer(uintptr(noxPrintfArg(nextArg()))))
		case 'S':
			arg = GoWStringP(unsafe.Pointer(uintptr(noxPrintfArg(nextArg()))))
			ch = 's'
		case 'd', 'i':
			arg = int32(noxPrintfArg(nextArg()))
			ch = 'd'
		case 'u':
			arg = noxPrintfArg(nextArg())
			ch = 'd'
		case 'x', 'X', 'o':
			arg = noxPrintfArg(nextArg())
		case 'c':
			arg = rune(byte(noxPrintfArg(nextArg())))
		case 'f', 'g', 'e':
			arg = noxPrintfFloat(nextArg())
		default:
			panic(fmt.Sprintf("nox_fs_fprintf: unhandled format character: '%c'", ch))
		}
		sb.WriteString(fmt.Sprintf(string(append(spec, ch)), arg))
	}
	str := sb.String()
	if len(str) > 2047 {
		str = str[:2047]
	}
	buf := append([]byte(str), 0)
	return nox_fs_fputs(f, (*C.char)(unsafe.Pointer(&buf[0])))
}
