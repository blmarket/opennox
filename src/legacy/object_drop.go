package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

var (
	Nox_objectDropAudEvent_4EE2F0 func(obj, obj2 *server.Object, pos types.Pointf) bool
)

// Canonical permanent descriptors for server.Object.Drop callbacks.
var (
	dropFuncDefault      = server.NewDrop("nox_xxx_dropDefault_4ED290", dropDefaultAdapter)
	dropFuncArmor        = server.NewDrop("nox_xxx_dropArmor_53EB70", dropArmorAdapter)
	dropFuncWeapon       = server.NewDrop("nox_xxx_dropWeapon_53AB10", dropWeaponAdapter)
	dropFuncTreasure     = server.NewDrop("nox_xxx_dropTreasure_4ED710", dropTreasureAdapter)
	dropFuncGlyph        = server.NewDrop("nox_GlyphDrop_4ED500", dropGlyphAdapter)
	dropFuncPotion       = server.NewDrop("sub_4EDDE0", dropPotionAdapter)
	dropFuncTrap         = server.NewDrop("nox_xxx_dropTrap_4ED580", dropTrapAdapter)
	dropFuncFood         = server.NewDrop("nox_xxx_dropFood_4EDE50", dropFoodAdapter)
	dropFuncCrown        = server.NewDrop("nox_xxx_dropCrown_4ED5E0", dropCrownAdapter)
	dropFuncAudEvent     = server.NewDrop("nox_objectDropAudEvent_4EE2F0", dropAudEventAdapter)
	dropFuncAnkhTradable = server.NewDrop("nox_xxx_dropAnkhTradable_4EE370", dropAnkhTradableAdapter)
)

func dropDefaultAdapter(obj, obj2 *server.Object, pos types.Pointf) bool {
	cpos := float2{field_0: pos.X, field_4: pos.Y}
	return nox_xxx_dropDefault_4ED290(asObjectC(obj), asObjectC(obj2), &cpos) != 0
}

func dropArmorAdapter(obj, obj2 *server.Object, pos types.Pointf) bool {
	cpos := float2{field_0: pos.X, field_4: pos.Y}
	return nox_xxx_dropArmor_53EB70(asObjectC(obj), (*uint32)(obj2.CObj()), &cpos) != 0
}

func dropWeaponAdapter(obj, obj2 *server.Object, pos types.Pointf) bool {
	cpos := float2{field_0: pos.X, field_4: pos.Y}
	return nox_xxx_dropWeapon_53AB10(asObjectC(obj), asObjectC(obj2), &cpos) != 0
}

func dropTreasureAdapter(obj, obj2 *server.Object, pos types.Pointf) bool {
	cpos := float2{field_0: pos.X, field_4: pos.Y}
	return nox_xxx_dropTreasure_4ED710(int32(uintptr(obj.CObj())), asObjectC(obj2), &cpos) != 0
}

func dropGlyphAdapter(obj, obj2 *server.Object, pos types.Pointf) bool {
	cpos := float2{field_0: pos.X, field_4: pos.Y}
	return nox_GlyphDrop_4ED500(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())), &cpos) != 0
}

func dropPotionAdapter(obj, obj2 *server.Object, pos types.Pointf) bool {
	cpos := float2{field_0: pos.X, field_4: pos.Y}
	return sub_4EDDE0(asObjectC(obj), asObjectC(obj2), &cpos) != 0
}

func dropTrapAdapter(obj, obj2 *server.Object, pos types.Pointf) bool {
	cpos := float2{field_0: pos.X, field_4: pos.Y}
	return nox_xxx_dropTrap_4ED580(int32(uintptr(obj.CObj())), asObjectC(obj2), &cpos) != 0
}

func dropFoodAdapter(obj, obj2 *server.Object, pos types.Pointf) bool {
	cpos := float2{field_0: pos.X, field_4: pos.Y}
	return nox_xxx_dropFood_4EDE50(asObjectC(obj), int32(uintptr(obj2.CObj())), &cpos) != 0
}

func dropCrownAdapter(obj, obj2 *server.Object, pos types.Pointf) bool {
	cpos := float2{field_0: pos.X, field_4: pos.Y}
	return nox_xxx_dropCrown_4ED5E0(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())), &cpos) != 0
}

func dropAudEventAdapter(obj, obj2 *server.Object, pos types.Pointf) bool {
	return Nox_objectDropAudEvent_4EE2F0(obj, obj2, pos)
}

func dropAnkhTradableAdapter(obj, obj2 *server.Object, pos types.Pointf) bool {
	cpos := float2{field_0: pos.X, field_4: pos.Y}
	return nox_xxx_dropAnkhTradable_4EE370(asObjectC(obj), asObjectC(obj2), &cpos) != 0
}

func init() {
	server.RegisterObjectDrop("DefaultDrop", dropFuncDefault)
	server.RegisterObjectDrop("ArmorDrop", dropFuncArmor)
	server.RegisterObjectDrop("WeaponDrop", dropFuncWeapon)
	server.RegisterObjectDrop("TreasureDrop", dropFuncTreasure)
	server.RegisterObjectDrop("GlyphDrop", dropFuncGlyph)
	server.RegisterObjectDrop("PotionDrop", dropFuncPotion)
	server.RegisterObjectDrop("TrapDrop", dropFuncTrap)
	server.RegisterObjectDrop("FoodDrop", dropFuncFood)
	server.RegisterObjectDrop("CrownDrop", dropFuncCrown)
	server.RegisterObjectDrop("AudEventDrop", dropFuncAudEvent)
	server.RegisterObjectDrop("AnkhTradableDrop", dropFuncAnkhTradable)
}

func Nox_xxx_dropDefault_4ED290(obj1 *server.Object, obj2 *server.Object, a3 *types.Pointf) int {
	return int(nox_xxx_dropDefault_4ED290(asObjectC(obj1), asObjectC(obj2), (*float2)(unsafe.Pointer(a3))))
}
