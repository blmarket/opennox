package legacy

/*
#include "GAME2_2.h"
#include "GAME1.h"
#include "GAME2.h"

extern uint32_t dword_5d4594_3798804;
*/
import "C"

func ctest_4831C0(a1, a2 int32) int16 {
	return int16(C.sub_4831C0(C.int(a1), C.int(a2)))
}

func ctest_484450(a1, a2 int32) int32 {
	return int32(C.sub_484450(C.int(a1), C.int(a2)))
}

func ctest315_getPitch() uint32 {
	return uint32(C.dword_5d4594_3798804)
}

func ctest315_setPitch(v uint32) {
	C.dword_5d4594_3798804 = C.uint32_t(v)
}
