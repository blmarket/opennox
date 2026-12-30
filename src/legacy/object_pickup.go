package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/server"
)

var (
	Nox_xxx_pickupDefault_4F31E0         func(who, it *server.Object, a3, a4 int) bool
	Nox_objectPickupAudEvent_4F3D50      func(who, it *server.Object, a3, a4 int) bool
	Nox_xxx_pickupPotion_4F37D0          func(who, it *server.Object, a3, a4 int) bool
	Nox_xxx_playerClassCanUseItem_57B3D0 func(item *server.Object, cl player.Class) bool
	Sub_57B370                           func(cl object.Class, sub object.SubClass, typ int) byte
)

// Canonical permanent descriptors for server.Object.Pickup callbacks.
var (
	pickupFuncDefault      = server.NewPickup("nox_xxx_pickupDefault_4F31E0", pickupDefaultAdapter)
	pickupFuncFood         = server.NewPickup("nox_xxx_pickupFood_4F3350", pickupFoodAdapter)
	pickupFuncUse          = server.NewPickup("nox_xxx_pickupUse_4F34D0", pickupUseAdapter)
	pickupFuncArmor        = server.NewPickup("nox_xxx_pickupArmor_53E7F0", pickupArmorAdapter)
	pickupFuncWeapon       = server.NewPickup("sub_53A720", pickupWeaponAdapter)
	pickupFuncOblivion     = server.NewPickup("nox_xxx_sendMsgOblivionPickup_53A9C0", pickupOblivionAdapter)
	pickupFuncTreasure     = server.NewPickup("nox_xxx_pickupTreasure_4F3580", pickupTreasureAdapter)
	pickupFuncTrap         = server.NewPickup("nox_xxx_pickupTrap_4F3510", pickupTrapAdapter)
	pickupFuncPotion       = server.NewPickup("nox_xxx_pickupPotion_4F37D0", pickupPotionAdapter)
	pickupFuncGold         = server.NewPickup("nox_xxx_pickupGold_4F3A60_obj_pickup", pickupGoldAdapter)
	pickupFuncAmmo         = server.NewPickup("nox_xxx_pickupAmmo_4F3B00", pickupAmmoAdapter)
	pickupFuncSpellBook    = server.NewPickup("nox_xxx_pickupSpellbook_4F3C60", pickupSpellBookAdapter)
	pickupFuncAbilityBook  = server.NewPickup("nox_xxx_pickupAbilitybook_4F3CE0", pickupAbilityBookAdapter)
	pickupFuncCrown        = server.NewPickup("sub_4F3400", pickupCrownAdapter)
	pickupFuncAudEvent     = server.NewPickup("nox_objectPickupAudEvent_4F3D50", pickupAudEventAdapter)
	pickupFuncAnkhTradable = server.NewPickup("sub_4F3DD0", pickupAnkhTradableAdapter)
)

func pickupDefaultAdapter(who, it *server.Object, a3, a4 int) bool {
	return Nox_xxx_pickupDefault_4F31E0(who, it, a3, a4)
}

func pickupFoodAdapter(who, it *server.Object, a3, _ int) bool {
	return nox_xxx_pickupFood_4F3350(int32(uintptr(who.CObj())), int32(uintptr(it.CObj())), int32(a3)) != 0
}

func pickupUseAdapter(who, it *server.Object, a3, _ int) bool {
	return nox_xxx_pickupUse_4F34D0(int32(uintptr(who.CObj())), int32(uintptr(it.CObj())), int32(a3)) != 0
}

func pickupArmorAdapter(who, it *server.Object, a3, a4 int) bool {
	return nox_xxx_pickupArmor_53E7F0(int32(uintptr(who.CObj())), int32(uintptr(it.CObj())), int32(a3), int32(a4)) != 0
}

func pickupWeaponAdapter(who, it *server.Object, a3, a4 int) bool {
	return sub_53A720(int32(uintptr(who.CObj())), asObjectC(it), int32(a3), int32(a4)) != 0
}

func pickupOblivionAdapter(who, it *server.Object, a3, a4 int) bool {
	return nox_xxx_sendMsgOblivionPickup_53A9C0(int32(uintptr(who.CObj())), asObjectC(it), int32(a3), int32(a4)) != 0
}

func pickupTreasureAdapter(who, it *server.Object, a3, _ int) bool {
	return nox_xxx_pickupTreasure_4F3580(int32(uintptr(who.CObj())), asObjectC(it), int32(a3)) != 0
}

