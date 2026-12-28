package legacy

import (
	"fmt"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var (
	Nox_xxx_useConsume_53EE10      server.UseFunc
	Nox_xxx_useMushroom_53ECE0     server.UseFunc
	Nox_xxx_useCiderConfuse_53EF00 server.UseFunc
	Nox_xxx_useEnchant_53ED60      server.UseFunc
	Nox_xxx_useCast_53ED90         server.UseFunc
	Nox_xxx_usePotion_53EF70       server.UseFunc
)

func init() {
	server.RegisterObjectUse("ConsumeUse", cptr_nox_xxx_useConsume_53EE10, func(obj, obj2 *server.Object) bool {
		return Nox_xxx_useConsume_53EE10(obj, obj2)
	}, unsafe.Sizeof(server.ConsumeUseData{}))
	server.RegisterObjectUse("ConsumeConfuseUse", cptr_nox_xxx_useCiderConfuse_53EF00, func(obj, obj2 *server.Object) bool {
		return Nox_xxx_useCiderConfuse_53EF00(obj, obj2)
	}, unsafe.Sizeof(server.ConsumeUseData{}))
	server.RegisterObjectUse("CastUse", cptr_nox_xxx_useCast_53ED90, func(obj, obj2 *server.Object) bool {
		return Nox_xxx_useCast_53ED90(obj, obj2)
	}, unsafe.Sizeof(server.CastUseData{}))
	server.RegisterObjectUse("EnchantUse", cptr_nox_xxx_useEnchant_53ED60, func(obj, obj2 *server.Object) bool {
		return Nox_xxx_useEnchant_53ED60(obj, obj2)
	}, unsafe.Sizeof(server.EnchantUseData{}))
	server.RegisterObjectUse("MushroomUse", cptr_nox_xxx_useMushroom_53ECE0, func(obj, obj2 *server.Object) bool {
		return Nox_xxx_useMushroom_53ECE0(obj, obj2)
	}, 0)
	server.RegisterObjectUse("PotionUse", cptr_nox_xxx_usePotion_53EF70, func(obj, obj2 *server.Object) bool {
		return Nox_xxx_usePotion_53EF70(obj, obj2)
	}, unsafe.Sizeof(server.PotionUseData{}))

	server.RegisterObjectUseC("FireWandUse", cptr_nox_xxx_useFireWand_53F670, 0)
	server.RegisterObjectUseC("ReadUse", cptr_nox_xxx_useRead_53F7C0, 260)
	server.RegisterObjectUseC("WarpReadUse", cptr_sub_53F830, 260)
	server.RegisterObjectUseC("WandUse", cptr_nox_xxx_useLesserFireballStaff_53F290, 116)
	server.RegisterObjectUseC("WandCastUse", cptr_nox_xxx_useWandCastSpell_53F4F0, 116)
	server.RegisterObjectUseC("SpellRewardUse", cptr_nox_xxx_useSpellReward_53F9E0, unsafe.Sizeof(server.SpellRewardUseData{}))
	server.RegisterObjectUseC("AbilityRewardUse", cptr_nox_xxx_useAbilityReward_53FAE0, unsafe.Sizeof(server.AbilityRewardUseData{}))
	server.RegisterObjectUseC("FieldGuideUse", cptr_sub_53F930, unsafe.Sizeof(server.FieldGuideUseData{}))

	server.RegisterObjectUseParse("WandUse", wrapObjectUseParseC(cptr_sub_536260))
	server.RegisterObjectUseParse("WandCastUse", wrapObjectUseParseC(cptr_sub_5361B0))
}

func wrapObjectUseParseC(ptr unsafe.Pointer) server.ObjectParseFunc {
	return func(objt *server.ObjectType, args []string) error {
		if Nox_call_objectType_parseUse_go(ptr, strings.Join(args, " "), objt.UseData.Ptr) == 0 {
			return fmt.Errorf("cannot parse use data for %q", objt.ID())
		}
		return nil
	}
}

func Nox_call_objectType_parseUse_go(a1 unsafe.Pointer, a2 string, a3 unsafe.Pointer) int {
	cstr := CString(a2)
	defer StrFree(cstr)
	return int(nox_call_objectType_parseUse_go((*[0]byte)(a1), cstr, a3))
}

func nox_xxx_useMushroom_53ECE0(cobj1 *nox_object_t, cobj2 *nox_object_t) int {
	return bool2int(Nox_xxx_useMushroom_53ECE0(asObjectS(cobj1), asObjectS(cobj2)))
}

func nox_xxx_useCiderConfuse_53EF00(cobj1 *nox_object_t, cobj2 *nox_object_t) int {
	return bool2int(Nox_xxx_useCiderConfuse_53EF00(asObjectS(cobj1), asObjectS(cobj2)))
}

func nox_xxx_useEnchant_53ED60(cobj1 *nox_object_t, cobj2 *nox_object_t) int {
	return bool2int(Nox_xxx_useEnchant_53ED60(asObjectS(cobj1), asObjectS(cobj2)))
}

func nox_xxx_useCast_53ED90(cobj1 *nox_object_t, cobj2 *nox_object_t) int {
	return bool2int(Nox_xxx_useCast_53ED90(asObjectS(cobj1), asObjectS(cobj2)))
}

func nox_xxx_useConsume_53EE10(cobj1 *nox_object_t, cobj2 *nox_object_t) int {
	return bool2int(Nox_xxx_useConsume_53EE10(asObjectS(cobj1), asObjectS(cobj2)))
}

func nox_xxx_usePotion_53EF70(cobj1 *nox_object_t, cobj2 *nox_object_t) int {
	return bool2int(Nox_xxx_usePotion_53EF70(asObjectS(cobj1), asObjectS(cobj2)))
}

func Get_nox_xxx_usePotion_53EF70() unsafe.Pointer {
	return cptr_nox_xxx_usePotion_53EF70
}

func Get_nox_xxx_useSpellReward_53F9E0() unsafe.Pointer {
	return cptr_nox_xxx_useSpellReward_53F9E0
}

func Get_nox_xxx_useAbilityReward_53FAE0() unsafe.Pointer {
	return cptr_nox_xxx_useAbilityReward_53FAE0
}

func Get_nox_xxx_useEnchant_53ED60() unsafe.Pointer {
	return cptr_nox_xxx_useEnchant_53ED60
}

func Get_nox_xxx_useCast_53ED90() unsafe.Pointer {
	return cptr_nox_xxx_useCast_53ED90
}

func Get_sub_53F930() unsafe.Pointer {
	return cptr_sub_53F930
}
