package mapgen

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func (g *Generator) prefabTable() *PrefabTable {
	return (*PrefabTable)(u32Ptr(*g.s.PrefabTablePtr))
}

func (g *Generator) prefabPathStr() string {
	p := (*PathBuffer)(*g.s.PrefabPathBuf)
	if p == nil {
		return ""
	}
	return cStrFromSlice(p[:])
}

// FindPrefabIndex searches the prefab catalog case-insensitively (sub_5029A0).
func (g *Generator) FindPrefabIndex(name string) int32 {
	n := int32(*g.s.PrefabTableCount)
	if n <= 0 {
		return -1
	}
	tbl := g.prefabTable()
	for i := int32(0); i < n; i++ {
		if strings.EqualFold(name, cStrFromSlice(tbl[i].Name[:])) {
			return i
		}
	}
	return -1
}

// PrefabNamePtr returns the address of catalog entry idx (sub_5029F0).
// Preserves legacy ABI permitting idx == count (one-past-end).
func (g *Generator) PrefabNamePtr(idx int32) uint32 {
	if idx < 0 || idx > int32(*g.s.PrefabTableCount) {
		return 0
	}
	return *g.s.PrefabTablePtr + uint32(unsafe.Sizeof(PrefabIndex{}))*uint32(idx)
}

// PrefabCount returns the number of entries in the prefab catalog (sub_502A20).
func (g *Generator) PrefabCount() int32 {
	return int32(*g.s.PrefabTableCount)
}

func strncpyPad(dst []byte, s string) {
	n := copy(dst, s)
	for i := n; i < len(dst); i++ {
		dst[i] = 0
	}
}

// SetPrefabPath closes any open prefab file and sets the primary prefab map path (sub_502A50).
func (g *Generator) SetPrefabPath(path string, nonNil bool) int32 {
	return g.SetPrefabPathRaw(path, nonNil, 0)
}

// SetPrefabPathRaw matches sub_502A50 with exact strncpy padding and legacy empty byte fallback.
func (g *Generator) SetPrefabPathRaw(path string, nonNil bool, emptyByte byte) int32 {
	g.ClosePrefabFile()
	dst := (*PathBuffer)(*g.s.PrefabPathBuf)
	if nonNil {
		strncpyPad(dst[:len(dst)-1], path)
		return 1
	}
	dst[0] = emptyByte
	return 0
}

// SetPrefabPath2 sets the secondary prefab map path (sub_502AB0).
func (g *Generator) SetPrefabPath2(path string, nonNil bool) int32 {
	return g.SetPrefabPath2Raw(path, nonNil, 0)
}

// SetPrefabPath2Raw matches sub_502AB0 with exact strncpy padding and legacy empty byte fallback.
func (g *Generator) SetPrefabPath2Raw(path string, nonNil bool, emptyByte byte) int32 {
	dst := (*PathBuffer)(*g.s.PrefabPathBuf2)
	if !nonNil {
		dst[0] = emptyByte
		return 0
	}
	strncpyPad(dst[:len(dst)-1], path)
	return 1
}

// OpenPrefabFile opens the prefab catalog file via CryptOpen and rewinds it (sub_502DA0).
func (g *Generator) OpenPrefabFile(path string) FileHandle {
	f := *g.s.PrefabFileHandle
	if f == nil {
		if g.host.CryptOpen(path, 1, -1) == 0 {
			return nil
		}
		f = g.host.CryptFileHandle()
		*g.s.PrefabFileHandle = f
		if f == nil {
			return nil
		}
	}
	g.host.FSSeekSet(f, 0)
	return intPtr(1)
}

// ClosePrefabFile closes the open prefab catalog file if any (sub_502DF0).
func (g *Generator) ClosePrefabFile() FileHandle {
	res := *g.s.PrefabFileHandle
	if res != nil {
		g.host.CryptClose()
		*g.s.PrefabFileHandle = nil
	}
	return res
}

// SeekPrefab seeks the open prefab file to entry idx (sub_502E10).
func (g *Generator) SeekPrefab(idx int32) FileHandle {
	f := *g.s.PrefabFileHandle
	if f == nil || idx < 0 || idx >= int32(*g.s.PrefabTableCount) {
		return nil
	}
	off := g.prefabTable()[idx].FileOffset
	g.host.FSSeekSet(f, int64(int32(off)))
	return f
}

// PrefabWidth returns catalog entry idx's width or -1 (sub_502E70).
func (g *Generator) PrefabWidth(idx int32) float64 {
	if idx < 0 || idx >= int32(*g.s.PrefabTableCount) {
		return -1.0
	}
	return float64(g.prefabTable()[idx].Width)
}

