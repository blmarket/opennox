package legacy

/*
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include "defs.h"
#include "GAME4_2.h"
extern uint32_t dword_5d4594_2487524;
*/
import "C"
import "unsafe"

func g353GenReadSpellSet(dst, f unsafe.Pointer) int32 {
	return int32(C.nox_xxx_genReadSpellSet_51EFB0(C.int(uintptr(dst)), (*C.FILE)(f)))
}

func g353GenReadWeaponSet(dst, f unsafe.Pointer) int32 {
	return int32(C.nox_xxx_genReadWeaponSet_51F030(C.int(uintptr(dst)), (*C.FILE)(f)))
}

func g353Sub51F230(item, f unsafe.Pointer) int32 {
	return int32(C.sub_51F230((*C.nox_mapgen_itemSet_t)(item), (*C.FILE)(f)))
}

func g353GenReadArmorSet(dst, f unsafe.Pointer) int32 {
	return int32(C.nox_xxx_genReadArmorSet_51F640(C.int(uintptr(dst)), (*C.FILE)(f)))
}

func g353GenReadExit(dst, f unsafe.Pointer) int32 {
	return int32(C.nox_xxx_genReadExit_51F800(C.int(uintptr(dst)), (*C.FILE)(f)))
}

func g353GenReadDecor(dst, f unsafe.Pointer) int32 {
	return int32(C.nox_xxx_genReadDecor_51F9F0((*C.uint32_t)(dst), (*C.FILE)(f)))
}

func g353GenDecorReadWallFloor(decor, f unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_genDecorReadWallFloor_51FE00((*C.nox_mapgen_decor_t)(decor), (*C.FILE)(f)))
}

func g353Sub51FEC0(wf unsafe.Pointer, kind int32, f unsafe.Pointer) int32 {
	return int32(C.sub_51FEC0((*C.nox_mapgen_wallFloor_t)(wf), C.int(kind), (*C.FILE)(f)))
}

func g353GetTmplPtr() uint32 {
	return uint32(C.dword_5d4594_2487524)
}

func g353SetTmplPtr(v uint32) {
	C.dword_5d4594_2487524 = C.uint32_t(v)
}

func g353FreeItemSetList(head unsafe.Pointer) {
	for p := (*C.nox_mapgen_itemSet_t)(head); p != nil; {
		next := p.next
		nox_xxx_mapGenFreeStr_51F1F0(p)
		p = next
	}
}
