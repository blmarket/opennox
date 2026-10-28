package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

// Functions of GAME3_3.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

// intPtr is the address the C code keeps in an int, as a pointer.
func intPtr(a C.int) unsafe.Pointer {
	return unsafe.Pointer(uintptr(a))
}

func ldU8(p unsafe.Pointer, off int) uint8 {
	return *(*uint8)(unsafe.Add(p, off))
}

func ldU16(p unsafe.Pointer, off int) uint16 {
	return *(*uint16)(unsafe.Add(p, off))
}

func ldU32(p unsafe.Pointer, off int) uint32 {
	return *(*uint32)(unsafe.Add(p, off))
}

func ldPtr(p unsafe.Pointer, off int) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Add(p, off))
}

func stU16(p unsafe.Pointer, off int, v uint16) {
	*(*uint16)(unsafe.Add(p, off)) = v
}

func stU32(p unsafe.Pointer, off int, v uint32) {
	*(*uint32)(unsafe.Add(p, off)) = v
}

//export nox_xxx_unitNeedSync_4E44F0
func nox_xxx_unitNeedSync_4E44F0(a1 *C.nox_object_t) {
	stU32(unsafe.Pointer(a1), 152, 0xFFFFFFFF)
}

//export sub_4E4500
func sub_4E4500(a1 *C.nox_object_t, a2, a3, a4 C.int) *C.int {
	p := unsafe.Pointer(a1)
	res := (*uint32)(unsafe.Add(p, 560))
	for i := 0; i < 32; i++ {
		if a4 != 0 {
			*res |= uint32(a3)
		} else {
			*res &^= uint32(a3)
		}
		v := *res
		if ldU32(p, 148)&(1<<i) != 0 {
			*res = uint32(a2) | v
		} else if v&uint32(a3) == 0 {
			*res = v &^ uint32(a2)
		}
		res = (*uint32)(unsafe.Add(unsafe.Pointer(res), 4))
	}
	return (*C.int)(unsafe.Pointer(res))
}

//export sub_4E4C00
func sub_4E4C00(item *C.nox_object_t) C.int {
	if item == nil {
		return 0
	}
	return C.int(item.net_code)
}

//export sub_4E4C10
func sub_4E4C10(item *C.nox_object_t) C.int {
	if item == nil {
		return 0
	}
	return C.int(item.typ_ind)
}

//export nox_object_getInitData_4E4C30
func nox_object_getInitData_4E4C30(item *C.nox_object_t) C.int {
	if item == nil {
		return 0
	}
	return C.int(uintptr(item.init_data))
}

//export sub_4E4C80
func sub_4E4C80(item *C.nox_object_t) C.int {
	if item == nil {
		return 0
	}
	return C.int(ldU32(unsafe.Pointer(item), 0))
}

//export sub_4E7700
func sub_4E7700(a1 C.int) C.int {
	p := intPtr(a1)
	res := ldU32(p, 340)
	for _, off := range []int{248, 120, 128, 132, 136, 148, 152} {
		res ^= ldU32(p, off)
	}
	res ^= uint32(int16(ldU16(p, 124))) ^ uint32(int16(ldU16(p, 126)))
	for _, off := range []int{108, 104, 100, 96, 92, 88, 84, 80, 76, 72, 68, 64, 60, 16, 20, 36, 40, 44, 56} {
		res ^= ldU32(p, off)
	}
	res ^= uint32(ldU16(p, 4)) ^ uint32(ldU8(p, 52))
	if v := ldPtr(p, 556); v != nil {
		res ^= uint32(ldU16(v, 0)) ^ uint32(ldU16(v, 2)) ^ uint32(ldU16(v, 4))
	}
	return C.int(res)
}

//export nox_xxx_inventoryGetFirst_4E7980
func nox_xxx_inventoryGetFirst_4E7980(a1 C.int) C.int {
	return C.int(ldU32(intPtr(a1), 504))
}

//export nox_xxx_inventoryGetNext_4E7990
func nox_xxx_inventoryGetNext_4E7990(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return C.int(ldU32(intPtr(a1), 496))
}

//export sub_4E7BC0
func sub_4E7BC0(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return C.int((ldU32(intPtr(a1), 8) >> 2) & 1)
}