// PrefabHeight returns catalog entry idx's height or -1 (sub_502EA0).
func (g *Generator) PrefabHeight(idx int32) float64 {
	if idx < 0 || idx >= int32(*g.s.PrefabTableCount) {
		return -1.0
	}
	return float64(g.prefabTable()[idx].Height)
}

// LoadPrefabCatalog parses the prefab.map index table (sub_502B10).
func (g *Generator) LoadPrefabCatalog() int32 {
	*g.s.PrefabTableCount = 0
	g.host.EnsureMapPathBuffers()
	if *g.s.PrefabTablePtr == 0 {
		*g.s.PrefabTablePtr = ptrU32(g.host.Calloc(1, unsafe.Sizeof(PrefabTable{})))
	}
	path := g.prefabPathStr()
	if len(path) == 0 {
		return 0
	}
	if g.OpenPrefabFile(path) == nil {
		return 0
	}
	f := *g.s.PrefabFileHandle
	var magic int32
	g.host.FSRead(f, unsafe.Pointer(&magic), 4)
	if magic != -889266515 {
		g.ClosePrefabFile()
		return 0
	}
	arr := g.prefabTable()
	var b4, b5 byte
	var recSize int32
	var nameLen uint8
	var w, h float32
	var nameBuf [64]byte
	for {
		recSize = 0
		g.host.FSRead(f, unsafe.Pointer(&recSize), 4)
		if recSize == 0 {
			break
		}
		if *g.s.PrefabTableCount >= 2048 {
			g.ClosePrefabFile()
			return 0
		}
		idx := *g.s.PrefabTableCount
		arr[idx].FileOffset = uint32(g.host.FSTell(f) - 4)
		g.host.FSRead(f, unsafe.Pointer(&nameLen), 1)
		g.host.FSRead(f, unsafe.Pointer(&nameBuf[0]), int(nameLen))
		nameBuf[nameLen] = 0
		rem := recSize - 1 - int32(nameLen)
		copyCStr(arr[idx].Name[:], cStrFromSlice(nameBuf[:]))
		g.host.FSRead(f, unsafe.Pointer(&b4), 1)
		g.host.FSRead(f, unsafe.Pointer(&b5), 1)
		g.host.FSRead(f, unsafe.Pointer(&w), 4)
		g.host.FSRead(f, unsafe.Pointer(&h), 4)
		arr[idx].Width = w
		arr[idx].Height = h
		*g.s.PrefabTableCount++
		g.host.FSSeekCur(f, int64(rem-10))
	}
	g.ClosePrefabFile()
	return 1
}

// SelectPrefab loads prefab idx into the staging scratchpad (sub_502D70).
func (g *Generator) SelectPrefab(idx int32) int32 {
	if idx < 0 || idx >= int32(*g.s.PrefabTableCount) {
		return 0
	}
	*g.s.PrefabCurrentID = uint32(idx)
	if g.LoadPrefabMap(idx) == 0 {
		return 1
	}
	return 0
}

