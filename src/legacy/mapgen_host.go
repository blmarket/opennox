package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME2.h"
#include "GAME2_2.h"
#include "GAME3.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "GAME5_2.h"
#include "common__crypt.h"
#include "common__magic__speltree.h"
#include "server__script__file.h"
#include "common/fs/nox_fs.h"

extern uint32_t dword_5d4594_1550912;
extern uint32_t dword_5d4594_1550916;
extern uint32_t dword_5d4594_1599476;
extern uint32_t dword_5d4594_1599480;
extern void* dword_5d4594_1599540;
extern uint32_t dword_5d4594_1599576;
extern void* dword_5d4594_1599588;
extern void* dword_5d4594_1599592;
extern uint32_t dword_5d4594_1599596;
extern uint32_t dword_5d4594_1599644;
extern FILE* nox_file_8;
extern uint32_t dword_5d4594_2487244;
extern uint32_t dword_5d4594_2487248;
extern uint32_t dword_5d4594_2487524;
extern uint32_t dword_5d4594_2487532;
extern uint32_t dword_5d4594_2487536;
extern uint32_t dword_5d4594_2487540;
extern uint32_t dword_5d4594_2487556;
extern uint32_t dword_5d4594_2487560;
extern uint32_t dword_5d4594_2487564;
extern uint32_t dword_5d4594_2487568;
extern uint32_t dword_5d4594_2487576;
extern uint32_t dword_5d4594_2487580;
extern uint32_t dword_5d4594_2487584;
extern uint32_t dword_5d4594_2487620;
extern uint32_t dword_5d4594_2487624;
extern uint32_t dword_5d4594_2487628;
extern uint32_t dword_5d4594_2487632;
extern uint32_t dword_5d4594_2487652;
extern uint32_t dword_5d4594_2487656;
extern uint32_t dword_5d4594_2487672;
extern uint32_t dword_5d4594_2487676;
extern uint32_t dword_5d4594_2491616;
extern uint32_t dword_5d4594_3835312;
extern uint32_t dword_5d4594_3835348;
extern uint32_t dword_5d4594_3835352;
extern uint32_t dword_5d4594_3835356;
extern uint32_t dword_5d4594_3835360;
extern uint32_t dword_5d4594_3835364;
extern uint32_t dword_5d4594_3835368;
extern uint32_t dword_5d4594_3835372;
extern uint32_t dword_5d4594_3835388;
extern uint32_t dword_5d4594_3835392;
extern uint32_t dword_5d4594_3835396;
extern obj_5D4594_2650668_t** ptr_5D4594_2650668;
extern void* nox_objectTypeGetXfer(char* id);
extern void sub_57C490_2(char* a1);

static int mg_call_xfer(uint32_t* obj, int4* bounds) {
	int (*fn)(uint32_t*, int4*) = (int (*)(uint32_t*, int4*))(*(void**)((char*)obj + 688));
	return fn(obj, bounds);
}
static size_t mg_crypt_fread(unsigned char* p, size_t sz) {
	return nox_xxx_fileReadWrite_426AC0_file3_fread_impl(p, sz, "mapgen_host.go", 0);
}
static int mg_fseek_set(FILE* f, long off) { return nox_fs_fseek(f, off, SEEK_SET); }
static int mg_fseek_cur(FILE* f, long off) { return nox_fs_fseek(f, off, SEEK_CUR); }
*/
import "C"
import (
	"image"
	"sync"
	"unsafe"

	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapgen"
	"github.com/opennox/opennox/v1/server/mapio"
	"github.com/opennox/opennox/v1/server/xfer"
)

var (
	mapGenOnce sync.Once
	mapGenInst *mapgen.Generator
)

