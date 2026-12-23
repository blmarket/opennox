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

//export nox_xxx_mapGenFinishSpellbook_527DB0
func nox_xxx_mapGenFinishSpellbook_527DB0(a1 C.int, a2 C.char) C.int {
	// Sets the spell a2 (at 0 of the data at 736) of the spellbook a1 (of the xfer of the rewards
	// of the spells). Whether set.
	p := intPtr(a1)
	if p == nil {
		return 0
	}
	if nox_objectTypeGetXfer(nox_xxx_getUnitName_4E39D0((*nox_object_t)(p))) != unsafe.Pointer(C.nox_xxx_XFerSpellReward_4F5F30) {
		return 0
	}
	*(*C.char)(AsObjectP(p).UseData.Ptr) = a2
	return 1
}

//export sub_527D50
func sub_527D50(a1 C.int, a2 *C.char) C.int {
	// Sets the name a2 (of 0x50 bytes at most, at 700) of the exit a1 (of the xfer of the exits).
	// Whether set.
	p := intPtr(a1)
	if p == nil || a2 == nil {
		return 0
	}
	if nox_objectTypeGetXfer(nox_xxx_getUnitName_4E39D0((*nox_object_t)(p))) != unsafe.Pointer(C.nox_xxx_XFerExit_4F4B90) {
		return 0
	}
	C.strncpy((*C.char)(AsObjectP(p).CollideData), a2, 0x50)
	return 1
}
