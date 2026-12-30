package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var (
	Sub_4E3B80 func(ind int) bool
)

// Canonical permanent descriptors for server.ObjectType.Create callbacks.
var (
	createFuncMonster      = server.NewCreate("nox_xxx_monsterCreateFn_54C480", createMonsterAdapter)
	createFuncArmor        = server.NewCreate("sub_54C950", createArmorAdapter)
	createFuncWeapon       = server.NewCreate("nox_xxx_createWeapon_54C710", createWeaponAdapter)
	createFuncObelisk      = server.NewCreate("nox_xxx_createFnObelisk_54CA10", createObeliskAdapter)
	createFuncAnim         = server.NewCreate("nox_xxx_createFnAnim_54CA50", createAnimAdapter)
	createFuncTrigger      = server.NewCreate("nox_xxx_createTrigger_54CA60", createTriggerAdapter)
	createFuncMonsterGen   = server.NewCreate("nox_xxx_createMonsterGen_54CA90", createMonsterGenAdapter)
	createFuncRewardMarker = server.NewCreate("nox_xxx_createRewardMarker_54CAC0", createRewardMarkerAdapter)
)

// Canonical permanent descriptors for server.Object.Init callbacks.
// MonsterInit and ShopkeeperInit share initFuncMonster; ChestInit and BreakInit stay distinct.
var (
	initFuncMonster    = server.NewInit("nox_xxx_unitMonsterInit_4F0040", initMonsterAdapter)
	initFuncPlayer     = server.NewInit("nox_xxx_unitInitPlayer_4EFE80", initPlayerAdapter)
	initFuncSpark      = server.NewInit("nox_xxx_unitSparkInit_4F0390", initSparkAdapter)
	initFuncFrog       = server.NewInit("nox_xxx_initFrog_4F03B0", initFrogAdapter)
	initFuncChest      = server.NewInit("nox_xxx_initChest_4F0400", initChestAdapter)
	initFuncBoulder    = server.NewInit("nox_xxx_unitBoulderInit_4F0420", initBoulderAdapter)
	initFuncBreak      = server.NewInit("nox_xxx_breakInit_4F0570", initBreakAdapter)
	initFuncMonsterGen = server.NewInit("nox_xxx_unitInitGenerator_4F0590", initMonsterGenAdapter)
	initFuncSkull      = server.NewInit("sub_4F0450", initSkullAdapter)
	initFuncDirection  = server.NewInit("sub_4F0490", initDirectionAdapter)
	initFuncGold       = server.NewInit("nox_xxx_unitInitGold_4F04B0", initGoldAdapter)
)

func createMonsterAdapter(obj *server.Object)      { Nox_xxx_monsterCreateFn_54C480(obj) }
func createArmorAdapter(obj *server.Object)        { _ = sub_54C950(obj) }
func createWeaponAdapter(obj *server.Object)       { _ = nox_xxx_createWeapon_54C710(obj) }
func createObeliskAdapter(obj *server.Object)      { _ = nox_xxx_createFnObelisk_54CA10(int32(uintptr(obj.CObj()))) }
func createAnimAdapter(obj *server.Object)         { nox_xxx_createFnAnim_54CA50(asObjectC(obj)) }
func createTriggerAdapter(obj *server.Object)      { _ = nox_xxx_createTrigger_54CA60(obj) }
func createMonsterGenAdapter(obj *server.Object)   { _ = nox_xxx_createMonsterGen_54CA90(obj) }
func createRewardMarkerAdapter(obj *server.Object) { _ = nox_xxx_createRewardMarker_54CAC0(obj) }

func initMonsterAdapter(obj *server.Object)    { nox_xxx_unitMonsterInit_4F0040(asObjectC(obj)) }
func initPlayerAdapter(obj *server.Object)     { _ = nox_xxx_unitInitPlayer_4EFE80(asObjectC(obj)) }
func initSparkAdapter(obj *server.Object)      { _ = nox_xxx_unitSparkInit_4F0390(obj) }
func initFrogAdapter(obj *server.Object)       { _ = nox_xxx_initFrog_4F03B0(obj) }
func initChestAdapter(obj *server.Object)      { _ = nox_xxx_initChest_4F0400(int32(uintptr(obj.CObj()))) }
func initBoulderAdapter(obj *server.Object)    { _ = nox_xxx_unitBoulderInit_4F0420((*uint32)(obj.CObj())) }
func initBreakAdapter(obj *server.Object)      { _ = nox_xxx_breakInit_4F0570(int32(uintptr(obj.CObj()))) }
func initMonsterGenAdapter(obj *server.Object) { _ = nox_xxx_unitInitGenerator_4F0590(obj) }
func initSkullAdapter(obj *server.Object)      { _ = sub_4F0450(obj) }
func initDirectionAdapter(obj *server.Object)  { _ = sub_4F0490(obj) }
func initGoldAdapter(obj *server.Object)       { _ = nox_xxx_unitInitGold_4F04B0(int32(uintptr(obj.CObj()))) }

