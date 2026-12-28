package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapgen"
)

// Thin C-ABI forwarding shims for package mapgen.

func sub_4D39F0(a3 *int8) int32 {
	cMemset(memmap.PtrOff(0x973F18, 35912), 0, 0x48)
	if a3 == nil {
		res := MapGen().InitRaw("", false)
		*memmap.PtrUint8(0x973F18, 42152) = *memmap.PtrUint8(0x5D4594, 1549780)
		*memmap.PtrUint8(0x973F18, 40104) = *memmap.PtrUint8(0x5D4594, 1549784)
		*memmap.PtrUint8(0x973F18, 36008) = *memmap.PtrUint8(0x5D4594, 1549788)
		*memmap.PtrUint8(0x973F18, 38056) = *memmap.PtrUint8(0x5D4594, 1549792)
		return int32(res)
	}
	return int32(MapGen().InitRaw(GoString(a3), true))
}

func nox_xxx_mapGenFixCoords_4D3D90(a1, a2 *float2) int32 {
	return int32(mapgen.FixCoords((*types.Pointf)(unsafe.Pointer(a1)), (*types.Pointf)(unsafe.Pointer(a2))))
}

func sub_4D42C0() int32 { return int32(uintptr(unsafe.Pointer(MapGen().RootRoom()))) }

func sub_4D42E0(a1 *int8) uint32 { return uint32(MapGen().SetTheme(GoString(a1))) }

func nox_xxx_getRandMapName_4D4310() *int8 { return (*int8)(memmap.PtrOff(0x587000, 197860)) }

func nox_xxx_mapGenStart_4D4320() int32 { return int32(MapGen().Start()) }

func nox_xxx_mapGenStep_4D44E0() int32 { return int32(MapGen().Step()) }

func nox_xxx_mapgen_Doors_4D4790() *float32 {
	MapGen().PlaceAdjacentDoors()
	return nil
}

func nox_xxx_mapGenMkSmallRoom_4D4F40(a1 *uint32) *nox_mapgen_room_t {
	return (*nox_mapgen_room_t)(unsafe.Pointer(MapGen().MakeSmallRoom((*mapgen.Theme)(unsafe.Pointer(a1)))))
}

func sub_4D52F0() { MapGen().GrowFromStartRooms() }

func sub_4D5350(a1 *nox_mapgen_room_t, a2, a3, a4, a5 int32) int32 {
	return int32(MapGen().GrowStep((*mapgen.Room)(unsafe.Pointer(a1)), int32(a2), int32(a3), int32(a4), int32(a5)))
}

func nox_xxx_mapGenFillRoom_4D53B0(a1 *nox_mapgen_room_t, a2, a3, a4, a5 int32) int32 {
	return int32(MapGen().FillRoom((*mapgen.Room)(unsafe.Pointer(a1)), int32(a2), int32(a3), int32(a4), int32(a5)))
}

func sub_4D5630(a1 *nox_mapgen_room_t, a2, a3, a4, a5 int32) int32 {
	return int32(MapGen().GrowHall((*mapgen.Room)(unsafe.Pointer(a1)), int32(a2), int32(a3), int32(a4), int32(a5)))
}

func sub_4D5D20(a1 *nox_mapgen_room_t) int32 {
	return int32(MapGen().HallBranchChoice((*mapgen.Room)(unsafe.Pointer(a1))))
}

func nox_xxx_mapGenStartAlt_4D5F30() int32 { return int32(MapGen().StartAlt()) }

func sub_5029A0(a1 *int8) int32 { return int32(MapGen().FindPrefabIndex(GoString(a1))) }

func sub_5029F0(a1 int32) int32 { return int32(MapGen().PrefabNamePtr(int32(a1))) }

func sub_502A20() int32 { return int32(MapGen().PrefabCount()) }

func sub_502A50(a1 *int8) int32 {
	if a1 == nil {
		return int32(MapGen().SetPrefabPathRaw("", false, memmap.Uint8(0x5D4594, 1599608)))
	}
	return int32(MapGen().SetPrefabPathRaw(GoString(a1), true, 0))
}

func sub_502AB0(a1 *int8) int32 {
	if a1 == nil {
		return int32(MapGen().SetPrefabPath2Raw("", false, memmap.Uint8(0x5D4594, 1599612)))
	}
	return int32(MapGen().SetPrefabPath2Raw(GoString(a1), true, 0))
}

func sub_502B10() int32 { return int32(MapGen().LoadPrefabCatalog()) }

func sub_502D70(a1 int32) int32 { return int32(MapGen().SelectPrefab(int32(a1))) }

func sub_502DA0(a1 *int8) *FILE { return (*FILE)(MapGen().OpenPrefabFile(GoString(a1))) }

func sub_502DF0() *FILE { return (*FILE)(MapGen().ClosePrefabFile()) }

func sub_502E10(a1 int32) *FILE { return (*FILE)(MapGen().SeekPrefab(int32(a1))) }

func sub_502E70(a1 int32) float64 { return float64(MapGen().PrefabWidth(int32(a1))) }

func sub_502EA0(a1 int32) float64 { return float64(MapGen().PrefabHeight(int32(a1))) }

func nox_xxx_mapgenSaveMap_503830(a1 int32) int32 { return int32(MapGen().LoadPrefabMap(int32(a1))) }

func sub_503B30(a1 *float2) int32 {
	return int32(MapGen().StampPrefabAt((*types.Pointf)(unsafe.Pointer(a1))))
}

func sub_503EC0(a1 int32, a2 *float32) int32 {
	return int32(MapGen().PrefabObjectOffset((*server.Object)(intPtr(a1)), (*types.Pointf)(unsafe.Pointer(a2))))
}

func sub_504980() int32 { return int32(uintptr(unsafe.Pointer(MapGen().FirstPrefabObject()))) }

func sub_5049C0(a1 int32) int32 {
	return int32(uintptr(unsafe.Pointer(mapgen.NextPrefabObject((*server.Object)(intPtr(a1))))))
}

