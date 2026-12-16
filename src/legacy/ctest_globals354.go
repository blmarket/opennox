package legacy

/*
#include <stdio.h>
#include "GAME4_2.h"
*/
import "C"
import "unsafe"

func g354DecorSet(a1 unsafe.Pointer, a2 unsafe.Pointer) int {
	return int(C.nox_xxx_genDecorReadDecorSet_51FFA0((*C.nox_mapgen_decor_t)(a1), (*C.FILE)(a2)))
}

func g354Contains(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_gen_520380((*C.FILE)(a1)))
}

func g354Foreach(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_gen_5205B0((*C.FILE)(a1)))
}

func g354Copy(a1 unsafe.Pointer, a2 unsafe.Pointer, a3 unsafe.Pointer) int {
	return int(C.nox_xxx_genDecorReadCopy_520660((*C.uint32_t)(a1), (*C.nox_mapgen_decor_t)(a2), (*C.FILE)(a3)))
}

func g354Constraint(a1 unsafe.Pointer, a2 unsafe.Pointer) int {
	return int(C.nox_xxx_genDecorReadOccurConstraint_520810((*C.nox_mapgen_decor_t)(a1), (*C.FILE)(a2)))
}

func g354Limit(a1 unsafe.Pointer, a2 unsafe.Pointer) int {
	return int(C.nox_xxx_genDecorReadOccurLimit_5208D0((*C.nox_mapgen_decor_t)(a1), (*C.FILE)(a2)))
}

func g354Frequency(a1 unsafe.Pointer, a2 unsafe.Pointer) int {
	return int(C.nox_xxx_genDecorReadFrequency_520910((*C.nox_mapgen_decor_t)(a1), (*C.FILE)(a2)))
}

func g354RoomSize(a1 unsafe.Pointer, a2 unsafe.Pointer) int {
	return int(C.nox_xxx_genDecorReadRoomSizeCon_5209F0((*C.nox_mapgen_decor_t)(a1), (*C.FILE)(a2)))
}

func g354Door(a1 unsafe.Pointer, a2 unsafe.Pointer) int {
	return int(C.nox_xxx_genDecorReadDoor_520A90((*C.nox_mapgen_decor_t)(a1), (*C.FILE)(a2)))
}

func g354DoubleDoor(a1 unsafe.Pointer, a2 unsafe.Pointer) int {
	return int(C.nox_xxx_genDecorReadDoubleDoor_520AB0((*C.nox_mapgen_decor_t)(a1), (*C.FILE)(a2)))
}

func g354Prefab(a1 unsafe.Pointer, a2 unsafe.Pointer) int {
	return int(C.nox_xxx_genReadPrefab_520BF0(C.int(uintptr(a1)), (*C.FILE)(a2)))
}

func g354AreaMap(a1 unsafe.Pointer, a2 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.sub_520CE0(C.int(uintptr(a1)), (*C.FILE)(a2)))
}

func g354Mark(a1 unsafe.Pointer) int {
	return int(C.sub_521100((*C.nox_mapgen_room_t)(a1)))
}

func g354Clear(a1 unsafe.Pointer) int {
	return int(C.sub_521180((*C.nox_mapgen_room_t)(a1)))
}

func g354Find(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.sub_521200((*C.nox_mapgen_room_t)(a1)))
}

func g354Separate(a1 unsafe.Pointer, a2 unsafe.Pointer) int {
	return int(C.sub_5212B0((*C.nox_mapgen_room_t)(a1), (*C.nox_mapgen_room_t)(a2)))
}

func g354Add(a1 unsafe.Pointer) int {
	return int(C.nox_xxx_mapGenAddNewRoom_521730((*C.nox_mapgen_room_t)(a1)))
}

func g354Remove(a1 unsafe.Pointer) int {
	return int(C.sub_521760((*C.nox_mapgen_room_t)(a1)))
}

func g354InBounds(a1 unsafe.Pointer, a2 unsafe.Pointer) int {
	return int(C.sub_5217A0(C.int(uintptr(a1)), (*C.nox_mapgen_room_t)(a2)))
}

func g354Available(a1 unsafe.Pointer, a2 unsafe.Pointer) int {
	return int(C.sub_521820(C.int(uintptr(a1)), (*C.nox_mapgen_room_t)(a2)))
}

func g354Room(a1 int, a2 int) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_mapGenMakeRoomStruct_521940(C.int(a1), C.int(a2)))
}

func g354Prepare(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_mapGenPrepareRoom_521990(C.int(uintptr(a1))))
}

func g354AddObject(a1 unsafe.Pointer, a2 unsafe.Pointer, a3 float32, a4 float32) unsafe.Pointer {
	return unsafe.Pointer(C.sub_521BC0((*C.nox_mapgen_room_t)(a1), (*C.float2)(a2), C.float(a3), C.float(a4)))
}

func g354Overlap(a1 unsafe.Pointer, a2 unsafe.Pointer) int {
	return int(C.sub_521F10((*C.nox_mapgen_room_t)(a1), (*C.nox_mapgen_roomObj_t)(a2)))
}

func g354Sample(a1 unsafe.Pointer, a2 float32, a3 unsafe.Pointer) int {
	return int(C.sub_5226D0((*C.nox_mapgen_room_t)(a1), C.float(a2), C.int(uintptr(a3))))
}

func g354Inside(a1 unsafe.Pointer, a2 unsafe.Pointer) int {
	return int(C.sub_5227B0((*C.nox_mapgen_room_t)(a1), (*C.float)(a2)))
}

func g354Populate(theme, room unsafe.Pointer) {
	C.nox_xxx_mapgen_522340(C.int(uintptr(theme)), (*C.nox_mapgen_room_t)(room))
}
func g354Place(theme, room, item unsafe.Pointer) uintptr {
	return uintptr(unsafe.Pointer(C.nox_xxx_mapgen_5224B0(C.int(uintptr(theme)), (*C.nox_mapgen_room_t)(room), (*C.nox_mapgen_decorItem_t)(item))))
}
