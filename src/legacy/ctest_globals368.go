package legacy

/*
#include "GAME4_2.h"
extern uint32_t dword_5d4594_2487708;
*/
import "C"
import "unsafe"

func door368() unsafe.Pointer { return unsafe.Pointer(&C.dword_5d4594_2487708) }
func lock368(p int32) int     { return int(C.nox_xxx_castLock_52CE90(0, 0, C.int(p), C.int(p))) }
func fireball368(p int32, level int) int {
	return int(C.nox_xxx_castFireball_52C790(0, 0, C.int(p), C.int(p), 0, C.int(level)))
}
func mark368(p, source int32, id int) int {
	if id == 0 {
		return int(C.sub_52CA80(0, 0, C.int(p), C.int(source)))
	}
	return int(C.sub_52CBD0(C.int(id), 0, C.int(p), C.int(source)))
}
func detonate368(p int32) int { return int(C.sub_52CCD0(0, 0, C.int(p))) }