func sub_504A10(a1 int32) int32 {
	return int32(MapGen().RemovePrefabObject((*server.Object)(intPtr(a1))))
}

func sub_51D0E0() { MapGen().ResetLastWaypoint() }

func sub_51D0F0(a1 int8) int32 { return int32(MapGen().SetWaypointFlags(byte(a1))) }

func sub_51D100(a1 int32) int32 { return int32(MapGen().SetWaypointAutoLink(int32(a1))) }

func sub_51D120(a1 *float32) *uint32 {
	return (*uint32)(unsafe.Pointer(MapGen().CreateWaypointAt((*types.Pointf)(unsafe.Pointer(a1)))))
}

func sub_51D1A0(a1 *float2) *float32 {
	return (*float32)(unsafe.Pointer(MapGen().FindWaypointAt((*types.Pointf)(unsafe.Pointer(a1)))))
}

func sub_51D2C0(a1, a2 int32) int32 {
	return int32(MapGen().LinkWaypoints((*server.Waypoint)(intPtr(a1)), (*server.Waypoint)(intPtr(a2))))
}

func sub_51D3F0(a1, a2 *float2) *float2 {
	return (*float2)(intPtr(int32(MapGen().LinkWaypointsAt((*types.Pointf)(unsafe.Pointer(a1)), (*types.Pointf)(unsafe.Pointer(a2))))))
}

func sub_51D5E0(a1 *float32) *float32 {
	return (*float32)(MapGen().PaintTileAt((*types.Pointf)(unsafe.Pointer(a1))))
}

func sub_51DD50(a1, a2, a3, a4 int32) {
	MapGen().PushWallFix(int32(a1), int32(a2), int32(a3), int32(a4))
}

func sub_51DE30(a1, a2, a3 *uint32) int32 {
	return int32(MapGen().PopWallFix((*uint32)(unsafe.Pointer(a1)), (*uint32)(unsafe.Pointer(a2)), (*uint32)(unsafe.Pointer(a3))))
}

func nox_xxx_mapGenSpellIdByName_51E1D0(a1 *int8) int32 {
	return int32(MapGen().SpellIDByName(GoString(a1)))
}

func nox_xxx_mapGenReadTheme_51E260(a1 *int32, a2 int32) int32 {
	return int32(MapGen().ReadTheme((*mapgen.Theme)(unsafe.Pointer(a1)), GoString((*int8)(intPtr(a2)))))
}

func nox_xxx_mapGenReadLine_51E540(a1 *FILE, a2 *uint8) int32 {
	return int32(MapGen().ReadLine(unsafe.Pointer(a1), (*byte)(unsafe.Pointer(a2))))
}

func sub_51E570(a1 *FILE, a2 *uint8) int32 {
	return int32(MapGen().ReadWordRaw(unsafe.Pointer(a1), (*byte)(unsafe.Pointer(a2))))
}

func sub_51E630(a1 *FILE) int32 { return int32(MapGen().SkipLine(unsafe.Pointer(a1))) }

func sub_51E670(a1 *FILE) int32 { return int32(MapGen().EvalDirective(unsafe.Pointer(a1))) }

func sub_51E720(a1 *FILE) int32 { return int32(MapGen().SkipToEndif(unsafe.Pointer(a1))) }

func sub_51E780(a1 *FILE) int32 { return int32(MapGen().SkipToElseOrEndif(unsafe.Pointer(a1))) }

func sub_51E800(a1 int32, a2 *uint32) int32 {
	return int32(MapGen().EvalCondition(intPtr(a1), (*uint32)(unsafe.Pointer(a2))))
}

func sub_51EAF0(a1 int32, a2 *uint32) int32 {
	return int32(MapGen().ReadCompareOp(intPtr(a1), (*uint32)(unsafe.Pointer(a2))))
}

func nox_xxx_genReadAlgData_51EBB0(a1 int32, a2 *FILE) int32 {
	return int32(MapGen().ReadAlgData((*mapgen.Theme)(intPtr(a1)), unsafe.Pointer(a2)))
}

func nox_xxx_genReadSpellSet_51EFB0(a1 int32, a2 *FILE) int32 {
	return int32(MapGen().ReadSpellSet((*mapgen.Theme)(intPtr(a1)), unsafe.Pointer(a2)))
}

func nox_xxx_genReadWeaponSet_51F030(a1 int32, a2 *FILE) int32 {
	return int32(MapGen().ReadWeaponSet((*mapgen.Theme)(intPtr(a1)), unsafe.Pointer(a2)))
}

func nox_xxx_mapGenFreeStr_51F1F0(lpMem *nox_mapgen_itemSet_t) {
	MapGen().FreeItemSet((*mapgen.ItemSet)(unsafe.Pointer(lpMem)))
}

func sub_51F230(a1 *nox_mapgen_itemSet_t, a2 *FILE) int32 {
	return int32(MapGen().ReadItemSetModifiers((*mapgen.ItemSet)(unsafe.Pointer(a1)), unsafe.Pointer(a2)))
}

func nox_xxx_genReadArmorSet_51F640(a1 int32, a2 *FILE) int32 {
	return int32(MapGen().ReadArmorSet((*mapgen.Theme)(intPtr(a1)), unsafe.Pointer(a2)))
}

func nox_xxx_genReadExit_51F800(a1 int32, a2 *FILE) int32 {
	return int32(MapGen().ReadExit((*mapgen.Theme)(intPtr(a1)), unsafe.Pointer(a2)))
}

func nox_xxx_genReadDecor_51F9F0(a1 *uint32, a2 *FILE) int32 {
	return int32(MapGen().ReadDecor((*mapgen.Theme)(unsafe.Pointer(a1)), unsafe.Pointer(a2)))
}

func nox_xxx_genDecorReadWallFloor_51FE00(a1 *nox_mapgen_decor_t, a2 *FILE) *nox_mapgen_wallFloor_t {
	return (*nox_mapgen_wallFloor_t)(unsafe.Pointer(MapGen().ReadDecorWallFloor((*mapgen.Decor)(unsafe.Pointer(a1)), unsafe.Pointer(a2))))
}

