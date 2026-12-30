package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/cryptfile"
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
	return alloc.AllocPinned(n, size)
}
func (legacyMapIOHost) Free(p unsafe.Pointer) { alloc.FreePinned(p) }

func (legacyMapIOHost) CryptOpen(path string, mode, key int) int {
	cs, free := alloc.CString(path)
	defer free()
	return int(nox_xxx_cryptOpen_426910((*int8)(unsafe.Pointer(cs)), mode, key))
}
func (legacyMapIOHost) CryptFlush() int              { return nox_xxx_cryptFlush_4268E0() }
func (legacyMapIOHost) CryptWriteChecksumAt(off int) { sub_4268F0(off) }
func (legacyMapIOHost) CryptClose()                  { nox_xxx_cryptClose_4269F0() }
func (legacyMapIOHost) CompressNXZ(src, dst string) bool {
	cs1, f1 := alloc.CString(src)
	defer f1()
	cs2, f2 := alloc.CString(dst)
	defer f2()
	return nox_xxx_nxzCompressFile_57BDD0((*int8)(unsafe.Pointer(cs1)), (*int8)(unsafe.Pointer(cs2))) != 0
}

func (legacyMapIOHost) FSRoot() string { return GoString(nox_fs_root()) }
func (legacyMapIOHost) FSOpen(path string) mapio.FileHandle {
	cs, free := alloc.CString(path)
	defer free()
	return unsafe.Pointer(nox_fs_open((*int8)(unsafe.Pointer(cs))))
}
func (legacyMapIOHost) FSOpenText(path string) mapio.FileHandle {
	cs, free := alloc.CString(path)
	defer free()
	return unsafe.Pointer(nox_fs_open_text((*int8)(unsafe.Pointer(cs))))
}
func (legacyMapIOHost) FSCreate(path string) mapio.FileHandle {
	cs, free := alloc.CString(path)
	defer free()
	return unsafe.Pointer(nox_fs_create((*int8)(unsafe.Pointer(cs))))
}
func (legacyMapIOHost) FSClose(f mapio.FileHandle) { nox_fs_close((*FILE)(f)) }
func (legacyMapIOHost) FSRead(f mapio.FileHandle, dst unsafe.Pointer, n int) int {
	return int(nox_fs_fread((*FILE)(f), dst, int(n)))
}
func (legacyMapIOHost) FSWrite(f mapio.FileHandle, src unsafe.Pointer, n int) int {
	return int(nox_fs_fwrite((*FILE)(f), src, int(n)))
}
func (legacyMapIOHost) FSFileSize(f mapio.FileHandle) int {
	return int(nox_fs_fsize((*FILE)(f)))
}
func (legacyMapIOHost) FSGets(f mapio.FileHandle, dst []byte) bool {
	if len(dst) == 0 {
		return false
	}
	return bool(nox_fs_fgets((*FILE)(f), (*int8)(unsafe.Pointer(&dst[0])), int(len(dst))))
}
func (legacyMapIOHost) FSEOF(f mapio.FileHandle) bool {
	return bool(nox_fs_feof((*FILE)(f)))
}

func (legacyMapIOHost) HasGameFlag(flag uint32) bool {
	return nox_common_gameFlags_check_40A5C0(uint32(flag))
}
func (legacyMapIOHost) GameFlags() uint32   { return uint32(nox_common_gameFlags_getVal_40A5B0()) }
func (legacyMapIOHost) MapWallFlags() int32 { return int32(nox_xxx_wallGet_426A30()) }
func (legacyMapIOHost) MapWallSize() mapio.Int2 {
	p := (*int2)(unsafe.Pointer(nox_xxx_mapGetWallSize_426A70()))
	return mapio.Int2{X: int32(p.field_0), Y: int32(p.field_4)}
}
func (legacyMapIOHost) SetMapWallSize(sz mapio.Int2) {
	v := [2]int32{int32(sz.X), int32(sz.Y)}
	nox_xxx_mapWall_426A80((*mapPoint)(unsafe.Pointer(&v[0])))
}
func (legacyMapIOHost) MapName() string { return GoString(nox_xxx_mapGetMapName_409B40()) }
func (legacyMapIOHost) CurrentMapFilename() string {
	return GoString(nox_server_currentMapGetFilename_409B30())
}
func (legacyMapIOHost) MapInfoPtr(off uintptr) unsafe.Pointer {
	return memmap.PtrOff(0x973F18, off)
}
func (legacyMapIOHost) LegacyMapInfoDefaults() (byte, byte) {
	return memmap.Uint8(0x5D4594, 741376), memmap.Uint8(0x5D4594, 741380)
}
func (legacyMapIOHost) MapIntroBufPtr() *unsafe.Pointer {
	return (*unsafe.Pointer)(unsafe.Pointer(&dword_5d4594_1599616))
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
		v0 = (*nox_drawable)(unsafe.Pointer(nox_drawable_next_45A070((*nox_drawable)(unsafe.Pointer(v0)))))
	}
	return 1
}
func (legacyMapIOHost) MapSaveExt() [5]byte {
	return *memmap.PtrT[[5]byte](0x587000, 253112)
}

