package xfer

import (
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type stubHost struct {
	cf         *cryptfile.CryptFile
	flags      uint32
	frame      uint32
	wallSize   Int2
	nextScript int
	events     map[string]int32
	cbNames    map[int]string
	spells     map[string]int
	spellNames map[int]string
	objs       []*server.Object
	kinds      map[string]Kind
	typeNames  map[*server.Object]string
	byScriptID map[int]*server.Object
}

func (s *stubHost) CryptFile() *cryptfile.CryptFile { return s.cf }
func (s *stubHost) Calloc(n, size uintptr) unsafe.Pointer {
	b := make([]byte, n*size)
	return unsafe.Pointer(&b[0])
}
func (s *stubHost) HasGameFlag(flag uint32) bool             { return (s.flags & flag) != 0 }
func (s *stubHost) GameFrame() uint32                        { return s.frame }
func (s *stubHost) IsSwitchToSolo() bool                     { return false }
func (s *stubHost) IsNotMultiplayer() bool                   { return true }
func (s *stubHost) Flag419EA0() bool                         { return false }
func (s *stubHost) ObjectTypeIDByName(name string) int       { return 0 }
func (s *stubHost) ObjectTypeName(obj *server.Object) string { return s.typeNames[obj] }
func (s *stubHost) ObjectTOCtoTypeID(tocID uint16) int       { return int(tocID) }
func (s *stubHost) NewObjectWithTypeInd(ind int) *server.Object {
	return &server.Object{TypeInd: uint16(ind)}
}
func (s *stubHost) NewObjectByTypeID(name string) *server.Object            { return &server.Object{} }
func (s *stubHost) FreeObject(obj *server.Object)                           {}
func (s *stubHost) CreateObjectAt(obj, parent *server.Object, x, y float32) {}
func (s *stubHost) AddObjectToPendingList(obj *server.Object)               {}
func (s *stubHost) FirstObjectUninited() *server.Object {
	if len(s.objs) == 0 {
		return nil
	}
	return s.objs[0]
}
func (s *stubHost) NextObjectUninited(obj *server.Object) *server.Object {
	for i, o := range s.objs {
		if o == obj && i+1 < len(s.objs) {
			return s.objs[i+1]
		}
	}
	return nil
}
func (s *stubHost) ObjectByScriptID(id int) *server.Object                   { return s.byScriptID[id] }
func (s *stubHost) ObjectByNetCode(code int) *server.Object                  { return nil }
func (s *stubHost) UnitDefDd10(typeInd int) int                              { return 1 }
func (s *stubHost) UnitDefAllowPlace(typeInd int) bool                       { return true }
func (s *stubHost) UnitDefAllowOwned(typeInd int) bool                       { return true }
func (s *stubHost) HasExtendedObjData(obj *server.Object) bool               { return false }
func (s *stubHost) NextObjectScriptID() int                                  { s.nextScript++; return s.nextScript }
func (s *stubHost) CallObjectXFer(obj *server.Object) int                    { return 1 }
func (s *stubHost) SaveObject(obj *server.Object) int                        { return 1 }
func (s *stubHost) XFerKindByTypeName(name string) Kind                      { return s.kinds[name] }
func (s *stubHost) MapWallSize() Int2                                        { return s.wallSize }
func (s *stubHost) DoorOffset(angle int32) (x, y int32)                      { return 0, 0 }
func (s *stubHost) DoorAttachWall(obj *server.Object, gx, gy int32)          {}
func (s *stubHost) ShapeBoxCalc(shape *server.Shape)                         {}
func (s *stubHost) WaypointByExtent(ext uint32) *server.Waypoint             { return nil }
func (s *stubHost) WaypointByIndex(idx uint32) *server.Waypoint              { return nil }
func (s *stubHost) ObjectSetOn(obj *server.Object)                           {}
func (s *stubHost) ObjectSetOff(obj *server.Object)                          {}
func (s *stubHost) UnitUnsetXStatus(obj *server.Object, mask uint32)         {}
func (s *stubHost) UnitSetXStatus(obj *server.Object, mask uint32)           {}
func (s *stubHost) MarkObjAnimFrame(obj *server.Object, frame uint32)        {}
func (s *stubHost) AddOwnedScriptRef(ownerID, ownedID int32)                 {}
func (s *stubHost) UnitGetHP(obj *server.Object) uint16                      { return obj.HealthData.Cur }
func (s *stubHost) UnitSetHP(obj *server.Object, hp uint16)                  { obj.HealthData.Cur = hp }
func (s *stubHost) InventoryFirst(obj *server.Object) *server.Object         { return obj.InvFirstItem }
func (s *stubHost) InventoryNext(item *server.Object) *server.Object         { return item.InvNextItem }
func (s *stubHost) InventoryPut(holder, item *server.Object, flags int)      {}
func (s *stubHost) ScriptIndexByEvent(name string) int32                     { return s.events[name] }
func (s *stubHost) ScriptCallbackName(idx int) (string, bool)                { v, ok := s.cbNames[idx]; return v, ok }
func (s *stubHost) ReadLegacyScript(cb *server.ScriptCallback)               {}
func (s *stubHost) SpellIDByName(name string) int                            { return s.spells[name] }
func (s *stubHost) SpellNameByID(id int) string                              { return s.spellNames[id] }
func (s *stubHost) AbilityIDByName(name string) int                          { return 0 }
func (s *stubHost) AbilityNameByID(id int) string                            { return "" }
func (s *stubHost) GuideIDByName(name string) int                            { return 0 }
func (s *stubHost) GuideNameByID(id int) string                              { return "" }
func (s *stubHost) ModifierIDByName(name string) int                         { return -1 }
func (s *stubHost) ModifierDescByID(id int) uintptr                          { return 0 }
func (s *stubHost) SetItemModifiers(obj *server.Object, attrs *[5]uint32)    {}
func (s *stubHost) WeaponDefaultDurability(typeInd int) (uint16, bool)       { return 0, false }
func (s *stubHost) ArmorDefaultDurability(typeInd int) (uint16, bool)        { return 0, false }
func (s *stubHost) CopyLightFromDrawable(obj *server.Object, dst *[140]byte) {}
func (s *stubHost) ReadWriteColorLight(buf *[140]byte, version int16, rw func(unsafe.Pointer, uint32)) {
}
func (s *stubHost) ClampLegacyLight(buf *[140]byte)                               {}
func (s *stubHost) ObeliskOnMinimap(extent uint32) bool                           { return false }
func (s *stubHost) MonsterDefByTypeInd(typeInd int) *server.MonsterDef            { return nil }
func (s *stubHost) MonsterOnSpawnSpellcaster(obj *server.Object)                  {}
func (s *stubHost) MonsterIsZombie(obj *server.Object) bool                       { return false }
func (s *stubHost) SetNPCColor(obj *server.Object, slot byte, rgb unsafe.Pointer) {}
func (s *stubHost) ReadNPCVoiceSet(obj *server.Object)                            {}
func (s *stubHost) NPCEquipWeapon(npc, item *server.Object)                       {}
func (s *stubHost) NPCEquipArmor(npc, item *server.Object)                        {}
func (s *stubHost) NPCFinishLoad(npc *server.Object)                              {}
func (s *stubHost) SetPoisonData(obj *server.Object, power int)                   {}
func (s *stubHost) ReadShopItem(item unsafe.Pointer, version int)                 {}
func (s *stubHost) WriteShopItem(item unsafe.Pointer)                             {}
func (s *stubHost) AIActionIDByName(name string) int                              { return 0 }
func (s *stubHost) AIActionNameByID(id int) string                                { return "" }
func (s *stubHost) StackActionIDByName(name string) int                           { return 0 }
func (s *stubHost) StackActionNameByID(id int) string                             { return "" }
func (s *stubHost) StackActionArgCount(actID int) uint8                           { return 0 }
func (s *stubHost) StackActionArgKind(actID, argIdx int) uint32                   { return 0 }
func (s *stubHost) AssignIfGreater(val *int32, delta int32) {
	if *val != 0 {
		*val += delta
		if *val < 1 {
			*val = 1
		}
	}
}
func (s *stubHost) CountMonsterBuffs(obj *server.Object) uint8                            { return 0 }
func (s *stubHost) FirstBuffID() int                                                      { return -1 }
func (s *stubHost) NextBuffID(id int) int                                                 { return -1 }
func (s *stubHost) TestUnitBuff(obj *server.Object, id int) bool                          { return false }
func (s *stubHost) BuffPower(obj *server.Object, id int) uint8                            { return 0 }
func (s *stubHost) BuffTimer(obj *server.Object, id int) uint32                           { return 0 }
func (s *stubHost) ApplyEnchantSpell(obj *server.Object, enc server.EnchantID, level int) {}
func (s *stubHost) ShieldDurSpell(obj *server.Object) *server.DurSpell                    { return nil }
func (s *stubHost) GlyphTypeID() uint32                                                   { return 1 }
func (s *stubHost) NewPlayerTypeID() uint32                                               { return 2 }
func (s *stubHost) DirectionToAngle(x, y uint32) int32                                    { return 0 }
func (s *stubHost) IndexedDirection(dir int32) (x, y, ret int32)                          { return 0, 0, 0 }

func TestGoldRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gold.bin")
	h := &stubHost{}
	c := New(h)

	cf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	h.cf = cf

	goldVal := uint32(750)
	src := &server.Object{
		Extent:      42,
		ScriptIDVal: 7,
		PosVec:      types.Pointf{X: 120.5, Y: 340.25},
		InitData:    unsafe.Pointer(&goldVal),
	}
	if res := c.XFerGold(src); res != 1 {
		t.Fatalf("write XFerGold = %d, want 1", res)
	}
	cf.Close()

	cf, err = cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer cf.Close()
	h.cf = cf

	var readGold uint32
	dst := &server.Object{InitData: unsafe.Pointer(&readGold)}
	if res := c.XFerGold(dst); res != 1 {
		t.Fatalf("read XFerGold = %d, want 1", res)
	}
	if dst.Extent != 42 || dst.ScriptIDVal != 7 || dst.PosVec != src.PosVec || readGold != 750 {
		t.Fatalf("round-trip mismatch: extent=%d script=%d pos=%v gold=%d", dst.Extent, dst.ScriptIDVal, dst.PosVec, readGold)
	}
}

func TestScriptHandlerRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "script.bin")
	h := &stubHost{
		events:  map[string]int32{"OnDoorOpen": 9},
		cbNames: map[int]string{9: "OnDoorOpen"},
	}
	c := New(h)

	cf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	h.cf = cf
	in := server.ScriptCallback{Flags: 0x1234, Func: 9}
	if res := c.ReadWriteScriptHandler(&in, nil); res != 1 {
		t.Fatalf("write script handler = %d", res)
	}
	cf.Close()

	cf, err = cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer cf.Close()
	h.cf = cf
	var out server.ScriptCallback
	if res := c.ReadWriteScriptHandler(&out, nil); res != 1 {
		t.Fatalf("read script handler = %d", res)
	}
	if out.Func != 9 || out.Flags != 0x1234 {
		t.Fatalf("got %+v, want Func=9 Flags=0x1234", out)
	}
}

func TestInterestingXFer(t *testing.T) {
	exitData := ExitDestination{Pos: types.Pointf{X: 100, Y: 200}}
	obj := &server.Object{Extent: 10, CollideData: unsafe.Pointer(&exitData)}
	h := &stubHost{
		wallSize:  Int2{X: 2, Y: 3},
		objs:      []*server.Object{obj},
		typeNames: map[*server.Object]string{obj: "Exit"},
		kinds:     map[string]Kind{"Exit": KindExit},
	}
	c := New(h)
	next := c.InterestingXFer(&Int2{X: 100, Y: 200}, 500)
	if next != 501 || obj.Extent != 500 || obj.ScriptIDVal != 10 {
		t.Fatalf("extent update mismatch: next=%d extent=%d script=%d", next, obj.Extent, obj.ScriptIDVal)
	}
	wantPos := types.Pointf{X: 100 + (100 - 46), Y: 200 + (200 - 69)}
	if exitData.Pos != wantPos {
		t.Fatalf("exit pos = %v, want %v", exitData.Pos, wantPos)
	}
}

func TestCStrLen(t *testing.T) {
	if got := cStrLen(nil); got != 0 {
		t.Fatalf("cStrLen(nil) = %d, want 0", got)
	}
	empty := []byte{0}
	if got := cStrLen(unsafe.Pointer(&empty[0])); got != 0 {
		t.Fatalf("cStrLen(empty) = %d, want 0", got)
	}
	str := []byte("opennox\x00tail")
	if got := cStrLen(unsafe.Pointer(&str[0])); got != 7 {
		t.Fatalf("cStrLen(str) = %d, want 7", got)
	}
}