func sub_51FEC0(a1 *nox_mapgen_wallFloor_t, a2 int32, a3 *FILE) int32 {
	return int32(MapGen().ReadWallFloorItem((*mapgen.WallFloor)(unsafe.Pointer(a1)), int32(a2), unsafe.Pointer(a3)))
}

func nox_xxx_genDecorReadDecorSet_51FFA0(d *nox_mapgen_decor_t, f *FILE) int32 {
	return int32(MapGen().ReadDecorSet((*mapgen.Decor)(unsafe.Pointer(d)), unsafe.Pointer(f)))
}

func nox_xxx_gen_520380(f *FILE) *nox_mapgen_contains_t {
	return (*nox_mapgen_contains_t)(unsafe.Pointer(MapGen().ReadContains(unsafe.Pointer(f))))
}

func nox_xxx_gen_5205B0(f *FILE) *nox_mapgen_foreach_t {
	return (*nox_mapgen_foreach_t)(unsafe.Pointer(MapGen().ReadForEach(unsafe.Pointer(f))))
}

func nox_xxx_genDecorReadCopy_520660(theme *uint32, d *nox_mapgen_decor_t, f *FILE) int32 {
	return int32(MapGen().ReadDecorCopy((*mapgen.Theme)(unsafe.Pointer(theme)), (*mapgen.Decor)(unsafe.Pointer(d)), unsafe.Pointer(f)))
}

func nox_xxx_genDecorReadOccurConstraint_520810(d *nox_mapgen_decor_t, f *FILE) int32 {
	return int32(MapGen().ReadDecorOccurConstraint((*mapgen.Decor)(unsafe.Pointer(d)), unsafe.Pointer(f)))
}

func nox_xxx_genDecorReadOccurLimit_5208D0(d *nox_mapgen_decor_t, f *FILE) int32 {
	return int32(MapGen().ReadDecorOccurLimit((*mapgen.Decor)(unsafe.Pointer(d)), unsafe.Pointer(f)))
}

func nox_xxx_genDecorReadFrequency_520910(d *nox_mapgen_decor_t, f *FILE) int32 {
	return int32(MapGen().ReadDecorFrequency((*mapgen.Decor)(unsafe.Pointer(d)), unsafe.Pointer(f)))
}

func nox_xxx_genDecorReadRoomSizeCon_5209F0(d *nox_mapgen_decor_t, f *FILE) int32 {
	return int32(MapGen().ReadDecorRoomSizeCon((*mapgen.Decor)(unsafe.Pointer(d)), unsafe.Pointer(f)))
}

func nox_xxx_genDecorReadDoor_520A90(d *nox_mapgen_decor_t, f *FILE) int32 {
	return int32(MapGen().ReadDecorDoor((*mapgen.Decor)(unsafe.Pointer(d)), unsafe.Pointer(f)))
}

func nox_xxx_genDecorReadDoubleDoor_520AB0(d *nox_mapgen_decor_t, f *FILE) int32 {
	return int32(MapGen().ReadDecorDoubleDoor((*mapgen.Decor)(unsafe.Pointer(d)), unsafe.Pointer(f)))
}

func nox_xxx_mapgenCheckSettings_520AD0(a1 *int32) int32 {
	return int32(mapgen.CheckDecorSettings((*mapgen.DecorGroup)(unsafe.Pointer(a1))))
}

func nox_xxx_genReadPrefab_520BF0(theme int32, f *FILE) int32 {
	return int32(MapGen().ReadPrefab((*mapgen.Theme)(intPtr(theme)), unsafe.Pointer(f)))
}

func sub_520CE0(theme int32, f *FILE) *nox_mapgen_prefab_t {
	return (*nox_mapgen_prefab_t)(unsafe.Pointer(MapGen().ReadPrefabAreaMap((*mapgen.Theme)(intPtr(theme)), unsafe.Pointer(f))))
}

func sub_520D50(a1 *uint32) *uint32 {
	MapGen().FreeTheme((*mapgen.Theme)(unsafe.Pointer(a1)))
	return nil
}

func nox_xxx_mapGenRoundFloatToPtr_520DF0(a1 *float2, a2 *uint32) int64 {
	return int64(mapgen.RoundFloatToGrid((*types.Pointf)(unsafe.Pointer(a1)), (*mapgen.Int2)(unsafe.Pointer(a2))))
}

func sub_520E60(a1 *int2) *nox_mapgen_gridCell_t {
	return (*nox_mapgen_gridCell_t)(unsafe.Pointer(MapGen().GridCellAt((*mapgen.Int2)(unsafe.Pointer(a1)))))
}

func sub_520EA0(a1 int32) int32 {
	return int32(MapGen().AllocGrid((*mapgen.Theme)(intPtr(a1))))
}

func sub_520F80() { MapGen().FreeGrid() }

func sub_521100(r *nox_mapgen_room_t) int32 {
	return int32(MapGen().MarkRoomCells((*mapgen.Room)(unsafe.Pointer(r))))
}

func sub_521180(r *nox_mapgen_room_t) int32 {
	return int32(MapGen().ClearRoomCells((*mapgen.Room)(unsafe.Pointer(r))))
}

func sub_521200(r *nox_mapgen_room_t) *nox_mapgen_room_t {
	return (*nox_mapgen_room_t)(unsafe.Pointer(MapGen().RoomOverlaps((*mapgen.Room)(unsafe.Pointer(r)))))
}

func sub_521290(a1 *int2) *nox_mapgen_room_t {
	return (*nox_mapgen_room_t)(unsafe.Pointer(MapGen().RoomAt((*mapgen.Int2)(unsafe.Pointer(a1)))))
}

func sub_5212B0(r, block *nox_mapgen_room_t) int32 {
	return int32(MapGen().SeparateRoom((*mapgen.Room)(unsafe.Pointer(r)), (*mapgen.Room)(unsafe.Pointer(block))))
}

