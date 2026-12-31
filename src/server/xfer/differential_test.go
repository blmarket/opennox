package xfer

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type diffHost struct {
	cf              *cryptfile.CryptFile
	callocFail      bool
	flags           uint32
	frame           uint32
	switchToSolo    bool
	notMultiplayer  bool
	flag419EA0      bool
	typeByName      map[string]int
	typeNames       map[*server.Object]string
	tocToType       map[uint16]int
	newObjIndFn     func(ind int) *server.Object
	newObjByNameFn  func(name string) *server.Object
	freed           []*server.Object
	createdAt       []*server.Object
	pending         []*server.Object
	objs            []*server.Object
	byScriptID      map[int]*server.Object
	byNetCode       map[int]*server.Object
	unitDefDd10     int
	allowPlace      bool
	allowOwned      bool
	hasExt          bool
	nextScript      int
	callXFerFn      func(obj *server.Object) int
	saveObjFn       func(obj *server.Object) int
	kinds           map[string]Kind
	wallSize        Int2
	doorOffX        int32
	doorOffY        int32
	doorAttached    int
	shapeCalcCount  int
	wpByExtent      map[uint32]*server.Waypoint
	wpByIndex       map[uint32]*server.Waypoint
	setOnCount      int
	setOffCount     int
	unsetXStatus    uint32
	setXStatus      uint32
	animFrame       uint32
	ownedRefs       [][2]int32
	invPut          []*server.Object
	events          map[string]int32
	cbNames         map[int]string
	legacyScriptFn  func(cb *server.ScriptCallback)
	spells          map[string]int
	spellNames      map[int]string
	abilities       map[string]int
	abilityNames    map[int]string
	guides          map[string]int
	guideNames      map[int]string
	modByName       map[string]int
	modDescByID     map[int]uintptr
	lastItemMods    [5]uint32
	weaponDefDur    uint16
	weaponDefDurOK  bool
	armorDefDur     uint16
	armorDefDurOK   bool
	copyLightByte   byte
	clampLightCount int
	obeliskMinimap  bool
	monsterDef      *server.MonsterDef
	spawnSpellCast  int
	isZombie        bool
	npcColors       int
	voiceSetReads   int
	equippedWeapons []*server.Object
	equippedArmors  []*server.Object
	npcFinishLoads  int
	poisonSet       int
	shopReads       int
	shopWrites      int
	aiActions       map[string]int
	aiActionNames   map[int]string
	stackActions    map[string]int
	stackActionName map[int]string
	stackArgCount   map[int]uint8
	stackArgKinds   map[int][]uint32
	buffCount       uint8
	buffIDs         []int
	unitBuffs       map[int]bool
	buffPower       map[int]uint8
	buffTimer       map[int]uint32
	appliedEnchants []server.EnchantID
	shieldDur       *server.DurSpell
	glyphTypeID     uint32
	newPlayerTypeID uint32
	dirAngle        int32
	idxDirX         int32
	idxDirY         int32
	idxDirRet       int32
	pinned          [][]byte
}

func newDiffHost() *diffHost {
	return &diffHost{
		notMultiplayer:  true,
		unitDefDd10:     1,
		allowPlace:      true,
		allowOwned:      true,
		typeByName:      map[string]int{},
		typeNames:       map[*server.Object]string{},
		tocToType:       map[uint16]int{},
		byScriptID:      map[int]*server.Object{},
		byNetCode:       map[int]*server.Object{},
		kinds:           map[string]Kind{},
		wpByExtent:      map[uint32]*server.Waypoint{},
		wpByIndex:       map[uint32]*server.Waypoint{},
		events:          map[string]int32{},
		cbNames:         map[int]string{},
		spells:          map[string]int{},
		spellNames:      map[int]string{},
		abilities:       map[string]int{},
		abilityNames:    map[int]string{},
		guides:          map[string]int{},
		guideNames:      map[int]string{},
		modByName:       map[string]int{},
		modDescByID:     map[int]uintptr{},
		aiActions:       map[string]int{},
		aiActionNames:   map[int]string{},
		stackActions:    map[string]int{},
		stackActionName: map[int]string{},
		stackArgCount:   map[int]uint8{},
		stackArgKinds:   map[int][]uint32{},
		unitBuffs:       map[int]bool{},
		buffPower:       map[int]uint8{},
		buffTimer:       map[int]uint32{},
		glyphTypeID:     77,
		newPlayerTypeID: 88,
	}
}

func (h *diffHost) CryptFile() *cryptfile.CryptFile { return h.cf }
func (h *diffHost) Calloc(n, size uintptr) unsafe.Pointer {
	if h.callocFail {
		return nil
	}
	b := make([]byte, n*size)
	h.pinned = append(h.pinned, b)
	return unsafe.Pointer(&b[0])
}
func (h *diffHost) HasGameFlag(flag uint32) bool             { return (h.flags & flag) != 0 }
func (h *diffHost) GameFrame() uint32                        { return h.frame }
func (h *diffHost) IsSwitchToSolo() bool                     { return h.switchToSolo }
func (h *diffHost) IsNotMultiplayer() bool                   { return h.notMultiplayer }
func (h *diffHost) Flag419EA0() bool                         { return h.flag419EA0 }
func (h *diffHost) ObjectTypeIDByName(name string) int       { return h.typeByName[name] }
func (h *diffHost) ObjectTypeName(obj *server.Object) string { return h.typeNames[obj] }
func (h *diffHost) ObjectTOCtoTypeID(tocID uint16) int       { return h.tocToType[tocID] }
func (h *diffHost) NewObjectWithTypeInd(ind int) *server.Object {
	if h.newObjIndFn != nil {
		return h.newObjIndFn(ind)
	}
	return &server.Object{TypeInd: uint16(ind)}
}
func (h *diffHost) NewObjectByTypeID(name string) *server.Object {
	if h.newObjByNameFn != nil {
		return h.newObjByNameFn(name)
	}
	return &server.Object{}
}
func (h *diffHost) FreeObject(obj *server.Object) { h.freed = append(h.freed, obj) }
func (h *diffHost) CreateObjectAt(obj, parent *server.Object, x, y float32) {
	h.createdAt = append(h.createdAt, obj)
}
func (h *diffHost) AddObjectToPendingList(obj *server.Object) {
	h.pending = append(h.pending, obj)
}
func (h *diffHost) FirstObjectUninited() *server.Object {
	if len(h.objs) == 0 {
		return nil
	}
	return h.objs[0]
}
func (h *diffHost) NextObjectUninited(obj *server.Object) *server.Object {
	for i, o := range h.objs {
		if o == obj && i+1 < len(h.objs) {
			return h.objs[i+1]
		}
	}
	return nil
}
func (h *diffHost) ObjectByScriptID(id int) *server.Object     { return h.byScriptID[id] }
func (h *diffHost) ObjectByNetCode(code int) *server.Object    { return h.byNetCode[code] }
func (h *diffHost) UnitDefDd10(typeInd int) int                { return h.unitDefDd10 }
func (h *diffHost) UnitDefAllowPlace(typeInd int) bool         { return h.allowPlace }
func (h *diffHost) UnitDefAllowOwned(typeInd int) bool         { return h.allowOwned }
func (h *diffHost) HasExtendedObjData(obj *server.Object) bool { return h.hasExt }
func (h *diffHost) NextObjectScriptID() int                    { h.nextScript++; return h.nextScript }
func (h *diffHost) CallObjectXFer(obj *server.Object) int {
	if h.callXFerFn != nil {
		return h.callXFerFn(obj)
	}
	return 1
}
func (h *diffHost) SaveObject(obj *server.Object) int {
	if h.saveObjFn != nil {
		return h.saveObjFn(obj)
	}
	return 1
}
func (h *diffHost) XFerKindByTypeName(name string) Kind { return h.kinds[name] }
func (h *diffHost) MapWallSize() Int2                   { return h.wallSize }
func (h *diffHost) DoorOffset(angle int32) (int32, int32) {
	return h.doorOffX, h.doorOffY
}
func (h *diffHost) DoorAttachWall(obj *server.Object, gx, gy int32) { h.doorAttached++ }
func (h *diffHost) ShapeBoxCalc(shape *server.Shape)                { h.shapeCalcCount++ }
func (h *diffHost) WaypointByExtent(ext uint32) *server.Waypoint    { return h.wpByExtent[ext] }
func (h *diffHost) WaypointByIndex(idx uint32) *server.Waypoint     { return h.wpByIndex[idx] }
func (h *diffHost) ObjectSetOn(obj *server.Object)                  { h.setOnCount++ }
func (h *diffHost) ObjectSetOff(obj *server.Object)                 { h.setOffCount++ }
func (h *diffHost) UnitUnsetXStatus(obj *server.Object, mask uint32) {
	h.unsetXStatus = mask
}
func (h *diffHost) UnitSetXStatus(obj *server.Object, mask uint32) {
	h.setXStatus = mask
}
func (h *diffHost) MarkObjAnimFrame(obj *server.Object, frame uint32) {
	h.animFrame = frame
}
func (h *diffHost) AddOwnedScriptRef(ownerID, ownedID int32) {
	h.ownedRefs = append(h.ownedRefs, [2]int32{ownerID, ownedID})
}
func (h *diffHost) UnitGetHP(obj *server.Object) uint16          { return obj.HealthData.Cur }
func (h *diffHost) UnitSetHP(obj *server.Object, hp uint16)      { obj.HealthData.Cur = hp }
func (h *diffHost) InventoryFirst(obj *server.Object) *server.Object { return obj.InvFirstItem }
func (h *diffHost) InventoryNext(item *server.Object) *server.Object { return item.InvNextItem }
func (h *diffHost) InventoryPut(holder, item *server.Object, flags int) {
	h.invPut = append(h.invPut, item)
}
func (h *diffHost) ScriptIndexByEvent(name string) int32 { return h.events[name] }
func (h *diffHost) ScriptCallbackName(idx int) (string, bool) {
	v, ok := h.cbNames[idx]
	return v, ok
}
func (h *diffHost) ReadLegacyScript(cb *server.ScriptCallback) {
	if h.legacyScriptFn != nil {
		h.legacyScriptFn(cb)
	}
}
func (h *diffHost) SpellIDByName(name string) int     { return h.spells[name] }
func (h *diffHost) SpellNameByID(id int) string       { return h.spellNames[id] }
func (h *diffHost) AbilityIDByName(name string) int   { return h.abilities[name] }
func (h *diffHost) AbilityNameByID(id int) string     { return h.abilityNames[id] }
func (h *diffHost) GuideIDByName(name string) int     { return h.guides[name] }
func (h *diffHost) GuideNameByID(id int) string       { return h.guideNames[id] }
func (h *diffHost) ModifierIDByName(name string) int  { return h.modByName[name] }
func (h *diffHost) ModifierDescByID(id int) uintptr   { return h.modDescByID[id] }
func (h *diffHost) SetItemModifiers(obj *server.Object, attrs *[5]uint32) {
	h.lastItemMods = *attrs
}
func (h *diffHost) WeaponDefaultDurability(typeInd int) (uint16, bool) {
	return h.weaponDefDur, h.weaponDefDurOK
}
func (h *diffHost) ArmorDefaultDurability(typeInd int) (uint16, bool) {
	return h.armorDefDur, h.armorDefDurOK
}
func (h *diffHost) CopyLightFromDrawable(obj *server.Object, dst *[140]byte) {
	dst[0] = h.copyLightByte
}
func (h *diffHost) ReadWriteColorLight(buf *[140]byte, version int16, rw func(unsafe.Pointer, uint32)) {
	rw(unsafe.Pointer(&buf[0]), 4)
}
func (h *diffHost) ClampLegacyLight(buf *[140]byte)      { h.clampLightCount++ }
func (h *diffHost) ObeliskOnMinimap(extent uint32) bool  { return h.obeliskMinimap }
func (h *diffHost) MonsterDefByTypeInd(int) *server.MonsterDef { return h.monsterDef }
func (h *diffHost) MonsterOnSpawnSpellcaster(*server.Object)   { h.spawnSpellCast++ }
func (h *diffHost) MonsterIsZombie(*server.Object) bool        { return h.isZombie }
func (h *diffHost) SetNPCColor(*server.Object, byte, unsafe.Pointer) { h.npcColors++ }
func (h *diffHost) ReadNPCVoiceSet(*server.Object)                   { h.voiceSetReads++ }
func (h *diffHost) NPCEquipWeapon(npc, item *server.Object) {
	h.equippedWeapons = append(h.equippedWeapons, item)
}
func (h *diffHost) NPCEquipArmor(npc, item *server.Object) {
	h.equippedArmors = append(h.equippedArmors, item)
}
func (h *diffHost) NPCFinishLoad(*server.Object)              { h.npcFinishLoads++ }
func (h *diffHost) SetPoisonData(_ *server.Object, power int) { h.poisonSet = power }
func (h *diffHost) ReadShopItem(unsafe.Pointer, int)          { h.shopReads++ }
func (h *diffHost) WriteShopItem(unsafe.Pointer)              { h.shopWrites++ }
func (h *diffHost) AIActionIDByName(name string) int          { return h.aiActions[name] }
func (h *diffHost) AIActionNameByID(id int) string            { return h.aiActionNames[id] }
func (h *diffHost) StackActionIDByName(name string) int       { return h.stackActions[name] }
func (h *diffHost) StackActionNameByID(id int) string         { return h.stackActionName[id] }
func (h *diffHost) StackActionArgCount(actID int) uint8       { return h.stackArgCount[actID] }
func (h *diffHost) StackActionArgKind(actID, argIdx int) uint32 {
	if kinds := h.stackArgKinds[actID]; argIdx < len(kinds) {
		return kinds[argIdx]
	}
	return 0
}
func (h *diffHost) AssignIfGreater(val *int32, delta int32) {
	if *val != 0 {
		*val += delta
		if *val < 1 {
			*val = 1
		}
	}
}
func (h *diffHost) CountMonsterBuffs(*server.Object) uint8 { return h.buffCount }
func (h *diffHost) FirstBuffID() int {
	if len(h.buffIDs) == 0 {
		return -1
	}
	return h.buffIDs[0]
}
func (h *diffHost) NextBuffID(id int) int {
	for i, v := range h.buffIDs {
		if v == id && i+1 < len(h.buffIDs) {
			return h.buffIDs[i+1]
		}
	}
	return -1
}
func (h *diffHost) TestUnitBuff(_ *server.Object, id int) bool { return h.unitBuffs[id] }
func (h *diffHost) BuffPower(_ *server.Object, id int) uint8   { return h.buffPower[id] }
func (h *diffHost) BuffTimer(_ *server.Object, id int) uint32  { return h.buffTimer[id] }
func (h *diffHost) ApplyEnchantSpell(_ *server.Object, enc server.EnchantID, _ int) {
	h.appliedEnchants = append(h.appliedEnchants, enc)
}
func (h *diffHost) ShieldDurSpell(*server.Object) *server.DurSpell { return h.shieldDur }
func (h *diffHost) GlyphTypeID() uint32                            { return h.glyphTypeID }
func (h *diffHost) NewPlayerTypeID() uint32                        { return h.newPlayerTypeID }
func (h *diffHost) DirectionToAngle(uint32, uint32) int32          { return h.dirAngle }
func (h *diffHost) IndexedDirection(int32) (int32, int32, int32) {
	return h.idxDirX, h.idxDirY, h.idxDirRet
}

