package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// GoldenVars maps original Nox 1.2b global addresses to OpenNox Go
// variables that replaced parts of the memmap blobs. Differential tests
// bind these addresses so the same fixture reaches both implementations.
// Only tests read it; it adds no work at run time. Each area registers
// its variables in its own golden_vars_*.go file.
var goldenVars = map[uint32]goldenVar{}

type goldenVar struct {
	ptr  unsafe.Pointer
	size uintptr
}

func registerGoldenVar[T any](addr uint32, p *T) {
	goldenVars[addr] = goldenVar{unsafe.Pointer(p), unsafe.Sizeof(*p)}
}

// GoldenVar returns OpenNox storage for an original global, or nil.
func GoldenVar(addr uint32) (unsafe.Pointer, uintptr) {
	v := goldenVars[addr]
	return v.ptr, v.size
}

// GoldenVarAddrs lists every registered original address.
func GoldenVarAddrs() []uint32 {
	out := make([]uint32, 0, len(goldenVars))
	for a := range goldenVars {
		out = append(out, a)
	}
	return out
}

// Thin wrappers for golden differential tests (zero production overhead).
func GoldenCircleCollide_550D00(a1, a2 *server.Object) {
	nox_xxx_collisionCheckCircleCircle_550D00(int32(uintptr(unsafe.Pointer(a1))), int32(uintptr(unsafe.Pointer(a2))))
}

func GoldenNPCEquipWeapon_53A2C0(npc, item *server.Object) int32 {
	return nox_xxx_NPCEquipWeapon_53A2C0(int32(uintptr(unsafe.Pointer(npc))), asObjectC(item))
}

func GoldenNPCUnequipWeapon_53A030(npc, item *server.Object) int32 {
	return nox_xxx_equipWeaponNPC_53A030(int32(uintptr(unsafe.Pointer(npc))), int32(uintptr(unsafe.Pointer(item))))
}

func GoldenNPCEquipArmor_53E520(npc, item *server.Object) int32 {
	return nox_xxx_NPCEquipArmor_53E520(int32(uintptr(unsafe.Pointer(npc))), (*uint32)(unsafe.Pointer(item)))
}

func GoldenNPCUnequipArmor_53E3A0(npc, item *server.Object) int32 {
	return sub_53E3A0(int32(uintptr(unsafe.Pointer(npc))), asObjectC(item))
}

func GoldenRechargeItem_53C520(item *server.Object, amt int32) int32 {
	return nox_xxx_rechargeItem_53C520(item, amt)
}

func GoldenInventoryCountObjects_4E7D30(holder *server.Object, typ int32) int32 {
	return nox_xxx_inventoryCountObjects_4E7D30(holder, typ)
}

func GoldenDamageDefaultProc_4E0B30(a1, a2, a3 *server.Object, dmg, dtyp int32) int32 {
	return nox_xxx_damageDefaultProc_4E0B30(
		int32(uintptr(unsafe.Pointer(a1))),
		int32(uintptr(unsafe.Pointer(a2))),
		int32(uintptr(unsafe.Pointer(a3))),
		dmg, dtyp,
	)
}

func GoldenUnitHPSetMax_4EE6F0(u *server.Object) {
	nox_xxx_unitHPsetOnMax_4EE6F0(int32(uintptr(unsafe.Pointer(u))))
}

func GoldenPlayerManaSub_4EEBF0(u *server.Object, amt int32) {
	nox_xxx_playerManaSub_4EEBF0(int32(uintptr(unsafe.Pointer(u))), amt)
}

func GoldenPlayerManaRefresh_4EECF0(u *server.Object) {
	nox_xxx_playerManaRefresh_4EECF0(int32(uintptr(unsafe.Pointer(u))))
}

func GoldenTestUnitBuffs_4FF350(u *server.Object, buff int8) int32 {
	return nox_xxx_testUnitBuffs_4FF350(asObjectC(u), buff)
}

func GoldenMobActionGet_50A020(u *server.Object) int32 {
	return nox_xxx_mobActionGet_50A020(u)
}

func GoldenMobActionScheduled_50A090(u *server.Object, act int32) int32 {
	return nox_xxx_monsterIsActionScheduled_50A090(u, act)
}

func GoldenMobPushAction_50A260(u *server.Object, act int32) unsafe.Pointer {
	return nox_xxx_monsterPushAction_50A260_impl(asObjectC(u), int(act), nil, 0)
}

func GoldenMobPopAction_50A160(u *server.Object) int {
	return nox_xxx_monsterPopAction_50A160(asObjectC(u))
}

func GoldenMobClearActionStack_50A3A0(u *server.Object) {
	nox_xxx_monsterClearActionStack_50A3A0(asObjectC(u))
}

func GoldenDoorUpdate_548B60() {
	sub_548B60()
}

func GoldenChangeScore_4D8E90(u *server.Object, d int32) {
	nox_xxx_changeScore_4D8E90(int32(uintptr(unsafe.Pointer(u))), d)
}

func GoldenSubLessons_4D8EC0(u *server.Object, d int32) {
	nox_xxx_playerSubLessons_4D8EC0(int32(uintptr(unsafe.Pointer(u))), d)
}

func GoldenHasTeam_419130(t *server.ObjectTeam) int32 {
	return nox_xxx_servObjectHasTeam_419130(t)
}

func GoldenCompareTeams_419150(a, b *server.ObjectTeam) int32 {
	return nox_xxx_servCompareTeams_419150(a, b)
}

func init() {
	registerGoldenVar(0x5D4594+2488604, &dword_5d4594_2488604) // collide/update list head
	registerGoldenVar(0x5D4594+2488608, &dword_5d4594_2488608) // collide/update list tail
	registerGoldenVar(0x5D4594+2491552, &dword_5d4594_2491552) // active doors list head
	registerGoldenVar(0x5D4594+2386576, &dword_5d4594_2386576) // decay timer list head
}