// MapGen returns the singleton Generator bound to legacy globals and memmap.
func MapGen() *mapgen.Generator {
	mapGenOnce.Do(func() {
		mapGenInst = mapgen.NewWithLegacyState(legacyMapGenHost{}, mapgen.LegacyState{
			Theme:            memmap.PtrT[mapgen.Theme](0x5D4594, 1549796),
			RandMapName:      memmap.PtrT[[256]byte](0x587000, 197860),
			SavedObjects:     memmap.PtrUint32(0x5D4594, 1550924),
			StartRoomList:    (*uint32)(unsafe.Pointer(&C.dword_5d4594_1550912)),
			RootRoom:         (*uint32)(unsafe.Pointer(&C.dword_5d4594_1550916)),
			TempItemTemplate: (*uint32)(unsafe.Pointer(&C.dword_5d4594_2487524)),
			GridRowsPtr:      (*uint32)(unsafe.Pointer(&C.dword_5d4594_2487532)),
			GridHalfSize:     (*uint32)(unsafe.Pointer(&C.dword_5d4594_2487536)),
			GridSize:         (*uint32)(unsafe.Pointer(&C.dword_5d4594_2487540)),
			ScratchBuffer:    (*uint32)(unsafe.Pointer(&C.dword_5d4594_2487556)),
			TopRoom:          (*uint32)(unsafe.Pointer(&C.dword_5d4594_2487560)),
			ProgressNow:      (*uint32)(unsafe.Pointer(&C.dword_5d4594_2487564)),
			ProgressLast:     (*uint32)(unsafe.Pointer(&C.dword_5d4594_2487568)),
			ProgressSeq:      memmap.PtrUint32(0x5D4594, 2487572),
			FarthestRoom:     (*uint32)(unsafe.Pointer(&C.dword_5d4594_2487576)),
			LongestDistBits:  (*uint32)(unsafe.Pointer(&C.dword_5d4594_2487580)),
			DistSortedHead:   (*uint32)(unsafe.Pointer(&C.dword_5d4594_2487584)),
			PrefabOrder:      memmap.PtrT[[5]uint32](0x5D4594, 2487588),
			PrefabCursor:     memmap.PtrUint32(0x5D4594, 2487608),
			PrefabPoints:     memmap.PtrT[[10]float32](0x5D4594, 2487612),
			PrefabPtSync: [4]*uint32{
				(*uint32)(unsafe.Pointer(&C.dword_5d4594_2487620)),
				(*uint32)(unsafe.Pointer(&C.dword_5d4594_2487624)),
				(*uint32)(unsafe.Pointer(&C.dword_5d4594_2487628)),
				(*uint32)(unsafe.Pointer(&C.dword_5d4594_2487632)),
			},
			PrefabSlotCount: (*uint32)(unsafe.Pointer(&C.dword_5d4594_2487652)),
			ExitMarkerIDs: [4]*uint32{
				(*uint32)(unsafe.Pointer(&C.dword_5d4594_2487656)),
				memmap.PtrUint32(0x5D4594, 2487660),
				memmap.PtrUint32(0x5D4594, 2487664),
				memmap.PtrUint32(0x5D4594, 2487668),
			},
			PrefabNamesPtr:     (*uint32)(unsafe.Pointer(&C.dword_5d4594_2487672)),
			PrefabNamesCount:   (*uint32)(unsafe.Pointer(&C.dword_5d4594_2487676)),
			LastWaypoint:       (*uint32)(unsafe.Pointer(&C.dword_5d4594_2487244)),
			WallFixCount:       (*uint32)(unsafe.Pointer(&C.dword_5d4594_2487248)),
			WallFixOverflow:    memmap.PtrUint32(0x973F18, 22200),
			WallFixStack:       memmap.PtrT[[500]mapgen.WallFixEntry](0x973F18, 16200),
			ThemeLineNum:       memmap.PtrUint32(0x5D4594, 2487520),
			ThemeWordBuf:       memmap.PtrT[[256]byte](0x5D4594, 2487264),
			PrefabTablePtr:     (*uint32)(unsafe.Pointer(&C.dword_5d4594_1599576)),
			PrefabTableCount:   (*uint32)(unsafe.Pointer(&C.dword_5d4594_1599596)),
			PrefabFileHandle:   (*mapgen.FileHandle)(unsafe.Pointer(&C.nox_file_8)),
			PrefabPathBuf:      (*unsafe.Pointer)(unsafe.Pointer(&C.dword_5d4594_1599588)),
			PrefabPathBuf2:     (*unsafe.Pointer)(unsafe.Pointer(&C.dword_5d4594_1599592)),
			PrefabLoadedID:     (*uint32)(unsafe.Pointer(&C.dword_5d4594_1599480)),
			PrefabApplied:      (*uint32)(unsafe.Pointer(&C.dword_5d4594_1599476)),
			PrefabObjList:      (*unsafe.Pointer)(unsafe.Pointer(&C.dword_5d4594_1599540)),
			PrefabHasScript:    (*uint32)(unsafe.Pointer(&C.dword_5d4594_1599644)),
			PrefabScriptIdx:    (*uint32)(unsafe.Pointer(&C.dword_5d4594_3835312)),
			PrefabCurrentID:    (*uint32)(unsafe.Pointer(&C.dword_5d4594_3835396)),
			PrefabCorners:      memmap.PtrT[mapgen.MapCorners](0x5D4594, 1599500),
			PrefabOriginX:      memmap.PtrInt32(0x5D4594, 1599508),
			PrefabOriginY:      memmap.PtrInt32(0x5D4594, 1599512),
			PrefabWallW:        memmap.PtrUint32(0x5D4594, 1599484),
			PrefabWallH:        memmap.PtrUint32(0x5D4594, 1599488),
			PrefabWallWf:       memmap.PtrFloat32(0x5D4594, 1599492),
			PrefabWallHf:       memmap.PtrFloat32(0x5D4594, 1599496),
			PrefabMergedFlag:   memmap.PtrUint32(0x5D4594, 1599580),
			PrefabField1599572: memmap.PtrInt32(0x5D4594, 1599572),
			ScriptMergeCount:   memmap.PtrUint32(0x973F18, 35880),
			ScriptSrcPath:      memmap.PtrT[[2048]byte](0x973F18, 30760),
			ScriptTmpPathA:     memmap.PtrT[[2048]byte](0x973F18, 36008),
			ScriptTmpPathB:     memmap.PtrT[[2048]byte](0x973F18, 38056),
			DataDirPath:        memmap.PtrT[[2048]byte](0x973F18, 42152),
			InitTicks:          memmap.PtrUint64(0x5D4594, 1549772),
			TileImage:          memmap.PtrUint32(0x973F18, 35912),
			TileSubImage:       memmap.PtrUint32(0x973F18, 35916),
			WallTile:           memmap.PtrUint32(0x973F18, 35948),
			WallDir:            memmap.PtrUint32(0x973F18, 35952),
			WallVariation:      memmap.PtrUint32(0x973F18, 35956),
			WaypointFlags:      memmap.PtrUint8(0x973F18, 35972),
			WaypointAutoLink:   memmap.PtrUint32(0x973F18, 35976),
			TileVariation:      (*uint32)(unsafe.Pointer(&C.dword_5d4594_3835348)),
			TileBlendMode:      (*uint32)(unsafe.Pointer(&C.dword_5d4594_3835352)),
			EdgeTile:           (*uint32)(unsafe.Pointer(&C.dword_5d4594_3835356)),
			EdgeVariation:      (*uint32)(unsafe.Pointer(&C.dword_5d4594_3835360)),
			AutoRebuildWalls:   (*uint32)(unsafe.Pointer(&C.dword_5d4594_3835364)),
			WallMergeMode:      (*uint32)(unsafe.Pointer(&C.dword_5d4594_3835368)),
			WallAutoVar:        (*uint32)(unsafe.Pointer(&C.dword_5d4594_3835372)),
			CurrentObjTypeID:   (*uint32)(unsafe.Pointer(&C.dword_5d4594_3835388)),
			NextObjectExtent:   (*uint32)(unsafe.Pointer(&C.dword_5d4594_3835392)),
			HallConnectCount:   memmap.PtrUint32(0x5D4594, 2491608),
			HallConnectRooms:   memmap.PtrT[[3]uint32](0x5D4594, 2491612),
			HallConnectRoom1:   (*uint32)(unsafe.Pointer(&C.dword_5d4594_2491616)),
			ProgressInterval:   memmap.PtrUint32(0x587000, 254948),
			FloatEpsilon:       memmap.PtrFloat64(0x581450, 10432),
			ModChances:         memmap.PtrT[[4]uint32](0x587000, 254688),
			OppDirTable:        memmap.PtrT[[4]uint32](0x587000, 254952),
			TurnLeftKinds:      memmap.PtrT[[6]uint32](0x587000, 197812),
			TurnRightKinds:     memmap.PtrT[[6]uint32](0x587000, 197836),
			SkeletonKinds:      memmap.PtrT[[4]int32](0x587000, 197924),
			WallVertexDirs:     memmap.PtrT[[16]uint32](0x587000, 255052),
			PrefabFlagLetters:  memmap.PtrT[[32]byte](0x587000, 255032),
		})
	})
	return mapGenInst
}

