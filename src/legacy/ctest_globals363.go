package legacy

/*
#include "GAME4_2.h"
extern uint32_t dword_5d4594_2487620,dword_5d4594_2487624,dword_5d4594_2487628,dword_5d4594_2487632;
extern uint32_t dword_5d4594_2487652,dword_5d4594_2487656;
*/
import "C"
import "unsafe"

func g363Vars() []unsafe.Pointer {
	return []unsafe.Pointer{unsafe.Pointer(&C.dword_5d4594_2487620), unsafe.Pointer(&C.dword_5d4594_2487624), unsafe.Pointer(&C.dword_5d4594_2487628), unsafe.Pointer(&C.dword_5d4594_2487632), unsafe.Pointer(&C.dword_5d4594_2487652), unsafe.Pointer(&C.dword_5d4594_2487656)}
}
func g363Start(p unsafe.Pointer) int {
	return int(C.nox_xxx_mapGen_InPrefab1_525D20(C.int(uintptr(p))))
}
func g363Finish(p unsafe.Pointer) int {
	return int(C.nox_xxx_mapGen_InPrefab2_5266F0(C.int(uintptr(p))))
}
func g363Place(p unsafe.Pointer) int {
	return int(C.nox_xxx_mapGenPlacePrefabs_526830(C.int(uintptr(p))))
}
func g363Read(p, f unsafe.Pointer) int {
	return int(C.sub_5262F0(C.int(uintptr(p)), (*C.nox_mapgen_prefab_t)(f)))
}
func g363Nearest(f unsafe.Pointer, side int) unsafe.Pointer {
	return intPtr(C.sub_526550((*C.nox_mapgen_prefab_t)(f), C.int(side)))
}
