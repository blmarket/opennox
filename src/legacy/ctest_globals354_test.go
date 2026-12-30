package legacy

import (
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server/mapgen"
	"unsafe"
)

func g354DecorSet(a1 *nox_mapgen_decor_t, a2 *FILE) int {
	return int(nox_xxx_genDecorReadDecorSet_51FFA0(a1, a2))
}

func g354Contains(a1 *FILE) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_gen_520380(a1))
}

func g354Foreach(a1 *FILE) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_gen_5205B0(a1))
}

func g354Copy(a1 *mapgen.Theme, a2 *nox_mapgen_decor_t, a3 *FILE) int {
	return int(nox_xxx_genDecorReadCopy_520660(a1, a2, a3))
}

func g354Constraint(a1 unsafe.Pointer, a2 unsafe.Pointer) int {
	return int(nox_xxx_genDecorReadOccurConstraint_520810((*nox_mapgen_decor_t)(a1), (*FILE)(a2)))
}

func g354Limit(a1 unsafe.Pointer, a2 unsafe.Pointer) int {
	return int(nox_xxx_genDecorReadOccurLimit_5208D0((*nox_mapgen_decor_t)(a1), (*FILE)(a2)))
}

func g354Frequency(a1 unsafe.Pointer, a2 unsafe.Pointer) int {
	return int(nox_xxx_genDecorReadFrequency_520910((*nox_mapgen_decor_t)(a1), (*FILE)(a2)))
}

func g354RoomSize(a1 *nox_mapgen_decor_t, a2 *FILE) int {
	return int(nox_xxx_genDecorReadRoomSizeCon_5209F0(a1, a2))
}

func g354Door(a1 unsafe.Pointer, a2 unsafe.Pointer) int {
	return int(nox_xxx_genDecorReadDoor_520A90((*nox_mapgen_decor_t)(a1), (*FILE)(a2)))
}

func g354DoubleDoor(a1 unsafe.Pointer, a2 unsafe.Pointer) int {
	return int(nox_xxx_genDecorReadDoubleDoor_520AB0((*nox_mapgen_decor_t)(a1), (*FILE)(a2)))
}

func g354Prefab(a1 *mapgen.Theme, a2 *FILE) int {
	return int(nox_xxx_genReadPrefab_520BF0(a1, a2))
}

func g354AreaMap(a1 *mapgen.Theme, a2 *FILE) unsafe.Pointer {
	return unsafe.Pointer(sub_520CE0(a1, a2))
}

func g354Mark(a1 *nox_mapgen_room_t) int {
	return int(sub_521100(a1))
}

func g354Clear(a1 *nox_mapgen_room_t) int {
	return int(sub_521180(a1))
}

func g354Find(a1 *nox_mapgen_room_t) unsafe.Pointer {
	return unsafe.Pointer(sub_521200(a1))
}

func g354Separate(a1 *nox_mapgen_room_t, a2 *nox_mapgen_room_t) int {
	return int(sub_5212B0(a1, a2))
}

func g354Add(a1 *nox_mapgen_room_t) int {
	return int(nox_xxx_mapGenAddNewRoom_521730(a1))
}

func g354Remove(a1 *nox_mapgen_room_t) int {
	return int(sub_521760(a1))
}

func g354InBounds(a1 *mapgen.Theme, a2 *nox_mapgen_room_t) int {
	return int(sub_5217A0(a1, a2))
}

func g354Available(a1 *mapgen.Theme, a2 *nox_mapgen_room_t) int {
	return int(sub_521820(a1, a2))
}

func g354Room(a1 int, a2 int) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_mapGenMakeRoomStruct_521940(int32(a1), int32(a2)))
}

func g354Prepare(a1 *mapgen.Theme) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_mapGenPrepareRoom_521990(a1))
}

func g354AddObject(a1 *nox_mapgen_room_t, a2 *float2, a3 float32, a4 float32) unsafe.Pointer {
	return unsafe.Pointer(sub_521BC0(a1, a2, float32(a3), float32(a4)))
}

func g354Overlap(a1 *nox_mapgen_room_t, a2 *nox_mapgen_roomObj_t) int {
	return int(sub_521F10(a1, a2))
}

func g354Sample(a1 *nox_mapgen_room_t, a2 float32, a3 *types.Pointf) int {
	return int(sub_5226D0(a1, float32(a2), a3))
}

func g354Inside(a1 *nox_mapgen_room_t, a2 unsafe.Pointer) int {
	return int(sub_5227B0(a1, (*float32)(a2)))
}

func g354Populate(theme *mapgen.Theme, room *nox_mapgen_room_t) {
	nox_xxx_mapgen_522340(theme, room)
}
func g354Place(theme *mapgen.Theme, room *nox_mapgen_room_t, item *nox_mapgen_decorItem_t) uintptr {
	return uintptr(unsafe.Pointer(nox_xxx_mapgen_5224B0(theme, room, item)))
}
