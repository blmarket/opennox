package opennox

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type diffConPrinter struct {
	mu    sync.Mutex
	lines []string
}

func (p *diffConPrinter) Print(cl console.Color, str string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.lines = append(p.lines, str)
}

func (p *diffConPrinter) Printf(cl console.Color, format string, args ...interface{}) {
	p.Print(cl, fmt.Sprintf(format, args...))
}

func (p *diffConPrinter) joined() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return strings.Join(p.lines, "\n")
}

func (p *diffConPrinter) clear() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.lines = nil
}

func newDiffConsole(sm *strman.StringManager) (*console.Console, *diffConPrinter) {
	pr := &diffConPrinter{}
	c := console.New(pr)
	c.Localize(sm, "on", "off", "force", "ctf", "coop", "team", "respawn", "all")
	return c, pr
}

func findSubCmd(parent *console.Command, token string) *console.Command {
	for _, sub := range parent.Sub {
		if strings.EqualFold(sub.Token, token) {
			return sub
		}
	}
	return nil
}

func findTopCmd(token string) *console.Command {
	for _, c := range noxCommands {
		if strings.EqualFold(c.Token, token) {
			return c
		}
	}
	return nil
}

func TestDifferentialParseCmdCore(t *testing.T) {
	s, c := setupDiffServerClient(t)
	sm := s.Strings()

	origCheats := noxConsole.Cheats()
	origUseFrameLimit := useFrameLimit
	origMainloopContinue := mainloopContinue
	origContinueMenuOrHost := continueMenuOrHost
	origServerClosing := nox_xxx_serverIsClosing_825764
	origPerfmon := noxPerfmon
	t.Cleanup(func() {
		noxConsole.SetCheats(origCheats)
		useFrameLimit = origUseFrameLimit
		mainloopContinue = origMainloopContinue
		continueMenuOrHost = origContinueMenuOrHost
		nox_xxx_serverIsClosing_825764 = origServerClosing
		noxPerfmon = origPerfmon
	})

	// initConsole with NOX_DEV=true and NOX_DEV=false
	t.Setenv("NOX_DEV", "true")
	noxConsole.SetCheats(false)
	initConsole(sm)
	if !noxConsole.Cheats() {
		t.Fatalf("expected cheats enabled in dev mode")
	}
	t.Setenv("NOX_DEV", "false")
	noxConsole.SetCheats(false)
	initConsole(sm)
	if noxConsole.Cheats() {
		t.Fatalf("expected cheats to remain disabled when not in dev mode")
	}

	con, pr := newDiffConsole(sm)
	ctx := console.WithCheats(console.AsServer(context.Background()))

	// set frameratelimiter / unset frameratelimiter
	setFR := findSubCmd(noxCmdSet, "frameratelimiter")
	unsetFR := findSubCmd(noxCmdUnSet, "frameratelimiter")
	if setFR.Func(ctx, con, []string{"extra"}) {
		t.Fatalf("set frameratelimiter with extra arg should return false")
	}
	setEnableFrameLimit(false)
	if !setFR.Func(ctx, con, nil) || !useFrameLimit {
		t.Fatalf("set frameratelimiter failed")
	}
	if unsetFR.Func(ctx, con, []string{"extra"}) {
		t.Fatalf("unset frameratelimiter with extra arg should return false")
	}
	if !unsetFR.Func(ctx, con, nil) || useFrameLimit {
		t.Fatalf("unset frameratelimiter failed")
	}

	// set ob (host and non-host)
	setOb := findSubCmd(noxCmdSet, "ob")
	noxflags.SetGame(noxflags.GameHost)
	pr.clear()
	if !setOb.Func(ctx, con, nil) {
		t.Fatalf("set ob (host) failed")
	}
	noxflags.UnsetGame(noxflags.GameHost)
	if !setOb.Func(ctx, con, nil) {
		t.Fatalf("set ob (client) failed")
	}

	// set savedebugcmd
	setSaveDbg := findSubCmd(noxCmdSet, "savedebugcmd")
	noxflags.UnsetEngine(noxflags.EngineSaveDebug)
	if !setSaveDbg.Func(ctx, con, nil) || !noxflags.HasEngine(noxflags.EngineSaveDebug) {
		t.Fatalf("set savedebugcmd failed")
	}

	// show bindings
	showBind := findSubCmd(noxCmdShow, "bindings")
	if showBind.Func(ctx, con, []string{"extra"}) {
		t.Fatalf("show bindings with extra arg should return false")
	}
	pr.clear()
	if !showBind.Func(ctx, con, nil) || pr.joined() == "" {
		t.Fatalf("show bindings did not execute bindings command: %q", pr.joined())
	}

	// show ai
	showAI := findSubCmd(noxCmdShow, "ai")
	beforeAI := noxflags.HasEngine(noxflags.EngineShowAI)
	if !showAI.Func(ctx, con, nil) || noxflags.HasEngine(noxflags.EngineShowAI) == beforeAI {
		t.Fatalf("show ai did not toggle EngineShowAI")
	}
	showAI.Func(ctx, con, nil)

	// show netstat
	showNet := findSubCmd(noxCmdShow, "netstat")
	beforeFPS := c.guiFPS.enabled
	if !showNet.Func(ctx, con, nil) || c.guiFPS.enabled == beforeFPS {
		t.Fatalf("show netstat did not toggle guiFPS")
	}
	showNet.Func(ctx, con, nil)

	// show perfmon (parsecmd_debug.go)
	showPerf := findSubCmd(noxCmdShow, "perfmon")
	beforePerf := noxPerfmon.enabled
	if !showPerf.Func(ctx, con, nil) || noxPerfmon.enabled == beforePerf {
		t.Fatalf("show perfmon did not toggle noxPerfmon")
	}
	showPerf.Func(ctx, con, nil)

	// audtest
	audtest := findTopCmd("audtest")
	if !audtest.Func(ctx, con, nil) {
		t.Fatalf("audtest failed")
	}

	// log console / file / stop
	logCmd := findTopCmd("log")
	logCon := findSubCmd(logCmd, "console")
	logFile := findSubCmd(logCmd, "file")
	logStop := findSubCmd(logCmd, "stop")
	if logCon.Func(ctx, con, []string{"extra"}) {
		t.Fatalf("log console with extra arg should return false")
	}
	noxflags.UnsetEngine(noxflags.EngineLogToConsole)
	if !logCon.Func(ctx, con, nil) || !noxflags.HasEngine(noxflags.EngineLogToConsole) {
		t.Fatalf("log console failed")
	}
	if !logFile.Func(ctx, con, nil) || !logStop.Func(ctx, con, nil) {
		t.Fatalf("log file/stop failed")
	}

	// quit
	quitCmd := findTopCmd("quit")
	noxflags.UnsetGame(noxflags.GameModeQuest)
	nox_xxx_serverIsClosing_825764 = false
	if !quitCmd.Func(ctx, con, nil) || !nox_xxx_serverIsClosing_825764 {
		t.Fatalf("quit command failed")
	}

	// exit (both with GameModeQuest|GameHost + GameFlag26 and without)
	exitCmd := findTopCmd("exit")
	noxflags.UnsetGame(noxflags.GameModeQuest | noxflags.GameHost | noxflags.GameFlag26)
	mainloopContinue = true
	if !exitCmd.Func(ctx, con, nil) || mainloopContinue {
		t.Fatalf("exit command (plain) failed")
	}
	noxflags.SetGame(noxflags.GameModeQuest | noxflags.GameHost | noxflags.GameFlag26)
	if !exitCmd.Func(ctx, con, nil) {
		t.Fatalf("exit command (quest+host+flag26) failed")
	}
}

