package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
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
	AsObjectP(unsafe.Pointer(a1)).Field38 = 0xFFFFFFFF
}

//export sub_4E4500
func sub_4E4500(a1 *C.nox_object_t, a2, a3, a4 C.int) *C.int {
	obj := AsObjectP(unsafe.Pointer(a1))
	for i := range obj.Field140 {
		if a4 != 0 {
			obj.Field140[i] |= uint32(a3)
		} else {
			obj.Field140[i] &^= uint32(a3)
		}
		v := obj.Field140[i]
		if obj.Field37&(1<<i) != 0 {
			obj.Field140[i] = uint32(a2) | v
		} else if v&uint32(a3) == 0 {
			obj.Field140[i] = v &^ uint32(a2)
		}
	}
	return (*C.int)(unsafe.Pointer(&obj.Init))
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
	return C.int(uintptr(AsObjectP(unsafe.Pointer(item)).IDPtr))
}

//export sub_4E7700
func sub_4E7700(a1 C.int) C.int {
	o := AsObjectP(intPtr(a1))
	res := o.Buffs ^ o.Field62[0] ^ math.Float32bits(o.Mass) ^ o.Field32 ^ o.Field33 ^ o.Field34 ^ o.Field37 ^ o.Field38
	res ^= uint32(int16(o.Direction1)) ^ uint32(int16(o.Direction2))
	for _, v := range [...]float32{o.Field27, o.ZVal, o.Pos24.Y, o.Pos24.X, o.ForceVec.Y, o.ForceVec.X, o.VelVec.Y, o.VelVec.X, o.PrevPos.Y, o.PrevPos.X, o.NewPos.Y, o.NewPos.X, o.PosVec.Y, o.PosVec.X} {
		res ^= math.Float32bits(v)
	}
	res ^= uint32(o.ObjFlags) ^ o.Field5 ^ o.NetCode ^ o.Extent ^ uint32(o.ScriptIDVal) ^ uint32(o.TypeInd) ^ uint32(o.TeamVal.ID)
	if h := o.HealthData; h != nil {
		res ^= uint32(h.Cur) ^ uint32(h.Field2) ^ uint32(h.Max)
	}
	return C.int(res)
}

//export nox_xxx_inventoryGetFirst_4E7980
func nox_xxx_inventoryGetFirst_4E7980(a1 C.int) C.int {
	return C.int(uintptr(AsObjectP(intPtr(a1)).InvFirstItem.CObj()))
}

//export nox_xxx_inventoryGetNext_4E7990
func nox_xxx_inventoryGetNext_4E7990(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return C.int(uintptr(AsObjectP(intPtr(a1)).InvNextItem.CObj()))
}

//export sub_4E7BC0
func sub_4E7BC0(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return C.int((AsObjectP(intPtr(a1)).ObjClass >> 2) & 1)
}

