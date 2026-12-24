package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME2.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5_2.h"
#include "common__crypt.h"
#include "common/fs/nox_fs.h"
#include "server__script__script.h"

extern uint32_t dword_5d4594_741356;
extern uint32_t dword_5d4594_741364;
extern uint32_t dword_5d4594_588068;
extern uint32_t dword_5d4594_588084;
extern uint32_t nox_xxx_polygonNextAngle_587000_60356;
extern uint32_t nox_xxx_polygonNextIdx_587000_60352;
extern obj_5D4594_2650668_t** ptr_5D4594_2650668;
extern int ptr_5D4594_2650668_cap;
extern uint32_t nox_tile_def_cnt;
extern nox_tileDef_t nox_tile_defs_arr[176];
extern void* dword_5d4594_1599532;
extern void* dword_5d4594_1599540;
extern void* dword_5d4594_1599548;
extern void* dword_5d4594_1599556;
extern uint32_t dword_5d4594_1599616;
extern uint32_t dword_5d4594_3835368;
extern uint32_t dword_5d4594_1548476;
extern uint32_t dword_5d4594_1548480;

extern int nox_server_mapLoadAddGroup_57C0C0(char* a1, unsigned int a2, unsigned char a3);
extern nox_waypoint_t* nox_xxx_waypointNewNotMap_579970(int a1, float a2, float a3);
extern void sub_579E90(nox_waypoint_t* a1);
extern int nox_common_randomInt_415FA0(int min, int max);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapio"
	"github.com/opennox/opennox/v1/server/xfer"
)

type legacyMapIOHost struct{}

var legacyMapIO = mapio.New(legacyMapIOHost{})

// MapIO returns the legacy-backed mapio instance.
func MapIO() *mapio.MapIO {
	return legacyMapIO
}

func (legacyMapIOHost) CryptFile() *cryptfile.CryptFile { return cryptfile.Global() }
func (legacyMapIOHost) XFer() *xfer.Codec               { return legacyXFerCodec }
func (legacyMapIOHost) Calloc(n, size uintptr) unsafe.Pointer {
	return C.calloc(C.size_t(n), C.size_t(size))
}
func (legacyMapIOHost) Free(p unsafe.Pointer) { C.free(p) }

func (legacyMapIOHost) CryptOpen(path string, mode, key int) int {
	cs, free := alloc.CString(path)
	defer free()
	return int(nox_xxx_cryptOpen_426910((*C.char)(unsafe.Pointer(cs)), mode, key))
}
func (legacyMapIOHost) CryptFlush() int              { return nox_xxx_cryptFlush_4268E0() }
func (legacyMapIOHost) CryptWriteChecksumAt(off int) { sub_4268F0(off) }
func (legacyMapIOHost) CryptClose()                  { nox_xxx_cryptClose_4269F0() }
func (legacyMapIOHost) CompressNXZ(src, dst string) bool {
	cs1, f1 := alloc.CString(src)
	defer f1()
	cs2, f2 := alloc.CString(dst)
	defer f2()
	return nox_xxx_nxzCompressFile_57BDD0((*C.char)(unsafe.Pointer(cs1)), (*C.char)(unsafe.Pointer(cs2))) != 0
}

func (legacyMapIOHost) FSRoot() string { return GoString(C.nox_fs_root()) }
func (legacyMapIOHost) FSOpen(path string) mapio.FileHandle {
	cs, free := alloc.CString(path)
	defer free()
	return unsafe.Pointer(C.nox_fs_open((*C.char)(unsafe.Pointer(cs))))
}
func (legacyMapIOHost) FSOpenText(path string) mapio.FileHandle {
	cs, free := alloc.CString(path)
	defer free()
	return unsafe.Pointer(C.nox_fs_open_text((*C.char)(unsafe.Pointer(cs))))
}
func (legacyMapIOHost) FSCreate(path string) mapio.FileHandle {
	cs, free := alloc.CString(path)
	defer free()
	return unsafe.Pointer(C.nox_fs_create((*C.char)(unsafe.Pointer(cs))))
}
func (legacyMapIOHost) FSClose(f mapio.FileHandle) { C.nox_fs_close((*C.FILE)(f)) }
func (legacyMapIOHost) FSRead(f mapio.FileHandle, dst unsafe.Pointer, n int) int {
	return int(C.nox_fs_fread((*C.FILE)(f), dst, C.int(n)))
}
func (legacyMapIOHost) FSWrite(f mapio.FileHandle, src unsafe.Pointer, n int) int {
	return int(C.nox_fs_fwrite((*C.FILE)(f), src, C.int(n)))
}
func (legacyMapIOHost) FSFileSize(f mapio.FileHandle) int {
	return int(C.nox_fs_fsize((*C.FILE)(f)))
}
func (legacyMapIOHost) FSGets(f mapio.FileHandle, dst []byte) bool {
	if len(dst) == 0 {
		return false
	}
	return bool(C.nox_fs_fgets((*C.FILE)(f), (*C.char)(unsafe.Pointer(&dst[0])), C.int(len(dst))))
}
func (legacyMapIOHost) FSEOF(f mapio.FileHandle) bool {
	return bool(C.nox_fs_feof((*C.FILE)(f)))
}

