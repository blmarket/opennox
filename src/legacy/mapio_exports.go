package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server/mapio"
)

func sub_420C40(a1, a2 int32) *nox_polygon_point_remap_t {
	return (*nox_polygon_point_remap_t)(unsafe.Pointer(legacyMapIO.AddPointRemap(uint32(a1), uint32(a2))))
}

func sub_420C70() *nox_polygon_point_remap_t {
	return (*nox_polygon_point_remap_t)(unsafe.Pointer(legacyMapIO.FreePointRemaps()))
}

func nox_xxx_polygon_420CA0() *int8 {
	return (*int8)(unsafe.Pointer(legacyMapIO.FirstVertex()))
}

func nox_xxx_polygon_420CD0(a1 *uint32) *int8 {
	return (*int8)(unsafe.Pointer(legacyMapIO.NextVertex((*mapio.PolygonVertex)(unsafe.Pointer(a1)))))
}

func sub_420D10() int32 {
	return int32(legacyMapIO.AllocVertexIdx())
}

func nox_xxx_polygonSetAngle_420D40(a1, a2 int32, a3 uint32, a4 int32) *uint32 {
	return (*uint32)(unsafe.Pointer(legacyMapIO.SetVertex(uint32(a1), uint32(a2), uint32(a3), int32(a4))))
}

func sub_420DA0(a1 float32, a2 float32) *uint32 {
	return (*uint32)(unsafe.Pointer(legacyMapIO.AddDraftPoint(float32(a1), float32(a2))))
}

func sub_420E80(a1 float32, a2 float32, a3 float32) int32 {
	return int32(uintptr(unsafe.Pointer(legacyMapIO.FindNearestVertex(float32(a1), float32(a2), float32(a3)))))
}

func sub_421010() *int8 {
	legacyMapIO.FreeAllVertices()
	return (*int8)(memmap.PtrOff(0x5D4594, 552240))
}

func nox_xxx_polygonGetAngle_421030(a1 int32) *int8 {
	return (*int8)(unsafe.Pointer(legacyMapIO.GetVertex(int(a1))))
}

func sub_421040(a1 int32) {
	legacyMapIO.RemapPolygonIndices((*mapio.MapPolygon)(intPtr(a1)))
}

func nox_xxx_polygonGetNext_4210A0() *int8 {
	return (*int8)(unsafe.Pointer(legacyMapIO.FirstPolygon()))
}

func sub_4210E0(a1 int32) *int8 {
	return (*int8)(unsafe.Pointer(legacyMapIO.NextPolygon((*mapio.MapPolygon)(intPtr(a1)))))
}

func sub_421130() int32 {
	return int32(legacyMapIO.AllocPolygonIdx())
}

func sub_421160(a1 int32) int32 {
	legacyMapIO.SaveDefaultsToPolygon((*mapio.MapPolygon)(intPtr(a1)))
	return 0
}

func sub_4211D0(a1 int32) int32 {
	legacyMapIO.LoadDefaultsFromPolygon((*mapio.MapPolygon)(intPtr(a1)))
	return 0
}

func sub_421230() *uint8 {
	return (*uint8)(unsafe.Pointer(legacyMapIO.NewPolygon()))
}

func sub_421430() {
	legacyMapIO.ResetPolygons()
}

func nox_xxx_polygonGetByIdx_4214A0(a1 int32) *int8 {
	return (*int8)(unsafe.Pointer(legacyMapIO.GetPolygonByIdx(int32(a1))))
}

func sub_4214D0() {
	legacyMapIO.CommitDraftPolygon()
}

func nox_xxx_polygon_421660(a1 *int32, a2 int32) int32 {
	return bool2Cint(legacyMapIO.PointInPolygon((*mapio.Int2)(unsafe.Pointer(a1)), (*mapio.MapPolygon)(intPtr(a2))))
}

func nox_xxx_polygonGetIdxA_421790(a1 *int2, a2 int32) int32 {
	return int32(legacyMapIO.FindPolygonID((*mapio.Int2)(unsafe.Pointer(a1)), int32(a2)))
}

