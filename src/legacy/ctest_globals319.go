package legacy

/*
#include <stdlib.h>
#include "defs.h"
#include "GAME1.h"
#include "GAME4.h"

extern uint32_t dword_5d4594_1599480;
extern uint32_t dword_5d4594_1599476;
extern uint32_t dword_5d4594_3835396;
extern uint32_t dword_5d4594_1599596;
extern void* dword_5d4594_1599540;
extern void* dword_5d4594_1599532;
extern void* dword_5d4594_1599556;
extern void* dword_5d4594_1599548;
extern void* dword_5d4594_1599588;
extern void* dword_5d4594_1599592;
*/
import "C"
import "unsafe"

func g319Sub502B10() int32 {
	return int32(C.sub_502B10())
}

func g319Sub502D70(a1 int32) int32 {
	return int32(C.sub_502D70(C.int(a1)))
}

func g319MapgenSaveMap(a1 int32) int32 {
	return int32(C.nox_xxx_mapgenSaveMap_503830(C.int(a1)))
}

func g319TileAlloc(a1, a2 int32, a3 float32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_tileAllocTileInCoordList_5040A0(C.int(a1), C.int(a2), C.float(a3)))
}

func g319TileInit(a1, a2 int32) int32 {
	return int32(C.nox_xxx_tileInit_504150(C.int(a1), C.int(a2)))
}

func g319Sub504330(a1, a2 int32) int32 {
	return int32(C.sub_504330(C.int(a1), C.int(a2)))
}

func g319Sub504560(a1, a2 int32) int32 {
	return int32(C.sub_504560(C.int(a1), C.int(a2)))
}

func g319Sub504980() int32 {
	return int32(C.sub_504980())
}

func g319Sub506870(a1, a2 int32, a3 unsafe.Pointer) int8 {
	return int8(C.sub_506870(C.int(a1), C.int(a2), (*C.wchar2_t)(a3)))
}

func g319Sub5068E0(a1, a2 int32, a3 unsafe.Pointer) int8 {
	return int8(C.sub_5068E0(C.int(a1), C.int(a2), (*C.wchar2_t)(a3)))
}

func g319Sub509120(a1 unsafe.Pointer, a2 int32, a3 unsafe.Pointer) {
	C.sub_509120((*C.uint32_t)(a1), C.int(a2), (*C.char)(a3))
}

func g319Sub5096F0() int32 {
	return int32(C.sub_5096F0())
}

func g319SetMapgenState(v480, v476, v396, v596 uint32, p540, p532, p556, p548 unsafe.Pointer) {
	C.dword_5d4594_1599480 = C.uint32_t(v480)
	C.dword_5d4594_1599476 = C.uint32_t(v476)
	C.dword_5d4594_3835396 = C.uint32_t(v396)
	C.dword_5d4594_1599596 = C.uint32_t(v596)
	C.dword_5d4594_1599540 = p540
	C.dword_5d4594_1599532 = p532
	C.dword_5d4594_1599556 = p556
	C.dword_5d4594_1599548 = p548
}

func g319GetTileListHead() unsafe.Pointer {
	return C.dword_5d4594_1599556
}

func g319Clear502B10Path() {
	if C.dword_5d4594_1599588 != nil {
		*(*byte)(C.dword_5d4594_1599588) = 0
	}
}

func g319SetGameFlags(flags uint32) {
	C.nox_xxx_setGameFlags_40A4D0(C.uint(flags))
}

func g319UnsetGameFlags(flags uint32) {
	C.nox_common_gameFlags_unset_40A540(C.uint(flags))
}

func g319CFree(p unsafe.Pointer) {
	C.free(p)
}