func nox_xxx_mapgenAllocBuffer_5213E0() int32 { return int32(MapGen().AllocBuffer()) }

func nox_xxx_mapgenFreeBuffer_521400() { MapGen().FreeBuffer() }

func nox_xxx_mapGenGetTopRoom_521710() *nox_mapgen_room_t {
	return (*nox_mapgen_room_t)(unsafe.Pointer(MapGen().TopRoom()))
}

func sub_521720(a1 *nox_mapgen_room_t) *nox_mapgen_room_t {
	return (*nox_mapgen_room_t)(unsafe.Pointer(mapgen.NextRoom((*mapgen.Room)(unsafe.Pointer(a1)))))
}

func nox_xxx_mapGenAddNewRoom_521730(r *nox_mapgen_room_t) int32 {
	return int32(MapGen().AddNewRoom((*mapgen.Room)(unsafe.Pointer(r))))
}

func sub_521760(r *nox_mapgen_room_t) int32 {
	return int32(MapGen().RemoveRoom((*mapgen.Room)(unsafe.Pointer(r))))
}

func sub_5217A0(theme int32, r *nox_mapgen_room_t) int32 {
	return int32(mapgen.RoomFitsTheme((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r))))
}

func sub_521820(theme int32, r *nox_mapgen_room_t) int32 {
	return int32(MapGen().RoomFitsAndClear((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r))))
}

func nox_xxx_mapGenUpdateRoomRect_521850(a1 *nox_mapgen_room_t) int32 {
	return int32(uintptr(unsafe.Pointer(mapgen.UpdateRoomRect((*mapgen.Room)(unsafe.Pointer(a1))))))
}

func nox_xxx_mapGenSetRoomPos_521880(a1 *nox_mapgen_room_t, a2 *float2) int32 {
	return int32(uintptr(unsafe.Pointer(mapgen.SetRoomPos((*mapgen.Room)(unsafe.Pointer(a1)), (*types.Pointf)(unsafe.Pointer(a2))))))
}

func sub_5218B0(a1 *nox_mapgen_room_t, a2 int32) int32 {
	return int32(mapgen.HasRoomLink((*mapgen.Room)(unsafe.Pointer(a1)), int32(a2)))
}

func sub_521900(a1, a2 *nox_mapgen_room_t, a3 int32) int32 {
	return int32(mapgen.LinkRoom((*mapgen.Room)(unsafe.Pointer(a1)), (*mapgen.Room)(unsafe.Pointer(a2)), int32(a3)))
}

func nox_xxx_mapGenMakeRoomStruct_521940(w, h int32) *nox_mapgen_room_t {
	return (*nox_mapgen_room_t)(unsafe.Pointer(MapGen().MakeRoomStruct(int32(w), int32(h))))
}

func nox_xxx_mapGenPrepareRoom_521990(theme int32) *nox_mapgen_room_t {
	return (*nox_mapgen_room_t)(unsafe.Pointer(MapGen().PrepareRoom((*mapgen.Theme)(intPtr(theme)))))
}

func sub_521A10(lpMem *nox_mapgen_room_t) {
	MapGen().FreeRoom((*mapgen.Room)(unsafe.Pointer(lpMem)))
}

func nox_xxx_mapGenFreeTopRoom_521A40() *uint32 {
	MapGen().FreeAllRooms()
	return nil
}

func sub_521A70(a1, a2 *nox_mapgen_room_t, a3 int32) int32 {
	return int32(MapGen().LinkRoomsBoth((*mapgen.Room)(unsafe.Pointer(a1)), (*mapgen.Room)(unsafe.Pointer(a2)), int32(a3)))
}

func sub_521AA0(a1 *nox_mapgen_room_t, a2 int32) int32 {
	return int32(mapgen.IsHallOppositeSide((*mapgen.Room)(unsafe.Pointer(a1)), int32(a2)))
}

func sub_521B00(a1, a2 *nox_mapgen_room_t) float64 {
	return float64(MapGen().RoomAlignX((*mapgen.Room)(unsafe.Pointer(a1)), (*mapgen.Room)(unsafe.Pointer(a2))))
}

func sub_521B30(a1, a2 *nox_mapgen_room_t) float64 {
	return float64(MapGen().RoomAlignY((*mapgen.Room)(unsafe.Pointer(a1)), (*mapgen.Room)(unsafe.Pointer(a2))))
}

func sub_521B60(a1, a2 *nox_mapgen_room_t) float64 {
	return float64(MapGen().RoomAlignRevX((*mapgen.Room)(unsafe.Pointer(a1)), (*mapgen.Room)(unsafe.Pointer(a2))))
}

func sub_521B90(a1, a2 *nox_mapgen_room_t) float64 {
	return float64(MapGen().RoomAlignRevY((*mapgen.Room)(unsafe.Pointer(a1)), (*mapgen.Room)(unsafe.Pointer(a2))))
}

func sub_521BC0(r *nox_mapgen_room_t, pos *float2, w, h float32) *nox_mapgen_roomObj_t {
	return (*nox_mapgen_roomObj_t)(unsafe.Pointer(MapGen().AddRoomObj((*mapgen.Room)(unsafe.Pointer(r)), (*types.Pointf)(unsafe.Pointer(pos)), float32(w), float32(h))))
}

func sub_521C10(a1 *nox_mapgen_room_t) *uint32 {
	MapGen().ClearPrefabRoomObjs((*mapgen.Room)(unsafe.Pointer(a1)))
	return nil
}

func nox_xxx_mapgen_521C60(theme int32, rules *nox_mapgen_foreach_t) int32 {
	return int32(MapGen().ApplyForEachRules((*mapgen.Theme)(intPtr(theme)), (*mapgen.ForEach)(unsafe.Pointer(rules))))
}

func sub_521CB0(theme int32, r *nox_mapgen_room_t, item *nox_mapgen_decorItem_t, index int32) int32 {
	return int32(MapGen().PlaceDecorPrefab((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r)), (*mapgen.DecorItem)(unsafe.Pointer(item)), int32(index)))
}

