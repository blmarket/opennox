package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

var (
	g329DmgCalls    int32
	g329DmgSum      int32
	g329DmgLastType int32
)

var g329DamageCb = server.NewDamage("g329_damage_cb", func(_, _, _ *server.Object, dmg int, typ object.DamageType) int {
	g329DmgCalls++
	g329DmgSum += int32(dmg)
	g329DmgLastType = int32(typ)
	return 0
})

func g329ManaBomb(a1 *server.DurSpell) int32 { return nox_xxx_manaBomb_530F90(a1) }
func g329ManaBombBoom(a1 *server.DurSpell) int32 {
	return nox_xxx_manaBombBoom_5310C0(a1)
}
func g329Sub531290(a1 unsafe.Pointer) int32 { return sub_531290(int32(uintptr(a1))) }
func g329TurnUndeadCreate(a1 unsafe.Pointer) int32 {
	return nox_xxx_spellTurnUndeadCreate_531310((*uint32)(a1))
}
func g329Sub531490(a1 *server.DurSpell) int32 { return sub_531490(a1) }
func g329Sub5314F0(a1 unsafe.Pointer) int32   { return sub_5314F0(int32(uintptr(a1))) }
func g329Sub531560(a1 *server.DurSpell) int32 { return sub_531560(a1) }
func g329PlasmaSmth(a1 unsafe.Pointer) int32 {
	return nox_xxx_plasmaSmth_531580(int32(uintptr(a1)))
}
func g329PlasmaShot(a1 unsafe.Pointer) int32 {
	return nox_xxx_plasmaShot_531600(int32(uintptr(a1)))
}
func g329Sub531920(a1, a2 unsafe.Pointer) {
	sub_531920(int32(uintptr(a1)), int32(uintptr(a2)))
}
func g329CreateMoonglow(a1 *server.DurSpell) int32 {
	return nox_xxx_spellCreateMoonglow_531A00(a1)
}
func g329Sub531AF0(a1 *server.DurSpell) int32 { return sub_531AF0(a1) }

func g329DamageCbPtr() uint32 { return uint32(uintptr(unsafe.Pointer(g329DamageCb))) }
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