func openWriteFile(t *testing.T, h *diffHost) (*Codec, string, func()) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "data.bin")
	cf, err := cryptfile.OpenFile(p, cryptfile.WriteOnly, -1)
	require.NoError(t, err)
	h.cf = cf
	return New(h), p, func() { cf.Close() }
}

func openReadBytes(t *testing.T, h *diffHost, data []byte) (*Codec, func()) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "in.bin")
	require.NoError(t, os.WriteFile(p, data, 0644))
	cf, err := cryptfile.OpenFile(p, cryptfile.ReadOnly, -1)
	require.NoError(t, err)
	h.cf = cf
	return New(h), func() { cf.Close() }
}

func openReadFile(t *testing.T, h *diffHost, path string) (*Codec, func()) {
	t.Helper()
	cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	require.NoError(t, err)
	h.cf = cf
	return New(h), func() { cf.Close() }
}

type binBuf struct {
	bytes.Buffer
}

func (b *binBuf) u8(v uint8)   { b.WriteByte(v) }
func (b *binBuf) i16(v int16)  { _ = binary.Write(&b.Buffer, binary.LittleEndian, v) }
func (b *binBuf) u16(v uint16) { _ = binary.Write(&b.Buffer, binary.LittleEndian, v) }
func (b *binBuf) i32(v int32)  { _ = binary.Write(&b.Buffer, binary.LittleEndian, v) }
func (b *binBuf) u32(v uint32) { _ = binary.Write(&b.Buffer, binary.LittleEndian, v) }
func (b *binBuf) f32(v float32) {
	_ = binary.Write(&b.Buffer, binary.LittleEndian, v)
}
func (b *binBuf) str8(s string) {
	b.u8(uint8(len(s)))
	b.WriteString(s)
}

// writeMinimalObjData writes a valid ver>=40, subVer=64, hasExt=0 ReadWriteObjData payload.
func (b *binBuf) writeMinimalObjData(extent, scriptID uint32, x, y float32) {
	b.i16(64)
	b.u32(extent)
	b.u32(scriptID)
	b.f32(x)
	b.f32(y)
	b.u8(0) // hasExt = 0
}

// writeBadObjData writes a ReadWriteObjData payload with subVer=65 that fails ReadWriteObjData.
func (b *binBuf) writeBadObjData() {
	b.i16(65)
}

// writeOldObjData writes a minimal ReadObjectOldVer payload for ver < 40 (no subVer header).
func (b *binBuf) writeOldObjData(ver int32) {
	b.u32(1) // extent
	b.u32(0) // flags
	b.i32(0) // ix
	b.i32(0) // iy
	if ver >= 10 {
		b.u8(0) // id len
	}
	if ver >= 20 {
		b.u8(0) // team
	}
	if ver >= 30 {
		b.u8(0) // invCnt
	}
}

func makeModEff(name string) (*server.ModifierEff, []byte) {
	nb := append([]byte(name), 0)
	mod := &server.ModifierEff{}
	*(**byte)(unsafe.Pointer(mod)) = &nb[0]
	return mod, nb
}

func TestDifferentialTypesAndHelpers(t *testing.T) {
	// WeaponUse.Restore: normal & restricted rejections
	w := WeaponUse{Current: 5, Limit: 10, Value: 100}
	w.Restore(4, 10, 80, true)
	require.Equal(t, WeaponUse{Current: 4, Limit: 10, Value: 80}, w)

	w.Restore(11, 10, 50, true) // current > Limit
	require.Equal(t, byte(0), w.Current)
	require.Equal(t, int32(0), w.Value)

	w = WeaponUse{Current: 5, Limit: 10, Value: 100}
	w.Restore(5, 9, 50, false) // unrestricted allows changing limit
	require.Equal(t, byte(9), w.Limit)

	// Map helpers
	obj := &server.Object{Extent: 12}
	AssignMapExtent(obj, 99)
	require.Equal(t, 12, obj.ScriptIDVal)
	require.Equal(t, uint32(99), obj.Extent)
	require.Equal(t, uint32(0), MapTargetExtent(nil))
	require.Equal(t, uint32(99), MapTargetExtent(obj))

	pt := types.Pointf{X: 10, Y: 20}
	TranslatePoint(&pt, -3, 7)
	require.Equal(t, types.Pointf{X: 7, Y: 27}, pt)

	flags := make([]byte, 4)
	require.False(t, SetRewardFlag(flags, 0))
	require.False(t, SetRewardFlag(flags, 4))
	require.True(t, SetRewardFlag(flags, 2))
	require.Equal(t, byte(1), flags[2])

	require.Nil(t, GeneratorScript(nil, 0))
	var ed server.ObjectEditData
	require.Equal(t, &ed.Handlers[3][0], GeneratorScript(&ed, 3))

	// C string slice helpers
	require.Equal(t, 0, cStrLen(nil))
	require.Equal(t, 3, cStrLenSlice([]byte{'a', 'b', 'c'}))
	require.Equal(t, 2, cStrLenSlice([]byte{'a', 'b', 0, 'd'}))
	require.Equal(t, "ab", goStringSlice([]byte{'a', 'b', 0, 'd'}))
	copyZeroSlice(nil, "ignored")
	var dst [4]byte
	copyZeroSlice(dst[:], "abcdef")
	require.Equal(t, "abc", goStringSlice(dst[:]))

	// DirectionToAngle, IndexedDirection, rw edge cases (n==0, EOF)
	h := newDiffHost()
	h.dirAngle = 123
	h.idxDirX, h.idxDirY, h.idxDirRet = -1, 1, 7
	c, closeR := openReadBytes(t, h, nil)
	defer closeR()
	require.Equal(t, int32(123), c.DirectionToAngle(1, 2))
	var outDir Int2
	require.Equal(t, int32(7), c.IndexedDirection(4, &outDir))
	require.Equal(t, Int2{X: -1, Y: 1}, outDir)
	require.Equal(t, 1, c.rw(nil, 0))
	var v uint32
	require.Equal(t, 0, c.rw(unsafe.Pointer(&v), 4)) // EOF
}

