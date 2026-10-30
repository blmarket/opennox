package legacy

/*
#include "defs.h"
extern uint32_t dword_5d4594_1098620;
extern uint32_t dword_5d4594_1098616;
extern uint32_t dword_5d4594_1047936;
extern uint32_t dword_5d4594_1047932;
extern nox_window_yyy nox_windows_arr_1093036[7];
*/
import "C"
import "github.com/opennox/opennox/v1/common/memmap"

// Functions of the messages of the trades, spells and abilities of the client, the marks of the
// sequences of the inputs, the frees of the buffers of the maps, the timeouts of the keys, and the
// shows and hides of the windows of the characters, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export sub_479820
func sub_479820(a1 C.int, a2 C.short) C.int {
	// Sends the trade a2 (0xC9, 26), and resets the trade (at 1098620).
	res := sub_479840(a2)
	C.dword_5d4594_1098620 = 0
	return res
}

//export sub_479690
func sub_479690(a1 C.int, a2, a3 C.short, a4 C.int) C.int {
	// Resets the sale (at 1098616), and sends the accept of a2 for a4 of 1, or the sale of a3 of
	// a4 (as a byte) for others than 0.
	C.dword_5d4594_1098616 = 0
	switch a4 {
	case 0:
		return 0
	case 1:
		return nox_client_tradeXxxSellAccept_4796D0(a2)
	}
	return sub_479700(a3, C.char(a4))
}

//export nox_xxx_guiSpellTargetClickCheckSend_45DBB0
func nox_xxx_guiSpellTargetClickCheckSend_45DBB0() {
	// Sends the spell (at 1047916, of the byte at 1047924) of the target of the click, if any, and
	// resets it.
	if memmap.Uint32(0x5D4594, 1047916) != 0 {
		nox_xxx_clientSendSpell_45DB20((*C.char)(memmap.PtrOff(0x5D4594, 1047916)), 1, C.char(memmap.Uint8(0x5D4594, 1047924)))
		*memmap.PtrUint32(0x5D4594, 1047916) = 0
	}
}

//export sub_4611B0
func sub_4611B0() C.int {
	// Sends the ability (at 1047936), if any, and resets it (and the one at 1047932).
	res := C.int(C.dword_5d4594_1047936)
	if res != 0 {
		res = nox_xxx_clientSendAbil_45DAF0(res)
		C.dword_5d4594_1047936 = 0
		C.dword_5d4594_1047932 = 0
	}
	return res
}

//export sub_460630
func sub_460630() {
	// Marks the sequence of the inputs (at 1049492), unless of the flag at 1049476.
	if memmap.Uint32(0x5D4594, 1049476) == 0 {
		*memmap.PtrUint32(0x5D4594, 1049492) = uint32(nox_xxx_bookGet_430B40_get_mouse_prev_seq())
	}
}

//export sub_431380
func sub_431380() {
	// Frees the buffers (at 1193348 and 1193360) of the maps.
	sub_488BA0()
	sub_4896E0()
}

//export sub_470D20
func sub_470D20(a1, a2 C.int) C.int {
	// Sets the fields 1 and 2 of the window 4 of the array to a1 and a2, and the timeout of the
	// key 17 for them different.
	res := a1
	C.nox_windows_arr_1093036[4].field_1 = C.uint32_t(a1)
	C.nox_windows_arr_1093036[4].field_2 = C.uint32_t(a2)
	if a1 != a2 {
		res = C.int(nox_xxx_setKeybTimeout_4160D0(17))
	}
	return res
}

//export sub_48D4B0
func sub_48D4B0(a1 C.int) C.int {
	// Sets the mode (at 1197304) to a1, and shows the window of the characters for 1, or hides it.
	*memmap.PtrUint32(0x5D4594, 1197304) = uint32(a1)
	if a1 == 1 {
		return sub_4C3460(0)
	}
	return sub_4C3460(1)
}
