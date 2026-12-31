package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/alloc"
)

type testPrinter struct{}

func (testPrinter) Print(cl console.Color, str string)                     {}
func (testPrinter) Printf(cl console.Color, format string, args ...any) {}

func newTestServer(t *testing.T) *Server {
	t.Helper()
	sm := strman.New()
	s := New(nil, testPrinter{}, sm)
	s.Types.Free()
	t.Cleanup(func() {
		s.Types.Free()
		s.Close()
	})
	return s
}

func saveGameFlags(t *testing.T) {
	t.Helper()
	orig := noxflags.GetGame()
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(orig)
	})
}

func TestDifferentialTileAndUnsafe(t *testing.T) {
	var td TileDef
	copy(td.NameBuf[:], "GrassTile\x00extra")
	if got := td.Name(); got != "GrassTile" {
		t.Fatalf("TileDef.Name() = %q, want %q", got, "GrassTile")
	}

	var x int
	if got := interfaceAddr(&x); got != uintptr(unsafe.Pointer(&x)) {
		t.Fatalf("interfaceAddr(&x) = %#x, want %#x", got, uintptr(unsafe.Pointer(&x)))
	}
	if got := interfaceAddr(nil); got != 0 {
		t.Fatalf("interfaceAddr(nil) = %#x, want 0", got)
	}
}

func TestDifferentialSimpleObjectDataAccessors(t *testing.T) {
	var elev ElevatorUpdateData
	elev.Field_0 = 77
	obj := Object{UpdateData: unsafe.Pointer(&elev)}
	if obj.UpdateDataElevator() != &elev || obj.UpdateDataElevator().Field_0 != 77 {
		t.Fatalf("UpdateDataElevator mismatch")
	}

	var miss MissileUpdateData
	miss.SpellID = 12
	obj.UpdateData = unsafe.Pointer(&miss)
	if obj.UpdateDataMissile() != &miss || obj.UpdateDataMissile().SpellID != 12 {
		t.Fatalf("UpdateDataMissile mismatch")
	}

	var mover MoverUpdateData
	mover.Field_2 = 99
	obj.UpdateData = unsafe.Pointer(&mover)
	if obj.UpdateDataMover() != &mover || obj.UpdateDataMover().Field_2 != 99 {
		t.Fatalf("UpdateDataMover mismatch")
	}

	var sp SpellProjectileUpdateData
	sp.Spell12 = 5
	obj.UpdateData = unsafe.Pointer(&sp)
	if obj.UpdateDataSpellProjectile() != &sp || obj.UpdateDataSpellProjectile().Spell12 != 5 {
		t.Fatalf("UpdateDataSpellProjectile mismatch")
	}

	obj.UpdateData = unsafe.Pointer(uintptr(alloc.DeadWord))
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected UpdateDataSpellProjectile on dead ptr to panic")
			}
		}()
		obj.UpdateDataSpellProjectile()
	}()
}