func sub_521EB0(a1 *nox_mapgen_room_t, a2 *nox_mapgen_roomObj_t) int32 {
	return int32(mapgen.RoomObjFits((*mapgen.Room)(unsafe.Pointer(a1)), (*mapgen.RoomObj)(unsafe.Pointer(a2))))
}

func sub_521F10(r *nox_mapgen_room_t, q *nox_mapgen_roomObj_t) int32 {
	return int32(uintptr(unsafe.Pointer(mapgen.RoomObjOverlaps((*mapgen.Room)(unsafe.Pointer(r)), (*mapgen.RoomObj)(unsafe.Pointer(q))))))
}

func nox_xxx_mapgen_521FE0(theme, owner int32, list *nox_mapgen_contains_t) {
	MapGen().ApplyContainsRules((*mapgen.Theme)(intPtr(theme)), (*server.Object)(intPtr(owner)), (*mapgen.Contains)(unsafe.Pointer(list)))
}

func nox_xxx_mapGenMakeSpellbook_5220E0(theme int32, name *int8) *uint32 {
	return (*uint32)(unsafe.Pointer(MapGen().MakeSpellbook((*mapgen.Theme)(intPtr(theme)), GoString(name))))
}

func nox_xxx_mapGenMakeEnchantedItem_5221A0(name *int8, set *nox_mapgen_itemSet_t, count int32) *uint32 {
	return (*uint32)(unsafe.Pointer(MapGen().MakeEnchantedItem(GoString(name), (*mapgen.ItemSet)(unsafe.Pointer(set)), int32(count))))
}

func sub_522300(a1 int32, a2 *uint32) *uint32 {
	return (*uint32)(unsafe.Pointer(mapgen.AddToInventory((*server.Object)(intPtr(a1)), (*server.Object)(unsafe.Pointer(a2)))))
}

func nox_xxx_mapgen_522340(theme int32, r *nox_mapgen_room_t) {
	MapGen().PopulateRoomDecorSets((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r)))
}

func nox_xxx_mapgen_522370(theme int32, r *nox_mapgen_room_t, set *nox_mapgen_decorSet_t) {
	MapGen().PopulateDecorSet((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r)), (*mapgen.DecorSet)(unsafe.Pointer(set)))
}

func nox_xxx_mapgen_5224B0(theme int32, r *nox_mapgen_room_t, item *nox_mapgen_decorItem_t) *float32 {
	return (*float32)(MapGen().PopulateDecorItem((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r)), (*mapgen.DecorItem)(unsafe.Pointer(item))))
}

func sub_5226D0(r *nox_mapgen_room_t, scale float32, out int32) int32 {
	return int32(MapGen().SampleRoom((*mapgen.Room)(unsafe.Pointer(r)), float32(scale), (*types.Pointf)(intPtr(out))))
}

func sub_5227B0(r *nox_mapgen_room_t, p *float32) int32 {
	return int32(mapgen.PointInRoomObjs((*mapgen.Room)(unsafe.Pointer(r)), (*types.Pointf)(unsafe.Pointer(p))))
}

func nox_xxx_mapGenMakeMonsterInRoom_522810(r *nox_mapgen_room_t, name *int8) int32 {
	return int32(uintptr(unsafe.Pointer(MapGen().MakeMonsterInRoom((*mapgen.Room)(unsafe.Pointer(r)), GoString(name)))))
}

func nox_xxx_mapGenFinishPopulate_5228B0_mapgen_populate(a1 int32) {
	MapGen().FinishPopulate((*mapgen.Theme)(intPtr(a1)))
}

func nox_xxx_mapGenMakeExit_522A40(a1 int32) int32 {
	return int32(MapGen().PlaceLevelExit((*mapgen.Theme)(intPtr(a1))))
}

func nox_xxx_mapgen_522AD0(a1 *float32, a2 int32) *float32 {
	return (*float32)(unsafe.Pointer(MapGen().PlaceRoomExitObj((*mapgen.Room)(unsafe.Pointer(a1)), (*mapgen.ThemeExit)(intPtr(a2)))))
}

func sub_522C80(pos *float32) *float32 {
	return (*float32)(unsafe.Pointer(MapGen().EnsureWaypointAt((*types.Pointf)(unsafe.Pointer(pos)))))
}

func sub_522CA0(r *nox_mapgen_room_t, p *float32) int8 {
	return int8(MapGen().AddRoomPoint((*mapgen.Room)(unsafe.Pointer(r)), (*types.Pointf)(unsafe.Pointer(p))))
}

func sub_522D30(theme int32) *float32 {
	MapGen().BuildRoomWaypoints((*mapgen.Theme)(intPtr(theme)))
	return nil
}

func nox_xxx_mapGenTryNextRoom_522F40(theme *uint32) *uint8 {
	return (*uint8)(unsafe.Pointer(MapGen().ConnectRoomWaypoints((*mapgen.Theme)(unsafe.Pointer(theme)))))
}

func nox_xxx_mapGenSetFlags_5235F0(code int8) { MapGen().ReportProgress(int8(code)) }

func nox_xxx_mapGenCheckRoomType_5238F0(a1 *nox_mapgen_room_t) int32 {
	return int32(mapgen.IsHall((*mapgen.Room)(unsafe.Pointer(a1))))
}

func sub_523920(a1 int32) int32 { return int32(mapgen.HallToDir(int32(a1))) }

func sub_523960(a1 int32) int32 {
	if a1 >= 0 && a1 < 4 {
		return int32(MapGen().OppositeDir(int32(a1)))
	}
	return int32(memmap.Uint32(0x587000, uintptr(254952+4*a1)))
}

func sub_523970(a1 int32) int32 { return int32(mapgen.TurnRightDir(int32(a1))) }

func sub_5239B0(a1 int32) int32 { return int32(MapGen().TurnLeftDir(int32(a1))) }

func sub_523A10(hall, room *nox_mapgen_room_t) int32 {
	return int32(MapGen().TrimHallAgainstRoom((*mapgen.Room)(unsafe.Pointer(hall)), (*mapgen.Room)(unsafe.Pointer(room))))
}