//export nox_xxx_unitCountSlaves_4E7CF0
func nox_xxx_unitCountSlaves_4E7CF0(a1, a2, a3 C.int) C.int {
	if a1 == 0 || a2 == 0 || a3 == 0 {
		return 0
	}
	var n C.int
	for i := ldPtr(intPtr(a1), 516); i != nil; i = ldPtr(i, 512) {
		if uint32(a2)&ldU32(i, 8) != 0 && uint32(a3)&ldU32(i, 12) != 0 {
			n++
		}
	}
	return n
}

//export nox_xxx_inventoryCountObjects_4E7D30
func nox_xxx_inventoryCountObjects_4E7D30(a1, a2 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	var n C.int
	for i := ldPtr(intPtr(a1), 504); i != nil; i = ldPtr(i, 496) {
		if a2 == 0 || C.int(ldU16(i, 4)) == a2 && ldU8(i, 16)&0x20 == 0 {
			n++
		}
	}
	return n
}

//export sub_4E7DE0
func sub_4E7DE0(a1 C.int, item *C.nox_object_t) C.int {
	p := intPtr(a1)
	if p == nil || item == nil || ldU16(p, 4) != uint16(item.typ_ind) {
		return 0
	}
	flags := ldU32(p, 8)
	if flags&0x13001000 != 0 {
		d1, d2 := ldPtr(p, 692), item.init_data
		for i := 0; i < 4; i++ {
			if ldU32(d1, 4*i) != ldU32(d2, 4*i) {
				return 0
			}
		}
	}
	if flags&0x100 == 0 {
		return 1
	}
	u1, u2 := ldPtr(p, 736), item.use_data
	if ldU32(p, 12)&3 == 2 {
		// Equal strings.
		for i := 0; ; i++ {
			c := ldU8(u1, i)
			if c != ldU8(u2, i) {
				return 0
			}
			if c == 0 {
				return 1
			}
		}
	}
	return C.int(bool2int(ldU8(u1, 0) == ldU8(u2, 0)))
}

//export nox_xxx_collidePentagram_4EAB20
func nox_xxx_collidePentagram_4EAB20(a1 C.int) C.int {
	stU32(ldPtr(intPtr(a1), 748), 4, 1)
	return a1
}

//export nox_xxx_collideSign_4EAB40
func nox_xxx_collideSign_4EAB40(a1, a2 C.int) {
	if a2 != 0 && ldU8(intPtr(a2), 8)&4 != 0 {
		ccall.CallVoidInt2(ldPtr(intPtr(a1), 732), int(a2), int(a1))
	}
}

// observerSlave is the first object of the list from obj that is a player with the flag 0x80 at
// 1440 of its update data.
func observerSlave(obj unsafe.Pointer) C.int {
	for ; obj != nil; obj = ldPtr(obj, 512) {
		if ldU8(obj, 8)&2 != 0 && ldU8(ldPtr(obj, 748), 1440)&0x80 != 0 {
			return C.int(uintptr(obj))
		}
	}
	return 0
}

//export nox_xxx_playerObserverFindGoodSlave2_4EC3E0
func nox_xxx_playerObserverFindGoodSlave2_4EC3E0(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return observerSlave(ldPtr(intPtr(a1), 516))
}

//export nox_xxx_playerObserverFindGoodSlave_4EC420
func nox_xxx_playerObserverFindGoodSlave_4EC420(a1 C.int) C.int {
	if a1 == 0 || ldU32(intPtr(a1), 508) == 0 {
		return 0
	}
	return observerSlave(ldPtr(intPtr(a1), 512))
}

//export nox_xxx_unitRemoveChild_4EC470
func nox_xxx_unitRemoveChild_4EC470(a1 *C.nox_object_t) {
	if a1 == nil {
		return
	}
	p := unsafe.Pointer(a1)
	for v := ldPtr(p, 516); v != nil; {
		next := ldPtr(v, 512)
		stU32(v, 508, 0)
		stU32(v, 512, 0)
		v = next
	}
	stU32(p, 516, 0)
}

//export sub_4ECDE0
func sub_4ECDE0(a1 *C.uint32_t, a2 C.int) C.int {
	l, p := unsafe.Pointer(a1), intPtr(a2)
	stU32(p, 4, 0)
	head := ldU32(l, 0)
	stU32(p, 8, head)
	if head != 0 {
		stU32(intPtr(C.int(head)), 4, uint32(a2))
	} else {
		stU32(l, 4, uint32(a2))
	}
	stU32(l, 0, uint32(a2))
	return a2
}

