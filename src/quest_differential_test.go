package opennox

import (
	"context"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func saveQuestGlobals(t *testing.T) {
	t.Helper()
	origFlag1556156 := questFlag_1556156
	origPlayerFile := questPlayerFile
	origPlayerSet := questPlayerSet
	origLevelInc := questLevelInc
	origWarpInc := questLevelWarpInc
	origAllowDef := questAllowDefault
	origWarpInf := questLevelWarpInfinite
	origStage := legacy.Nox_game_getQuestStage_4E3CC0()
	origIsQuest := memmap.Uint32(0x5D4594, 1556160)
	orig1556152 := memmap.Uint32(0x5D4594, 1556152)
	orig1563100 := memmap.Uint32(0x5D4594, 1563100)
	origGuiFlag := legacy.Get_nox_client_gui_flag_1556112()
	origDisableDraw := legacy.Get_nox_gameDisableMapDraw_5d4594_2650672()
	t.Cleanup(func() {
		questFlag_1556156 = origFlag1556156
		questPlayerFile = origPlayerFile
		questPlayerSet = origPlayerSet
		questLevelInc = origLevelInc
		questLevelWarpInc = origWarpInc
		questAllowDefault = origAllowDef
		questLevelWarpInfinite = origWarpInf
		legacy.Nox_game_setQuestStage_4E3CD0(origStage)
		*memmap.PtrUint32(0x5D4594, 1556160) = origIsQuest
		*memmap.PtrUint32(0x5D4594, 1556152) = orig1556152
		*memmap.PtrUint32(0x5D4594, 1563100) = orig1563100
		legacy.Set_nox_client_gui_flag_1556112(origGuiFlag)
		legacy.Set_nox_gameDisableMapDraw_5d4594_2650672(origDisableDraw)
	})
}

func TestDifferentialQuestEnvAndCommands(t *testing.T) {
	saveQuestGlobals(t)
	s, c := setupDiffServerClient(t)
	c.r.SetPixBuffer(noximage.NewImage16(image.Rect(0, 0, 640, 480)))

	// 1. initQuestEnv: valid and invalid NOX_QUEST_LVL_INC / NOX_QUEST_WARP_INC.
	t.Setenv("NOX_QUEST_LVL_INC", "notanumber")
	t.Setenv("NOX_QUEST_WARP_INC", "bad")
	questLevelInc = 1
	questLevelWarpInc = questLevelWrapIncDef
	initQuestEnv()
	if questLevelInc != 1 || questLevelWarpInc != questLevelWrapIncDef {
		t.Fatalf("invalid env should keep defaults: inc=%d warpInc=%d", questLevelInc, questLevelWarpInc)
	}

	t.Setenv("NOX_QUEST_LVL_INC", "3")
	t.Setenv("NOX_QUEST_WARP_INC", "7")
	initQuestEnv()
	if questLevelInc != 3 || questLevelWarpInc != 7 {
		t.Fatalf("valid env mismatch: inc=%d warpInc=%d", questLevelInc, questLevelWarpInc)
	}

	// 2. Console commands: level.inc, warp.allow, warp.inc, warp.inf.
	con, pr := newDiffConsole(s.Strings())
	ctx := console.WithCheats(console.AsServer(context.Background()))

	if cmdSetQuestLevelInc(ctx, con, nil) {
		t.Fatalf("cmdSetQuestLevelInc(nil) = true, want false")
	}
	if cmdSetQuestLevelInc(ctx, con, []string{"abc"}) {
		t.Fatalf("cmdSetQuestLevelInc(abc) = true, want false")
	}
	if !strings.Contains(pr.joined(), "cannot parse value") {
		t.Fatalf("expected parse error, got %q", pr.joined())
	}
	pr.clear()
	if !cmdSetQuestLevelInc(ctx, con, []string{"4"}) || questLevelInc != 4 {
		t.Fatalf("cmdSetQuestLevelInc(4) failed: inc=%d", questLevelInc)
	}
	if !strings.Contains(pr.joined(), "skip 4 levels") {
		t.Fatalf("unexpected output: %q", pr.joined())
	}

	pr.clear()
	if cmdSetQuestWarpAllow(ctx, con, []string{"a", "b"}) {
		t.Fatalf("cmdSetQuestWarpAllow(2 args) = true, want false")
	}
	if cmdSetQuestWarpAllow(ctx, con, []string{"notabool"}) {
		t.Fatalf("cmdSetQuestWarpAllow(invalid) = true, want false")
	}
	if !cmdSetQuestWarpAllow(ctx, con, nil) || !nox_server_questAllowDefault() {
		t.Fatalf("cmdSetQuestWarpAllow(nil) should default true")
	}
	if !cmdSetQuestWarpAllow(ctx, con, []string{"false"}) || nox_server_questAllowDefault() {
		t.Fatalf("cmdSetQuestWarpAllow(false) should set false")
	}
	if !cmdSetQuestWarpAllow(ctx, con, []string{"true"}) || !nox_server_questAllowDefault() {
		t.Fatalf("cmdSetQuestWarpAllow(true) should set true")
	}

	pr.clear()
	if cmdSetQuestWarpInc(ctx, con, nil) {
		t.Fatalf("cmdSetQuestWarpInc(nil) = true, want false")
	}
	if cmdSetQuestWarpInc(ctx, con, []string{"nope"}) {
		t.Fatalf("cmdSetQuestWarpInc(nope) = true, want false")
	}
	if !cmdSetQuestWarpInc(ctx, con, []string{"6"}) || questLevelWarpInc != 6 {
		t.Fatalf("cmdSetQuestWarpInc(6) failed: warpInc=%d", questLevelWarpInc)
	}

	pr.clear()
	if cmdSetQuestWarpInf(ctx, con, []string{"a", "b"}) {
		t.Fatalf("cmdSetQuestWarpInf(2 args) = true, want false")
	}
	if cmdSetQuestWarpInf(ctx, con, []string{"badbool"}) {
		t.Fatalf("cmdSetQuestWarpInf(badbool) = true, want false")
	}
	if !cmdSetQuestWarpInf(ctx, con, nil) || !questLevelWarpInfinite {
		t.Fatalf("cmdSetQuestWarpInf(nil) should set true")
	}
	if !cmdSetQuestWarpInf(ctx, con, []string{"false"}) || questLevelWarpInfinite {
		t.Fatalf("cmdSetQuestWarpInf(false) should set false")
	}

	// 3. Threshold calculations (finite cutoff vs infinite).
	questLevelWarpInc = 5
	questLevelWarpInfinite = false
	if got := nox_server_questNextStageThreshold_4D74F0(0); got != 5 {
		t.Fatalf("threshold(0) = %d, want 5", got)
	}
	if got := nox_server_questNextStageThreshold_4D74F0(7); got != 10 {
		t.Fatalf("threshold(7) = %d, want 10", got)
	}
	if got := nox_server_questNextStageThreshold_4D74F0(20); got != 20 {
		t.Fatalf("threshold(20) finite = %d, want 20", got)
	}
	questLevelWarpInfinite = true
	if got := nox_server_questNextStageThreshold_4D74F0(20); got != 25 {
		t.Fatalf("threshold(20) infinite = %d, want 25", got)
	}

	// 4. startSoloQuest console command (both active and inactive branches).
	noxflags.UnsetGame(noxflags.GameModeQuest)
	s.nox_xxx_setQuest_4D6F60(0)
	s.setQuestFlag(0)
	if !noxConsole.Exec(ctx, "startSoloQuest") {
		t.Fatalf("startSoloQuest exec returned false")
	}
	if s.getQuestFlag() != 0 {
		t.Fatalf("startSoloQuest should be no-op when isQuest=0, got flag=%d", s.getQuestFlag())
	}
	s.nox_xxx_setQuest_4D6F60(1)
	if !noxConsole.Exec(ctx, "startSoloQuest") {
		t.Fatalf("startSoloQuest exec returned false")
	}
	if s.getQuestFlag() != 30 {
		t.Fatalf("startSoloQuest flag = %d, want 30", s.getQuestFlag())
	}

	// 5. Simple quest helpers and flags.
	sub_4DCE60(42)
	if got := memmap.Uint32(0x5D4594, 1563100); got != 42 {
		t.Fatalf("sub_4DCE60: got %d, want 42", got)
	}
	s.setQuestMapName("g_castle")
	if got := s.getQuestMapName(); got != "g_castle" {
		t.Fatalf("getQuestMapName = %q", got)
	}
	sub4D6F40(true)
	if sub_4D6F30() != 1 || !sub4D6F30() {
		t.Fatalf("sub4D6F40(true) mismatch")
	}
	sub4D6F40(false)
	if sub_4D6F30() != 0 || sub4D6F30() {
		t.Fatalf("sub4D6F40(false) mismatch")
	}

	// 6. sub4DCEE0 and sub_4DCF20 (player file load + removal).
	sub4DCEE0("")
	if questPlayerSet {
		t.Fatalf("sub4DCEE0('') should clear questPlayerSet")
	}
	tmpPlayerFile := filepath.Join(t.TempDir(), "hero.plr")
	if err := os.WriteFile(tmpPlayerFile, []byte("dummy"), 0o644); err != nil {
		t.Fatalf("write tmp player file: %v", err)
	}
	sub4DCEE0(tmpPlayerFile)
	if !questPlayerSet || questPlayerFile != tmpPlayerFile {
		t.Fatalf("sub4DCEE0(%q) did not record file", tmpPlayerFile)
	}
	s.setQuestFlag(0)
	hostPl, _ := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "QuestHost", player.Warrior, types.Ptf(100, 100))
	hostPl.Field3680 = 0x10
	sub_4DCF20()
	if questPlayerSet {
		t.Fatalf("sub_4DCF20 should clear questPlayerSet")
	}
	if _, err := os.Stat(tmpPlayerFile); !os.IsNotExist(err) {
		t.Fatalf("sub_4DCF20 should remove %s, err=%v", tmpPlayerFile, err)
	}
}

