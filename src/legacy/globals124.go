package legacy

/*
#include <stdint.h>
*/
import "C"
import "unsafe"

// Functions of the frees of the subs of the duration spells (of their lists at 104 and 108, and the
// flag 4 of the data of their objects at 72), ported to Go. They keep their C names and signatures,
// for the C code that calls them.

type durSpellUseData124 struct {
	_     [96]byte
	Flags uint32
}

var _ = [1]struct{}{}[96-unsafe.Offsetof(durSpellUseData124{}.Flags)]

//export sub_530100
func sub_530100(a1 *C.uint32_t) C.char {
	// Frees the subs of the duration spell a1 (of the lists at 108 and 104, of the nexts at 116),
	// and clears the flag 4 of the data (at 96 of the one at 736) of its object at 72. Its result is
	// the low byte of the flags, or 0.
	sp := asDurSpell(unsafe.Pointer(a1))
	for it := sp.Sub108; it != nil; {
		next := it.Next
		sub_4FE980(unsafe.Pointer(it))
		it = next
	}
	sp.Sub108 = nil
	for it := sp.Sub104; it != nil; {
		next := it.Next
		sub_4FE980(unsafe.Pointer(it))
		it = next
	}
	sp.Sub104 = nil
	if o := intPtr(C.int(sp.Field72)); o != nil {
		d := (*durSpellUseData124)(AsObjectP(o).UseData.Ptr)
		v := d.Flags &^ 4
		d.Flags = v
		return C.char(v)
	}
	return 0
}
