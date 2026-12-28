package legacy

import (
	"github.com/opennox/opennox/v1/server"
)

// Functions of the readinesses of the items, and the spellbooks and the exits of the maps
// generated, ported to Go. They keep their C names and signatures, for the C code that calls them.

func nox_xxx_itemCheckReadinessEffect_4E0960(a1 int32) int32 {
	// The value (at 48) of the first modifier of the readiness (of its function at 40) of the
	// third and fourth ones of the data (at 692) of the item a1 (of the class 0x13001000), or 0.
	p := intPtr(a1)
	// (The C code reads the data before the check of the item.)
	v1 := (*server.ModifierInitData)(AsObjectP(p).InitData)
	if p == nil || uint32(AsObjectP(p).ObjClass)&0x13001000 == 0 {
		return 0
	}
	for _, m := range v1.Modifiers[2:4] {
		if m != nil && m.Attack40.Fnc == cptr_nullsub_22 {
			return int32(m.Attack40.Val)
		}
	}
	return 0
}

