package server

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/funcptr"
)

var (
	createFuncs    = make(map[string]*CreateFunc)
	initFuncs      = make(map[string]objectInitDef)
	initParseFuncs = map[string]ObjectParseFunc{
		"SkullInit":     objectDirectionInitParse,
		"DirectionInit": objectDirectionInitParse,
		"BreakInit": func(objt *ObjectType, _ []string) error {
			objt.Field9 = 2
			return nil
		},
	}
	updateFuncs       = make(map[string]objectUpdateDef)
	updateParseFuncs  = make(map[string]ObjectParseFunc)
	collideFuncs      = make(map[string]objectCollideDef)
	collideParseFuncs = make(map[string]ObjectParseFunc)
	useFuncs          = make(map[string]objectUseDef)
	useParseFuncs     = make(map[string]ObjectParseFunc)
	damageFuncs       = make(map[string]*DamageFunc)
	damageSoundFuncs  = make(map[string]*DamageSoundFunc)
	deathFuncs        = make(map[string]objectDeathDef)
	deathParseFuncs   = make(map[string]ObjectParseFunc)
	dropFuncs         = make(map[string]*DropFunc)
	dropParseFuncs    = map[string]ObjectParseFunc{
		"AudEventDrop": func(t *ObjectType, args []string) error {
			if len(args) != 0 {
				if snd := sound.ByName(args[0]); snd != 0 {
					t.s.dropSoundTable[t.ind] = snd
				}
			}
			return nil
		},
	}
	pickupFuncs      = make(map[string]*PickupFunc)
	pickupParseFuncs = map[string]ObjectParseFunc{
		"AudEventPickup": func(t *ObjectType, args []string) error {
			if len(args) != 0 {
				if snd := sound.ByName(args[0]); snd != 0 {
					t.s.pickupSoundTable[t.ind] = snd
				}
			}
			return nil
		},
	}
	xferFuncs = make(map[string]*XferFunc)
)

var (
	DefaultDamage      *DamageFunc
	DefaultDamageSound *DamageSoundFunc
	DefaultXfer        *XferFunc
)

func init() {
	RegisterObjectCreate("NoCreate", nil)
	RegisterObjectCreate("PlayerCreate", nil)

	RegisterObjectInit("NoInit", nil, 0)
	RegisterObjectInit("ProjectileInit", nil, 0)
	RegisterObjectInit("GruntInit", nil, 0)
	RegisterObjectInit("SkeletonInit", nil, 0)
	RegisterObjectInit("TowerInit", nil, 0)
	RegisterObjectInit("RewardMarkerInit", nil, 220)
	RegisterObjectInit("AnkhInit", nil, 5124)

	RegisterObjectUpdate("NoUpdate", nil, 0)
	RegisterObjectUpdate("HomingProjectileUpdate", nil, 4)
	RegisterObjectUpdate("SpikeBlockUpdate", nil, 2200)
	RegisterObjectUpdate("TowerUpdate", nil, 8)
	RegisterObjectUpdate("WeaponArmorUpdate", nil, 8)
	RegisterObjectUpdate("DamageRoundoffUpdate", nil, 8) // used in demo instead of WeaponArmorUpdate

	RegisterObjectCollide("NoCollide", nil, 0)

	RegisterObjectUse("AmmoUse", nil, 3)
	RegisterObjectUse("BowUse", nil, 1)
}

type ObjectParseFunc func(objt *ObjectType, args []string) error

type CreateFunc = funcptr.Callback[func(*Object)]

func NewCreate(name string, fn func(*Object)) *CreateFunc {
	if fn == nil {
		panic("nil create callback: " + name)
	}
	return funcptr.New(name, fn)
}

type InitFunc = funcptr.Callback[func(*Object)]

func NewInit(name string, fn func(*Object)) *InitFunc {
	if fn == nil {
		panic("nil init callback: " + name)
	}
	return funcptr.New(name, fn)
}

type objectInitDef struct {
	Func     *InitFunc
	DataSize uintptr
}

type UpdateFunc = funcptr.Callback[func(*Object)]

func NewUpdate(name string, fn func(*Object)) *UpdateFunc {
	if fn == nil {
		panic("nil update callback: " + name)
	}
	return funcptr.New(name, fn)
}

type objectUpdateDef struct {
	Func     *UpdateFunc
	DataSize uintptr
}

type CollideFunc = funcptr.Callback[func(obj, obj2 *Object, pos *types.Pointf) int]

func NewCollide(name string, fn func(obj, obj2 *Object, pos *types.Pointf) int) *CollideFunc {
	if fn == nil {
		panic("nil collide callback: " + name)
	}
	return funcptr.New(name, fn)
}

type objectCollideDef struct {
	Func     *CollideFunc
	DataSize uintptr
}

func RegisterObjectCreate(name string, fnc *CreateFunc) {
	if _, ok := createFuncs[name]; ok {
		panic("already registered")
	}
	createFuncs[name] = fnc
}

func RegisterObjectInit(name string, fnc *InitFunc, sz uintptr) {
	if _, ok := initFuncs[name]; ok {
		panic("already registered")
	}
	initFuncs[name] = objectInitDef{Func: fnc, DataSize: sz}
}