type legacyMapGenHost struct{}

func (legacyMapGenHost) Calloc(n, size uintptr) unsafe.Pointer {
	return C.calloc(C.size_t(n), C.size_t(size))
}

func (legacyMapGenHost) Free(p unsafe.Pointer) { C.free(p) }

func (legacyMapGenHost) Ticks() uint64     { return uint64(C.nox_platform_get_ticks()) }
func (legacyMapGenHost) Rand() int         { return int(nox_platform_rand()) }
func (legacyMapGenHost) Srand(seed uint32) { nox_platform_srand(C.uint(seed)) }
func (legacyMapGenHost) DataRoot() string  { return GoString(C.nox_fs_root()) }
func (legacyMapGenHost) SetGameFlag(f uint32) {
	noxflags.SetGame(noxflags.GameFlag(f))
}
func (legacyMapGenHost) UnsetGameFlag(f uint32) {
	noxflags.UnsetGame(noxflags.GameFlag(f))
}
func (legacyMapGenHost) HasGameFlag(f uint32) bool {
	return noxflags.HasGame(noxflags.GameFlag(f))
}

func (legacyMapGenHost) SwitchLevel(keepObjects bool) {
	C.nox_xxx_mapSwitchLevel_4D12E0(C.int(bool2int(keepObjects)))
}
func (legacyMapGenHost) ResetMap()    { C.nox_xxx_mapReset_5028E0() }
func (legacyMapGenHost) FreeMapTemp() { C.nox_xxx_free_503F40() }
func (legacyMapGenHost) SaveMap(path string, compress bool) bool {
	s, free := alloc.CString(path)
	defer free()
	return C.nox_xxx_mapSaveMap_51E010((*C.char)(unsafe.Pointer(s)), C.int(bool2int(compress))) != 0
}
func (legacyMapGenHost) LoadDebugTheme(key string) {
	s, free := alloc.CString(key)
	defer free()
	C.sub_57C490_2((*C.char)(unsafe.Pointer(s)))
}
func (legacyMapGenHost) MapInfo() *server.MapInfo {
	return memmap.PtrT[server.MapInfo](0x973F18, 2408)
}
func (legacyMapGenHost) MapInfoVersion() (uint16, uint32) {
	return memmap.Uint16(0x587000, 198380), memmap.Uint32(0x587000, 198384)
}
func (legacyMapGenHost) ApplyAmbientLight(rgb *[3]uint32) {
	sub_469B90((*C.int)(unsafe.Pointer(&rgb[0])))
}