func nox_xxx_polygonIsPlayerInPolygon_4217B0(a1 *int2, a2 int32) *nox_player_polygon_check_data {
	return (*nox_player_polygon_check_data)(unsafe.Pointer(legacyMapIO.FindPolygonAt((*mapio.Int2)(unsafe.Pointer(a1)), int32(a2))))
}

func sub_421880(a1 int32, a2 int32, a3 float32) int32 {
	return bool2Cint(legacyMapIO.PointNearPolygon((*mapio.Int2)(intPtr(a1)), (*mapio.MapPolygon)(intPtr(a2)), float32(a3)))
}

func sub_421990(a1 *int2, a2 float32, a3 int32) *int32 {
	return (*int32)(unsafe.Pointer(legacyMapIO.FindPolygonNear((*mapio.Int2)(unsafe.Pointer(a1)), float32(a2), int32(a3))))
}

func sub_421B10() *uint32 {
	return (*uint32)(unsafe.Pointer(legacyMapIO.FreeAllPolygons()))
}

func sub_421B40(a1 *uint32) int32 {
	return bool2Cint(legacyMapIO.DraftHasVertex(uint32(*a1)))
}

func nox_xxx_polygonDrawColor_421B80() {
	legacyMapIO.UpdatePolygonDrawColor()
}

func nox_xxx_questCheckSecretArea_421C70(a1p *nox_object_t) {
	legacyMapIO.QuestCheckSecretArea(asObjectS(a1p))
}

func sub_421F10(a1 *int32, a2 int32) *uint8 {
	return (*uint8)(unsafe.Pointer(legacyMapIO.FindScriptedPolygonAt((*mapio.Int2)(unsafe.Pointer(a1)), int32(a2))))
}

func nox_xxx_monsterPolygonEnter_421FF0(a1p *nox_object_t) {
	legacyMapIO.MonsterPolygonEnter(asObjectS(a1p))
}

func sub_422140(a1 int32) int32 {
	if a1 != 0 {
		mapio.ResetPlayerPolygon(AsPlayerP(intPtr(a1)))
	}
	return a1
}

func nox_xxx_tileListAddNewSubtile_422160(a1, a2, a3, a4 int32) *nox_tile_t {
	return (*nox_tile_t)(unsafe.Pointer(legacyMapIO.TileAddNewSubtile(uint32(a1), uint32(a2), uint32(a3), uint32(a4))))
}

func nox_xxx_tileFreeTileOne_4221E0(a1 unsafe.Pointer) int32 {
	return int32(uintptr(unsafe.Pointer(legacyMapIO.TileFreeOne((*mapio.Tile)(a1)))))
}

func nox_xxx_tileFreeTile_422200(a1 int32) int32 {
	return int32(uintptr(unsafe.Pointer(legacyMapIO.TileFreeChain((*mapio.Tile)(intPtr(a1))))))
}

func nox_server_mapRWFloorMap_422230(a1 int32) int32 {
	var c *mapio.MapCorners
	if a1 != 0 {
		c = (*mapio.MapCorners)(intPtr(a1))
	}
	return int32(legacyMapIO.RWFloorMap(c))
}

func nox_xxx_tileReadOne_422A40(a1 int32, a2 *uint8) uint8 {
	return uint8(legacyMapIO.TileReadOne((*mapio.Tile)(unsafe.Pointer(a2))))
}

func nox_xxx_tile_422C10(a1 int32, a2 int32) int32 {
	var c *mapio.MapCorners
	if a2 != 0 {
		c = (*mapio.MapCorners)(intPtr(a2))
	}
	return int32(legacyMapIO.RWFloorMapLegacy(int32(a1), c))
}

func nox_xxx_wallMath_427F30(a1 *int2, a2 *int32) int32 {
	return bool2Cint(mapio.PointInDiamond((*mapio.Int2)(unsafe.Pointer(a1)), unsafe.Pointer(a2)))
}