//export nox_xxx_unitCountSlaves_4E7CF0
func nox_xxx_unitCountSlaves_4E7CF0(a1, a2, a3 C.int) C.int {
	if a1 == 0 || a2 == 0 || a3 == 0 {
		return 0
	}
	var n C.int
	for i := AsObjectP(intPtr(a1)).Field129; i != nil; i = i.Field128 {
		if uint32(a2)&uint32(i.ObjClass) != 0 && uint32(a3)&uint32(i.ObjSubClass) != 0 {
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
	for i := AsObjectP(intPtr(a1)).InvFirstItem; i != nil; i = i.InvNextItem {
		if a2 == 0 || C.int(i.TypeInd) == a2 && i.ObjFlags&0x20 == 0 {
			n++
		}
	}
	return n
}

//export sub_4E7DE0
func sub_4E7DE0(a1 C.int, item *C.nox_object_t) C.int {
	p := AsObjectP(intPtr(a1))
	if p == nil || item == nil || p.TypeInd != uint16(item.typ_ind) {
		return 0
	}
	if p.ObjClass&0x13001000 != 0 && *(*[4]uint32)(p.InitData) != *(*[4]uint32)(item.init_data) {
		return 0
	}
	if p.ObjClass&0x100 == 0 {
		return 1
	}
	u1, u2 := p.UseData.Ptr, item.use_data
	if p.ObjSubClass&3 == 2 {
		return C.int(bool2int(cStrcmp((*C.char)(u1), (*C.char)(u2)) == 0))
	}
	return C.int(bool2int(*(*byte)(u1) == *(*byte)(u2)))
}

//export nox_xxx_collidePentagram_4EAB20
func nox_xxx_collidePentagram_4EAB20(a1 C.int) C.int {
	(*[2]uint32)(AsObjectP(intPtr(a1)).UpdateData)[1] = 1
	return a1
}

//export nox_xxx_collideSign_4EAB40
func nox_xxx_collideSign_4EAB40(a1, a2 C.int) {
	if a2 != 0 && AsObjectP(intPtr(a2)).ObjClass&4 != 0 {
		ccall.CallVoidInt2(AsObjectP(intPtr(a1)).Use.Ptr, int(a2), int(a1))
	}
}

func observerSlave(obj *server.Object) C.int {
	for ; obj != nil; obj = obj.Field128 {
		if obj.ObjClass&2 != 0 && (*server.MonsterUpdateData)(obj.UpdateData).StatusFlags&0x80 != 0 {
			return C.int(uintptr(obj.CObj()))
		}
	}
	return 0
}

//export nox_xxx_playerObserverFindGoodSlave2_4EC3E0
func nox_xxx_playerObserverFindGoodSlave2_4EC3E0(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return observerSlave(AsObjectP(intPtr(a1)).Field129)
}

//export nox_xxx_playerObserverFindGoodSlave_4EC420
func nox_xxx_playerObserverFindGoodSlave_4EC420(a1 C.int) C.int {
	if a1 == 0 || AsObjectP(intPtr(a1)).ObjOwner == nil {
		return 0
	}
	return observerSlave(AsObjectP(intPtr(a1)).Field128)
}

//export nox_xxx_unitRemoveChild_4EC470
func nox_xxx_unitRemoveChild_4EC470(a1 *C.nox_object_t) {
	if a1 == nil {
		return
	}
	p := AsObjectP(unsafe.Pointer(a1))
	for v := p.Field129; v != nil; {
		next := v.Field128
		v.ObjOwner = nil
		v.Field128 = nil
		v = next
	}
	p.Field129 = nil
}

type legacyChain struct{ first, last *legacyLink }
type legacyLink struct {
	value      uint32
	prev, next *legacyLink
}

//export sub_4ECDE0
func sub_4ECDE0(a1 *C.uint32_t, a2 C.int) C.int {
	l, p := (*legacyChain)(unsafe.Pointer(a1)), (*legacyLink)(intPtr(a2))
	p.prev = nil
	p.next = l.first
	if l.first != nil {
		l.first.prev = p
	} else {
		l.last = p
	}
	l.first = p
	return a2
}

//export sub_4ECE10
func sub_4ECE10(a1 *C.uint32_t, a2 C.int) C.int {
	l, p := (*legacyChain)(unsafe.Pointer(a1)), (*legacyLink)(intPtr(a2))
	if p.next != nil {
		p.next.prev = p.prev
	} else {
		l.last = p.prev
	}
	if p.prev != nil {
		p.prev.next = p.next
		return a2
	}
	l.first = p.next
	return C.int(uintptr(unsafe.Pointer(p.next)))
}

//export nox_xxx_unitDropCheckSome_4EDCD0
func nox_xxx_unitDropCheckSome_4EDCD0(a1, a2 C.int) C.int {
	v := AsObjectP(intPtr(a2)).ObjFlags
	return C.int(bool2int(v&0x20 != 0 || AsObjectP(intPtr(a1)).ObjClass&6 == 0 || v&0x10000000 == 0))
}

//export nox_xxx_playerHP_4EE730
func nox_xxx_playerHP_4EE730(a1 C.int) {
	p := AsObjectP(intPtr(a1))
	if p == nil || p.ObjClass&4 == 0 || p.HealthData == nil {
		return
	}
	// The native HP history spans words 3 through the low half of word 19.
	history := (*struct {
		prefix [12]byte
		hp     [33]uint16
	})(p.UpdateData)
	for i := range history.hp {
		history.hp[i] = p.HealthData.Cur
	}
}

//export nox_xxx_unitGetHP_4EE780
func nox_xxx_unitGetHP_4EE780(item *C.nox_object_t) C.short {
	if item == nil || item.health_data == nil {
		return 0
	}
	return C.short(AsObjectP(unsafe.Pointer(item)).HealthData.Cur)
}

//export nox_xxx_unitGetMaxHP_4EE7A0
func nox_xxx_unitGetMaxHP_4EE7A0(a1 C.int) C.short {
	if a1 == 0 {
		return 0
	}
	h := AsObjectP(intPtr(a1)).HealthData
	if h == nil {
		return 0
	}
	return C.short(h.Max)
}

//export nox_xxx_unitSetMaxHP_4EE7C0
func nox_xxx_unitSetMaxHP_4EE7C0(a1 C.int, a2 C.short) C.int {
	if a1 == 0 {
		return 0
	}
	h := AsObjectP(intPtr(a1)).HealthData
	if h != nil {
		h.Max = uint16(a2)
	}
	return C.int(uintptr(unsafe.Pointer(h)))
}

//export nox_xxx_unitGetOldMana_4EEC80
func nox_xxx_unitGetOldMana_4EEC80(unit C.int) C.short {
	if unit == 0 {
		return 0
	}
	flags := AsObjectP(intPtr(unit)).ObjClass
	if flags&4 != 0 { // is player
		return C.short(AsObjectP(intPtr(unit)).UpdateDataPlayer().ManaCur)
	}
	if flags&2 != 0 { // owned monster
		return 1000
	}
	return 0
}

//export nox_xxx_playerGetMaxMana_4EECB0
func nox_xxx_playerGetMaxMana_4EECB0(unit C.int) C.short {
	if unit == 0 || AsObjectP(intPtr(unit)).ObjClass&4 == 0 { // is player
		return 0
	}
	return C.short(AsObjectP(intPtr(unit)).UpdateDataPlayer().ManaMax)
}

//export nox_xxx_playerSetMaxMana_4EECD0
func nox_xxx_playerSetMaxMana_4EECD0(unit C.int, amount C.short) C.int {
	if unit == 0 || AsObjectP(intPtr(unit)).ObjClass&4 == 0 { // is player
		return unit
	}
	ud := AsObjectP(intPtr(unit)).UpdateDataPlayer()
	ud.ManaMax = uint16(amount)
	return C.int(uintptr(unsafe.Pointer(ud)))
}

//export nox_xxx_unitSparkInit_4F0390
func nox_xxx_unitSparkInit_4F0390(a1 C.int) *C.uint32_t {
	ud := (*[2]C.uint32_t)(AsObjectP(intPtr(a1)).UpdateData)
	ud[1], ud[0] = 32, 32
	return &ud[0]
}

//export nox_xxx_unitBoulderInit_4F0420
func nox_xxx_unitBoulderInit_4F0420(a1 *C.uint32_t) *C.uint32_t {
	p := AsObjectP(unsafe.Pointer(a1))
	p.Pos39 = p.PosVec
	return a1
}

//export sub_4F2570
func sub_4F2570(a1 C.int) C.int {
	return C.int(bool2int(a1 > 0 && a1 < 6))
}
