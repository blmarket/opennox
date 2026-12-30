package legacy

import (
	"github.com/opennox/opennox/v1/server/mapgen"
	"unsafe"
)

func g356State() (unsafe.Pointer, int) { return unsafe.Pointer(&dword_5d4594_1599644), 4 }
func g356Place(theme *mapgen.Theme, room *nox_mapgen_room_t, item *nox_mapgen_decorItem_t) int {
	return int(sub_521CB0(theme, room, item, 0))
}
func g356Each(theme *mapgen.Theme, rule *nox_mapgen_foreach_t) int {
	return int(nox_xxx_mapgen_521C60(theme, rule))
}
func g356Item(name unsafe.Pointer, sets *nox_mapgen_itemSet_t, n int) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_mapGenMakeEnchantedItem_5221A0((*int8)(name), sets, int32(n)))
}
