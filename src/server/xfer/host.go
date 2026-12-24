package xfer

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

// Host supplies engine dependencies required by object XFer serialization.
// Implementations live in legacy/server glue so xfer itself has zero cgo dependencies.
type Host interface {
	// Stream & memory.
	CryptFile() *cryptfile.CryptFile
	Calloc(n, size uintptr) unsafe.Pointer

	// Game state & flags.
	HasGameFlag(flag uint32) bool
	GameFrame() uint32
	IsSwitchToSolo() bool
	IsNotMultiplayer() bool
	Flag419EA0() bool

	// Object lifecycle & lookup.
	ObjectTypeIDByName(name string) int
	ObjectTypeName(obj *server.Object) string
	ObjectTOCtoTypeID(tocID uint16) int
	NewObjectWithTypeInd(ind int) *server.Object
	NewObjectByTypeID(name string) *server.Object
	FreeObject(obj *server.Object)
	CreateObjectAt(obj, parent *server.Object, x, y float32)
	AddObjectToPendingList(obj *server.Object)
	FirstObjectUninited() *server.Object
	NextObjectUninited(obj *server.Object) *server.Object
	ObjectByScriptID(id int) *server.Object
	ObjectByNetCode(code int) *server.Object
	UnitDefDd10(typeInd int) int
	UnitDefAllowPlace(typeInd int) bool
	UnitDefAllowOwned(typeInd int) bool
	HasExtendedObjData(obj *server.Object) bool
	NextObjectScriptID() int
	CallObjectXFer(obj *server.Object) int
	SaveObject(obj *server.Object) int
	XFerKindByTypeName(name string) Kind

	// Map / world / geometry hooks.
	MapWallSize() Int2
	DoorOffset(angle int32) (x, y int32)
	DoorAttachWall(obj *server.Object, gx, gy int32)
	ShapeBoxCalc(shape *server.Shape)
	WaypointByExtent(ext uint32) *server.Waypoint
	WaypointByIndex(idx uint32) *server.Waypoint

	// Object state & ownership hooks.
	ObjectSetOn(obj *server.Object)
	ObjectSetOff(obj *server.Object)
	UnitUnsetXStatus(obj *server.Object, mask uint32)
	UnitSetXStatus(obj *server.Object, mask uint32)
	MarkObjAnimFrame(obj *server.Object, frame uint32)
	AddOwnedScriptRef(ownerID, ownedID int32)
	UnitGetHP(obj *server.Object) uint16
	UnitSetHP(obj *server.Object, hp uint16)
	InventoryFirst(obj *server.Object) *server.Object
	InventoryNext(item *server.Object) *server.Object
	InventoryPut(holder, item *server.Object, flags int)

	// Script handlers.
	ScriptIndexByEvent(name string) int32
	ScriptCallbackName(idx int) (string, bool)
	ReadLegacyScript(cb *server.ScriptCallback)

	// Spells, abilities, guides, modifiers.
	SpellIDByName(name string) int
	SpellNameByID(id int) string
	AbilityIDByName(name string) int
	AbilityNameByID(id int) string
	GuideIDByName(name string) int
	GuideNameByID(id int) string
	ModifierIDByName(name string) int
	ModifierDescByID(id int) uintptr
	SetItemModifiers(obj *server.Object, attrs *[5]uint32)
	WeaponDefaultDurability(typeInd int) (uint16, bool)
	ArmorDefaultDurability(typeInd int) (uint16, bool)

	// Light & obelisk client-sync hooks.
	CopyLightFromDrawable(obj *server.Object, dst *[140]byte)
	ReadWriteColorLight(buf *[140]byte, version int16, rw func(unsafe.Pointer, uint32))
	ClampLegacyLight(buf *[140]byte)
	ObeliskOnMinimap(extent uint32) bool

	// Monster & NPC hooks.
	MonsterDefByTypeInd(typeInd int) *server.MonsterDef
	MonsterOnSpawnSpellcaster(obj *server.Object)
	MonsterIsZombie(obj *server.Object) bool
	SetNPCColor(obj *server.Object, slot byte, rgb unsafe.Pointer)
	ReadNPCVoiceSet(obj *server.Object)
	NPCEquipWeapon(npc, item *server.Object)
	NPCEquipArmor(npc, item *server.Object)
	NPCFinishLoad(npc *server.Object)
	SetPoisonData(obj *server.Object, power int)
	ReadShopItem(item unsafe.Pointer, version int)
	WriteShopItem(item unsafe.Pointer)
	AIActionIDByName(name string) int
	AIActionNameByID(id int) string
	StackActionIDByName(name string) int
	StackActionNameByID(id int) string
	StackActionArgCount(actID int) uint8
	StackActionArgKind(actID, argIdx int) uint32
	AssignIfGreater(val *int32, delta int32)
	CountMonsterBuffs(obj *server.Object) uint8
	FirstBuffID() int
	NextBuffID(id int) int
	TestUnitBuff(obj *server.Object, id int) bool
	BuffPower(obj *server.Object, id int) uint8
	BuffTimer(obj *server.Object, id int) uint32
	ApplyEnchantSpell(obj *server.Object, enc server.EnchantID, level int)
	ShieldDurSpell(obj *server.Object) *server.DurSpell
	GlyphTypeID() uint32
	NewPlayerTypeID() uint32

	// Direction lookup tables.
	DirectionToAngle(x, y uint32) int32
	IndexedDirection(dir int32) (x, y, ret int32)
}

// Codec implements all object XFer serialization/deserialization routines.
type Codec struct {
	h Host
}

// New creates an XFer codec bound to h.
func New(h Host) *Codec {
	return &Codec{h: h}
}