func (legacyMapIOHost) HasGameFlag(flag uint32) bool {
	return bool(C.nox_common_gameFlags_check_40A5C0(C.uint(flag)))
}
func (legacyMapIOHost) GameFlags() uint32   { return uint32(nox_common_gameFlags_getVal_40A5B0()) }
func (legacyMapIOHost) MapWallFlags() int32 { return int32(C.nox_xxx_wallGet_426A30()) }
func (legacyMapIOHost) MapWallSize() mapio.Int2 {
	p := (*C.int2)(unsafe.Pointer(C.nox_xxx_mapGetWallSize_426A70()))
	return mapio.Int2{X: int32(p.field_0), Y: int32(p.field_4)}
}
func (legacyMapIOHost) SetMapWallSize(sz mapio.Int2) {
	v := [2]C.int{C.int(sz.X), C.int(sz.Y)}
	C.nox_xxx_mapWall_426A80(&v[0])
}
func (legacyMapIOHost) MapName() string { return GoString(C.nox_xxx_mapGetMapName_409B40()) }
func (legacyMapIOHost) CurrentMapFilename() string {
	return GoString(C.nox_server_currentMapGetFilename_409B30())
}
func (legacyMapIOHost) MapInfoPtr(off uintptr) unsafe.Pointer {
	return memmap.PtrOff(0x973F18, off)
}
func (legacyMapIOHost) LegacyMapInfoDefaults() (byte, byte) {
	return memmap.Uint8(0x5D4594, 741376), memmap.Uint8(0x5D4594, 741380)
}
func (legacyMapIOHost) MapIntroBufPtr() *unsafe.Pointer {
	return (*unsafe.Pointer)(unsafe.Pointer(&C.dword_5d4594_1599616))
}
func (legacyMapIOHost) SaveMapSections() bool { return nox_xxx_mapWriteSectionsMB_426E20(nil) != 0 }
func (legacyMapIOHost) MapSaveSetupWalls()    { nox_xxx_mapSetWallInGlobalDir0pr1_5004D0() }
func (legacyMapIOHost) MapSaveFinishWalls()   { nox_xxx_map_5004F0() }
func (legacyMapIOHost) SaveStaticDrawablesLoop() int {
	v0 := sub_45A060()
	for v0 != nil {
		p := unsafe.Pointer(v0)
		thingType := int(AsDrawableP(p).TypeIDVal)
		if sub_4E3AD0(thingType) == 0 && sub_4E3B80(thingType) != 0 {
			dr := AsDrawableP(p)
			v1 := nox_get_thing_name(thingType)
			v3 := nox_xxx_newObjectByTypeID_4E3810(v1)
			obj := asObjectS(v3)
			v4 := obj.NetCode
			obj.PosVec.X = float32(float64(int32(uint32(dr.PosVec.X))) + 0.5)
			obj.PosVec.Y = float32(float64(int32(uint32(dr.PosVec.Y))) + 0.5)
			v5 := dr.NetCode32
			obj.Extent = v5
			obj.ScriptIDVal = int(int32(v5))
			obj.NetCode = v5
			obj.ObjFlags = dr.ObjFlags
			obj.Field5 = dr.Flags70Val
			nox_xxx_xfer_saveObj_51DF90(v3)
			obj.NetCode = v4
			nox_xxx_objectFreeMem_4E38A0(v3)
		}
		v0 = (*nox_drawable)(unsafe.Pointer(nox_drawable_next_45A070((*C.nox_drawable)(unsafe.Pointer(v0)))))
	}
	return 1
}
func (legacyMapIOHost) MapSaveExt() [5]byte {
	return *memmap.PtrT[[5]byte](0x587000, 253112)
}