func pickupTrapAdapter(who, it *server.Object, a3, _ int) bool {
	return nox_xxx_pickupTrap_4F3510(int32(uintptr(who.CObj())), asObjectC(it), int32(a3)) != 0
}

func pickupPotionAdapter(who, it *server.Object, a3, a4 int) bool {
	return Nox_xxx_pickupPotion_4F37D0(who, it, a3, a4)
}

func pickupGoldAdapter(who, it *server.Object, a3, _ int) bool {
	return nox_xxx_pickupGold_4F3A60_obj_pickup(int32(uintptr(who.CObj())), int32(uintptr(it.CObj())), int32(a3)) != 0
}

func pickupAmmoAdapter(who, it *server.Object, a3, a4 int) bool {
	return nox_xxx_pickupAmmo_4F3B00(int32(uintptr(who.CObj())), asObjectC(it), int32(a3), int32(a4)) != 0
}

func pickupSpellBookAdapter(who, it *server.Object, a3, _ int) bool {
	return nox_xxx_pickupSpellbook_4F3C60(int32(uintptr(who.CObj())), int32(uintptr(it.CObj())), int32(a3)) != 0
}

func pickupAbilityBookAdapter(who, it *server.Object, a3, _ int) bool {
	return nox_xxx_pickupAbilitybook_4F3CE0(int32(uintptr(who.CObj())), int32(uintptr(it.CObj())), int32(a3)) != 0
}

func pickupCrownAdapter(who, it *server.Object, a3, _ int) bool {
	return sub_4F3400(int32(uintptr(who.CObj())), int32(uintptr(it.CObj())), int32(a3)) != 0
}

func pickupAudEventAdapter(who, it *server.Object, a3, a4 int) bool {
	return Nox_objectPickupAudEvent_4F3D50(who, it, a3, a4)
}

func pickupAnkhTradableAdapter(who, it *server.Object, _, _ int) bool {
	return sub_4F3DD0(int32(uintptr(who.CObj())), asObjectC(it)) != 0
}

func init() {
	server.RegisterObjectPickup("DefaultPickup", pickupFuncDefault)
	server.RegisterObjectPickup("FoodPickup", pickupFuncFood)
	server.RegisterObjectPickup("UsePickup", pickupFuncUse)
	server.RegisterObjectPickup("ArmorPickup", pickupFuncArmor)
	server.RegisterObjectPickup("WeaponPickup", pickupFuncWeapon)
	server.RegisterObjectPickup("OblivionPickup", pickupFuncOblivion)
	server.RegisterObjectPickup("TreasurePickup", pickupFuncTreasure)
	server.RegisterObjectPickup("TrapPickup", pickupFuncTrap)
	server.RegisterObjectPickup("PotionPickup", pickupFuncPotion)
	server.RegisterObjectPickup("GoldPickup", pickupFuncGold)
	server.RegisterObjectPickup("AmmoPickup", pickupFuncAmmo)
	server.RegisterObjectPickup("SpellBookPickup", pickupFuncSpellBook)
	server.RegisterObjectPickup("AbilityBookPickup", pickupFuncAbilityBook)
	server.RegisterObjectPickup("CrownPickup", pickupFuncCrown)
	server.RegisterObjectPickup("AudEventPickup", pickupFuncAudEvent)
	server.RegisterObjectPickup("AnkhTradablePickup", pickupFuncAnkhTradable)
}

func nox_xxx_pickupDefault_4F31E0(cobj1 *nox_object_t, cobj2 *nox_object_t, a3 int) int {
	return bool2int(Nox_xxx_pickupDefault_4F31E0(asObjectS(cobj1), asObjectS(cobj2), a3, 0))
}

func sub_57B370(cl, sub, typ int32) byte {
	return Sub_57B370(object.Class(cl), object.SubClass(sub), int(typ))
}

func sub_419E10(u *nox_object_t, a2 int32) {
	GetServer().S().Players.SetXxx(asObjectS(u), a2)
}

func sub_419E60(u *nox_object_t) int {
	return bool2int(GetServer().S().Players.CheckXxx(asObjectS(u)))
}

func sub_419EA0() int {
	return bool2int(GetServer().S().Players.AnyXxx())
}

func nox_xxx_playerClassCanUseItem_57B3D0(item *nox_object_t, cl int8) int {
	return bool2int(Nox_xxx_playerClassCanUseItem_57B3D0(asObjectS(item), player.Class(cl)))
}
