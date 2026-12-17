package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_1045640;
extern uint32_t dword_5d4594_1049864;
extern uint32_t dword_5d4594_1062456;
extern uint32_t dword_5d4594_1062476;
*/
import "C"
import "unsafe"

// Functions of the timers of the volumes and pans of sounds, the hides of the children of windows by
// their ids, and the shows and hides of windows (of the cursor and the capture), ported to Go. They
// keep their C names and signatures, for the C code that calls them.

//export sub_452EE0
func sub_452EE0(a1, a2 C.int) C.int {
	// Sets the timer of the volume (at 184) of the sound a1 to the volume a2, and updates it.
	p := unsafe.Pointer(&(*soundInstance)(intPtr(a1)).Timers.Timers[0])
	sub_486320(p, int(sub_452F10(a1, a2)))
	return C.int(sub_4863B0(p))
}

//export sub_452F50
func sub_452F50(a1, a2 C.int) C.int {
	// Moves the timer of the volume (at 184) of the sound a1 to the volume a2.
	return C.int(sub_486350(unsafe.Pointer(&(*soundInstance)(intPtr(a1)).Timers.Timers[0]), int(sub_452F10(a1, a2))))
}

//export sub_452F80
func sub_452F80(a1, a2 C.int) *C.uint32_t {
	// Sets the timer of the pan (at 248) of the sound a1 to the pan a2.
	return (*C.uint32_t)(sub_486320(unsafe.Pointer(&(*soundInstance)(intPtr(a1)).Timers.Timers[2]), int(sub_452FA0(a2))))
}

//export sub_452FE0
func sub_452FE0(a1, a2 C.int) C.int {
	// Moves the timer of the pan (at 248) of the sound a1 to the pan a2.
	return C.int(sub_486350(unsafe.Pointer(&(*soundInstance)(intPtr(a1)).Timers.Timers[2]), int(sub_452FA0(a2))))
}

//export sub_46ACE0
func sub_46ACE0(a1 *C.uint, a2, a3, a4 C.int) {
	// Hides (or shows, for a4 of 0) the children of the window a1 of the ids a2 to a3.
	for i := a2; i <= a3; i++ {
		nox_window_set_hidden(nox_xxx_wndGetChildByID_46B0C0((*nox_window)(unsafe.Pointer(a1)), int(i)), int(a4))
	}
}

//export sub_456050
func sub_456050() C.int {
	// Hides the window (at 1045636) of gui_fb.wnd, of its flag (at 1045640) reset.
	C.dword_5d4594_1045640 = 0
	return sub_455F10(0)
}

//export sub_465CA0
func sub_465CA0() C.int {
	// Shows the window (at 1062476), sets the mode (at 1049864) to 5 and the cursor to 6, and
	// captures the window (at 1062456).
	nox_window_set_hidden((*nox_window)(intPtr(C.int(C.dword_5d4594_1062476))), 0)
	C.dword_5d4594_1049864 = 5
	nox_client_setCursorType_477610(6)
	return C.int(nox_xxx_wndSetCaptureMain_46ADC0((*nox_window)(intPtr(C.int(C.dword_5d4594_1062456)))))
}
