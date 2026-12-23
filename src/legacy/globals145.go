package legacy

/*
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Functions of the random numbers of the generation of the maps, and the parses of the data of the
// updates and the collides of the types of the objects, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

var space = internCStr(" ")

//export sub_5365B0
func sub_5365B0(a1 *C.char, a2 C.int) C.int {
	// Parses the sounds (at 36 and 40) of the words of a1.
	d := (*server.TriggerUpdateData)(intPtr(a2))
	if v := C.strtok(a1, space); v != nil {
		d.PressSound = uint32(nox_xxx_utilFindSound_40AF50(v))
	}
	if v := C.strtok(nil, space); v != nil {
		d.ReleaseSound = uint32(nox_xxx_utilFindSound_40AF50(v))
	}
	return 1
}

type collideDamage145 struct {
	Amount uint8
	_      [3]byte
	Type   uint32
}

var _ = [1]struct{}{}[4-unsafe.Offsetof(collideDamage145{}.Type)]

//export nox_xxx_collideDamageLoad_536E10
func nox_xxx_collideDamageLoad_536E10(a1 *C.char, a2 C.int) C.int {
	// Parses the amount (at 0) and the type of the damage (at 4) of the words of a1. Whether of a
	// type.
	d := (*collideDamage145)(intPtr(a2))
	d.Amount = uint8(C.atoi(C.strtok(a1, space)))
	v := nox_xxx_parseDamageTypeByName_4E0A00(C.strtok(nil, space))
	d.Type = uint32(v)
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
	s := unsafe.Slice(a2, 2)
	s[0] = C.atoi(C.strtok(a1, space))
	s[1] = C.atoi(C.strtok(a1, space))
	return 1
}