func sub_523C30(a1 *nox_mapgen_room_t, a2 int32) int32 {
	return int32(mapgen.HallEndPoint((*mapgen.Room)(unsafe.Pointer(a1)), (*types.Pointf)(intPtr(a2))))
}

func sub_523CB0(a1 *nox_mapgen_room_t, a2 int32) int32 {
	return int32(mapgen.HallStartPoint((*mapgen.Room)(unsafe.Pointer(a1)), (*types.Pointf)(intPtr(a2))))
}

func sub_523D30(hall *nox_mapgen_room_t, out *float32) *float32 {
	return (*float32)(unsafe.Pointer(mapgen.HallCenterPoint((*mapgen.Room)(unsafe.Pointer(hall)), (*types.Pointf)(unsafe.Pointer(out)))))
}

func sub_523E30(kind, width, length int32) *nox_mapgen_room_t {
	return (*nox_mapgen_room_t)(unsafe.Pointer(MapGen().MakeHallWithLength(int32(kind), int32(width), int32(length))))
}

func nox_xxx_mapGenMakeHall_523EC0(theme, kind, width int32) *nox_mapgen_room_t {
	return (*nox_mapgen_room_t)(unsafe.Pointer(MapGen().MakeHall((*mapgen.Theme)(intPtr(theme)), int32(kind), int32(width))))
}

func sub_524070(a1 int32, a2 *nox_mapgen_room_t) int32 {
	return int32(uintptr(unsafe.Pointer(MapGen().PickBackdropDecor((*mapgen.Theme)(intPtr(a1)), (*mapgen.Room)(unsafe.Pointer(a2))))))
}

func sub_524090(a1 *nox_mapgen_room_t, a2 *int32) *nox_mapgen_decor_t {
	return (*nox_mapgen_decor_t)(unsafe.Pointer(MapGen().PickDecor((*mapgen.Room)(unsafe.Pointer(a1)), (*mapgen.DecorGroup)(unsafe.Pointer(a2)))))
}

func nox_xxx_mapGenDecorChkConstaint_5241C0(a1 *nox_mapgen_decor_t, a2 *nox_mapgen_room_t) int32 {
	return int32(mapgen.DecorCheckConstraint((*mapgen.Decor)(unsafe.Pointer(a1)), (*mapgen.Room)(unsafe.Pointer(a2))))
}

func nox_xxx_mapGenChkDecorFillsRoom_5241F0(a1 *nox_mapgen_decor_t, a2 *nox_mapgen_room_t) int32 {
	return int32(mapgen.DecorFillsRoom((*mapgen.Decor)(unsafe.Pointer(a1)), (*mapgen.Room)(unsafe.Pointer(a2))))
}

func nox_xxx_mapGenDecorChkLimit_524220(a1 *int32, a2 *nox_mapgen_decor_t) int8 {
	return int8(mapgen.DecorCheckLimit((*mapgen.DecorGroup)(unsafe.Pointer(a1)), (*mapgen.Decor)(unsafe.Pointer(a2))))
}

func nox_xxx_mapGenMakeRooms_524310(theme int32) int32 {
	return int32(MapGen().AssignRoomDecors((*mapgen.Theme)(intPtr(theme))))
}

func sub_5244D0(a1 *nox_mapgen_decor_t) *nox_mapgen_wallFloor_t {
	return (*nox_mapgen_wallFloor_t)(unsafe.Pointer(MapGen().PickWallFloor((*mapgen.Decor)(unsafe.Pointer(a1)))))
}

func sub_524500(origin *float2, n int32) int32 {
	return int32(MapGen().PlaceWallSpanH((*types.Pointf)(unsafe.Pointer(origin)), int32(n)))
}

func sub_524550(origin *int32, n int32) int32 {
	return int32(MapGen().PlaceWallSpanV((*types.Pointf)(unsafe.Pointer(origin)), int32(n)))
}

func sub_5245A0(theme int32, origin *float32, w, h int32) *float32 {
	return (*float32)(MapGen().PaintFloorRect((*types.Pointf)(unsafe.Pointer(origin)), int32(w), int32(h)))
}

func sub_524610(theme int32, origin *float32, h int32) *float32 {
	return (*float32)(MapGen().PaintFloorCol((*types.Pointf)(unsafe.Pointer(origin)), int32(h)))
}

func sub_524660(a, b float32) int32 { return int32(MapGen().FloatNear(float32(a), float32(b))) }

func nox_xxx_gen_524680(theme int32, r *nox_mapgen_room_t, style *nox_mapgen_wallFloor_t) int32 {
	return int32(MapGen().BuildRoomFloor((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r)), (*mapgen.WallFloor)(unsafe.Pointer(style))))
}

func sub_524950(theme int32, item *nox_mapgen_wallFloorItem_t, p *float32, size *int32) int32 {
	return int32(MapGen().FloorRect((*mapgen.Theme)(intPtr(theme)), (*mapgen.WallFloorItem)(unsafe.Pointer(item)), (*types.Pointf)(unsafe.Pointer(p)), (*mapgen.Int2)(unsafe.Pointer(size))))
}

func sub_5249C0(theme int32, item *nox_mapgen_wallFloorItem_t, p *float32, size *int32) int32 {
	return int32(MapGen().FloorDiamond((*mapgen.Theme)(intPtr(theme)), (*mapgen.WallFloorItem)(unsafe.Pointer(item)), (*types.Pointf)(unsafe.Pointer(p)), (*mapgen.Int2)(unsafe.Pointer(size))))
}

func sub_524B50(theme int32, item *nox_mapgen_wallFloorItem_t, p *float32, size *int32) {
	MapGen().FloorIrregular((*mapgen.Theme)(intPtr(theme)), (*mapgen.WallFloorItem)(unsafe.Pointer(item)), (*types.Pointf)(unsafe.Pointer(p)), (*mapgen.Int2)(unsafe.Pointer(size)))
}

