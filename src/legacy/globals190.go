package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the objects of the script names, and the arguments of the actions of the monsters,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

func nox_xxx_getObjectByScrName_4DA4F0(a1 *int8) *nox_object_t {
	// The first object (or item of its inventory) of the name a1, of the objects then the new
	// ones: of the whole names for names of a colon, else of the names past their colon.
	find := sub_4DA660
	if cstrchr(unsafe.Pointer(a1), ':') != nil {
		find = sub_4DA5C0
	}
	for o := nox_server_getFirstObject_4DA790(); o != nil; o = nox_server_getNextObject_4DA7A0(o) {
		if r := find(int32(uintptr(unsafe.Pointer(o))), a1); r != 0 {
			return (*nox_object_t)(intPtr(r))
		}
	}
	for o := nox_server_getFirstObjectUninited_4DA870(); o != nil; o = nox_server_getNextObjectUninited_4DA880(o) {
		if r := find(int32(uintptr(unsafe.Pointer(o))), a1); r != 0 {
			return (*nox_object_t)(intPtr(r))
		}
	}
	return nil
}

func sub_52BAF0(a1 *server.Object) int32 {
	// Resolves the arguments (of 8 bytes, at 4 of the actions of 24 bytes at 552) of the actions
	// of the stack of the monster (of its data at 748), up to its top at 544 (signed, of none of a
	// negative one): of their kinds of the table of the actions at 255604 of 0x587000 (of 16
	// bytes: their counts and kinds), the script ids of the objects (1) to the objects, and the
	// indexes of the waypoints (2) to the waypoints, or none. Its result is the data.
	ud := a1.UpdateData
	words := unsafe.Slice((*uint32)(ud), 1<<12)
	for i := 0; i <= int(int8(uint8(asMonsterUpdate(ud).AIStackInd))); i++ {
		actOff := 138 + 6*i // (552 + 24*i) / 4
		id := words[actOff]
		n := int32(memmap.Uint32(0x587000, uintptr(255604+16*id)))
		for k := int32(0); k < n; k++ {
			argOff := actOff + 1 + 2*int(k) // +4 + 8*k bytes
			v := words[argOff]
			switch memmap.Uint32(0x587000, uintptr(255608+4*(uint32(k)+4*id))) {
			case 1:
				if v != 0 {
					v = uint32(sub_4ECF10(int32(v)))
				}
			case 2:
				if v != 0 {
					v = uint32(uintptr(unsafe.Pointer(nox_server_getWaypointById_579C40(int(v)))))
				}
			}
			// (Of the other kinds, the argument is stored unchanged.)
			words[argOff] = v
		}
	}
	return int32(uintptr(ud))
}
