package legacy

/*
#include <stdlib.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME2.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5_2.h"
#include "common__crypt.h"

extern uint32_t dword_587000_230092;
extern void* nox_objectTypeGetXfer(char* id);
extern int nox_xxx_spellNameToN_4243F0(char* id);
extern char* nox_xxx_spellNameByN_424870(int ind);

static int xfer_call_obj(void* fn, void* obj) {
	return ((int (*)(void*, uint32_t))fn)(obj, 0);
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/xfer"
)

type legacyXFerHost struct{}

var legacyXFerCodec = xfer.New(legacyXFerHost{})

// XFer returns the legacy-backed xfer codec.
func XFer() *xfer.Codec {
	return legacyXFerCodec
}

func (legacyXFerHost) CryptFile() *cryptfile.CryptFile {
	return cryptfile.Global()
}

func (legacyXFerHost) Calloc(n, size uintptr) unsafe.Pointer {
	return C.calloc(C.size_t(n), C.size_t(size))
}

func (legacyXFerHost) HasGameFlag(flag uint32) bool {
	return bool(C.nox_common_gameFlags_check_40A5C0(C.uint(flag)))
}

func (legacyXFerHost) GameFrame() uint32 {
	return gameFrame()
}

func (legacyXFerHost) IsSwitchToSolo() bool {
	return C.nox_xxx_gameIsSwitchToSolo_4DB240() == 1
}

func (legacyXFerHost) IsNotMultiplayer() bool {
	return C.nox_xxx_gameIsNotMultiplayer_4DB250() == 1
}

func (legacyXFerHost) Flag419EA0() bool {
	return C.sub_419EA0() != 0
}

func (legacyXFerHost) ObjectTypeIDByName(name string) int {
	cs, free := alloc.CString(name)
	defer free()
	return int(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs))))
}

func (legacyXFerHost) ObjectTypeName(obj *server.Object) string {
	return GoString(C.nox_xxx_getUnitName_4E39D0(asObjectC(obj)))
}

func (legacyXFerHost) ObjectTOCtoTypeID(tocID uint16) int {
	return int(nox_xxx_objectTOCgetTT_42C2B0(C.ushort(tocID)))
}

func (legacyXFerHost) NewObjectWithTypeInd(ind int) *server.Object {
	return asObjectS(C.nox_xxx_newObjectWithTypeInd_4E3450(C.int(ind)))
}

func (legacyXFerHost) NewObjectByTypeID(name string) *server.Object {
	cs, free := alloc.CString(name)
	defer free()
	return asObjectS(C.nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(cs))))
}

func (legacyXFerHost) FreeObject(obj *server.Object) {
	C.nox_xxx_objectFreeMem_4E38A0(asObjectC(obj))
}

func (legacyXFerHost) CreateObjectAt(obj, parent *server.Object, x, y float32) {
	C.nox_xxx_createAt_4DAA50(asObjectC(obj), asObjectC(parent), C.float(x), C.float(y))
}

func (legacyXFerHost) AddObjectToPendingList(obj *server.Object) {
	nox_xxx_unitAddToList_5048A0(C.int(uintptr(unsafe.Pointer(obj))))
}

func (legacyXFerHost) FirstObjectUninited() *server.Object {
	return asObjectS(C.nox_server_getFirstObjectUninited_4DA870())
}

func (legacyXFerHost) NextObjectUninited(obj *server.Object) *server.Object {
	return asObjectS(C.nox_server_getNextObjectUninited_4DA880(asObjectC(obj)))
}

func (legacyXFerHost) ObjectByScriptID(id int) *server.Object {
	return asObjectS(C.sub_4CFFE0(C.int(id)))
}

func (legacyXFerHost) ObjectByNetCode(code int) *server.Object {
	return asObjectS(nox_server_getObjectFromNetCode_4ECCB0(C.int(code)))
}

func (legacyXFerHost) UnitDefDd10(typeInd int) int {
	return int(C.nox_xxx_getUnitDefDd10_4E3BA0(C.int(typeInd)))
}

func (legacyXFerHost) UnitDefAllowPlace(typeInd int) bool {
	return sub_4E3AD0(typeInd) != 0
}

func (legacyXFerHost) UnitDefAllowOwned(typeInd int) bool {
	return sub_4E3B80(typeInd) != 0
}

func (legacyXFerHost) HasExtendedObjData(obj *server.Object) bool {
	return sub_4F40A0(asObjectC(obj)) != 0
}

func (legacyXFerHost) NextObjectScriptID() int {
	return int(nox_server_NextObjectScriptID())
}

func (legacyXFerHost) CallObjectXFer(obj *server.Object) int {
	return int(C.xfer_call_obj(obj.Xfer, unsafe.Pointer(obj)))
}

func (legacyXFerHost) SaveObject(obj *server.Object) int {
	return int(C.nox_xxx_xfer_saveObj_51DF90(asObjectC(obj)))
}

func (legacyXFerHost) XFerKindByTypeName(name string) xfer.Kind {
	cs, free := alloc.CString(name)
	defer free()
	fn := C.nox_objectTypeGetXfer((*C.char)(unsafe.Pointer(cs)))
	switch fn {
	case C.nox_xxx_XFerElevator_4F53D0:
		return xfer.KindElevator
	case C.nox_xxx_XFerElevatorShaft_4F54A0:
		return xfer.KindElevatorShaft
	case C.nox_xxx_XFerTransporter_4F5300:
		return xfer.KindTransporter
	case C.nox_xxx_XFerHole_4F51D0:
		return xfer.KindHole
	case C.nox_xxx_XFerExit_4F4B90:
		return xfer.KindExit
	case C.nox_xxx_XFerMover_4F5730:
		return xfer.KindMover
	case C.nox_xxx_XFerGlyph_4F5890:
		return xfer.KindGlyph
	default:
		return xfer.KindOther
	}
}

func (legacyXFerHost) MapWallSize() xfer.Int2 {
	w := (*C.int2)(unsafe.Pointer(nox_xxx_mapGetWallSize_426A70()))
	return xfer.Int2{X: int32(w.field_0), Y: int32(w.field_4)}
}

func (legacyXFerHost) DoorOffset(angle int32) (x, y int32) {
	x = memmap.Int32(0x587000, 196184+uintptr(8*angle))
	y = memmap.Int32(0x587000, 196188+uintptr(8*angle))
	return x, y
}

func (legacyXFerHost) DoorAttachWall(obj *server.Object, gx, gy int32) {
	nox_xxx_doorAttachWall_410360(C.int(uintptr(unsafe.Pointer(obj))), C.int(gx), C.int(gy))
}

func (legacyXFerHost) ShapeBoxCalc(shape *server.Shape) {
	nox_shape_box_calc((*C.nox_shape)(unsafe.Pointer(shape)))
}

func (legacyXFerHost) WaypointByExtent(ext uint32) *server.Waypoint {
	return asWaypoint(unsafe.Pointer(C.sub_579C60(C.uint(ext))))
}

func (legacyXFerHost) WaypointByIndex(idx uint32) *server.Waypoint {
	return asWaypoint(unsafe.Pointer(sub_579C80(idx)))
}

func (legacyXFerHost) ObjectSetOn(obj *server.Object) {
	nox_xxx_objectSetOn_4E75B0(asObjectC(obj))
}

func (legacyXFerHost) ObjectSetOff(obj *server.Object) {
	nox_xxx_objectSetOff_4E7600(asObjectC(obj))
}

func (legacyXFerHost) UnitUnsetXStatus(obj *server.Object, mask uint32) {
	nox_xxx_unitUnsetXStatus_4E4780(asObjectC(obj), mask)
}

func (legacyXFerHost) UnitSetXStatus(obj *server.Object, mask uint32) {
	nox_xxx_unitSetXStatus_4E4800(asObjectC(obj), mask)
}

func (legacyXFerHost) MarkObjAnimFrame(obj *server.Object, frame uint32) {
	nox_xxx_servMarkObjAnimFrame_4E4880(C.int(uintptr(unsafe.Pointer(obj))), C.int(frame))
}

func (legacyXFerHost) AddOwnedScriptRef(ownerID, ownedID int32) {
	sub_516F90(C.int(ownerID), C.int(ownedID))
}

func (legacyXFerHost) UnitGetHP(obj *server.Object) uint16 {
	return uint16(C.nox_xxx_unitGetHP_4EE780(asObjectC(obj)))
}

func (legacyXFerHost) UnitSetHP(obj *server.Object, hp uint16) {
	C.nox_xxx_unitSetHP_4E4560(asObjectC(obj), C.uint16_t(hp))
}

func (legacyXFerHost) InventoryFirst(obj *server.Object) *server.Object {
	return AsObjectP(intPtr(nox_xxx_inventoryGetFirst_4E7980(C.int(uintptr(unsafe.Pointer(obj))))))
}

func (legacyXFerHost) InventoryNext(item *server.Object) *server.Object {
	return AsObjectP(intPtr(nox_xxx_inventoryGetNext_4E7990(C.int(uintptr(unsafe.Pointer(item))))))
}

func (legacyXFerHost) InventoryPut(holder, item *server.Object, flags int) {
	nox_xxx_inventoryPutImpl_4F3070(asObjectC(holder), asObjectC(item), C.int(flags))
}

func (legacyXFerHost) ScriptIndexByEvent(name string) int32 {
	cs, free := alloc.CString(name)
	defer free()
	return int32(nox_script_indexByEvent((*C.char)(unsafe.Pointer(cs))))
}

func (legacyXFerHost) ScriptCallbackName(idx int) (string, bool) {
	p := nox_script_callbackName(idx)
	if p == nil {
		return "", false
	}
	return GoString(p), true
}

func (legacyXFerHost) ReadLegacyScript(cb *server.ScriptCallback) {
	f := nox_xxx_mapgenGetSomeFile_426A60()
	nox_xxx_mapgenMakeScript_502790(f, (*C.char)(unsafe.Pointer(cb)))
}

func (legacyXFerHost) SpellIDByName(name string) int {
	cs, free := alloc.CString(name)
	defer free()
	return int(C.nox_xxx_spellNameToN_4243F0((*C.char)(unsafe.Pointer(cs))))
}

func (legacyXFerHost) SpellNameByID(id int) string {
	return GoString(C.nox_xxx_spellNameByN_424870(C.int(id)))
}

func (legacyXFerHost) AbilityIDByName(name string) int {
	cs, free := alloc.CString(name)
	defer free()
	return int(C.nox_xxx_abilityNameToN_424D80((*C.char)(unsafe.Pointer(cs))))
}

func (legacyXFerHost) AbilityNameByID(id int) string {
	return GoString(C.nox_xxx_abilityGetName_425250(C.int(id)))
}

func (legacyXFerHost) GuideIDByName(name string) int {
	cs, free := alloc.CString(name)
	defer free()
	return int(C.nox_xxx_guide_427010((*C.char)(unsafe.Pointer(cs))))
}

func (legacyXFerHost) GuideNameByID(id int) string {
	return GoString(C.nox_xxx_guideNameByN_427230(C.int(id)))
}

func (legacyXFerHost) ModifierIDByName(name string) int {
	cs, free := alloc.CString(name)
	defer free()
	return int(C.nox_xxx_modifGetIdByName_413290((*C.char)(unsafe.Pointer(cs))))
}

func (legacyXFerHost) ModifierDescByID(id int) uintptr {
	return uintptr(unsafe.Pointer(C.nox_xxx_modifGetDescById_413330(C.int(id))))
}

func (legacyXFerHost) SetItemModifiers(obj *server.Object, attrs *[5]uint32) {
	C.nox_xxx_modifSetItemAttrs_4E4990(asObjectC(obj), (*C.int)(unsafe.Pointer(&attrs[0])))
}

func (legacyXFerHost) WeaponDefaultDurability(typeInd int) (uint16, bool) {
	p := C.nox_xxx_getProjectileClassById_413250(C.int(typeInd))
	if p == nil {
		return 0, false
	}
	return uint16((*server.Modifier)(unsafe.Pointer(p)).Durability52), true
}

func (legacyXFerHost) ArmorDefaultDurability(typeInd int) (uint16, bool) {
	p := C.nox_xxx_equipClothFindDefByTT_413270(C.int(typeInd))
	if p == nil {
		return 0, false
	}
	return uint16((*server.Modifier)(unsafe.Pointer(p)).Durability52), true
}

func (legacyXFerHost) CopyLightFromDrawable(obj *server.Object, dst *[140]byte) {
	var dr *nox_drawable
	if bool(C.nox_common_gameFlags_check_40A5C0(6291456)) {
		for cur := sub_45A060(); cur != nil; cur = nox_drawable_next_45A070(cur) {
			if asDrawable(cur).NetCode32 == obj.Extent {
				dr = cur
				break
			}
		}
	} else {
		if (obj.ObjClass & 0x20400000) != 0 {
			dr = nox_xxx_netSpriteByCodeStatic_45A720(int(obj.Extent))
		} else {
			dr = nox_xxx_netSpriteByCodeDynamic_45A6F0(int(obj.NetCode))
		}
		if dr == nil {
			C.abort()
		}
	}
	if dr != nil {
		copy(dst[:], unsafe.Slice((*byte)(unsafe.Pointer(&asDrawable(dr).LightFlags)), len(dst)))
	}
}

func (legacyXFerHost) ReadWriteColorLight(buf *[140]byte, version int16, rw func(unsafe.Pointer, uint32)) {
	var light client.Drawable
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&light.LightFlags)), len(buf))
	copy(raw, buf[:])
	readColorLight(&light, version, rw)
	copy(buf[:], raw)
}

func (legacyXFerHost) ClampLegacyLight(buf *[140]byte) {
	var light client.Drawable
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&light.LightFlags)), len(buf))
	copy(raw, buf[:])
	if light.LightIntensity > 63 || float64(int32(light.LightIntensityU16))*memmap.Float64(0x581450, 9752) > memmap.Float64(0x581450, 9744) {
		sub_484CE0(C.int(uintptr(unsafe.Pointer(&light.LightFlags))), 63.0)
	}
	copy(buf[:], raw)
}

func (legacyXFerHost) ObeliskOnMinimap(extent uint32) bool {
	dr := C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(extent))
	if dr == nil {
		return false
	}
	for cur := C.nox_xxx_cliFirstMinimapObj_459EB0(); cur != nil; cur = (*C.nox_drawable)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_cliNextMinimapObj_459EC0(C.int(uintptr(unsafe.Pointer(cur)))))))) {
		if unsafe.Pointer(cur) == unsafe.Pointer(dr) {
			return true
		}
	}
	return false
}

func (legacyXFerHost) MonsterDefByTypeInd(typeInd int) *server.MonsterDef {
	return asMonsterDef(unsafe.Pointer(nox_xxx_monsterDefByTT_517560(C.int(typeInd))))
}

func (legacyXFerHost) MonsterOnSpawnSpellcaster(obj *server.Object) {
	nox_xxx_monsterOnSpawnSpellcaster_529BC0(C.int(uintptr(unsafe.Pointer(obj))))
}

func (legacyXFerHost) MonsterIsZombie(obj *server.Object) bool {
	return nox_xxx_unitIsZombie_534A40(C.int(uintptr(unsafe.Pointer(obj)))) != 0
}

func (legacyXFerHost) SetNPCColor(obj *server.Object, slot byte, rgb unsafe.Pointer) {
	nox_xxx_setNPCColor_4E4A90(asObjectC(obj), slot, rgb)
}

func (legacyXFerHost) ReadNPCVoiceSet(obj *server.Object) {
	nox_xxx_readNPCVoiceSet_52AD10(C.int(uintptr(unsafe.Pointer(obj))))
}

func (legacyXFerHost) NPCEquipWeapon(npc, item *server.Object) {
	nox_xxx_NPCEquipWeapon_53A2C0(C.int(uintptr(unsafe.Pointer(npc))), asObjectC(item))
}

func (legacyXFerHost) NPCEquipArmor(npc, item *server.Object) {
	nox_xxx_NPCEquipArmor_53E520(C.int(uintptr(unsafe.Pointer(npc))), (*C.uint32_t)(unsafe.Pointer(item)))
}

func (legacyXFerHost) NPCFinishLoad(npc *server.Object) {
	sub_52BA70(C.int(uintptr(unsafe.Pointer(npc))))
}

func (legacyXFerHost) SetPoisonData(obj *server.Object, power int) {
	nox_xxx_setSomePoisonData_4EEA90(C.int(uintptr(unsafe.Pointer(obj))), C.int(power))
}

func (legacyXFerHost) ReadShopItem(item unsafe.Pointer, version int) {
	nox_xxx_XFer_ReadShopItem_52A840(item, version)
}

func (legacyXFerHost) WriteShopItem(item unsafe.Pointer) {
	nox_xxx_XFer_WriteShopItem_52A5F0(item)
}

func (legacyXFerHost) AIActionIDByName(name string) int {
	cs, free := alloc.CString(name)
	defer free()
	return int(nox_xxx_actionNByNameMB_5345F0((*C.char)(unsafe.Pointer(cs))))
}

func (legacyXFerHost) AIActionNameByID(id int) string {
	return GoString(sub_5345B0(C.int(id)))
}

func (legacyXFerHost) StackActionIDByName(name string) int {
	cs, free := alloc.CString(name)
	defer free()
	return int(nox_xxx_actionByName_534670((*C.char)(unsafe.Pointer(cs))))
}

func (legacyXFerHost) StackActionNameByID(id int) string {
	return GoString(sub_534650(C.int(id)))
}

func (legacyXFerHost) StackActionArgCount(actID int) uint8 {
	return memmap.Uint8(0x587000, uintptr(255604+16*actID))
}

func (legacyXFerHost) StackActionArgKind(actID, argIdx int) uint32 {
	return memmap.Uint32(0x587000, uintptr(255608+4*(uint32(argIdx)+4*uint32(actID))))
}

func (legacyXFerHost) AssignIfGreater(val *int32, delta int32) {
	nox_xxx_AssignIfGreater_52A420((*C.int)(unsafe.Pointer(val)), C.int(delta))
}

func (legacyXFerHost) CountMonsterBuffs(obj *server.Object) uint8 {
	return uint8(sub_424CB0(C.int(uintptr(unsafe.Pointer(obj)))))
}

func (legacyXFerHost) FirstBuffID() int {
	return int(sub_424D00())
}

func (legacyXFerHost) NextBuffID(id int) int {
	return int(sub_424D20(C.int(id)))
}

func (legacyXFerHost) TestUnitBuff(obj *server.Object, id int) bool {
	return nox_xxx_testUnitBuffs_4FF350(asObjectC(obj), C.char(id)) != 0
}

func (legacyXFerHost) BuffPower(obj *server.Object, id int) uint8 {
	return uint8(nox_xxx_buffGetPower_4FF570(asObjectC(obj), C.int(id)))
}

func (legacyXFerHost) BuffTimer(obj *server.Object, id int) uint32 {
	return uint32(nox_xxx_unitGetBuffTimer_4FF550(asObjectC(obj), C.int(id)))
}

func (legacyXFerHost) ApplyEnchantSpell(obj *server.Object, enc server.EnchantID, level int) {
	arg := server.SpellAcceptArg{Obj: obj, Pos: obj.Pos()}
	cobj := asObjectC(obj)
	nox_xxx_spellAccept_4FD400(int(enc.Spell()), cobj, cobj, cobj, unsafe.Pointer(&arg), level)
}

func (legacyXFerHost) ShieldDurSpell(obj *server.Object) *server.DurSpell {
	p := sub_4FF2D0(51, C.int(uintptr(unsafe.Pointer(obj))))
	if p == 0 {
		return nil
	}
	return asDurSpell(intPtr(p))
}

func (legacyXFerHost) GlyphTypeID() uint32 {
	if memmap.Uint32(0x5D4594, 2487692) == 0 {
		*memmap.PtrUint32(0x5D4594, 2487692) = uint32(GetServer().S().Types.IndByID("Glyph"))
	}
	return memmap.Uint32(0x5D4594, 2487692)
}

func (legacyXFerHost) NewPlayerTypeID() uint32 {
	if memmap.Uint32(0x5D4594, 2487688) == 0 {
		*memmap.PtrUint32(0x5D4594, 2487688) = uint32(GetServer().S().Types.IndByID("NewPlayer"))
	}
	return memmap.Uint32(0x5D4594, 2487688)
}

func (legacyXFerHost) DirectionToAngle(x, y uint32) int32 {
	return int32(memmap.Uint32(0x587000, uintptr(230072+4*(x+3*y))))
}

func (legacyXFerHost) IndexedDirection(dir int32) (x, y, ret int32) {
	lim := int32(C.dword_587000_230092)
	sign := func(v int32) int32 {
		if v > lim {
			return 1
		}
		if v >= -lim {
			return 0
		}
		return -1
	}
	vx := int32(memmap.Uint32(0x587000, uintptr(uint32(192088+8*dir))))
	vy := int32(memmap.Uint32(0x587000, uintptr(uint32(192092+8*dir))))
	if vy <= lim {
		ret = -lim
	} else {
		ret = lim
	}
	return sign(vx), sign(vy), ret
}
