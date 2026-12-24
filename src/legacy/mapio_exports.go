package legacy

/*
#include <stdint.h>
#include "defs.h"
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/server/mapio"
)

//export sub_420C40
func sub_420C40(a1, a2 C.int) *C.nox_polygon_point_remap_t {
	return (*C.nox_polygon_point_remap_t)(unsafe.Pointer(legacyMapIO.AddPointRemap(uint32(a1), uint32(a2))))
}

//export sub_420C70
func sub_420C70() *C.nox_polygon_point_remap_t {
	return (*C.nox_polygon_point_remap_t)(unsafe.Pointer(legacyMapIO.FreePointRemaps()))
}

//export nox_xxx_polygon_420CA0
func nox_xxx_polygon_420CA0() *C.char {
	return (*C.char)(unsafe.Pointer(legacyMapIO.FirstVertex()))
}

//export nox_xxx_polygon_420CD0
func nox_xxx_polygon_420CD0(a1 *C.uint32_t) *C.char {
	return (*C.char)(unsafe.Pointer(legacyMapIO.NextVertex((*mapio.PolygonVertex)(unsafe.Pointer(a1)))))
}

//export sub_420D10
func sub_420D10() C.int {
	return C.int(legacyMapIO.AllocVertexIdx())
}

//export nox_xxx_polygonSetAngle_420D40
func nox_xxx_polygonSetAngle_420D40(a1, a2 C.int, a3 C.uint, a4 C.int) *C.uint {
	return (*C.uint)(unsafe.Pointer(legacyMapIO.SetVertex(uint32(a1), uint32(a2), uint32(a3), int32(a4))))
}

//export sub_420DA0
func sub_420DA0(a1 C.float, a2 C.float) *C.uint {
	return (*C.uint)(unsafe.Pointer(legacyMapIO.AddDraftPoint(float32(a1), float32(a2))))
}

//export sub_420E80
func sub_420E80(a1 C.float, a2 C.float, a3 C.float) C.int {
	return C.int(uintptr(unsafe.Pointer(legacyMapIO.FindNearestVertex(float32(a1), float32(a2), float32(a3)))))
}

//export sub_421010
func sub_421010() *C.char {
	return (*C.char)(legacyMapIO.FreeAllVertices())
}

//export nox_xxx_polygonGetAngle_421030
func nox_xxx_polygonGetAngle_421030(a1 C.int) *C.char {
	return (*C.char)(unsafe.Pointer(legacyMapIO.GetVertex(int(a1))))
}

//export sub_421040
func sub_421040(a1 C.int) {
	legacyMapIO.RemapPolygonIndices((*mapio.MapPolygon)(intPtr(a1)))
}

//export nox_xxx_polygonGetNext_4210A0
func nox_xxx_polygonGetNext_4210A0() *C.char {
	return (*C.char)(unsafe.Pointer(legacyMapIO.FirstPolygon()))
}

//export sub_4210E0
func sub_4210E0(a1 C.int) *C.char {
	return (*C.char)(unsafe.Pointer(legacyMapIO.NextPolygon((*mapio.MapPolygon)(intPtr(a1)))))
}

//export sub_421130
func sub_421130() C.int {
	return C.int(legacyMapIO.AllocPolygonIdx())
}

//export sub_421160
func sub_421160(a1 C.int) C.int {
	legacyMapIO.SaveDefaultsToPolygon((*mapio.MapPolygon)(intPtr(a1)))
	return 0
}

//export sub_4211D0
func sub_4211D0(a1 C.int) C.int {
	legacyMapIO.LoadDefaultsFromPolygon((*mapio.MapPolygon)(intPtr(a1)))
	return 0
}

//export sub_421230
func sub_421230() *C.uchar {
	return (*C.uchar)(unsafe.Pointer(legacyMapIO.NewPolygon()))
}

//export sub_421430
func sub_421430() unsafe.Pointer {
	return legacyMapIO.ResetPolygons()
}

//export nox_xxx_polygonGetByIdx_4214A0
func nox_xxx_polygonGetByIdx_4214A0(a1 C.int) *C.char {
	return (*C.char)(unsafe.Pointer(legacyMapIO.GetPolygonByIdx(int32(a1))))
}

//export sub_4214D0
func sub_4214D0() {
	legacyMapIO.CommitDraftPolygon()
}

//export nox_xxx_polygon_421660
func nox_xxx_polygon_421660(a1 *C.int, a2 C.int) C.int {
	return C.int(bool2int(legacyMapIO.PointInPolygon((*mapio.Int2)(unsafe.Pointer(a1)), (*mapio.MapPolygon)(intPtr(a2)))))
}

//export nox_xxx_polygonGetIdxA_421790
func nox_xxx_polygonGetIdxA_421790(a1 *C.int2, a2 C.int) C.int {
	return C.int(legacyMapIO.FindPolygonID((*mapio.Int2)(unsafe.Pointer(a1)), int32(a2)))
}

//export nox_xxx_polygonIsPlayerInPolygon_4217B0
func nox_xxx_polygonIsPlayerInPolygon_4217B0(a1 *C.int2, a2 C.int) *C.nox_player_polygon_check_data {
	return (*C.nox_player_polygon_check_data)(unsafe.Pointer(legacyMapIO.FindPolygonAt((*mapio.Int2)(unsafe.Pointer(a1)), int32(a2))))
}

//export sub_421880
func sub_421880(a1 C.int, a2 C.int, a3 C.float) C.int {
	return C.int(bool2int(legacyMapIO.PointNearPolygon((*mapio.Int2)(intPtr(a1)), (*mapio.MapPolygon)(intPtr(a2)), float32(a3))))
}

//export sub_421990
func sub_421990(a1 *C.int2, a2 C.float, a3 C.int) *C.int {
	return (*C.int)(unsafe.Pointer(legacyMapIO.FindPolygonNear((*mapio.Int2)(unsafe.Pointer(a1)), float32(a2), int32(a3))))
}

//export sub_421B10
func sub_421B10() *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(legacyMapIO.FreeAllPolygons()))
}

//export sub_421B40
func sub_421B40(a1 *C.uint32_t) C.int {
	return C.int(bool2int(legacyMapIO.DraftHasVertex(uint32(*a1))))
}

//export nox_xxx_polygonDrawColor_421B80
func nox_xxx_polygonDrawColor_421B80() {
	legacyMapIO.UpdatePolygonDrawColor()
}

//export nox_xxx_questCheckSecretArea_421C70
func nox_xxx_questCheckSecretArea_421C70(a1p *C.nox_object_t) {
	legacyMapIO.QuestCheckSecretArea(asObjectS(a1p))
}

//export sub_421F10
func sub_421F10(a1 *C.int, a2 C.int) *C.uchar {
	return (*C.uchar)(unsafe.Pointer(legacyMapIO.FindScriptedPolygonAt((*mapio.Int2)(unsafe.Pointer(a1)), int32(a2))))
}

//export nox_xxx_monsterPolygonEnter_421FF0
func nox_xxx_monsterPolygonEnter_421FF0(a1p *C.nox_object_t) {
	legacyMapIO.MonsterPolygonEnter(asObjectS(a1p))
}

//export sub_422140
func sub_422140(a1 C.int) C.int {
	if a1 != 0 {
		mapio.ResetPlayerPolygon(AsPlayerP(intPtr(a1)))
	}
	return a1
}

//export nox_xxx_tileListAddNewSubtile_422160
func nox_xxx_tileListAddNewSubtile_422160(a1, a2, a3, a4 C.int) *C.nox_tile_t {
	return (*C.nox_tile_t)(unsafe.Pointer(legacyMapIO.TileAddNewSubtile(uint32(a1), uint32(a2), uint32(a3), uint32(a4))))
}

//export nox_xxx_tileFreeTileOne_4221E0
func nox_xxx_tileFreeTileOne_4221E0(a1 unsafe.Pointer) C.int {
	return C.int(uintptr(unsafe.Pointer(legacyMapIO.TileFreeOne((*mapio.Tile)(a1)))))
}

//export nox_xxx_tileFreeTile_422200
func nox_xxx_tileFreeTile_422200(a1 C.int) C.int {
	return C.int(uintptr(unsafe.Pointer(legacyMapIO.TileFreeChain((*mapio.Tile)(intPtr(a1))))))
}

//export nox_server_mapRWFloorMap_422230
func nox_server_mapRWFloorMap_422230(a1 C.int) C.int {
	var c *mapio.MapCorners
	if a1 != 0 {
		c = (*mapio.MapCorners)(intPtr(a1))
	}
	return C.int(legacyMapIO.RWFloorMap(c))
}

//export nox_xxx_tileReadOne_422A40
func nox_xxx_tileReadOne_422A40(a1 C.int, a2 *C.uint8_t) C.uchar {
	return C.uchar(legacyMapIO.TileReadOne((*mapio.Tile)(unsafe.Pointer(a2))))
}

//export nox_xxx_tile_422C10
func nox_xxx_tile_422C10(a1 C.int, a2 C.int) C.int {
	var c *mapio.MapCorners
	if a2 != 0 {
		c = (*mapio.MapCorners)(intPtr(a2))
	}
	return C.int(legacyMapIO.RWFloorMapLegacy(int32(a1), c))
}

//export nox_xxx_wallMath_427F30
func nox_xxx_wallMath_427F30(a1 *C.int2, a2 *C.int) C.int {
	return C.int(bool2int(mapio.PointInDiamond((*mapio.Int2)(unsafe.Pointer(a1)), unsafe.Pointer(a2))))
}

//export sub_428170
func sub_428170(a1 unsafe.Pointer, a2 *C.int4) C.int {
	return C.int(mapio.ComputeMapBounds((*mapio.MapCorners)(a1), (*mapio.Int4)(unsafe.Pointer(a2))))
}

//export nox_xxx_pointInRect_4281F0
func nox_xxx_pointInRect_4281F0(a1 *C.int2, a2 *C.int4) C.int {
	return C.int(bool2int(mapio.PointInRect((*mapio.Int2)(unsafe.Pointer(a1)), (*mapio.Int4)(unsafe.Pointer(a2)))))
}

//export sub_428220
func sub_428220(a1 *C.float2, a2 *C.float4) C.int {
	return C.int(bool2int(mapio.PointInRectF((*mapio.Float2)(unsafe.Pointer(a1)), (*mapio.Float4)(unsafe.Pointer(a2)))))
}

//export nox_server_mapRWObjectTOC_428B30
func nox_server_mapRWObjectTOC_428B30() C.int {
	return C.int(legacyMapIO.RWObjectTOC())
}

//export nox_server_mapRWPolygons_428CD0
func nox_server_mapRWPolygons_428CD0(a1 C.int) C.int {
	var c *mapio.MapCorners
	if a1 != 0 {
		c = (*mapio.MapCorners)(intPtr(a1))
	}
	return C.int(legacyMapIO.RWPolygons(c))
}

//export nox_server_mapRWAmbientData_429200
func nox_server_mapRWAmbientData_429200() C.int {
	return C.int(legacyMapIO.RWAmbientData())
}

//export nox_server_mapRWWindowWalls_4292C0
func nox_server_mapRWWindowWalls_4292C0(a1 *C.uint32_t) C.int {
	return C.int(legacyMapIO.RWWindowWalls((*mapio.MapCorners)(unsafe.Pointer(a1))))
}

//export sub_429450
func sub_429450(a1 *C.uint8_t, a2 *C.uint32_t) {
	legacyMapIO.CountWindowWall(asWallP(unsafe.Pointer(a1)), (*mapio.MapCorners)(unsafe.Pointer(a2)))
}

//export sub_4294B0
func sub_4294B0(a1 *C.uint8_t, a2 *C.uint32_t) {
	legacyMapIO.WriteWindowWall(asWallP(unsafe.Pointer(a1)), (*mapio.MapCorners)(unsafe.Pointer(a2)))
}

//export nox_xxx_wallBreakableCounterClear_429520
func nox_xxx_wallBreakableCounterClear_429520() {
	legacyMapIO.ClearBreakableWallCounter()
}

//export nox_server_mapRWDestructableWalls_429530
func nox_server_mapRWDestructableWalls_429530(a1 *C.uint32_t) C.int {
	return C.int(legacyMapIO.RWDestructableWalls((*mapio.MapCorners)(unsafe.Pointer(a1))))
}

//export nox_xxx_wall_4296E0
func nox_xxx_wall_4296E0(a1 *C.uint8_t, a2 *C.uint32_t) {
	legacyMapIO.CountDestructableWall(asWallP(unsafe.Pointer(a1)), (*mapio.MapCorners)(unsafe.Pointer(a2)))
}

//export sub_429740
func sub_429740(a1 *C.uint8_t, a2 *C.uint32_t) {
	legacyMapIO.WriteDestructableWall(asWallP(unsafe.Pointer(a1)), (*mapio.MapCorners)(unsafe.Pointer(a2)))
}

//export nox_xxx_wallSecretCounterClear_4297B0
func nox_xxx_wallSecretCounterClear_4297B0() {
	legacyMapIO.ClearSecretWallCounter()
}

//export nox_server_mapRWSecretWalls_4297C0
func nox_server_mapRWSecretWalls_4297C0(a1 *C.uint32_t) C.int {
	return C.int(legacyMapIO.RWSecretWalls((*mapio.MapCorners)(unsafe.Pointer(a1))))
}

//export sub_429A00
func sub_429A00(a1 *C.uint8_t, a2 *C.uint32_t) {
	legacyMapIO.CountSecretWall(asWallP(unsafe.Pointer(a1)), (*mapio.MapCorners)(unsafe.Pointer(a2)))
}

//export sub_429A60
func sub_429A60(a1 C.int, a2 *C.uint32_t) {
	legacyMapIO.WriteSecretWall(asWallP(intPtr(a1)), (*mapio.MapCorners)(unsafe.Pointer(a2)))
}

//export nox_server_mapRWWallMap_429B20
func nox_server_mapRWWallMap_429B20(a1 *C.uint32_t) C.int {
	return C.int(legacyMapIO.RWWallMap((*mapio.MapCorners)(unsafe.Pointer(a1))))
}

//export sub_42A0F0
func sub_42A0F0(a1 C.int) C.int {
	return C.int(legacyMapIO.ExtendWallBounds(asWallP(intPtr(a1))))
}

//export sub_42A150
func sub_42A150(a1 C.short, a2 *C.uint32_t) C.int {
	return C.int(legacyMapIO.RWWallMapLegacy(int16(a1), (*mapio.MapCorners)(unsafe.Pointer(a2))))
}

//export sub_42A650
func sub_42A650(a1 *C.uchar) C.int {
	return C.int(legacyMapIO.AssignLegacyWallVariation(asWallP(unsafe.Pointer(a1))))
}

//export nox_server_mapRWMapInfo_42A6E0
func nox_server_mapRWMapInfo_42A6E0() C.int {
	return C.int(legacyMapIO.RWMapInfo())
}

//export nox_xxx_loadMapCycle_4D0A30
func nox_xxx_loadMapCycle_4D0A30() *C.FILE {
	legacyMapIO.LoadMapCycle()
	return nil
}

//export nox_xxx_getSomeMapName_4D0CF0
func nox_xxx_getSomeMapName_4D0CF0() *C.char {
	return (*C.char)(legacyMapIO.GetNextCycleMapName())
}

//export nox_xxx_mapSelectFirst_4D0E00
func nox_xxx_mapSelectFirst_4D0E00() C.int {
	return C.int(legacyMapIO.SelectFirstQuestMaps())
}

//export nox_xxx_getQuestMapFile_4D0F60
func nox_xxx_getQuestMapFile_4D0F60() *C.char {
	return (*C.char)(legacyMapIO.GetQuestMapFile())
}

//export nox_xxx_mapSwitchLevel_4D12E0_tileFree
func nox_xxx_mapSwitchLevel_4D12E0_tileFree() {
	legacyMapIO.SwitchLevelFreeTiles()
}

//export nox_xxx_tileAllocTileInCoordList_5040A0
func nox_xxx_tileAllocTileInCoordList_5040A0(a1 C.int, a2 C.int, a3 C.float) *C.uint32_t {
	slot := byte(math.Float32bits(float32(a3)))
	return (*C.uint32_t)(unsafe.Pointer(legacyMapIO.AllocPendingTile(int32(a1), int32(a2), slot)))
}

//export nox_xxx_tileInit_504150
func nox_xxx_tileInit_504150(a1 C.int, a2 C.int) C.int {
	return C.int(legacyMapIO.MergePendingTiles(int32(a1), int32(a2)))
}

//export sub_504290
func sub_504290(a1, a2 C.char) *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(legacyMapIO.AllocPendingWall(byte(a1), byte(a2))))
}

//export nox_xxx_cliWallGet_5042F0
func nox_xxx_cliWallGet_5042F0(a1, a2 C.int) *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(legacyMapIO.GetPendingWall(int32(a1), int32(a2))))
}

//export sub_504330
func sub_504330(a1 C.int, a2 C.int) C.int {
	return C.int(legacyMapIO.MergePendingWalls(int32(a1), int32(a2)))
}

//export sub_5044B0
func sub_5044B0(a1 C.int, a2 C.float, a3 C.float) *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(legacyMapIO.AllocPendingWaypoint(int32(a1), float32(a2), float32(a3))))
}

//export sub_504560
func sub_504560(a1 C.int, a2 C.int) C.int {
	return C.int(legacyMapIO.MergePendingWaypoints(int32(a1), int32(a2)))
}

//export nox_xxx_unitAddToList_5048A0
func nox_xxx_unitAddToList_5048A0(a1 C.int) *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(legacyMapIO.AddPendingObject(AsObjectP(intPtr(a1)))))
}

//export sub_505060
func sub_505060() unsafe.Pointer {
	return legacyMapIO.FreeMapIntro()
}

//export nox_server_mapRWMapIntro_505080
func nox_server_mapRWMapIntro_505080() C.int {
	return C.int(legacyMapIO.RWMapIntro())
}

//export nox_server_mapRWGroupData_505C30
func nox_server_mapRWGroupData_505C30() C.int {
	return C.int(legacyMapIO.RWGroupData())
}

//export nox_server_mapRWWaypoints_506260
func nox_server_mapRWWaypoints_506260(a1 *C.uint32_t) C.int {
	return C.int(legacyMapIO.RWWaypoints((*mapio.MapCorners)(unsafe.Pointer(a1))))
}

//export nox_xxx_mapCountWallsMB_51DEA0
func nox_xxx_mapCountWallsMB_51DEA0(a1 C.int) C.int {
	return C.int(legacyMapIO.CountWallsMinBounds(asWallP(intPtr(a1))))
}

//export sub_51DED0
func sub_51DED0() C.int {
	return C.int(legacyMapIO.SaveStaticDrawables())
}

//export nox_xxx_mapSaveMap_51E010
func nox_xxx_mapSaveMap_51E010(a1 *C.char, a2 C.int) C.int {
	return C.int(legacyMapIO.SaveMap(GoString(a1), a2 != 0))
}

//export nox_xxx_map_51E140
func nox_xxx_map_51E140() C.int {
	return C.int(legacyMapIO.SaveMapBody())
}
