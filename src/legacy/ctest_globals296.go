package legacy

import "unsafe"

func ctest_nox_xxx_wallMath_427F30(a1, a2 unsafe.Pointer) int32 {
	return int32(nox_xxx_wallMath_427F30((*int2)(a1), (*int32)(a2)))
}
func ctest_sub_428220(a1, a2 unsafe.Pointer) int32 {
	return int32(sub_428220((*float2)(a1), (*float4)(a2)))
}
func ctest_nox_shape_box_calc(s unsafe.Pointer) {
	nox_shape_box_calc((*nox_shape)(s))
}
func ctest_sub_4282F0(a1, a2 int32, a3 uint32) unsafe.Pointer {
	return sub_4282F0(int32(a1), int32(a2), uint32(a3))
}
func ctest_nox_server_mapRWPolygons_428CD0(a1 int32) int32 {
	return int32(nox_server_mapRWPolygons_428CD0(int32(a1)))
}
func ctest_sub_429450(a1, a2 unsafe.Pointer) {
	sub_429450((*uint8)(a1), (*uint32)(a2))
}
func ctest_nox_xxx_wall_4296E0(a1, a2 unsafe.Pointer) {
	nox_xxx_wall_4296E0((*uint8)(a1), (*uint32)(a2))
}
func ctest_sub_429A00(a1, a2 unsafe.Pointer) {
	sub_429A00((*uint8)(a1), (*uint32)(a2))
}
func ctest_sub_42AAA0(a1 unsafe.Pointer) float64 {
	return float64(sub_42AAA0((*int32)(a1)))
}
func ctest_sub_42ABF0(a1, a2, a3 int32) {
	var dst []byte
	if a2 > 0 {
		dst = unsafe.Slice((*byte)(intPtr(int32(a1))), a2)
	}
	sub_42ABF0(dst, int32(a3))
}
func ctest_nox_server_mapRWWindowWalls_4292C0(a1 unsafe.Pointer) int32 {
	return int32(nox_server_mapRWWindowWalls_4292C0((*uint32)(a1)))
}
func ctest_nox_server_mapRWDestructableWalls_429530(a1 unsafe.Pointer) int32 {
	return int32(nox_server_mapRWDestructableWalls_429530((*uint32)(a1)))
}
func ctest_nox_server_mapRWSecretWalls_4297C0(a1 unsafe.Pointer) int32 {
	return int32(nox_server_mapRWSecretWalls_4297C0((*uint32)(a1)))
}

func ctestvar_dword_5d4594_741648() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_741648), 4
}
func ctestvar_dword_5d4594_741652() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_741652), 4
}
