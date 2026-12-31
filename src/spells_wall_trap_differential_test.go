package opennox

import (
	"image"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialMagicWallMathAndLifecycle(t *testing.T) {
	// Exhaustively test pure math helpers across all directions 0..8 and both modes.
	for dir := 0; dir <= 8; dir++ {
		_ = magicWallDirSwap(dir)
		for _, mode := range []bool{false, true} {
			for _, dx := range []int{0, 1} {
				_ = magicWallCalcX(dir, 10, 10+dx, mode)
			}
			for _, dy := range []int{0, 1} {
				_ = magicWallCalcY(dir, 10, 10+dy, mode)
			}
		}
		for _, dx := range []int{0, 1} {
			for _, dy := range []int{0, 1} {
				_ = magicWallCalcDir(dir, 10, 10, 10+dx, 10+dy)
			}
		}
	}

	spellsYml := `- name: SPELL_WALL
`
	env := setupDiffSpellEnv(t, "", spellsYml)
	s := env.s
	sw := &s.spells.walls

	// Register wall defs: MagicWallSystemUseOnly (0), InvisibleWallSet (1), NormalWall (2).
	sysInd := diffRegisterWallDef(t, s, "MagicWallSystemUseOnly", 0)
	invInd := diffRegisterWallDef(t, s, "InvisibleWallSet", 0)
	normInd := diffRegisterWallDef(t, s, "NormalWall", 0)
	s.Walls.DefByInd(sysInd).Field749 = 4
	s.Walls.DefByInd(sysInd).Health41 = 50

	_, wiz := setupDiffPlayerWithUnit(t, s, 0, "WallWiz", player.Wizard, types.Ptf(200, 200))
	pRemote, _ := setupDiffPlayerWithUnit(t, s, 1, "Remote", player.Warrior, types.Ptf(220, 200))
	pHost := wiz.ControllingPlayer()
	pHost.PlayerInd = server.HostPlayerIndex
	pRemote.PlayerInd = 1
	pRemote.Field3680 = 0x10

	// Update is a no-op returning 0.
	if sw.Update(nil) != 0 {
		t.Fatalf("Update != 0")
	}
	// destroySysuse on empty list returns early.
	sw.destroySysuse(nil)

	// setWall branches:
	// 1. Existing SysUse wall -> returns 0.
	spl := s.Spells.Dur.NewRaw()
	spl.Spell = uint32(spell.SPELL_WALL)
	spl.Caster16 = wiz
	spl.Level = 2
	s.Spells.Dur.Add(spl)

	wlSys := s.Walls.CreateAtGrid(image.Pt(20, 20))
	wlSys.Tile1 = byte(sysInd)
	if sw.setWall(spl, 20, 20, 0) != 0 {
		t.Fatalf("setWall on SysUse wall should return 0")
	}
	// 2. Existing Invisible wall -> returns 0.
	wlInv := s.Walls.CreateAtGrid(image.Pt(22, 20))
	wlInv.Tile1 = byte(invInd)
	if sw.setWall(spl, 22, 20, 0) != 0 {
		t.Fatalf("setWall on Invisible wall should return 0")
	}
	// 3. Existing Secret/Breakable wall -> returns 0.
	wlDoor := s.Walls.CreateAtGrid(image.Pt(24, 20))
	wlDoor.Tile1 = byte(normInd)
	wlDoor.Flags4 |= wall.FlagSecret
	if sw.setWall(spl, 24, 20, 0) != 0 {
		t.Fatalf("setWall on Secret wall should return 0")
	}
	// 4. Existing normal wall -> converted (Field0 = 1) and returns 0.
	wlNorm := s.Walls.CreateAtGrid(image.Pt(26, 20))
	wlNorm.Tile1 = byte(normInd)
	wlNorm.Dir0 = 1
	if sw.setWall(spl, 26, 20, 0) != 0 {
		t.Fatalf("setWall on normal wall should return 0")
	}
	// 5. Out-of-bounds CreateAtGrid == nil -> returns 0.
	if sw.setWall(spl, -5, -5, 0) != 0 {
		t.Fatalf("setWall out of bounds should return 0")
	}
	// 6. New wall with dir==0 (uses Field749 modulo) and dir==7 (Field2=0).
	if sw.setWall(spl, 28, 20, 0) != 1 {
		t.Fatalf("setWall new dir=0 should return 1")
	}
	if sw.setWall(spl, 30, 20, 7) != 1 {
		t.Fatalf("setWall new dir=7 should return 1")
	}

	// switchToPrevDir / switchToNewDir / changeOrAddRemoteWalls / disablePlayerBits.
	sw.switchToPrevDir()
	sw.switchToNewDir()
	sw.changeOrAddRemoteWalls(pHost)   // HostPlayerIndex early return
	sw.changeOrAddRemoteWalls(pRemote) // sends MSG_CHANGE_OR_ADD_WALL_MAGIC and sets bit 1<<1
	sw.disablePlayerBits(1 << 2)       // clear another bit, leaving bit 1 set so netChangeOrRemoveWall sends packets!

	// destroySysuse matching middle/head wall with GameHost set (covers both Field0!=0 and Field0==0 in destroyWall & netChangeOrRemoveWall).
	noxflags.SetGame(noxflags.GameHost)
	sw.destroySysuse(wlNorm) // Field0 == 1 -> restores tile/dir/field2 & sends MSG_CHANGE_OR_ADD_WALL_MAGIC
	// Destroy remaining walls owned by spl via Destroy().
	sw.Destroy(spl) // Field0 == 0 -> deletes at grid & sends MSG_REMOVE_WALL_MAGIC
	if sw.list != nil {
		t.Fatalf("expected empty magic wall list after Destroy")
	}

	// Create() tests:
	// 1. Caster nil or dead -> returns 1.
	spl.Caster16 = nil
	if sw.Create(spl) != 1 {
		t.Fatalf("Create(caster=nil) != 1")
	}
	spl.Caster16 = wiz
	wiz.ObjFlags |= object.FlagDead
	if sw.Create(spl) != 1 {
		t.Fatalf("Create(dead caster) != 1")
	}
	wiz.ObjFlags &^= object.FlagDead

	// 2. Blocked ray (!MapTraceRay9): player caster and non-player caster.
	blk := s.Walls.CreateAtGrid(image.Pt(10, 8))
	blk.Tile1 = byte(normInd)
	blk.Dir0 = 0
	spl.Pos = types.Ptf(200, 200)
	spl.Pos2 = types.Ptf(260, 200)
	if sw.Create(spl) != 1 {
		t.Fatalf("Create(blocked ray, player) != 1")
	}
	monCaster := diffNewServerObj(s)
	monCaster.ObjClass = object.ClassMonster
	spl.Caster16 = monCaster
	if sw.Create(spl) != 1 {
		t.Fatalf("Create(blocked ray, monster) != 1")
	}
	s.Walls.DeleteAtGrid(image.Pt(10, 8))
	spl.Caster16 = wiz

	// 3. Clear ray with odd (x1+y1)&1 == 1 and blocking walls on both wings to hit both `break` paths!
	// Shoot horizontally along y=41 from x=35 to x=40 -> (40+41)=81 (odd -> x1++ becomes 41,41), ray never hits y=40/42!
	spl.Pos = types.Ptf(35*23+11, 41*23+11)
	spl.Pos2 = types.Ptf(40*23+11, 41*23+11)
	// Place existing sysUse walls on all 4 diagonal neighbors of (41,41) so both wing loops hit setWall()==0 break!
	for _, pt := range []image.Point{{42, 40}, {42, 42}, {40, 40}, {40, 42}} {
		wb := s.Walls.CreateAtGrid(pt)
		wb.Tile1 = byte(sysInd)
	}
	if sw.Create(spl) != 0 {
		t.Fatalf("Create(clear ray) != 0")
	}
	// Verify LoadOrSave round-trip + associateSavedWalls!
	savePath := filepath.Join(t.TempDir(), "mwall.dat")
	cfW, err := cryptfile.OpenFile(savePath, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatalf("OpenFile write: %v", err)
	}
	if got := sw.LoadOrSave(cfW, wiz); got != 1 {
		t.Fatalf("LoadOrSave(save) = %d, want 1", got)
	}
	cfW.Close()

	// Clear walls & dur spells, then reload!
	sw.Reset()
	s.Spells.Dur.Sub4FE8A0(0)

	// associateSavedWalls with empty saved -> returns 1.
	if sw.associateSavedWalls(wiz) != 1 {
		t.Fatalf("associateSavedWalls(empty) != 1")
	}

	cfR, err := cryptfile.OpenFile(savePath, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatalf("OpenFile read: %v", err)
	}
	if got := sw.LoadOrSave(cfR, wiz); got != 1 {
		t.Fatalf("LoadOrSave(load) = %d, want 1", got)
	}
	cfR.Close()

	// associateSavedWalls when no matching DurSpell -> returns 0.
	savedBackup := append([]server.MagicWallSave(nil), sw.saved...)
	s.Spells.Dur.Sub4FE8A0(0)
	if sw.associateSavedWalls(wiz) != 0 {
		t.Fatalf("associateSavedWalls(no DurSpell) != 0")
	}
	// Re-create DurSpell and test associateSavedWalls with 1 existing wall + 1 new wall!
	sw.newDurSpellForSave(wiz)
	sw.saved = append([]server.MagicWallSave(nil), savedBackup...)
	// Delete one wall from grid so associateSavedWalls hits both wl != nil and wl == nil (CreateAtGrid)!
	if len(sw.saved) > 0 {
		s.Walls.DeleteAtGrid(image.Pt(int(sw.saved[0].X), int(sw.saved[0].Y)))
		// Add an existing wall entry too.
		sw.saved = append(sw.saved, server.MagicWallSave{X: 20, Y: 20, Dir: 2, Tile1: byte(sysInd), Health: 50})
	}
	if sw.associateSavedWalls(wiz) != 1 {
		t.Fatalf("associateSavedWalls(valid) != 1")
	}

	// Exhaust wall pool spreading across odd-parity cells so bucket chains stay O(1) and CreateAtGrid(254,254) returns nil!
	for i := 0; ; i++ {
		x := i % 256
		y := (i / 256) % 256
		if (x+y)&1 == 0 {
			x ^= 1
		}
		if s.Walls.CreateAtGrid(image.Pt(x, y)) == nil {
			break
		}
	}
	sw.saved = []server.MagicWallSave{{X: 254, Y: 254, Dir: 0, Tile1: byte(sysInd), Health: 50}}
	if sw.associateSavedWalls(wiz) != 0 {
		t.Fatalf("associateSavedWalls(wall pool exhausted) != 0")
	}
	sw.saved = nil
	s.Walls.Reset()

	// associateSavedWalls where CreateAtGrid returns nil (exhaust wall free list or invalid coords? X/Y are byte 0..255 so exhaust wall pool!).
	// Wait: WallGridSize is 256 so all bytes 0..255 are in-bounds! Exhausting s.Walls free list isn't needed if we check WallGridSize — wait:
	// let's check how many free walls s.Walls has (wallsPerBucket * 256 = 256*... let's test!). Actually let's check if we can empty freeList by creating walls or just creating 1000 walls? Let's test!
	// Also test LoadOrSave error cases:
	// 1. ReadOnly invalid version (0 and 2) -> returns 0.
	badVerPath := filepath.Join(t.TempDir(), "badver.dat")
	cfBV, _ := cryptfile.OpenFile(badVerPath, cryptfile.WriteOnly, -1)
	cfBV.WriteU16(2)
	cfBV.Close()
	cfBVr, _ := cryptfile.OpenFile(badVerPath, cryptfile.ReadOnly, -1)
	if sw.LoadOrSave(cfBVr, wiz) != 0 {
		t.Fatalf("LoadOrSave(vers=2) != 0")
	}
	cfBVr.Close()

	// 2. ReadOnly cnt == 0 -> returns 1.
	zeroCntPath := filepath.Join(t.TempDir(), "zerocnt.dat")
	cfZC, _ := cryptfile.OpenFile(zeroCntPath, cryptfile.WriteOnly, -1)
	cfZC.WriteU16(1)
	cfZC.WriteU8(0)
	cfZC.Close()
	cfZCr, _ := cryptfile.OpenFile(zeroCntPath, cryptfile.ReadOnly, -1)
	if sw.LoadOrSave(cfZCr, wiz) != 1 {
		t.Fatalf("LoadOrSave(cnt=0) != 1")
	}
	cfZCr.Close()

	// 3. Save with > 255 magic walls -> returns 0, AND exhaust MagicWall pool so newWall returns nil!
	sw.Reset()
	dummyWl := s.Walls.CreateAtGrid(image.Pt(50, 50))
	for i := 0; i < 600; i++ {
		if sw.newWall(nil, dummyWl, 0, 0, 0, 0) == nil {
			break
		}
	}
	// Now sw.list has 480 walls (> 0xff)!
	tooManyPath := filepath.Join(t.TempDir(), "toomany.dat")
	cfTM, _ := cryptfile.OpenFile(tooManyPath, cryptfile.WriteOnly, -1)
	if sw.LoadOrSave(cfTM, wiz) != 0 {
		t.Fatalf("LoadOrSave(>255 walls) != 0")
	}
	cfTM.Close()
	sw.Reset()
}

func TestDifferentialSpellTrapAndBomber(t *testing.T) {
	balYml := `MaxTrapCount: 2
MaxBomberCount: 1
GlyphRange: 150
HasteEnchantDuration: 100
`
	spellsYml := `- name: SPELL_GLYPH
  cast_sound: GlyphCast
- name: SPELL_DETONATE_GLYPHS
  cast_sound: DetonateGlyphsCast
- name: SPELL_HASTE
  cast_sound: HasteCast
- name: SPELL_BLIND
`
	env := setupDiffSpellEnv(t, balYml, spellsYml)
	s := env.s
	s.Spells.DefByInd(spell.SPELL_HASTE).Def.Flags |= things.SpellClassWizard | things.SpellClassConjurer
	s.Spells.DefByInd(spell.SPELL_BLIND).Def.Flags |= things.SpellFlagUnk1

	_, wiz := setupDiffPlayerWithUnit(t, s, 0, "TrapWiz", player.Wizard, types.Ptf(200, 200))
	_, con := setupDiffPlayerWithUnit(t, s, 1, "TrapCon", player.Conjurer, types.Ptf(220, 200))
	diffAddObjToMap(s, wiz)
	diffAddObjToMap(s, con)

	sa := &server.SpellAcceptArg{Obj: wiz, Pos: wiz.Pos()}

	// castGlyph: non-player caster returns 1.
	mon := diffNewServerObj(s)
	mon.ObjClass = object.ClassMonster
	if castGlyph(spell.SPELL_GLYPH, mon, mon, mon, sa, 1) != 1 {
		t.Fatalf("castGlyph(non-player) != 1")
	}
	// CurTraps >= MaxTrapCount -> returns 0.
	wiz.UpdateDataPlayer().CurTraps = 2
	if castGlyph(spell.SPELL_GLYPH, wiz, wiz, wiz, sa, 1) != 0 {
		t.Fatalf("castGlyph(MaxTrapCount) != 0")
	}
	wiz.UpdateDataPlayer().CurTraps = 0
	// TrapSpellsCnt == 0 -> returns 0.
	if castGlyph(spell.SPELL_GLYPH, wiz, wiz, wiz, sa, 1) != 0 {
		t.Fatalf("castGlyph(TrapSpellsCnt=0) != 0")
	}
	// Missing Glyph object type -> returns 0.
	wiz.UpdateDataPlayer().TrapSpells[0] = uint32(spell.SPELL_HASTE)
	wiz.UpdateDataPlayer().TrapSpellsCnt = 1
	if castGlyph(spell.SPELL_GLYPH, wiz, wiz, wiz, sa, 1) != 0 {
		t.Fatalf("castGlyph(no Glyph type) != 0")
	}

	// setBomberSpells guards before Glyph type registered.
	setBomberSpells(nil, spell.SPELL_HASTE)
	setBomberSpells(wiz, spell.SPELL_HASTE) // non-monster
	setBomberSpells(mon, spell.SPELL_HASTE) // non-bomber monster
	bomberObj := diffNewServerObj(s)
	bomberObj.ObjClass = object.ClassMonster
	bomberObj.ObjSubClass = object.SubClass(object.MonsterBomber)
	bomberMud, freeBMud := alloc.New(server.MonsterUpdateData{})
	t.Cleanup(freeBMud)
	bomberObj.UpdateData = unsafe.Pointer(bomberMud)
	// Give bomber a non-glyph item so the loop deletes it!
	junkItem := diffNewServerObj(s)
	junkItem.TypeInd = 999
	bomberObj.InvFirstItem = junkItem
	setBomberSpells(bomberObj, spell.SPELL_HASTE) // returns early because Glyph type missing!

	// Now register Glyph and Bomber object types with GlyphInitData!
	if err := s.Types.ReadObjectType(&things.Thing{Name: "Glyph"}); err != nil {
		t.Fatalf("ReadObjectType Glyph: %v", err)
	}
	glyphType := s.Types.ByID("Glyph")
	glyphInit, _ := alloc.Malloc(unsafe.Sizeof(server.GlyphInitData{}))
	glyphType.InitData = glyphInit
	glyphType.InitDataSize = unsafe.Sizeof(server.GlyphInitData{})

	diffRegisterMonsterType(t, s, "Bomber", "BOMBER")

	// Wizard castGlyph success!
	wiz.UpdateDataPlayer().TrapSpells[0] = uint32(spell.SPELL_HASTE)
	wiz.UpdateDataPlayer().TrapSpells[1] = uint32(spell.SPELL_BLIND)
	wiz.UpdateDataPlayer().TrapSpellsCnt = 2
	if castGlyph(spell.SPELL_GLYPH, wiz, wiz, wiz, sa, 1) != 1 {
		t.Fatalf("Wizard castGlyph failed")
	}
	if wiz.UpdateDataPlayer().CurTraps != 1 || wiz.UpdateDataPlayer().TrapSpellsCnt != 0 {
		t.Fatalf("Wizard CurTraps/TrapSpellsCnt mismatch")
	}

	// Conjurer castGlyph:
	// 1. countBombers >= MaxBomberCount -> returns 0.
	con.UpdateDataPlayer().TrapSpells[0] = uint32(spell.SPELL_HASTE)
	con.UpdateDataPlayer().TrapSpellsCnt = 1
	existingBomber := s.NewObjectByTypeID("Bomber")
	s.ObjSetOwner(con, existingBomber)
	if castGlyph(spell.SPELL_GLYPH, con, con, con, sa, 1) != 0 {
		t.Fatalf("Conjurer castGlyph(MaxBomberCount) != 0")
	}
	s.ObjSetOwner(nil, existingBomber)

	// 2. Summon limit exceeded -> returns 0.
	saveMemmapBytes(t, 0x5D4594, 740100, 28*10)
	*memmap.PtrUint8(0x5D4594, 740100+28*5) = 10 // > summonLimit (4)
	origNoLimit := cheatSummonNoLimit
	t.Cleanup(func() { cheatSummonNoLimit = origNoLimit })
	cheatSummonNoLimit = false
	if castGlyph(spell.SPELL_GLYPH, con, con, con, sa, 1) != 0 {
		t.Fatalf("Conjurer castGlyph(summon limit) != 0")
	}
	// 3. Summon allowed -> succeeds!
	*memmap.PtrUint8(0x5D4594, 740100+28*5) = 1
	if castGlyph(spell.SPELL_GLYPH, con, con, con, sa, 1) != 1 {
		t.Fatalf("Conjurer castGlyph(valid) != 1")
	}

	// setBomberSpells valid (with an invalid spell skipped and a valid spell added).
	bomberObj.InvFirstItem = nil
	setBomberSpells(bomberObj, spell.SPELL_INVALID, spell.SPELL_HASTE)
	if bomberObj.FirstItem() == nil {
		t.Fatalf("setBomberSpells did not put Glyph in bomber inventory")
	}

	// nox_bomberDead_54A150: with trap in inventory, and with empty inventory!
	bomberObj.PosVec = types.Ptf(250, 250)
	bomberObj.NewPos = bomberObj.PosVec
	if nox_bomberDead_54A150(bomberObj) != 1 {
		t.Fatalf("nox_bomberDead_54A150(with trap) != 1")
	}
	bomberObj.InvFirstItem = nil
	if nox_bomberDead_54A150(bomberObj) != 1 {
		t.Fatalf("nox_bomberDead_54A150(empty) != 1")
	}

	// Helper to make a glyph on map with spells.
	makeGlyph := func(pos types.Pointf, owner *server.Object, sps ...spell.ID) *server.Object {
		g := s.NewObjectByTypeID("Glyph")
		g.PosVec = pos
		g.NewPos = pos
		g.ObjOwner = owner
		idata := g.InitDataGlyph()
		idata.SpellsCnt = 0
		for _, sp := range sps {
			idata.Spells[idata.SpellsCnt] = uint32(sp)
			idata.SpellsCnt++
		}
		diffAddObjToMap(s, g)
		return g
	}

	// nox_xxx_collideGlyph_4E9A00: blocked when a2 has TreadLightly, triggers otherwise.
	g1 := makeGlyph(types.Ptf(300, 300), wiz, spell.SPELL_HASTE)
	s.Abils.GetFor(con).ExecList = &server.ExecAbilityClass{Abil: server.AbilityTreadLightly, Active: 1, Frame: 999}
	nox_xxx_collideGlyph_4E9A00(g1, con) // Sub_4E9A30 returns false!
	if g1.Flags().Has(object.FlagDestroyed) {
		t.Fatalf("collideGlyph should not trigger when target has TreadLightly")
	}
	s.Abils.GetFor(con).ExecList = nil
	// Place a second nearby glyph g2 so triggerTrap chain-schedules g2!
	g2 := makeGlyph(types.Ptf(320, 300), nil, spell.SPELL_HASTE)
	nox_xxx_collideGlyph_4E9A00(g1, con)
	// Calling triggerTrap on already-destroyed g1 returns early.
	nox_xxx___mkgmtime_538280(g1)
	// Trigger unowned glyph g2 via dieGlyph (exercises non-player owner branch in triggerTrap).
	nox_xxx_dieGlyph_54DF30(g2)

	// castDetonateGlyphs: scans rect, skips another player's glyph (return true), and triggers owned glyph!
	gOther := makeGlyph(types.Ptf(208, 200), con, spell.SPELL_HASTE)
	g3 := makeGlyph(types.Ptf(210, 200), wiz, spell.SPELL_HASTE)
	if castDetonateGlyphs(spell.SPELL_DETONATE_GLYPHS, wiz, wiz, wiz, nil, 1) != 1 {
		t.Fatalf("castDetonateGlyphs != 1")
	}
	if !g3.Flags().Has(object.FlagDestroyed) || gOther.Flags().Has(object.FlagDestroyed) {
		t.Fatalf("castDetonateGlyphs unexpected detonation state")
	}

	// sub_4E6EA0: nil ta, and every filter condition inside EachObjInCircle!
	if sub_4E6EA0(wiz, 100, nil) != nil {
		t.Fatalf("sub_4E6EA0(nil ta) != nil")
	}
	searchCenter := diffNewServerObj(s)
	searchCenter.PosVec = types.Ptf(500, 500)
	searchCenter.Direction1 = 0 // East
	diffAddObjToMap(s, searchCenter)

	// Candidate 1: destroyed (skipped).
	cDead := diffNewServerObj(s)
	cDead.ObjClass = object.ClassMonster
	cDead.PosVec = types.Ptf(520, 500)
	diffAddObjToMap(s, cDead)
	cDead.ObjFlags |= object.FlagDestroyed

	// Candidate 2: same team (skipped).
	tm1 := s.Teams.Create(1)
	if tm1 != nil {
		searchCenter.TeamVal.ID = tm1.ID()
	}
	cTeam := diffNewServerObj(s)
	cTeam.ObjClass = object.ClassMonster
	cTeam.PosVec = types.Ptf(522, 500)
	cTeam.TeamVal.ID = searchCenter.TeamVal.ID
	diffAddObjToMap(s, cTeam)

	// Candidate 3: wrong direction (behind searchCenter, West -> fails Field0=1 check).
	cBehind := diffNewServerObj(s)
	cBehind.ObjClass = object.ClassMonster
	cBehind.PosVec = types.Ptf(480, 500)
	diffAddObjToMap(s, cBehind)

	// Candidate 4: disallowed class (ClassWeapon).
	cWep := diffNewServerObj(s)
	cWep.ObjClass = object.ClassWeapon
	cWep.PosVec = types.Ptf(525, 500)
	diffAddObjToMap(s, cWep)

	// Candidate 5: disallowed flags (FlagDead).
	cFlags := diffNewServerObj(s)
	cFlags.ObjClass = object.ClassMonster
	cFlags.ObjFlags = object.FlagDead
	cFlags.PosVec = types.Ptf(526, 500)
	diffAddObjToMap(s, cFlags)

	// Candidate 6: disallowed subclass.
	cSub := diffNewServerObj(s)
	cSub.ObjClass = object.ClassMonster
	cSub.ObjSubClass = object.SubClass(object.MonsterBomber)
	cSub.PosVec = types.Ptf(527, 500)
	diffAddObjToMap(s, cSub)

	// Candidate 7: valid enemy monster in front!
	cGood := diffNewServerObj(s)
	cGood.ObjClass = object.ClassMonster
	cGood.PosVec = types.Ptf(530, 500)
	diffAddObjToMap(s, cGood)

	// Candidate 8: enemy monster behind a solid wall -> fails CanInteract (Field4 != 0)!
	diffRegisterWallDef(t, s, "TrapBlockWall", 0)
	// searchCenter is at (500, 500) ~ grid (21.7, 21.7); place wall at even cell (24, 22) (x=552..575, y=506..529)
	// and cBlocked beyond it at (585, 517).
	trapWl := s.Walls.CreateAtGrid(image.Pt(24, 22))
	trapWl.Dir0 = 0
	cBlocked := diffNewServerObj(s)
	cBlocked.ObjClass = object.ClassMonster
	cBlocked.PosVec = types.Ptf(585, 517)
	diffAddObjToMap(s, cBlocked)

	got := sub_4E6EA0(searchCenter, 100, &trapSearchArg{
		Field0:             1, // in front only
		Field4:             1,
		Field8:             0,
		ClassAllow12:       object.MaskUnits,
		ClassDisallow16:    0,
		SubClassAllow20:    ^object.SubClass(object.MonsterBomber),
		SubClassDisallow24: object.SubClass(object.MonsterBomber),
		FlagsAllow28:       ^object.Flags(0),
		FlagsDisallow32:    object.FlagDead,
	})
	if got != cGood {
		t.Fatalf("sub_4E6EA0 = %v, want cGood", got)
	}
	// Clear TeamVal on searchCenter so it isn't skipped by same-team check and hits `it == a1` return true!
	searchCenter.TeamVal.ID = 0
	if got2 := sub_4E6EA0(searchCenter, 100, &trapSearchArg{
		Field0:          15,
		Field4:          1,
		ClassAllow12:    object.MaskUnits,
		SubClassAllow20: ^object.SubClass(0),
		FlagsAllow28:    ^object.Flags(0),
		FlagsDisallow32: object.FlagDead,
	}); got2 == nil {
		t.Fatalf("sub_4E6EA0 without team = nil")
	}

	// sub_4E71F0: spell projectile finds target cGood and casts SPELL_HASTE, then deletes projectile!
	proj := diffNewServerObj(s)
	proj.ObjClass = object.ClassMissile
	proj.PosVec = types.Ptf(510, 500)
	proj.Direction1 = 0
	spud, freeSpud := alloc.New(server.SpellProjectileUpdateData{})
	t.Cleanup(freeSpud)
	spud.Field0 = wiz
	spud.Field8 = wiz
	spud.Spell12 = uint32(spell.SPELL_HASTE)
	spud.Level16 = 1
	proj.UpdateData = unsafe.Pointer(spud)
	sub_4E71F0(proj)
	if !proj.Flags().Has(object.FlagDestroyed) {
		t.Fatalf("sub_4E71F0 did not delete projectile")
	}
}
