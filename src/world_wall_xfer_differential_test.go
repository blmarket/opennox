package opennox

import (
	"image"
	"math"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"
	crypt "github.com/opennox/noxcrypt"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func diffWriteSyntheticMapHeader(t *testing.T, path string, magic uint32, validInfo bool) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := cryptfile.OpenGlobal(path, cryptfile.WriteOnly, crypt.MapKey); err != nil {
		t.Fatalf("OpenGlobal write: %v", err)
	}
	defer cryptfile.Close()
	cf := cryptfile.Global()
	cf.WriteU32(magic)
	if magic == 0xFADEFACE {
		cf.WriteU32(0x12345678)
	}
	var pad [32]byte
	cf.Write(pad[:])
	if validInfo {
		if err := legacy.Nox_server_mapRWMapInfo_42A6E0(cf, nil); err != nil {
			t.Fatalf("write MapInfo: %v", err)
		}
	} else {
		// Write invalid MapInfo section version (99) so read fails.
		cf.WriteU16(99)
	}
}

func TestDifferentialMapGenAndDownloads(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	saveMemmapBytes(t, 0x587000, 198380, 8)
	*memmap.PtrUint16(0x587000, 198380) = 2
	*memmap.PtrUint32(0x587000, 198384) = 0x12345

	var info server.MapInfo
	nox_xxx_mapGenMakeInfo_4D5DB0(&info)
	if info.Version != 2 {
		t.Fatalf("expected info.Version=2, got %d", info.Version)
	}

	if got := generatedMapTheme("#estate.map"); got != "estate" {
		t.Fatalf("generatedMapTheme(#estate.map) = %q, want estate", got)
	}
	if got := generatedMapTheme("bunker.map"); got != "bunker" {
		t.Fatalf("generatedMapTheme(bunker.map) = %q, want bunker", got)
	}
	if got := generatedMapTheme("#dungeon"); got != "dungeon" {
		t.Fatalf("generatedMapTheme(#dungeon) = %q, want dungeon", got)
	}
	if got := generatedMapTheme(""); got != "" {
		t.Fatalf("generatedMapTheme(\"\") = %q, want empty", got)
	}

	// maps_download.go: onDataPathSet hook and clientGetServerMap.
	origSrv := mapsend.srv
	origNotMP := gameIsNotMultiplayer
	t.Cleanup(func() {
		mapsend.srv = origSrv
		gameIsNotMultiplayer = origNotMP
	})

	tmp := t.TempDir()
	datapath.SetData(tmp)
	for _, fn := range onDataPathSet {
		fn()
	}
	if mapsend.srv == nil {
		t.Fatalf("expected mapsend.srv to be initialized by onDataPathSet hook")
	}

	s.nox_xxx_gameSetMapPath_409D70("testmp.map")
	gameIsNotMultiplayer = false
	if got := clientGetServerMap(); got != "testmp.map" {
		t.Fatalf("clientGetServerMap(mp) = %q, want testmp.map", got)
	}
	gameIsNotMultiplayer = true
	nox_xxx_gameSetSoloSavePath_4DB270("solo_save.map")
	if got := clientGetServerMap(); got != "solo_save.map" {
		t.Fatalf("clientGetServerMap(solo) = %q, want solo_save.map", got)
	}
}