func (legacyMapGenHost) BinfileOpen(path string, mode int) mapgen.FileHandle {
	s, free := alloc.CString(path)
	defer free()
	return unsafe.Pointer(nox_binfile_open_408CC0((*C.char)(unsafe.Pointer(s)), mode))
}
func (legacyMapGenHost) BinfileClose(f mapgen.FileHandle) int {
	return nox_binfile_close_408D90((*C.FILE)(f))
}
func (legacyMapGenHost) BinfileCryptSet(f mapgen.FileHandle, key int) int {
	return nox_binfile_cryptSet_408D40((*C.FILE)(f), key)
}
func (legacyMapGenHost) BinfileRead(buf unsafe.Pointer, size, count int, f mapgen.FileHandle) int {
	return nox_binfile_fread_408E40((*C.char)(buf), size, count, (*C.FILE)(f))
}
func (legacyMapGenHost) BinfileLastErr(f mapgen.FileHandle) int {
	return nox_binfile_lastErr_409370((*C.FILE)(f))
}
func (legacyMapGenHost) ReadWord(f mapgen.FileHandle, dst *byte, skipComment func(mapgen.FileHandle), countLines bool) int {
	return int(readWord((*C.FILE)(f), (*C.uint8_t)(unsafe.Pointer(dst)), func(cf *C.FILE) {
		skipComment(unsafe.Pointer(cf))
	}, countLines))
}