// LoadPrefabMap reads a prefab's sections and objects into the staging list (nox_xxx_mapgenSaveMap_503830).
func (g *Generator) LoadPrefabMap(idx int32) int32 {
	if idx < 0 || idx >= int32(*g.s.PrefabTableCount) {
		return 0
	}
	g.host.FreeMapTemp()
	*g.s.PrefabField1599572 = -1
	*g.s.PrefabHasScript = 0
	g.OpenPrefabFile(g.prefabPathStr())
	if g.SeekPrefab(idx) == nil {
		return 0
	}
	f := g.host.CryptFileHandle()
	var ver, b7 byte
	var skipLen, magic, v21, v22, v23 int32
	var nameLen uint8
	var corners MapCorners
	var wallSz Int2
	var pad4 [4]byte
	var bounds Int4
	var nameBuf [64]byte
	var secName [256]byte

	g.host.FSRead(f, unsafe.Pointer(&v22), 4)
	g.host.FSRead(f, unsafe.Pointer(&nameLen), 1)
	g.host.FSRead(f, unsafe.Pointer(&nameBuf[0]), int(nameLen))
	g.host.FSRead(f, unsafe.Pointer(&b7), 1)
	g.host.FSRead(f, unsafe.Pointer(&ver), 1)
	g.host.FSRead(f, unsafe.Pointer(&v21), 4)
	g.host.FSRead(f, unsafe.Pointer(&v23), 4)
	if ver > 1 {
		g.host.FSRead(f, unsafe.Pointer(&skipLen), 4)
		g.host.FSSeekCur(f, int64(skipLen))
	}
	g.host.FSRead(f, unsafe.Pointer(&magic), 4)
	if magic != -889266515 {
		return 0
	}
	g.host.FSRead(f, unsafe.Pointer(&wallSz.X), 4)
	g.host.FSRead(f, unsafe.Pointer(&wallSz.Y), 4)
	g.host.MapSetWallSize(&wallSz)
	g.host.FSRead(f, unsafe.Pointer(&corners[0].X), 4)
	g.host.FSRead(f, unsafe.Pointer(&corners[0].Y), 4)
	g.host.FSRead(f, unsafe.Pointer(&corners[3].X), 4)
	g.host.FSRead(f, unsafe.Pointer(&corners[3].Y), 4)
	g.host.FSRead(f, unsafe.Pointer(&corners[1].X), 4)
	g.host.FSRead(f, unsafe.Pointer(&corners[1].Y), 4)
	g.host.FSRead(f, unsafe.Pointer(&corners[2].X), 4)
	g.host.FSRead(f, unsafe.Pointer(&corners[2].Y), 4)
	g.host.SortMapCorners(&corners)
	*g.s.PrefabCorners = corners
	g.host.ComputeMapBounds(&corners, &bounds)
	g.host.CryptSetType(1)
	for {
		var secErr uint32
		var slen uint8
		g.host.CryptRead(unsafe.Pointer(&slen), 1)
		if slen == 0 {
			break
		}
		g.host.CryptRead(unsafe.Pointer(&secName[0]), int(slen))
		g.host.CryptRead(unsafe.Pointer(&pad4[0]), 4)
		sec := cStrFromSlice(secName[:slen])
		if g.host.MapReadSection(&corners, sec, &secErr) == 0 {
			if secErr == 1 {
				g.ClosePrefabFile()
				return 0
			}
			obj := g.host.NewObjectByTypeID(sec)
			if obj == nil {
				return 0
			}
			if g.host.CallObjectXFer(obj, &bounds) == 0 {
				g.host.FreeObject(obj)
				g.ClosePrefabFile()
				return 0
			}
			g.host.PlaceLoadedObject(obj, 0, &bounds)
		}
	}
	g.host.CryptSetType(0)
	*g.s.PrefabLoadedID = uint32(idx)
	*g.s.PrefabApplied = 0
	*g.s.PrefabCurrentID = uint32(idx)
	g.ClosePrefabFile()
	return 1
}

// StampPrefabAt stamps the currently selected prefab into the map at mapPos (sub_503B30).
func (g *Generator) StampPrefabAt(mapPos *types.Pointf) int32 {
	var worldPos types.Pointf
	if FixCoords(mapPos, &worldPos) == 0 {
		return 0
	}
	idx := *g.s.PrefabCurrentID
	if *g.s.PrefabLoadedID != idx || int32(*g.s.PrefabLoadedID) == -1 || *g.s.PrefabApplied == 1 {
		if g.LoadPrefabMap(int32(idx)) == 0 {
			return 0
		}
		idx = *g.s.PrefabCurrentID
	}
	arr := g.prefabTable()
	var corners MapCorners
	var tmp, out types.Pointf
	var bounds Int4

	corners[1] = MapPoint{X: uint32(int64(worldPos.X)), Y: uint32(int64(worldPos.Y))}
	tmp = types.Pointf{X: arr[idx].Width + mapPos.X, Y: arr[idx].Height + mapPos.Y}
	FixCoords(&tmp, &out)
	corners[2] = MapPoint{X: uint32(int64(out.X)), Y: uint32(int64(out.Y))}
	tmp = types.Pointf{X: float32(float64(arr[*g.s.PrefabCurrentID].Width) + float64(mapPos.X)), Y: mapPos.Y}
	FixCoords(&tmp, &out)
	corners[0] = MapPoint{X: uint32(int64(out.X)), Y: uint32(int64(out.Y))}
	tmp = types.Pointf{X: mapPos.X, Y: arr[*g.s.PrefabCurrentID].Height + mapPos.Y}
	FixCoords(&tmp, &out)
	corners[3] = MapPoint{X: uint32(int64(out.X)), Y: uint32(int64(out.Y))}

	g.host.SortMapCorners(&corners)
	g.host.ComputeMapBounds(&corners, &bounds)
	ws := g.host.MapGetWallSize()
	*g.s.PrefabWallW = uint32(ws.X)
	*g.s.PrefabWallH = uint32(ws.Y)
	*g.s.PrefabWallWf = float32(float64(int32(23 * uint32(ws.X))))
	*g.s.PrefabWallHf = float32(float64(int32(23 * uint32(ws.Y))))

	dx := int32(int64(float64(worldPos.X) - float64(*g.s.PrefabOriginX)))
	dy := int32(int64(float64(worldPos.Y) - float64(*g.s.PrefabOriginY)))
	if g.host.TileInitMerge(dx, dy) == 0 {
		return 0
	}
	if g.host.WallInitMerge(dx, dy) == 0 {
		return 0
	}
	if g.host.PolygonInitMerge(dx, dy) == 0 {
		return 0
	}
	if g.host.ObjectInitMerge(dx, dy) == 0 {
		return 0
	}
	g.host.WaypointClearFlags()
	for wp := g.host.WaypointFirst(); wp != nil; wp = g.host.WaypointNext(wp) {
		wp.Flags |= 0x80000000
	}
	*g.s.NextObjectExtent = g.host.InterestingXFer(&bounds, *g.s.NextObjectExtent)
	if g.host.WaypointInitMerge(uint32(dx), uint32(dy)) == 0 {
		return 0
	}
	for wp := g.host.WaypointFirst(); wp != nil; wp = g.host.WaypointNext(wp) {
		wp.Field1 = 0
	}
	for obj := g.host.FirstObjectUninited(); obj != nil; obj = g.host.NextObjectUninited(obj) {
		obj.ScriptIDVal = 0
	}
	g.host.WaypointRebuild()
	g.host.ClearPendingObjects()
	*g.s.PrefabApplied = 1
	if *g.s.PrefabHasScript != 0 {
		*g.s.ScriptMergeCount++
		g.host.MergePrefabScript(*g.s.PrefabScriptIdx, dx, dy)
		src := cStrFromSlice(g.s.ScriptSrcPath[:])
		g.RewritePrefabScripts(src, dx, dy)
		tmpA := cStrFromSlice(g.s.ScriptTmpPathA[:])
		tmpB := cStrFromSlice(g.s.ScriptTmpPathB[:])
		if *g.s.PrefabMergedFlag != 0 {
			g.host.FSRemove(tmpA)
			g.host.FSMove(tmpB, tmpA)
			g.host.ScriptMergeFiles(tmpA, src, tmpB)
		} else {
			*g.s.PrefabMergedFlag = 1
			g.host.FSMove(src, tmpB)
		}
	}
	*g.s.PrefabScriptIdx++
	return 1
}