func (legacyMapIOHost) GetWallAtGrid(x, y int32) *server.Wall {
	return asWallP(unsafe.Pointer(C.nox_server_getWallAtGrid_410580(C.int(x), C.int(y))))
}
func (legacyMapIOHost) CreateWallAtGrid(x, y int32) *server.Wall {
	return asWallP(unsafe.Pointer(C.nox_xxx_wallCreateAt_410250(C.int(x), C.int(y))))
}
func (legacyMapIOHost) WallCombineDir(existing, incoming byte) byte {
	return byte(C.nox_xxx_wall_42A6C0(C.uchar(existing), C.uchar(incoming)))
}
func (legacyMapIOHost) WallMaxVariation(tile, dir, kind int) byte {
	return byte(C.nox_xxx_mapWallMaxVariation_410DD0(C.int(tile), C.int(dir), C.int(kind)))
}
func (legacyMapIOHost) WallHPByTile(tile int) byte {
	return byte(C.nox_xxx_mapWallGetHpByTile_410E20(C.int(tile)))
}
func (legacyMapIOHost) WallTileByName(name string) byte {
	cs, free := alloc.CString(name)
	defer free()
	return byte(C.nox_xxx_wallTileByName_410D60((*C.char)(unsafe.Pointer(cs))))
}
func (legacyMapIOHost) WallSprite(tile, dir, vari, flags int) uintptr {
	return uintptr(nox_xxx_getWallSprite_46A3B0(tile, dir, vari, flags))
}
func (legacyMapIOHost) WallForeach(fn func(w *server.Wall)) {
	GetServer().S().Walls.EachWallXxx(func(it *server.Wall) bool {
		fn(it)
		return true
	})
}
func (legacyMapIOHost) WallSecretBlock(sec *server.SecretWallData) {
	C.nox_xxx_wallSecretBlock_410760((*C.nox_wall_secret_t)(unsafe.Pointer(sec)))
}
func (legacyMapIOHost) WallSecretFree(p unsafe.Pointer) { C.sub_4107A0(p) }
func (legacyMapIOHost) WallBreakableListAdd(p unsafe.Pointer) {
	C.nox_xxx_wallBreackableListAdd_410840(p)
}
func (legacyMapIOHost) WallWindowCountPtr() *uint16   { return memmap.PtrUint16(0x5D4594, 741336) }
func (legacyMapIOHost) WallDestructCountPtr() *uint16 { return memmap.PtrUint16(0x5D4594, 741340) }
func (legacyMapIOHost) WallDestructSeqPtr() *uint32   { return memmap.PtrUint32(0x5D4594, 741344) }
func (legacyMapIOHost) WallSecretCountPtr() *uint16   { return memmap.PtrUint16(0x5D4594, 741348) }
func (legacyMapIOHost) WallSecretSeqPtr() *uint32     { return memmap.PtrUint32(0x5D4594, 741352) }
func (legacyMapIOHost) WallBoundsMinMaxPtrs() (minX, minY, maxX, maxY *int32) {
	return memmap.PtrInt32(0x5D4594, 741360),
		memmap.PtrInt32(0x5D4594, 741368),
		(*int32)(unsafe.Pointer(&C.dword_5d4594_741356)),
		(*int32)(unsafe.Pointer(&C.dword_5d4594_741364))
}
func (legacyMapIOHost) WallMagicTilePtr() *byte { return memmap.PtrUint8(0x5D4594, 741372) }
func (legacyMapIOHost) WallSaveMinXYPtrs() (minX, minY *uint32) {
	return memmap.PtrUint32(0x5D4594, 2487252), memmap.PtrUint32(0x5D4594, 2487256)
}

