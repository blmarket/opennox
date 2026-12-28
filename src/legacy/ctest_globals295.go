package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

var (
	c295_hit_count int32
	c295_last_arg  int32
	c295_hit_cb    = ccall.Register("c295_hit_cb", func(a *ccall.Args) ccall.Ret {
		c295_hit_count++
		c295_last_arg = int32(a.Uint32(1))
		return ccall.RetVoid()
	})
)

func ctest_nox_xxx_updateSentryGlobe_510E60(a1 int32) int32 {
	return nox_xxx_updateSentryGlobe_510E60(a1)
}

func ctest_nox_xxx_monsterWalkTo_514110(obj unsafe.Pointer, x, y float32) {
	nox_xxx_monsterWalkTo_514110((*nox_object_t)(obj), x, y)
}

func ctest_nox_xxx_monsterGoPatrol_515680(obj, pt unsafe.Pointer) {
	nox_xxx_monsterGoPatrol_515680((*nox_object_t)(obj), pt)
}

func ctest_sub_516D00(obj unsafe.Pointer) uint32 {
	return sub_516D00((*nox_object_t)(obj))
}

func ctest_sub_5180B0(a1, a2 int32) {
	sub_5180B0(a1, a2)
}

func ctest_nox_xxx_netSpriteUpdate_518AE0(a1, a2 int32, a3 *uint32) int32 {
	return nox_xxx_netSpriteUpdate_518AE0(a1, a2, a3)
}

func ctest_nox_xxx_netPlayerObjSend_518C30(a1, a2 unsafe.Pointer, a3, a4 int32) int32 {
	return nox_xxx_netPlayerObjSend_518C30((*nox_object_t)(a1), (*nox_object_t)(a2), a3, a4)
}

func ctest_nox_xxx_spawnHecubahQuest_51A5A0(pos unsafe.Pointer) {
	nox_xxx_spawnHecubahQuest_51A5A0((*int32)(pos))
}

func ctest_nox_xxx_spawnNecroQuest_51A7A0(pos unsafe.Pointer) {
	nox_xxx_spawnNecroQuest_51A7A0((*int32)(pos))
}

func ctest_nox_xxx_updateFallLogic_51B870(obj unsafe.Pointer) {
	nox_xxx_updateFallLogic_51B870((*nox_object_t)(obj))
}

func ctest_sub_51D3F0(a1, a2 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_51D3F0((*float2)(a1), (*float2)(a2)))
}

func ctest_sub_51D5E0(a1 *float32) unsafe.Pointer {
	return unsafe.Pointer(sub_51D5E0(a1))
}

func ctestvar295_2386564() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_2386564), 4
}

func ctest295_cbAddr() uint32 { return uint32(uintptr(c295_hit_cb)) }
func ctest295_resetHits() {
	c295_hit_count = 0
	c295_last_arg = 0
}
func ctest295_getHits() int32    { return c295_hit_count }
func ctest295_getLastArg() int32 { return c295_last_arg }
