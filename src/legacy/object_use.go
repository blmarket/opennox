package legacy

import (
	"fmt"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var (
	Nox_xxx_useConsume_53EE10      func(obj, obj2 *server.Object) bool
	Nox_xxx_useMushroom_53ECE0     func(obj, obj2 *server.Object) bool
	Nox_xxx_useCiderConfuse_53EF00 func(obj, obj2 *server.Object) bool
	Nox_xxx_useEnchant_53ED60      func(obj, obj2 *server.Object) bool
	Nox_xxx_useCast_53ED90         func(obj, obj2 *server.Object) bool
	Nox_xxx_usePotion_53EF70       func(obj, obj2 *server.Object) bool
)

// Canonical permanent descriptors for server.Object.Use callbacks.
var (
	useFuncConsume        = server.NewUse("nox_xxx_useConsume_53EE10", useConsumeAdapter)
	useFuncConsumeConfuse = server.NewUse("nox_xxx_useCiderConfuse_53EF00", useConsumeConfuseAdapter)
	useFuncCast           = server.NewUse("nox_xxx_useCast_53ED90", useCastAdapter)
	useFuncEnchant        = server.NewUse("nox_xxx_useEnchant_53ED60", useEnchantAdapter)
	useFuncMushroom       = server.NewUse("nox_xxx_useMushroom_53ECE0", useMushroomAdapter)
	useFuncPotion         = server.NewUse("nox_xxx_usePotion_53EF70", usePotionAdapter)
	useFuncFireWand       = server.NewUse("nox_xxx_useFireWand_53F670", useFireWandAdapter)
	useFuncRead           = server.NewUse("nox_xxx_useRead_53F7C0", useReadAdapter)
	useFuncWarpRead       = server.NewUse("sub_53F830", useWarpReadAdapter)
	useFuncWand           = server.NewUse("nox_xxx_useLesserFireballStaff_53F290", useWandAdapter)
	useFuncWandCast       = server.NewUse("nox_xxx_useWandCastSpell_53F4F0", useWandCastAdapter)
	useFuncSpellReward    = server.NewUse("nox_xxx_useSpellReward_53F9E0", useSpellRewardAdapter)
	useFuncAbilityReward  = server.NewUse("nox_xxx_useAbilityReward_53FAE0", useAbilityRewardAdapter)
	useFuncFieldGuide     = server.NewUse("sub_53F930", useFieldGuideAdapter)
)

func useConsumeAdapter(obj, obj2 *server.Object) bool {
	return Nox_xxx_useConsume_53EE10(obj, obj2)
}

func useConsumeConfuseAdapter(obj, obj2 *server.Object) bool {
	return Nox_xxx_useCiderConfuse_53EF00(obj, obj2)
}

func useCastAdapter(obj, obj2 *server.Object) bool {
	return Nox_xxx_useCast_53ED90(obj, obj2)
}

func useEnchantAdapter(obj, obj2 *server.Object) bool {
	return Nox_xxx_useEnchant_53ED60(obj, obj2)
}

func useMushroomAdapter(obj, obj2 *server.Object) bool {
	return Nox_xxx_useMushroom_53ECE0(obj, obj2)
}

func usePotionAdapter(obj, obj2 *server.Object) bool {
	return Nox_xxx_usePotion_53EF70(obj, obj2)
}

func useFireWandAdapter(obj, obj2 *server.Object) bool {
	return nox_xxx_useFireWand_53F670(int32(uintptr(obj.CObj())), obj2) != 0
}

func useReadAdapter(obj, obj2 *server.Object) bool {
	return nox_xxx_useRead_53F7C0(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj()))) != 0
}

func useWarpReadAdapter(obj, obj2 *server.Object) bool {
	return sub_53F830(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj()))) != 0
}

func useWandAdapter(obj, obj2 *server.Object) bool {
	return nox_xxx_useLesserFireballStaff_53F290(int32(uintptr(obj.CObj())), (*uint32)(obj2.CObj())) != 0
}

