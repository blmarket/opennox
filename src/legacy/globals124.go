package legacy

/*
#include <stdint.h>
*/
import "C"
import "unsafe"

// Functions of the frees of the subs of the duration spells (of their lists at 104 and 108, and the
// flag 4 of the data of their objects at 72), ported to Go. They keep their C names and signatures,
// for the C code that calls them.

//export sub_530100
func sub_530100(a1 *C.uint32_t) C.char {
	// Frees the subs of the duration spell a1 (of the lists at 108 and 104, of the nexts at 116),
	// and clears the flag 4 of the data (at 96 of the one at 736) of its object at 72. Its result is
	// the low byte of the flags, or 0.
	p := unsafe.Pointer(a1)
	for it := (*[28]unsafe.Pointer)(p)[27]; it != nil; {
		next := (*[30]unsafe.Pointer)(it)[29]
		sub_4FE980(it)
		it = next
	}
	(*[28]uint32)(p)[27] = 0
	for it := (*[28]unsafe.Pointer)(p)[26]; it != nil; {
		next := (*[30]unsafe.Pointer)(it)[29]
		sub_4FE980(it)
		it = next
	}
	(*[28]uint32)(p)[26] = 0
	if o := (*[19]unsafe.Pointer)(p)[18]; o != nil {
		d := AsObjectP(o).UseData.Ptr
		v := (*[25]uint32)(d)[24] &^ 4
		(*[25]uint32)(d)[24] = v
		return C.char(v)
	}
	return 0
}
