package legacy

import (
	"fmt"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Canonical permanent descriptors for server.Object.Death callbacks.
var (
	deathFuncPlayer       = server.NewDeath("nox_xxx_diePlayer_54D2B0", deathPlayerAdapter)
	deathFuncPotion       = server.NewDeath("nox_xxx_diePotion_54CBB0", deathPotionAdapter)
	deathFuncImpEgg       = server.NewDeath("nox_xxx_dieImpEgg_54CAE0", deathImpEggAdapter)
	deathFuncGlyph        = server.NewDeath("nox_xxx_dieGlyph_54DF30", deathGlyphAdapter)
	deathFuncBarrel       = server.NewDeath("nox_xxx_dieBarrel_54DFA0", deathBarrelAdapter)
	deathFuncCreateObject = server.NewDeath("nox_xxx_dieCreateObject_54E010", deathCreateObjectAdapter)
	deathFuncSpawnObject  = server.NewDeath("nox_xxx_dieSpawnObject_54E070", deathSpawnObjectAdapter)
	deathFuncPolyp        = server.NewDeath("nox_xxx_diePolyp_54CB10", deathPolypAdapter)
	deathFuncMarker       = server.NewDeath("nox_xxx_dieMarker_54E460", deathMarkerAdapter)
	deathFuncWeapon       = server.NewDeath("nox_xxx_dieWeapon_54E370_obj_die", deathWeaponAdapter)
	deathFuncArmor        = server.NewDeath("nox_xxx_dieArmor_54E170_obj_die", deathArmorAdapter)
	deathFuncBoulder      = server.NewDeath("nox_xxx_dieBoulder_54E4B0", deathBoulderAdapter)
	deathFuncGameBall     = server.NewDeath("nox_xxx_dieGameBall_54E620", deathGameBallAdapter)
	deathFuncMonsterGen   = server.NewDeath("nox_xxx_dieMonsterGen_54E630", deathMonsterGenAdapter)
)

func deathPlayerAdapter(obj *server.Object)       { _ = nox_xxx_diePlayer_54D2B0(int32(uintptr(obj.CObj()))) }
func deathPotionAdapter(obj *server.Object)       { nox_xxx_diePotion_54CBB0(asObjectC(obj)) }
func deathImpEggAdapter(obj *server.Object)       { _ = nox_xxx_dieImpEgg_54CAE0(int32(uintptr(obj.CObj()))) }
func deathGlyphAdapter(obj *server.Object)        { nox_xxx_dieGlyph_54DF30(asObjectC(obj)) }
func deathBarrelAdapter(obj *server.Object)       { nox_xxx_dieBarrel_54DFA0(int32(uintptr(obj.CObj()))) }
func deathCreateObjectAdapter(obj *server.Object) { nox_xxx_dieCreateObject_54E010(int32(uintptr(obj.CObj()))) }
func deathSpawnObjectAdapter(obj *server.Object)  { _ = nox_xxx_dieSpawnObject_54E070(int32(uintptr(obj.CObj()))) }
func deathPolypAdapter(obj *server.Object)        { nox_xxx_diePolyp_54CB10(int32(uintptr(obj.CObj()))) }
func deathMarkerAdapter(obj *server.Object)       { nox_xxx_dieMarker_54E460(int32(uintptr(obj.CObj()))) }
func deathWeaponAdapter(obj *server.Object)       { nox_xxx_dieWeapon_54E370_obj_die(int32(uintptr(obj.CObj()))) }
func deathArmorAdapter(obj *server.Object)        { nox_xxx_dieArmor_54E170_obj_die(int32(uintptr(obj.CObj()))) }
func deathBoulderAdapter(obj *server.Object)      { nox_xxx_dieBoulder_54E4B0(int32(uintptr(obj.CObj()))) }
func deathGameBallAdapter(obj *server.Object)     { _ = nox_xxx_dieGameBall_54E620(int32(uintptr(obj.CObj()))) }
func deathMonsterGenAdapter(obj *server.Object)   { nox_xxx_dieMonsterGen_54E630(int32(uintptr(obj.CObj()))) }

func init() {
	server.RegisterObjectDeath("PlayerDie", deathFuncPlayer, 0)
	server.RegisterObjectDeath("PotionDie", deathFuncPotion, 0)
	server.RegisterObjectDeath("ImpEggDie", deathFuncImpEgg, 0)
	server.RegisterObjectDeath("GlyphDie", deathFuncGlyph, 0)
	server.RegisterObjectDeath("BarrelDie", deathFuncBarrel, 0)
	server.RegisterObjectDeath("CreateObjectDie", deathFuncCreateObject, 132)
	server.RegisterObjectDeath("SpawnObjectDie", deathFuncSpawnObject, 132)
	server.RegisterObjectDeath("PolypDie", deathFuncPolyp, 0)
	server.RegisterObjectDeath("MarkerDie", deathFuncMarker, 0)
	server.RegisterObjectDeath("WeaponDie", deathFuncWeapon, 0)
	server.RegisterObjectDeath("ArmorDie", deathFuncArmor, 0)
	server.RegisterObjectDeath("BoulderDie", deathFuncBoulder, 0)
	server.RegisterObjectDeath("GameBallDie", deathFuncGameBall, 0)
	server.RegisterObjectDeath("MonsterGeneratorDie", deathFuncMonsterGen, 0)

	server.RegisterObjectDeathParse("CreateObjectDie", wrapObjectDeathParse(func(s *int8, data unsafe.Pointer) int32 {
		return sub_536B40(s, int32(uintptr(data)))
	}))
	server.RegisterObjectDeathParse("SpawnObjectDie", wrapObjectDeathParse(func(s *int8, data unsafe.Pointer) int32 {
		return sub_536B40(s, int32(uintptr(data)))
	}))
}

func wrapObjectDeathParse(fn func(*int8, unsafe.Pointer) int32) server.ObjectParseFunc {
	return func(objt *server.ObjectType, args []string) error {
		cstr := CString(strings.Join(args, " "))
		defer StrFree(cstr)
		if fn(cstr, objt.DeathData) == 0 {
			return fmt.Errorf("cannot parse death data for %q", objt.ID())
		}
		return nil
	}
}

func callDeath(fn *server.DeathFunc, obj unsafe.Pointer) {
	if fn != nil {
		fn.Func()(AsObjectP(obj))
	}
}
