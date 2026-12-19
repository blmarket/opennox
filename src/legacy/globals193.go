package legacy

import "C"
import "unsafe"

// Functions of the objects of the net codes, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export nox_server_getObjectFromNetCode_4ECCB0
func nox_server_getObjectFromNetCode_4ECCB0(a1 C.int) *nox_object_t {
	// The object of the net code a1 (at 36, not of the flag 0x20 at 16): of the cache, else of the
	// objects (and their inventories) and the new objects, added to the cache, else of the units of
	// the players (at 2056), or none.
	if r := nox_server_netCodeCache_lookupObj_4ECD90(a1); r != 0 {
		return (*nox_object_t)(intPtr(r))
	}
	match := func(p unsafe.Pointer) bool {
		return uint8(AsObjectP(p).ObjFlags)&0x20 == 0 && AsObjectP(p).NetCode == uint32(a1)
	}
	cached := func(p unsafe.Pointer) *nox_object_t {
		nox_server_netCodeCache_addObj_4ECEA0(C.int(uintptr(p)))
		return (*nox_object_t)(p)
	}
	for o := nox_server_getFirstObject_4DA790(); o != nil; o = nox_server_getNextObject_4DA7A0(o) {
		if match(unsafe.Pointer(o)) {
			return cached(unsafe.Pointer(o))
		}
		for it := unsafe.Pointer(AsObjectP(unsafe.Pointer(o)).InvFirstItem); it != nil; it = unsafe.Pointer(AsObjectP(it).InvNextItem) {
			if match(it) {
				return cached(it)
			}
		}
	}
	for o := nox_server_getFirstObjectUninited_4DA870(); o != nil; o = nox_server_getNextObjectUninited_4DA880(o) {
		if match(unsafe.Pointer(o)) {
			return cached(unsafe.Pointer(o))
		}
	}
	for pl := nox_common_playerInfoGetFirst_416EA0(); pl != nil; pl = nox_common_playerInfoGetNext_416EE0(pl) {
		if u := unsafe.Pointer(AsPlayerP(unsafe.Pointer(pl)).PlayerUnit); u != nil && match(u) {
			return (*nox_object_t)(u)
		}
	}
	return nil
}