func (legacyMapGenHost) CryptOpen(path string, mode, key int) int {
	s, free := alloc.CString(path)
	defer free()
	return int(nox_xxx_cryptOpen_426910((*C.char)(unsafe.Pointer(s)), mode, key))
}
func (legacyMapGenHost) CryptClose()        { nox_xxx_cryptClose_4269F0() }
func (legacyMapGenHost) CryptSetType(v int) { C.nox_xxx_cryptSetTypeMB_426A50(C.int(v)) }
func (legacyMapGenHost) CryptRead(dst unsafe.Pointer, n int) {
	C.mg_crypt_fread((*C.uchar)(dst), C.size_t(n))
}
func (legacyMapGenHost) CryptFileHandle() mapgen.FileHandle {
	return unsafe.Pointer(nox_xxx_mapgenGetSomeFile_426A60())
}
func (legacyMapGenHost) FSOpen(path string) mapgen.FileHandle {
	s, free := alloc.CString(path)
	defer free()
	return unsafe.Pointer(C.nox_fs_open((*C.char)(unsafe.Pointer(s))))
}
func (legacyMapGenHost) FSOpenRW(path string) mapgen.FileHandle {
	s, free := alloc.CString(path)
	defer free()
	return unsafe.Pointer(C.nox_fs_open_rw((*C.char)(unsafe.Pointer(s))))
}
func (legacyMapGenHost) FSClose(f mapgen.FileHandle) { C.nox_fs_close((*C.FILE)(f)) }
func (legacyMapGenHost) FSRead(f mapgen.FileHandle, dst unsafe.Pointer, n int) int {
	return int(C.nox_fs_fread((*C.FILE)(f), dst, C.int(n)))
}
func (legacyMapGenHost) FSWrite(f mapgen.FileHandle, src unsafe.Pointer, n int) int {
	return int(C.nox_fs_fwrite((*C.FILE)(f), src, C.int(n)))
}
func (legacyMapGenHost) FSSeekSet(f mapgen.FileHandle, off int64) int {
	return int(C.mg_fseek_set((*C.FILE)(f), C.long(off)))
}
func (legacyMapGenHost) FSSeekCur(f mapgen.FileHandle, off int64) int {
	return int(C.mg_fseek_cur((*C.FILE)(f), C.long(off)))
}
func (legacyMapGenHost) FSTell(f mapgen.FileHandle) int64 {
	return int64(C.nox_fs_ftell((*C.FILE)(f)))
}
func (legacyMapGenHost) FSAccess(path string, mode int) int {
	s, free := alloc.CString(path)
	defer free()
	return int(C.nox_fs_access((*C.char)(unsafe.Pointer(s)), C.int(mode)))
}
func (legacyMapGenHost) FSRemove(path string) bool {
	s, free := alloc.CString(path)
	defer free()
	return bool(C.nox_fs_remove((*C.char)(unsafe.Pointer(s))))
}
func (legacyMapGenHost) FSMove(src, dst string) bool {
	s1, f1 := alloc.CString(src)
	defer f1()
	s2, f2 := alloc.CString(dst)
	defer f2()
	return bool(C.nox_fs_move((*C.char)(unsafe.Pointer(s1)), (*C.char)(unsafe.Pointer(s2))))
}
func (legacyMapGenHost) FSCopy(src, dst string) bool {
	s1, f1 := alloc.CString(src)
	defer f1()
	s2, f2 := alloc.CString(dst)
	defer f2()
	return bool(C.nox_fs_copy((*C.char)(unsafe.Pointer(s1)), (*C.char)(unsafe.Pointer(s2))))
}
func (legacyMapGenHost) FSMkdir(path string) bool {
	s, free := alloc.CString(path)
	defer free()
	return bool(C.nox_fs_mkdir((*C.char)(unsafe.Pointer(s))))
}
func (legacyMapGenHost) EnsureMapPathBuffers() { EnsureMapPathBuffers() }

