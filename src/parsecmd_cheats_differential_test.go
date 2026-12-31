package opennox

import (
	"context"
	"image"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func setupDiffPlayerWithUnit(t *testing.T, s *Server, ind int, name string, cls player.Class, pos types.Pointf) (*server.Player, *server.Object) {
	t.Helper()
	p := s.Players.ResetInd(ntype.PlayerInd(ind))
	p.Active = 1
	p.SetName(name)
	p.Info().SetPlayerClass(cls)
	u := diffNewServerObj(s)
	u.ObjClass = object.ClassPlayer
	u.PosVec = pos
	hd, freeHD := alloc.New(server.HealthData{})
	t.Cleanup(freeHD)
	hd.Cur = 50
	hd.Max = 100
	u.HealthData = hd
	ud, freeUD := alloc.New(server.PlayerUpdateData{})
	t.Cleanup(freeUD)
	ud.Player = p
	ud.ManaCur = 25
	ud.ManaMax = 80
	u.UpdateData = unsafe.Pointer(ud)
	p.PlayerUnit = u
	return p, u
}

func TestDifferentialParseCmdCheatsAll(t *testing.T) {
	s, c := setupDiffServerClient(t)
	c.r.SetPixBuffer(noximage.NewImage16(image.Rect(0, 0, 640, 480)))
	sm := s.Strings()
	con, pr := newDiffConsole(sm)
	ctx := console.WithCheats(console.AsServer(context.Background()))

	origAllowAll := cheatAllowAll
	origSummonNoLimit := cheatSummonNoLimit
	t.Cleanup(func() {
		cheatAllowAll = origAllowAll
		cheatSummonNoLimit = origSummonNoLimit
		s.Players.SetHost(nil, nil)
		s.Players.ResetAll()
		s.Types.Free()
		s.WPs.List = nil
	})

	// Enable Coop mode for god/sage/spells/scrolls cheats
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeCoop)

	// Setup players: host (idx 0) with unit, player 1 with unit, player 2 without unit
	s.Players.ResetAll()
	host, hostUnit := setupDiffPlayerWithUnit(t, s, 0, "HostPlayer", player.Wizard, types.Pointf{X: 100, Y: 200})
	s.Players.SetHost(host, hostUnit)
	p1, p1Unit := setupDiffPlayerWithUnit(t, s, 1, "AllyOne", player.Warrior, types.Pointf{X: 300, Y: 400})
	p2 := s.Players.ResetInd(ntype.PlayerInd(2))
	p2.Active = 1
	p2.SetName("NoUnitPlayer")
	p2.PlayerUnit = nil

	// 1. cheat health & cheat mana
	healthCmd := findSubCmd(noxCmdCheat, "health")
	manaCmd := findSubCmd(noxCmdCheat, "mana")

	if healthCmd.Func(ctx, con, []string{"0", "100", "extra"}) {
		t.Fatalf("cheat health >2 args should return false")
	}
	// 0 args -> set host health to max
	hostUnit.HealthData.Cur = 10
	hostUnit.HealthData.Max = 120
	if !healthCmd.Func(ctx, con, nil) {
		t.Fatalf("cheat health (0 args) failed")
	}
	// 1 arg -> set host max health
	if !healthCmd.Func(ctx, con, []string{"150"}) || hostUnit.HealthData.Max != 150 {
		t.Fatalf("cheat health 150 failed: max=%d", hostUnit.HealthData.Max)
	}
	// 2 args -> player index + value
	if !healthCmd.Func(ctx, con, []string{"1", "220"}) || p1Unit.HealthData.Max != 220 {
		t.Fatalf("cheat health 1 220 failed: max=%d", p1Unit.HealthData.Max)
	}
	// 2 args -> non-int player index, out-of-range player index, player without unit, non-int value
	pr.clear()
	if !healthCmd.Func(ctx, con, []string{"abc", "100"}) || !strings.Contains(pr.joined(), "must be an integer") {
		t.Fatalf("expected player index int error, got %q", pr.joined())
	}
	pr.clear()
	if !healthCmd.Func(ctx, con, []string{"99", "100"}) || !strings.Contains(pr.joined(), "out of range") {
		t.Fatalf("expected player index out of range, got %q", pr.joined())
	}
	pr.clear()
	if !healthCmd.Func(ctx, con, []string{"2", "100"}) || !strings.Contains(pr.joined(), "doesn't have a unit") {
		t.Fatalf("expected no unit error, got %q", pr.joined())
	}
	pr.clear()
	if !healthCmd.Func(ctx, con, []string{"notanint"}) || !strings.Contains(pr.joined(), "must be an integer") {
		t.Fatalf("expected value int error, got %q", pr.joined())
	}
	// 0 args when host has nil unit
	host.PlayerUnit = nil
	pr.clear()
	if !healthCmd.Func(ctx, con, nil) || !strings.Contains(pr.joined(), "doesn't have a unit") {
		t.Fatalf("expected host no unit error, got %q", pr.joined())
	}
	host.PlayerUnit = hostUnit

	// cheat mana (0 args and 1 arg)
	hostUnit.UpdateDataPlayer().ManaCur = 5
	hostUnit.UpdateDataPlayer().ManaMax = 90
	if !manaCmd.Func(ctx, con, nil) || hostUnit.UpdateDataPlayer().ManaCur != 90 {
		t.Fatalf("cheat mana (0 args) failed: cur=%d", hostUnit.UpdateDataPlayer().ManaCur)
	}
	if !manaCmd.Func(ctx, con, []string{"180"}) || hostUnit.UpdateDataPlayer().ManaMax != 180 {
		t.Fatalf("cheat mana 180 failed: max=%d", hostUnit.UpdateDataPlayer().ManaMax)
	}

	// 2. Boolean cheats: equip.all, charm.all, summon.nolimit, god, sage, scrolls
	for _, tok := range []string{"equip.all", "charm.all", "summon.nolimit", "god", "sage", "scrolls"} {
		cmd := findSubCmd(noxCmdCheat, tok)
		if cmd == nil {
			t.Fatalf("missing cheat subcommand %q", tok)
		}
		if cmd.Func(ctx, con, []string{"a", "b"}) {
			t.Fatalf("cheat %s with 2 args should return false", tok)
		}
		pr.clear()
		if !cmd.Func(ctx, con, []string{"notabool"}) || !strings.Contains(pr.joined(), "failed to parse") {
			t.Fatalf("cheat %s invalid bool failed: %q", tok, pr.joined())
		}
		if !cmd.Func(ctx, con, nil) {
			t.Fatalf("cheat %s default (true) failed", tok)
		}
		if !cmd.Func(ctx, con, []string{"false"}) {
			t.Fatalf("cheat %s false failed", tok)
		}
	}

	// 3. cheat spells: all, SPELL_FIREBALL, FIREBALL, level, default, on/off
	spellsCmd := findSubCmd(noxCmdCheat, "spells")
	if !spellsCmd.Func(ctx, con, nil) {
		t.Fatalf("cheat spells (default) failed")
	}
	if !spellsCmd.Func(ctx, con, []string{"false"}) {
		t.Fatalf("cheat spells false failed")
	}
	if !spellsCmd.Func(ctx, con, []string{"all", "3", "true"}) || !s.Spells.AllowAll {
		t.Fatalf("cheat spells all 3 true failed")
	}
	if !spellsCmd.Func(ctx, con, []string{"all", "false"}) || s.Spells.AllowAll {
		t.Fatalf("cheat spells all false failed")
	}
	if !spellsCmd.Func(ctx, con, []string{"SPELL_FIREBALL", "2", "true"}) {
		t.Fatalf("cheat spells SPELL_FIREBALL 2 true failed")
	}
	if !spellsCmd.Func(ctx, con, []string{"FIREBALL", "false"}) {
		t.Fatalf("cheat spells FIREBALL false failed")
	}
	// Direct call to serverCheatSpell with SPELL_INVALID
	serverCheatSpell(spell.SPELL_INVALID, 1)

	// 4. Legacy set god / unset god
	setGod := findSubCmd(noxCmdSet, "god")
	unsetGod := findSubCmd(noxCmdUnSet, "god")
	if !setGod.Func(ctx, con, nil) || !noxflags.HasEngine(noxflags.EngineGodMode) {
		t.Fatalf("set god failed")
	}
	if !unsetGod.Func(ctx, con, nil) || noxflags.HasEngine(noxflags.EngineGodMode) {
		t.Fatalf("unset god failed")
	}

	// 5. cheat gold
	goldCmd := findSubCmd(noxCmdCheat, "gold")
	if goldCmd.Func(ctx, con, nil) {
		t.Fatalf("cheat gold 0 args should return false")
	}
	pr.clear()
	if !goldCmd.Func(ctx, con, []string{"notnum"}) || !strings.Contains(pr.joined(), "failed to parse") {
		t.Fatalf("cheat gold invalid num failed: %q", pr.joined())
	}
	if !goldCmd.Func(ctx, con, []string{"500"}) {
		t.Fatalf("cheat gold 500 failed")
	}
	// Overflow int but valid uint64 -> clamps to 999999999
	pr.clear()
	if !goldCmd.Func(ctx, con, []string{"18446744073709551615"}) || !strings.Contains(pr.joined(), "999999999") {
		t.Fatalf("cheat gold uint64 overflow failed: %q", pr.joined())
	}

	// 6. cheat goto (waypoint, coords, errors)
	gotoCmd := findSubCmd(noxCmdCheat, "goto")
	wp, freeWP := alloc.New(server.Waypoint{})
	t.Cleanup(freeWP)
	wp.SetName("StartWP")
	wp.PosVec = types.Pointf{X: 555, Y: 666}
	s.WPs.List = wp
	if gotoCmd.Func(ctx, con, nil) {
		t.Fatalf("cheat goto 0 args should return false")
	}
	pr.clear()
	if !gotoCmd.Func(ctx, con, []string{"MissingWP"}) || !strings.Contains(pr.joined(), "cannot find waypoint") {
		t.Fatalf("cheat goto missing wp failed: %q", pr.joined())
	}
	pr.clear()
	if !gotoCmd.Func(ctx, con, []string{"StartWP"}) || hostUnit.Pos() != (types.Pointf{X: 555, Y: 666}) {
		t.Fatalf("cheat goto StartWP failed: pos=%v out=%q", hostUnit.Pos(), pr.joined())
	}
	pr.clear()
	if !gotoCmd.Func(ctx, con, []string{"badx", "10"}) || !strings.Contains(pr.joined(), "must be an integer") {
		t.Fatalf("cheat goto badx failed: %q", pr.joined())
	}
	pr.clear()
	if !gotoCmd.Func(ctx, con, []string{"10", "bady"}) || !strings.Contains(pr.joined(), "must be an integer") {
		t.Fatalf("cheat goto bady failed: %q", pr.joined())
	}
	if !gotoCmd.Func(ctx, con, []string{"123", "456"}) || hostUnit.Pos() != (types.Pointf{X: 123, Y: 456}) {
		t.Fatalf("cheat goto 123 456 failed: pos=%v", hostUnit.Pos())
	}

	// 7. cheat spawn
	spawnCmd := findSubCmd(noxCmdCheat, "spawn")
	s.Types.Free()
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:  "DiffApple",
		Class: []things.Class{things.Class(object.ClassFood.String())},
	}); err != nil {
		t.Fatalf("ReadObjectType DiffApple: %v", err)
	}
	if spawnCmd.Func(ctx, con, nil) {
		t.Fatalf("cheat spawn 0 args should return false")
	}
	pr.clear()
	if !spawnCmd.Func(ctx, con, []string{"DiffApple", "badcnt"}) || !strings.Contains(pr.joined(), "must be an integer") {
		t.Fatalf("cheat spawn bad count failed: %q", pr.joined())
	}
	pr.clear()
	if !spawnCmd.Func(ctx, con, []string{"UnknownThing"}) || !strings.Contains(pr.joined(), "unknown object") {
		t.Fatalf("cheat spawn unknown object failed: %q", pr.joined())
	}
	pr.clear()
	if !spawnCmd.Func(ctx, con, []string{"DiffApple"}) || !strings.Contains(pr.joined(), "created \"DiffApple\"") {
		t.Fatalf("cheat spawn 1 failed: %q", pr.joined())
	}
	if !spawnCmd.Func(ctx, con, []string{"DiffApple", "2"}) {
		t.Fatalf("cheat spawn 2 failed")
	}

	// 8. unstuck (exercises both nil and non-nil player units)
	pr.clear()
	if !noxCheatUnstuck(ctx, con, nil) || !strings.Contains(pr.joined(), "unstuck complete") {
		t.Fatalf("unstuck failed: %q", pr.joined())
	}

	// 9. tp / tpto / noxCmdGetOtherPlayer edge cases
	// Currently 3 players: host (0), AllyOne (1), NoUnitPlayer (2)
	// Empty tokens with >2 players -> prompts to specify
	pr.clear()
	if !noxCheatTp(ctx, con, nil) || !strings.Contains(pr.joined(), "please specify") {
		t.Fatalf("tp >2 players empty tokens failed: %q", pr.joined())
	}
	// Out-of-range index
	pr.clear()
	if !noxCheatTp(ctx, con, []string{"99"}) || !strings.Contains(pr.joined(), "invalid player index") {
		t.Fatalf("tp invalid index failed: %q", pr.joined())
	}
	// Unknown name
	pr.clear()
	if !noxCheatTp(ctx, con, []string{"Ghost"}) || !strings.Contains(pr.joined(), "cannot find specified player") {
		t.Fatalf("tp unknown name failed: %q", pr.joined())
	}
	// Self teleport (tp & tpto)
	pr.clear()
	if !noxCheatTp(ctx, con, []string{"0"}) || !strings.Contains(pr.joined(), "yourself") {
		t.Fatalf("tp self failed: %q", pr.joined())
	}
	pr.clear()
	if !noxCheatTpTo(ctx, con, []string{"HostPlayer"}) || !strings.Contains(pr.joined(), "yourself") {
		t.Fatalf("tpto self failed: %q", pr.joined())
	}
	// Nil unit target (tp & tpto)
	pr.clear()
	if !noxCheatTp(ctx, con, []string{"NoUnitPlayer"}) || !strings.Contains(pr.joined(), "no player unit") {
		t.Fatalf("tp nil unit failed: %q", pr.joined())
	}
	pr.clear()
	if !noxCheatTpTo(ctx, con, []string{"NoUnitPlayer"}) || !strings.Contains(pr.joined(), "no player unit") {
		t.Fatalf("tpto nil unit failed: %q", pr.joined())
	}
	// Successful tp & tpto by name / index
	hostUnit.PosVec = types.Pointf{X: 111, Y: 222}
	p1Unit.PosVec = types.Pointf{X: 333, Y: 444}
	if !noxCheatTp(ctx, con, []string{"AllyOne"}) || p1Unit.Pos() != (types.Pointf{X: 111, Y: 222}) {
		t.Fatalf("tp AllyOne failed: pos=%v", p1Unit.Pos())
	}
	p1Unit.PosVec = types.Pointf{X: 777, Y: 888}
	if !noxCheatTpTo(ctx, con, []string{"1"}) || hostUnit.Pos() != (types.Pointf{X: 777, Y: 888}) {
		t.Fatalf("tpto 1 failed: pos=%v", hostUnit.Pos())
	}
	// Exactly 2 players with empty tokens -> auto-select other player
	p2.Active = 0
	hostUnit.PosVec = types.Pointf{X: 50, Y: 60}
	p1Unit.PosVec = types.Pointf{X: 70, Y: 80}
	if !noxCheatTp(ctx, con, nil) || p1Unit.Pos() != (types.Pointf{X: 50, Y: 60}) {
		t.Fatalf("tp 2 players auto-select failed: pos=%v", p1Unit.Pos())
	}
	// Less than 2 players
	p1.Active = 0
	pr.clear()
	if !noxCheatTp(ctx, con, nil) || !strings.Contains(pr.joined(), "no other players") {
		t.Fatalf("tp <2 players failed: %q", pr.joined())
	}
	// No host player (tpto returns early when p2==nil)
	s.Players.SetHost(nil, nil)
	s.Players.ResetAll()
	pr.clear()
	if !noxCheatTpTo(ctx, con, nil) || !strings.Contains(pr.joined(), "no host player") {
		t.Fatalf("tpto no host failed: %q", pr.joined())
	}
}
