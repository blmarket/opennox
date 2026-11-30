package legacy

/*
#include "GAME4.h"
#include "GAME1.h"
#include "GAME2.h"
#include "GAME3.h"

extern uint32_t dword_5d4594_1568868;
*/
import "C"

func ctest_4F7AB0(a1 *C.float2, a2 *C.nox_object_t) {
	C.nox_xxx_mapFindPlayerStart_4F7AB0(a1, a2)
}

func ctest_4F7EF0(a1 *C.nox_object_t) int16 {
	return int16(C.nox_xxx_playerRespawn_4F7EF0(a1))
}

func ctest_4F80C0(a1 int32, a3 *C.float2) int32 {
	return int32(C.sub_4F80C0(C.int(a1), a3))
}

func ctest317_getPlayerStartID() uint32 {
	return uint32(C.dword_5d4594_1568868)
}

func ctest317_setPlayerStartID(v uint32) {
	C.dword_5d4594_1568868 = C.uint32_t(v)
}