func TestDifferentialMapsList(t *testing.T) {
	setupDiffServerClient(t)
	tmp := t.TempDir()
	datapath.SetData(tmp)

	// No solo maps yet.
	if nox_xxx_checkHasSoloMaps() {
		t.Fatalf("expected no solo maps in empty dir")
	}

	// Missing maps dir -> scanAllMaps returns error.
	if err := nox_common_scanAllMaps_4D07F0(diffQuietLogger()); err == nil {
		t.Fatalf("expected error scanning missing maps dir")
	}

	// Create maps dir with a valid map, a long-named map (>9 chars -> truncated and fails checkMapFile), and solo map.
	mapsDir := filepath.Join(tmp, "maps")
	if err := os.MkdirAll(mapsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Copy a real small MP map from nox-data if available, or synthesize one.
	srcMap := filepath.Join("/home/blmarket/proj/nox-data", "maps", "Bunker", "Bunker.map")
	if data, err := os.ReadFile(srcMap); err == nil {
		diffWriteFile(t, filepath.Join(mapsDir, "bunker", "bunker.map"), data)
		// Also create a long map name (>9 chars) so len(name) > 9 triggers truncation to 8 chars,
		// which then fails nox_common_checkMapFile because the truncated dir doesn't exist.
		diffWriteFile(t, filepath.Join(mapsDir, "verylongmapname", "verylongmapname.map"), data)
	} else {
		diffWriteSyntheticMapHeader(t, filepath.Join(mapsDir, "bunker", "bunker.map"), 0xFADEBEEF, true)
	}

	if err := nox_common_scanAllMaps_4D07F0(diffQuietLogger()); err != nil {
		t.Fatalf("nox_common_scanAllMaps_4D07F0: %v", err)
	}

	// Directly exercise nox_common_scanAddMap branches: long name truncation + invalid file + valid file.
	nox_common_scanAddMap("1234567890")
	diffWriteSyntheticMapHeader(t, filepath.Join(mapsDir, "badmap", "badmap.map"), 0xFADEBEEF, false)
	nox_common_scanAddMap("badmap")
	diffWriteSyntheticMapHeader(t, filepath.Join(mapsDir, "okmap", "okmap.map"), 0xFADEBEEF, true)
	nox_common_scanAddMap("okmap")

	// Clear maplist cleanly at end.
	t.Cleanup(func() {
		nox_common_list_clear_425760(legacy.Get_nox_common_maplist())
	})

	// Solo map existence check.
	diffWriteFile(t, filepath.Join(mapsDir, "con01a", "con01a.map"), []byte("x"))
	if !nox_xxx_checkHasSoloMaps() {
		t.Fatalf("expected hasSoloMaps to be true")
	}
}

func TestDifferentialWaypointGroupByID(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	s.Map.Init()
	s.WPs.Sub_579A30()
	s.MapGroups.Init()
	t.Cleanup(func() {
		s.WPs.Sub_579A30()
		s.MapGroups.Free()
	})
	noxflags.SetGame(noxflags.GameHost)

	if g := s.getWaypointGroupByID("missing"); g != nil {
		t.Fatalf("expected nil for missing waypoint group")
	}

	wp := s.WPs.Nox_xxx_waypointNewNotMap_579970(1, types.Ptf(100, 100))
	s.Nox_xxx_waypoint_5799C0()
	s.MapGroups.MapLoadAddGroup57C0C0("MyWPGroup", 1, byte(server.MapGroupWaypoints))
	s.MapGroups.Sub57C130([]uint32{uint32(wp.Ind())}, 1)
	s.MapGroups.Sub57C130([]uint32{99999}, 1) // non-existent waypoint index

	g := s.getWaypointGroupByID("MyWPGroup")
	if g == nil || g.ID() != "MyWPGroup" || len(g.Waypoints()) != 1 {
		t.Fatalf("unexpected waypoint group: %v", g)
	}
}

func TestDifferentialXferSaveAndShopItems(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	origTOC := objectTypeCode16ByInd
	origTOCLen := objectTypeCode16ByInd_len
	t.Cleanup(func() {
		objectTypeCode16ByInd = origTOC
		objectTypeCode16ByInd_len = origTOCLen
		s.Types.Free()
	})

	// Setup minimal object types.
	s.Types.Free()
	for _, nm := range []string{"DiffXferBase", "DiffXferItem", "DiffFieldGuide", "DiffAbilReward", "DiffSpellBook"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: nm}); err != nil {
			t.Fatalf("ReadObjectType(%s): %v", nm, err)
		}
	}
	tBase := s.Types.ByID("DiffXferBase")
	tItem := s.Types.ByID("DiffXferItem")
	tGuide := s.Types.ByID("DiffFieldGuide")
	tGuide.Xfer = legacy.Get_nox_xxx_XFerFieldGuide_4F6390()
	tAbil := s.Types.ByID("DiffAbilReward")
	tAbil.Xfer = legacy.Get_nox_xxx_XFerAbilityReward_4F6240()
	tSpell := s.Types.ByID("DiffSpellBook")

	// Prepare TOC mapping for both writing (sub_42C2E0) and reading (nox_xxx_objectTOCgetTT).
	objectTypeCode16ByInd = make([]uint16, 64)
	objectTypeCode16ByInd[tBase.Ind()] = 1
	objectTypeCode16ByInd[tItem.Ind()] = 2
	objectTypeCode16ByInd_len = 2

	// Populate legacy TOC map for reading via ObjectTOC section.
	tocPath := filepath.Join(t.TempDir(), "toc.bin")
	if err := cryptfile.OpenGlobal(tocPath, cryptfile.WriteOnly, crypt.MapKey); err != nil {
		t.Fatal(err)
	}
	cf := cryptfile.Global()
	cf.WriteU16(1) // version
	cf.WriteU16(2) // count
	cf.WriteU16(1)
	cf.WriteString8("DiffXferBase")
	cf.WriteU16(2)
	cf.WriteString8("DiffXferItem")
	cryptfile.Close()

	if err := cryptfile.OpenGlobal(tocPath, cryptfile.ReadOnly, crypt.MapKey); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Nox_server_mapRWObjectTOC_428B30(cryptfile.Global(), nil); err != nil {
		cryptfile.Close()
		t.Fatalf("read ObjectTOC: %v", err)
	}
	cryptfile.Close()

	// 1. Test nox_xxx_xfer_saveObj51DF90
	savePath := filepath.Join(t.TempDir(), "saveobj.bin")
	if err := cryptfile.OpenGlobal(savePath, cryptfile.WriteOnly, crypt.MapKey); err != nil {
		t.Fatal(err)
	}
	cf = cryptfile.Global()

	// 1a. Destroyed object -> returns 1 immediately.
	objDestroyed := s.Objs.NewObject(tBase)
	objDestroyed.ObjFlags |= object.FlagDestroyed
	if got := nox_xxx_xfer_saveObj51DF90(cf, objDestroyed); got != 1 {
		t.Fatalf("destroyed saveObj = %d, want 1", got)
	}

	// 1b. Object with unmapped TypeInd (sub_42C2E0 == 0) -> returns 0.
	objUnmapped := s.Objs.NewObject(tGuide)
	if got := nox_xxx_xfer_saveObj51DF90(cf, objUnmapped); got != 0 {
		t.Fatalf("unmapped saveObj = %d, want 0", got)
	}

	// 1c. Object whose CallXfer returns error (failing XferFunc) -> returns 0.
	failXfer := server.NewXfer("DiffFailXfer", func(obj *server.Object, a2 unsafe.Pointer) int {
		return 0
	})
	objBadXfer := s.Objs.NewObject(tBase)
	objBadXfer.Xfer = failXfer
	if got := nox_xxx_xfer_saveObj51DF90(cf, objBadXfer); got != 0 {
		t.Fatalf("fail Xfer saveObj = %d, want 0", got)
	}
	cryptfile.Close()

	// 1d. Valid object with inventory child using default xfer -> returns 1 and writes both cleanly.
	saveParentPath := filepath.Join(t.TempDir(), "saveparent.bin")
	if err := cryptfile.OpenGlobal(saveParentPath, cryptfile.WriteOnly, crypt.MapKey); err != nil {
		t.Fatal(err)
	}
	cf = cryptfile.Global()
	defXfer := server.NewXfer("DiffDefaultXfer", func(obj *server.Object, a2 unsafe.Pointer) int {
		if err := nox_xxx_XFerDefault4F49A0(cryptfile.Global(), obj, a2); err != nil {
			return 0
		}
		return 1
	})
	tBase.Xfer = defXfer
	tItem.Xfer = defXfer

	objParent := s.Objs.NewObject(tBase)
	objParent.Xfer = defXfer
	objParent.Extent = 42
	objParent.PosVec = types.Ptf(100, 200)
	objParent.Field34 = 77 // should be preserved

	objChild := s.Objs.NewObject(tItem)
	objChild.Xfer = defXfer
	objChild.Extent = 99
	objChild.PosVec = types.Ptf(100, 200)
	objParent.InvFirstItem = objChild
	objChild.InvHolder = objParent

	if got := nox_xxx_xfer_saveObj51DF90(cf, objParent); got != 1 {
		t.Fatalf("valid saveObj = %d, want 1", got)
	}
	if objParent.Field34 != 77 {
		t.Fatalf("Field34 not preserved on write: %d", objParent.Field34)
	}
	cryptfile.Close()

	// 2. Test nox_xxx_XFerDefault4F49A0 Read paths:
	// 2a. Read back the parent+child we just wrote!
	if err := cryptfile.OpenGlobal(saveParentPath, cryptfile.ReadOnly, crypt.MapKey); err != nil {
		t.Fatal(err)
	}
	cf = cryptfile.Global()
	tocID, _ := cf.ReadU16()
	if tocID != 1 {
		t.Fatalf("readback tocID = %d, want 1", tocID)
	}
	_, _ = cf.ReadAlignedU32() // section size
	readParent := s.Objs.NewObject(tBase)
	readParent.Xfer = defXfer
	readParent.Field34 = 55
	if err := nox_xxx_XFerDefault4F49A0(cf, readParent, nil); err != nil {
		cryptfile.Close()
		t.Fatalf("XFerDefault readback with child failed: %v", err)
	}
	if readParent.Field34 != 55 {
		t.Fatalf("Field34 not restored on read: %d", readParent.Field34)
	}
	if readParent.InvFirstItem == nil {
		t.Fatalf("expected child item to be read into inventory")
	}
	cryptfile.Close()

	// 2b. Read a1 > 60 -> error.
	errPath := filepath.Join(t.TempDir(), "xfer_errs.bin")
	if err := cryptfile.OpenGlobal(errPath, cryptfile.WriteOnly, crypt.MapKey); err != nil {
		t.Fatal(err)
	}
	cf = cryptfile.Global()
	cf.WriteU16(61) // a1 > 60
	cf.WriteU16(60) // a1 == 60
	cf.WriteU16(65) // subVer > 64 -> ReadWriteObjData fails
	// Record with a1 == 60, subVer == 62, hasExt=1, invCnt=1, bad tocID=0 -> ReadInventory fails.
	cf.WriteU16(60)
	cf.WriteU16(62)
	cf.WriteU32(1) // extent
	cf.WriteU32(1) // scriptID
	cf.WriteU32(0) // pos.x
	cf.WriteU32(0) // pos.y
	cf.WriteU8(1)  // hasExt
	cf.WriteU32(0) // flags
	cf.WriteU8(0)  // id len
	cf.WriteU8(0)  // team
	cf.WriteU8(1)  // invCnt = 1
	cf.WriteU16(0) // ownedCnt = 0
	cf.WriteU32(0) // xstatus = 0
	cf.WriteU16(0) // invalid tocID for child -> ReadInventory returns 0
	// Record with a1 == 60, subVer == 64, hasExt=0 -> Field34 == 0 -> early nil return.
	cf.WriteU16(60)
	cf.WriteU16(64)
	cf.WriteU32(1) // extent
	cf.WriteU32(1) // scriptID
	cf.WriteU32(0) // pos.x
	cf.WriteU32(0) // pos.y
	cf.WriteU8(0)  // hasExt = 0 -> Field34 == 0
	cryptfile.Close()

	if err := cryptfile.OpenGlobal(errPath, cryptfile.ReadOnly, crypt.MapKey); err != nil {
		t.Fatal(err)
	}
	cf = cryptfile.Global()
	tmpObj := s.Objs.NewObject(tBase)
	if err := nox_xxx_XFerDefault4F49A0(cf, tmpObj, nil); err == nil {
		t.Fatalf("expected error for a1 > 60")
	}
	if err := nox_xxx_XFerDefault4F49A0(cf, tmpObj, nil); err == nil {
		t.Fatalf("expected error for ReadWriteObjData failure")
	}
	if err := nox_xxx_XFerDefault4F49A0(cf, tmpObj, nil); err == nil {
		t.Fatalf("expected error for ReadInventory failure")
	}
	tmpObj.Field34 = 88
	if err := nox_xxx_XFerDefault4F49A0(cf, tmpObj, nil); err != nil {
		t.Fatalf("expected nil for Field34 == 0 read, got %v", err)
	}
	if tmpObj.Field34 != 88 {
		t.Fatalf("Field34 not restored: %d", tmpObj.Field34)
	}
	cryptfile.Close()

	// 3. Test nox_xxx_XFer_WriteShopItem_52A5F0 and nox_xxx_XFer_ReadShopItem_52A840.
	var realMod *server.ModifierEff
	if _, err := os.Stat("/home/blmarket/proj/nox-data/modifier.bin"); err == nil {
		datapath.SetData("/home/blmarket/proj/nox-data")
		if err := s.Modif.Nox_xxx_parseModifierBin_412930("modifier.bin"); err == nil {
			if id := s.Modif.Nox_xxx_modifGetIdByName413290("Replenishment1"); id >= 0 && id != 255 {
				realMod = s.Modif.Nox_xxx_modifGetDescById413330(id)
			}
		}
	}

	shopPath := filepath.Join(t.TempDir(), "shop.bin")
	if err := cryptfile.OpenGlobal(shopPath, cryptfile.WriteOnly, crypt.MapKey); err != nil {
		t.Fatal(err)
	}
	cf = cryptfile.Global()

	items := []shopItemXfer{
		{
			TypeInd: int32(tGuide.Ind()),
			Field4:  1,
			Field8:  uint32(tItem.Ind()),
			Mods:    [4]*server.ModifierEff{realMod, nil, nil, nil},
		},
		{
			TypeInd: int32(tAbil.Ind()),
			Field4:  2,
			Field8:  uint32(server.AbilityBerserk),
		},
		{
			TypeInd: int32(tSpell.Ind()),
			Field4:  3,
			Field8:  uint32(spell.SPELL_FIREBALL),
		},
	}
	for i := range items {
		if i == 0 {
			cf.WriteU32(0xDEAD)
		}
		nox_xxx_XFer_WriteShopItem_52A5F0(unsafe.Pointer(&items[i]))
	}
	// Also write an entry for a2 < 47 (no param name string).
	cf.WriteU32(0xBEEF) // extra u32 for a2 < 50
	cf.WriteU8(9)       // Field4
	cf.WriteString8("") // empty tname
	cf.WriteString8("") // mod 0
	cf.WriteString8("") // mod 1
	cf.WriteString8("") // mod 2
	cf.WriteString8("") // mod 3
	cryptfile.Close()

	if err := cryptfile.OpenGlobal(shopPath, cryptfile.ReadOnly, crypt.MapKey); err != nil {
		t.Fatal(err)
	}
	var out [4]shopItemXfer
	nox_xxx_XFer_ReadShopItem_52A840(unsafe.Pointer(&out[0]), 49) // a2 < 50 && >= 47
	nox_xxx_XFer_ReadShopItem_52A840(unsafe.Pointer(&out[1]), 50) // a2 >= 50
	nox_xxx_XFer_ReadShopItem_52A840(unsafe.Pointer(&out[2]), 50) // a2 >= 50
	nox_xxx_XFer_ReadShopItem_52A840(unsafe.Pointer(&out[3]), 46) // a2 < 47
	cryptfile.Close()

	if out[0].TypeInd != int32(tGuide.Ind()) || out[0].Field8 != uint32(tItem.Ind()) || out[0].Field4 != 1 {
		t.Fatalf("shop guide mismatch: %+v", out[0])
	}
	if realMod != nil && out[0].Mods[0] != realMod {
		t.Fatalf("shop mod mismatch: got %v, want %v", out[0].Mods[0], realMod)
	}
	if out[1].TypeInd != int32(tAbil.Ind()) || out[1].Field8 != uint32(server.AbilityBerserk) {
		t.Fatalf("shop abil mismatch: %+v", out[1])
	}
	if out[2].TypeInd != int32(tSpell.Ind()) || out[2].Field8 != uint32(spell.SPELL_FIREBALL) {
		t.Fatalf("shop spell mismatch: %+v", out[2])
	}
	if out[3].Field4 != 9 {
		t.Fatalf("shop old-ver mismatch: %+v", out[3])
	}
}