func (legacyMapIOHost) GetWallAtGrid(x, y int32) *server.Wall {
	return asWallP(unsafe.Pointer(nox_server_getWallAtGrid_410580(int(x), int(y))))
}
func (legacyMapIOHost) CreateWallAtGrid(x, y int32) *server.Wall {
	return asWallP(unsafe.Pointer(nox_xxx_wallCreateAt_410250(int(x), int(y))))
}
func (legacyMapIOHost) WallCombineDir(existing, incoming byte) byte {
	return byte(nox_xxx_wall_42A6C0(uint8(existing), uint8(incoming)))
}
func (legacyMapIOHost) WallMaxVariation(tile, dir, kind int) byte {
	return byte(nox_xxx_mapWallMaxVariation_410DD0(int(tile), int(dir), int(kind)))
}
func (legacyMapIOHost) WallHPByTile(tile int) byte {
	return byte(nox_xxx_mapWallGetHpByTile_410E20(int(tile)))
}
func (legacyMapIOHost) WallTileByName(name string) byte {
	cs, free := alloc.CString(name)
	defer free()
	return byte(nox_xxx_wallTileByName_410D60((*int8)(unsafe.Pointer(cs))))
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
	nox_xxx_wallSecretBlock_410760((*nox_wall_secret_t)(unsafe.Pointer(sec)))
}
func (legacyMapIOHost) WallSecretFree(p unsafe.Pointer) { sub_4107A0(p) }
func (legacyMapIOHost) WallBreakableListAdd(p unsafe.Pointer) {
	nox_xxx_wallBreackableListAdd_410840((*server.Wall)(p))
}
func (legacyMapIOHost) WallWindowCountPtr() *uint16   { return memmap.PtrUint16(0x5D4594, 741336) }
func (legacyMapIOHost) WallDestructCountPtr() *uint16 { return memmap.PtrUint16(0x5D4594, 741340) }
func (legacyMapIOHost) WallDestructSeqPtr() *uint32   { return memmap.PtrUint32(0x5D4594, 741344) }
func (legacyMapIOHost) WallSecretCountPtr() *uint16   { return memmap.PtrUint16(0x5D4594, 741348) }
func (legacyMapIOHost) WallSecretSeqPtr() *uint32     { return memmap.PtrUint32(0x5D4594, 741352) }
func (legacyMapIOHost) WallBoundsMinMaxPtrs() (minX, minY, maxX, maxY *int32) {
	return memmap.PtrInt32(0x5D4594, 741360),
		memmap.PtrInt32(0x5D4594, 741368),
		(*int32)(unsafe.Pointer(&dword_5d4594_741356)),
		(*int32)(unsafe.Pointer(&dword_5d4594_741364))
}
func (legacyMapIOHost) WallMagicTilePtr() *byte { return memmap.PtrUint8(0x5D4594, 741372) }
func (legacyMapIOHost) WallSaveMinXYPtrs() (minX, minY *uint32) {
	return memmap.PtrUint32(0x5D4594, 2487252), memmap.PtrUint32(0x5D4594, 2487256)
}