// RewritePrefabScripts rewrites a prefab script binary with unique function names & coordinate offsets (sub_543110).
func (g *Generator) RewritePrefabScripts(existingPath string, dx, dy int32) int32 {
	g.host.MergePrefabScript(*g.s.PrefabScriptIdx, dx, dy)
	tmpPath := cStrFromSlice(g.s.DataDirPath[:]) + `\script.tmp`
	g.host.FSCopy(existingPath, tmpPath)
	src := g.host.FSOpen(tmpPath)
	if src == nil {
		return 0
	}
	dst := g.host.FSOpenRW(existingPath)
	if dst == nil {
		g.host.FSClose(src)
		return 0
	}
	var buf [2048]byte
	var strLen, codeSize, strCnt, funcCnt, arg1, arg2 int32
	g.host.FSRead(src, unsafe.Pointer(&buf[0]), 8)
	g.host.FSWrite(dst, unsafe.Pointer(&buf[0]), 8)
	g.host.FSRead(src, unsafe.Pointer(&buf[0]), 4)
	g.host.FSWrite(dst, unsafe.Pointer(&buf[0]), 4)
	g.host.FSRead(src, unsafe.Pointer(&strCnt), 4)
	g.host.FSWrite(dst, unsafe.Pointer(&strCnt), 4)
	for i := int32(0); i < strCnt; i++ {
		g.host.FSRead(src, unsafe.Pointer(&strLen), 4)
		g.host.FSRead(src, unsafe.Pointer(&buf[0]), int(strLen))
		buf[strLen] = 0
		g.host.FSWrite(dst, unsafe.Pointer(&strLen), 4)
		g.host.FSWrite(dst, unsafe.Pointer(&buf[0]), int(strLen))
	}
	g.host.FSRead(src, unsafe.Pointer(&buf[0]), 4)
	g.host.FSWrite(dst, unsafe.Pointer(&buf[0]), 4)
	g.host.FSRead(src, unsafe.Pointer(&funcCnt), 4)
	g.host.FSWrite(dst, unsafe.Pointer(&funcCnt), 4)
	for i := int32(0); i < funcCnt; i++ {
		g.host.FSRead(src, unsafe.Pointer(&buf[0]), 4)
		g.host.FSWrite(dst, unsafe.Pointer(&buf[0]), 4)
		g.host.FSRead(src, unsafe.Pointer(&strLen), 4)
		g.host.FSRead(src, unsafe.Pointer(&buf[0]), int(strLen))
		buf[strLen] = 0
		if i > 1 {
			rewritten := g.host.RewriteScriptName(cStrFromSlice(buf[:strLen]), *g.s.PrefabScriptIdx, dx, dy)
			copyCStr(buf[:], rewritten)
			strLen = int32(len(rewritten))
		}
		g.host.FSWrite(dst, unsafe.Pointer(&strLen), 4)
		g.host.FSWrite(dst, unsafe.Pointer(&buf[0]), int(strLen))
		g.host.FSRead(src, unsafe.Pointer(&arg2), 4)
		g.host.FSWrite(dst, unsafe.Pointer(&arg2), 4)
		g.host.FSRead(src, unsafe.Pointer(&arg1), 4)
		g.host.FSWrite(dst, unsafe.Pointer(&arg1), 4)
		g.host.ScriptReadWriteIii(src, dst)
		g.host.FSRead(src, unsafe.Pointer(&buf[0]), 4)
		g.host.FSWrite(dst, unsafe.Pointer(&buf[0]), 4)
		pos := g.host.FSTell(dst)
		g.host.FSRead(src, unsafe.Pointer(&codeSize), 4)
		g.host.FSWrite(dst, unsafe.Pointer(&codeSize), 4)
		g.host.ScriptReadWriteYyy(src, dst, 0)
		codeSize = int32(-4 - int32(pos) + int32(g.host.FSTell(dst)))
		g.host.FSSeekSet(dst, pos)
		g.host.FSWrite(dst, unsafe.Pointer(&codeSize), 4)
		g.host.FSSeekCur(dst, int64(codeSize))
	}
	g.host.FSRead(src, unsafe.Pointer(&buf[0]), 4)
	g.host.FSWrite(dst, unsafe.Pointer(&buf[0]), 4)
	g.host.FSClose(src)
	g.host.FSClose(dst)
	if g.host.FSRemove(tmpPath) {
		return 1
	}
	return 0
}

