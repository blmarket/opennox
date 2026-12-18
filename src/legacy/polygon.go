package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type polygonVertex struct {
	ID     uint32
	X, Y   float32
	Active uint32
}

type mapPolygon struct {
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

func polygonVertices() *[1024]polygonVertex {
	return memmap.PtrT[[1024]polygonVertex](0x5D4594, 535844)
}
func mapPolygons() *[256]mapPolygon {
	return memmap.PtrT[[256]mapPolygon](0x5D4594, 552228)
}
func (p *mapPolygon) indices() []uint32 {
	return unsafe.Slice(p.Indices, p.Count)
}
func (p *mapPolygon) updateBounds(vertices []polygonVertex) {
	ids := p.indices()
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

// Try the cached slot first, then visit active polygons in slot order.
func findMapPolygon(cached int, limit int, match func(*mapPolygon) bool) *mapPolygon {
	slots := mapPolygons()
	if cached > 0 && cached < len(slots) {
		p := &slots[cached]
		if p.Active != 0 && match(p) {
			return p
		}
	}
	for i := 1; i < min(limit, len(slots)); i++ {
		p := &slots[i]
		if p.Active != 0 && int(p.ID) != cached && match(p) {
			return p
		}
	}
	return nil
}

func appendPolygonIndex(idx uint32) {
	count := memmap.PtrUint16(0x5D4594, 588072)
	ids := memmap.PtrT[[256]uint32](0x5D4594, 534820)
	if int(*count) < len(ids) {
		ids[*count] = idx
		*count++
	}
}