func sub_428170(a1 unsafe.Pointer, a2 *int4) int32 {
	return int32(mapio.ComputeMapBounds((*mapio.MapCorners)(a1), (*mapio.Int4)(unsafe.Pointer(a2))))
}

func nox_xxx_pointInRect_4281F0(a1 *int2, a2 *int4) int32 {
	return bool2Cint(mapio.PointInRect((*mapio.Int2)(unsafe.Pointer(a1)), (*mapio.Int4)(unsafe.Pointer(a2))))
}

func sub_428220(a1 *float2, a2 *float4) int32 {
	return bool2Cint(mapio.PointInRectF((*mapio.Float2)(unsafe.Pointer(a1)), (*mapio.Float4)(unsafe.Pointer(a2))))
}

func nox_server_mapRWObjectTOC_428B30() int32 {
	return int32(legacyMapIO.RWObjectTOC())
}

func nox_server_mapRWPolygons_428CD0(a1 int32) int32 {
	var c *mapio.MapCorners
	if a1 != 0 {
		c = (*mapio.MapCorners)(intPtr(a1))
	}
	return int32(legacyMapIO.RWPolygons(c))
}

func nox_server_mapRWAmbientData_429200() int32 {
	return int32(legacyMapIO.RWAmbientData())
}

func nox_server_mapRWWindowWalls_4292C0(a1 *uint32) int32 {
	return int32(legacyMapIO.RWWindowWalls((*mapio.MapCorners)(unsafe.Pointer(a1))))
}

func sub_429450(a1 *uint8, a2 *uint32) {
	legacyMapIO.CountWindowWall(asWallP(unsafe.Pointer(a1)), (*mapio.MapCorners)(unsafe.Pointer(a2)))
}

func sub_4294B0(a1 *uint8, a2 *uint32) {
	legacyMapIO.WriteWindowWall(asWallP(unsafe.Pointer(a1)), (*mapio.MapCorners)(unsafe.Pointer(a2)))
}

func nox_xxx_wallBreakableCounterClear_429520() {
	legacyMapIO.ClearBreakableWallCounter()
}

func nox_server_mapRWDestructableWalls_429530(a1 *uint32) int32 {
	return int32(legacyMapIO.RWDestructableWalls((*mapio.MapCorners)(unsafe.Pointer(a1))))
}

func nox_xxx_wall_4296E0(a1 *uint8, a2 *uint32) {
	legacyMapIO.CountDestructableWall(asWallP(unsafe.Pointer(a1)), (*mapio.MapCorners)(unsafe.Pointer(a2)))
}

func sub_429740(a1 *uint8, a2 *uint32) {
	legacyMapIO.WriteDestructableWall(asWallP(unsafe.Pointer(a1)), (*mapio.MapCorners)(unsafe.Pointer(a2)))
}

func nox_xxx_wallSecretCounterClear_4297B0() {
	legacyMapIO.ClearSecretWallCounter()
}

func nox_server_mapRWSecretWalls_4297C0(a1 *uint32) int32 {
	return int32(legacyMapIO.RWSecretWalls((*mapio.MapCorners)(unsafe.Pointer(a1))))
}

func sub_429A00(a1 *uint8, a2 *uint32) {
	legacyMapIO.CountSecretWall(asWallP(unsafe.Pointer(a1)), (*mapio.MapCorners)(unsafe.Pointer(a2)))
}

func sub_429A60(a1 int32, a2 *uint32) {
	legacyMapIO.WriteSecretWall(asWallP(intPtr(a1)), (*mapio.MapCorners)(unsafe.Pointer(a2)))
}

func nox_server_mapRWWallMap_429B20(a1 *uint32) int32 {
	return int32(legacyMapIO.RWWallMap((*mapio.MapCorners)(unsafe.Pointer(a1))))
}

func sub_42A0F0(a1 int32) int32 {
	return int32(legacyMapIO.ExtendWallBounds(asWallP(intPtr(a1))))
}