func TestDifferentialParseCmdExecAndSend(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	s.NetList.Init()
	sm := s.Strings()
	con, pr := newDiffConsole(sm)

	origWait := consoleWaitSysOpPass
	t.Cleanup(func() {
		consoleWaitSysOpPass = origWait
	})

	// Test direct send helpers in parsecmd_send.go
	nox_xxx_netServerCmd_440950(1, "")
	nox_xxx_netServerCmd_440950(1, "hello")
	nox_xxx_serverHandleClientConsole_443E90(nil, 4, "test")
	nox_xxx_cmdSayDo_46A4B0("hello world", 0)
	nox_console_sendSysOpPass_4409D0("secret")

	// Execute registered commands through noxConsole so CurCommand(ctx) is populated
	origCheats := noxConsole.Cheats()
	t.Cleanup(func() { noxConsole.SetCheats(origCheats) })
	noxConsole.SetCheats(true)

	srvCtx := console.AsServer(context.Background())
	cliCtx := console.AsClient(context.Background())

	// exec
	noxflags.UnsetGame(noxflags.GameHost)
	noxConsole.Exec(srvCtx, "exec")
	if !noxConsole.Exec(srvCtx, "exec mycmd") {
		t.Fatalf("exec (non-host) should succeed")
	}
	noxflags.SetGame(noxflags.GameHost)
	if !noxConsole.Exec(srvCtx, "exec mycmd") {
		t.Fatalf("exec (host) should succeed")
	}

	// broadcast
	noxConsole.Exec(srvCtx, "broadcast")
	if !noxConsole.Exec(srvCtx, "broadcast hello everyone") {
		t.Fatalf("broadcast should succeed")
	}

	// watch (host and non-host)
	noxflags.SetGame(noxflags.GameHost)
	if !noxConsole.Exec(srvCtx, "watch foo") {
		t.Fatalf("watch (host) should succeed")
	}
	noxflags.UnsetGame(noxflags.GameHost)
	if !noxConsole.Exec(srvCtx, "watch foo") {
		t.Fatalf("watch (non-host) should succeed")
	}

	// say
	noxConsole.Exec(srvCtx, "say")
	if !noxConsole.Exec(srvCtx, "say hi there") {
		t.Fatalf("say should succeed")
	}

	// sysop (0 tokens, client with token, server with token)
	consoleWaitSysOpPass = false
	if !noxConsole.Exec(cliCtx, "sysop") || !consoleWaitSysOpPass {
		t.Fatalf("sysop with 0 args should set consoleWaitSysOpPass")
	}
	if !noxConsole.Exec(cliCtx, "sysop mypass") {
		t.Fatalf("sysop (client) with pass should succeed")
	}
	if !noxConsole.Exec(srvCtx, "sysop mypass") {
		t.Fatalf("sysop (server) with pass should succeed")
	}

	// execrul: invalid arg count, without .rul, with .rul
	tmpDir := t.TempDir()
	rulPath := filepath.Join(tmpDir, "demo.rul")
	diffWriteFile(t, rulPath, []byte("audtest\n"))
	noxConsole.Exec(srvCtx, "execrul")
	// Trigger execrul without .rul suffix and with .rul suffix
	if !noxConsole.Exec(srvCtx, "execrul "+filepath.Join(tmpDir, "demo")) {
		t.Fatalf("execrul without .rul failed")
	}
	if !noxConsole.Exec(srvCtx, "execrul "+rulPath) {
		t.Fatalf("execrul with .rul failed")
	}
	_ = con
	_ = pr
}