func TestDifferentialDialogFlags(t *testing.T) {
	cases := []struct {
		in   string
		want DialogFlags
	}{
		{"NORMAL", 0x0},
		{"normal", 0x0},
		{"YESNO", 0x1},
		{"yesno", 0x1},
		{"NEXT", 0x2},
		{"YesNoNext", 0x3},
		{"UNKNOWN", 0x0},
		{"", 0x0},
	}
	for _, tc := range cases {
		if got := ParseDialogFlags(tc.in); got != tc.want {
			t.Fatalf("ParseDialogFlags(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestDifferentialNPCs(t *testing.T) {
	var npcs serverNPCs
	npcs.Init()

	if got := npcs.ByID(42); got != nil {
		t.Fatalf("ByID(42) on empty table = %v, want nil", got)
	}
	if got := npcs.Set328(42, 99); got != nil {
		t.Fatalf("Set328(42) on empty table = %v, want nil", got)
	}

	n1 := npcs.New(10)
	if n1 == nil || n1.IDVal != 10 || n1.LiveVal != 1 {
		t.Fatalf("New(10) = %+v", n1)
	}
	if n1.C() != unsafe.Pointer(n1) {
		t.Fatalf("NPC.C() mismatch")
	}
	n1.ArmorEquip = 0x55
	n1.WeaponEquip = 0xAA
	ae, ad := n1.ArmorData()
	we, wd := n1.WeaponData()
	if ae != 0x55 || ad != &n1.Armor || we != 0xAA || wd != &n1.Weapon {
		t.Fatalf("ArmorData/WeaponData mismatch")
	}

	if got := npcs.ByID(10); got != n1 {
		t.Fatalf("ByID(10) = %p, want %p", got, n1)
	}
	if got := npcs.Set328(10, 777); got != n1 || n1.Field1312 != 777 {
		t.Fatalf("Set328(10, 777) failed: %v, Field1312=%d", got, n1.Field1312)
	}

	// Fill remaining slots to test exhaustion returning nil.
	for i := 1; i < maxNPCs; i++ {
		if npcs.New(100+i) == nil {
			t.Fatalf("New(%d) returned nil unexpectedly", 100+i)
		}
	}
	if got := npcs.New(9999); got != nil {
		t.Fatalf("New on full table = %p, want nil", got)
	}
}

func TestDifferentialObjectPlayer(t *testing.T) {
	saveGameFlags(t)
	s := newTestServer(t)
	s.Spells.Init()
	s.Teams.Reset()
	var packets int
	s.NetSendPacketXxx = func(a1 int, buf []byte, a4, a5, a6 int) int {
		packets++
		return len(buf)
	}

	// Non-player ChangeScore / changeScore are no-ops.
	nonPlayer := &Object{serverHandle: s.handle, ObjClass: object.ClassMonster}
	nonPlayer.ChangeScore(5)
	nonPlayer.changeScore(5)
	if packets != 0 {
		t.Fatalf("non-player ChangeScore sent packets: %d", packets)
	}

	// Player with team.
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost)
	tm := s.Teams.Create(1)
	if tm == nil {
		t.Fatalf("Teams.Create(1) failed")
	}
	pl := &Player{}
	ud := &PlayerUpdateData{Player: pl}
	u := &Object{
		serverHandle: s.handle,
		ObjClass:   object.ClassPlayer,
		NetCode:    42,
		UpdateData: unsafe.Pointer(ud),
		TeamVal:    ObjectTeam{ID: tm.ID()},
	}
	u.ChangeScore(10)
	if pl.Lessons != 10 || tm.Lessons != 10 {
		t.Fatalf("ChangeScore: pl.Lessons=%d tm.Lessons=%d", pl.Lessons, tm.Lessons)
	}
	if packets == 0 {
		t.Fatalf("expected packets to be sent on ChangeScore")
	}

	// PlayerSpellPhoneme and PlayerActionPhoneme.
	s.SetFrame(100)
	ud.Field47_0 = 9
	u.PlayerSpellPhoneme(spell.PhonUN, sound.SoundSpellPhonemeUp, false)
	if ud.SpellCastStart != 100 || ud.Field47_0 != 0 {
		t.Fatalf("first phoneme: SpellCastStart=%d Field47_0=%d", ud.SpellCastStart, ud.Field47_0)
	}
	s.SetFrame(150)
	u.PlayerSpellPhoneme(spell.PhonZO, sound.SoundSpellPhonemeDown, false)
	if ud.SpellCastStart != 100 {
		t.Fatalf("non-reset phoneme changed SpellCastStart to %d", ud.SpellCastStart)
	}
	u.PlayerSpellPhoneme(spell.PhonET, sound.SoundSpellPhonemeLeft, true)
	if ud.SpellCastStart != 150 {
		t.Fatalf("reset phoneme did not update SpellCastStart: %d", ud.SpellCastStart)
	}

	// Chat mode ignores PlayerActionPhoneme.
	noxflags.SetGame(noxflags.GameModeChat)
	prevEvents := len(s.Audio.delayedObj)
	u.PlayerActionPhoneme(player.CCSpellGestureUp, true)
	if len(s.Audio.delayedObj) != prevEvents {
		t.Fatalf("GameModeChat should ignore PlayerActionPhoneme")
	}

	noxflags.UnsetGame(noxflags.GameModeChat)
	gestures := []player.CtrlCode{
		player.CCSpellGestureUp,
		player.CCSpellGestureDown,
		player.CCSpellGestureLeft,
		player.CCSpellGestureRight,
		player.CCSpellGestureUpperRight,
		player.CCSpellGestureUpperLeft,
		player.CCSpellGestureLowerRight,
		player.CCSpellGestureLowerLeft,
	}
	for _, cc := range gestures {
		ud.SpellCastStart = 0
		u.PlayerActionPhoneme(cc, false)
	}
	if len(s.Audio.delayedObj) != prevEvents+len(gestures) {
		t.Fatalf("expected %d audio events, got %d", prevEvents+len(gestures), len(s.Audio.delayedObj))
	}
}

func TestDifferentialDoors(t *testing.T) {
	saveGameFlags(t)
	s := newTestServer(t)

	if s.Doors.Sub_4D72C0() {
		t.Fatalf("default Sub_4D72C0 = true, want false")
	}
	s.Doors.Sub_4D72B0(true)
	if !s.Doors.Sub_4D72C0() {
		t.Fatalf("Sub_4D72C0 after Set(true) = false")
	}

	// Register key types.
	addType := func(name string) int {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatalf("ReadObjectType(%s): %v", name, err)
		}
		return s.Types.IndByID(name)
	}
	silverInd := addType("SilverKey")
	goldInd := addType("GoldKey")
	rubyInd := addType("RubyKey")
	sapphireInd := addType("SapphireKey")
	otherInd := addType("Apple")

	// Set up players for PlayersHaveSilverKey:
	// pl0: inactive
	// pl1: active, nil PlayerUnit
	// pl2: active, PlayerUnit with non-silver item
	// pl3: active, PlayerUnit with silver key
	s.Players.ResetAll()
	pl0 := s.Players.NewRaw(0)
	pl0.Active = 0
	pl1 := s.Players.NewRaw(1)
	pl1.Active = 1
	pl1.PlayerUnit = nil

	apple := &Object{TypeInd: uint16(otherInd), ObjClass: object.ClassFood}
	u2 := &Object{InvFirstItem: apple}
	pl2 := s.Players.NewRaw(2)
	pl2.Active = 1
	pl2.PlayerUnit = u2

	if got := s.PlayersHaveSilverKey(); got != nil {
		t.Fatalf("PlayersHaveSilverKey without silver key = %v, want nil", got)
	}

	silverKey := &Object{TypeInd: uint16(silverInd), ObjClass: object.ClassKey}
	u3 := &Object{InvFirstItem: silverKey}
	pl3 := s.Players.NewRaw(3)
	pl3.Active = 1
	pl3.PlayerUnit = u3

	if got := s.PlayersHaveSilverKey(); got != silverKey {
		t.Fatalf("PlayersHaveSilverKey = %p, want %p", got, silverKey)
	}

	// DoorCheckKey tests.
	doorUD := &DoorUpdateData{}
	door := &Object{UpdateData: unsafe.Pointer(doorUD)}
	holder := &Object{ObjClass: object.ClassPlayer}

	// Lock == 5 returns nil.
	doorUD.Lock = 5
	if got := s.DoorCheckKey(holder, door); got != nil {
		t.Fatalf("lock=5 expected nil, got %v", got)
	}

	// Door with owner returns nil.
	doorUD.Lock = 1
	door.ObjOwner = holder
	if got := s.DoorCheckKey(holder, door); got != nil {
		t.Fatalf("owned door expected nil, got %v", got)
	}
	door.ObjOwner = nil

	// Build inventory with non-key + keys.
	goldKey := &Object{TypeInd: uint16(goldInd), ObjClass: object.ClassKey}
	rubyKey := &Object{TypeInd: uint16(rubyInd), ObjClass: object.ClassKey}
	sapphireKey := &Object{TypeInd: uint16(sapphireInd), ObjClass: object.ClassKey}
	ownSilver := &Object{TypeInd: uint16(silverInd), ObjClass: object.ClassKey}
	apple.InvNextItem = goldKey
	goldKey.InvNextItem = rubyKey
	rubyKey.InvNextItem = sapphireKey
	sapphireKey.InvNextItem = ownSilver
	holder.InvFirstItem = apple

	for lock, want := range map[byte]*Object{
		1: ownSilver,
		2: goldKey,
		3: rubyKey,
		4: sapphireKey,
		0: nil,
	} {
		doorUD.Lock = lock
		if got := s.DoorCheckKey(holder, door); got != want {
			t.Fatalf("DoorCheckKey(lock=%d) = %p, want %p", lock, got, want)
		}
	}

	// Quest shared silver key fallback.
	holder.InvFirstItem = nil
	doorUD.Lock = 1
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeQuest)
	s.Doors.Sub_4D72B0(true)
	if got := s.DoorCheckKey(holder, door); got != silverKey {
		t.Fatalf("DoorCheckKey quest fallback = %p, want %p", got, silverKey)
	}
}

