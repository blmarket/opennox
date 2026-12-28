package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

var (
	g341DmgCallsVal int32
	g341DmgLastVal  int32
	g341DmgTypeVal  int32
	g341DmgCb       = ccall.Register("g341_dmg_cb", func(a *ccall.Args) ccall.Ret {
		g341DmgCallsVal++
		g341DmgLastVal = a.Int32(3)
		g341DmgTypeVal = a.Int32(4)
		return ccall.RetVoid()
	})
	g341ChestCallsVal int32
	g341ChestCb       = ccall.Register("g341_chest_cb", func(a *ccall.Args) ccall.Ret {
		g341ChestCallsVal++
		return ccall.RetVoid()
	})
)

func g341DmgCbPtr() uint32   { return uint32(uintptr(g341DmgCb)) }
func g341DmgCalls() int32    { return g341DmgCallsVal }
func g341DmgLast() int32     { return g341DmgLastVal }
func g341DmgType() int32     { return g341DmgTypeVal }
func g341ResetDmg()          { g341DmgCallsVal = 0; g341DmgLastVal = 0; g341DmgTypeVal = 0 }
func g341ChestCbPtr() uint32 { return uint32(uintptr(g341ChestCb)) }
func g341ChestCalls() int32  { return g341ChestCallsVal }
func g341ResetChest()        { g341ChestCallsVal = 0 }

func g341CollideExit(a1, a2 unsafe.Pointer, a3 int32) {
	nox_xxx_collideExit_4E9090(int32(uintptr(a1)), int32(uintptr(a2)), a3)
}
func g341CollideManadrain(a1, a2 unsafe.Pointer) {
	nox_xxx_collideManadrain_4E9490(int32(uintptr(a1)), int32(uintptr(a2)))
}
func g341SpellFlyCollide(a1, a2, a3 unsafe.Pointer) {
	nox_xxx_spellFlyCollide_4E9500(int32(uintptr(a1)), int32(uintptr(a2)), (*float32)(a3))
}
func g341CollideBomb(a1, a2 unsafe.Pointer) {
	nox_xxx_collideBomb_4E96F0(int32(uintptr(a1)), int32(uintptr(a2)))
}
func g341CollideBoom(a1, a2, a3 unsafe.Pointer) {
	nox_xxx_collideBoom_4E9770(int32(uintptr(a1)), int32(uintptr(a2)), (*float32)(a3))
}
func g341FireballCollide(a1, a2 unsafe.Pointer) {
	nox_xxx_fireballCollide_4E9AC0(int32(uintptr(a1)), int32(uintptr(a2)))
}
func g341CollideChest(a1, a2 unsafe.Pointer) {
	nox_xxx_collideChest_4E9C40((*uint32)(a1), int32(uintptr(a2)))
}
func g341CollideSulphurShot(a1, a2, a3 unsafe.Pointer) {
	nox_xxx_collideSulphurShot_4E9E50(int32(uintptr(a1)), int32(uintptr(a2)), int32(uintptr(a3)))
}