func TestDifferentialQuestMapNextAndSetupGame(t *testing.T) {
	saveQuestGlobals(t)
	balYml := `WarpGateCutoffStage: 3
QuestHardcoreStage: 10
PlayerDifficultyDelta: 0.25
PlayerDamageCap: 5.0
GeneratorMaxHealth: 100
PlayerDamageDiffInit: 1.0
SystemHealthDiffInit: 1.0
PlayerDamageDiffCoeff: 0.1
SystemHealthDiffCoeff: 0.1
`
	env := setupDiffSpellEnv(t, balYml, "")
	s := env.s
	env.c.r.SetPixBuffer(noximage.NewImage16(image.Rect(0, 0, 640, 480)))

	// Ensure object types used by setupQuestGame & respawn weapon/armor flags exist.
	diffMonUpdOnce.Do(func() {
		server.RegisterObjectUpdate("DiffSpellMonsterUpdate", nil, unsafe.Sizeof(server.MonsterUpdateData{}))
	})
	itemUpd := &things.ProcFunc{Name: "DiffSpellMonsterUpdate"}
	itemPick := &things.ProcFunc{Name: "DefaultPickup"}
	for _, th := range []*things.Thing{
		{Name: "Sword", Class: []things.Class{"WEAPON"}, SubClass: []things.SubClass{"LONG_SWORD"}, OnUpdate: itemUpd, OnPickup: itemPick},
		{Name: "Longsword", Class: []things.Class{"WEAPON"}, SubClass: []things.SubClass{"LONG_SWORD"}, OnUpdate: itemUpd, OnPickup: itemPick},
		{Name: "StaffWooden", Class: []things.Class{"WEAPON"}, SubClass: []things.SubClass{"STAFF"}, OnUpdate: itemUpd, OnPickup: itemPick},
		{Name: "SulphorousFlareWand", Class: []things.Class{"WAND"}, OnUpdate: itemUpd, OnPickup: itemPick},
		{Name: "Bow", Class: []things.Class{"WEAPON"}, SubClass: []things.SubClass{"BOW"}, OnUpdate: itemUpd, OnPickup: itemPick},
		{Name: "StreetShirt", Class: []things.Class{"ARMOR"}, OnUpdate: itemUpd, OnPickup: itemPick},
		{Name: "StreetPants", Class: []things.Class{"ARMOR"}, OnUpdate: itemUpd, OnPickup: itemPick},
		{Name: "StreetSneakers", Class: []things.Class{"ARMOR"}, OnUpdate: itemUpd, OnPickup: itemPick},
		{Name: "WizardRobe", Class: []things.Class{"ARMOR"}, OnUpdate: itemUpd, OnPickup: itemPick},
		{Name: "WoodenShield", Class: []things.Class{"ARMOR"}, OnUpdate: itemUpd, OnPickup: itemPick},
	} {
		if err := s.Types.ReadObjectType(th); err != nil {
			t.Fatalf("ReadObjectType(%s): %v", th.Name, err)
		}
	}
	noxflags.SetGame(noxflags.GameHost)
	s.Nox_xxx_equipWeapon_4157C0()
	s.Nox_xxx_equipArmor_415AB0()
	s.Sub4537F0_Weapon()
	s.Sub4537F0_Armor()
	saveMemmapBytes(t, 0x5D4594, 1523072, 4)
	*memmap.PtrInt32(0x5D4594, 1523072) = -1

	// 1. nox_server_questMapNextLevel below and at/above cutoff.
	questLevelInc = 2
	questLevelWarpInfinite = false
	s.nox_game_setQuestStage_4E3CD0(0)
	s.nox_server_questMapNextLevel()
	if got := s.nox_game_getQuestStage_4E3CC0(); got != 2 {
		t.Fatalf("quest stage after first nextLevel = %d, want 2", got)
	}
	// Second call crosses cutoff (2+2=4 >= 3).
	s.nox_server_questMapNextLevel()
	if got := s.nox_game_getQuestStage_4E3CC0(); got != 4 {
		t.Fatalf("quest stage after second nextLevel = %d, want 4", got)
	}
	// Infinite warp skips cutoff check.
	questLevelWarpInfinite = true
	s.nox_server_questMapNextLevel()
	if got := s.nox_game_getQuestStage_4E3CC0(); got != 6 {
		t.Fatalf("quest stage after third nextLevel = %d, want 6", got)
	}

	// 2. switchQuestIfRequested4D6FD0 early returns (flag==0, flag==2).
	s.setQuestFlag(0)
	s.switchQuestIfRequested4D6FD0()
	if s.getQuestFlag() != 0 {
		t.Fatalf("flag=0 changed to %d", s.getQuestFlag())
	}
	s.setQuestFlag(2)
	s.switchQuestIfRequested4D6FD0()
	if s.getQuestFlag() != 1 {
		t.Fatalf("flag=2 should decrement to 1, got %d", s.getQuestFlag())
	}

	// 3. Populate players of all 3 classes + host under GameHost|EngineNoRendering
	//    plus weapons (deletable and non-deletable) and armor items.
	pHost, uHost := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "Host", player.Warrior, types.Ptf(100, 100))
	pWiz, uWiz := setupDiffPlayerWithUnit(t, s, 1, "Wiz", player.Wizard, types.Ptf(120, 100))
	pCon, uCon := setupDiffPlayerWithUnit(t, s, 2, "Con", player.Conjurer, types.Ptf(140, 100))
	uHost.CarryCapacity = 1000
	uWiz.CarryCapacity = 1000
	uCon.CarryCapacity = 1000
	s.Players.SetHost(pHost, uHost)
	pHost.GoldVal = 100
	pWiz.GoldVal = 50
	pCon.GoldVal = 25
	pHost.ArmorEquip = 0xFFFFFFFF
	pWiz.ArmorEquip = 0xFFFFFFFF
	pCon.ArmorEquip = 0xFFFFFFFF
	// Set Field4700=1 on pWiz so unitInitPlayer preserves its inventory for setupQuestGame's item-strip loop.
	pWiz.Field4700 = 1
	wep := diffNewServerObj(s)
	wep.ObjClass = object.ClassWeapon
	wep.ObjSubClass = 0x0200
	arm := diffNewServerObj(s)
	arm.ObjClass = object.ClassArmor
	wep.InvNextItem = arm
	uWiz.InvFirstItem = wep
	wep.InvHolder = uWiz
	arm.InvHolder = uWiz

	// Trigger switchQuestIfRequested4D6FD0 with explicit mapName and sub4D6F30() == false.
	noxflags.SetGame(noxflags.GameHost)
	noxflags.SetEngine(noxflags.EngineNoRendering)
	sub4D6F40(false)
	s.setQuestMapName("g_test")
	s.setQuestFlag(1)
	s.switchQuestIfRequested4D6FD0()
	if s.getQuestFlag() != 0 {
		t.Fatalf("flag should be 0 after switch, got %d", s.getQuestFlag())
	}
	if s.getQuestMapName() != "" {
		t.Fatalf("quest map name should be cleared, got %q", s.getQuestMapName())
	}
	if s.nox_game_getQuestStage_4E3CC0() != 0 {
		t.Fatalf("quest stage should be reset to 0, got %d", s.nox_game_getQuestStage_4E3CC0())
	}

	// Trigger again with empty mapName, sub4D6F30() == true, and EngineNoRendering unset.
	noxflags.UnsetEngine(noxflags.EngineNoRendering)
	sub4D6F40(true)
	s.setQuestMapName("")
	s.setQuestFlag(1)
	s.switchQuestIfRequested4D6FD0()
	if s.getQuestFlag() != 0 {
		t.Fatalf("flag should be 0 after second switch, got %d", s.getQuestFlag())
	}
}
