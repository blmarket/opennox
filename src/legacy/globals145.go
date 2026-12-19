package legacy

/*
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
*/
import "C"
import "unsafe"

// Functions of the random numbers of the generation of the maps, and the parses of the data of the
// updates and the collides of the types of the objects, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

var space = internCStr(" ")

//export nox_xxx_mapGenSetRngSeed_526AB0
func nox_xxx_mapGenSetRngSeed_526AB0(a1 C.uint) { nox_platform_srand(a1) }

//export nox_xxx_mapGenRandFunc_526AC0
func nox_xxx_mapGenRandFunc_526AC0(a1, a2 C.int) C.int {
	// A random number of a1 to a2 (of a division of none of the signs, as the C code).
	res := C.int(uint32(a1) + uint32((a2-a1+1)*C.int(nox_platform_rand()))/0x7FFF)
	if res > a2 {
		res = a2
	}
	return res
}

//export nox_xxx_mapGenRandFunc2_526B00
func nox_xxx_mapGenRandFunc2_526B00(a1, a2 C.int) C.int {
	// A random number of a1-a2 to a1+a2, of a distribution of a triangle.
	if a2 == 0 {
		return a1
	}
	v3 := 10000 / a2
	var v4, v5 C.int
	for {
		for {
			v4 = nox_xxx_mapGenRandFunc_526AC0(-a2, a2)
			v5 = nox_xxx_mapGenRandFunc_526AC0(0, 10000/a2)
			if v5 < v3*(a2-v4)/a2 {
				break
			}
		}
		if v5 < v3*(v4+a2)/a2 {
			break
		}
	}
	return v4 + a1
}

//export sub_5365B0
func sub_5365B0(a1 *C.char, a2 C.int) C.int {
	// Parses the sounds (at 36 and 40) of the words of a1.
	p := intPtr(a2)
	if v := C.strtok(a1, space); v != nil {
		(*[11]uint32)(p)[9] = uint32(nox_xxx_utilFindSound_40AF50(v))
	}
	if v := C.strtok(nil, space); v != nil {
		(*[11]uint32)(p)[10] = uint32(nox_xxx_utilFindSound_40AF50(v))
	}
	return 1
}

//export nox_xxx_collideDamageLoad_536E10
func nox_xxx_collideDamageLoad_536E10(a1 *C.char, a2 C.int) C.int {
	// Parses the amount (at 0) and the type of the damage (at 4) of the words of a1. Whether of a
	// type.
	p := intPtr(a2)
	*(*uint8)(p) = uint8(C.atoi(C.strtok(a1, space)))
	v := nox_xxx_parseDamageTypeByName_4E0A00(C.strtok(nil, space))
	(*[2]uint32)(p)[1] = uint32(v)
	return C.int(bool2int(v != 18))
}

//export sub_536E50
func sub_536E50(a1 *C.char, a2 *C.uint8_t) C.int {
	// Parses the number of the word of a1.
	*a2 = C.uint8_t(C.atoi(C.strtok(a1, space)))
	return 1
}

//export sub_536E80
func sub_536E80(a1 *C.char, a2 *C.int) C.int {
	// Parses the numbers (both of the first word, as the C code) of a1.
	p := unsafe.Pointer(a2)
	*a2 = C.atoi(C.strtok(a1, space))
	(*[2]uint32)(p)[1] = uint32(C.atoi(C.strtok(a1, space)))
	return 1
}