func (legacyMapIOHost) FloorGridCap() int { return int(ptr_5D4594_2650668_cap) }
func (legacyMapIOHost) FloorCellAt(x, y int) *mapio.FloorCell {
	return (*mapio.FloorCell)(unsafe.Pointer(&floorColumn(int32(x))[y]))
}
func (legacyMapIOHost) TileFreeListPtr() *unsafe.Pointer {
	return (*unsafe.Pointer)(unsafe.Pointer(&dword_5d4594_588084))
}
func (legacyMapIOHost) TileDefCount() int { return int(nox_tile_def_cnt) }
func (legacyMapIOHost) TileDefName(idx int) string {
	return GoString(&nox_tile_defs_arr[idx].name[0])
}
func (legacyMapIOHost) TransparentFloorIdxPtr() *int32 {
	return memmap.PtrInt32(0x587000, 229704)
}
func (legacyMapIOHost) TileInitDataSnapshot() [72]byte {
	var out [72]byte
	copy(out[:], unsafe.Slice((*byte)(unsafe.Pointer(sub_4D3C70())), len(out)))
	return out
}
func (legacyMapIOHost) TileInitDataRestore(snap *[72]byte) {
	buf, free := alloc.New([72]byte{})
	defer free()
	*buf = *snap
	nox_xxx_tileInitdataClear_4D3C50(unsafe.Pointer(&buf[0]))
}
func (legacyMapIOHost) TileCheckImage(v int)     { nox_xxx_tileCheckImage_51D540(int32(v)) }
func (legacyMapIOHost) TileCheckImageVari(v int) { nox_xxx_tileCheckImageVari_51D570(int32(v)) }
func (legacyMapIOHost) TileSetMode(v int)        { nox_xxx_tile_51D5C0(int32(v)) }
func (legacyMapIOHost) TilePaintAt(x, y float32) {
	pt := float2{field_0: float32(x), field_4: float32(y)}
	sub_51D8F0(&pt)
}
func (legacyMapIOHost) TileCheckByte3(v int) { nox_xxx_tileCheckByte3_544070(int32(v)) }
func (legacyMapIOHost) TileCheckByte4(v int) { nox_xxx_tileCheckByte4_5440A0(int32(v)) }
func (legacyMapIOHost) TilePaintSubtileAt(x, y float32) {
	pt := float2{field_0: float32(x), field_4: float32(y)}
	nox_xxx_tileSubtile_544310(&pt)
}

func (legacyMapIOHost) PendingTilesHeadPtr() **mapio.PendingTileItem {
	return (**mapio.PendingTileItem)(unsafe.Pointer(&dword_5d4594_1599556))
}
func (legacyMapIOHost) PendingTilesCountPtr() *uint32 { return memmap.PtrUint32(0x5D4594, 1599560) }
func (legacyMapIOHost) PendingWallsHeadPtr() **mapio.DblLinkedList {
	return (**mapio.DblLinkedList)(unsafe.Pointer(&dword_5d4594_1599532))
}
func (legacyMapIOHost) PendingWaypointsHeadPtr() **mapio.DblLinkedList {
	return (**mapio.DblLinkedList)(unsafe.Pointer(&dword_5d4594_1599548))
}
func (legacyMapIOHost) PendingObjectsHeadPtr() **mapio.DblLinkedList {
	return (**mapio.DblLinkedList)(unsafe.Pointer(&dword_5d4594_1599540))
}
func (legacyMapIOHost) WallMergeCombineEnabled() bool { return dword_5d4594_3835368 != 0 }
func (legacyMapIOHost) AllocPendingWaypointNode() *server.Waypoint {
	return asWaypoint(unsafe.Pointer(sub_579E70()))
}
func (legacyMapIOHost) RegisterMergedWaypoint(wp *server.Waypoint) {
	sub_579E90((*nox_waypoint_t)(unsafe.Pointer(wp)))
}

