package legacy

/*
#include <string.h>
#include "GAME3_2.h"
#include "GAME4.h"
#include "GAME4_2.h"
#include "GAME5.h"
#include "server__mapgen__generate__populate.h"
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapgen"
)

// Thin C-ABI forwarding shims for package mapgen.

//export sub_4D39F0
func sub_4D39F0(a3 *C.char) C.int {
	C.memset(memmap.PtrOff(0x973F18, 35912), 0, 0x48)
	if a3 == nil {
		res := MapGen().InitRaw("", false)
		*memmap.PtrUint8(0x973F18, 42152) = *memmap.PtrUint8(0x5D4594, 1549780)
		*memmap.PtrUint8(0x973F18, 40104) = *memmap.PtrUint8(0x5D4594, 1549784)
		*memmap.PtrUint8(0x973F18, 36008) = *memmap.PtrUint8(0x5D4594, 1549788)
		*memmap.PtrUint8(0x973F18, 38056) = *memmap.PtrUint8(0x5D4594, 1549792)
		return C.int(res)
	}
	return C.int(MapGen().InitRaw(GoString(a3), true))
}

//export nox_xxx_mapGenFixCoords_4D3D90
func nox_xxx_mapGenFixCoords_4D3D90(a1, a2 *C.float2) C.int {
	return C.int(mapgen.FixCoords((*types.Pointf)(unsafe.Pointer(a1)), (*types.Pointf)(unsafe.Pointer(a2))))
}

//export sub_4D42C0
func sub_4D42C0() C.int { return C.int(uintptr(unsafe.Pointer(MapGen().RootRoom()))) }

//export sub_4D42E0
func sub_4D42E0(a1 *C.char) C.uint { return C.uint(MapGen().SetTheme(GoString(a1))) }

//export nox_xxx_getRandMapName_4D4310
func nox_xxx_getRandMapName_4D4310() *C.char { return (*C.char)(memmap.PtrOff(0x587000, 197860)) }

//export nox_xxx_mapGenStart_4D4320
func nox_xxx_mapGenStart_4D4320() C.int { return C.int(MapGen().Start()) }

//export nox_xxx_mapGenStep_4D44E0
func nox_xxx_mapGenStep_4D44E0() C.int { return C.int(MapGen().Step()) }

//export nox_xxx_mapgen_Doors_4D4790
func nox_xxx_mapgen_Doors_4D4790() *C.float {
	MapGen().PlaceAdjacentDoors()
	return nil
}

//export nox_xxx_mapGenMkSmallRoom_4D4F40
func nox_xxx_mapGenMkSmallRoom_4D4F40(a1 *C.uint32_t) *C.nox_mapgen_room_t {
	return (*C.nox_mapgen_room_t)(unsafe.Pointer(MapGen().MakeSmallRoom((*mapgen.Theme)(unsafe.Pointer(a1)))))
}

//export sub_4D52F0
func sub_4D52F0() { MapGen().GrowFromStartRooms() }

//export sub_4D5350
func sub_4D5350(a1 *C.nox_mapgen_room_t, a2, a3, a4, a5 C.int) C.int {
	return C.int(MapGen().GrowStep((*mapgen.Room)(unsafe.Pointer(a1)), int32(a2), int32(a3), int32(a4), int32(a5)))
}

//export nox_xxx_mapGenFillRoom_4D53B0
func nox_xxx_mapGenFillRoom_4D53B0(a1 *C.nox_mapgen_room_t, a2, a3, a4, a5 C.int) C.int {
	return C.int(MapGen().FillRoom((*mapgen.Room)(unsafe.Pointer(a1)), int32(a2), int32(a3), int32(a4), int32(a5)))
}

//export sub_4D5630
func sub_4D5630(a1 *C.nox_mapgen_room_t, a2, a3, a4, a5 C.int) C.int {
	return C.int(MapGen().GrowHall((*mapgen.Room)(unsafe.Pointer(a1)), int32(a2), int32(a3), int32(a4), int32(a5)))
}

//export sub_4D5D20
func sub_4D5D20(a1 *C.nox_mapgen_room_t) C.int {
	return C.int(MapGen().HallBranchChoice((*mapgen.Room)(unsafe.Pointer(a1))))
}

//export nox_xxx_mapGenStartAlt_4D5F30
func nox_xxx_mapGenStartAlt_4D5F30() C.int { return C.int(MapGen().StartAlt()) }

//export sub_5029A0
func sub_5029A0(a1 *C.char) C.int { return C.int(MapGen().FindPrefabIndex(GoString(a1))) }

//export sub_5029F0
func sub_5029F0(a1 C.int) C.int { return C.int(MapGen().PrefabNamePtr(int32(a1))) }

//export sub_502A20
func sub_502A20() C.int { return C.int(MapGen().PrefabCount()) }

//export sub_502A50
func sub_502A50(a1 *C.char) C.int {
	if a1 == nil {
		return C.int(MapGen().SetPrefabPathRaw("", false, memmap.Uint8(0x5D4594, 1599608)))
	}
	return C.int(MapGen().SetPrefabPathRaw(GoString(a1), true, 0))
}

//export sub_502AB0
func sub_502AB0(a1 *C.char) C.int {
	if a1 == nil {
		return C.int(MapGen().SetPrefabPath2Raw("", false, memmap.Uint8(0x5D4594, 1599612)))
	}
	return C.int(MapGen().SetPrefabPath2Raw(GoString(a1), true, 0))
}

//export sub_502B10
func sub_502B10() C.int { return C.int(MapGen().LoadPrefabCatalog()) }

//export sub_502D70
func sub_502D70(a1 C.int) C.int { return C.int(MapGen().SelectPrefab(int32(a1))) }

//export sub_502DA0
func sub_502DA0(a1 *C.char) *C.FILE { return (*C.FILE)(MapGen().OpenPrefabFile(GoString(a1))) }

//export sub_502DF0
func sub_502DF0() *C.FILE { return (*C.FILE)(MapGen().ClosePrefabFile()) }

//export sub_502E10
func sub_502E10(a1 C.int) *C.FILE { return (*C.FILE)(MapGen().SeekPrefab(int32(a1))) }

//export sub_502E70
func sub_502E70(a1 C.int) C.double { return C.double(MapGen().PrefabWidth(int32(a1))) }

//export sub_502EA0
func sub_502EA0(a1 C.int) C.double { return C.double(MapGen().PrefabHeight(int32(a1))) }

//export nox_xxx_mapgenSaveMap_503830
func nox_xxx_mapgenSaveMap_503830(a1 C.int) C.int { return C.int(MapGen().LoadPrefabMap(int32(a1))) }

//export sub_503B30
func sub_503B30(a1 *C.float2) C.int {
	return C.int(MapGen().StampPrefabAt((*types.Pointf)(unsafe.Pointer(a1))))
}

//export sub_503EC0
func sub_503EC0(a1 C.int, a2 *C.float) C.int {
	return C.int(MapGen().PrefabObjectOffset((*server.Object)(intPtr(a1)), (*types.Pointf)(unsafe.Pointer(a2))))
}

//export sub_504980
func sub_504980() C.int { return C.int(uintptr(unsafe.Pointer(MapGen().FirstPrefabObject()))) }

//export sub_5049C0
func sub_5049C0(a1 C.int) C.int {
	return C.int(uintptr(unsafe.Pointer(mapgen.NextPrefabObject((*server.Object)(intPtr(a1))))))
}

//export sub_504A10
func sub_504A10(a1 C.int) C.int {
	return C.int(MapGen().RemovePrefabObject((*server.Object)(intPtr(a1))))
}

//export sub_51D0E0
func sub_51D0E0() { MapGen().ResetLastWaypoint() }

//export sub_51D0F0
func sub_51D0F0(a1 C.char) C.int { return C.int(MapGen().SetWaypointFlags(byte(a1))) }

//export sub_51D100
func sub_51D100(a1 C.int) C.int { return C.int(MapGen().SetWaypointAutoLink(int32(a1))) }

//export sub_51D120
func sub_51D120(a1 *C.float) *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(MapGen().CreateWaypointAt((*types.Pointf)(unsafe.Pointer(a1)))))
}

//export sub_51D1A0
func sub_51D1A0(a1 *C.float2) *C.float {
	return (*C.float)(unsafe.Pointer(MapGen().FindWaypointAt((*types.Pointf)(unsafe.Pointer(a1)))))
}

//export sub_51D2C0
func sub_51D2C0(a1, a2 C.int) C.int {
	return C.int(MapGen().LinkWaypoints((*server.Waypoint)(intPtr(a1)), (*server.Waypoint)(intPtr(a2))))
}

//export sub_51D3F0
func sub_51D3F0(a1, a2 *C.float2) *C.float2 {
	return (*C.float2)(intPtr(C.int(MapGen().LinkWaypointsAt((*types.Pointf)(unsafe.Pointer(a1)), (*types.Pointf)(unsafe.Pointer(a2))))))
}

//export sub_51D5E0
func sub_51D5E0(a1 *C.float) *C.float {
	return (*C.float)(MapGen().PaintTileAt((*types.Pointf)(unsafe.Pointer(a1))))
}

//export sub_51DD50
func sub_51DD50(a1, a2, a3, a4 C.int) {
	MapGen().PushWallFix(int32(a1), int32(a2), int32(a3), int32(a4))
}

//export sub_51DE30
func sub_51DE30(a1, a2, a3 *C.uint32_t) C.int {
	return C.int(MapGen().PopWallFix((*uint32)(unsafe.Pointer(a1)), (*uint32)(unsafe.Pointer(a2)), (*uint32)(unsafe.Pointer(a3))))
}

//export nox_xxx_mapGenSpellIdByName_51E1D0
func nox_xxx_mapGenSpellIdByName_51E1D0(a1 *C.char) C.int {
	return C.int(MapGen().SpellIDByName(GoString(a1)))
}

//export nox_xxx_mapGenReadTheme_51E260
func nox_xxx_mapGenReadTheme_51E260(a1 *C.int, a2 C.int) C.int {
	return C.int(MapGen().ReadTheme((*mapgen.Theme)(unsafe.Pointer(a1)), GoString((*C.char)(intPtr(a2)))))
}

//export nox_xxx_mapGenReadLine_51E540
func nox_xxx_mapGenReadLine_51E540(a1 *C.FILE, a2 *C.uint8_t) C.int {
	return C.int(MapGen().ReadLine(unsafe.Pointer(a1), (*byte)(unsafe.Pointer(a2))))
}

//export sub_51E570
func sub_51E570(a1 *C.FILE, a2 *C.uint8_t) C.int {
	return C.int(MapGen().ReadWordRaw(unsafe.Pointer(a1), (*byte)(unsafe.Pointer(a2))))
}

//export sub_51E630
func sub_51E630(a1 *C.FILE) C.int { return C.int(MapGen().SkipLine(unsafe.Pointer(a1))) }

//export sub_51E670
func sub_51E670(a1 *C.FILE) C.int { return C.int(MapGen().EvalDirective(unsafe.Pointer(a1))) }

//export sub_51E720
func sub_51E720(a1 *C.FILE) C.int { return C.int(MapGen().SkipToEndif(unsafe.Pointer(a1))) }

//export sub_51E780
func sub_51E780(a1 *C.FILE) C.int { return C.int(MapGen().SkipToElseOrEndif(unsafe.Pointer(a1))) }

//export sub_51E800
func sub_51E800(a1 C.int, a2 *C.uint32_t) C.int {
	return C.int(MapGen().EvalCondition(intPtr(a1), (*uint32)(unsafe.Pointer(a2))))
}

//export sub_51EAF0
func sub_51EAF0(a1 C.int, a2 *C.uint32_t) C.int {
	return C.int(MapGen().ReadCompareOp(intPtr(a1), (*uint32)(unsafe.Pointer(a2))))
}

//export nox_xxx_genReadAlgData_51EBB0
func nox_xxx_genReadAlgData_51EBB0(a1 C.int, a2 *C.FILE) C.int {
	return C.int(MapGen().ReadAlgData((*mapgen.Theme)(intPtr(a1)), unsafe.Pointer(a2)))
}

//export nox_xxx_genReadSpellSet_51EFB0
func nox_xxx_genReadSpellSet_51EFB0(a1 C.int, a2 *C.FILE) C.int {
	return C.int(MapGen().ReadSpellSet((*mapgen.Theme)(intPtr(a1)), unsafe.Pointer(a2)))
}

//export nox_xxx_genReadWeaponSet_51F030
func nox_xxx_genReadWeaponSet_51F030(a1 C.int, a2 *C.FILE) C.int {
	return C.int(MapGen().ReadWeaponSet((*mapgen.Theme)(intPtr(a1)), unsafe.Pointer(a2)))
}

//export nox_xxx_mapGenFreeStr_51F1F0
func nox_xxx_mapGenFreeStr_51F1F0(lpMem *C.nox_mapgen_itemSet_t) {
	MapGen().FreeItemSet((*mapgen.ItemSet)(unsafe.Pointer(lpMem)))
}

//export sub_51F230
func sub_51F230(a1 *C.nox_mapgen_itemSet_t, a2 *C.FILE) C.int {
	return C.int(MapGen().ReadItemSetModifiers((*mapgen.ItemSet)(unsafe.Pointer(a1)), unsafe.Pointer(a2)))
}

//export nox_xxx_genReadArmorSet_51F640
func nox_xxx_genReadArmorSet_51F640(a1 C.int, a2 *C.FILE) C.int {
	return C.int(MapGen().ReadArmorSet((*mapgen.Theme)(intPtr(a1)), unsafe.Pointer(a2)))
}

//export nox_xxx_genReadExit_51F800
func nox_xxx_genReadExit_51F800(a1 C.int, a2 *C.FILE) C.int {
	return C.int(MapGen().ReadExit((*mapgen.Theme)(intPtr(a1)), unsafe.Pointer(a2)))
}

//export nox_xxx_genReadDecor_51F9F0
func nox_xxx_genReadDecor_51F9F0(a1 *C.uint32_t, a2 *C.FILE) C.int {
	return C.int(MapGen().ReadDecor((*mapgen.Theme)(unsafe.Pointer(a1)), unsafe.Pointer(a2)))
}

//export nox_xxx_genDecorReadWallFloor_51FE00
func nox_xxx_genDecorReadWallFloor_51FE00(a1 *C.nox_mapgen_decor_t, a2 *C.FILE) *C.nox_mapgen_wallFloor_t {
	return (*C.nox_mapgen_wallFloor_t)(unsafe.Pointer(MapGen().ReadDecorWallFloor((*mapgen.Decor)(unsafe.Pointer(a1)), unsafe.Pointer(a2))))
}

//export sub_51FEC0
func sub_51FEC0(a1 *C.nox_mapgen_wallFloor_t, a2 C.int, a3 *C.FILE) C.int {
	return C.int(MapGen().ReadWallFloorItem((*mapgen.WallFloor)(unsafe.Pointer(a1)), int32(a2), unsafe.Pointer(a3)))
}

//export nox_xxx_genDecorReadDecorSet_51FFA0
func nox_xxx_genDecorReadDecorSet_51FFA0(d *C.nox_mapgen_decor_t, f *C.FILE) C.int {
	return C.int(MapGen().ReadDecorSet((*mapgen.Decor)(unsafe.Pointer(d)), unsafe.Pointer(f)))
}

//export nox_xxx_gen_520380
func nox_xxx_gen_520380(f *C.FILE) *C.nox_mapgen_contains_t {
	return (*C.nox_mapgen_contains_t)(unsafe.Pointer(MapGen().ReadContains(unsafe.Pointer(f))))
}

//export nox_xxx_gen_5205B0
func nox_xxx_gen_5205B0(f *C.FILE) *C.nox_mapgen_foreach_t {
	return (*C.nox_mapgen_foreach_t)(unsafe.Pointer(MapGen().ReadForEach(unsafe.Pointer(f))))
}

//export nox_xxx_genDecorReadCopy_520660
func nox_xxx_genDecorReadCopy_520660(theme *C.uint32_t, d *C.nox_mapgen_decor_t, f *C.FILE) C.int {
	return C.int(MapGen().ReadDecorCopy((*mapgen.Theme)(unsafe.Pointer(theme)), (*mapgen.Decor)(unsafe.Pointer(d)), unsafe.Pointer(f)))
}

//export nox_xxx_genDecorReadOccurConstraint_520810
func nox_xxx_genDecorReadOccurConstraint_520810(d *C.nox_mapgen_decor_t, f *C.FILE) C.int {
	return C.int(MapGen().ReadDecorOccurConstraint((*mapgen.Decor)(unsafe.Pointer(d)), unsafe.Pointer(f)))
}

//export nox_xxx_genDecorReadOccurLimit_5208D0
func nox_xxx_genDecorReadOccurLimit_5208D0(d *C.nox_mapgen_decor_t, f *C.FILE) C.int {
	return C.int(MapGen().ReadDecorOccurLimit((*mapgen.Decor)(unsafe.Pointer(d)), unsafe.Pointer(f)))
}

//export nox_xxx_genDecorReadFrequency_520910
func nox_xxx_genDecorReadFrequency_520910(d *C.nox_mapgen_decor_t, f *C.FILE) C.int {
	return C.int(MapGen().ReadDecorFrequency((*mapgen.Decor)(unsafe.Pointer(d)), unsafe.Pointer(f)))
}

//export nox_xxx_genDecorReadRoomSizeCon_5209F0
func nox_xxx_genDecorReadRoomSizeCon_5209F0(d *C.nox_mapgen_decor_t, f *C.FILE) C.int {
	return C.int(MapGen().ReadDecorRoomSizeCon((*mapgen.Decor)(unsafe.Pointer(d)), unsafe.Pointer(f)))
}

//export nox_xxx_genDecorReadDoor_520A90
func nox_xxx_genDecorReadDoor_520A90(d *C.nox_mapgen_decor_t, f *C.FILE) C.int {
	return C.int(MapGen().ReadDecorDoor((*mapgen.Decor)(unsafe.Pointer(d)), unsafe.Pointer(f)))
}

//export nox_xxx_genDecorReadDoubleDoor_520AB0
func nox_xxx_genDecorReadDoubleDoor_520AB0(d *C.nox_mapgen_decor_t, f *C.FILE) C.int {
	return C.int(MapGen().ReadDecorDoubleDoor((*mapgen.Decor)(unsafe.Pointer(d)), unsafe.Pointer(f)))
}

//export nox_xxx_mapgenCheckSettings_520AD0
func nox_xxx_mapgenCheckSettings_520AD0(a1 *C.int) C.int {
	return C.int(mapgen.CheckDecorSettings((*mapgen.DecorGroup)(unsafe.Pointer(a1))))
}

//export nox_xxx_genReadPrefab_520BF0
func nox_xxx_genReadPrefab_520BF0(theme C.int, f *C.FILE) C.int {
	return C.int(MapGen().ReadPrefab((*mapgen.Theme)(intPtr(theme)), unsafe.Pointer(f)))
}

//export sub_520CE0
func sub_520CE0(theme C.int, f *C.FILE) *C.nox_mapgen_prefab_t {
	return (*C.nox_mapgen_prefab_t)(unsafe.Pointer(MapGen().ReadPrefabAreaMap((*mapgen.Theme)(intPtr(theme)), unsafe.Pointer(f))))
}

//export sub_520D50
func sub_520D50(a1 *C.uint32_t) *C.uint32_t {
	MapGen().FreeTheme((*mapgen.Theme)(unsafe.Pointer(a1)))
	return nil
}

//export nox_xxx_mapGenRoundFloatToPtr_520DF0
func nox_xxx_mapGenRoundFloatToPtr_520DF0(a1 *C.float2, a2 *C.uint32_t) C.longlong {
	return C.longlong(mapgen.RoundFloatToGrid((*types.Pointf)(unsafe.Pointer(a1)), (*mapgen.Int2)(unsafe.Pointer(a2))))
}

//export sub_520E60
func sub_520E60(a1 *C.int2) *C.nox_mapgen_gridCell_t {
	return (*C.nox_mapgen_gridCell_t)(unsafe.Pointer(MapGen().GridCellAt((*mapgen.Int2)(unsafe.Pointer(a1)))))
}

//export sub_520EA0
func sub_520EA0(a1 C.int) C.int {
	return C.int(MapGen().AllocGrid((*mapgen.Theme)(intPtr(a1))))
}

//export sub_520F80
func sub_520F80() { MapGen().FreeGrid() }

//export sub_521100
func sub_521100(r *C.nox_mapgen_room_t) C.int {
	return C.int(MapGen().MarkRoomCells((*mapgen.Room)(unsafe.Pointer(r))))
}

//export sub_521180
func sub_521180(r *C.nox_mapgen_room_t) C.int {
	return C.int(MapGen().ClearRoomCells((*mapgen.Room)(unsafe.Pointer(r))))
}

//export sub_521200
func sub_521200(r *C.nox_mapgen_room_t) *C.nox_mapgen_room_t {
	return (*C.nox_mapgen_room_t)(unsafe.Pointer(MapGen().RoomOverlaps((*mapgen.Room)(unsafe.Pointer(r)))))
}

//export sub_521290
func sub_521290(a1 *C.int2) *C.nox_mapgen_room_t {
	return (*C.nox_mapgen_room_t)(unsafe.Pointer(MapGen().RoomAt((*mapgen.Int2)(unsafe.Pointer(a1)))))
}

//export sub_5212B0
func sub_5212B0(r, block *C.nox_mapgen_room_t) C.int {
	return C.int(MapGen().SeparateRoom((*mapgen.Room)(unsafe.Pointer(r)), (*mapgen.Room)(unsafe.Pointer(block))))
}

//export nox_xxx_mapgenAllocBuffer_5213E0
func nox_xxx_mapgenAllocBuffer_5213E0() C.int { return C.int(MapGen().AllocBuffer()) }

//export nox_xxx_mapgenFreeBuffer_521400
func nox_xxx_mapgenFreeBuffer_521400() { MapGen().FreeBuffer() }

//export nox_xxx_mapGenGetTopRoom_521710
func nox_xxx_mapGenGetTopRoom_521710() *C.nox_mapgen_room_t {
	return (*C.nox_mapgen_room_t)(unsafe.Pointer(MapGen().TopRoom()))
}

//export sub_521720
func sub_521720(a1 *C.nox_mapgen_room_t) *C.nox_mapgen_room_t {
	return (*C.nox_mapgen_room_t)(unsafe.Pointer(mapgen.NextRoom((*mapgen.Room)(unsafe.Pointer(a1)))))
}

//export nox_xxx_mapGenAddNewRoom_521730
func nox_xxx_mapGenAddNewRoom_521730(r *C.nox_mapgen_room_t) C.int {
	return C.int(MapGen().AddNewRoom((*mapgen.Room)(unsafe.Pointer(r))))
}

//export sub_521760
func sub_521760(r *C.nox_mapgen_room_t) C.int {
	return C.int(MapGen().RemoveRoom((*mapgen.Room)(unsafe.Pointer(r))))
}

//export sub_5217A0
func sub_5217A0(theme C.int, r *C.nox_mapgen_room_t) C.int {
	return C.int(mapgen.RoomFitsTheme((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r))))
}

//export sub_521820
func sub_521820(theme C.int, r *C.nox_mapgen_room_t) C.int {
	return C.int(MapGen().RoomFitsAndClear((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r))))
}

//export nox_xxx_mapGenUpdateRoomRect_521850
func nox_xxx_mapGenUpdateRoomRect_521850(a1 *C.nox_mapgen_room_t) C.int {
	return C.int(uintptr(unsafe.Pointer(mapgen.UpdateRoomRect((*mapgen.Room)(unsafe.Pointer(a1))))))
}

//export nox_xxx_mapGenSetRoomPos_521880
func nox_xxx_mapGenSetRoomPos_521880(a1 *C.nox_mapgen_room_t, a2 *C.float2) C.int {
	return C.int(uintptr(unsafe.Pointer(mapgen.SetRoomPos((*mapgen.Room)(unsafe.Pointer(a1)), (*types.Pointf)(unsafe.Pointer(a2))))))
}

//export sub_5218B0
func sub_5218B0(a1 *C.nox_mapgen_room_t, a2 C.int) C.int {
	return C.int(mapgen.HasRoomLink((*mapgen.Room)(unsafe.Pointer(a1)), int32(a2)))
}

//export sub_521900
func sub_521900(a1, a2 *C.nox_mapgen_room_t, a3 C.int) C.int {
	return C.int(mapgen.LinkRoom((*mapgen.Room)(unsafe.Pointer(a1)), (*mapgen.Room)(unsafe.Pointer(a2)), int32(a3)))
}

//export nox_xxx_mapGenMakeRoomStruct_521940
func nox_xxx_mapGenMakeRoomStruct_521940(w, h C.int) *C.nox_mapgen_room_t {
	return (*C.nox_mapgen_room_t)(unsafe.Pointer(MapGen().MakeRoomStruct(int32(w), int32(h))))
}

//export nox_xxx_mapGenPrepareRoom_521990
func nox_xxx_mapGenPrepareRoom_521990(theme C.int) *C.nox_mapgen_room_t {
	return (*C.nox_mapgen_room_t)(unsafe.Pointer(MapGen().PrepareRoom((*mapgen.Theme)(intPtr(theme)))))
}

//export sub_521A10
func sub_521A10(lpMem *C.nox_mapgen_room_t) {
	MapGen().FreeRoom((*mapgen.Room)(unsafe.Pointer(lpMem)))
}

//export nox_xxx_mapGenFreeTopRoom_521A40
func nox_xxx_mapGenFreeTopRoom_521A40() *C.uint32_t {
	MapGen().FreeAllRooms()
	return nil
}

//export sub_521A70
func sub_521A70(a1, a2 *C.nox_mapgen_room_t, a3 C.int) C.int {
	return C.int(MapGen().LinkRoomsBoth((*mapgen.Room)(unsafe.Pointer(a1)), (*mapgen.Room)(unsafe.Pointer(a2)), int32(a3)))
}

//export sub_521AA0
func sub_521AA0(a1 *C.nox_mapgen_room_t, a2 C.int) C.int {
	return C.int(mapgen.IsHallOppositeSide((*mapgen.Room)(unsafe.Pointer(a1)), int32(a2)))
}

//export sub_521B00
func sub_521B00(a1, a2 *C.nox_mapgen_room_t) C.double {
	return C.double(MapGen().RoomAlignX((*mapgen.Room)(unsafe.Pointer(a1)), (*mapgen.Room)(unsafe.Pointer(a2))))
}

//export sub_521B30
func sub_521B30(a1, a2 *C.nox_mapgen_room_t) C.double {
	return C.double(MapGen().RoomAlignY((*mapgen.Room)(unsafe.Pointer(a1)), (*mapgen.Room)(unsafe.Pointer(a2))))
}

//export sub_521B60
func sub_521B60(a1, a2 *C.nox_mapgen_room_t) C.double {
	return C.double(MapGen().RoomAlignRevX((*mapgen.Room)(unsafe.Pointer(a1)), (*mapgen.Room)(unsafe.Pointer(a2))))
}

//export sub_521B90
func sub_521B90(a1, a2 *C.nox_mapgen_room_t) C.double {
	return C.double(MapGen().RoomAlignRevY((*mapgen.Room)(unsafe.Pointer(a1)), (*mapgen.Room)(unsafe.Pointer(a2))))
}

//export sub_521BC0
func sub_521BC0(r *C.nox_mapgen_room_t, pos *C.float2, w, h C.float) *C.nox_mapgen_roomObj_t {
	return (*C.nox_mapgen_roomObj_t)(unsafe.Pointer(MapGen().AddRoomObj((*mapgen.Room)(unsafe.Pointer(r)), (*types.Pointf)(unsafe.Pointer(pos)), float32(w), float32(h))))
}

//export sub_521C10
func sub_521C10(a1 *C.nox_mapgen_room_t) *C.uint32_t {
	MapGen().ClearPrefabRoomObjs((*mapgen.Room)(unsafe.Pointer(a1)))
	return nil
}

//export nox_xxx_mapgen_521C60
func nox_xxx_mapgen_521C60(theme C.int, rules *C.nox_mapgen_foreach_t) C.int {
	return C.int(MapGen().ApplyForEachRules((*mapgen.Theme)(intPtr(theme)), (*mapgen.ForEach)(unsafe.Pointer(rules))))
}

//export sub_521CB0
func sub_521CB0(theme C.int, r *C.nox_mapgen_room_t, item *C.nox_mapgen_decorItem_t, index C.int) C.int {
	return C.int(MapGen().PlaceDecorPrefab((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r)), (*mapgen.DecorItem)(unsafe.Pointer(item)), int32(index)))
}

//export sub_521EB0
func sub_521EB0(a1 *C.nox_mapgen_room_t, a2 *C.nox_mapgen_roomObj_t) C.int {
	return C.int(mapgen.RoomObjFits((*mapgen.Room)(unsafe.Pointer(a1)), (*mapgen.RoomObj)(unsafe.Pointer(a2))))
}

//export sub_521F10
func sub_521F10(r *C.nox_mapgen_room_t, q *C.nox_mapgen_roomObj_t) C.int {
	return C.int(uintptr(unsafe.Pointer(mapgen.RoomObjOverlaps((*mapgen.Room)(unsafe.Pointer(r)), (*mapgen.RoomObj)(unsafe.Pointer(q))))))
}

//export nox_xxx_mapgen_521FE0
func nox_xxx_mapgen_521FE0(theme, owner C.int, list *C.nox_mapgen_contains_t) {
	MapGen().ApplyContainsRules((*mapgen.Theme)(intPtr(theme)), (*server.Object)(intPtr(owner)), (*mapgen.Contains)(unsafe.Pointer(list)))
}

//export nox_xxx_mapGenMakeSpellbook_5220E0
func nox_xxx_mapGenMakeSpellbook_5220E0(theme C.int, name *C.char) *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(MapGen().MakeSpellbook((*mapgen.Theme)(intPtr(theme)), GoString(name))))
}

//export nox_xxx_mapGenMakeEnchantedItem_5221A0
func nox_xxx_mapGenMakeEnchantedItem_5221A0(name *C.char, set *C.nox_mapgen_itemSet_t, count C.int) *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(MapGen().MakeEnchantedItem(GoString(name), (*mapgen.ItemSet)(unsafe.Pointer(set)), int32(count))))
}

//export sub_522300
func sub_522300(a1 C.int, a2 *C.uint32_t) *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(mapgen.AddToInventory((*server.Object)(intPtr(a1)), (*server.Object)(unsafe.Pointer(a2)))))
}

//export nox_xxx_mapgen_522340
func nox_xxx_mapgen_522340(theme C.int, r *C.nox_mapgen_room_t) {
	MapGen().PopulateRoomDecorSets((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r)))
}

//export nox_xxx_mapgen_522370
func nox_xxx_mapgen_522370(theme C.int, r *C.nox_mapgen_room_t, set *C.nox_mapgen_decorSet_t) {
	MapGen().PopulateDecorSet((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r)), (*mapgen.DecorSet)(unsafe.Pointer(set)))
}

//export nox_xxx_mapgen_5224B0
func nox_xxx_mapgen_5224B0(theme C.int, r *C.nox_mapgen_room_t, item *C.nox_mapgen_decorItem_t) *C.float {
	return (*C.float)(MapGen().PopulateDecorItem((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r)), (*mapgen.DecorItem)(unsafe.Pointer(item))))
}

//export sub_5226D0
func sub_5226D0(r *C.nox_mapgen_room_t, scale C.float, out C.int) C.int {
	return C.int(MapGen().SampleRoom((*mapgen.Room)(unsafe.Pointer(r)), float32(scale), (*types.Pointf)(intPtr(out))))
}

//export sub_5227B0
func sub_5227B0(r *C.nox_mapgen_room_t, p *C.float) C.int {
	return C.int(mapgen.PointInRoomObjs((*mapgen.Room)(unsafe.Pointer(r)), (*types.Pointf)(unsafe.Pointer(p))))
}

//export nox_xxx_mapGenMakeMonsterInRoom_522810
func nox_xxx_mapGenMakeMonsterInRoom_522810(r *C.nox_mapgen_room_t, name *C.char) C.int {
	return C.int(uintptr(unsafe.Pointer(MapGen().MakeMonsterInRoom((*mapgen.Room)(unsafe.Pointer(r)), GoString(name)))))
}

//export nox_xxx_mapGenFinishPopulate_5228B0_mapgen_populate
func nox_xxx_mapGenFinishPopulate_5228B0_mapgen_populate(a1 C.int) {
	MapGen().FinishPopulate((*mapgen.Theme)(intPtr(a1)))
}

//export nox_xxx_mapGenMakeExit_522A40
func nox_xxx_mapGenMakeExit_522A40(a1 C.int) C.int {
	return C.int(MapGen().PlaceLevelExit((*mapgen.Theme)(intPtr(a1))))
}

//export nox_xxx_mapgen_522AD0
func nox_xxx_mapgen_522AD0(a1 *C.float, a2 C.int) *C.float {
	return (*C.float)(unsafe.Pointer(MapGen().PlaceRoomExitObj((*mapgen.Room)(unsafe.Pointer(a1)), (*mapgen.ThemeExit)(intPtr(a2)))))
}

//export sub_522C80
func sub_522C80(pos *C.float) *C.float {
	return (*C.float)(unsafe.Pointer(MapGen().EnsureWaypointAt((*types.Pointf)(unsafe.Pointer(pos)))))
}

//export sub_522CA0
func sub_522CA0(r *C.nox_mapgen_room_t, p *C.float) C.char {
	return C.char(MapGen().AddRoomPoint((*mapgen.Room)(unsafe.Pointer(r)), (*types.Pointf)(unsafe.Pointer(p))))
}

//export sub_522D30
func sub_522D30(theme C.int) *C.float {
	MapGen().BuildRoomWaypoints((*mapgen.Theme)(intPtr(theme)))
	return nil
}

//export nox_xxx_mapGenTryNextRoom_522F40
func nox_xxx_mapGenTryNextRoom_522F40(theme *C.uint32_t) *C.uchar {
	return (*C.uchar)(unsafe.Pointer(MapGen().ConnectRoomWaypoints((*mapgen.Theme)(unsafe.Pointer(theme)))))
}

//export nox_xxx_mapGenSetFlags_5235F0
func nox_xxx_mapGenSetFlags_5235F0(code C.char) { MapGen().ReportProgress(int8(code)) }

//export nox_xxx_mapGenCheckRoomType_5238F0
func nox_xxx_mapGenCheckRoomType_5238F0(a1 *C.nox_mapgen_room_t) C.int {
	return C.int(mapgen.IsHall((*mapgen.Room)(unsafe.Pointer(a1))))
}

//export sub_523920
func sub_523920(a1 C.int) C.int { return C.int(mapgen.HallToDir(int32(a1))) }

//export sub_523960
func sub_523960(a1 C.int) C.int {
	if a1 >= 0 && a1 < 4 {
		return C.int(MapGen().OppositeDir(int32(a1)))
	}
	return C.int(memmap.Uint32(0x587000, uintptr(254952+4*a1)))
}

//export sub_523970
func sub_523970(a1 C.int) C.int { return C.int(mapgen.TurnRightDir(int32(a1))) }

//export sub_5239B0
func sub_5239B0(a1 C.int) C.int { return C.int(MapGen().TurnLeftDir(int32(a1))) }

//export sub_523A10
func sub_523A10(hall, room *C.nox_mapgen_room_t) C.int {
	return C.int(MapGen().TrimHallAgainstRoom((*mapgen.Room)(unsafe.Pointer(hall)), (*mapgen.Room)(unsafe.Pointer(room))))
}

//export sub_523C30
func sub_523C30(a1 *C.nox_mapgen_room_t, a2 C.int) C.int {
	return C.int(mapgen.HallEndPoint((*mapgen.Room)(unsafe.Pointer(a1)), (*types.Pointf)(intPtr(a2))))
}

//export sub_523CB0
func sub_523CB0(a1 *C.nox_mapgen_room_t, a2 C.int) C.int {
	return C.int(mapgen.HallStartPoint((*mapgen.Room)(unsafe.Pointer(a1)), (*types.Pointf)(intPtr(a2))))
}

//export sub_523D30
func sub_523D30(hall *C.nox_mapgen_room_t, out *C.float) *C.float {
	return (*C.float)(unsafe.Pointer(mapgen.HallCenterPoint((*mapgen.Room)(unsafe.Pointer(hall)), (*types.Pointf)(unsafe.Pointer(out)))))
}

//export sub_523E30
func sub_523E30(kind, width, length C.int) *C.nox_mapgen_room_t {
	return (*C.nox_mapgen_room_t)(unsafe.Pointer(MapGen().MakeHallWithLength(int32(kind), int32(width), int32(length))))
}

//export nox_xxx_mapGenMakeHall_523EC0
func nox_xxx_mapGenMakeHall_523EC0(theme, kind, width C.int) *C.nox_mapgen_room_t {
	return (*C.nox_mapgen_room_t)(unsafe.Pointer(MapGen().MakeHall((*mapgen.Theme)(intPtr(theme)), int32(kind), int32(width))))
}

//export sub_524070
func sub_524070(a1 C.int, a2 *C.nox_mapgen_room_t) C.int {
	return C.int(uintptr(unsafe.Pointer(MapGen().PickBackdropDecor((*mapgen.Theme)(intPtr(a1)), (*mapgen.Room)(unsafe.Pointer(a2))))))
}

//export sub_524090
func sub_524090(a1 *C.nox_mapgen_room_t, a2 *C.int) *C.nox_mapgen_decor_t {
	return (*C.nox_mapgen_decor_t)(unsafe.Pointer(MapGen().PickDecor((*mapgen.Room)(unsafe.Pointer(a1)), (*mapgen.DecorGroup)(unsafe.Pointer(a2)))))
}

//export nox_xxx_mapGenDecorChkConstaint_5241C0
func nox_xxx_mapGenDecorChkConstaint_5241C0(a1 *C.nox_mapgen_decor_t, a2 *C.nox_mapgen_room_t) C.int {
	return C.int(mapgen.DecorCheckConstraint((*mapgen.Decor)(unsafe.Pointer(a1)), (*mapgen.Room)(unsafe.Pointer(a2))))
}

//export nox_xxx_mapGenChkDecorFillsRoom_5241F0
func nox_xxx_mapGenChkDecorFillsRoom_5241F0(a1 *C.nox_mapgen_decor_t, a2 *C.nox_mapgen_room_t) C.int {
	return C.int(mapgen.DecorFillsRoom((*mapgen.Decor)(unsafe.Pointer(a1)), (*mapgen.Room)(unsafe.Pointer(a2))))
}

//export nox_xxx_mapGenDecorChkLimit_524220
func nox_xxx_mapGenDecorChkLimit_524220(a1 *C.int, a2 *C.nox_mapgen_decor_t) C.char {
	return C.char(mapgen.DecorCheckLimit((*mapgen.DecorGroup)(unsafe.Pointer(a1)), (*mapgen.Decor)(unsafe.Pointer(a2))))
}

//export nox_xxx_mapGenMakeRooms_524310
func nox_xxx_mapGenMakeRooms_524310(theme C.int) C.int {
	return C.int(MapGen().AssignRoomDecors((*mapgen.Theme)(intPtr(theme))))
}

//export sub_5244D0
func sub_5244D0(a1 *C.nox_mapgen_decor_t) *C.nox_mapgen_wallFloor_t {
	return (*C.nox_mapgen_wallFloor_t)(unsafe.Pointer(MapGen().PickWallFloor((*mapgen.Decor)(unsafe.Pointer(a1)))))
}

//export sub_524500
func sub_524500(origin *C.float2, n C.int) C.int {
	return C.int(MapGen().PlaceWallSpanH((*types.Pointf)(unsafe.Pointer(origin)), int32(n)))
}

//export sub_524550
func sub_524550(origin *C.int, n C.int) C.int {
	return C.int(MapGen().PlaceWallSpanV((*types.Pointf)(unsafe.Pointer(origin)), int32(n)))
}

//export sub_5245A0
func sub_5245A0(theme C.int, origin *C.float, w, h C.int) *C.float {
	return (*C.float)(MapGen().PaintFloorRect((*types.Pointf)(unsafe.Pointer(origin)), int32(w), int32(h)))
}

//export sub_524610
func sub_524610(theme C.int, origin *C.float, h C.int) *C.float {
	return (*C.float)(MapGen().PaintFloorCol((*types.Pointf)(unsafe.Pointer(origin)), int32(h)))
}

//export sub_524660
func sub_524660(a, b C.float) C.int { return C.int(MapGen().FloatNear(float32(a), float32(b))) }

//export nox_xxx_gen_524680
func nox_xxx_gen_524680(theme C.int, r *C.nox_mapgen_room_t, style *C.nox_mapgen_wallFloor_t) C.int {
	return C.int(MapGen().BuildRoomFloor((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r)), (*mapgen.WallFloor)(unsafe.Pointer(style))))
}

//export sub_524950
func sub_524950(theme C.int, item *C.nox_mapgen_wallFloorItem_t, p *C.float, size *C.int) C.int {
	return C.int(MapGen().FloorRect((*mapgen.Theme)(intPtr(theme)), (*mapgen.WallFloorItem)(unsafe.Pointer(item)), (*types.Pointf)(unsafe.Pointer(p)), (*mapgen.Int2)(unsafe.Pointer(size))))
}

//export sub_5249C0
func sub_5249C0(theme C.int, item *C.nox_mapgen_wallFloorItem_t, p *C.float, size *C.int) C.int {
	return C.int(MapGen().FloorDiamond((*mapgen.Theme)(intPtr(theme)), (*mapgen.WallFloorItem)(unsafe.Pointer(item)), (*types.Pointf)(unsafe.Pointer(p)), (*mapgen.Int2)(unsafe.Pointer(size))))
}

//export sub_524B50
func sub_524B50(theme C.int, item *C.nox_mapgen_wallFloorItem_t, p *C.float, size *C.int) {
	MapGen().FloorIrregular((*mapgen.Theme)(intPtr(theme)), (*mapgen.WallFloorItem)(unsafe.Pointer(item)), (*types.Pointf)(unsafe.Pointer(p)), (*mapgen.Int2)(unsafe.Pointer(size)))
}

//export nox_xxx_gen_524E00
func nox_xxx_gen_524E00(theme C.int, r *C.nox_mapgen_room_t) {
	MapGen().BuildRoomGeometry((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r)))
}

//export sub_524FB0
func sub_524FB0(r, other *C.nox_mapgen_room_t, side C.int) C.int {
	return C.int(MapGen().CutRoomOpening((*mapgen.Room)(unsafe.Pointer(r)), (*mapgen.Room)(unsafe.Pointer(other)), int32(side)))
}

//export sub_525330
func sub_525330(origin *C.float2, n C.int) *C.float2 {
	return (*C.float2)(MapGen().ClearWallH((*types.Pointf)(unsafe.Pointer(origin)), int32(n)))
}

//export sub_525370
func sub_525370(origin *C.float2, n C.int) *C.float2 {
	return (*C.float2)(MapGen().ClearWallV((*types.Pointf)(unsafe.Pointer(origin)), int32(n)))
}

//export sub_5253B0
func sub_5253B0(p *C.float) C.int {
	return C.int(MapGen().FixWallCorner((*types.Pointf)(unsafe.Pointer(p))))
}

//export nox_xxx_mapgen_525510
func nox_xxx_mapgen_525510(theme C.int, r *C.nox_mapgen_room_t) {
	MapGen().PlaceRoomDoors((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r)))
}

//export nox_xxx_mapgen_525570
func nox_xxx_mapgen_525570(theme C.int, r, other *C.nox_mapgen_room_t, side C.int) {
	MapGen().PlaceOpeningDoor((*mapgen.Theme)(intPtr(theme)), (*mapgen.Room)(unsafe.Pointer(r)), (*mapgen.Room)(unsafe.Pointer(other)), int32(side))
}

//export nox_xxx_mapgen_525690
func nox_xxx_mapgen_525690(r *C.nox_mapgen_room_t, p *C.float2, n C.int) C.int {
	return C.int(MapGen().PlaceDoorHSingle((*mapgen.Room)(unsafe.Pointer(r)), (*types.Pointf)(unsafe.Pointer(p)), int32(n)))
}

//export nox_xxx_mapgen_525740
func nox_xxx_mapgen_525740(r *C.nox_mapgen_room_t, p *C.float2, n C.int) C.int {
	return C.int(MapGen().PlaceDoorHDouble((*mapgen.Room)(unsafe.Pointer(r)), (*types.Pointf)(unsafe.Pointer(p)), int32(n)))
}

//export nox_xxx_mapgen_525830
func nox_xxx_mapgen_525830(r *C.nox_mapgen_room_t, p *C.float2, n C.int) C.int {
	return C.int(MapGen().PlaceDoorVSingle((*mapgen.Room)(unsafe.Pointer(r)), (*types.Pointf)(unsafe.Pointer(p)), int32(n)))
}

//export nox_xxx_mapgen_5258E0
func nox_xxx_mapgen_5258E0(r *C.nox_mapgen_room_t, p *C.float2, n C.int) C.int {
	return C.int(MapGen().PlaceDoorVDouble((*mapgen.Room)(unsafe.Pointer(r)), (*types.Pointf)(unsafe.Pointer(p)), int32(n)))
}

//export sub_5259D0
func sub_5259D0() C.double { return C.double(MapGen().LongestDist()) }

//export sub_5259E0
func sub_5259E0() C.int { return C.int(uintptr(unsafe.Pointer(MapGen().FarthestRoom()))) }

//export sub_5259F0
func sub_5259F0(r, prev *C.nox_mapgen_room_t, dist C.float) {
	MapGen().ComputeRoomDistances((*mapgen.Room)(unsafe.Pointer(r)), (*mapgen.Room)(unsafe.Pointer(prev)), float32(dist))
}

//export sub_525AF0
func sub_525AF0(start *C.nox_mapgen_room_t) *C.float {
	return (*C.float)(unsafe.Pointer(MapGen().RankRoomsByDistance((*mapgen.Room)(unsafe.Pointer(start)))))
}

//export sub_525BF0
func sub_525BF0(r *C.nox_mapgen_room_t) {
	MapGen().FindFarthestRoom((*mapgen.Room)(unsafe.Pointer(r)))
}

//export sub_525C90
func sub_525C90() *C.float {
	MapGen().SortRoomsByDistance()
	return nil
}

//export nox_xxx_mapGen_InPrefab1_525D20
func nox_xxx_mapGen_InPrefab1_525D20(theme C.int) C.int {
	return C.int(MapGen().PlacePrefabsPhase1((*mapgen.Theme)(intPtr(theme))))
}

//export sub_525DF0
func sub_525DF0(raw C.float) {
	MapGen().InitPrefabAnchors((*mapgen.Theme)(u32Ptr(math.Float32bits(float32(raw)))))
}

//export nox_xxx_mapGenPrefabMkRoom_526100
func nox_xxx_mapGenPrefabMkRoom_526100(theme C.int, f *C.nox_mapgen_prefab_t) C.int {
	return C.int(MapGen().MakePrefabRoom((*mapgen.Theme)(intPtr(theme)), (*mapgen.Prefab)(unsafe.Pointer(f))))
}

//export sub_526260
func sub_526260(a1 *C.nox_mapgen_room_t, a2 *C.float) C.longlong {
	return C.longlong(MapGen().NextPrefabAnchor((*mapgen.Room)(unsafe.Pointer(a1)), (*types.Pointf)(unsafe.Pointer(a2))))
}

//export sub_5262F0
func sub_5262F0(theme C.int, f *C.nox_mapgen_prefab_t) C.int {
	return C.int(MapGen().InspectPrefab((*mapgen.Theme)(intPtr(theme)), (*mapgen.Prefab)(unsafe.Pointer(f))))
}

//export sub_526550
func sub_526550(f *C.nox_mapgen_prefab_t, side C.int) C.int {
	return C.int(uintptr(unsafe.Pointer(MapGen().FindPrefabConnectTargets((*mapgen.Prefab)(unsafe.Pointer(f)), int32(side)))))
}

//export nox_xxx_mapGen_InPrefab2_5266F0
func nox_xxx_mapGen_InPrefab2_5266F0(theme C.int) C.int {
	return C.int(MapGen().ConnectPrefabsPhase2((*mapgen.Theme)(intPtr(theme))))
}

//export nox_xxx_mapGenPlacePrefabs_526830
func nox_xxx_mapGenPlacePrefabs_526830(theme C.int) C.int {
	return C.int(MapGen().ApplyPrefabs((*mapgen.Theme)(intPtr(theme))))
}

//export sub_5268F0
func sub_5268F0(a1 *C.char) C.int { return C.int(MapGen().FindPrefabNameIndex(GoString(a1))) }

//export sub_526950
func sub_526950() *C.char { return (*C.char)(MapGen().BuildPrefabNames()) }

//export sub_526A90
func sub_526A90() { MapGen().FreePrefabNames() }

//export sub_526AA0
func sub_526AA0(a1 C.int) *C.nox_mapgen_prefabName_t {
	return (*C.nox_mapgen_prefabName_t)(unsafe.Pointer(MapGen().PrefabNameEntry(int32(a1))))
}

//export nox_xxx_mapGenSetRngSeed_526AB0
func nox_xxx_mapGenSetRngSeed_526AB0(a1 C.uint) { MapGen().SetRngSeed(uint32(a1)) }

//export nox_xxx_mapGenRandFunc_526AC0
func nox_xxx_mapGenRandFunc_526AC0(a1, a2 C.int) C.int {
	return C.int(MapGen().RandInt(int32(a1), int32(a2)))
}

//export nox_xxx_mapGenRandFunc2_526B00
func nox_xxx_mapGenRandFunc2_526B00(a1, a2 C.int) C.int {
	return C.int(MapGen().RandTriangular(int32(a1), int32(a2)))
}

//export sub_526BC0
func sub_526BC0(a1, a2 C.float) C.double {
	return C.double(MapGen().RandFloat(float32(a1), float32(a2)))
}

//export sub_526C40
func sub_526C40(a1 C.int) C.int { return C.int(MapGen().SetAutoRebuildWalls(int32(a1))) }

//export sub_526C80
func sub_526C80(a1 C.int) C.int { return C.int(MapGen().SetWallMergeMode(int32(a1))) }

//export sub_526D50
func sub_526D50(a1 C.int) C.int { return C.int(MapGen().SetWallDir(int32(a1))) }

//export sub_526DD0
func sub_526DD0(pos *C.float2, out *C.int) C.int {
	return C.int(MapGen().WallAtMapPos((*types.Pointf)(unsafe.Pointer(pos)), (*int32)(unsafe.Pointer(out))))
}

//export sub_526E60
func sub_526E60(pos *C.float) C.int {
	return C.int(MapGen().PlaceWallAtMapPos((*types.Pointf)(unsafe.Pointer(pos))))
}

//export sub_527030
func sub_527030(pos *C.float2) C.int {
	return C.int(MapGen().DeleteWallAtMapPos((*types.Pointf)(unsafe.Pointer(pos))))
}

//export sub_527380
func sub_527380(p *C.float) C.int {
	return C.int(MapGen().RebuildWallsAtMapPos((*types.Pointf)(unsafe.Pointer(p))))
}

//export sub_527450
func sub_527450(point *C.uint32_t) C.int {
	return C.int(MapGen().RebuildWallsAtGrid((*mapgen.Int2)(unsafe.Pointer(point))))
}

//export nox_xxx_mapGenGetObjID_527940
func nox_xxx_mapGenGetObjID_527940(a1 *C.char) C.int {
	if a1 == nil {
		return C.int(MapGen().SelectObjectTypeRaw("", false))
	}
	return C.int(MapGen().SelectObjectTypeRaw(GoString(a1), true))
}

//export nox_xxx_mapGenPlaceObj_5279B0
func nox_xxx_mapGenPlaceObj_5279B0(pos *C.float2) *C.float {
	return (*C.float)(unsafe.Pointer(MapGen().PlaceSelectedObject((*types.Pointf)(unsafe.Pointer(pos)))))
}

//export nox_xxx_mapGenMoveObject_527A10
func nox_xxx_mapGenMoveObject_527A10(raw *C.float, pos *C.float2) *C.float {
	return (*C.float)(unsafe.Pointer(MapGen().MoveObjectToMapPos((*server.Object)(unsafe.Pointer(raw)), (*types.Pointf)(unsafe.Pointer(pos)))))
}

//export nox_xxx_mapGenOrientObj_527C60
func nox_xxx_mapGenOrientObj_527C60(a1, a2 C.int) C.int {
	return C.int(MapGen().OrientObject((*server.Object)(intPtr(a1)), int32(a2)))
}

//export sub_527D50
func sub_527D50(a1 C.int, a2 *C.char) C.int {
	if a2 == nil {
		return C.int(MapGen().SetExitMapName((*server.Object)(intPtr(a1)), "", false))
	}
	return C.int(MapGen().SetExitMapName((*server.Object)(intPtr(a1)), GoString(a2), true))
}

//export nox_xxx_mapGenFinishSpellbook_527DB0
func nox_xxx_mapGenFinishSpellbook_527DB0(a1 C.int, a2 C.char) C.int {
	return C.int(MapGen().SetSpellbookSpell((*server.Object)(intPtr(a1)), byte(a2)))
}

//export sub_543110
func sub_543110(lpExistingFileName *C.char, a2 *C.int) C.int {
	args := unsafe.Slice((*int32)(unsafe.Pointer(a2)), 2)
	return C.int(MapGen().RewritePrefabScripts(GoString(lpExistingFileName), args[0], args[1]))
}

//export sub_543680
func sub_543680(a1 *C.float) C.int {
	return C.int(MapGen().PaintFloorEdgeAt((*types.Pointf)(unsafe.Pointer(a1))))
}

//export sub_5437E0
func sub_5437E0(a1 *C.int, a2, a3 C.int) C.int {
	return C.int(MapGen().FloodFillFloorEdge((*mapgen.Int2)(unsafe.Pointer(a1)), (*mapgen.TilePlacement)(intPtr(a2)), int32(a3)))
}

//export sub_54B2D0
func sub_54B2D0(a1 *C.int, a2 C.int, a3 *C.uint32_t) C.int {
	return C.int(MapGen().ConnectPrefabExit((*mapgen.Prefab)(unsafe.Pointer(a1)), int32(a2), (*mapgen.Room)(unsafe.Pointer(a3))))
}

//export sub_54B810
func sub_54B810(a1, a2 C.int, a3 *C.int, a4 *C.int2, a5 C.int) C.int {
	return C.int(MapGen().ConnectHallVertical((*mapgen.Room)(intPtr(a1)), (*mapgen.Room)(intPtr(a2)), (*mapgen.Int2)(unsafe.Pointer(a3)), (*mapgen.Int2)(unsafe.Pointer(a4)), int32(a5)))
}

//export sub_54BA60
func sub_54BA60(a1, a2, a3, a4 C.int) C.int {
	return C.int(MapGen().CommitHallChain((*mapgen.Room)(intPtr(a1)), (*mapgen.Room)(intPtr(a2)), int32(a3), int32(a4)))
}

//export sub_54BB20
func sub_54BB20(a1, a2 C.int, a3 *C.int, a4 *C.uint32_t, a5 C.int) C.int {
	return C.int(MapGen().ConnectHallHorizontal((*mapgen.Room)(intPtr(a1)), (*mapgen.Room)(intPtr(a2)), (*mapgen.Int2)(unsafe.Pointer(a3)), (*mapgen.Int2)(unsafe.Pointer(a4)), int32(a5)))
}

//export sub_54BD90
func sub_54BD90(a1, a2 C.int, a3, a4 *C.int, a5 C.int) C.int {
	return C.int(MapGen().ConnectHallCornerUp((*mapgen.Room)(intPtr(a1)), (*mapgen.Room)(intPtr(a2)), (*mapgen.Int2)(unsafe.Pointer(a3)), (*mapgen.Int2)(unsafe.Pointer(a4)), int32(a5)))
}

//export sub_54BF20
func sub_54BF20(a1, a2 C.int, a3, a4 *C.int, a5 C.int) C.int {
	return C.int(MapGen().ConnectHallCornerDown((*mapgen.Room)(intPtr(a1)), (*mapgen.Room)(intPtr(a2)), (*mapgen.Int2)(unsafe.Pointer(a3)), (*mapgen.Int2)(unsafe.Pointer(a4)), int32(a5)))
}