//export sub_4ECE10
func sub_4ECE10(a1 *C.uint32_t, a2 C.int) C.int {
	l, p := unsafe.Pointer(a1), intPtr(a2)
	if v := ldPtr(p, 8); v != nil {
		stU32(v, 4, ldU32(p, 4))
	} else {
		stU32(l, 4, ldU32(p, 4))
	}
	if v := ldPtr(p, 4); v != nil {
		stU32(v, 8, ldU32(p, 8))
		return a2
	}
	res := ldU32(p, 8)
	stU32(l, 0, res)
	return C.int(res)
}

//export nox_xxx_unitDropCheckSome_4EDCD0
func nox_xxx_unitDropCheckSome_4EDCD0(a1, a2 C.int) C.int {
	v := ldU32(intPtr(a2), 16)
	return C.int(bool2int(v&0x20 != 0 || ldU8(intPtr(a1), 8)&6 == 0 || v&0x10000000 == 0))
}

//export nox_xxx_playerHP_4EE730
func nox_xxx_playerHP_4EE730(a1 C.int) {
	p := intPtr(a1)
	if p == nil || ldU8(p, 8)&4 == 0 {
		return
	}
	ud := ldPtr(p, 748)
	if ldPtr(p, 556) == nil {
		return
	}
	for i := 0; i < 32; i++ {
		stU16(ud, 12+2*i, ldU16(ldPtr(p, 556), 0))
	}
	stU16(ud, 76, ldU16(ldPtr(p, 556), 0))
}

//export nox_xxx_unitGetHP_4EE780
func nox_xxx_unitGetHP_4EE780(item *C.nox_object_t) C.short {
	if item == nil || item.health_data == nil {
		return 0
	}
	return C.short(ldU16(item.health_data, 0))
}

//export nox_xxx_unitGetMaxHP_4EE7A0
func nox_xxx_unitGetMaxHP_4EE7A0(a1 C.int) C.short {
	if a1 == 0 {
		return 0
	}
	h := ldPtr(intPtr(a1), 556)
	if h == nil {
		return 0
	}
	return C.short(ldU16(h, 4))
}

//export nox_xxx_unitSetMaxHP_4EE7C0
func nox_xxx_unitSetMaxHP_4EE7C0(a1 C.int, a2 C.short) C.int {
	if a1 == 0 {
		return 0
	}
	h := ldPtr(intPtr(a1), 556)
	if h != nil {
		stU16(h, 4, uint16(a2))
	}
	return C.int(uintptr(h))
}

//export nox_xxx_unitGetOldMana_4EEC80
func nox_xxx_unitGetOldMana_4EEC80(unit C.int) C.short {
	if unit == 0 {
		return 0
	}
	flags := ldU32(intPtr(unit), 8)
	if flags&4 != 0 { // is player
		return C.short(ldU16(ldPtr(intPtr(unit), 748), 4))
	}
	if flags&2 != 0 { // owned monster
		return 1000
	}
	return 0
}

//export nox_xxx_playerGetMaxMana_4EECB0
func nox_xxx_playerGetMaxMana_4EECB0(unit C.int) C.short {
	if unit == 0 || ldU8(intPtr(unit), 8)&4 == 0 { // is player
		return 0
	}
	return C.short(ldU16(ldPtr(intPtr(unit), 748), 8))
}

//export nox_xxx_playerSetMaxMana_4EECD0
func nox_xxx_playerSetMaxMana_4EECD0(unit C.int, amount C.short) C.int {
	if unit == 0 || ldU8(intPtr(unit), 8)&4 == 0 { // is player
		return unit
	}
	ud := ldPtr(intPtr(unit), 748)
	stU16(ud, 8, uint16(amount))
	return C.int(uintptr(ud))
}

//export nox_xxx_unitSparkInit_4F0390
func nox_xxx_unitSparkInit_4F0390(a1 C.int) *C.uint32_t {
	ud := ldPtr(intPtr(a1), 748)
	stU32(ud, 4, 32)
	stU32(ud, 0, 32)
	return (*C.uint32_t)(ud)
}

//export nox_xxx_unitBoulderInit_4F0420
func nox_xxx_unitBoulderInit_4F0420(a1 *C.uint32_t) *C.uint32_t {
	p := unsafe.Pointer(a1)
	v := ldU32(p, 60)
	stU32(p, 156, ldU32(p, 56))
	stU32(p, 160, v)
	return a1
}

//export sub_4F2570
func sub_4F2570(a1 C.int) C.int {
	return C.int(bool2int(a1 > 0 && a1 < 6))
}
