package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

var (
	g342DmgCallsVal int32
	g342DmgLastVal  int32
	g342DmgTypeVal  int32
	g342DmgCb       = server.NewDamage("g342_dmg_cb", func(_, _, _ *server.Object, dmg int, typ object.DamageType) int {
		g342DmgCallsVal++
		g342DmgLastVal = int32(dmg)
		g342DmgTypeVal = int32(typ)
		return 1
	})
)

func g342DmgCbPtr() uint32 { return uint32(uintptr(unsafe.Pointer(g342DmgCb))) }
func g342DmgCalls() int32  { return g342DmgCallsVal }
func g342DmgLast() int32   { return g342DmgLastVal }
func g342DmgType() int32   { return g342DmgTypeVal }
func g342ResetDmg()        { g342DmgCallsVal = 0; g342DmgLastVal = 0; g342DmgTypeVal = 0 }

func g342CollidePixie(a1, a2, a3 unsafe.Pointer) {
	nox_xxx_collidePixie_4EA080(int32(uintptr(a1)), int32(uintptr(a2)), (*float32)(a3))
}
func g342CollideWebbing(a1, a2 unsafe.Pointer) {
	nox_xxx_collideWebbing_4EA380(int32(uintptr(a1)), int32(uintptr(a2)))
}
func g342Sub4EA400(a1, a2 unsafe.Pointer) {
	sub_4EA400(int32(uintptr(a1)), int32(uintptr(a2)))
}
func g342PickupFlagCtf(a1, a2 unsafe.Pointer) {
	nox_xxx_pickupFlagCtf_4EA490(int32(uintptr(a1)), int32(uintptr(a2)))
}
func g342Sub4EA7A0(a1 *nox_object_t) int32 {
	return sub_4EA7A0(a1)
}
func g342Sub4EA800(a1, a2 unsafe.Pointer) int16 {
	return sub_4EA800(int32(uintptr(a1)), int32(uintptr(a2)))
}
func g342CollideSpellPedestal(a1 *server.Object, a2 *nox_object_t) int32 {
	return nox_xxx_collideSpellPedestal_4EAD20(a1, a2)
}
func g342CollideChakram(a1, a2, a3 unsafe.Pointer) {
	nox_xxx_collideChakram_4EAF00(int32(uintptr(a1)), int32(uintptr(a2)), (*float32)(a3))
}
func g342Sub4EB3E0(a1 unsafe.Pointer) {
	sub_4EB3E0(int32(uintptr(a1)))
}
