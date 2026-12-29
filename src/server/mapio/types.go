package mapio

import (
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// FileHandle represents an opaque legacy FILE* handle.
type FileHandle = unsafe.Pointer

// Int2 matches C int2.
type Int2 struct {
	X, Y int32
}

// Int4 matches C int4 (minX, minY, maxX, maxY).
type Int4 struct {
	MinX, MinY, MaxX, MaxY int32
}

// Float2 matches C float2.
type Float2 struct {
	X, Y float32
}

// Float4 matches C float4.
type Float4 struct {
	MinX, MinY, MaxX, MaxY float32
}

// MapCorners holds the 4 diamond corner points used by section filters and prefab merges.
type MapCorners [4]Int2

// Tile matches C nox_tile_t (20 bytes on 32-bit: 16 bytes data + next pointer).
type Tile struct {
	Image     uint32
	Variation uint32
	Field8    uint32
	Field12   uint32
	Next      *Tile
}

// TileEdgeRef matches the 16-byte serialized edge payload.
type TileEdgeRef struct {
	Tile, Image, Edge, Variant uint32
}

// FloorEdge matches a linked floor subtile edge node (identical layout to Tile).
type FloorEdge struct {
	TileEdgeRef
	Next *FloorEdge
}

// FloorHalf matches one half-tile slot in a FloorCell (20 bytes, same layout as Tile).
type FloorHalf struct {
	Tile  uint32
	Image uint32
	_     [8]byte
	Edges *FloorEdge
}

// WriteToMap writes a FloorHalf and its edge list in legacy format v3.
func (h *FloorHalf) WriteToMap(write func(unsafe.Pointer, int)) {
	write(unsafe.Pointer(h), 16)
	var count byte
	for e := h.Edges; e != nil; e = e.Next {
		count++
	}
	write(unsafe.Pointer(&count), 1)
	for e := h.Edges; e != nil; e = e.Next {
		write(unsafe.Pointer(&e.TileEdgeRef), 16)
	}
}

// FloorCell matches obj_5D4594_2650668_t (44 bytes).
type FloorCell struct {
	Flags         byte
	_             [3]byte
	First, Second FloorHalf
}

// PolygonVertex matches the 16-byte polygon vertex slot in memmap (0x5D4594, 535844).
type PolygonVertex struct {
	ID     uint32
	X, Y   float32
	Active uint32
}

// PolygonScripts holds enter/exit script handler names for a polygon (256 bytes: two 128-byte names).
type PolygonScripts struct {
	Enter [128]byte
	Exit  [128]byte
}

// PolygonPointRemap matches C nox_polygon_point_remap_t.
type PolygonPointRemap struct {
	Ind     uint32
	FileInd uint32
	Next    *PolygonPointRemap
}

// SavedName overlays the name/color/region prefix of MapPolygon.
type SavedName struct {
	Field0             uint32
	Name               [100]byte
	Values             [3]byte
	_                  [23]byte
	Field130           byte
	_                  byte
	Field132, Field136 uint32
}

var _ = [1]struct{}{}[140-unsafe.Sizeof(SavedName{})]
var _ = [1]struct{}{}[104-unsafe.Offsetof(SavedName{}.Values)]
var _ = [1]struct{}{}[130-unsafe.Offsetof(SavedName{}.Field130)]

// MapPolygon matches the 140-byte polygon record in memmap (0x5D4594, 552228).
type MapPolygon struct {
	Scripts        unsafe.Pointer
	Name           [76]byte
	ID, Active     uint32
	Bounds         [4]int32
	Color          uint32
	Indices        *uint32
	Enter, Exit    server.ScriptCallback
	Count          uint16
	Region         byte
	_              byte
	Flags, Visited uint32
}

// IndicesSlice returns the slice of vertex indices belonging to p.
func (p *MapPolygon) IndicesSlice() []uint32 {
	if p.Indices == nil || p.Count == 0 {
		return nil
	}
	return unsafe.Slice(p.Indices, p.Count)
}

// UpdateBounds recomputes p.Bounds from vertices.
func (p *MapPolygon) UpdateBounds(vertices []PolygonVertex) {
	ids := p.IndicesSlice()
	if len(ids) == 0 {
		return
	}
	first := vertices[ids[0]]
	p.Bounds = [4]int32{int32(first.X), int32(first.Y), int32(first.X), int32(first.Y)}
	for _, idx := range ids[1:] {
		v := vertices[idx]
		p.Bounds[0] = min(p.Bounds[0], int32(v.X))
		p.Bounds[1] = min(p.Bounds[1], int32(v.Y))
		p.Bounds[2] = max(p.Bounds[2], int32(v.X))
		p.Bounds[3] = max(p.Bounds[3], int32(v.Y))
	}
}

// DblLinkedList is an intrusive doubly-linked list node.
type DblLinkedList struct {
	Value unsafe.Pointer
	Next  *DblLinkedList
	Prev  *DblLinkedList
}

// PendingTileItem is a queued tile placement entry in a doubly-linked list.
type PendingTileItem struct {
	Tile    *Tile
	X       float32
	Y       float32
	Field12 uint8
	_       [3]byte
	Next    *PendingTileItem
	Prev    *PendingTileItem
}

// MapChoice matches the 32-byte quest map selection slot at (0x5D4594, 1525132).
type MapChoice struct {
	Group uint32
	Name  [28]byte
}

func (m *MapChoice) prefix() string {
	name := goStringSlice(m.Name[:])
	return name[:min(len(name), 6)]
}

// GroupMapChoices assigns group IDs to maps sharing a 6-character case-insensitive prefix.
func GroupMapChoices(maps []MapChoice) {
	var group uint32
	for i := range maps {
		m := &maps[i]
		if m.Group != 0 {
			continue
		}
		group++
		m.Group = group
		prefix := m.prefix()
		for j := i + 1; j < len(maps); j++ {
			if strings.EqualFold(prefix, maps[j].prefix()) {
				maps[j].Group = group
			}
		}
	}
}

// AppendMapSuffix appends suffix to NUL-terminated dst if it fits.
func AppendMapSuffix(dst, suffix []byte) bool {
	n := cStrLenSlice(dst)
	if n+len(suffix) > len(dst) {
		return false
	}
	copy(dst[n:], suffix)
	return true
}

// QuestMapEntry mirrors the 32-byte quest map rotation record at (0x5D4594, 1525132).
type QuestMapEntry struct {
	ID    uint32
	Name  [20]byte
	Count uint32
	Last  uint32
}

// MapListEntry describes a maplist item needed by SelectFirstQuestMaps.
type MapListEntry struct {
	Ptr    unsafe.Pointer
	Field6 uint16
	Name   string
}

func cStrLenSlice(buf []byte) int {
	for i, c := range buf {
		if c == 0 {
			return i
		}
	}
	return len(buf)
}

func goStringSlice(buf []byte) string {
	return string(buf[:cStrLenSlice(buf)])
}

func copyZeroSlice(dst []byte, s string) int {
	if len(dst) == 0 {
		return 0
	}
	n := copy(dst[:len(dst)-1], s)
	dst[n] = 0
	return n
}