func TestDifferentialParseCmdListAndSpells(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	sm := s.Strings()
	con, pr := newDiffConsole(sm)
	ctx := console.AsServer(context.Background())

	s.Types.Free()
	t.Cleanup(func() { s.Types.Free() })

	addType := func(name string, cls object.Class, allowed bool) {
		th := &things.Thing{
			Name:  name,
			Class: []things.Class{things.Class(cls.String())},
		}
		if cls == object.ClassMonster {
			th.OnUpdate = &things.ProcFunc{Name: "MonsterUpdate"}
		}
		if err := s.Types.ReadObjectType(th); err != nil {
			t.Fatalf("ReadObjectType %s: %v", name, err)
		}
		s.Types.ByID(name).SetAllowed(allowed)
	}
	addType("DiffWandA", object.ClassWand, true)
	addType("DiffWandB", object.ClassWand, false)
	addType("DiffArmorA", object.ClassArmor, true)
	addType("DiffWeaponA", object.ClassWeapon, false)
	addType("DiffFoodA", object.ClassFood, true)
	addType("DiffMonsterA", object.ClassMonster, true)

	for _, tc := range []struct {
		tok  string
		want string
	}{
		{"staffs", "DiffWandA"},
		{"armor", "DiffArmorA"},
		{"weapons", "DiffWeaponA"},
		{"food", "DiffFoodA"},
		{"monsters", "DiffMonsterA"},
	} {
		pr.clear()
		cmd := findSubCmd(noxCmdList, tc.tok)
		if cmd == nil || !cmd.Func(ctx, con, nil) {
			t.Fatalf("list %s failed", tc.tok)
		}
		if !strings.Contains(pr.joined(), tc.want) {
			t.Fatalf("list %s output %q missing %q", tc.tok, pr.joined(), tc.want)
		}
	}

	// parsecmd_spells.go: populate spells with valid+enabled, valid+disabled, and invalid
	tmpDir := t.TempDir()
	datapath.SetData(tmpDir)
	spellsList := []things.Spell{
		{ID: "SPELL_FIREBALL", ManaCost: 10, Title: "Fireball"},
		{ID: "SPELL_BURN", ManaCost: 5, Title: "Burn"},
		{ID: "SPELL_LIGHT", ManaCost: 3, Title: "Light"},
	}
	if err := things.WriteSpellsYAML(filepath.Join(tmpDir, "spells.yml"), spellsList); err != nil {
		t.Fatalf("WriteSpellsYAML: %v", err)
	}
	// Provide a minimal empty binary spells section for SkipSpellsSect (count = 0).
	emptyBin := []byte{0, 0, 0, 0}
	mf := binfile.NewMemFile(unsafe.Pointer(&emptyBin[0]), len(emptyBin))
	if err := s.Spells.Read(mf, nil, false); err != nil {
		t.Fatalf("Spells.Read: %v", err)
	}
	s.Spells.Enable(spell.SPELL_BURN, false)
	if def := s.Spells.DefByInd(spell.SPELL_LIGHT); def != nil {
		def.Valid = false
	}

	pr.clear()
	listSpells := findSubCmd(noxCmdList, "spells")
	if listSpells == nil || !listSpells.Func(ctx, con, nil) {
		t.Fatalf("list spells failed")
	}
	out := pr.joined()
	if !strings.Contains(out, "ok") || !strings.Contains(out, "X") || !strings.Contains(out, "INVALID") {
		t.Fatalf("list spells output missing expected states: %q", out)
	}
}