func (legacyMapIOHost) FloorGridCap() int { return int(C.ptr_5D4594_2650668_cap) }
func (legacyMapIOHost) FloorCellAt(x, y int) *mapio.FloorCell {
	return (*mapio.FloorCell)(unsafe.Pointer(&floorColumn(int32(x))[y]))
}
func (legacyMapIOHost) TileFreeListPtr() *unsafe.Pointer {
	return (*unsafe.Pointer)(unsafe.Pointer(&C.dword_5d4594_588084))
}
func (legacyMapIOHost) TileDefCount() int { return int(C.nox_tile_def_cnt) }
func (legacyMapIOHost) TileDefName(idx int) string {
	return GoString(&C.nox_tile_defs_arr[idx].name[0])
}
func (legacyMapIOHost) TransparentFloorIdxPtr() *int32 {
	return memmap.PtrInt32(0x587000, 229704)
}
func (legacyMapIOHost) TileInitDataSnapshot() [72]byte {
	var out [72]byte
	copy(out[:], unsafe.Slice((*byte)(unsafe.Pointer(C.sub_4D3C70())), len(out)))
	return out
}
func (legacyMapIOHost) TileInitDataRestore(snap *[72]byte) {
	buf, free := alloc.New([72]byte{})
	defer free()
	*buf = *snap
	C.nox_xxx_tileInitdataClear_4D3C50(unsafe.Pointer(&buf[0]))
}
func (legacyMapIOHost) TileCheckImage(v int)     { C.nox_xxx_tileCheckImage_51D540(C.int(v)) }
func (legacyMapIOHost) TileCheckImageVari(v int) { C.nox_xxx_tileCheckImageVari_51D570(C.int(v)) }
func (legacyMapIOHost) TileSetMode(v int)        { C.nox_xxx_tile_51D5C0(C.int(v)) }
func (legacyMapIOHost) TilePaintAt(x, y float32) {
	pt := C.float2{field_0: C.float(x), field_4: C.float(y)}
	C.sub_51D8F0(&pt)
}
func (legacyMapIOHost) TileCheckByte3(v int) { C.nox_xxx_tileCheckByte3_544070(C.int(v)) }
func (legacyMapIOHost) TileCheckByte4(v int) { C.nox_xxx_tileCheckByte4_5440A0(C.int(v)) }
func (legacyMapIOHost) TilePaintSubtileAt(x, y float32) {
	pt := C.float2{field_0: C.float(x), field_4: C.float(y)}
	C.nox_xxx_tileSubtile_544310(&pt)
}

func (legacyMapIOHost) PendingTilesHeadPtr() **mapio.PendingTileItem {
	return (**mapio.PendingTileItem)(unsafe.Pointer(&C.dword_5d4594_1599556))
}
func (legacyMapIOHost) PendingTilesCountPtr() *uint32 { return memmap.PtrUint32(0x5D4594, 1599560) }
func (legacyMapIOHost) PendingWallsHeadPtr() **mapio.DblLinkedList {
	return (**mapio.DblLinkedList)(unsafe.Pointer(&C.dword_5d4594_1599532))
}
func (legacyMapIOHost) PendingWaypointsHeadPtr() **mapio.DblLinkedList {
	return (**mapio.DblLinkedList)(unsafe.Pointer(&C.dword_5d4594_1599548))
}
func (legacyMapIOHost) PendingObjectsHeadPtr() **mapio.DblLinkedList {
	return (**mapio.DblLinkedList)(unsafe.Pointer(&C.dword_5d4594_1599540))
}
func (legacyMapIOHost) WallMergeCombineEnabled() bool { return C.dword_5d4594_3835368 != 0 }
func (legacyMapIOHost) AllocPendingWaypointNode() *server.Waypoint {
	return asWaypoint(unsafe.Pointer(C.sub_579E70()))
}
func (legacyMapIOHost) RegisterMergedWaypoint(wp *server.Waypoint) {
	C.sub_579E90((*C.nox_waypoint_t)(unsafe.Pointer(wp)))
}

