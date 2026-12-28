package legacy

import "unsafe"

func g363Vars() []unsafe.Pointer {
	return []unsafe.Pointer{unsafe.Pointer(&dword_5d4594_2487620), unsafe.Pointer(&dword_5d4594_2487624), unsafe.Pointer(&dword_5d4594_2487628), unsafe.Pointer(&dword_5d4594_2487632), unsafe.Pointer(&dword_5d4594_2487652), unsafe.Pointer(&dword_5d4594_2487656)}
}
func g363Start(p unsafe.Pointer) int {
	return int(nox_xxx_mapGen_InPrefab1_525D20(int32(uintptr(p))))
}
func g363Finish(p unsafe.Pointer) int {
	return int(nox_xxx_mapGen_InPrefab2_5266F0(int32(uintptr(p))))
}
func g363Place(p unsafe.Pointer) int {
	return int(nox_xxx_mapGenPlacePrefabs_526830(int32(uintptr(p))))
}
func g363Read(p, f unsafe.Pointer) int {
	return int(sub_5262F0(int32(uintptr(p)), (*nox_mapgen_prefab_t)(f)))
}
func g363Nearest(f unsafe.Pointer, side int) unsafe.Pointer {
	return intPtr(sub_526550((*nox_mapgen_prefab_t)(f), int32(side)))
}