func (legacyMapGenHost) SortMapCorners(corners *mapgen.MapCorners) {
	C.sub_4D3C80((*C.uint32_t)(unsafe.Pointer(corners)))
}
func (legacyMapGenHost) ComputeMapBounds(corners *mapgen.MapCorners, out *mapgen.Int4) {
	mapio.ComputeMapBounds((*mapio.MapCorners)(unsafe.Pointer(corners)), (*mapio.Int4)(unsafe.Pointer(out)))
}
func (legacyMapGenHost) MapSetWallSize(sz *mapgen.Int2) {
	C.nox_xxx_mapWall_426A80((*C.int)(unsafe.Pointer(sz)))
}
func (legacyMapGenHost) MapGetWallSize() *mapgen.Int2 {
	return (*mapgen.Int2)(unsafe.Pointer(C.nox_xxx_mapGetWallSize_426A70()))
}
func (legacyMapGenHost) MapReadSection(corners *mapgen.MapCorners, name string, errOut *uint32) int {
	s, free := alloc.CString(name)
	defer free()
	return int(C.nox_xxx_mapReadSection_426EA0(unsafe.Pointer(corners), (*C.char)(unsafe.Pointer(s)), (*C.uint32_t)(unsafe.Pointer(errOut))))
}
func (legacyMapGenHost) CallObjectXFer(obj *server.Object, bounds *mapgen.Int4) int {
	return int(C.mg_call_xfer((*C.uint32_t)(unsafe.Pointer(obj)), (*C.int4)(unsafe.Pointer(bounds))))
}
func (legacyMapGenHost) PlaceLoadedObject(obj *server.Object, flags int, bounds *mapgen.Int4) {
	legacyXFerCodec.PlaceLoadedObject(obj, AsObjectP(intPtr(C.int(flags))), (*xfer.Int2)(unsafe.Pointer(bounds)))
}
func (legacyMapGenHost) InterestingXFer(bounds *mapgen.Int4, nextExtent uint32) uint32 {
	return uint32(legacyXFerCodec.InterestingXFer((*xfer.Int2)(unsafe.Pointer(bounds)), int32(nextExtent)))
}
func (legacyMapGenHost) TileInitMerge(dx, dy int32) int {
	return legacyMapIO.MergePendingTiles(dx, dy)
}
func (legacyMapGenHost) WallInitMerge(dx, dy int32) int {
	return legacyMapIO.MergePendingWalls(dx, dy)
}
func (legacyMapGenHost) PolygonInitMerge(dx, dy int32) int {
	return legacyMapIO.MergePendingWaypoints(dx, dy)
}
func (legacyMapGenHost) WaypointInitMerge(dx, dy uint32) int {
	return int(C.sub_504720(C.uint(dx), C.uint(dy)))
}
func (legacyMapGenHost) ObjectInitMerge(dx, dy int32) int {
	return int(C.sub_504910(C.int(dx), C.int(dy)))
}
func (legacyMapGenHost) MergePrefabScript(instanceID uint32, dx, dy int32) {
	C.sub_542BF0(C.int(instanceID), C.int(dx), C.int(dy))
}
func (legacyMapGenHost) RewriteScriptName(name string, instanceID uint32, dx, dy int32) string {
	s, free := alloc.CString(name)
	defer free()
	C.sub_5435C0(C.int(uintptr(unsafe.Pointer(s))), C.int(instanceID), C.int(dx), C.int(dy))
	return GoString((*C.char)(memmap.PtrOff(0x5D4594, 2489164)))
}
func (legacyMapGenHost) ScriptReadWriteIii(src, dst mapgen.FileHandle) {
	C.nox_script_readWriteIii_541D80((*C.FILE)(src), (*C.FILE)(dst))
}
func (legacyMapGenHost) ScriptReadWriteYyy(src, dst mapgen.FileHandle, mode int) {
	nox_script_readWriteYyy_542380((*C.FILE)(src), (*C.FILE)(dst), C.int(mode))
}
func (legacyMapGenHost) ScriptMergeFiles(fileA, fileB, outFile string) {
	a, fa := alloc.CString(fileA)
	defer fa()
	b, fb := alloc.CString(fileB)
	defer fb()
	o, fo := alloc.CString(outFile)
	defer fo()
	nox_script_readWriteZzz_541670((*C.char)(unsafe.Pointer(a)), (*C.char)(unsafe.Pointer(b)), (*C.char)(unsafe.Pointer(o)))
}