// PrefabObjectOffset returns obj's rotated position relative to the staged prefab origin (sub_503EC0).
func (g *Generator) PrefabObjectOffset(obj *server.Object, out *types.Pointf) int32 {
	if *g.s.PrefabLoadedID != *g.s.PrefabCurrentID || int32(*g.s.PrefabLoadedID) == -1 || *g.s.PrefabApplied == 1 {
		return 0
	}
	orig := types.Pointf{
		X: float32(float64(*g.s.PrefabOriginX)),
		Y: float32(float64(*g.s.PrefabOriginY)),
	}
	var origInv, objInv types.Pointf
	g.host.FixCoordsInverse(&orig, &origInv)
	g.host.FixCoordsInverse(&obj.PosVec, &objInv)
	out.X = float32(float64(objInv.X) - float64(origInv.X))
	out.Y = float32(float64(objInv.Y) - float64(origInv.Y))
	return 1
}

// FirstPrefabObject returns the first staged prefab object (sub_504980).
func (g *Generator) FirstPrefabObject() *server.Object {
	loaded := *g.s.PrefabLoadedID == *g.s.PrefabCurrentID && int32(*g.s.PrefabLoadedID) != -1 && *g.s.PrefabApplied != 1
	if (loaded || g.LoadPrefabMap(int32(*g.s.PrefabCurrentID)) != 0) && *g.s.PrefabObjList != nil {
		return (*server.Object)((*DblLinkedList)(*g.s.PrefabObjList).Value)
	}
	return nil
}

// NextPrefabObject returns the next staged prefab object (sub_5049C0).
func NextPrefabObject(obj *server.Object) *server.Object {
	if obj == nil {
		return nil
	}
	return obj.ObjNext
}

// RemovePrefabObject unlinks and frees obj from the staged prefab object list (sub_504A10).
func (g *Generator) RemovePrefabObject(obj *server.Object) int32 {
	if obj == nil {
		return 0
	}
	n := (*DblLinkedList)(*g.s.PrefabObjList)
	if n == nil {
		return 0
	}
	target := unsafe.Pointer(obj)
	for n.Value != target {
		n = (*DblLinkedList)(n.Next)
		if n == nil {
			return 0
		}
	}
	if next := (*DblLinkedList)(n.Next); next != nil {
		next.Prev = n.Prev
	}
	if prev := (*DblLinkedList)(n.Prev); prev != nil {
		prev.Next = n.Next
	}
	if unsafe.Pointer(n) == *g.s.PrefabObjList {
		*g.s.PrefabObjList = n.Next
	}
	if obj.ObjNext != nil {
		obj.ObjNext.ObjPrev = obj.ObjPrev
	}
	if obj.ObjPrev != nil {
		obj.ObjPrev.ObjNext = obj.ObjNext
	}
	g.host.FreeObject(obj)
	g.host.Free(unsafe.Pointer(n))
	return 1
}