func TestDifferentialCoreInventoryPlaceAndObjData(t *testing.T) {
	// ReadInventory: count<=0, ver<0x3C (unknown & valid), ver>=0x3C (unknown & valid, nil obj, xfer fail, 2 items)
	h := newDiffHost()
	c, closeR := openReadBytes(t, h, nil)
	require.Equal(t, 1, c.ReadInventory(0x3C, &server.Object{}, 0))
	closeR()

	// ver < 0x3C unknown type
	var b binBuf
	b.str8("UnknownItem")
	c, closeR = openReadBytes(t, h, b.Bytes())
	require.Equal(t, 0, c.ReadInventory(0x30, &server.Object{}, 1))
	closeR()

	// ver < 0x3C valid item
	b.Reset()
	b.str8("Sword")
	b.u32(0x11223344) // crc
	h.typeByName["Sword"] = 5
	holder := &server.Object{}
	c, closeR = openReadBytes(t, h, b.Bytes())
	require.Equal(t, 1, c.ReadInventory(0x30, holder, 1))
	require.NotNil(t, holder.InvFirstItem)
	closeR()

	// ver >= 0x3C unknown toc
	b.Reset()
	b.u16(99)
	c, closeR = openReadBytes(t, h, b.Bytes())
	require.Equal(t, 0, c.ReadInventory(0x3C, &server.Object{}, 1))
	closeR()

	// ver >= 0x3C NewObjectWithTypeInd nil
	b.Reset()
	b.u16(1)
	b.u32(0)
	h.tocToType[1] = 10
	h.newObjIndFn = func(int) *server.Object { return nil }
	c, closeR = openReadBytes(t, h, b.Bytes())
	require.Equal(t, 0, c.ReadInventory(0x3C, &server.Object{}, 1))
	closeR()
	h.newObjIndFn = nil

	// ver >= 0x3C CallObjectXFer == 0
	b.Reset()
	b.u16(1)
	b.u32(0)
	h.callXFerFn = func(*server.Object) int { return 0 }
	c, closeR = openReadBytes(t, h, b.Bytes())
	require.Equal(t, 0, c.ReadInventory(0x3C, &server.Object{}, 1))
	closeR()
	h.callXFerFn = nil

	// ver >= 0x3C 2 items (exercises prevFirst != nil) + finishInventory failure
	b.Reset()
	b.u16(1)
	b.u32(0)
	b.u16(1)
	b.u32(0)
	holder2 := &server.Object{Field34: 2}
	c, closeR = openReadBytes(t, h, b.Bytes())
	require.Equal(t, 1, c.finishInventory(0x3C, holder2, 55))
	require.Equal(t, uint32(55), holder2.Field34)
	require.NotNil(t, holder2.InvFirstItem)
	require.NotNil(t, holder2.InvFirstItem.InvNextItem)
	require.Equal(t, holder2.InvFirstItem, holder2.InvFirstItem.InvNextItem.Field125)
	closeR()

	// finishInventory failure path
	b.Reset()
	b.u16(999) // unknown toc
	holderFail := &server.Object{Field34: 1}
	c, closeR = openReadBytes(t, h, b.Bytes())
	require.Equal(t, 0, c.finishInventory(0x3C, holderFail, 55))
	closeR()

	// PlaceLoadedObject: all 4 branches
	hPlace := newDiffHost()
	hPlace.wallSize = Int2{X: 1, Y: 2}
	hPlace.flags = 0x400000
	cPlace := New(hPlace)
	objP := &server.Object{PosVec: types.Pointf{X: 100, Y: 200}}
	require.Equal(t, 1, cPlace.PlaceLoadedObject(objP, nil, &Int2{X: 10, Y: 20}))
	require.Len(t, hPlace.pending, 1)

	hPlace.flags = 0
	hPlace.unitDefDd10 = 1
	hPlace.allowPlace = true
	require.Equal(t, 1, cPlace.PlaceLoadedObject(&server.Object{}, nil, nil))
	require.Len(t, hPlace.createdAt, 1)

	hPlace.allowPlace = false
	invItem1 := &server.Object{}
	objNoPlace := &server.Object{InvFirstItem: invItem1}
	require.Equal(t, 0, cPlace.PlaceLoadedObject(objNoPlace, nil, nil))
	require.Len(t, hPlace.freed, 2)

	hPlace.unitDefDd10 = 0
	invItem2 := &server.Object{}
	objNoDd10 := &server.Object{InvFirstItem: invItem2}
	require.Equal(t, 0, cPlace.PlaceLoadedObject(objNoDd10, nil, nil))
	require.Len(t, hPlace.freed, 4)

	// ReadObjectOldVer: write and read across subVer < 4, subVer 4, subVer 5, Calloc nil
	hOld := newDiffHost()
	cW, pOld, closeW := openWriteFile(t, hOld)
	idBytes := append([]byte("oldObj"), 0)
	owned1 := &server.Object{ScriptIDVal: 77}
	inv1 := &server.Object{}
	srcOld := &server.Object{
		Extent:       10,
		ObjFlags:     object.Flags(0x1000040),
		PosVec:       types.Pointf{X: 12, Y: 34},
		IDPtr:        unsafe.Pointer(&idBytes[0]),
		TeamVal:      server.ObjectTeam{ID: 3},
		InvFirstItem: inv1,
		ScriptIDVal:  0,
		Field129:     owned1,
		Field5:       0x5E,
	}
	require.Equal(t, 1, cW.ReadObjectOldVer(srcOld, 5, 40))
	closeW()

	// Read back subVer=5, ver=40 (float pos, ObjectSetOn, NextObjectScriptID, uint16 owned cnt)
	cR, closeRF := openReadFile(t, hOld, pOld)
	dstOld := &server.Object{ObjFlags: 0x40}
	require.Equal(t, 1, cR.ReadObjectOldVer(dstOld, 5, 40))
	require.Equal(t, 1, hOld.setOnCount)
	require.Equal(t, 1, dstOld.ScriptIDVal)
	require.Equal(t, uint32(1), dstOld.Field34)
	require.Equal(t, [][2]int32{{1, 77}}, hOld.ownedRefs)
	closeRF()

	// ReadObjectOldVer: subVer=3, ver=40 (int32 pos, ObjectSetOff, uint32 owned cnt, xstatus)
	b.Reset()
	b.u32(2)         // extent
	b.u32(0)         // flags (bit 0x1000000 clear -> ObjectSetOff)
	b.i32(15)        // ix
	b.i32(25)        // iy
	b.str8("ab")     // id
	b.u8(2)          // team
	b.u8(0)          // invCnt
	b.u32(50)        // scriptID
	b.u32(1)         // owned cnt32 (subVer < 5)
	b.i32(88)        // ownedID
	b.u32(0x12)      // xs
	c, closeR = openReadBytes(t, hOld, b.Bytes())
	dstOld2 := &server.Object{}
	require.Equal(t, 1, c.ReadObjectOldVer(dstOld2, 3, 40))
	require.Equal(t, float32(15), dstOld2.PosVec.X)
	require.Equal(t, 1, hOld.setOffCount)
	closeR()

	// ReadObjectOldVer: Calloc failure returns 0
	b.Reset()
	b.u32(2)
	b.u32(0)
	b.i32(0)
	b.i32(0)
	b.str8("abc")
	hOld.callocFail = true
	c, closeR = openReadBytes(t, hOld, b.Bytes())
	require.Equal(t, 0, c.ReadObjectOldVer(&server.Object{}, 3, 10))
	closeR()
	hOld.callocFail = false

	// ReadWriteObjData: full extended write + read round trip (subVer 64)
	hExt := newDiffHost()
	hExt.hasExt = true
	hExt.frame = 100
	hExt.events["OnPick"] = 5
	hExt.cbNames[5] = "OnPick"
	cW, pExt, closeW := openWriteFile(t, hExt)
	var ed server.ObjectEditData
	copy(ed.Handlers[0][:], "OnPick\x00")
	srcExt := &server.Object{
		Extent:       22,
		ScriptIDVal:  0,
		PosVec:       types.Pointf{X: 3.5, Y: 4.5},
		ObjFlags:     object.Flags(0x1400040), // 0x1000000 | 0x400000 | 0x40
		IDPtr:        unsafe.Pointer(&idBytes[0]),
		TeamVal:      server.ObjectTeam{ID: 1},
		InvFirstItem: inv1,
		Field129:     owned1,
		Field5:       0x5E,
		Field34:      150, // delta = 150 - 100 = 50 > 0
		Field189:     &ed,
		ScriptPickup: server.ScriptCallback{Func: 5, Flags: 9},
	}
	require.Equal(t, 1, cW.ReadWriteObjData(srcExt, 60))
	closeW()

	cR, closeRF = openReadFile(t, hExt, pExt)
	dstExt := &server.Object{ObjFlags: 0x400040, Field189: &server.ObjectEditData{}}
	require.Equal(t, 1, cR.ReadWriteObjData(dstExt, 60))
	require.Equal(t, uint32(50), dstExt.Field32)
	require.Equal(t, int32(5), dstExt.ScriptPickup.Func)
	closeRF()

	// ReadWriteObjData: subVer > 64 -> 0, ver < 40 -> OldVer, ObjectSetOff, Calloc nil -> 0, ScriptHandler fail -> 0
	b.Reset()
	b.i16(65)
	c, closeR = openReadBytes(t, hExt, b.Bytes())
	require.Equal(t, 0, c.ReadWriteObjData(&server.Object{}, 60))
	closeR()

	b.Reset()
	b.writeOldObjData(30)
	c, closeR = openReadBytes(t, hExt, b.Bytes())
	require.Equal(t, 1, c.ReadWriteObjData(&server.Object{}, 30))
	closeR()

	// Extended read with ObjectSetOff + Calloc nil
	b.Reset()
	b.i16(64)
	b.u32(1)
	b.u32(1)
	b.f32(0)
	b.f32(0)
	b.u8(1)     // hasExt
	b.u32(0)    // savedFlags (bit 0x1000000 clear -> ObjectSetOff)
	b.str8("x") // triggers Calloc
	hExt.callocFail = true
	c, closeR = openReadBytes(t, hExt, b.Bytes())
	require.Equal(t, 0, c.ReadWriteObjData(&server.Object{}, 60))
	closeR()
	hExt.callocFail = false

	// Extended read with subVer 63 failing ReadWriteScriptHandler (handler ver = 2 > 1)
	b.Reset()
	b.i16(63)
	b.u32(1)
	b.u32(1)
	b.f32(0)
	b.f32(0)
	b.u8(1) // hasExt
	b.u32(0)
	b.u8(0) // slen
	b.u8(0) // team
	b.u8(0) // inv
	b.u16(0) // owned
	b.u32(0) // xs
	b.i16(2) // script handler ver > 1 -> returns 0
	c, closeR = openReadBytes(t, hExt, b.Bytes())
	require.Equal(t, 0, c.ReadWriteObjData(&server.Object{}, 60))
	closeR()

	// ReadLegacyScriptHandler: write -> 0, read with 0x400000 -> 1, read without -> Func=-1, 0
	hLeg := newDiffHost()
	cW, _, closeW = openWriteFile(t, hLeg)
	require.Equal(t, 0, cW.ReadLegacyScriptHandler(&server.ScriptCallback{}))
	closeW()

	hLeg.flags = 0x400000
	c, closeR = openReadBytes(t, hLeg, nil)
	require.Equal(t, 1, c.ReadLegacyScriptHandler(&server.ScriptCallback{}))
	closeR()

	hLeg.flags = 0
	cbLeg := server.ScriptCallback{Func: 9}
	c, closeR = openReadBytes(t, hLeg, nil)
	require.Equal(t, 0, c.ReadLegacyScriptHandler(&cbLeg))
	require.Equal(t, int32(-1), cbLeg.Func)
	closeR()

	// ReadWriteScriptHandler: all branches
	hScr := newDiffHost()
	// ver > 1 -> 0
	b.Reset()
	b.i16(2)
	c, closeR = openReadBytes(t, hScr, b.Bytes())
	require.Equal(t, 0, c.ReadWriteScriptHandler(&server.ScriptCallback{}, nil))
	closeR()

	// slen >= 0x400 -> 0
	b.Reset()
	b.i16(1)
	b.u32(0x400)
	c, closeR = openReadBytes(t, hScr, b.Bytes())
	require.Equal(t, 0, c.ReadWriteScriptHandler(&server.ScriptCallback{}, nil))
	closeR()

	// flag 0x600000 write (nameBuf non-nil & nil) and read (nameBuf non-nil)
	hScr.flags = 0x600000
	var nameSrc [32]byte
	copy(nameSrc[:], "EvtA\x00")
	cW, pScr, closeW := openWriteFile(t, hScr)
	require.Equal(t, 1, cW.ReadWriteScriptHandler(&server.ScriptCallback{Flags: 3}, &nameSrc[0]))
	require.Equal(t, 1, cW.ReadWriteScriptHandler(&server.ScriptCallback{Flags: 4}, nil))
	closeW()

	cR, closeRF = openReadFile(t, hScr, pScr)
	var nameDst [32]byte
	var cbOut1, cbOut2 server.ScriptCallback
	require.Equal(t, 1, cR.ReadWriteScriptHandler(&cbOut1, &nameDst[0]))
	require.Equal(t, "EvtA", goStringSlice(nameDst[:]))
	require.Equal(t, 1, cR.ReadWriteScriptHandler(&cbOut2, nil))
	require.Equal(t, uint32(4), cbOut2.Flags)
	closeRF()

	// Non-0x600000 write with Func == -1 and Func with missing cbName
	hScr.flags = 0
	cW, _, closeW = openWriteFile(t, hScr)
	require.Equal(t, 1, cW.ReadWriteScriptHandler(&server.ScriptCallback{Func: -1}, nil))
	require.Equal(t, 1, cW.ReadWriteScriptHandler(&server.ScriptCallback{Func: 999}, nil))
	closeW()

	// InterestingXFer: all Kinds
	hInt := newDiffHost()
	hInt.wallSize = Int2{X: 1, Y: 1}
	targetObj := &server.Object{Extent: 10}
	elevData := server.ElevatorUpdateData{Field_2: 10}
	elevObj := &server.Object{Extent: 1, UpdateData: unsafe.Pointer(&elevData)}
	shaftData := server.ElevatorUpdateData{Field_2: 10}
	shaftObj := &server.Object{Extent: 2, UpdateData: unsafe.Pointer(&shaftData)}
	transData := TransporterLink{Extent: 10}
	transObj := &server.Object{Extent: 3, UpdateData: unsafe.Pointer(&transData)}
	holeData := HoleDestination{X: 100, Y: 100}
	holeObj := &server.Object{Extent: 4, CollideData: unsafe.Pointer(&holeData)}
	exitData := ExitDestination{Pos: types.Pointf{X: 50, Y: 60}}
	exitObj := &server.Object{Extent: 5, CollideData: unsafe.Pointer(&exitData)}
	moverData := server.MoverUpdateData{Field_2: 7, Field_8: 10}
	moverObj := &server.Object{Extent: 6, UpdateData: unsafe.Pointer(&moverData)}
	glyphData := server.GlyphInitData{}
	glyphData.SpellArg.Pos = types.Pointf{X: 10, Y: 20}
	glyphObj := &server.Object{Extent: 7, InitData: unsafe.Pointer(&glyphData)}
	otherObj := &server.Object{Extent: 8}

	hInt.objs = []*server.Object{targetObj, elevObj, shaftObj, transObj, holeObj, exitObj, moverObj, glyphObj, otherObj}
	hInt.byScriptID[10] = targetObj
	hInt.wpByExtent[7] = &server.Waypoint{Index: 42}
	hInt.typeNames = map[*server.Object]string{
		targetObj: "Other",
		elevObj:   "Elev",
		shaftObj:  "Shaft",
		transObj:  "Trans",
		holeObj:   "Hole",
		exitObj:   "Exit",
		moverObj:  "Mover",
		glyphObj:  "Glyph",
		otherObj:  "Other",
	}
	hInt.kinds = map[string]Kind{
		"Elev":  KindElevator,
		"Shaft": KindElevatorShaft,
		"Trans": KindTransporter,
		"Hole":  KindHole,
		"Exit":  KindExit,
		"Mover": KindMover,
		"Glyph": KindGlyph,
		"Other": KindOther,
	}
	nextExt := New(hInt).InterestingXFer(&Int2{X: 30, Y: 40}, 100)
	require.Equal(t, int32(109), nextExt)
	require.Equal(t, targetObj, elevData.Target)
	require.Equal(t, uint32(100), elevData.Field_2)
	require.Equal(t, uint32(100), transData.Extent)
	require.Equal(t, int32(42), moverData.Field_2)
	require.Equal(t, uint32(100), moverData.Field_8)
}