func (legacyMapGenHost) SwapServerObjects(next *server.Object) *server.Object {
	if next == nil {
		return asObjectS(C.nox_get_and_zero_server_objects_4DA3C0())
	}
	C.nox_set_server_objects_4DA3E0((*C.nox_object_t)(unsafe.Pointer(next)))
	return nil
}
func (legacyMapGenHost) FirstObject() *server.Object {
	return asObjectS(C.nox_server_getFirstObject_4DA790())
}
func (legacyMapGenHost) NextObject(obj *server.Object) *server.Object {
	return asObjectS(C.nox_server_getNextObject_4DA7A0((*C.nox_object_t)(unsafe.Pointer(obj))))
}
func (legacyMapGenHost) FirstObjectUninited() *server.Object {
	return asObjectS(C.nox_server_getFirstObjectUninited_4DA870())
}
func (legacyMapGenHost) NextObjectUninited(obj *server.Object) *server.Object {
	return asObjectS(C.nox_server_getNextObjectUninited_4DA880((*C.nox_object_t)(unsafe.Pointer(obj))))
}
func (legacyMapGenHost) NewObjectByTypeID(name string) *server.Object {
	s, free := alloc.CString(name)
	defer free()
	return asObjectS(nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(s))))
}
func (legacyMapGenHost) NewObjectWithTypeInd(ind int) *server.Object {
	return asObjectS(nox_xxx_newObjectWithTypeInd_4E3450(ind))
}
func (legacyMapGenHost) CreateObjectAt(obj, parent *server.Object, x, y float32) {
	nox_xxx_createAt_4DAA50((*nox_object_t)(unsafe.Pointer(obj)), (*nox_object_t)(unsafe.Pointer(parent)), C.float(x), C.float(y))
}
func (legacyMapGenHost) FreeObject(obj *server.Object) {
	nox_xxx_objectFreeMem_4E38A0((*nox_object_t)(unsafe.Pointer(obj)))
}
func (legacyMapGenHost) ClearPendingObjects() {
	nox_xxx_unitClearPendingMB_4DB030()
}
func (legacyMapGenHost) ObjectTypeID(name string) int {
	s, free := alloc.CString(name)
	defer free()
	return int(nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(s))))
}
func (legacyMapGenHost) ObjectTypeName(obj *server.Object) string {
	return GoString(nox_xxx_getUnitName_4E39D0((*nox_object_t)(unsafe.Pointer(obj))))
}
func (legacyMapGenHost) IsDoorXFer(typeName string) bool {
	s, free := alloc.CString(typeName)
	defer free()
	return nox_objectTypeGetXfer((*C.char)(unsafe.Pointer(s))) == unsafe.Pointer(C.nox_xxx_XFerDoor_4F4CB0)
}
func (legacyMapGenHost) IsSpellRewardXFer(typeName string) bool {
	s, free := alloc.CString(typeName)
	defer free()
	return nox_objectTypeGetXfer((*C.char)(unsafe.Pointer(s))) == unsafe.Pointer(C.nox_xxx_XFerSpellReward_4F5F30)
}
func (legacyMapGenHost) IsExitXFer(typeName string) bool {
	s, free := alloc.CString(typeName)
	defer free()
	return nox_objectTypeGetXfer((*C.char)(unsafe.Pointer(s))) == unsafe.Pointer(C.nox_xxx_XFerExit_4F4B90)
}
func (legacyMapGenHost) SpellIDByName(name string) int {
	s, free := alloc.CString(name)
	defer free()
	return int(C.nox_xxx_spellNameToN_4243F0((*C.char)(unsafe.Pointer(s))))
}
func (legacyMapGenHost) ModifierIDByName(name string) int {
	s, free := alloc.CString(name)
	defer free()
	return int(nox_xxx_modifGetIdByName_413290((*C.char)(unsafe.Pointer(s))))
}
func (legacyMapGenHost) ModifierDescByID(id int) uintptr {
	return uintptr(nox_xxx_modifGetDescById_413330(int32(id)))
}
func (legacyMapGenHost) SetItemModifiers(obj *server.Object, attrs *[5]int32) {
	nox_xxx_modifSetItemAttrs_4E4990((*nox_object_t)(unsafe.Pointer(obj)), (*C.int)(unsafe.Pointer(&attrs[0])))
}
func (legacyMapGenHost) Direction4ToAngle(dir int32) int32 {
	return int32(nox_xxx_mathDirection4ToAngle_509E90(C.int(dir)))
}
func (legacyMapGenHost) MapGenDirToDir4(dir int32) int32 {
	return int32(sub_4D3FF0(C.int(dir)))
}
func (legacyMapGenHost) VecToDir(dir *types.Pointf) int32 {
	return int32(nox_xxx_math_509ED0((*C.float2)(unsafe.Pointer(dir))))
}
func (legacyMapGenHost) DirToMapGenDir(dir int32) int32 {
	return int32(nox_xxx_math_509EA0(C.int(dir)))
}
func (legacyMapGenHost) FixCoordsInverse(in, out *types.Pointf) {
	sub_4D3E30((*C.float2)(unsafe.Pointer(in)), (*C.float2)(unsafe.Pointer(out)))
}