func sub_42A150(a1 int16, a2 *uint32) int32 {
	return int32(legacyMapIO.RWWallMapLegacy(int16(a1), (*mapio.MapCorners)(unsafe.Pointer(a2))))
}

func sub_42A650(a1 *uint8) int32 {
	return int32(legacyMapIO.AssignLegacyWallVariation(asWallP(unsafe.Pointer(a1))))
}

func nox_server_mapRWMapInfo_42A6E0() int32 {
	return int32(legacyMapIO.RWMapInfo())
}

func nox_xxx_loadMapCycle_4D0A30() *FILE {
	legacyMapIO.LoadMapCycle()
	return nil
}

func nox_xxx_getSomeMapName_4D0CF0() *int8 {
	return (*int8)(legacyMapIO.GetNextCycleMapName())
}

func nox_xxx_mapSelectFirst_4D0E00() int32 {
	return int32(legacyMapIO.SelectFirstQuestMaps())
}

func nox_xxx_getQuestMapFile_4D0F60() *int8 {
	return (*int8)(legacyMapIO.GetQuestMapFile())
}

func nox_xxx_mapSwitchLevel_4D12E0_tileFree() {
	legacyMapIO.SwitchLevelFreeTiles()
}

func nox_xxx_tileAllocTileInCoordList_5040A0(a1 int32, a2 int32, slot byte) *uint32 {
	return (*uint32)(unsafe.Pointer(legacyMapIO.AllocPendingTile(int32(a1), int32(a2), slot)))
}

func nox_xxx_tileInit_504150(a1 int32, a2 int32) int32 {
	return int32(legacyMapIO.MergePendingTiles(int32(a1), int32(a2)))
}

func sub_504290(a1, a2 int8) *uint32 {
	return (*uint32)(unsafe.Pointer(legacyMapIO.AllocPendingWall(byte(a1), byte(a2))))
}

func nox_xxx_cliWallGet_5042F0(a1, a2 int32) *uint32 {
	return (*uint32)(unsafe.Pointer(legacyMapIO.GetPendingWall(int32(a1), int32(a2))))
}

func sub_504330(a1 int32, a2 int32) int32 {
	return int32(legacyMapIO.MergePendingWalls(int32(a1), int32(a2)))
}

func sub_5044B0(a1 int32, a2 float32, a3 float32) *uint32 {
	return (*uint32)(unsafe.Pointer(legacyMapIO.AllocPendingWaypoint(int32(a1), float32(a2), float32(a3))))
}

func sub_504560(a1 int32, a2 int32) int32 {
	return int32(legacyMapIO.MergePendingWaypoints(int32(a1), int32(a2)))
}

func nox_xxx_unitAddToList_5048A0(a1 int32) *uint32 {
	return (*uint32)(unsafe.Pointer(legacyMapIO.AddPendingObject(AsObjectP(intPtr(a1)))))
}

func sub_505060() {
	legacyMapIO.FreeMapIntro()
}

func nox_server_mapRWMapIntro_505080() int32 {
	return int32(legacyMapIO.RWMapIntro())
}

func nox_server_mapRWGroupData_505C30() int32 {
	return int32(legacyMapIO.RWGroupData())
}

func nox_server_mapRWWaypoints_506260(a1 *uint32) int32 {
	return int32(legacyMapIO.RWWaypoints((*mapio.MapCorners)(unsafe.Pointer(a1))))
}

func nox_xxx_mapCountWallsMB_51DEA0(a1 int32) int32 {
	return int32(legacyMapIO.CountWallsMinBounds(asWallP(intPtr(a1))))
}

func sub_51DED0() int32 {
	return int32(legacyMapIO.SaveStaticDrawables())
}

func nox_xxx_mapSaveMap_51E010(a1 *int8, a2 int32) int32 {
	return int32(legacyMapIO.SaveMap(GoString(a1), a2 != 0))
}

func nox_xxx_map_51E140() int32 {
	return int32(legacyMapIO.SaveMapBody())
}
