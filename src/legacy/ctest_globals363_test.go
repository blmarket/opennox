package legacy

import (
	"github.com/opennox/opennox/v1/server/mapgen"
	"unsafe"
)

func g363Vars() []unsafe.Pointer {
	return []unsafe.Pointer{unsafe.Pointer(&dword_5d4594_2487620), unsafe.Pointer(&dword_5d4594_2487624), unsafe.Pointer(&dword_5d4594_2487628), unsafe.Pointer(&dword_5d4594_2487632), unsafe.Pointer(&dword_5d4594_2487652), unsafe.Pointer(&dword_5d4594_2487656)}
}
func g363Start(p *mapgen.Theme) int {
	return int(nox_xxx_mapGen_InPrefab1_525D20(p))
}
func g363Finish(p *mapgen.Theme) int {
	return int(nox_xxx_mapGen_InPrefab2_5266F0(p))
}
func g363Place(p *mapgen.Theme) int {
	return int(nox_xxx_mapGenPlacePrefabs_526830(p))
}
func g363Read(p *mapgen.Theme, f *nox_mapgen_prefab_t) int {
	return int(sub_5262F0(p, f))
}
func g363Nearest(f *nox_mapgen_prefab_t, side int) unsafe.Pointer {
	return intPtr(sub_526550(f, int32(side)))
}