func (legacyMapGenHost) GetWallAtGrid(pt image.Point) *server.Wall {
	return (*server.Wall)(nox_server_getWallAtGrid_410580(pt.X, pt.Y))
}
func (legacyMapGenHost) CreateWallAtGrid(pt image.Point) *server.Wall {
	return (*server.Wall)(nox_xxx_wallCreateAt_410250(pt.X, pt.Y))
}
func (legacyMapGenHost) DeleteWallAtGrid(pt image.Point) {
	nox_xxx_mapDelWallAtPt_410430(pt.X, pt.Y)
}
func (legacyMapGenHost) FreeWallData(data unsafe.Pointer) { sub_4107A0(data) }
func (legacyMapGenHost) WallCombineDir(dir, existing byte) byte {
	return byte(nox_xxx_wall_42A6C0(C.uchar(dir), C.uchar(existing)))
}
func (legacyMapGenHost) WallMaxVariation(tile, dir, kind int) byte {
	return nox_xxx_mapWallMaxVariation_410DD0(tile, dir, kind)
}
func (legacyMapGenHost) WallVariationsCount(tile int) byte {
	return nox_xxx_map_410E00(tile)
}
func (legacyMapGenHost) SetWallTypeByName(name string) int {
	return Sub_526CA0(name)
}
func (legacyMapGenHost) SetTileDefByName(name string) int {
	s, free := alloc.CString(name)
	defer free()
	return int(nox_xxx_tileGetDefByName_51D4D0((*C.char)(unsafe.Pointer(s))))
}
func (legacyMapGenHost) SetEdgeTypeByName(name string) int {
	s, free := alloc.CString(name)
	defer free()
	return int(sub_544020((*C.char)(unsafe.Pointer(s))))
}
func (legacyMapGenHost) TilePaintAt(pos *types.Pointf) int {
	return int(sub_51D8F0((*C.float2)(unsafe.Pointer(pos))))
}
func (legacyMapGenHost) TileBlendNeighbor(x, y, side, tileID int32, placement *mapgen.TilePlacement, dir int32) {
	sub_543BC0(C.int(x), C.int(y), C.int(side), C.int(tileID), C.int(uintptr(unsafe.Pointer(placement))), C.int(dir))
}
func (legacyMapGenHost) TileGridRows() **mapgen.TileCell {
	return (**mapgen.TileCell)(unsafe.Pointer(C.ptr_5D4594_2650668))
}

func (legacyMapGenHost) WaypointNew(x, y float32) *server.Waypoint {
	return (*server.Waypoint)(unsafe.Pointer(nox_xxx_waypointNew_5798F0(x, y)))
}
func (legacyMapGenHost) WaypointAt(x, y float32) *server.Waypoint {
	return (*server.Waypoint)(unsafe.Pointer(sub_579AD0(x, y)))
}
func (legacyMapGenHost) WaypointLink(a, b *server.Waypoint, flags byte) int {
	return int(C.sub_51D300(C.int(uintptr(unsafe.Pointer(a))), C.int(uintptr(unsafe.Pointer(b))), C.char(flags)))
}
func (legacyMapGenHost) WaypointFirst() *server.Waypoint {
	return (*server.Waypoint)(unsafe.Pointer(sub_579890()))
}
func (legacyMapGenHost) WaypointNext(wp *server.Waypoint) *server.Waypoint {
	return (*server.Waypoint)(intPtr(sub_5798A0(C.int(uintptr(unsafe.Pointer(wp))))))
}
func (legacyMapGenHost) WaypointClearFlags() { sub_579D20() }
func (legacyMapGenHost) WaypointRebuild()    { nox_xxx_waypoint_5799C0() }

func (legacyMapGenHost) PlayerCount() int {
	return int(nox_common_playerInfoCount_416F40())
}
func (legacyMapGenHost) PlayerClasses() []byte {
	var out []byte
	for p := nox_common_playerInfoGetFirst_416EA0(); p != nil; p = nox_common_playerInfoGetNext_416EE0(p) {
		out = append(out, byte(AsPlayerP(unsafe.Pointer(p)).PlayerClass()))
	}
	return out
}
func (legacyMapGenHost) PollInput() { nox_input_pollEvents_4453A0() }
func (legacyMapGenHost) ReportProgress(pkt [3]byte) {
	msg := [3]C.uchar{C.uchar(pkt[0]), C.uchar(pkt[1]), C.uchar(pkt[2])}
	nox_xxx_mapGenClientText_4A9D00(&msg[0])
}
func (legacyMapGenHost) BroadcastString(key string, lines []int) {
	k, free := alloc.CString(key)
	defer free()
	for _, ln := range lines {
		v := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, ln)
		nox_go_printToAll_279(0, v)
	}
}