func nox_xxx_gen_524E00(theme int32, r *nox_mapgen_room_t) {
	MapGen().BuildRoomGeometry((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r)))
}

func sub_524FB0(r, other *nox_mapgen_room_t, side int32) int32 {
	return int32(MapGen().CutRoomOpening((*mapgen.Room)(unsafe.Pointer(r)), (*mapgen.Room)(unsafe.Pointer(other)), int32(side)))
}

func sub_525330(origin *float2, n int32) *float2 {
	return (*float2)(MapGen().ClearWallH((*types.Pointf)(unsafe.Pointer(origin)), int32(n)))
}

func sub_525370(origin *float2, n int32) *float2 {
	return (*float2)(MapGen().ClearWallV((*types.Pointf)(unsafe.Pointer(origin)), int32(n)))
}

func sub_5253B0(p *float32) int32 {
	return int32(MapGen().FixWallCorner((*types.Pointf)(unsafe.Pointer(p))))
}

func nox_xxx_mapgen_525510(theme int32, r *nox_mapgen_room_t) {
	MapGen().PlaceRoomDoors((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r)))
}

func nox_xxx_mapgen_525570(theme int32, r, other *nox_mapgen_room_t, side int32) {
	MapGen().PlaceOpeningDoor((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r)), (*mapgen.Room)(unsafe.Pointer(other)), int32(side))
}

func nox_xxx_mapgen_525690(r *nox_mapgen_room_t, p *float2, n int32) int32 {
	return int32(MapGen().PlaceDoorHSingle((*mapgen.Room)(unsafe.Pointer(r)), (*types.Pointf)(unsafe.Pointer(p)), int32(n)))
}

func nox_xxx_mapgen_525740(r *nox_mapgen_room_t, p *float2, n int32) int32 {
	return int32(MapGen().PlaceDoorHDouble((*mapgen.Room)(unsafe.Pointer(r)), (*types.Pointf)(unsafe.Pointer(p)), int32(n)))
}

func nox_xxx_mapgen_525830(r *nox_mapgen_room_t, p *float2, n int32) int32 {
	return int32(MapGen().PlaceDoorVSingle((*mapgen.Room)(unsafe.Pointer(r)), (*types.Pointf)(unsafe.Pointer(p)), int32(n)))
}

func nox_xxx_mapgen_5258E0(r *nox_mapgen_room_t, p *float2, n int32) int32 {
	return int32(MapGen().PlaceDoorVDouble((*mapgen.Room)(unsafe.Pointer(r)), (*types.Pointf)(unsafe.Pointer(p)), int32(n)))
}

func sub_5259D0() float64 { return float64(MapGen().LongestDist()) }

func sub_5259E0() int32 { return int32(uintptr(unsafe.Pointer(MapGen().FarthestRoom()))) }

func sub_5259F0(r, prev *nox_mapgen_room_t, dist float32) {
	MapGen().ComputeRoomDistances((*mapgen.Room)(unsafe.Pointer(r)), (*mapgen.Room)(unsafe.Pointer(prev)), float32(dist))
}

func sub_525AF0(start *nox_mapgen_room_t) *float32 {
	return (*float32)(unsafe.Pointer(MapGen().RankRoomsByDistance((*mapgen.Room)(unsafe.Pointer(start)))))
}

func sub_525BF0(r *nox_mapgen_room_t) {
	MapGen().FindFarthestRoom((*mapgen.Room)(unsafe.Pointer(r)))
}

func sub_525C90() *float32 {
	MapGen().SortRoomsByDistance()
	return nil
}

func nox_xxx_mapGen_InPrefab1_525D20(theme int32) int32 {
	return int32(MapGen().PlacePrefabsPhase1((*mapgen.Theme)(intPtr(theme))))
}

func sub_525DF0(p unsafe.Pointer) {
	MapGen().InitPrefabAnchors((*mapgen.Theme)(p))
}

func nox_xxx_mapGenPrefabMkRoom_526100(theme int32, f *nox_mapgen_prefab_t) int32 {
	return int32(MapGen().MakePrefabRoom((*mapgen.Theme)(intPtr(theme)), (*mapgen.Prefab)(unsafe.Pointer(f))))
}

func sub_526260(a1 *nox_mapgen_room_t, a2 *float32) int64 {
	return int64(MapGen().NextPrefabAnchor((*mapgen.Room)(unsafe.Pointer(a1)), (*types.Pointf)(unsafe.Pointer(a2))))
}

func sub_5262F0(theme int32, f *nox_mapgen_prefab_t) int32 {
	return int32(MapGen().InspectPrefab((*mapgen.Theme)(intPtr(theme)), (*mapgen.Prefab)(unsafe.Pointer(f))))
}

func sub_526550(f *nox_mapgen_prefab_t, side int32) int32 {
	return int32(uintptr(unsafe.Pointer(MapGen().FindPrefabConnectTargets((*mapgen.Prefab)(unsafe.Pointer(f)), int32(side)))))
}

func nox_xxx_mapGen_InPrefab2_5266F0(theme int32) int32 {
	return int32(MapGen().ConnectPrefabsPhase2((*mapgen.Theme)(intPtr(theme))))
}

func nox_xxx_mapGenPlacePrefabs_526830(theme int32) int32 {
	return int32(MapGen().ApplyPrefabs((*mapgen.Theme)(intPtr(theme))))
}

func sub_5268F0(a1 *int8) int32 { return int32(MapGen().FindPrefabNameIndex(GoString(a1))) }

func sub_526950() *int8 { return (*int8)(MapGen().BuildPrefabNames()) }

func sub_526A90() { MapGen().FreePrefabNames() }

func sub_526AA0(a1 int32) uint32 {
	return uint32(MapGen().PrefabNameAddr(int32(a1)))
}

func nox_xxx_mapGenSetRngSeed_526AB0(a1 uint32) { MapGen().SetRngSeed(uint32(a1)) }

func nox_xxx_mapGenRandFunc_526AC0(a1, a2 int32) int32 {
	return int32(MapGen().RandInt(int32(a1), int32(a2)))
}

