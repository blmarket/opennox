package legacy

/*
#include <string.h>
int nox_xxx_XFerExit_4F4B90(int a1);
int nox_xxx_XFerSpellReward_4F5F30(int* a1);
void nullsub_22();
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Functions of the readinesses of the items, and the spellbooks and the exits of the maps
// generated, ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_itemCheckReadinessEffect_4E0960
func nox_xxx_itemCheckReadinessEffect_4E0960(a1 C.int) C.int {
	// The value (at 48) of the first modifier of the readiness (of its function at 40) of the
	// third and fourth ones of the data (at 692) of the item a1 (of the class 0x13001000), or 0.
	p := intPtr(a1)
	// (The C code reads the data before the check of the item.)
	v1 := (*server.ModifierInitData)(AsObjectP(p).InitData)
	if p == nil || uint32(AsObjectP(p).ObjClass)&0x13001000 == 0 {
		return 0
	}
	for _, m := range v1.Modifiers[2:4] {
		if m != nil && m.Attack40.Fnc == unsafe.Pointer(C.nullsub_22) {
			return C.int(m.Attack40.Val)
		}
	}
	return 0
}