func TestDifferentialObjectsXFer(t *testing.T) {
	h := newDiffHost()
	h.spells["SPELL_FIREBALL"] = 3
	h.spellNames[3] = "SPELL_FIREBALL"
	h.doorOffX, h.doorOffY = 46, 46
	h.copyLightByte = 0x5A

	// Helper to check version-too-high and bad-objdata rejections for any XFer function
	checkRejects := func(name string, maxVer int16, fn func(*Codec, *server.Object) int, mkObj func() *server.Object) {
		t.Helper()
		var b binBuf
		b.i16(maxVer + 1)
		c, closeR := openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, fn(c, mkObj()), "%s ver>max", name)
		closeR()

		b.Reset()
		b.i16(maxVer)
		b.writeBadObjData()
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, fn(c, mkObj()), "%s bad objdata", name)
		closeR()
	}

	// 1. XFerSpellPagePedestal
	{
		mk := func() *server.Object { v := uint32(7); return &server.Object{CollideData: unsafe.Pointer(&v)} }
		checkRejects("Pedestal", 60, (*Codec).XFerSpellPagePedestal, mk)

		cW, p, closeW := openWriteFile(t, h)
		v := uint32(99)
		require.Equal(t, 1, cW.XFerSpellPagePedestal(&server.Object{CollideData: unsafe.Pointer(&v)}))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		var outV uint32
		require.Equal(t, 1, cR.XFerSpellPagePedestal(&server.Object{CollideData: unsafe.Pointer(&outV)}))
		require.Equal(t, uint32(99), outV)
		closeR()
	}

	// 2. XFerReadable
	{
		mk := func() *server.Object {
			var rt ReadableText
			return &server.Object{UseData: server.UseDataPtr{Ptr: unsafe.Pointer(&rt)}}
		}
		checkRejects("Readable", 60, (*Codec).XFerReadable, mk)

		cW, p, closeW := openWriteFile(t, h)
		var rt ReadableText
		copy(rt.Text[:], "Hello sign\x00")
		require.Equal(t, 1, cW.XFerReadable(&server.Object{UseData: server.UseDataPtr{Ptr: unsafe.Pointer(&rt)}}))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		var rtOut ReadableText
		rtOut.Field256 = 9
		require.Equal(t, 1, cR.XFerReadable(&server.Object{UseData: server.UseDataPtr{Ptr: unsafe.Pointer(&rtOut)}}))
		require.Equal(t, "Hello sign", goStringSlice(rtOut.Text[:]))
		require.Equal(t, uint32(0), rtOut.Field256)
		closeR()

		// slen > 256 -> 0
		var b binBuf
		b.i16(60)
		b.writeMinimalObjData(1, 1, 0, 0)
		b.u32(257)
		c, closeR := openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerReadable(mk()))
		closeR()

		// ver < 2 read
		b.Reset()
		b.i16(1)
		b.writeOldObjData(1)
		b.u8(0)
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.Equal(t, 1, c.XFerReadable(mk()))
		closeR()
	}

	// 3. XFerExit
	{
		mk := func() *server.Object {
			var ex ExitDestination
			return &server.Object{CollideData: unsafe.Pointer(&ex)}
		}
		checkRejects("Exit", 60, (*Codec).XFerExit, mk)

		cW, p, closeW := openWriteFile(t, h)
		ex := ExitDestination{Pos: types.Pointf{X: 11, Y: 22}}
		copy(ex.Name[:], "next.map\x00")
		require.Equal(t, 1, cW.XFerExit(&server.Object{CollideData: unsafe.Pointer(&ex)}))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		var exOut ExitDestination
		require.Equal(t, 1, cR.XFerExit(&server.Object{CollideData: unsafe.Pointer(&exOut)}))
		require.Equal(t, "next.map", goStringSlice(exOut.Name[:]))
		require.Equal(t, types.Pointf{X: 11, Y: 22}, exOut.Pos)
		closeR()

		// slen > 80 -> 0
		var b binBuf
		b.i16(60)
		b.writeMinimalObjData(1, 1, 0, 0)
		b.u32(81)
		c, closeR := openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerExit(mk()))
		closeR()

		// ver < 2 read NUL terminated
		b.Reset()
		b.i16(1)
		b.writeOldObjData(1)
		b.WriteString("m1\x00")
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.Equal(t, 1, c.XFerExit(mk()))
		closeR()

		// ver < 2 read 80 non-NUL bytes -> 0
		b.Reset()
		b.i16(1)
		b.writeOldObjData(1)
		b.Write(bytes.Repeat([]byte{'A'}, 80))
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerExit(mk()))
		closeR()
	}

	// 4. XFerDoor
	{
		mk := func() *server.Object {
			var d server.DoorUpdateData
			return &server.Object{UpdateData: unsafe.Pointer(&d)}
		}
		checkRejects("Door", 60, (*Codec).XFerDoor, mk)

		cW, p, closeW := openWriteFile(t, h)
		d := server.DoorUpdateData{Angle: 4, Lock: 2, TargetAngle: 8}
		require.Equal(t, 1, cW.XFerDoor(&server.Object{PosVec: types.Pointf{X: 23, Y: 46}, UpdateData: unsafe.Pointer(&d)}))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		var dOut server.DoorUpdateData
		require.Equal(t, 1, cR.XFerDoor(&server.Object{UpdateData: unsafe.Pointer(&dOut)}))
		require.Equal(t, uint32(8), dOut.TargetAngle)
		require.Equal(t, byte(2), dOut.Lock)
		closeR()

		// ver < 41 read
		var b binBuf
		b.i16(40)
		b.writeMinimalObjData(1, 1, 0, 0)
		b.i32(4) // angle
		b.i32(1) // lock
		c, closeR := openReadBytes(t, h, b.Bytes())
		var dOld server.DoorUpdateData
		require.Equal(t, 1, c.XFerDoor(&server.Object{UpdateData: unsafe.Pointer(&dOld)}))
		require.Equal(t, uint32(4), dOld.TargetAngle)
		closeR()
	}

	// 5. XFerTrigger
	{
		mk := func() *server.Object {
			var td server.TriggerUpdateData
			return &server.Object{UpdateData: unsafe.Pointer(&td)}
		}
		checkRejects("Trigger", 61, (*Codec).XFerTrigger, mk)

		cW, p, closeW := openWriteFile(t, h)
		td := server.TriggerUpdateData{Field0: 1, Field8: 2, Field9: 3, Field44: 4, Field48: 5, Field52: 6, Field53: 7}
		src := &server.Object{
			Shape:      server.Shape{Box: server.ShapeBox{W: 30, H: 80}},
			Field33:    99,
			Field189:   &server.ObjectEditData{},
			UpdateData: unsafe.Pointer(&td),
		}
		require.Equal(t, 1, cW.XFerTrigger(src))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		var tdOut server.TriggerUpdateData
		dst := &server.Object{UpdateData: unsafe.Pointer(&tdOut)}
		require.Equal(t, 1, cR.XFerTrigger(dst))
		require.Equal(t, float32(30), dst.Shape.Box.W)
		require.Equal(t, float32(60), dst.Shape.Box.H) // clamped to 60
		require.Equal(t, uint32(99), h.animFrame)
		closeR()

		// Legacy ver 2 read (<3, <21, <31, <41)
		var b binBuf
		b.i16(2)
		b.writeOldObjData(2)
		b.i32(10) // w
		b.i32(20) // h
		b.Write(make([]byte, 9)) // 3x3 bytes colors
		b.u32(0) // Field0
		// 2 legacy script handlers (read nothing in stub)
		// 4 skip lists (ver < 31)
		for k := 0; k < 4; k++ {
			b.u8(1)
			b.u32(0)
		}
		b.u32(11) // Field44
		b.u32(22) // Field48
		c, closeR := openReadBytes(t, h, b.Bytes())
		require.Equal(t, 1, c.XFerTrigger(mk()))
		closeR()
	}

	// 6. XFerHole
	{
		mk := func() *server.Object {
			var hd HoleDestination
			return &server.Object{CollideData: unsafe.Pointer(&hd)}
		}
		checkRejects("Hole", 60, (*Codec).XFerHole, mk)

		cW, p, closeW := openWriteFile(t, h)
		hd := HoleDestination{X: 10, Y: 20, Field16: 30, Field20: 40, Field24: 50}
		require.Equal(t, 1, cW.XFerHole(&server.Object{CollideData: unsafe.Pointer(&hd), Field189: &server.ObjectEditData{}}))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		var hdOut HoleDestination
		require.Equal(t, 1, cR.XFerHole(&server.Object{CollideData: unsafe.Pointer(&hdOut)}))
		require.Equal(t, uint32(50), hdOut.Field24)
		require.Equal(t, uint32(10), hdOut.X)
		closeR()

		// ver 40 (<41 and <42)
		var b binBuf
		b.i16(40)
		b.writeMinimalObjData(1, 1, 0, 0)
		b.u32(7)
		b.u32(8)
		c, closeR := openReadBytes(t, h, b.Bytes())
		var hdOld HoleDestination
		hdOld.Field24 = 99
		require.Equal(t, 1, c.XFerHole(&server.Object{CollideData: unsafe.Pointer(&hdOld)}))
		require.Equal(t, uint32(0), hdOld.Field24)
		require.Equal(t, int32(-1), hdOld.Script.Func)
		closeR()
	}

	// 7. XFerTransporter
	{
		mk := func() *server.Object {
			var tl TransporterLink
			return &server.Object{UpdateData: unsafe.Pointer(&tl)}
		}
		checkRejects("Transporter", 60, (*Codec).XFerTransporter, mk)

		cW, p, closeW := openWriteFile(t, h)
		tl1 := TransporterLink{Target: &server.Object{}, Extent: 42}
		tl2 := TransporterLink{Target: nil, Extent: 42}
		require.Equal(t, 1, cW.XFerTransporter(&server.Object{UpdateData: unsafe.Pointer(&tl1)}))
		require.Equal(t, 1, cW.XFerTransporter(&server.Object{UpdateData: unsafe.Pointer(&tl2)}))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		var out1, out2 TransporterLink
		require.Equal(t, 1, cR.XFerTransporter(&server.Object{UpdateData: unsafe.Pointer(&out1)}))
		require.Equal(t, 1, cR.XFerTransporter(&server.Object{UpdateData: unsafe.Pointer(&out2)}))
		require.Equal(t, uint32(42), out1.Extent)
		require.Equal(t, uint32(0), out2.Extent)
		closeR()
	}

	// 8. XFerElevator & XFerElevatorShaft
	{
		mk := func() *server.Object {
			var ed server.ElevatorUpdateData
			return &server.Object{UpdateData: unsafe.Pointer(&ed)}
		}
		checkRejects("Elevator", 61, (*Codec).XFerElevator, mk)
		checkRejects("ElevatorShaft", 60, (*Codec).XFerElevatorShaft, mk)

		cW, p, closeW := openWriteFile(t, h)
		ed := server.ElevatorUpdateData{Field_2: 5, Field_3: 2, Field_4: 9}
		require.Equal(t, 1, cW.XFerElevator(&server.Object{UpdateData: unsafe.Pointer(&ed)}))
		require.Equal(t, 1, cW.XFerElevatorShaft(&server.Object{UpdateData: unsafe.Pointer(&ed)}))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		var out1, out2 server.ElevatorUpdateData
		require.Equal(t, 1, cR.XFerElevator(&server.Object{UpdateData: unsafe.Pointer(&out1)}))
		require.Equal(t, 1, cR.XFerElevatorShaft(&server.Object{UpdateData: unsafe.Pointer(&out2)}))
		require.Equal(t, uint32(9), out1.Field_4)
		require.Equal(t, uint32(5), out2.Field_2)
		closeR()
	}

	// 9. XFerMover
	{
		mk := func() *server.Object {
			var md server.MoverUpdateData
			return &server.Object{UpdateData: unsafe.Pointer(&md)}
		}
		checkRejects("Mover", 60, (*Codec).XFerMover, mk)

		wp1 := &server.Waypoint{Index: 11}
		wp2 := &server.Waypoint{Index: 22}
		cW, p, closeW := openWriteFile(t, h)
		md := server.MoverUpdateData{
			Field_0: 1, Field_1: 2, Field_2: 3, Field_8: 4,
			Field_3: uint32(uintptr(unsafe.Pointer(wp1))),
			Field_5: uint32(uintptr(unsafe.Pointer(wp2))),
		}
		require.Equal(t, 1, cW.XFerMover(&server.Object{SpeedBase: 1.5, SpeedCur: 2.5, UpdateData: unsafe.Pointer(&md)}))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		var mdOut server.MoverUpdateData
		dst := &server.Object{UpdateData: unsafe.Pointer(&mdOut)}
		require.Equal(t, 1, cR.XFerMover(dst))
		require.Equal(t, uint32(11), mdOut.Field_4)
		require.Equal(t, uint32(22), mdOut.Field_6)
		require.Equal(t, float32(1.5), dst.SpeedBase)
		closeR()
	}

	// 10. XFerGlyph
	{
		mk := func() *server.Object {
			var gd server.GlyphInitData
			return &server.Object{InitData: unsafe.Pointer(&gd)}
		}
		checkRejects("Glyph", 60, (*Codec).XFerGlyph, mk)

		cW, p, closeW := openWriteFile(t, h)
		gd := server.GlyphInitData{SpellsCnt: 2, Spells: [5]uint32{3, 0}}
		gd.SpellArg.Pos = types.Pointf{X: 5, Y: 6}
		require.Equal(t, 1, cW.XFerGlyph(&server.Object{Direction1: 4, InitData: unsafe.Pointer(&gd)}))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		var gdOut server.GlyphInitData
		dst := &server.Object{InitData: unsafe.Pointer(&gdOut)}
		require.Equal(t, 1, cR.XFerGlyph(dst))
		require.Equal(t, uint32(3), gdOut.Spells[0])
		require.Equal(t, server.Dir16(4), dst.Direction2)
		closeR()

		// cnt > 5 -> 0
		var b binBuf
		b.i16(60)
		b.writeMinimalObjData(1, 1, 0, 0)
		b.u8(1)
		b.f32(0)
		b.f32(0)
		b.u8(6) // > 5
		c, closeR := openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerGlyph(mk()))
		closeR()

		// ver < 31 read (<41 unused u32 + 20-byte raw spells)
		b.Reset()
		b.i16(30)
		b.writeOldObjData(30)
		b.u32(0) // unused (ver < 41)
		b.u8(2)  // dir
		b.f32(1)
		b.f32(2)
		b.u8(1) // cnt
		b.u32(7)
		b.u32(0)
		b.u32(0)
		b.u32(0)
		b.u32(0)
		c, closeR = openReadBytes(t, h, b.Bytes())
		var gdOld server.GlyphInitData
		require.Equal(t, 1, c.XFerGlyph(&server.Object{InitData: unsafe.Pointer(&gdOld)}))
		require.Equal(t, uint32(7), gdOld.Spells[0])
		closeR()
	}

	// 11. XFerInvLight
	{
		mk := func() *server.Object { return &server.Object{Field189: &server.ObjectEditData{}} }
		checkRejects("InvLight", 60, (*Codec).XFerInvLight, mk)

		h.flags = 6291456
		cW, p, closeW := openWriteFile(t, h)
		require.Equal(t, 1, cW.XFerInvLight(mk()))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		dst := mk()
		require.Equal(t, 1, cR.XFerInvLight(dst))
		require.Equal(t, byte(0x5A), dst.Field189.Light[0])
		closeR()

		// ver < 2 -> ClampLegacyLight
		var b binBuf
		b.i16(1)
		b.writeOldObjData(1)
		b.u32(0)
		c, closeR := openReadBytes(t, h, b.Bytes())
		require.Equal(t, 1, c.XFerInvLight(mk()))
		require.Equal(t, 1, h.clampLightCount)
		closeR()
		h.flags = 0
	}

	// 12. XFerSentry
	{
		mk := func() *server.Object {
			var su SentryUpdate
			return &server.Object{UpdateData: unsafe.Pointer(&su)}
		}
		checkRejects("Sentry", 61, (*Codec).XFerSentry, mk)

		h.flags = 0x200000
		cW, p, closeW := openWriteFile(t, h)
		su := SentryUpdate{Initial: 10, Field8: 20, Current: 99}
		require.Equal(t, 1, cW.XFerSentry(&server.Object{UpdateData: unsafe.Pointer(&su)}))
		require.Equal(t, uint32(10), su.Current)
		closeW()
		h.flags = 0
		cR, closeR := openReadFile(t, h, p)
		var suOut SentryUpdate
		require.Equal(t, 1, cR.XFerSentry(&server.Object{UpdateData: unsafe.Pointer(&suOut)}))
		require.Equal(t, uint32(10), suOut.Current)
		closeR()
	}
}