func init() {
	server.DefaultDamage = cptr_nox_xxx_damageDefaultProc_4E0B30
	server.DefaultDamageSound = cptr_nox_xxx_soundDefaultDamageSound_532E20
	server.DefaultXfer = cptr_nox_xxx_XFerDefault_4F49A0

	_ = nox_xxx_monsterCreateFn_54C480
	server.RegisterObjectCreate("MonsterCreate", createFuncMonster)
	server.RegisterObjectCreate("ArmorCreate", createFuncArmor)
	server.RegisterObjectCreate("WeaponCreate", createFuncWeapon)
	server.RegisterObjectCreate("ObeliskCreate", createFuncObelisk)
	server.RegisterObjectCreate("AnimCreate", createFuncAnim)
	server.RegisterObjectCreate("TriggerCreate", createFuncTrigger)
	server.RegisterObjectCreate("MonsterGeneratorCreate", createFuncMonsterGen)
	server.RegisterObjectCreate("RewardMarkerCreate", createFuncRewardMarker)

	server.RegisterObjectInit("MonsterInit", initFuncMonster, 0)
	server.RegisterObjectInit("PlayerInit", initFuncPlayer, 0)
	server.RegisterObjectInit("SparkInit", initFuncSpark, 0)
	server.RegisterObjectInit("FrogInit", initFuncFrog, 0)
	server.RegisterObjectInit("ChestInit", initFuncChest, 0)
	server.RegisterObjectInit("BoulderInit", initFuncBoulder, 0)
	server.RegisterObjectInit("BreakInit", initFuncBreak, 0)
	server.RegisterObjectInit("MonsterGeneratorInit", initFuncMonsterGen, 0)
	server.RegisterObjectInit("ShopkeeperInit", initFuncMonster, unsafe.Sizeof(server.ShopkeeperInitData{}))
	server.RegisterObjectInit("SkullInit", initFuncSkull, 8)
	server.RegisterObjectInit("DirectionInit", initFuncDirection, 8)
	server.RegisterObjectInit("GoldInit", initFuncGold, unsafe.Sizeof(server.GoldInitData{}))
}

func nox_xxx_unitDefGetCount_4E3AC0() int { return GetServer().S().Types.Count() }

func nox_xxx_newObjectWithTypeInd_4E3450(ind int) *nox_object_t {
	s := GetServer().S()
	return asObjectC(s.Objs.NewObject(s.Types.ByInd(ind)))
}

func nox_xxx_objectTypeByIndHealthData(ind int) *server.HealthData {
	t := GetServer().S().Types.ByInd(ind)
	if t == nil {
		return nil
	}
	return t.Health()
}

func sub_4E4C50(cobj *nox_object_t) int {
	item := asObjectS(cobj)
	if item == nil {
		return 0
	}
	typ := GetServer().S().Types.ByInd(int(item.TypeInd))
	if typ == nil {
		return 0
	}
	return int(typ.InitDataSize)
}

func sub_4F40A0(a1 *nox_object_t) int8 { return int8(GetServer().S().Sub_4F40A0(asObjectS(a1))) }

func sub_4E4C90(a1 *nox_object_t, a2 uint) int { return bool2int(asObjectS(a1).Sub_4E4C90(a2)) }

func nox_xxx_getUnitDefDd10_4E3BA0(ind int) int {
	return bool2int(GetServer().S().Types.ByInd(ind).Allowed())
}

func nox_xxx_getUnitName_4E39D0(cobj *nox_object_t) *int8 {
	return internCStr(GetServer().S().Types.ByInd(int(asObjectS(cobj).TypeInd)).ID())
}

func sub_4E3B80(ind int) int { return bool2int(Sub_4E3B80(ind)) }

func nox_xxx_getUnitNameByThingType_4E3A80(ind int) *int8 {
	if ind == 0 {
		return nil
	}
	return internCStr(GetServer().S().Types.ByInd(ind).ID())
}

func nox_objectTypeGetXfer(cstr *int8) unsafe.Pointer {
	t := GetServer().S().Types.ByID(GoString(cstr))
	if t == nil {
		return nil
	}
	return t.Xfer
}

func nox_objectTypeGetWorth(cstr *int8) int {
	t := GetServer().S().Types.ByID(GoString(cstr))
	if t == nil {
		return -1
	}
	return t.Worth
}

func nox_xxx_newObjectByTypeID_4E3810(cstr *int8) *nox_object_t {
	obj := GetServer().S().NewObjectByTypeID(GoString(cstr))
	if obj == nil {
		return nil
	}
	return asObjectC(obj)
}

func nox_xxx_getNameId_4E3AA0(cstr *int8) int {
	return GetServer().S().Types.IndByID(GoString(cstr))
}

func objectTypeIndByIDC(cstr *int8) uint32 {
	return uint32(nox_xxx_getNameId_4E3AA0(cstr))
}

func sub_415A30(a1 *int8) int {
	t := GetServer().S().Sub415A30(GoString(a1))
	if t == nil {
		return -1
	}
	return t.Ind()
}

func sub_415EC0(a1 *int8) int {
	t := GetServer().S().Sub415EC0(GoString(a1))
	if t == nil {
		return -1
	}
	return t.Ind()
}

func Get_nox_xxx_XFerInvLight_4F5AA0() unsafe.Pointer {
	return cptr_nox_xxx_XFerInvLight_4F5AA0
}
func Get_nox_xxx_unitInitGold_4F04B0() *server.InitFunc {
	return initFuncGold
}
func Nox_call_objectType_new_go(a1 unsafe.Pointer, a2 *server.Object) {
	nox_call_objectType_new_go((*[0]byte)(a1), asObjectC(a2))
}