func (legacyMapIOHost) PolygonVertices() *[1024]mapio.PolygonVertex {
	return memmap.PtrT[[1024]mapio.PolygonVertex](0x5D4594, 535844)
}
func (legacyMapIOHost) MapPolygons() *[256]mapio.MapPolygon {
	return memmap.PtrT[[256]mapio.MapPolygon](0x5D4594, 552228)
}
func (legacyMapIOHost) PolygonNextAnglePtr() *uint32 {
	return (*uint32)(unsafe.Pointer(&nox_xxx_polygonNextAngle_587000_60356))
}
func (legacyMapIOHost) PolygonNextIdxPtr() *uint32 {
	return (*uint32)(unsafe.Pointer(&nox_xxx_polygonNextIdx_587000_60352))
}
func (legacyMapIOHost) PolygonRemapHeadPtr() **mapio.PolygonPointRemap {
	return (**mapio.PolygonPointRemap)(unsafe.Pointer(&dword_5d4594_588068))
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
	return sub_427C80((*int4)(unsafe.Pointer(a)), (*int4)(unsafe.Pointer(b))) != 0
}
func (legacyMapIOHost) PointNearSegment(pt *mapio.Int2, seg *mapio.Int4, dist float32) bool {
	return sub_427DF0((*int2)(unsafe.Pointer(pt)), (*int4)(unsafe.Pointer(seg)), float32(dist)) != 0
}
func (legacyMapIOHost) SetSecretCount(n int) { sub_4D72D0(int32(n)) }
func (legacyMapIOHost) SetAmbientColor(rgb *[3]int32) {
	v := [3]int32{int32(rgb[0]), int32(rgb[1]), int32(rgb[2])}
	sub_469B90((*rgb56)(unsafe.Pointer(&v[0])))
}
func (legacyMapIOHost) GetAmbientColor() *[3]uint32 {
	return ambientColorPtr()
}
func (legacyMapIOHost) SetClientLightColor(rgb *[3]uint32) {
	v := [3]uint32{uint32(rgb[0]), uint32(rgb[1]), uint32(rgb[2])}
	sub_4349C0(&v[0])
}
func (legacyMapIOHost) SetClientLightRGB(r, g, b int) {
	sub_434990(int(r), int(g), int(b))
}
func (legacyMapIOHost) HostDrawableNetCode() (uint32, bool) {
	p := uintptr(*memmap.PtrUint32(0x852978, 8))
	if p == 0 {
		return 0, false
	}
	return AsDrawableP(unsafe.Pointer(p)).NetCode32, true
}
func (legacyMapIOHost) CameraCoords() (cur, prev mapio.Int2) {
	var c1, c2 int2
	nox_xxx_getSomeCoods_435670(&c1)
	sub_435690((*uint32)(unsafe.Pointer(&c2)))
	return mapio.Int2{X: int32(c1.field_0), Y: int32(c1.field_4)},
		mapio.Int2{X: int32(c2.field_0), Y: int32(c2.field_4)}
}
func (legacyMapIOHost) PlayerByID(id int) *server.Player {
	return asPlayerS(nox_common_playerInfoGetByID_417040(int(id)))
}
func (legacyMapIOHost) FirstPlayerUnit() *server.Object {
	return asObjectS(nox_xxx_getFirstPlayerUnit_4DA7C0())
}
func (legacyMapIOHost) NextPlayerUnit(u *server.Object) *server.Object {
	return asObjectS(nox_xxx_getNextPlayerUnit_4DA7F0(asObjectC(u)))
}
func (legacyMapIOHost) CallScriptEvent(cb *server.ScriptCallback, obj *server.Object, arg int) {
	nox_xxx_scriptCallByEventBlock_502490(cb, (*server.Object)(unsafe.Pointer(obj)), nil, int32(arg))
}
func (legacyMapIOHost) QuestSecretFoundAward(obj *server.Object) {
	sub_4D61F0(int32(uintptr(unsafe.Pointer(obj))))
}
func (legacyMapIOHost) NotifyPlayerMsg(obj *server.Object, msg string) {
	cs, free := alloc.CString(msg)
	defer free()
	nox_xxx_netPriMsgToPlayer_4DA2C0(asObjectC(obj), (*int8)(unsafe.Pointer(cs)), 0)
}
func (legacyMapIOHost) PlayAudio(id int, obj *server.Object) {
	nox_xxx_aud_501960(int32(id), asObjectC(obj), 0, 0)
}
func (legacyMapIOHost) InformTextMsg(playerInd int, code int, val uint32) {
	v := int32(val)
	nox_xxx_netInformTextMsg_4DA0F0(int32(playerInd), int32(code), &v)
}