// BuildPrefabNames parses prefab name flags (third '-' segment) into PrefabNamesPtr (sub_526950).
func (g *Generator) BuildPrefabNames() unsafe.Pointer {
	n := g.PrefabCount()
	*g.s.PrefabNamesCount = uint32(n)
	mem := g.host.Calloc(uintptr(uint32(n)), unsafe.Sizeof(PrefabName{}))
	*g.s.PrefabNamesPtr = ptrU32(mem)
	if mem == nil {
		*g.s.PrefabNamesCount = 0
		return nil
	}
	if *g.s.PrefabNamesCount == 0 {
		return mem
	}
	ents := unsafe.Slice((*PrefabName)(mem), int(n))
	for i := int32(0); i < int32(*g.s.PrefabNamesCount); i++ {
		nameAddr := g.PrefabNamePtr(i)
		raw := cStrFromSlice(unsafe.Slice((*byte)(u32Ptr(nameAddr)), 64))
		dst := unsafe.Slice((*byte)(unsafe.Pointer(&ents[i])), unsafe.Sizeof(PrefabName{}))
		nCopy := min(len(raw), len(dst)-1)
		copy(dst[:nCopy], raw[:nCopy])
		dst[nCopy] = 0
		// Parse third '-' separated segment matching strtok(buf, "-").
		parts := splitNonEmpty(raw, '-')
		if len(parts) >= 3 {
			seg := parts[2]
			for bit := 0; bit < len(g.s.PrefabFlagLetters) && g.s.PrefabFlagLetters[bit] != 0; bit++ {
				if strings.IndexByte(seg, g.s.PrefabFlagLetters[bit]) >= 0 {
					ents[i].Flags |= 1 << bit
				}
			}
		}
	}
	return unsafe.Pointer(uintptr(*g.s.PrefabNamesCount))
}

func splitNonEmpty(s string, sep byte) []string {
	var out []string
	i := 0
	for i < len(s) {
		for i < len(s) && s[i] == sep {
			i++
		}
		if i >= len(s) {
			break
		}
		start := i
		for i < len(s) && s[i] != sep {
			i++
		}
		out = append(out, s[start:i])
	}
	return out
}

// FreePrefabNames frees the prefab names table (sub_526A90).
func (g *Generator) FreePrefabNames() {
	g.host.Free(u32Ptr(*g.s.PrefabNamesPtr))
}

// PrefabNameAddr returns the raw numeric address of PrefabName at signed index idx (sub_526AA0).
// Computing the address as uintptr avoids forming an out-of-bounds Go pointer for negative indices.
func (g *Generator) PrefabNameAddr(idx int32) uintptr {
	return uintptr(*g.s.PrefabNamesPtr) + uintptr(int32(unsafe.Sizeof(PrefabName{}))*idx)
}

// PrefabNameEntry returns the PrefabName at signed index idx (sub_526AA0).
func (g *Generator) PrefabNameEntry(idx int32) *PrefabName {
	base := u32Ptr(*g.s.PrefabNamesPtr)
	if idx >= 0 {
		return &unsafe.Slice((*PrefabName)(base), int(idx)+1)[idx]
	}
	return (*PrefabName)(unsafe.Add(base, int(unsafe.Sizeof(PrefabName{}))*int(idx))) //pointeraudit:ignore Native C ABI sub_526AA0 accepts negative indices without bounds.
}

// FindPrefabNameIndex finds exact prefab name match in PrefabNamesPtr (sub_5268F0).
func (g *Generator) FindPrefabNameIndex(name string) int32 {
	n := int32(*g.s.PrefabNamesCount)
	if n <= 0 {
		return -1
	}
	ents := unsafe.Slice((*PrefabName)(u32Ptr(*g.s.PrefabNamesPtr)), int(n))
	for i := range ents {
		if cStrFromSlice(ents[i].Name[:]) == name {
			return int32(i)
		}
	}
	return -1
}

func (g *Generator) exitMarkerSide(obj *server.Object) int {
	id := uint32(obj.TypeInd)
	switch id {
	case *g.s.ExitMarkerIDs[0]:
		return 0
	case *g.s.ExitMarkerIDs[1]:
		return 1
	case *g.s.ExitMarkerIDs[3]:
		return 3
	case *g.s.ExitMarkerIDs[2]:
		return 2
	}
	return -1
}

// InitPrefabAnchors generates up to 5 anchor coordinates for theme prefabs (sub_525DF0).
func (g *Generator) InitPrefabAnchors(theme *Theme) {
	radius := theme.MapSize * 0.5
	n := min(int(theme.PrefabsCount), 5)
	*g.s.PrefabSlotCount = uint32(n)
	*g.s.PrefabCursor = 0
	for i := 0; i < n; i++ {
		g.s.PrefabOrder[i] = uint32(i)
	}
	if n == 2 {
		if g.RandInt(0, 100) >= 50 {
			g.s.PrefabOrder[0], g.s.PrefabOrder[1] = 1, 0
		}
	} else if n > 2 {
		for range n {
			i := g.RandInt(0, int32(n-2))
			g.s.PrefabOrder[i], g.s.PrefabOrder[i+1] = g.s.PrefabOrder[i+1], g.s.PrefabOrder[i]
		}
	}
	sample := func() float32 { return float32(g.RandFloat(-radius, radius)) }
	var points []float32
	switch n {
	case 1:
		points = []float32{sample(), sample()}
	case 2:
		if g.RandInt(0, 100) >= 50 {
			points = []float32{-radius, sample(), radius, sample()}
		} else {
			points = []float32{sample(), -radius, sample(), radius}
		}
	case 3:
		switch roll := g.RandInt(0, 100); {
		case roll < 25:
			points = []float32{-radius, -radius, radius, -radius, 0, radius}
		case roll < 50:
			points = []float32{-radius, radius, radius, radius, 0, -radius}
		case roll < 75:
			points = []float32{radius, -radius, radius, radius, -radius, 0}
		default:
			points = []float32{-radius, -radius, -radius, radius, radius, 0}
		}
	case 4, 5:
		points = []float32{-radius, -radius, radius, -radius, -radius, radius, radius, radius, 0, 0}
	}
	copy(g.s.PrefabPoints[:], points)
	for i, dst := range g.s.PrefabPtSync {
		if 2+i < len(points) {
			*dst = math.Float32bits(points[2+i])
		}
	}
}