func TestDifferentialItemsXFer(t *testing.T) {
	h := newDiffHost()
	h.spells["SPELL_A"] = 2
	h.spells["SPELL_B"] = 3
	h.spellNames[2] = "SPELL_A"
	h.abilities["ABIL_1"] = 1
	h.abilityNames[1] = "ABIL_1"
	h.guides["GUIDE_1"] = 1
	h.guideNames[1] = "GUIDE_1"
	h.modByName["Mod1"] = 10
	h.modDescByID[10] = 0xABC

	checkRejects := func(name string, maxVer int16, fn func(*Codec, *server.Object) int, mkObj func() *server.Object) {
		t.Helper()
		var b binBuf
		b.i16(maxVer + 1)
		c, closeR := openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, fn(c, mkObj()), "%s ver>max", name)
		closeR()

		b.Reset()
		b.i16(maxVer)
		b.writeBadObjData()
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, fn(c, mkObj()), "%s bad objdata", name)
		closeR()
	}

	// 1. XFerSpellReward
	{
		mk := func() *server.Object { var s uint8; return &server.Object{UseData: server.UseDataPtr{Ptr: unsafe.Pointer(&s)}} }
		checkRejects("SpellReward", 60, (*Codec).XFerSpellReward, mk)

		// Write + read ver 60
		cW, p, closeW := openWriteFile(t, h)
		sp := uint8(2)
		require.Equal(t, 1, cW.XFerSpellReward(&server.Object{UseData: server.UseDataPtr{Ptr: unsafe.Pointer(&sp)}}))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		var spOut uint8
		require.Equal(t, 1, cR.XFerSpellReward(&server.Object{UseData: server.UseDataPtr{Ptr: unsafe.Pointer(&spOut)}}))
		require.Equal(t, uint8(2), spOut)
		closeR()

		// ver 60 n >= 0x80 fail
		var b binBuf
		b.i16(60)
		b.writeMinimalObjData(1, 1, 0, 0)
		b.u8(0x80)
		c, closeR := openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerSpellReward(mk()))
		closeR()

		// ver 35 (31..40): ok with v6 != 0, plus failures on 1st, 2nd, 3rd spell
		b.Reset()
		b.i16(35)
		b.writeOldObjData(35)
		b.str8("SPELL_A")
		b.str8("SPELL_A")
		b.str8("SPELL_B")
		c, closeR = openReadBytes(t, h, b.Bytes())
		var sp35 uint8
		require.Equal(t, 1, c.XFerSpellReward(&server.Object{UseData: server.UseDataPtr{Ptr: unsafe.Pointer(&sp35)}}))
		require.Equal(t, uint8(3), sp35)
		closeR()

		for failAt := 0; failAt < 3; failAt++ {
			b.Reset()
			b.i16(35)
			b.writeOldObjData(35)
			for i := 0; i < failAt; i++ {
				b.str8("SPELL_A")
			}
			b.u8(0x80)
			c, closeR = openReadBytes(t, h, b.Bytes())
			require.Equal(t, 0, c.XFerSpellReward(mk()))
			closeR()
		}

		// ver 10 (<31, ==10): v9 >= 0x89, v8 >= 0x89, and v8 != 0
		b.Reset()
		b.i16(10)
		b.writeOldObjData(10)
		b.u8(0)
		b.u8(0x90) // >= 0x89 -> 0
		b.u8(0x90) // >= 0x89 -> 0
		b.u8(0)    // v11
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.Equal(t, 1, c.XFerSpellReward(mk()))
		closeR()

		b.Reset()
		b.i16(20)
		b.writeOldObjData(20)
		b.u8(0)
		b.u8(2)
		b.u8(5) // non-zero overrides
		c, closeR = openReadBytes(t, h, b.Bytes())
		var sp20 uint8
		require.Equal(t, 1, c.XFerSpellReward(&server.Object{UseData: server.UseDataPtr{Ptr: unsafe.Pointer(&sp20)}}))
		require.Equal(t, uint8(5), sp20)
		closeR()
	}

	// 2. XFerAbilityReward
	{
		mk := func() *server.Object { var a uint8; return &server.Object{UseData: server.UseDataPtr{Ptr: unsafe.Pointer(&a)}} }
		checkRejects("AbilityReward", 61, (*Codec).XFerAbilityReward, mk)

		cW, p, closeW := openWriteFile(t, h)
		ab := uint8(1)
		require.Equal(t, 1, cW.XFerAbilityReward(&server.Object{UseData: server.UseDataPtr{Ptr: unsafe.Pointer(&ab)}}))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		var abOut uint8
		require.Equal(t, 1, cR.XFerAbilityReward(&server.Object{UseData: server.UseDataPtr{Ptr: unsafe.Pointer(&abOut)}}))
		require.Equal(t, uint8(1), abOut)
		closeR()

		var b binBuf
		b.i16(61)
		b.writeMinimalObjData(1, 1, 0, 0)
		b.u8(0x80)
		c, closeR := openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerAbilityReward(mk()))
		closeR()
	}

	// 3. XFerFieldGuide
	{
		mk := func() *server.Object {
			var fg server.FieldGuideUseData
			return &server.Object{UseData: server.UseDataPtr{Ptr: unsafe.Pointer(&fg)}}
		}
		checkRejects("FieldGuide", 60, (*Codec).XFerFieldGuide, mk)

		cW, p, closeW := openWriteFile(t, h)
		var fg server.FieldGuideUseData
		copy(fg.CreatureBuf[:], "Urchin\x00")
		require.Equal(t, 1, cW.XFerFieldGuide(&server.Object{UseData: server.UseDataPtr{Ptr: unsafe.Pointer(&fg)}}))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		var fgOut server.FieldGuideUseData
		require.Equal(t, 1, cR.XFerFieldGuide(&server.Object{UseData: server.UseDataPtr{Ptr: unsafe.Pointer(&fgOut)}}))
		require.Equal(t, "Urchin", goStringSlice(fgOut.CreatureBuf[:]))
		closeR()

		var b binBuf
		b.i16(60)
		b.writeMinimalObjData(1, 1, 0, 0)
		b.u8(0x40)
		c, closeR := openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerFieldGuide(mk()))
		closeR()
	}

	// 4. XFerWeapon
	{
		mod1, modPin := makeModEff("Mod1")
		defer func() { _ = modPin }()
		mk := func() *server.Object {
			var mi server.ModifierInitData
			mi.Modifiers[0] = mod1
			var wu WeaponUse
			wu.Current, wu.Limit, wu.Value = 3, 5, 10
			var hp server.HealthData
			hp.Cur, hp.Max = 80, 50
			var iu ItemUpdate
			iu.Field4 = 77
			return &server.Object{
				ObjClass:    0x1000,
				ObjSubClass: 0x0010000,
				InitData:    unsafe.Pointer(&mi),
				UseData:     server.UseDataPtr{Ptr: unsafe.Pointer(&wu)},
				HealthData:  &hp,
				UpdateData:  unsafe.Pointer(&iu),
			}
		}
		checkRejects("Weapon", 64, (*Codec).XFerWeapon, mk)

		// Write + read ver 64 (with HP clamp hp > Max and NotMultiplayer=true)
		cW, p, closeW := openWriteFile(t, h)
		require.Equal(t, 1, cW.XFerWeapon(mk()))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		dst := mk()
		dst.HealthData.Cur = 0
		dst.HealthData.Max = 40
		require.Equal(t, 1, cR.XFerWeapon(dst))
		require.Equal(t, uint16(40), dst.HealthData.Cur)
		require.Equal(t, uint32(0xABC), h.lastItemMods[0])
		closeR()

		// Read with multiplayer default durability fallback
		h.notMultiplayer = false
		h.weaponDefDur, h.weaponDefDurOK = 123, true
		cR, closeR = openReadFile(t, h, p)
		dstMP := mk()
		require.Equal(t, 1, cR.XFerWeapon(dstMP))
		require.Equal(t, uint16(123), dstMP.HealthData.Max)
		closeR()
		h.notMultiplayer = true

		// ver 10 (<11) read
		var b binBuf
		b.i16(10)
		b.writeOldObjData(10)
		c, closeR := openReadBytes(t, h, b.Bytes())
		require.Equal(t, 1, c.XFerWeapon(mk()))
		closeR()

		// ver 63 dummy byte
		b.Reset()
		b.i16(63)
		b.writeMinimalObjData(1, 1, 0, 0)
		for i := 0; i < 4; i++ {
			b.u8(0)
		}
		b.u8(1)
		b.u8(2)
		b.i32(3)
		b.u16(10)
		b.u8(0) // dummy byte for ver == 63
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.Equal(t, 1, c.XFerWeapon(mk()))
		closeR()
	}

	// 5. XFerArmor
	{
		mk := func() *server.Object {
			var mi server.ModifierInitData
			var hp server.HealthData
			hp.Cur, hp.Max = 90, 50
			var iu ItemUpdate
			iu.Field4 = 12
			return &server.Object{
				InitData:   unsafe.Pointer(&mi),
				HealthData: &hp,
				UpdateData: unsafe.Pointer(&iu),
			}
		}
		checkRejects("Armor", 62, (*Codec).XFerArmor, mk)

		cW, p, closeW := openWriteFile(t, h)
		require.Equal(t, 1, cW.XFerArmor(mk()))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		dst := mk()
		dst.HealthData.Max = 45
		require.Equal(t, 1, cR.XFerArmor(dst))
		require.Equal(t, uint16(45), dst.HealthData.Cur)
		closeR()

		h.notMultiplayer = false
		h.armorDefDur, h.armorDefDurOK = 88, true
		cR, closeR = openReadFile(t, h, p)
		dstMP := mk()
		require.Equal(t, 1, cR.XFerArmor(dstMP))
		require.Equal(t, uint16(88), dstMP.HealthData.Max)
		closeR()
		h.notMultiplayer = true

		// ver 10 (<11) read
		var b binBuf
		b.i16(10)
		b.writeOldObjData(10)
		c, closeR := openReadBytes(t, h, b.Bytes())
		require.Equal(t, 1, c.XFerArmor(mk()))
		closeR()

		// ver 61 dummy byte
		b.Reset()
		b.i16(61)
		b.writeMinimalObjData(1, 1, 0, 0)
		for i := 0; i < 4; i++ {
			b.u8(0)
		}
		b.u16(20)
		b.u8(0)
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.Equal(t, 1, c.XFerArmor(mk()))
		closeR()
	}

	// 6. XFerAmmo
	{
		mk := func() *server.Object {
			var mi server.ModifierInitData
			var au AmmoUse
			au.Field0, au.Field1, au.Field2 = 5, 10, 7
			return &server.Object{InitData: unsafe.Pointer(&mi), UseData: server.UseDataPtr{Ptr: unsafe.Pointer(&au)}}
		}
		checkRejects("Ammo", 60, (*Codec).XFerAmmo, mk)

		cW, p, closeW := openWriteFile(t, h)
		require.Equal(t, 1, cW.XFerAmmo(mk()))
		closeW()
		h.flags = 4096
		cR, closeR := openReadFile(t, h, p)
		dst := mk()
		require.Equal(t, 1, cR.XFerAmmo(dst))
		require.Equal(t, byte(0), (*AmmoUse)(dst.UseData.Ptr).Field2)
		closeR()
		h.flags = 0
	}

	// 7. XFerTeam
	{
		mk := func() *server.Object {
			var mi server.ModifierInitData
			var pt types.Pointf
			return &server.Object{ObjClass: 0x10000000, PosVec: types.Pointf{X: 7, Y: 8}, InitData: unsafe.Pointer(&mi), UpdateData: unsafe.Pointer(&pt)}
		}
		checkRejects("Team", 60, (*Codec).XFerTeam, mk)

		cW, p, closeW := openWriteFile(t, h)
		require.Equal(t, 1, cW.XFerTeam(mk()))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		dst := mk()
		require.Equal(t, 1, cR.XFerTeam(dst))
		require.Equal(t, types.Pointf{X: 7, Y: 8}, *(*types.Pointf)(dst.UpdateData))
		closeR()
	}

	// 8. XFerGold
	{
		mk := func() *server.Object { v := uint32(500); return &server.Object{InitData: unsafe.Pointer(&v)} }
		checkRejects("Gold", 60, (*Codec).XFerGold, mk)
		cW, p, closeW := openWriteFile(t, h)
		require.Equal(t, 1, cW.XFerGold(mk()))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		dst := mk()
		require.Equal(t, 1, cR.XFerGold(dst))
		require.Equal(t, uint32(500), *(*uint32)(dst.InitData))
		closeR()
	}

	// 9. XFerObelisk
	{
		mk := func() *server.Object { v := uint32(15); return &server.Object{UpdateData: unsafe.Pointer(&v)} }
		checkRejects("Obelisk", 61, (*Codec).XFerObelisk, mk)

		h.flags = 2048
		h.obeliskMinimap = true
		cW, p, closeW := openWriteFile(t, h)
		require.Equal(t, 1, cW.XFerObelisk(mk()))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		dst := mk()
		require.Equal(t, 1, cR.XFerObelisk(dst))
		require.Equal(t, uint32(15), *(*uint32)(dst.UpdateData))
		closeR()
		h.flags = 0
		h.obeliskMinimap = false
	}

	// 10. XFerToxicCloud
	{
		mk := func() *server.Object { v := uint32(33); return &server.Object{UpdateData: unsafe.Pointer(&v)} }
		checkRejects("ToxicCloud", 61, (*Codec).XFerToxicCloud, mk)

		var b binBuf
		b.i16(0) // ver <= 0
		c, closeR := openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerToxicCloud(mk()))
		closeR()

		cW, p, closeW := openWriteFile(t, h)
		require.Equal(t, 1, cW.XFerToxicCloud(mk()))
		closeW()
		cR, closeR := openReadFile(t, h, p)
		dst := mk()
		require.Equal(t, 1, cR.XFerToxicCloud(dst))
		require.Equal(t, uint32(33), *(*uint32)(dst.UpdateData))
		closeR()
	}

	// 11. XFerMonsterGen
	{
		mk := func() *server.Object {
			var gd server.MonsterGenUpdateData
			return &server.Object{UpdateData: unsafe.Pointer(&gd)}
		}
		checkRejects("MonsterGen", 63, (*Codec).XFerMonsterGen, mk)

		// Write + read round trip with 1 mob
		mob := &server.Object{}
		h.typeNames[mob] = "Imp"
		h.saveObjFn = func(*server.Object) int {
			h.cf.WriteU16(1) // tocID
			h.cf.WriteU32(0) // crc
			return 1
		}
		cW, p, closeW := openWriteFile(t, h)
		src := mk()
		gd := (*server.MonsterGenUpdateData)(src.UpdateData)
		gd.Field0[0] = mob
		gd.Field92 = 777
		require.Equal(t, 1, cW.XFerMonsterGen(src))
		closeW()
		h.saveObjFn = nil

		cR, closeR := openReadFile(t, h, p)
		dst := mk()
		require.Equal(t, 1, cR.XFerMonsterGen(dst))
		require.Equal(t, uint32(777), (*server.MonsterGenUpdateData)(dst.UpdateData).Field92)
		require.NotNil(t, (*server.MonsterGenUpdateData)(dst.UpdateData).Field0[0])
		closeR()

		// Error paths: rateCnt>3, groupCnt>3, mobCnt>4, NewObjectByTypeID nil, CallObjectXFer 0, diffCnt>3
		writeGenHeader := func(b *binBuf, rateCnt uint8) {
			b.i16(63)
			b.writeMinimalObjData(1, 1, 0, 0)
			b.u8(rateCnt)
			if rateCnt <= 3 {
				for i := uint8(0); i < rateCnt; i++ {
					b.u8(1)
				}
				b.u8(1)  // diff[3]
				b.u8(2)  // maxActive
				b.u32(0) // Frame88
				for i := 0; i < 4; i++ {
					b.i16(1) // script ver
					b.u32(0) // slen
					b.u32(0) // flags
				}
			}
		}

		var b binBuf
		writeGenHeader(&b, 4) // rateCnt > 3
		c, closeR := openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerMonsterGen(mk()))
		closeR()

		b.Reset()
		writeGenHeader(&b, 1)
		b.u8(4) // groupCnt > 3
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerMonsterGen(mk()))
		closeR()

		b.Reset()
		writeGenHeader(&b, 1)
		b.u8(1) // groupCnt
		b.u8(5) // mobCnt > 4
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerMonsterGen(mk()))
		closeR()

		b.Reset()
		writeGenHeader(&b, 1)
		b.u8(1)
		b.u8(1)
		b.str8("Imp")
		b.u16(1)
		b.u32(0)
		h.newObjByNameFn = func(string) *server.Object { return nil }
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerMonsterGen(mk()))
		closeR()
		h.newObjByNameFn = nil

		h.callXFerFn = func(*server.Object) int { return 0 }
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerMonsterGen(mk()))
		closeR()
		h.callXFerFn = nil

		b.Reset()
		writeGenHeader(&b, 1)
		b.u8(0) // groupCnt = 0
		b.u8(4) // diffCnt > 3
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerMonsterGen(mk()))
		closeR()
	}

	// 12. XFerRewardMarker
	{
		mk := func() *server.Object {
			var rm RewardMarkerInit
			return &server.Object{InitData: unsafe.Pointer(&rm)}
		}
		checkRejects("RewardMarker", 63, (*Codec).XFerRewardMarker, mk)

		cW, p, closeW := openWriteFile(t, h)
		src := mk()
		rm := (*RewardMarkerInit)(src.InitData)
		rm.Spells[2] = 1
		rm.Abilities[1] = 1
		rm.Guides[1] = 1
		rm.Field212 = 55
		rm.Flags = 0x3
		require.Equal(t, 1, cW.XFerRewardMarker(src))
		closeW()

		cR, closeR := openReadFile(t, h, p)
		dst := mk()
		require.Equal(t, 1, cR.XFerRewardMarker(dst))
		rmOut := (*RewardMarkerInit)(dst.InitData)
		require.Equal(t, byte(1), rmOut.Spells[2])
		require.Equal(t, byte(1), rmOut.Abilities[1])
		require.Equal(t, byte(1), rmOut.Guides[1])
		require.Equal(t, uint32(55), rmOut.Field212)
		require.Equal(t, byte(0x3), rmOut.Flags)
		closeR()

		// rwList failure on Spells, Abilities, Guides
		for listIdx := 0; listIdx < 3; listIdx++ {
			var b binBuf
			b.i16(63)
			b.writeMinimalObjData(1, 1, 0, 0)
			b.u32(0)
			b.u32(0)
			for j := 0; j < listIdx; j++ {
				b.u16(0)
			}
			b.u16(1)
			b.str8("INVALID_NAME")
			c, closeR := openReadBytes(t, h, b.Bytes())
			require.Equal(t, 0, c.XFerRewardMarker(mk()))
			closeR()
		}
	}
}