func (legacyMapIOHost) TOCClear()        { sub_42BFB0() }
func (legacyMapIOHost) TOCBuild()        { sub_42BFE0() }
func (legacyMapIOHost) TOCCount() uint16 { return uint16(sub_42C300()) }
func (legacyMapIOHost) TOCGetIDByType(typeInd int) uint16 {
	return uint16(sub_42C2E0(int(typeInd)))
}
func (legacyMapIOHost) TOCSetEntry(typeInd int, tocID uint16) {
	sub_42C310(int32(typeInd), uint16(tocID))
}
func (legacyMapIOHost) UnitDefCount() int { return int(nox_xxx_unitDefGetCount_4E3AC0()) }
func (legacyMapIOHost) UnitNameByTypeInd(typeInd int) string {
	return GoString(nox_xxx_getUnitNameByThingType_4E3A80(int(typeInd)))
}
func (legacyMapIOHost) ObjectTypeIDByName(name string) int {
	cs, free := alloc.CString(name)
	defer free()
	return int(nox_xxx_getNameId_4E3AA0((*int8)(unsafe.Pointer(cs))))
}
func (legacyMapIOHost) SpriteTypeIDByName(name string) int {
	cs, free := alloc.CString(name)
	defer free()
	return int(nox_xxx_getTTByNameSpriteMB_44CFC0((*int8)(unsafe.Pointer(cs))))
}
func (legacyMapIOHost) FirstMapGroup() *server.MapGroup {
	return (*server.MapGroup)(unsafe.Pointer(nox_server_getFirstMapGroup_57C080()))
}
func (legacyMapIOHost) NextMapGroup(g *server.MapGroup) *server.MapGroup {
	p := nox_server_getNextMapGroup_57C090(int32(uintptr(unsafe.Pointer(g))))
	return (*server.MapGroup)(intPtr(p))
}
func (legacyMapIOHost) AddMapGroup(name string, id uint32, typ byte) {
	cs, free := alloc.CString(name)
	defer free()
	nox_server_mapLoadAddGroup_57C0C0((*int8)(unsafe.Pointer(cs)), uint32(id), byte(typ))
}
func (legacyMapIOHost) AddMapGroupItem(vals *[2]uint32, id uint32) {
	sub_57C130(&vals[0], id)
}
func (legacyMapIOHost) AddPendingMapGroup(name string, id uint32, typ byte) {
	cs, free := alloc.CString(name)
	defer free()
	sub_504600((*int8)(unsafe.Pointer(cs)), uint32(id), uint8(typ))
}
func (legacyMapIOHost) AddPendingMapGroupItem(vals *[2]uint32, id uint32) {
	sub_5046A0((*uint32)(unsafe.Pointer((*uint32)(unsafe.Pointer(&vals[0])))), uint32(id))
}
func (legacyMapIOHost) FirstWaypoint() *server.Waypoint {
	return (*server.Waypoint)(unsafe.Pointer(nox_xxx_waypointGetList_579860()))
}
func (legacyMapIOHost) NextWaypoint(wp *server.Waypoint) *server.Waypoint {
	p := nox_xxx_waypointNext_579870((*server.Waypoint)(unsafe.Pointer(wp)))
	return (*server.Waypoint)(intPtr(p))
}
func (legacyMapIOHost) NewWaypoint(ind int32, x, y float32) *server.Waypoint {
	return (*server.Waypoint)(unsafe.Pointer(nox_xxx_waypointNewNotMap_579970(int(ind), float32(x), float32(y))))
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
		sub_4D0CC0((*int8)(unsafe.Pointer(&buf[0])))
	}
}
func (legacyMapIOHost) MapCycleKindFromHeader(line string) int {
	cs, free := alloc.CString(line)
	defer free()
	return int(sub_4D0C80((*int8)(unsafe.Pointer(cs))))
}
func (legacyMapIOHost) MapCycleFlagForKind(kind int) uint32 {
	return uint32(sub_4D0C70(int32(kind)))
}
func (legacyMapIOHost) MapCycleKindFromGameFlags(flags uint32) int {
	return int(sub_4D0D50(int32(flags)))
}
func (legacyMapIOHost) CheckMapFile(name string) bool {
	if name == "" {
		return nox_common_checkMapFile_4CFE10(nil) != 0
	}
	cs, free := alloc.CString(name)
	defer free()
	return nox_common_checkMapFile_4CFE10((*int8)(unsafe.Pointer(cs))) != 0
}
func (legacyMapIOHost) MapTypeFlagsFromInfo() uint32 {
	return uint32(nox_xxx_mapGetTypeMB_4CFFA0((*mapHeader52)(memmap.PtrOff(0x973F18, 2408))))
}
func (legacyMapIOHost) MapListEntries() []mapio.MapListEntry {
	var out []mapio.MapListEntry
	for i := nox_common_maplist_first_4D09B0(); i != nil; i = nox_common_maplist_next_4D09C0(i) {
		out = append(out, mapio.MapListEntry{
			Ptr:    unsafe.Pointer(i),
			Field6: uint16(i.field_6),
			Name:   cGoString(&i.name[0]),
		})
	}
	return out
}
func (legacyMapIOHost) MapListEntryFlags(ptr unsafe.Pointer) uint32 {
	return uint32(sub_4CFFC0((*mapListItem52)(ptr)))
}
func (legacyMapIOHost) QuestChoices() *[128]mapio.MapChoice {
	return memmap.PtrT[[128]mapio.MapChoice](0x5D4594, 1525132)
}
func (legacyMapIOHost) QuestChoicesCountPtr() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1548476))
}
func (legacyMapIOHost) QuestMapEntries() *[128]mapio.QuestMapEntry {
	return memmap.PtrT[[128]mapio.QuestMapEntry](0x5D4594, 1525132)
}
func (legacyMapIOHost) QuestLastMapIndex() uint32 {
	return memmap.Uint32(0x587000, 191880)
}
func (legacyMapIOHost) QuestMapCycleCounter() uint32 {
	return uint32(dword_5d4594_1548480)
}
func (legacyMapIOHost) QuestMapSuffix() [5]byte {
	return *memmap.PtrT[[5]byte](0x587000, 192000)
}
func (legacyMapIOHost) RandomInt(min, max int) int {
	return int(nox_common_randomInt_415FA0(int(min), int(max)))
}
