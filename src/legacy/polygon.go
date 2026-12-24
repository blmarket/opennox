package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server/mapio"
)

type polygonVertex = mapio.PolygonVertex
type mapPolygon = mapio.MapPolygon

func polygonVertices() *[1024]polygonVertex {
	return memmap.PtrT[[1024]polygonVertex](0x5D4594, 535844)
}
func mapPolygons() *[256]mapPolygon {
	return memmap.PtrT[[256]mapPolygon](0x5D4594, 552228)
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
