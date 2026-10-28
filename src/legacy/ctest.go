package legacy

/*
#include "defs.h"
#include "memfile.h"
#include "GAME1.h"
*/
import "C"
import "unsafe"

// Calls of C functions for the unit tests, which cannot use cgo. They call the functions by their
// C names, so the tests check the C code, and then the Go code that replaces it under the same names.

func ctestCliCanTalkMB(s *uint16) int {
	return int(C.nox_xxx_cliCanTalkMB_4100F0((*C.short)(unsafe.Pointer(s))))
}

func ctestWallSecretNext(p *int32) int32 {
	return int32(C.nox_xxx_wallSecretNext_410790((*C.int)(unsafe.Pointer(p))))
}

func ctestSub4113A0(a *[2]int32, a2 int32) int {
	return int(C.sub_4113A0((*C.int)(unsafe.Pointer(&a[0])), C.int(a2)))
}

func ctestModifNext(p unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_modifNext_4133C0((*C.obj_412ae0_t)(p)))
}

// ctestMemfile calls a thing section reader on data (in C memory), and returns its result and the
// offset it stopped at.
func ctestMemfile(fnc func(f *C.nox_memfile) C.int, data []byte) (int, int) {
	var f C.nox_memfile
	f.data = (*C.char)(unsafe.Pointer(&data[0]))
	f.size = C.int(len(data))
	f.cur = f.data
	f.end = (*C.char)(unsafe.Add(unsafe.Pointer(&data[0]), len(data)))
	res := int(fnc(&f))
	return res, int(uintptr(unsafe.Pointer(f.cur)) - uintptr(unsafe.Pointer(f.data)))
}

func ctestThingReadFLOR(data []byte) (int, int) {
	return ctestMemfile(func(f *C.nox_memfile) C.int { return C.nox_thing_read_FLOR_414DB0(f) }, data)
}

func ctestThingSkipSpells(data []byte) (int, int) {
	return ctestMemfile(func(f *C.nox_memfile) C.int { return C.nox_thing_skip_spells_415100(f) }, data)
}

func ctestThingReadImage(data []byte) (int, int) {
	return ctestMemfile(func(f *C.nox_memfile) C.int { return C.nox_thing_read_image_415240(f) }, data)
}

func ctestThingReadAbility(data []byte) (int, int) {
	return ctestMemfile(func(f *C.nox_memfile) C.int { return C.nox_thing_read_ability_415320(f) }, data)
}

type ctestObj412ae0 = C.obj_412ae0_t
