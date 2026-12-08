package legacy

/*
#include <stdint.h>
#include <stdio.h>
#include "defs.h"
#include "GAME4_2.h"
*/
import "C"
import "unsafe"

func g352Sub51DED0() int32 {
	return int32(C.sub_51DED0())
}

func g352GoStr(p unsafe.Pointer) string {
	return GoString((*C.char)(p))
}

func g352MapSaveMap(path string, compress int32) int32 {
	cpath := CString(path)
	defer StrFree(cpath)
	return int32(C.nox_xxx_mapSaveMap_51E010(cpath, C.int(compress)))
}

func g352Map51E140() int32 {
	return int32(C.nox_xxx_map_51E140())
}

func g352MapGenSpellIdByName(name string) int32 {
	cname := CString(name)
	defer StrFree(cname)
	return int32(C.nox_xxx_mapGenSpellIdByName_51E1D0(cname))
}

func g352MapGenReadTheme(dst unsafe.Pointer, name string) int32 {
	cname := CString(name)
	defer StrFree(cname)
	return int32(C.nox_xxx_mapGenReadTheme_51E260((*C.int)(dst), C.int(uintptr(unsafe.Pointer(cname)))))
}

func g352MapGenReadLine(f, buf unsafe.Pointer) int32 {
	return int32(C.nox_xxx_mapGenReadLine_51E540((*C.FILE)(f), (*C.uint8_t)(buf)))
}

func g352Sub51E670(f unsafe.Pointer) int32 {
	return int32(C.sub_51E670((*C.FILE)(f)))
}

func g352Sub51E720(f unsafe.Pointer) int32 {
	return int32(C.sub_51E720((*C.FILE)(f)))
}

func g352Sub51E780(f unsafe.Pointer) int32 {
	return int32(C.sub_51E780((*C.FILE)(f)))
}

func g352Sub51E800(f, out unsafe.Pointer) int32 {
	return int32(C.sub_51E800(C.int(uintptr(f)), (*C.uint32_t)(out)))
}

func g352Sub51EAF0(f, out unsafe.Pointer) int32 {
	return int32(C.sub_51EAF0(C.int(uintptr(f)), (*C.uint32_t)(out)))
}

func g352GenReadAlgData(dst, f unsafe.Pointer) int32 {
	return int32(C.nox_xxx_genReadAlgData_51EBB0(C.int(uintptr(dst)), (*C.FILE)(f)))
}