func (legacyMapIOHost) PolygonVertices() *[1024]mapio.PolygonVertex {
	return memmap.PtrT[[1024]mapio.PolygonVertex](0x5D4594, 535844)
}
func (legacyMapIOHost) MapPolygons() *[256]mapio.MapPolygon {
	return memmap.PtrT[[256]mapio.MapPolygon](0x5D4594, 552228)
}
func (legacyMapIOHost) PolygonNextAnglePtr() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.nox_xxx_polygonNextAngle_587000_60356))
}
func (legacyMapIOHost) PolygonNextIdxPtr() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.nox_xxx_polygonNextIdx_587000_60352))
}
func (legacyMapIOHost) PolygonRemapHeadPtr() **mapio.PolygonPointRemap {
	return (**mapio.PolygonPointRemap)(unsafe.Pointer(&C.dword_5d4594_588068))
}
func (legacyMapIOHost) PolygonDraftIndices() *[256]uint32 {
	return memmap.PtrT[[256]uint32](0x5D4594, 534820)
}
func (legacyMapIOHost) PolygonDraftCountPtr() *uint16 { return memmap.PtrUint16(0x5D4594, 588072) }
func (legacyMapIOHost) PolygonOwnedFlagPtr() *uint32  { return memmap.PtrUint32(0x5D4594, 588076) }
func (legacyMapIOHost) PolygonRayCounterPtr() *uint32 { return memmap.PtrUint32(0x5D4594, 588080) }
func (legacyMapIOHost) PolygonSavedDefaults() (unsafe.Pointer, *[3]byte, *byte) {
	return memmap.PtrOff(0x587000, 60364),
		memmap.PtrT[[3]byte](0x587000, 60464),
		memmap.PtrUint8(0x587000, 60490)
}
func (legacyMapIOHost) SegmentIntersects(a, b *mapio.Int4) bool {
	return C.sub_427C80((*C.int4)(unsafe.Pointer(a)), (*C.int4)(unsafe.Pointer(b))) != 0
}
func (legacyMapIOHost) PointNearSegment(pt *mapio.Int2, seg *mapio.Int4, dist float32) bool {
	return C.sub_427DF0(C.int(uintptr(unsafe.Pointer(pt))), (*C.int)(unsafe.Pointer(seg)), C.float(dist)) != 0
}
func (legacyMapIOHost) SetSecretCount(n int) { C.sub_4D72D0(C.int(n)) }
func (legacyMapIOHost) SetAmbientColor(rgb *[3]int32) {
	v := [3]C.int{C.int(rgb[0]), C.int(rgb[1]), C.int(rgb[2])}
	sub_469B90(&v[0])
}
func (legacyMapIOHost) GetAmbientColor() *[3]uint32 {
	return (*[3]uint32)(unsafe.Pointer(nox_xxx_getAmbientColor_469BB0()))
}
func (legacyMapIOHost) SetClientLightColor(rgb *[3]uint32) {
	v := [3]C.uint{C.uint(rgb[0]), C.uint(rgb[1]), C.uint(rgb[2])}
	sub_4349C0(&v[0])
}
func (legacyMapIOHost) SetClientLightRGB(r, g, b int) {
	C.sub_434990(C.int(r), C.int(g), C.int(b))
}
func (legacyMapIOHost) HostDrawableNetCode() (uint32, bool) {
	p := uintptr(*memmap.PtrUint32(0x852978, 8))
	if p == 0 {
		return 0, false
	}
	return AsDrawableP(unsafe.Pointer(p)).NetCode32, true
}
func (legacyMapIOHost) CameraCoords() (cur, prev mapio.Int2) {
	var c1, c2 C.int2
	C.nox_xxx_getSomeCoods_435670(&c1)
	C.sub_435690((*C.uint32_t)(unsafe.Pointer(&c2)))
	return mapio.Int2{X: int32(c1.field_0), Y: int32(c1.field_4)},
		mapio.Int2{X: int32(c2.field_0), Y: int32(c2.field_4)}
}
func (legacyMapIOHost) PlayerByID(id int) *server.Player {
	return asPlayerS(C.nox_common_playerInfoGetByID_417040(C.int(id)))
}
func (legacyMapIOHost) FirstPlayerUnit() *server.Object {
	return asObjectS(C.nox_xxx_getFirstPlayerUnit_4DA7C0())
}
func (legacyMapIOHost) NextPlayerUnit(u *server.Object) *server.Object {
	return asObjectS(C.nox_xxx_getNextPlayerUnit_4DA7F0(asObjectC(u)))
}
func (legacyMapIOHost) CallScriptEvent(cb *server.ScriptCallback, obj *server.Object, arg int) {
	C.nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(cb), unsafe.Pointer(obj), nil, C.int(arg))
}
func (legacyMapIOHost) QuestSecretFoundAward(obj *server.Object) {
	C.sub_4D61F0(C.int(uintptr(unsafe.Pointer(obj))))
}
func (legacyMapIOHost) NotifyPlayerMsg(obj *server.Object, msg string) {
	cs, free := alloc.CString(msg)
	defer free()
	C.nox_xxx_netPriMsgToPlayer_4DA2C0(asObjectC(obj), (*C.char)(unsafe.Pointer(cs)), 0)
}
func (legacyMapIOHost) PlayAudio(id int, obj *server.Object) {
	C.nox_xxx_aud_501960(C.int(id), asObjectC(obj), 0, 0)
}
func (legacyMapIOHost) InformTextMsg(playerInd int, code int, val uint32) {
	v := C.int(val)
	C.nox_xxx_netInformTextMsg_4DA0F0(C.int(playerInd), C.int(code), &v)
}