// NextPrefabAnchor pops the next shuffled anchor aligned to cell boundaries for r (sub_526260).
func (g *Generator) NextPrefabAnchor(r *Room, out *types.Pointf) int64 {
	slot := int(g.s.PrefabOrder[*g.s.PrefabCursor])
	out.X = g.s.PrefabPoints[2*slot]
	out.Y = g.s.PrefabPoints[2*slot+1]
	*g.s.PrefabCursor++
	out.X = float32(float64(out.X) - float64(r.Size.X)*0.5)
	out.Y = float32(float64(out.Y) - float64(r.Size.Y)*0.5)
	out.X = float32(float64(int32(int64(float64(out.X)*InvCellSize))) * CellSize)
	res := int64(float64(out.Y) * InvCellSize)
	out.Y = float32(float64(int32(res)) * CellSize)
	return res
}

// InspectPrefab loads prefab f's metadata and exit markers (sub_5262F0).
func (g *Generator) InspectPrefab(theme *Theme, f *Prefab) int32 {
	f.ID = g.FindPrefabIndex(cStrFromSlice(f.Name[:]))
	if f.ID == -1 {
		return 0
	}
	g.SelectPrefab(f.ID)
	f.Width, f.Height = float32(g.PrefabWidth(f.ID)), float32(g.PrefabHeight(f.ID))
	for obj := g.FirstPrefabObject(); obj != nil; obj = NextPrefabObject(obj) {
		var pos types.Pointf
		g.PrefabObjectOffset(obj, &pos)
		pos.X--
		pos.Y--
		var pt Int2
		RoundFloatToGrid(&pos, &pt)
		side := g.exitMarkerSide(obj)
		if side < 0 {
			continue
		}
		exit := &f.Exits[side]
		if exit.Present == 0 {
			exit.Present = 1
			exit.Cnt = 1
		} else {
			exit.Cnt++
			if side < 2 {
				pt.X = min(pt.X, exit.X)
			} else {
				pt.Y = min(pt.Y, exit.Y)
			}
		}
		exit.X, exit.Y = pt.X, pt.Y
	}
	count := 0
	for _, e := range f.Exits {
		if e.Present != 0 {
			f.Margin = int32(max(uint32(f.Margin), uint32(e.Cnt)))
			count++
		}
	}
	limit := theme.MidHallWidth + theme.HallWidthVariance
	vertical := f.Exits[0].Present != 0 || f.Exits[1].Present != 0
	horizontal := f.Exits[2].Present != 0 || f.Exits[3].Present != 0
	return bool2int(uint32(f.Margin) <= limit && count <= 2 && !(vertical && horizontal))
}

func (g *Generator) makePrefabRoomStruct(f *Prefab, extra int32) *Room {
	return g.MakeRoomStruct(int32(float64(f.Width)*InvCellSize+0.5)+extra, int32(float64(f.Height)*InvCellSize+0.5)+extra)
}

// MakePrefabRoom reserves space on the room grid for prefab f (nox_xxx_mapGenPrefabMkRoom_526100).
func (g *Generator) MakePrefabRoom(theme *Theme, f *Prefab) int32 {
	if g.InspectPrefab(theme, f) == 0 {
		return 0
	}
	f.Room = g.makePrefabRoomStruct(f, 4*f.Margin)
	var pos types.Pointf
	g.NextPrefabAnchor(f.Room, &pos)
	SetRoomPos(f.Room, &pos)
	block := g.RoomOverlaps(f.Room)
	clear := block == nil || g.SeparateRoom(f.Room, block) != 0
	if RoomFitsTheme(theme, f.Room) == 0 || !clear {
		g.FreeRoom(f.Room)
		f.Room = nil
		return 0
	}
	g.AddNewRoom(f.Room)
	f.Room.Flags |= 2
	for i := range f.Exits {
		exit := &f.Exits[i]
		if exit.Present != 0 {
			exit.X += 2*f.Margin + f.Room.GridPos.X
			exit.Y += 2*f.Margin + f.Room.GridPos.Y
		}
	}
	return 1
}

