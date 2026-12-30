package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/ccall"
	"github.com/opennox/opennox/v1/server"
)

var (
	g330MeleeCalls int32
	g330MeleeRet   int32 = 1
)

var g330MeleeCb = ccall.Register("g330_melee_cb", func(a *ccall.Args) ccall.Ret {
	g330MeleeCalls++
	return ccall.RetInt(int(g330MeleeRet))
})

func g330CallingMeleeAttack(a1, a2 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_TODOsomeCallingMeleeAttack_531B40(int32(uintptr(a1)), int32(uintptr(a2))))
}
func g330MonsterAction(a1, a2 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_monsterAction_531C60(int32(uintptr(a1)), int32(uintptr(a2))))
}
func g330MobActionFightStart(a1 unsafe.Pointer) int32 {
	return nox_xxx_mobActionFightStart_531E20(uint32(uintptr(a1)))
}
func g330MobActionFight(a1 unsafe.Pointer) int8 {
	return nox_xxx_mobActionFight_531EC0(int32(uintptr(a1)))
}
func g330MobActionMelee1(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_mobActionMelee1_532130(int32(uintptr(a1))))
}
func g330Sub532390(a1 unsafe.Pointer, a2 *server.Object) {
	sub_532390(int32(uintptr(a1)), a2)
}
func g330MobActionMeleeAtt(a1 unsafe.Pointer) int8 {
	return nox_xxx_mobActionMeleeAtt_532440(int32(uintptr(a1)))
}
func g330Sub532540(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_532540(int32(uintptr(a1))))
}
func g330MobActionMissileAtt(a1 unsafe.Pointer) int8 {
	return nox_xxx_mobActionMissileAtt_532610(int32(uintptr(a1)))
}

func g330MeleeCbPtr() uint32      { return uint32(uintptr(g330MeleeCb)) }
func g330SetMeleeRet(r int32)     { g330MeleeRet = r }
func g330GetMeleeCalls() int32    { return g330MeleeCalls }
func g330ResetMeleeCalls()        { g330MeleeCalls = 0 }
func g330SetRadius(r float32)     { dword_587000_261388 = math.Float32bits(r) }
func g330GetRadius() float32      { return math.Float32frombits(dword_587000_261388) }
func g330GetFound532390() uint32  { return dword_5d4594_2487948 }
func g330SetFound532390(v uint32) { dword_5d4594_2487948 = v }