func (legacyMapIOHost) TOCClear()        { C.sub_42BFB0() }
func (legacyMapIOHost) TOCBuild()        { C.sub_42BFE0() }
func (legacyMapIOHost) TOCCount() uint16 { return uint16(C.sub_42C300()) }
func (legacyMapIOHost) TOCGetIDByType(typeInd int) uint16 {
	return uint16(C.sub_42C2E0(C.int(typeInd)))
}
func (legacyMapIOHost) TOCSetEntry(typeInd int, tocID uint16) {
	C.sub_42C310(C.int(typeInd), C.ushort(tocID))
}
func (legacyMapIOHost) UnitDefCount() int { return int(C.nox_xxx_unitDefGetCount_4E3AC0()) }
func (legacyMapIOHost) UnitNameByTypeInd(typeInd int) string {
	return GoString(C.nox_xxx_getUnitNameByThingType_4E3A80(C.int(typeInd)))
}
func (legacyMapIOHost) ObjectTypeIDByName(name string) int {
	cs, free := alloc.CString(name)
	defer free()
	return int(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs))))
}
func (legacyMapIOHost) SpriteTypeIDByName(name string) int {
	cs, free := alloc.CString(name)
	defer free()
	return int(C.nox_xxx_getTTByNameSpriteMB_44CFC0((*C.char)(unsafe.Pointer(cs))))
}
func (legacyMapIOHost) FirstMapGroup() *server.MapGroup {
	return (*server.MapGroup)(unsafe.Pointer(C.nox_server_getFirstMapGroup_57C080()))
}
func (legacyMapIOHost) NextMapGroup(g *server.MapGroup) *server.MapGroup {
	p := C.nox_server_getNextMapGroup_57C090(C.int(uintptr(unsafe.Pointer(g))))
	return (*server.MapGroup)(intPtr(p))
}
func (legacyMapIOHost) AddMapGroup(name string, id uint32, typ byte) {
	cs, free := alloc.CString(name)
	defer free()
	C.nox_server_mapLoadAddGroup_57C0C0((*C.char)(unsafe.Pointer(cs)), C.uint(id), C.uchar(typ))
}
func (legacyMapIOHost) AddMapGroupItem(vals *[2]uint32, id uint32) {
	sub_57C130(&vals[0], id)
}
func (legacyMapIOHost) AddPendingMapGroup(name string, id uint32, typ byte) {
	cs, free := alloc.CString(name)
	defer free()
	C.sub_504600((*C.char)(unsafe.Pointer(cs)), C.uint(id), C.uchar(typ))
}
func (legacyMapIOHost) AddPendingMapGroupItem(vals *[2]uint32, id uint32) {
	C.sub_5046A0((*C.uint32_t)(unsafe.Pointer(&vals[0])), C.uint(id))
}
func (legacyMapIOHost) FirstWaypoint() *server.Waypoint {
	return (*server.Waypoint)(unsafe.Pointer(C.nox_xxx_waypointGetList_579860()))
}
func (legacyMapIOHost) NextWaypoint(wp *server.Waypoint) *server.Waypoint {
	p := C.nox_xxx_waypointNext_579870(C.int(uintptr(unsafe.Pointer(wp))))
	return (*server.Waypoint)(intPtr(p))
}
func (legacyMapIOHost) NewWaypoint(ind int32, x, y float32) *server.Waypoint {
	return (*server.Waypoint)(unsafe.Pointer(C.nox_xxx_waypointNewNotMap_579970(C.int(ind), C.float(x), C.float(y))))
}
func (legacyMapIOHost) DefaultWaypointNameByte() byte {
	return memmap.Uint8(0x5D4594, 1599648)
}

