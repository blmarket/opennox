package legacy

/*
#include "GAME4_2.h"
*/
import "C"
import "unsafe"

func g362Grid(x, y int) int {
	pt := [2]C.uint32_t{C.uint32_t(x), C.uint32_t(y)}
	return int(C.sub_527450(&pt[0]))
}
func g362World(p unsafe.Pointer) int { return int(C.sub_527380((*C.float)(p))) }
