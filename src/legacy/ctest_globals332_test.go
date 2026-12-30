package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

var (
	g332DmgCalls int32
	g332DmgSum   int32
	g332DamageCb = server.NewDamage("g332_damage_cb", func(_, _, _ *server.Object, dmg int, _ object.DamageType) int {
		g332DmgCalls++
		g332DmgSum += int32(dmg)
		return 0
	})
)

func g332PlayerTraceAttack(a1, a2 unsafe.Pointer) int32 {
	return nox_xxx_playerTraceAttack_538330(int32(uintptr(a1)), int32(uintptr(a2)))
}
func g332Sub538510(a1, a2 unsafe.Pointer) {
	sub_538510(int32(uintptr(a1)), int32(uintptr(a2)))
}
func g332Sub5386A0(a3, a2 unsafe.Pointer) {
	sub_5386A0(int32(uintptr(a3)), int32(uintptr(a2)))
}
func g332WarcryStun(a1, a2 unsafe.Pointer) int16 {
	return nox_xxx_warcryStunMonsters_539B90(int32(uintptr(a1)), int32(uintptr(a2)))
}
func g332ShootBow1(a1, a2 unsafe.Pointer) int32 {
	return nox_xxx_shootBowCrossbow1_539BD0(int32(uintptr(a1)), int32(uintptr(a2)))
}
func g332ShootBow2(a1, a2, a3 unsafe.Pointer, a4 uintptr) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_shootBowCrossbow2_539D80(int32(uintptr(a1)), int32(uintptr(a2)), int32(uintptr(a3)), (*int8)(unsafe.Pointer(a4))))
}
func g332Sub539FB0(a1 unsafe.Pointer) int32 {
	return sub_539FB0((*uint32)(a1))
}
func g332TryReloadQuiver(a1 unsafe.Pointer) int32 {
	return nox_xxx_playerTryReloadQuiver_539FF0((*uint32)(a1))
}

func g332DamageCbPtr() uint32 { return uint32(uintptr(unsafe.Pointer(g332DamageCb))) }
func g332ResetDmg()           { g332DmgCalls = 0; g332DmgSum = 0 }
func g332DmgStats() (int32, int32) {
	return g332DmgCalls, g332DmgSum
}
func g332SetTraceGlobals(dist float32, hit, tgt uint32) {
	dword_5d4594_2488652 = math.Float32bits(dist)
	dword_5d4594_2488656 = hit
	dword_5d4594_2488660 = tgt
}
func g332GetTraceGlobals() (float32, uint32, uint32) {
	return math.Float32frombits(dword_5d4594_2488652), dword_5d4594_2488656, dword_5d4594_2488660
}