func TestDifferentialParseCmdMaps(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	sm := s.Strings()
	con, pr := newDiffConsole(sm)
	ctx := console.WithCheats(console.AsServer(context.Background()))

	origIgnore := noxMapsIgnoreMode
	t.Cleanup(func() { noxMapsIgnoreMode = origIgnore })
	saveMemmapBytes(t, 0x973F18, 2408, 1464)
	saveMemmapBytes(t, 0x5D4594, 371700, 4)

	// set maps allow.all true / false
	allowAll := findSubCmd(noxCmdSetMaps, "allow.all")
	if allowAll == nil {
		t.Fatalf("set maps allow.all not registered")
	}
	pr.clear()
	if !allowAll.Func(ctx, con, []string{"true"}) || !noxMapsIgnoreMode {
		t.Fatalf("allow.all true failed")
	}
	if !strings.Contains(pr.joined(), "any map can be loaded now") {
		t.Fatalf("unexpected allow.all true output: %q", pr.joined())
	}
	pr.clear()
	if !allowAll.Func(ctx, con, []string{"false"}) || noxMapsIgnoreMode {
		t.Fatalf("allow.all false failed")
	}
	if !strings.Contains(pr.joined(), "maps loading will check game mode") {
		t.Fatalf("unexpected allow.all false output: %q", pr.joined())
	}

	// noxCmdLoad arg validation and error print
	if noxCmdLoad(ctx, con, nil) {
		t.Fatalf("noxCmdLoad with 0 args should return false")
	}
	tmpDir := t.TempDir()
	datapath.SetData(tmpDir)
	pr.clear()
	if !noxCmdLoad(ctx, con, []string{"nonexistent_map"}) {
		t.Fatalf("noxCmdLoad should return true even when map load errors")
	}
	if !strings.Contains(pr.joined(), "Error checking map file") {
		t.Fatalf("expected map check error, got %q", pr.joined())
	}

	mapInfo := (*server.MapInfo)(memmap.PtrOff(0x973F18, 2408))

	// Online + !ignoreMode + mode == 0 (or CoopTeam) -> solo not allowed
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameOnline | noxflags.GameModeArena)
	mapInfo.Flags = 0
	if err := noxLoadMap("#test", mapLoadOptions{Force: false}); err == nil || !strings.Contains(err.Error(), "Solo") {
		t.Fatalf("expected Solo error, got %v", err)
	}

	// Online + !GameModeChat + !ignoreMode + mismatched mode -> different mode error
	mapInfo.Flags = 0x8 // CTF while current game is Arena
	if err := noxLoadMap("#test", mapLoadOptions{Force: false}); err == nil || !strings.Contains(err.Error(), "different mode") {
		t.Fatalf("expected different mode error, got %v", err)
	}

	// Online + GameModeChat + CTF with Teams.Count() != 2 -> calls Nox_xxx_wndGuiTeamCreate_4185B0 and succeeds for #map
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameOnline | noxflags.GameModeChat)
	s.Teams.Reset()
	t.Cleanup(func() { s.Teams.Reset() })
	mapInfo.Flags = 0x8 // CTF
	if err := noxLoadMap("#ctfmap.map", mapLoadOptions{Force: false}); err != nil {
		t.Fatalf("expected #ctfmap.map load to succeed in chat mode, got %v", err)
	}

	// Offline + !ignoreMode + non-solo map -> non-Solo error
	noxflags.ResetGame()
	mapInfo.Flags = 0x4 // Arena (non-Solo)
	if err := noxLoadMap("#arena", mapLoadOptions{Force: false}); err == nil || !strings.Contains(err.Error(), "non-Solo") {
		t.Fatalf("expected non-Solo error, got %v", err)
	}

	// Empty name (skips checkMapFile, fname=".map", triggers ifs.Stat CannotAccessMap error)
	if err := noxLoadMap("", mapLoadOptions{Force: true}); err == nil || !strings.Contains(err.Error(), "Cannot access map") {
		t.Fatalf("expected Cannot access map error, got %v", err)
	}

	// Valid #map without .map suffix in offline solo mode
	mapInfo.Flags = 0x1 // CoopTeam
	if err := noxLoadMap("#solomap", mapLoadOptions{Force: false}); err != nil {
		t.Fatalf("expected #solomap load to succeed, got %v", err)
	}

	// Real map from nox-data if available, to also cover nox_common_checkMapFile returning nil + ifs.Stat returning nil
	if dataDir := "/home/blmarket/proj/nox-data"; func() bool {
		st, err := os.Stat(filepath.Join(dataDir, "maps", "estate", "estate.map"))
		return err == nil && !st.IsDir()
	}() {
		datapath.SetData(dataDir)
		noxflags.ResetGame()
		noxflags.SetGame(noxflags.GameOnline | noxflags.GameModeArena)
		if err := noxLoadMap("estate", mapLoadOptions{Force: true}); err != nil {
			t.Fatalf("noxLoadMap(estate) failed: %v", err)
		}
	}
}

