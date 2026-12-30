package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

var g331ColCalls int32

var g331CollideCb = server.NewCollide("g331_collide_cb", func(_, _ *server.Object, _ *types.Pointf) int {
	g331ColCalls++
	return 0
})

func g331OrderUnit(owner *nox_object_t, creature *nox_object_t, orderType int32) {
	nox_xxx_orderUnit_533900(owner, creature, orderType)
}
func g331EnactUnitOrder(src, unit unsafe.Pointer, orderId int32) {
	nox_xxx_enactUnitOrder_5339A0(int32(uintptr(src)), int32(uintptr(unit)), orderId)
}
func g331MobCalcDir(a1 *server.Object, a2 unsafe.Pointer) {
	nox_xxx_mobCalcDir_533CC0(a1, (*float32)(a2))
}
func g331Sub533EB0(a1, a2 unsafe.Pointer) {
	sub_533EB0(int32(uintptr(a1)), int32(uintptr(a2)))
}
func g331Sub537770(a1 *nox_object_t) {
	sub_537770(a1)
}
func g331ProjectileTraceHit(a1 unsafe.Pointer, a2 unsafe.Pointer, a3 *float2) int8 {
	return nox_xxx_projectileTraceHit_537850(int32(uintptr(a1)), (*int32)(a2), a3)
}
func g331SMakeScorch(a1 unsafe.Pointer, a2 int32) {
	nox_xxx_sMakeScorch_537AF0((*float32)(a1), a2)
}

func g331CollideCbPtr() uint32 { return uint32(uintptr(unsafe.Pointer(g331CollideCb))) }
func g331ResetCol()            { g331ColCalls = 0 }
func g331GetColCalls() int32   { return g331ColCalls }
func g331GetWallHit() uint32   { return dword_5d4594_2488620 }