func RegisterObjectUpdate(name string, fnc *UpdateFunc, sz uintptr) {
	if _, ok := updateFuncs[name]; ok {
		panic("already registered")
	}
	updateFuncs[name] = objectUpdateDef{Func: fnc, DataSize: sz}
}

func RegisterObjectUpdateParse(name string, fnc ObjectParseFunc) {
	if _, ok := updateParseFuncs[name]; ok {
		panic("already registered")
	}
	updateParseFuncs[name] = fnc
}

func RegisterObjectCollide(name string, fnc *CollideFunc, sz uintptr) {
	if _, ok := collideFuncs[name]; ok {
		panic("already registered")
	}
	collideFuncs[name] = objectCollideDef{Func: fnc, DataSize: sz}
}

func RegisterObjectCollideParse(name string, fnc ObjectParseFunc) {
	if _, ok := collideParseFuncs[name]; ok {
		panic("already registered")
	}
	collideParseFuncs[name] = fnc
}

type UseFunc = funcptr.Callback[func(obj, obj2 *Object) bool]

func NewUse(name string, fn func(obj, obj2 *Object) bool) *UseFunc {
	if fn == nil {
		panic("nil use callback: " + name)
	}
	return funcptr.New(name, fn)
}

type objectUseDef struct {
	Func     *UseFunc
	DataSize uintptr
}

func RegisterObjectUse(name string, fnc *UseFunc, sz uintptr) {
	if _, ok := useFuncs[name]; ok {
		panic("already registered")
	}
	useFuncs[name] = objectUseDef{Func: fnc, DataSize: sz}
}

func RegisterObjectUseParse(name string, fnc ObjectParseFunc) {
	if _, ok := useParseFuncs[name]; ok {
		panic("already registered")
	}
	useParseFuncs[name] = fnc
}

type DamageFunc = funcptr.Callback[func(obj, who, a3 *Object, dmg int, typ object.DamageType) int]

func NewDamage(name string, fn func(obj, who, a3 *Object, dmg int, typ object.DamageType) int) *DamageFunc {
	if fn == nil {
		panic("nil damage callback: " + name)
	}
	return funcptr.New(name, fn)
}

func RegisterObjectDamage(name string, fnc *DamageFunc) {
	if _, ok := damageFuncs[name]; ok {
		panic("already registered")
	}
	damageFuncs[name] = fnc
}

type DamageSoundFunc = funcptr.Callback[func(obj, src *Object) int]

func NewDamageSound(name string, fn func(obj, src *Object) int) *DamageSoundFunc {
	if fn == nil {
		panic("nil damage sound callback: " + name)
	}
	return funcptr.New(name, fn)
}

func RegisterObjectDamageSound(name string, fnc *DamageSoundFunc) {
	if _, ok := damageSoundFuncs[name]; ok {
		panic("already registered")
	}
	damageSoundFuncs[name] = fnc
}

type DeathFunc = funcptr.Callback[func(obj *Object)]

func NewDeath(name string, fn func(obj *Object)) *DeathFunc {
	if fn == nil {
		panic("nil death callback: " + name)
	}
	return funcptr.New(name, fn)
}

type objectDeathDef struct {
	Func     *DeathFunc
	DataSize uintptr
}

func RegisterObjectDeath(name string, fnc *DeathFunc, sz uintptr) {
	if _, ok := deathFuncs[name]; ok {
		panic("already registered")
	}
	deathFuncs[name] = objectDeathDef{Func: fnc, DataSize: sz}
}

func RegisterObjectDeathParse(name string, fnc ObjectParseFunc) {
	if _, ok := deathParseFuncs[name]; ok {
		panic("already registered")
	}
	deathParseFuncs[name] = fnc
}

type DropFunc = funcptr.Callback[func(obj, obj2 *Object, pos types.Pointf) bool]

func NewDrop(name string, fn func(obj, obj2 *Object, pos types.Pointf) bool) *DropFunc {
	if fn == nil {
		panic("nil drop callback: " + name)
	}
	return funcptr.New(name, fn)
}

func RegisterObjectDrop(name string, fnc *DropFunc) {
	if _, ok := dropFuncs[name]; ok {
		panic("already registered")
	}
	dropFuncs[name] = fnc
}

type PickupFunc = funcptr.Callback[func(who, it *Object, a3, a4 int) bool]

func NewPickup(name string, fn func(who, it *Object, a3, a4 int) bool) *PickupFunc {
	if fn == nil {
		panic("nil pickup callback: " + name)
	}
	return funcptr.New(name, fn)
}

func RegisterObjectPickup(name string, fnc *PickupFunc) {
	if _, ok := pickupFuncs[name]; ok {
		panic("already registered")
	}
	pickupFuncs[name] = fnc
}

type XferFunc = funcptr.Callback[func(obj *Object, a2 unsafe.Pointer) int]

func NewXfer(name string, fn func(obj *Object, a2 unsafe.Pointer) int) *XferFunc {
	if fn == nil {
		panic("nil xfer callback: " + name)
	}
	return funcptr.New(name, fn)
}

func RegisterObjectXfer(name string, fnc *XferFunc) {
	if _, ok := xferFuncs[name]; ok {
		panic("already registered")
	}
	xferFuncs[name] = fnc
}