func TestDifferentialParseCmdRules(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	sm := s.Strings()
	con, pr := newDiffConsole(sm)
	ctx := console.WithCheats(console.AsServer(context.Background()))

	s.Types.Free()
	t.Cleanup(func() { s.Types.Free() })
	saveMemmapBytes(t, 0x587000, 33392, 12*4)
	saveMemmapBytes(t, 0x587000, 35496, 12*4)

	// Register weapon, armor, and staff types matching server weaponTable / armorTable
	for _, tc := range []struct {
		name string
		cls  object.Class
	}{
		{"Longsword", object.ClassWeapon},
		{"Flag", object.ClassWeapon},
		{"Breastplate", object.ClassArmor},
		{"StaffWooden", object.ClassWand},
	} {
		if err := s.Types.ReadObjectType(&things.Thing{
			Name:  tc.name,
			Class: []things.Class{things.Class(tc.cls.String())},
		}); err != nil {
			t.Fatalf("ReadObjectType %s: %v", tc.name, err)
		}
	}
	noxflags.SetGame(noxflags.GameHost)
	s.Nox_xxx_equipWeapon_4157C0()
	s.Nox_xxx_equipArmor_415AB0()

	// Populate wide-string lookup tables for sub_415960 (weapon) and sub_415DA0 (armor)
	// Include one valid bit (0x200 Longsword / 0x20000 Breastplate) and one unmapped bit (0x80000000) to cover ind==0!
	wWeapOk, free1 := legacy.CWString("WLongsword")
	defer free1()
	wWeapZero, free2 := legacy.CWString("WUnmapped")
	defer free2()
	*(**uint16)(memmap.PtrOff(0x587000, 33392+0)) = wWeapOk
	*memmap.PtrUint32(0x587000, 33392+8) = 0x200 // Longsword
	*(**uint16)(memmap.PtrOff(0x587000, 33392+12)) = wWeapZero
	*memmap.PtrUint32(0x587000, 33392+12+8) = 0x80000000 // no TypeInd
	*memmap.PtrUint32(0x587000, 33392+24) = 0

	wArmOk, free3 := legacy.CWString("ABreastplate")
	defer free3()
	wArmZero, free4 := legacy.CWString("AUnmapped")
	defer free4()
	*(**uint16)(memmap.PtrOff(0x587000, 35496+0)) = wArmOk
	*memmap.PtrUint32(0x587000, 35496+8) = 0x20000 // Breastplate
	*(**uint16)(memmap.PtrOff(0x587000, 35496+12)) = wArmZero
	*memmap.PtrUint32(0x587000, 35496+12+8) = 0x80000000 // no TypeInd
	*memmap.PtrUint32(0x587000, 35496+24) = 0

	// Direct checks for sub_415A60 and sub_415EF0
	if got := sub_415A60("WLongsword"); got == nil || got.ID() != "Longsword" {
		t.Fatalf("sub_415A60(WLongsword) = %v", got)
	}
	if got := sub_415A60("WUnmapped"); got != nil {
		t.Fatalf("sub_415A60(WUnmapped) = %v, want nil", got)
	}
	if got := sub_415A60("WMissing"); got != nil {
		t.Fatalf("sub_415A60(WMissing) = %v, want nil", got)
	}
	if got := sub_415EF0("ABreastplate"); got == nil || got.ID() != "Breastplate" {
		t.Fatalf("sub_415EF0(ABreastplate) = %v", got)
	}
	if got := sub_415EF0("AUnmapped"); got != nil {
		t.Fatalf("sub_415EF0(AUnmapped) = %v, want nil", got)
	}
	if got := sub_415EF0("AMissing"); got != nil {
		t.Fatalf("sub_415EF0(AMissing) = %v, want nil", got)
	}

	// set armor
	if noxCmdSetArmor(ctx, con, []string{"onlyone"}) {
		t.Fatalf("set armor wrong argc should return false")
	}
	noxflags.SetGame(noxflags.GameModeChat)
	if !noxCmdSetArmor(ctx, con, []string{"Breastplate", "on"}) {
		t.Fatalf("set armor in chat mode should return true")
	}
	noxflags.UnsetGame(noxflags.GameModeChat)
	if noxCmdSetArmor(ctx, con, []string{"NoSuchArmor", "on"}) {
		t.Fatalf("set armor invalid name should return false")
	}
	bp := s.Types.ByID("Breastplate")
	bp.SetAllowed(false)
	if !noxCmdSetArmor(ctx, con, []string{"Breastplate", "on"}) || !bp.Allowed() {
		t.Fatalf("set armor Breastplate on failed")
	}
	// Already allowed -> no-op true
	if !noxCmdSetArmor(ctx, con, []string{"ABreastplate", "on"}) {
		t.Fatalf("set armor ABreastplate on (already enabled) failed")
	}
	if !noxCmdSetArmor(ctx, con, []string{"Breastplate", "off"}) || bp.Allowed() {
		t.Fatalf("set armor Breastplate off failed")
	}
	// Already disabled -> no-op true
	if !noxCmdSetArmor(ctx, con, []string{"Breastplate", "off"}) {
		t.Fatalf("set armor Breastplate off (already disabled) failed")
	}
	if noxCmdSetArmor(ctx, con, []string{"Breastplate", "maybe"}) {
		t.Fatalf("set armor invalid value should return false")
	}

	// set staff
	if noxCmdSetStaff(ctx, con, []string{"onlyone"}) {
		t.Fatalf("set staff wrong argc should return false")
	}
	if noxCmdSetStaff(ctx, con, []string{"NoSuchStaff", "on"}) {
		t.Fatalf("set staff invalid name should return false")
	}
	st := s.Types.ByID("StaffWooden")
	if !noxCmdSetStaff(ctx, con, []string{"StaffWooden", "on"}) || !st.Allowed() {
		t.Fatalf("set staff on failed")
	}
	if !noxCmdSetStaff(ctx, con, []string{"StaffWooden", "off"}) || st.Allowed() {
		t.Fatalf("set staff off failed")
	}
	if noxCmdSetStaff(ctx, con, []string{"StaffWooden", "invalid"}) {
		t.Fatalf("set staff invalid switch should return false")
	}

	// set weapon
	if noxCmdSetWeapon(ctx, con, []string{"onlyone"}) {
		t.Fatalf("set weapon wrong argc should return false")
	}
	noxflags.SetGame(noxflags.GameModeChat)
	if !noxCmdSetWeapon(ctx, con, []string{"Longsword", "on"}) {
		t.Fatalf("set weapon in chat mode should return true")
	}
	noxflags.UnsetGame(noxflags.GameModeChat)
	if !noxCmdSetWeapon(ctx, con, []string{"respawn", "on"}) {
		t.Fatalf("set weapon respawn on failed")
	}
	if !noxCmdSetWeapon(ctx, con, []string{"respawn", "off"}) {
		t.Fatalf("set weapon respawn off failed")
	}
	if noxCmdSetWeapon(ctx, con, []string{"respawn", "invalid"}) {
		t.Fatalf("set weapon respawn invalid should return false")
	}
	if noxCmdSetWeapon(ctx, con, []string{"NoSuchWeapon", "on"}) {
		t.Fatalf("set weapon invalid name should return false")
	}
	ls := s.Types.ByID("Longsword")
	ls.SetAllowed(false)
	if !noxCmdSetWeapon(ctx, con, []string{"Longsword", "on"}) || !ls.Allowed() {
		t.Fatalf("set weapon Longsword on failed")
	}
	// Already allowed
	if !noxCmdSetWeapon(ctx, con, []string{"WLongsword", "on"}) {
		t.Fatalf("set weapon WLongsword on (already enabled) failed")
	}
	if !noxCmdSetWeapon(ctx, con, []string{"Longsword", "off"}) || ls.Allowed() {
		t.Fatalf("set weapon Longsword off failed")
	}
	// Already disabled
	if !noxCmdSetWeapon(ctx, con, []string{"Longsword", "off"}) {
		t.Fatalf("set weapon Longsword off (already disabled) failed")
	}
	// Flag has bit == 1 -> ammoCheck == 1 prevents disabling
	fl := s.Types.ByID("Flag")
	fl.SetAllowed(true)
	if !noxCmdSetWeapon(ctx, con, []string{"Flag", "off"}) || !fl.Allowed() {
		t.Fatalf("set weapon Flag off should remain allowed")
	}
	if noxCmdSetWeapon(ctx, con, []string{"Longsword", "maybe"}) {
		t.Fatalf("set weapon invalid switch should return false")
	}
	_ = pr
}