// PlacePrefabsPhase1 reserves grid footprints for theme prefabs before dungeon growth (nox_xxx_mapGen_InPrefab1_525D20).
func (g *Generator) PlacePrefabsPhase1(theme *Theme) int32 {
	if *g.s.ExitMarkerIDs[0] == 0 {
		names := [4]string{"ExitNorthMarker", "ExitSouthMarker", "ExitEastMarker", "ExitWestMarker"}
		for i, name := range names {
			*g.s.ExitMarkerIDs[i] = uint32(g.host.ObjectTypeID(name))
		}
	}
	g.InitPrefabAnchors(theme)
	placed := 0
	for _, required := range []bool{true, false} {
		for f := (*Prefab)(u32Ptr(theme.PrefabsHead)); f != nil; f = f.Next {
			if (f.MustOccur != 0) != required {
				continue
			}
			if placed == 5 {
				return bool2int(!required)
			}
			if g.MakePrefabRoom(theme, f) == 0 {
				return 0
			}
			f.Placed = 1
			placed++
		}
	}
	return 1
}

// FindPrefabConnectTargets returns a Field72-linked list of up to 6 nearest candidate rooms (sub_526550).
func (g *Generator) FindPrefabConnectTargets(f *Prefab, side int32) *Room {
	type candidate struct {
		room *Room
		dist int32
	}
	list := make([]candidate, 0, 6)
	exit := f.Exits[side]
	for r := g.TopRoom(); r != nil; r = r.Next {
		if IsHall(r) != 0 {
			continue
		}
		dx := r.GridPos.X + r.Width/2 - exit.X
		dy := r.GridPos.Y + r.Height/2 - exit.Y
		if !([4]bool{dy < 0, dy > 0, dx > 0, dx < 0}[side]) {
			continue
		}
		c := candidate{r, dx*dx + dy*dy}
		if len(list) < cap(list) {
			list = append(list, c)
			continue
		}
		far := 0
		for i := range list {
			if list[i].dist > list[far].dist {
				far = i
			}
		}
		if c.dist < list[far].dist {
			list[far] = c
		}
	}
	slices.SortStableFunc(list, func(a, b candidate) int { return cmp.Compare(a.dist, b.dist) })
	var head *Room
	for i := len(list) - 1; i >= 0; i-- {
		r := list[i].room
		r.Field72 = head
		head = r
	}
	return head
}

// ConnectPrefabsPhase2 shrinks prefab footprints and connects exits to rooms (nox_xxx_mapGen_InPrefab2_5266F0).
func (g *Generator) ConnectPrefabsPhase2(theme *Theme) int32 {
	for f := (*Prefab)(u32Ptr(theme.PrefabsHead)); f != nil; f = f.Next {
		if f.Placed == 0 {
			continue
		}
		pos := f.Room.Pos
		offset := 65.053825 * float64(f.Margin)
		pos.X = float32(float64(pos.X) + offset)
		pos.Y = float32(float64(pos.Y) + offset)
		g.RemoveRoom(f.Room)
		g.FreeRoom(f.Room)
		f.Room = g.makePrefabRoomStruct(f, 0)
		SetRoomPos(f.Room, &pos)
		g.AddNewRoom(f.Room)
		f.Room.Flags |= 2
		for i, e := range f.Exits {
			if e.Present == 0 {
				continue
			}
			r := g.FindPrefabConnectTargets(f, int32(i))
			for r != nil && g.ConnectPrefabExit(f, int32(i), r) == 0 {
				r = r.Field72
			}
			if r == nil {
				return 0
			}
		}
	}
	return 1
}

// RemoveExitMarkers removes all exit marker objects from the staged prefab object list.
func (g *Generator) RemoveExitMarkers() {
	for obj := g.FirstPrefabObject(); obj != nil; {
		next := NextPrefabObject(obj)
		if g.exitMarkerSide(obj) >= 0 {
			g.RemovePrefabObject(obj)
		}
		obj = next
	}
}

// ApplyPrefabs stamps all placed prefabs into the generated map (nox_xxx_mapGenPlacePrefabs_526830).
func (g *Generator) ApplyPrefabs(theme *Theme) int32 {
	for f := (*Prefab)(u32Ptr(theme.PrefabsHead)); f != nil; f = f.Next {
		if f.Placed != 0 {
			g.SelectPrefab(f.ID)
			g.RemoveExitMarkers()
			g.ApplyForEachRules(theme, f.ForEach)
			g.StampPrefabAt(&f.Room.Pos)
		}
	}
	return 1
}