func TestDifferentialWallCoreAndDamage(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	s.Walls.Init()
	s.Walls.Reset()
	s.Walls.ResetDefs()
	s.Walls.ClearBreakable()
	s.MapGroups.Init()
	s.NetList.Init()
	saveMemmapBytes(t, 0x973F18, 35948, 4)

	origSecretHead := legacy.Get_dword_5d4594_251560()
	t.Cleanup(func() {
		legacy.Set_dword_5d4594_251560(origSecretHead)
		s.Walls.Reset()
		s.Walls.ResetDefs()
		s.Walls.ClearBreakable()
		s.MapGroups.Free()
		s.NetList.Free()
		s.Doors.Sub_4D72B0(false)
		s.Types.Free()
	})
	noxflags.SetGame(noxflags.GameHost)

	// Register wall defs: MagicWallSystemUseOnly (0), StoneWall (1).
	sysInd := diffRegisterWallDef(t, s, "MagicWallSystemUseOnly", 0)
	stoneInd := diffRegisterWallDef(t, s, "StoneWall", 0)
	stoneDef := s.Walls.DefByInd(stoneInd)
	stoneDef.BrickType42 = 2
	alloc.StrCopyZero(stoneDef.Brick43[0][:], "DiffBrick")
	alloc.StrCopyZero(stoneDef.Brick43[1][:], "DiffBrick")
	alloc.StrCopyZero(stoneDef.SoundOpen555[:], "SecretWallStoneOpen")
	alloc.StrCopyZero(stoneDef.SoundClose619[:], "SecretWallStoneClose")
	alloc.StrCopyZero(stoneDef.Sound683[:], "WallBreak")

	// Register DiffBrick type so brick spawning executes create/applyForce.
	s.Types.Free()
	if err := s.Types.ReadObjectType(&things.Thing{Name: "DiffBrick"}); err != nil {
		t.Fatalf("ReadObjectType(DiffBrick): %v", err)
	}

	// sub_526CA0
	if sub_526CA0("stonewall") != 1 || memmap.Uint32(0x973F18, 35948) != uint32(stoneInd) {
		t.Fatalf("sub_526CA0(stonewall) failed")
	}
	if sub_526CA0("NONE") != 1 || memmap.Uint32(0x973F18, 35948) != math.MaxUint8 {
		t.Fatalf("sub_526CA0(NONE) failed")
	}
	if sub_526CA0("UnknownWall") != 0 || memmap.Uint32(0x973F18, 35948) != 0 {
		t.Fatalf("sub_526CA0(UnknownWall) failed")
	}

	// nox_xxx_wall_42A6C0
	_ = nox_xxx_wall_42A6C0(0, 0)

	// Wall nil receiver methods
	var nilWall *Wall
	if nilWall.S() != nil || nilWall.Def() != nil {
		t.Fatalf("nil Wall S/Def should be nil")
	}
	if nox_xxx_wallSecretNext_410790(nil) != nil {
		t.Fatalf("wallSecretNext(nil) should be nil")
	}

	// Secret wall open/close/toggle + methods
	sw1, freeSW1 := alloc.New(server.SecretWallData{})
	defer freeSW1()
	sw2, freeSW2 := alloc.New(server.SecretWallData{})
	defer freeSW2()
	sw1.X = 10
	sw1.Y = 10
	sw1.State = 1
	sw1.Flags = 8
	sw1.Next = sw2
	sw2.Flags = 0
	sw2.Players = -1
	legacy.Set_dword_5d4594_251560(unsafe.Pointer(sw1))
	if nox_xxx_wallSecretGetFirstWall_410780() != sw1 {
		t.Fatalf("wallSecretGetFirstWall mismatch")
	}
	if nox_xxx_wallSecretNext_410790(unsafe.Pointer(sw1)) != unsafe.Pointer(sw2) {
		t.Fatalf("wallSecretNext mismatch")
	}

	wlSecret := s.Walls.CreateAtGrid(image.Pt(10, 10))
	wlSecret.Tile1 = byte(stoneInd)
	wlSecret.Data = unsafe.Pointer(sw1)
	w := asWallS(wlSecret)

	// Basic Wall wrapper methods
	if w.C() != unsafe.Pointer(w) || w.S() != wlSecret || w.Server() != s || w.Def() != stoneDef {
		t.Fatalf("Wall basic methods mismatch")
	}
	_ = w.String()
	_ = w.WallScriptID()
	_ = w.ScriptID()
	_ = w.GridPos()
	_ = w.Pos()
	_ = w.Flags()

	// Non-secret wall open/close/toggle early returns
	w.Enable(false)
	w.Enable(true)
	_ = w.Toggle()

	// Mark as secret wall and exercise open/close/toggle with NoWallSounds true and false
	wlSecret.Flags4 = wall.FlagSecret
	s.Walls.NoWallSounds = true
	sw1.State = 1
	w.Enable(false) // opens (State -> 4), NoWallSounds early return
	if sw1.State != 4 {
		t.Fatalf("expected state 4 after open, got %d", sw1.State)
	}
	w.Enable(false) // already 4 -> no-op
	w.Enable(true)  // closes (State -> 2), NoWallSounds early return
	if sw1.State != 2 {
		t.Fatalf("expected state 2 after close, got %d", sw1.State)
	}
	w.Enable(true) // already 2 -> no-op

	s.Walls.NoWallSounds = false
	sw1.State = 1
	w.Enable(false) // open with sound
	sw1.State = 3
	w.Enable(true) // close with sound
	// Toggle both directions
	wlSecret.Flags4 = wall.FlagSecret
	sw1.State = 1 // closed (IsEnabled == true) -> opens
	_ = w.Toggle()
	sw1.State = 3 // open (IsEnabled == false) -> closes
	_ = w.Toggle()

	// getWallGroupByID
	if g := s.getWallGroupByID("NoSuchWallGroup"); g != nil {
		t.Fatalf("expected nil wall group")
	}
	s.MapGroups.MapLoadAddGroup57C0C0("TestWallGrp", 1, byte(server.MapGroupWalls))
	s.MapGroups.Sub57C130([]uint32{10, 10}, 1)
	s.MapGroups.Sub57C130([]uint32{99, 99}, 1) // empty cell
	if g := s.getWallGroupByID("TestWallGrp"); g == nil || g.ID() != "TestWallGrp" {
		t.Fatalf("expected TestWallGrp wall group, got %v", g)
	}

	// Breakable wall & Nox_xxx_damageToMap_534BC0 & nox_xxx_wallPreDestroy_534DA0
	if s.Nox_xxx_damageToMap_534BC0(50, 50, 10, 0, nil) != 0 {
		t.Fatalf("damage to empty grid should return 0")
	}
	if s.nox_xxx_wallPreDestroy_534DA0(image.Pt(50, 50)) != 0 {
		t.Fatalf("preDestroy on empty grid should return 0")
	}

	// Non-breakable wall
	wlSolid := s.Walls.CreateAtGrid(image.Pt(12, 10))
	wlSolid.Tile1 = byte(stoneInd)
	if s.Nox_xxx_damageToMap_534BC0(12, 10, 10, 0, nil) != 0 {
		t.Fatalf("damage to non-breakable should return 0")
	}
	if s.nox_xxx_wallPreDestroy_534DA0(image.Pt(12, 10)) != 0 {
		t.Fatalf("preDestroy on non-breakable should return 0")
	}

	// Breakable normal wall: partial damage -> spawns brick, then destroy
	wlBrk := s.Walls.CreateAtGrid(image.Pt(14, 10))
	wlBrk.Tile1 = byte(stoneInd)
	wlBrk.Flags4 = wall.FlagBreakable
	wlBrk.Health7 = 50
	wlBrk.Field10 = 7
	s.Walls.AddBreakable(wlBrk)

	if s.Nox_xxx_damageToMap_534BC0(14, 10, 10, 0, nil) != 0 {
		t.Fatalf("partial damage should return 0")
	}
	if wlBrk.Health7 != 40 {
		t.Fatalf("expected Health7=40, got %d", wlBrk.Health7)
	}

	// Game flag 4096 with player owner -> one-shot kill (v8 = 99999999)
	_, pUnit := setupDiffPlayerWithUnit(t, s, 0, "WallHitter", player.Warrior, types.Ptf(14*23+11.5, 10*23+11.5))
	noxflags.SetGame(4096)
	if s.Nox_xxx_damageToMap_534BC0(14, 10, 1, 0, pUnit) != 1 {
		t.Fatalf("expected breakable wall destruction to return 1")
	}
	if !wlBrk.Flags4.Has(wall.FlagBroken) {
		t.Fatalf("expected wlBrk to have FlagBroken")
	}
	// Already broken -> 0
	if s.Nox_xxx_damageToMap_534BC0(14, 10, 10, 0, nil) != 0 {
		t.Fatalf("damage to broken wall should return 0")
	}
	noxflags.UnsetGame(4096)

	// Breakable wall destroyed outside Quest mode -> spawns bricks with wrap-around!
	wlBrk2 := s.Walls.CreateAtGrid(image.Pt(18, 10))
	wlBrk2.Tile1 = byte(stoneInd)
	wlBrk2.Flags4 = wall.FlagBreakable
	wlBrk2.Health7 = 10
	wlBrk2.Field10 = 8
	s.Walls.AddBreakable(wlBrk2)
	noxflags.UnsetGame(noxflags.GameModeQuest)
	if s.Nox_xxx_damageToMap_534BC0(18, 10, 20, 0, nil) != 1 {
		t.Fatalf("expected non-quest breakable wall destruction to return 1")
	}

	// Breakable SysUse wall via Wall.Destroy() -> hits s.Walls.IsSysUse(wl) branch!
	wlSys := s.Walls.CreateAtGrid(image.Pt(16, 10))
	wlSys.Tile1 = byte(sysInd)
	wlSys.Flags4 = wall.FlagBreakable
	wlSys.Health7 = 20
	asWallS(wlSys).Destroy()

	// Nox_xxx_mapDamageToWalls_534FC0 branches:
	// Both (20,20) and (20,22) satisfy (x+y)%2 == 0 and are unobstructed from open air (19*23+11.5, 21*23+11.5).
	wlA := s.Walls.CreateAtGrid(image.Pt(20, 20))
	wlA.Tile1 = byte(stoneInd)
	wlA.Flags4 = wall.FlagBreakable
	wlA.Health7 = 100
	wlB := s.Walls.CreateAtGrid(image.Pt(20, 22))
	wlB.Tile1 = byte(stoneInd)
	wlB.Flags4 = wall.FlagBreakable
	wlB.Health7 = 100

	centerA := types.Ptf(19*23+11.5, 21*23+11.5)
	rect := image.Rect(19, 19, 22, 23)

	// 1. who == nil, radius small -> misses (returns false).
	if s.Nox_xxx_mapDamageToWalls_534FC0(rect, types.Ptf(0, 0), 5, 10, 0, nil) {
		t.Fatalf("expected false when out of radius")
	}
	// 2. who == nil, hits both walls.
	if !s.Nox_xxx_mapDamageToWalls_534FC0(rect, centerA, 60, 5, 0, nil) {
		t.Fatalf("expected true when who==nil in range")
	}
	// 3. who with MaskUnits (ClassPlayer) facing right (dir 0) at (19*23+11.5, 20*23+11.5).
	pUnit.PosVec = types.Ptf(19*23+11.5, 20*23+11.5)
	pUnit.Direction1 = 0
	if !s.Nox_xxx_mapDamageToWalls_534FC0(rect, pUnit.PosVec, 60, 5, 0, pUnit) {
		t.Fatalf("expected true for unit facing wall")
	}
	// 4. who without MaskUnits and without 0x1001000 (hits first goto LABEL_10).
	plainObj := diffNewServerObj(s)
	plainObj.ObjClass = object.ClassImmobile
	if !s.Nox_xxx_mapDamageToWalls_534FC0(rect, centerA, 60, 5, 0, plainObj) {
		t.Fatalf("expected true for plainObj")
	}
	// 5. who with 0x1001000 and InvHolder == nil (hits second goto LABEL_10).
	weapObj := diffNewServerObj(s)
	weapObj.ObjClass = 0x1000000
	weapObj.InvHolder = nil
	if !s.Nox_xxx_mapDamageToWalls_534FC0(rect, centerA, 60, 5, 0, weapObj) {
		t.Fatalf("expected true for weapon with nil InvHolder")
	}
	// 6. who with 0x1001000 and InvHolder != nil (uses InvHolder.Direction1).
	weapObj.InvHolder = pUnit
	weapObj.PosVec = pUnit.PosVec
	if !s.Nox_xxx_mapDamageToWalls_534FC0(rect, pUnit.PosVec, 60, 5, 0, weapObj) {
		t.Fatalf("expected true for weapon with InvHolder")
	}

	// Nox_xxx_wall_4DF1E0:
	legacy.Nox_xxx_allocVoteArray_5066D0()
	pUnit.ControllingPlayer().Field4792 = 1
	votePkt := []byte{0xEE, 4}
	legacy.Nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(0, votePkt, pUnit.ControllingPlayer(), pUnit, pUnit.UpdateDataPlayer())
	t.Cleanup(func() {
		unvotePkt := []byte{0xEE, 5}
		legacy.Nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(0, unvotePkt, pUnit.ControllingPlayer(), pUnit, pUnit.UpdateDataPlayer())
	})

	noxflags.UnsetGame(noxflags.GameModeQuest)
	s.Nox_xxx_wall_4DF1E0(1)
	if sw1.Players&(1<<1) == 0 {
		t.Fatalf("expected sw1.Players bit 1 set")
	}
	if sw2.Players&(1<<1) != 0 {
		t.Fatalf("expected sw2.Players bit 1 cleared")
	}

	// Quest mode with a Door having Field48 != 0 and Doors.Sub_4D72C0() == true.
	noxflags.SetGame(noxflags.GameModeQuest)
	door := diffNewServerObj(s)
	door.ObjClass = object.ClassDoor
	dud, freeDUD := alloc.New(server.DoorUpdateData{})
	defer freeDUD()
	dud.Field48 = 1
	door.UpdateData = unsafe.Pointer(dud)
	door.ObjNext = s.Objs.List
	s.Objs.List = door
	s.Doors.Sub_4D72B0(true)
	s.Nox_xxx_wall_4DF1E0(1)
}