type signalLogHandler struct {
	ch chan string
}

func (h *signalLogHandler) Enabled(context.Context, slog.Level) bool { return true }
func (h *signalLogHandler) Handle(_ context.Context, r slog.Record) error {
	select {
	case h.ch <- r.Message:
	default:
	}
	return nil
}
func (h *signalLogHandler) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *signalLogHandler) WithGroup(string) slog.Handler      { return h }

type errCloseWriter struct {
	w      io.WriteCloser
	closed chan struct{}
	once   sync.Once
}

func (e *errCloseWriter) Write(p []byte) (int, error) { return e.w.Write(p) }
func (e *errCloseWriter) Close() error {
	_ = e.w.Close()
	e.once.Do(func() { close(e.closed) })
	return errors.New("forced close error")
}

func TestDifferentialParseCmdScreen(t *testing.T) {
	_, c := setupDiffServerClient(t)

	origCapture := screenshotCapture
	origOpen := screenshotOpenFile
	origSeq := atomic.LoadUint32(&screenshotSeq)
	origLog := c.Log
	t.Cleanup(func() {
		screenshotCapture = origCapture
		screenshotOpenFile = origOpen
		atomic.StoreUint32(&screenshotSeq, origSeq)
		c.Log = origLog
	})

	errCh := make(chan string, 16)
	c.Log = slog.New(&signalLogHandler{ch: errCh})

	waitErr := func(want string) {
		t.Helper()
		select {
		case msg := <-errCh:
			if msg != want {
				t.Fatalf("got log %q, want %q", msg, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for log %q", want)
		}
	}

	// 1. Default capture + default open + os.IsExist skip + successful PNG write via cmdScreenshot
	tmpDir := t.TempDir()
	datapath.SetData(tmpDir)
	atomic.StoreUint32(&screenshotSeq, 0)
	// Pre-create nox1.png so makeScreenshot exercises os.IsExist(err) -> continue!
	diffWriteFile(t, filepath.Join(tmpDir, "nox1.png"), []byte("existing"))

	validImg := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	validImg.Set(0, 0, color.NRGBA{R: 255, G: 0, B: 0, A: 255})

	// Feed default noxClient.Screenshot channel in background
	go func() {
		out := <-c.screenshots.req
		out <- validImg
		close(out)
	}()

	if !cmdScreenshot(context.Background(), nil, nil) {
		t.Fatalf("cmdScreenshot returned false")
	}
	target := filepath.Join(tmpDir, "nox2.png")
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if f, err := os.Open(target); err == nil {
			img, derr := png.Decode(f)
			_ = f.Close()
			if derr == nil && img.Bounds().Dx() == 2 {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	f, err := os.Open(target)
	if err != nil {
		t.Fatalf("expected screenshot file %s: %v", target, err)
	}
	img, err := png.Decode(f)
	_ = f.Close()
	if err != nil || img.Bounds().Dx() != 2 || img.Bounds().Dy() != 2 {
		t.Fatalf("decoded screenshot mismatch: img=%v err=%v", img, err)
	}

	// 2. Capture error branch
	screenshotCapture = func(ctx context.Context) (image.Image, error) {
		return nil, errors.New("capture failed")
	}
	makeScreenshot()
	waitErr("cannot take screenshot")

	// 3. OpenFile non-exist error branch
	screenshotCapture = func(ctx context.Context) (image.Image, error) {
		return validImg, nil
	}
	datapath.SetData(filepath.Join(tmpDir, "missing_dir"))
	makeScreenshot()
	waitErr("cannot save screenshot")

	// 4. png.Encode error branch (0x0 image)
	datapath.SetData(tmpDir)
	screenshotCapture = func(ctx context.Context) (image.Image, error) {
		return image.NewNRGBA(image.Rect(0, 0, 0, 0)), nil
	}
	makeScreenshot()
	waitErr("cannot encode screenshot")

	// 5. w.Close() error branch
	closedCh := make(chan struct{})
	screenshotCapture = func(ctx context.Context) (image.Image, error) {
		return validImg, nil
	}
	screenshotOpenFile = func(name string) (io.WriteCloser, error) {
		fw, err := origOpen(name)
		if err != nil {
			return nil, err
		}
		return &errCloseWriter{w: fw, closed: closedCh}, nil
	}
	makeScreenshot()
	waitErr("cannot save screenshot")
	<-closedCh
}

var _ = alloc.New[int]
var _ = unsafe.Pointer(nil)