func (legacyMapIOHost) MapCyclePathBuf() []byte {
	return unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 1524108)), 256)
}
func (legacyMapIOHost) MapCycleCounts() *[6]uint32 {
	return memmap.PtrT[[6]uint32](0x5D4594, 1548428)
}
func (legacyMapIOHost) MapCycleIndices() *[6]uint32 {
	return memmap.PtrT[[6]uint32](0x5D4594, 1548452)
}
func (legacyMapIOHost) MapCycleEntryBuf(kind, idx int) []byte {
	off := uintptr(1529228 + 128*(idx+25*kind))
	return unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, off)), 128)
}
func (legacyMapIOHost) MapCycleFallbackFlagPtr() *uint32 {
	return memmap.PtrUint32(0x5D4594, 1548484)
}
func (legacyMapIOHost) TrimMapCycleLine(buf []byte) {
	if len(buf) > 0 {
		C.sub_4D0CC0((*C.char)(unsafe.Pointer(&buf[0])))
	}
}
func (legacyMapIOHost) MapCycleKindFromHeader(line string) int {
	cs, free := alloc.CString(line)
	defer free()
	return int(C.sub_4D0C80((*C.char)(unsafe.Pointer(cs))))
}
func (legacyMapIOHost) MapCycleFlagForKind(kind int) uint32 {
	return uint32(C.sub_4D0C70(C.int(kind)))
}
func (legacyMapIOHost) MapCycleKindFromGameFlags(flags uint32) int {
	return int(sub_4D0D50(C.int(flags)))
}
func (legacyMapIOHost) CheckMapFile(name string) bool {
	if name == "" {
		return C.nox_common_checkMapFile_4CFE10(nil) != 0
	}
	cs, free := alloc.CString(name)
	defer free()
	return C.nox_common_checkMapFile_4CFE10((*C.char)(unsafe.Pointer(cs))) != 0
}
func (legacyMapIOHost) MapTypeFlagsFromInfo() uint32 {
	return uint32(C.nox_xxx_mapGetTypeMB_4CFFA0(memmap.PtrOff(0x973F18, 2408)))
}
func (legacyMapIOHost) MapListEntries() []mapio.MapListEntry {
	var out []mapio.MapListEntry
	for i := C.nox_common_maplist_first_4D09B0(); i != nil; i = C.nox_common_maplist_next_4D09C0(i) {
		out = append(out, mapio.MapListEntry{
			Ptr:    unsafe.Pointer(i),
			Field6: uint16(i.field_6),
			Name:   C.GoString(&i.name[0]),
		})
	}
	return out
}
func (legacyMapIOHost) MapListEntryFlags(ptr unsafe.Pointer) uint32 {
	return uint32(C.sub_4CFFC0(C.int(uintptr(ptr))))
}
func (legacyMapIOHost) QuestChoices() *[128]mapio.MapChoice {
	return memmap.PtrT[[128]mapio.MapChoice](0x5D4594, 1525132)
}
func (legacyMapIOHost) QuestChoicesCountPtr() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1548476))
}
func (legacyMapIOHost) QuestMapEntries() *[128]mapio.QuestMapEntry {
	return memmap.PtrT[[128]mapio.QuestMapEntry](0x5D4594, 1525132)
}
func (legacyMapIOHost) QuestLastMapIndex() uint32 {
	return memmap.Uint32(0x587000, 191880)
}
func (legacyMapIOHost) QuestMapCycleCounter() uint32 {
	return uint32(C.dword_5d4594_1548480)
}
func (legacyMapIOHost) QuestMapSuffix() [5]byte {
	return *memmap.PtrT[[5]byte](0x587000, 192000)
}
func (legacyMapIOHost) RandomInt(min, max int) int {
	return int(C.nox_common_randomInt_415FA0(C.int(min), C.int(max)))
}