func TestDifferentialWeaponsArmorAndItems(t *testing.T) {
	saveGameFlags(t)
	s := newTestServer(t)

	// Register one weapon type and one armor type.
	if err := s.Types.ReadObjectType(&things.Thing{Name: "Bow"}); err != nil {
		t.Fatalf("ReadObjectType(Bow): %v", err)
	}
	if err := s.Types.ReadObjectType(&things.Thing{Name: "LeatherArmor"}); err != nil {
		t.Fatalf("ReadObjectType(LeatherArmor): %v", err)
	}
	if err := s.Types.ReadObjectType(&things.Thing{Name: "LeatherArmorDestroyed"}); err != nil {
		t.Fatalf("ReadObjectType(LeatherArmorDestroyed): %v", err)
	}

	// Exercise client-mode lookup first.
	noxflags.ResetGame()
	s.Types.ClientTypeByID = func(id string) int {
		if id == "Bow" {
			return s.Types.IndByID("Bow")
		}
		if id == "LeatherArmor" {
			return s.Types.IndByID("LeatherArmor")
		}
		return 0
	}
	s.Nox_xxx_equipWeapon_4157C0()
	s.Nox_xxx_equipWeapon_4157C0() // idempotent when ready
	s.Nox_xxx_equipArmor_415AB0()
	s.Nox_xxx_equipArmor_415AB0() // idempotent when ready

	// Re-run in host mode via ReloadItems().
	s.Weapons.ready = false
	s.Armor.ready = false
	s.Modif.ready = false
	noxflags.SetGame(noxflags.GameHost)
	s.ReloadItems()

	// Weapon lookups.
	bowInd := s.Types.IndByID("Bow")
	if got := s.Weapons.Sub_415840(0x4); got != bowInd {
		t.Fatalf("Sub_415840(0x4) = %d, want %d", got, bowInd)
	}
	if got := s.Weapons.Sub_415840(0x80000000); got != 0 {
		t.Fatalf("Sub_415840(missing) = %d, want 0", got)
	}
	if got := s.Weapons.Nox_xxx_ammoCheck_415880(bowInd); got != 0x4 {
		t.Fatalf("ammoCheck(bowInd) = %#x, want 0x4", got)
	}
	if got := s.Weapons.Nox_xxx_ammoCheck_415880(99999); got != 0 {
		t.Fatalf("ammoCheck(missing) = %#x, want 0", got)
	}
	if got := s.Weapons.Sub_415910("bow"); got != 0x4 {
		t.Fatalf("Sub_415910(bow) = %#x, want 0x4", got)
	}
	if got := s.Weapons.Sub_415910("no_such_weapon"); got != 0 {
		t.Fatalf("Sub_415910(missing) = %#x, want 0", got)
	}
	if got := s.Weapons.Nox_xxx_weaponInventoryEquipFlags_415820(nil); got != 0 {
		t.Fatalf("weaponInventoryEquipFlags(nil) = %#x, want 0", got)
	}
	if got := s.Weapons.Nox_xxx_weaponInventoryEquipFlags_415820(&Object{TypeInd: uint16(bowInd)}); got != 0x4 {
		t.Fatalf("weaponInventoryEquipFlags(bow) = %#x, want 0x4", got)
	}
	if got := s.Weapons.Sub_4159B0(0x4); got != "Bow" {
		t.Fatalf("Sub_4159B0(0x4) = %q, want Bow", got)
	}
	if got := s.Weapons.Sub_4159B0(0x80000000); got != "" {
		t.Fatalf("Sub_4159B0(missing) = %q, want empty", got)
	}
	if got := s.Sub415A30("bow"); got == nil || got.Ind() != bowInd {
		t.Fatalf("Sub415A30(bow) = %v", got)
	}
	if got := s.Sub415A30("no_such_weapon"); got != nil {
		t.Fatalf("Sub415A30(missing) = %v, want nil", got)
	}
	if got := s.Sub415A30("CrossBow"); got != nil { // known name, TypeInd == 0
		t.Fatalf("Sub415A30(CrossBow) = %v, want nil", got)
	}

	// Armor lookups.
	leatherInd := s.Types.IndByID("LeatherArmor")
	if got := s.Armor.Sub_415CD0(0x8000); got != leatherInd {
		t.Fatalf("Armor.Sub_415CD0 = %d, want %d", got, leatherInd)
	}
	if got := s.Armor.Sub_415CD0(0x80000000); got != 0 {
		t.Fatalf("Armor.Sub_415CD0(missing) = %d, want 0", got)
	}
	if got := s.Armor.Sub_415D10(leatherInd); got != 0x8000 {
		t.Fatalf("Armor.Sub_415D10 = %#x, want 0x8000", got)
	}
	if got := s.Armor.Sub_415D10(99999); got != 0 {
		t.Fatalf("Armor.Sub_415D10(missing) = %#x, want 0", got)
	}
	if got := s.Armor.Nox_xxx_unitArmorInventoryEquipFlags_415C70(&Object{TypeInd: uint16(leatherInd)}); got != 0x8000 {
		t.Fatalf("unitArmorInventoryEquipFlags(leather) = %#x, want 0x8000", got)
	}
	if got := s.Armor.Nox_xxx_unitArmorInventoryEquipFlags_415C70(&Object{TypeInd: 9999}); got != 0 {
		t.Fatalf("unitArmorInventoryEquipFlags(missing) = %#x, want 0", got)
	}
	if got := s.Armor.Sub_415DF0("leatherarmor"); got != 0x8000 {
		t.Fatalf("Armor.Sub_415DF0 = %#x, want 0x8000", got)
	}
	if got := s.Armor.Sub_415DF0("unknown"); got != 0 {
		t.Fatalf("Armor.Sub_415DF0(unknown) = %#x, want 0", got)
	}
	if got := s.Armor.Sub_415E40(0x8000); got != "LeatherArmor" {
		t.Fatalf("Armor.Sub_415E40 = %q, want LeatherArmor", got)
	}
	if got := s.Armor.Sub_415E40(0x80000000); got != "" {
		t.Fatalf("Armor.Sub_415E40(missing) = %q, want empty", got)
	}
	if got := s.Sub415EC0("leatherarmor"); got == nil || got.Ind() != leatherInd {
		t.Fatalf("Sub415EC0(leatherarmor) = %v", got)
	}
	if got := s.Sub415EC0("unknown"); got != nil {
		t.Fatalf("Sub415EC0(unknown) = %v, want nil", got)
	}
	if got := s.Sub415EC0("ChainTunic"); got != nil { // known name, TypeInd == 0
		t.Fatalf("Sub415EC0(ChainTunic) = %v, want nil", got)
	}
	_ = s.Armor.Sub_415B60(&Object{TypeInd: uint16(leatherInd)})
	_ = s.Armor.Sub_415B60(&Object{TypeInd: 9999})

	// Sub4537F0 marks allowed on weapon and armor types.
	s.Types.ByInd(bowInd).SetAllowed(false)
	s.Types.ByInd(leatherInd).SetAllowed(false)
	s.Sub4537F0()
	if !s.Types.ByInd(bowInd).Allowed() || !s.Types.ByInd(leatherInd).Allowed() {
		t.Fatalf("Sub4537F0 did not mark Bow/LeatherArmor allowed")
	}
}

