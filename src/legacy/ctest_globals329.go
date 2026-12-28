package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

var (
	g329DmgCalls    int32
	g329DmgSum      int32
	g329DmgLastType int32
)

var g329DamageCb = ccall.Register("g329_damage_cb", func(a *ccall.Args) ccall.Ret {
	g329DmgCalls++
	g329DmgSum += a.Int32(3)
	g329DmgLastType = a.Int32(4)
	return ccall.RetVoid()
})

func g329ManaBomb(a1 unsafe.Pointer) int32 { return nox_xxx_manaBomb_530F90((*uint32)(a1)) }
func g329ManaBombBoom(a1 unsafe.Pointer) int32 {
	return nox_xxx_manaBombBoom_5310C0((*int32)(a1))
}
func g329Sub531290(a1 unsafe.Pointer) int32 { return sub_531290(int32(uintptr(a1))) }
func g329TurnUndeadCreate(a1 unsafe.Pointer) int32 {
	return nox_xxx_spellTurnUndeadCreate_531310((*uint32)(a1))
}
func g329Sub531490(a1 unsafe.Pointer) int32 { return sub_531490((*uint32)(a1)) }
func g329Sub5314F0(a1 unsafe.Pointer) int32 { return sub_5314F0(int32(uintptr(a1))) }
func g329Sub531560(a1 unsafe.Pointer) int32 { return sub_531560(int32(uintptr(a1))) }
func g329PlasmaSmth(a1 unsafe.Pointer) int32 {
	return nox_xxx_plasmaSmth_531580(int32(uintptr(a1)))
}
func g329PlasmaShot(a1 unsafe.Pointer) int32 {
	return nox_xxx_plasmaShot_531600(int32(uintptr(a1)))
}
func g329Sub531920(a1, a2 unsafe.Pointer) {
	sub_531920(int32(uintptr(a1)), int32(uintptr(a2)))
}
func g329CreateMoonglow(a1 unsafe.Pointer) int32 {
	return nox_xxx_spellCreateMoonglow_531A00((*uint32)(a1))
}
func g329Sub531AF0(a1 unsafe.Pointer) int32 { return sub_531AF0(int32(uintptr(a1))) }

func g329DamageCbPtr() uint32 { return uint32(uintptr(g329DamageCb)) }
func g329ResetDmg() {
	g329DmgCalls = 0
	g329DmgSum = 0
	g329DmgLastType = 0
}
func g329DmgStats() (int32, int32, int32) {
	return g329DmgCalls, g329DmgSum, g329DmgLastType
}
func g329SetPlasmaTgt(v uint32) { dword_5d4594_2487932 = v }
func g329GetPlasmaTgt() uint32  { return dword_5d4594_2487932 }