func useWandCastAdapter(obj, obj2 *server.Object) bool {
	return nox_xxx_useWandCastSpell_53F4F0(int32(uintptr(obj.CObj())), (*uint32)(obj2.CObj())) != 0
}

func useSpellRewardAdapter(obj, obj2 *server.Object) bool {
	return nox_xxx_useSpellReward_53F9E0(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj()))) != 0
}

func useAbilityRewardAdapter(obj, obj2 *server.Object) bool {
	return nox_xxx_useAbilityReward_53FAE0(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj()))) != 0
}

func useFieldGuideAdapter(obj, obj2 *server.Object) bool {
	return sub_53F930(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj()))) != 0
}

func init() {
	server.RegisterObjectUse("ConsumeUse", useFuncConsume, unsafe.Sizeof(server.ConsumeUseData{}))
	server.RegisterObjectUse("ConsumeConfuseUse", useFuncConsumeConfuse, unsafe.Sizeof(server.ConsumeUseData{}))
	server.RegisterObjectUse("CastUse", useFuncCast, unsafe.Sizeof(server.CastUseData{}))
	server.RegisterObjectUse("EnchantUse", useFuncEnchant, unsafe.Sizeof(server.EnchantUseData{}))
	server.RegisterObjectUse("MushroomUse", useFuncMushroom, 0)
	server.RegisterObjectUse("PotionUse", useFuncPotion, unsafe.Sizeof(server.PotionUseData{}))

	server.RegisterObjectUse("FireWandUse", useFuncFireWand, 0)
	server.RegisterObjectUse("ReadUse", useFuncRead, 260)
	server.RegisterObjectUse("WarpReadUse", useFuncWarpRead, 260)
	server.RegisterObjectUse("WandUse", useFuncWand, 116)
	server.RegisterObjectUse("WandCastUse", useFuncWandCast, 116)
	server.RegisterObjectUse("SpellRewardUse", useFuncSpellReward, unsafe.Sizeof(server.SpellRewardUseData{}))
	server.RegisterObjectUse("AbilityRewardUse", useFuncAbilityReward, unsafe.Sizeof(server.AbilityRewardUseData{}))
	server.RegisterObjectUse("FieldGuideUse", useFuncFieldGuide, unsafe.Sizeof(server.FieldGuideUseData{}))

	server.RegisterObjectUseParse("WandUse", wrapObjectUseParse(func(s *int8, data unsafe.Pointer) bool {
		return sub_536260(s, int32(uintptr(data))) != nil
	}))
	server.RegisterObjectUseParse("WandCastUse", wrapObjectUseParse(func(s *int8, data unsafe.Pointer) bool {
		return sub_5361B0(s, int32(uintptr(data))) != nil
	}))
}

func wrapObjectUseParse(fn func(*int8, unsafe.Pointer) bool) server.ObjectParseFunc {
	return func(objt *server.ObjectType, args []string) error {
		cstr := CString(strings.Join(args, " "))
		defer StrFree(cstr)
		if !fn(cstr, objt.UseData.Ptr) {
			return fmt.Errorf("cannot parse use data for %q", objt.ID())
		}
		return nil
	}
}

func Get_nox_xxx_usePotion_53EF70() *server.UseFunc {
	return useFuncPotion
}

func Get_nox_xxx_useSpellReward_53F9E0() *server.UseFunc {
	return useFuncSpellReward
}

func Get_nox_xxx_useAbilityReward_53FAE0() *server.UseFunc {
	return useFuncAbilityReward
}

func Get_nox_xxx_useEnchant_53ED60() *server.UseFunc {
	return useFuncEnchant
}

func Get_nox_xxx_useCast_53ED90() *server.UseFunc {
	return useFuncCast
}

func Get_sub_53F930() *server.UseFunc {
	return useFuncFieldGuide
}