func TestDifferentialTradeSession(t *testing.T) {
	sess := &TradeSession{}
	other := &TradeSession{}
	ud := &PlayerUpdateData{Trade70: other}
	obj := &Object{ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(ud)}

	// Non-player attach/detach.
	if got := sess.AttachPlayer(obj); got != sess || sess.Field0 != 1 || ud.Trade70 != other {
		t.Fatalf("AttachPlayer(non-player) unexpected state")
	}
	if got := sess.DetachPlayer(obj); got != unsafe.Pointer(obj) || sess.Field0 != 0 || ud.Trade70 != other {
		t.Fatalf("DetachPlayer(non-player) unexpected state")
	}

	// Player with other session attached.
	obj.ObjClass = object.ClassPlayer
	if got := sess.DetachPlayer(obj); got != unsafe.Pointer(ud) || ud.Trade70 != other {
		t.Fatalf("DetachPlayer(other session) mutated Trade70")
	}

	// Player attach and detach.
	sess.AttachPlayer(obj)
	if ud.Trade70 != sess {
		t.Fatalf("AttachPlayer(player) did not bind Trade70")
	}

	// OfferTotal for both players.
	var gold1, gold2 uint32 = 100, 250
	p2 := &Object{}
	sess.Player1 = obj
	sess.Player2 = p2
	sess.GoldObj1 = &Object{InitData: unsafe.Pointer(&gold1)}
	sess.GoldObj2 = &Object{InitData: unsafe.Pointer(&gold2)}
	itA := &TradeItem{Item: &Object{NetCode: 11}, Cost: 30}
	itB := &TradeItem{Item: &Object{NetCode: 22}, Cost: 45}
	itA.Next = itB
	sess.Offer1 = itA
	sess.Offer2 = &TradeItem{Item: &Object{NetCode: 33}, Cost: 5}
	if got := sess.OfferTotal(obj); got != 175 {
		t.Fatalf("OfferTotal(p1) = %d, want 175", got)
	}
	if got := sess.OfferTotal(p2); got != 255 {
		t.Fatalf("OfferTotal(p2) = %d, want 255", got)
	}

	// FindByNetCode and FindShopTradeItem.
	if (*TradeItem)(nil).FindByNetCode(11) != nil {
		t.Fatalf("nil.FindByNetCode != nil")
	}
	if itA.FindByNetCode(22) != itB || itA.FindByNetCode(99) != nil {
		t.Fatalf("FindByNetCode mismatch")
	}
	if p2.FindShopTradeItem(11) != nil {
		t.Fatalf("FindShopTradeItem without UpdateData != nil")
	}
	if obj.FindShopTradeItem(11) != nil {
		t.Fatalf("FindShopTradeItem with nil ShopItems != nil")
	}
	sess.ShopItems = itA
	if obj.FindShopTradeItem(22) != itB.Item || obj.FindShopTradeItem(99) != nil {
		t.Fatalf("FindShopTradeItem lookup mismatch")
	}
	sess.DetachPlayer(obj)
	if ud.Trade70 != nil || obj.FindShopTradeItem(11) != nil {
		t.Fatalf("DetachPlayer did not clear Trade70")
	}
}