func nox_xxx_mapGenRandFunc2_526B00(a1, a2 int32) int32 {
	return int32(MapGen().RandTriangular(int32(a1), int32(a2)))
}

func sub_526BC0(a1, a2 float32) float64 {
	return float64(MapGen().RandFloat(float32(a1), float32(a2)))
}

func sub_526C40(a1 int32) int32 { return int32(MapGen().SetAutoRebuildWalls(int32(a1))) }

func sub_526C80(a1 int32) int32 { return int32(MapGen().SetWallMergeMode(int32(a1))) }

func sub_526D50(a1 int32) int32 { return int32(MapGen().SetWallDir(int32(a1))) }

func sub_526DD0(pos *float2, out *int32) int32 {
	return int32(MapGen().WallAtMapPos((*types.Pointf)(unsafe.Pointer(pos)), (*int32)(unsafe.Pointer(out))))
}

func sub_526E60(pos *float32) int32 {
	return int32(MapGen().PlaceWallAtMapPos((*types.Pointf)(unsafe.Pointer(pos))))
}

func sub_527030(pos *float2) int32 {
	return int32(MapGen().DeleteWallAtMapPos((*types.Pointf)(unsafe.Pointer(pos))))
}

func sub_527380(p *float32) int32 {
	return int32(MapGen().RebuildWallsAtMapPos((*types.Pointf)(unsafe.Pointer(p))))
}

func sub_527450(point *uint32) int32 {
	return int32(MapGen().RebuildWallsAtGrid((*mapgen.Int2)(unsafe.Pointer(point))))
}

func nox_xxx_mapGenGetObjID_527940(a1 *int8) int32 {
	if a1 == nil {
		return int32(MapGen().SelectObjectTypeRaw("", false))
	}
	return int32(MapGen().SelectObjectTypeRaw(GoString(a1), true))
}

func nox_xxx_mapGenPlaceObj_5279B0(pos *float2) *float32 {
	return (*float32)(unsafe.Pointer(MapGen().PlaceSelectedObject((*types.Pointf)(unsafe.Pointer(pos)))))
}

func nox_xxx_mapGenMoveObject_527A10(raw *float32, pos *float2) *float32 {
	return (*float32)(unsafe.Pointer(MapGen().MoveObjectToMapPos((*server.Object)(unsafe.Pointer(raw)), (*types.Pointf)(unsafe.Pointer(pos)))))
}

func nox_xxx_mapGenOrientObj_527C60(a1, a2 int32) int32 {
	return int32(MapGen().OrientObject((*server.Object)(intPtr(a1)), int32(a2)))
}

func sub_527D50(a1 int32, a2 *int8) int32 {
	if a2 == nil {
		return int32(MapGen().SetExitMapName((*server.Object)(intPtr(a1)), "", false))
	}
	return int32(MapGen().SetExitMapName((*server.Object)(intPtr(a1)), GoString(a2), true))
}

func nox_xxx_mapGenFinishSpellbook_527DB0(a1 int32, a2 int8) int32 {
	return int32(MapGen().SetSpellbookSpell((*server.Object)(intPtr(a1)), byte(a2)))
}

func sub_543110(lpExistingFileName *int8, a2 *int32) int32 {
	args := unsafe.Slice((*int32)(unsafe.Pointer(a2)), 2)
	return int32(MapGen().RewritePrefabScripts(GoString(lpExistingFileName), args[0], args[1]))
}

func sub_543680(a1 *float32) int32 {
	return int32(MapGen().PaintFloorEdgeAt((*types.Pointf)(unsafe.Pointer(a1))))
}

func sub_5437E0(a1 *int32, a2, a3 int32) int32 {
	return int32(MapGen().FloodFillFloorEdge((*mapgen.Int2)(unsafe.Pointer(a1)), (*mapgen.TilePlacement)(intPtr(a2)), int32(a3)))
}

func sub_54B2D0(a1 *int32, a2 int32, a3 *uint32) int32 {
	return int32(MapGen().ConnectPrefabExit((*mapgen.Prefab)(unsafe.Pointer(a1)), int32(a2), (*mapgen.Room)(unsafe.Pointer(a3))))
}

func sub_54B810(a1, a2 int32, a3 *int32, a4 *int2, a5 int32) int32 {
	return int32(MapGen().ConnectHallVertical((*mapgen.Room)(intPtr(a1)), (*mapgen.Room)(intPtr(a2)), (*mapgen.Int2)(unsafe.Pointer(a3)), (*mapgen.Int2)(unsafe.Pointer(a4)), int32(a5)))
}

func sub_54BA60(a1, a2, a3, a4 int32) int32 {
	return int32(MapGen().CommitHallChain((*mapgen.Room)(intPtr(a1)), (*mapgen.Room)(intPtr(a2)), int32(a3), int32(a4)))
}

func sub_54BB20(a1, a2 int32, a3 *int32, a4 *uint32, a5 int32) int32 {
	return int32(MapGen().ConnectHallHorizontal((*mapgen.Room)(intPtr(a1)), (*mapgen.Room)(intPtr(a2)), (*mapgen.Int2)(unsafe.Pointer(a3)), (*mapgen.Int2)(unsafe.Pointer(a4)), int32(a5)))
}

func sub_54BD90(a1, a2 int32, a3, a4 *int32, a5 int32) int32 {
	return int32(MapGen().ConnectHallCornerUp((*mapgen.Room)(intPtr(a1)), (*mapgen.Room)(intPtr(a2)), (*mapgen.Int2)(unsafe.Pointer(a3)), (*mapgen.Int2)(unsafe.Pointer(a4)), int32(a5)))
}

func sub_54BF20(a1, a2 int32, a3, a4 *int32, a5 int32) int32 {
	return int32(MapGen().ConnectHallCornerDown((*mapgen.Room)(intPtr(a1)), (*mapgen.Room)(intPtr(a2)), (*mapgen.Int2)(unsafe.Pointer(a3)), (*mapgen.Int2)(unsafe.Pointer(a4)), int32(a5)))
}