func TestDifferentialMonsterAndNPCXFer(t *testing.T) {
	h := newDiffHost()
	h.aiActions["IDLE"] = 5
	h.aiActionNames[5] = "IDLE"
	h.stackActions["ACT_01"] = 1
	h.stackActionName[1] = "ACT_01"
	h.stackArgCount[1] = 2
	h.stackArgKinds[1] = []uint32{0, 1}
	h.stackActions["ACT_23"] = 2
	h.stackActionName[2] = "ACT_23"
	h.stackArgCount[2] = 2
	h.stackArgKinds[2] = []uint32{2, 3}
	h.stackActions["ACT_45"] = 3
	h.stackActionName[3] = "ACT_45"
	h.stackArgCount[3] = 2
	h.stackArgKinds[3] = []uint32{4, 5}
	h.stackActions["ACT_67"] = 4
	h.stackActionName[4] = "ACT_67"
	h.stackArgCount[4] = 2
	h.stackArgKinds[4] = []uint32{6, 7}
	h.stackActions["ACT_BAD"] = 5
	h.stackActionName[5] = "ACT_BAD"
	h.stackArgCount[5] = 1
	h.stackArgKinds[5] = []uint32{99}

	// 1. XFerReadMonsterBuffs
	{
		var b binBuf
		b.i16(0)
		c, closeR := openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerReadMonsterBuffs(&server.Object{}))
		closeR()

		b.Reset()
		b.i16(2)
		b.u8(1)
		b.str8("NOT_AN_ENCHANT")
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerReadMonsterBuffs(&server.Object{}))
		closeR()

		// Write + read round trip with skipped buff, normal buff, and ENCHANT_SHIELD (with & without ShieldDurSpell)
		h.buffCount = 2
		h.buffIDs = []int{int(server.ENCHANT_HASTED), int(server.ENCHANT_INVISIBLE), int(server.ENCHANT_SHIELD)}
		h.unitBuffs[int(server.ENCHANT_HASTED)] = true
		h.unitBuffs[int(server.ENCHANT_INVISIBLE)] = false
		h.unitBuffs[int(server.ENCHANT_SHIELD)] = true
		h.buffPower[int(server.ENCHANT_HASTED)] = 2
		h.buffTimer[int(server.ENCHANT_HASTED)] = 100
		h.buffPower[int(server.ENCHANT_SHIELD)] = 3
		h.buffTimer[int(server.ENCHANT_SHIELD)] = 200
		shield := &server.DurSpell{Field72: 456}
		h.shieldDur = shield

		cW, p, closeW := openWriteFile(t, h)
		require.Equal(t, 1, cW.XFerReadMonsterBuffs(&server.Object{}))
		closeW()

		cR, closeR := openReadFile(t, h, p)
		dst := &server.Object{}
		shield.Field72 = 0
		require.Equal(t, 1, cR.XFerReadMonsterBuffs(dst))
		require.Equal(t, int32(456), shield.Field72)
		require.Equal(t, uint16(100), dst.BuffsDur[server.ENCHANT_HASTED])
		closeR()
		h.shieldDur = nil
		h.buffCount = 0
		h.buffIDs = nil
	}

	// 2. XFerActionItem (all arg kinds 0..7, nil & non-nil pointers for 1 & 2, plus default kind)
	{
		refObj := &server.Object{ScriptIDVal: 77}
		valWord := uint32(888)
		act01 := server.AIStackItem{Action: 1, Field5: 9}
		act01.Args[0] = 11
		act01.Args[1] = 22
		act01.Args[2] = uintptr(unsafe.Pointer(refObj))
		act23 := server.AIStackItem{Action: 2, Field5: 8}
		act23.Args[0] = uintptr(unsafe.Pointer(&valWord))
		act23.Args[2] = 33
		act45 := server.AIStackItem{Action: 3, Field5: 7}
		act45.Args[0] = 44
		act45.Args[2] = 50 // kind 5 timer
		act67 := server.AIStackItem{Action: 4, Field5: 6}
		act67.Args[0] = 66
		act67.Args[2] = 7

		cW, p, closeW := openWriteFile(t, h)
		require.Equal(t, 1, cW.XFerActionItem(&act01, 0))
		require.Equal(t, 1, cW.XFerActionItem(&act23, 0))
		require.Equal(t, 1, cW.XFerActionItem(&act45, 0))
		require.Equal(t, 1, cW.XFerActionItem(&act67, 0))
		// Also test zero pointers for kind 1 & kind 2
		act01Zero := server.AIStackItem{Action: 1}
		act23Zero := server.AIStackItem{Action: 2}
		require.Equal(t, 1, cW.XFerActionItem(&act01Zero, 0))
		require.Equal(t, 1, cW.XFerActionItem(&act23Zero, 0))
		// Also test default unknown kind
		actBad := server.AIStackItem{Action: 5}
		require.Equal(t, 99, cW.XFerActionItem(&actBad, 0))
		closeW()

		cR, closeR := openReadFile(t, h, p)
		var out01, out23, out45, out67 server.AIStackItem
		require.Equal(t, 1, cR.XFerActionItem(&out01, 0))
		require.Equal(t, uintptr(77), out01.Args[2])
		require.Equal(t, 1, cR.XFerActionItem(&out23, 0))
		require.Equal(t, uintptr(888), out23.Args[0])
		require.Equal(t, 1, cR.XFerActionItem(&out45, 5))
		require.Equal(t, uintptr(55), out45.Args[2]) // 50 + delta 5
		require.Equal(t, 1, cR.XFerActionItem(&out67, 0))
		require.Equal(t, uintptr(7), out67.Args[2])
		closeR()
	}

	// 3. XFerActionData (write + read ver 4 + all error/legacy paths)
	{
		wp := &server.Waypoint{Index: 5}
		h.wpByIndex[5] = wp
		refObj := &server.Object{ScriptIDVal: 321}
		h.byNetCode[9] = refObj

		h.flags = 1 // enabled = 1
		h.frame = 500
		var ud server.MonsterUpdateData
		ud.Field2 = 1
		ud.Field74 = 1
		ud.Field75 = uint32(uintptr(unsafe.Pointer(wp)))
		ud.Field97 = uint32(sound.SoundAnchorCast)
		ud.AIStackInd = 0
		ud.AIStack[0] = server.AIStackItem{Action: 1}
		ud.Field282_1 = 1
		raw := unsafe.Slice((*byte)(unsafe.Pointer(&ud)), unsafe.Sizeof(ud))
		*(*uint32)(unsafe.Pointer(&raw[1132])) = uint32(uintptr(unsafe.Pointer(refObj)))
		*(*uint32)(unsafe.Pointer(&raw[392])) = 9  // netCode ref
		*(*uint32)(unsafe.Pointer(&raw[2140])) = 9 // Field543_0 netCode ref
		ud.Field543_0 = 1
		copy(ud.DialogPortraitBuf[:], "hero\x00")

		cW, p, closeW := openWriteFile(t, h)
		require.Equal(t, 1, cW.XFerActionData(&server.Object{UpdateData: unsafe.Pointer(&ud)}))
		closeW()

		cR, closeR := openReadFile(t, h, p)
		var udOut server.MonsterUpdateData
		require.Equal(t, 1, cR.XFerActionData(&server.Object{UpdateData: unsafe.Pointer(&udOut)}))
		require.Equal(t, "hero", goStringSlice(udOut.DialogPortraitBuf[:]))
		closeR()

		// Error & legacy paths in XFerActionData
		mkMob := func() *server.Object {
			var u server.MonsterUpdateData
			return &server.Object{UpdateData: unsafe.Pointer(&u)}
		}
		// ver > 4
		var b binBuf
		b.i16(5)
		c, closeR := openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerActionData(mkMob()))
		closeR()

		// ver 2 enabled == 0 -> returns 1
		b.Reset()
		b.i16(2)
		b.u8(0)
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.Equal(t, 1, c.XFerActionData(mkMob()))
		closeR()

		// Helper to write valid XFerActionData prefix up to selectable failure point
		buildActionBuf := func(ver int16, f2, f74 uint32, stackInd int8, f282, portraitLen, f543 uint8) []byte {
			var bb binBuf
			bb.i16(ver)
			if ver >= 2 {
				bb.u8(1)
			}
			bb.u32(100) // frame
			bb.u32(0)   // reserved
			bb.u32(f2)
			if f2 > 32 {
				return bb.Bytes()
			}
			bb.Write(make([]byte, 8*f2))
			bb.Write(make([]byte, 4+8+4+1)) // 268..284
			bb.u32(f74)
			if f74 > 16 {
				return bb.Bytes()
			}
			bb.Write(make([]byte, 4*f74))
			bb.Write(make([]byte, 4+8+4+8)) // 364..380
			bb.str8("")                     // sndName
			bb.Write(make([]byte, 8+4+3))   // 396, 404, 481..483
			if ver < 3 {
				bb.u32(0)
			}
			bb.Write(make([]byte, 4+8+4+4+4)) // 496, 500, reserved, 536, 540
			bb.u8(uint8(stackInd))
			if int(stackInd) >= 24 {
				return bb.Bytes()
			}
			// (stackInd == -1 means 0 items)
			bb.u8(f282)
			if f282 > 16 {
				return bb.Bytes()
			}
			bb.Write(make([]byte, 4*f282))
			bb.Write(make([]byte, 4+4+4+4+1+1)) // 1196, 1204, 2096, 2100, 2104, 2105
			bb.u8(portraitLen)
			if int(portraitLen) >= 32 {
				return bb.Bytes()
			}
			bb.Write(make([]byte, portraitLen))
			if ver < 4 {
				return bb.Bytes()
			}
			bb.Write(make([]byte, 4+4+4+4+4+6*4+4+4+1+4+4+4+4))
			bb.u8(f543)
			return bb.Bytes()
		}

		for _, tc := range []struct {
			data []byte
			want int
		}{
			{buildActionBuf(4, 33, 0, -1, 0, 0, 0), 0},  // Field2 > 32
			{buildActionBuf(4, 0, 17, -1, 0, 0, 0), 0},  // count > 16
			{buildActionBuf(2, 0, 0, 24, 0, 0, 0), 0},   // ver < 3 + top >= 24
			{buildActionBuf(4, 0, 0, -1, 17, 0, 0), 0},  // Field282_1 > 16
			{buildActionBuf(4, 0, 0, -1, 0, 32, 0), 0},  // portrait >= len
			{buildActionBuf(3, 0, 0, -1, 0, 0, 0), 1},   // ver < 4 early return 1
			{buildActionBuf(4, 0, 0, -1, 0, 0, 9), 0},   // Field543_0 > 8
		} {
			c, closeR := openReadBytes(t, h, tc.data)
			require.Equal(t, tc.want, c.XFerActionData(mkMob()))
			closeR()
		}
		h.flags = 0
	}

	// 4. Full XFerMonster (ver 64) write + read round trip with Shop, Colors, Voice, Buffs, Poison, Glyph restore, 0x8000 flag, Field361>>8
	{
		h.flags = 1 // HasGameFlag(1)
		var ud server.MonsterUpdateData
		ud.AIStackInd = -1
		ud.AIAction340 = 5
		ud.Field372 = 10 // spellTable entry 0 non-zero
		ud.Field511 = 3  // glyph spell
		ud.Field361 = 1 << 8
		var sk server.ShopkeeperInitData
		sk.Field0 = 1
		var hp server.HealthData
		hp.Cur, hp.Max = 50, 50
		var ed server.ObjectEditData
		src := &server.Object{
			ObjClass:    0x2,
			ObjSubClass: 0x80000 | 0x20 | 0x8, // voice63 + colors/voice54 + shop
			ObjFlags:    0x8000,
			Poison540:   4,
			UpdateData:  unsafe.Pointer(&ud),
			InitData:    unsafe.Pointer(&sk),
			HealthData:  &hp,
			Field189:    &ed,
		}
		cW, p, closeW := openWriteFile(t, h)
		require.Equal(t, 1, cW.XFerMonster(src))
		closeW()

		var udOut server.MonsterUpdateData
		udOut.Field361 = 1 << 8
		var skOut server.ShopkeeperInitData
		var hpOut server.HealthData
		hpOut.Cur, hpOut.Max = 50, 50
		var gdGlyph server.GlyphInitData
		h.newObjByNameFn = func(name string) *server.Object {
			if name == "Glyph" {
				return &server.Object{InitData: unsafe.Pointer(&gdGlyph)}
			}
			return &server.Object{}
		}
		dst := &server.Object{
			ObjClass:    0x2,
			ObjSubClass: 0x80000 | 0x20 | 0x8 | 0x2000, // + glyph restore
			ObjFlags:    0x8000,
			UpdateData:  unsafe.Pointer(&udOut),
			InitData:    unsafe.Pointer(&skOut),
			HealthData:  &hpOut,
		}
		cR, closeR := openReadFile(t, h, p)
		require.Equal(t, 1, cR.XFerMonster(dst))
		require.Equal(t, uint16(0), hpOut.Max)
		require.True(t, (dst.ObjFlags&0x40) != 0)
		require.Equal(t, 4, h.poisonSet)
		require.Equal(t, 1, h.shopReads)
		require.Equal(t, 1, h.shopWrites)
		require.Equal(t, uint32(1), gdGlyph.SpellsCnt)
		closeR()
		h.newObjByNameFn = nil
	}

	// 5. Full XFerNPC (ver 62) write + read round trip with MonsterDef, Experience, Voice, Inventory weapon/armor/non-equipped
	{
		h.flags = 1
		h.monsterDef = &server.MonsterDef{StatusFlags92: 0x7}
		h.tocToType[1] = 10
		var ud server.MonsterUpdateData
		ud.AIStackInd = -1
		var hp server.HealthData
		hp.Cur, hp.Max = 40, 60
		src := &server.Object{
			Experience: 1234.5,
			ObjFlags:   0x8000,
			UpdateData: unsafe.Pointer(&ud),
			HealthData: &hp,
		}
		cW, p, closeW := openWriteFile(t, h)
		require.Equal(t, 1, cW.XFerNPC(src))
		closeW()

		var udOut server.MonsterUpdateData
		var hpOut server.HealthData
		dst := &server.Object{
			ObjFlags:   0x8000,
			UpdateData: unsafe.Pointer(&udOut),
			HealthData: &hpOut,
			InvFirstItem: &server.Object{
				ObjFlags: 0x100, ObjClass: 0x1000, // weapon
				InvNextItem: &server.Object{
					ObjFlags: 0x100, ObjClass: 0x2000, // armor
					InvNextItem: &server.Object{
						ObjFlags: 0, // skipped
					},
				},
			},
		}
		cR, closeR := openReadFile(t, h, p)
		require.Equal(t, 1, cR.XFerNPC(dst))
		require.Equal(t, float32(1234.5), dst.Experience)
		require.Len(t, h.equippedWeapons, 1)
		require.Len(t, h.equippedArmors, 1)
		closeR()
	}

	// 6. transferMonster failure paths: ver > max, ReadWriteObjData == 0, AI() == false, Extra() == false
	{
		mkM := func() *server.Object {
			var ud server.MonsterUpdateData
			return &server.Object{UpdateData: unsafe.Pointer(&ud)}
		}
		var b binBuf
		b.i16(65)
		c, closeR := openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerMonster(mkM()))
		closeR()

		b.Reset()
		b.i16(64)
		b.writeBadObjData()
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerMonster(mkM()))
		closeR()

		// AI() returns false (truncated spellTable)
		b.Reset()
		b.i16(34)
		b.writeOldObjData(34)
		// Handlers: dir(8) + 9 script handlers (ver=1, len=0, flags=0 -> 10 bytes each) + Field1220(2) + unused(4)
		b.Write(make([]byte, 8))
		for i := 0; i < 2; i++ {
			b.i16(1); b.u32(0); b.u32(0)
		}
		b.u16(0)
		for i := 0; i < 7; i++ {
			b.i16(1); b.u32(0); b.u32(0)
		}
		b.u32(0) // unused
		// AI ver 34: f1332(1) + status(2) + 4*4 + aggr(4) + text(1) + spellTable count > 137
		b.u8(0)
		b.u16(0)
		b.Write(make([]byte, 16))
		b.f32(0)
		b.u8(0)    // text
		b.u32(200) // spellTable count > 137 -> false!
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.Equal(t, 0, c.XFerMonster(mkM()))
		closeR()
	}

	// 7. Direct MonsterRecord tests for remaining legacy versions, truncated reads, Shop nil, Finish/restoreGlyph edge cases
	{
		var ud server.MonsterUpdateData
		obj := &server.Object{UpdateData: unsafe.Pointer(&ud)}

		// Handlers: !npc && ver < 3 (ReadLegacyScriptHandler)
		var b binBuf
		b.Write(make([]byte, 16))
		c, closeR := openReadBytes(t, h, b.Bytes())
		c.NewMonsterRecord(obj, unsafe.Pointer(&ud), false, true, 2).Handlers()
		closeR()

		// AI: NPC ver 31 (skipped items loop + !since(31,32))
		b.Reset()
		b.Write(make([]byte, 18)) // 6*3 colors
		b.u16(0)                  // u16
		b.u8(1)                   // count
		b.str8("item")
		b.u8(0)
		b.u8(0)
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.True(t, c.NewMonsterRecord(obj, unsafe.Pointer(&ud), true, true, 31).AI())
		closeR()

		// AI: Monster ver 32 (ver < 33 seekCur, !since(34,35) f1360, ver < 34 spellTable, !since(46,47) u8 pairs, !since(33,34) u32)
		b.Reset()
		b.u8(0)                    // f1332
		b.u16(3)                   // status u16
		b.Write(make([]byte, 16))  // 4 fields
		b.Write(make([]byte, 2))   // seekCur(2)
		b.f32(1.0)                 // aggr
		b.u32(0)                   // f1360
		b.str8("t")                // text
		b.Write(make([]byte, 137*4)) // raw spellTable
		for i := 0; i < 5; i++ {
			b.u8(1); b.u8(2); b.u32(0)
		}
		b.u32(0) // f1316
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.True(t, c.NewMonsterRecord(obj, unsafe.Pointer(&ud), false, true, 32).AI())
		closeR()

		// AI: Monster ver 33 (ver < 42 hp==0 -> sets Field361 bit, !npc && ver < 53 raw glyph u32)
		b.Reset()
		b.u8(0)
		b.u16(0)
		b.Write(make([]byte, 16))
		b.f32(0)
		b.u32(0)
		b.str8("")
		b.Write(make([]byte, 137*4))
		for i := 0; i < 5; i++ {
			b.u8(0); b.u8(0)
		}
		b.u32(0) // f1316
		b.u32(0) // f2040
		b.u32(0) // f1320
		b.u16(0) // hp == 0 -> sets Field361
		b.u32(1); b.u32(2); b.u32(3) // raw glyphs
		c, closeR = openReadBytes(t, h, b.Bytes())
		ud.Field361 = 0
		require.True(t, c.NewMonsterRecord(obj, unsafe.Pointer(&ud), false, true, 33).AI())
		require.Equal(t, uint32(1<<8), ud.Field361)
		closeR()

		// AI: spellTable ReadString8 EOF and ReadU32 EOF
		writeAIPrefix := func(b *binBuf, ver int16) {
			b.u8(0)
			if ver >= 51 {
				b.u32(0)
			} else {
				b.u16(0)
			}
			b.Write(make([]byte, 16))
			b.f32(0)
			b.str8("")
		}
		b.Reset()
		writeAIPrefix(&b, 34)
		b.u32(1) // 1 spell, then EOF on ReadString8
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.False(t, c.NewMonsterRecord(obj, unsafe.Pointer(&ud), false, true, 34).AI())
		closeR()

		b.Reset()
		writeAIPrefix(&b, 34)
		b.u32(1)
		b.str8("SPELL_FIREBALL") // then EOF on ReadU32 value
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.False(t, c.NewMonsterRecord(obj, unsafe.Pointer(&ud), false, true, 34).AI())
		closeR()

		// AI: glyph ReadString8 EOF (monster ver 53)
		b.Reset()
		writeAIPrefix(&b, 53)
		b.u32(0)                   // 0 spells
		b.Write(make([]byte, 20))  // 5*2 u16
		b.Write(make([]byte, 12))  // f1316, f2040, f1320
		// EOF on first glyph ReadString8
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.False(t, c.NewMonsterRecord(obj, unsafe.Pointer(&ud), false, true, 53).AI())
		closeR()

		// AI: AIAction ReadString8 EOF (monster ver 53)
		b.Reset()
		writeAIPrefix(&b, 53)
		b.u32(0)
		b.Write(make([]byte, 20))
		b.Write(make([]byte, 12))
		b.str8("")
		b.str8("")
		b.str8("")
		// EOF on AIAction ReadString8
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.False(t, c.NewMonsterRecord(obj, unsafe.Pointer(&ud), false, true, 53).AI())
		closeR()

		// Shop: data == nil (ver 43)
		b.Reset()
		b.u8(0)
		c, closeR = openReadBytes(t, h, b.Bytes())
		c.NewMonsterRecord(&server.Object{InitData: nil}, unsafe.Pointer(&ud), false, true, 43).Shop()
		closeR()

		// Extra: XFerActionData failure (ver 41 with action ver 5)
		b.Reset()
		b.i16(5)
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.False(t, c.NewMonsterRecord(obj, unsafe.Pointer(&ud), false, true, 41).Extra())
		closeR()

		// Extra: XFerReadMonsterBuffs failure (ver 62 with action disabled + buff ver 0)
		b.Reset()
		b.i16(2) // action ver 2
		b.u8(0)  // action disabled -> returns 1
		b.u8(0)  // f1445
		b.u32(0) // f0
		b.u32(0) // ObjSubClass flags
		b.u16(0) // health (with HealthData == nil!)
		b.Write(make([]byte, 4)) // 1348, 1340, 1444, 2036
		b.i16(0) // buff ver 0 -> returns 0!
		c, closeR = openReadBytes(t, h, b.Bytes())
		require.False(t, c.NewMonsterRecord(&server.Object{UpdateData: unsafe.Pointer(&ud), HealthData: nil}, unsafe.Pointer(&ud), false, true, 62).Extra())
		closeR()

		// Finish: ReadInventory == 0
		b.Reset()
		b.u16(999) // unknown toc
		c, closeR = openReadBytes(t, h, b.Bytes())
		objInvFail := &server.Object{Field34: 1, UpdateData: unsafe.Pointer(&ud)}
		require.Equal(t, 0, c.NewMonsterRecord(objInvFail, unsafe.Pointer(&ud), false, true, 64).Finish(0))
		closeR()

		// Finish/restoreGlyph: existing glyph in inv (early return) & zero glyphs (early return)
		c = New(h)
		objHasGlyph := &server.Object{
			ObjClass:     2,
			ObjSubClass:  0x2000,
			InvFirstItem: &server.Object{TypeInd: uint16(h.glyphTypeID)},
			UpdateData:   unsafe.Pointer(&ud),
		}
		require.Equal(t, 1, c.NewMonsterRecord(objHasGlyph, unsafe.Pointer(&ud), false, true, 64).Finish(0))

		var udNoGlyph server.MonsterUpdateData
		objNoGlyph := &server.Object{ObjClass: 2, ObjSubClass: 0x2000, UpdateData: unsafe.Pointer(&udNoGlyph)}
		require.Equal(t, 1, c.NewMonsterRecord(objNoGlyph, unsafe.Pointer(&udNoGlyph), false, true, 64).Finish(0))
	}
}
