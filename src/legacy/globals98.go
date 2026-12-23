package legacy

import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

// Functions that set objects off (of their sounds and marks), and push the flees of monsters from
// objects, ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_objectSetOff_4E7600
func nox_xxx_objectSetOff_4E7600(obj *nox_object_t) C.int {
	// Sets the object off (of its sound 236 for the class 0x4000, if on), and marks it (of 0x40 at
	// 16) for the classes 0x10042000. Its result is its class, or its flags.
	p := unsafe.Pointer(obj)
	if uint32(AsObjectP(p).ObjFlags)&0x1000000 != 0 && uint32(AsObjectP(p).ObjClass)&0x4000 != 0 {
		nox_xxx_aud_501960(236, obj, 0, 0)
	}
	nox_xxx_unitSetOnOff_4E4670(C.int(uintptr(p)), 0)
	res := uint32(AsObjectP(p).ObjClass)
	if res&0x10042000 != 0 {
		res = uint32(AsObjectP(p).ObjFlags) | 0x40
		AsObjectP(p).ObjFlags = object.Flags(res)
	}
	return C.int(res)
}

type fleeArgs98 struct {
	From   unsafe.Pointer
	Frames uint32
}

//export nox_server_scriptFleeFrom_515F70
func nox_server_scriptFleeFrom_515F70(a1 *nox_object_t, a2 unsafe.Pointer) {
	// Pushes the flee (24) of the monster from the object (at 0 of a2) for its frames (at 4), of the
	// condition 32 (of 24) and the wait 41, unless dead (of 0x8000 at 16) or fleeing.
	p := unsafe.Pointer(a1)
	if p == nil || uint8(AsObjectP(p).ObjClass)&2 == 0 || uint32(AsObjectP(p).ObjFlags)&0x8000 != 0 || nox_xxx_checkMobAction_50A0D0(a1, 24) != 0 {
		return
	}
	args := (*fleeArgs98)(a2)
	if v := pushAction(p, 32, "nox_server_scriptFleeFrom_515F70"); v != nil {
		(*server.AIStackItem)(v).Args[0] = uintptr(24)
	}
	if v := pushAction(p, 41, "nox_server_scriptFleeFrom_515F70"); v != nil {
		(*server.AIStackItem)(v).Args[0] = uintptr(gameFrame() + args.Frames)
	}
	if v := pushAction(p, 24, "nox_server_scriptFleeFrom_515F70"); v != nil {
		(*server.AIStackItem)(v).Args[0] = uintptr(math.Float32bits(AsObjectP(args.From).PosVec.X))
		(*server.AIStackItem)(v).Args[1] = uintptr(math.Float32bits(AsObjectP(args.From).PosVec.Y))
		(*server.AIStackItem)(v).Args[2] = uintptr(0)
	}
}
