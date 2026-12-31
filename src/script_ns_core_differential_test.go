package opennox

import (
	"errors"
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"
	ns4 "github.com/opennox/noxscript/ns/v4"
	"github.com/opennox/noxscript/ns/v4/audio"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type stubWallHandle int

func (h stubWallHandle) ScriptID() int     { return int(h) }
func (h stubWallHandle) WallScriptID() int { return int(h) }

type stubWallGroupHandle int

func (h stubWallGroupHandle) ScriptID() int          { return int(h) }
func (h stubWallGroupHandle) WallGroupScriptID() int { return int(h) }

type stubWallCond bool

func (c stubWallCond) WallMatches(w ns4.WallObj) bool { return bool(c) }

type errServerStorage struct{}

func (errServerStorage) Get(key string) ([]byte, error) { return nil, errors.New("storage read error") }
func (errServerStorage) Set(key string, data []byte) error {
	return errors.New("storage write error")
}

func TestDifferentialScriptNSCoreAudioDialogHooksStoreTeamQuestUnknown(t *testing.T) {
	env := setupDiffSpellEnv(t, "", "")
	s := env.s
	noxflags.SetGame(noxflags.GameHost)
	env.c.r.SetPixBuffer(noximage.NewImage16(image.Rect(0, 0, 640, 480)))
	origGuiCon := guiCon
	t.Cleanup(func() { guiCon = origGuiCon })
	guiCon.root = env.c.GUI.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
	guiCon.input = env.c.GUI.NewWindowRaw(guiCon.root, 0, 0, 0, 100, 20, nil)
	guiCon.scrollbox = env.c.GUI.NewWindowRaw(guiCon.root, 0, 0, 0, 100, 80, nil)

	ns := s.noxScriptP()
	impl := noxScriptImpl{s}

	// 1. script_ns.go
	if s.NoxScript() == nil || s.NoxScriptVM() == nil || impl.NoxScript() == nil || impl.NoxScriptVM() == nil {
		t.Fatalf("NoxScript / NoxScriptVM accessors returned nil")
	}
	noxflags.UnsetGame(noxflags.GameModeCoop)
	ns.AutoSave()
	noxflags.SetGame(noxflags.GameModeCoop)
	ns.AutoSave()
	noxflags.UnsetGame(noxflags.GameModeCoop)

	expectPanic(t, "LoadMap with ext", func() { ns.LoadMap("foo.map", nil) })
	expectPanic(t, "LoadMap with path", func() { ns.LoadMap("a/b", &ns4.LoadMapOptions{}) })
	// '#' map name bypasses filesystem check and Force=true bypasses mode check.
	saveMemmapBytes(t, 0x5D4594, 2598188, 64)
	ns.LoadMap("#diffnsmap", &ns4.LoadMapOptions{IgnoreMapType: true})

	// 2. script_ns_audio.go (Coop & non-Coop)
	noxflags.SetGame(noxflags.GameModeCoop)
	ns.Music(1, 50)
	ns.MusicPushEvent()
	ns.MusicPopEvent()
	ns.MusicEvent()
	noxflags.UnsetGame(noxflags.GameModeCoop)
	ns.Music(2, 60)
	ns.MusicPushEvent()
	ns.MusicPopEvent()
	ns.MusicEvent()

	// 3. script_ns_dialog.go
	expectPanic(t, "SetShopkeeperText", func() { ns.SetShopkeeperText(nil, "hi") })
	expectPanic(t, "SetShopkeeperTextStr", func() { ns.SetShopkeeperTextStr(nil, "hi") })
	expectPanic(t, "TellStoryStr", func() { ns.TellStoryStr(audio.Name(""), "hi") })

	pHost, uHost := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "DlgHost", player.Warrior, types.Ptf(100, 100))
	s.Players.SetHost(pHost, uHost)
	diffRegisterMonsterType(t, s, "DlgNPC")
	npc := s.NewObjectByTypeID("DlgNPC")
	s.CreateObjectAt(npc, nil, types.Ptf(120, 100))
	diffSetNoxScriptCallerTrigger(s, uHost, npc)
	ns.TellStory(audio.Name(""), "")
	ns.StartDialog(nil, nil)
	ns.StartDialog(ns.toObj(npc), nil)
	ns.StartDialog(ns.toObj(npc), ns.toObj(uHost))

	// 4. script_ns_hooks.go (OnChat with both non-nil and nil args)
	tm := s.Teams.Create(1)
	var chatSeen []string
	ns.OnChat(func(t ns4.Team, p ns4.Player, obj ns4.Obj, msg string) string {
		if t != nil && p != nil && obj != nil {
			chatSeen = append(chatSeen, "full:"+msg)
		} else {
			chatSeen = append(chatSeen, "nil:"+msg)
		}
		return msg + "!"
	})
	if got := s.CallOnChat(tm, pHost, uHost, "hello"); got != "hello!" {
		t.Fatalf("CallOnChat(full) = %q", got)
	}
	if got := s.CallOnChat(nil, nil, nil, "anon"); got != "anon!" {
		t.Fatalf("CallOnChat(nil) = %q", got)
	}
	if len(chatSeen) != 2 {
		t.Fatalf("chatSeen = %v", chatSeen)
	}

	// 5. script_ns_team.go
	teams := ns.Teams()
	if len(teams) == 0 {
		t.Fatalf("ns.Teams() empty")
	}
	nsTm := teams[0]
	_ = nsTm.Name()
	_ = nsTm.Color()
	asObjectS(uHost).SetTeam(tm)
	p2, _ := setupDiffPlayerWithUnit(t, s, 2, "OtherPlr", player.Wizard, types.Ptf(140, 100))
	_ = p2
	plList := nsTm.Players()
	if len(plList) != 1 || plList[0].Name() != pHost.Name() {
		t.Fatalf("nsTeam.Players() = %v", plList)
	}
	nsTm.ChangeScore(5)
	if got := nsTm.GetScore(); got != 5 {
		t.Fatalf("nsTeam.GetScore() = %d, want 5", got)
	}

	// 6. script_ns_store.go
	stSess := ns.Store(ns4.Session{Name: "sess1"})
	stPers := ns.Store(ns4.Persistent{Name: "pers1"})
	stDef := ns.Store(nil)
	var outVal string
	if err := stSess.Get("missing", &outVal); err == nil {
		t.Fatalf("expected error on missing key")
	}
	if err := stSess.Set("bad", make(chan int)); err == nil {
		t.Fatalf("expected marshal error")
	}
	if err := stSess.Set("k1", "v1"); err != nil {
		t.Fatalf("Set(k1): %v", err)
	}
	if err := stSess.Get("k1", &outVal); err != nil || outVal != "v1" {
		t.Fatalf("Get(k1) = (%q, %v)", outVal, err)
	}
	_ = stPers.Set("p1", 123)
	_ = stDef.Set("d1", true)

	errSt := ns.toStorage(errServerStorage{})
	if err := errSt.Get("x", &outVal); err == nil {
		t.Fatalf("expected storage error")
	}

	nsPl := ns.HostPlayer()
	_ = nsPl.Store(ns4.Session{Name: "ps1"}).Set("a", 1)
	_ = nsPl.Store(ns4.Persistent{Name: "pp1"}).Set("b", 2)
	_ = nsPl.Store(nil).Set("c", 3)

	// 7. script_ns_quest.go
	expectPanic(t, "GetQuestStatus", func() { ns.GetQuestStatus("q") })
	expectPanic(t, "GetQuestStatusFloat", func() { ns.GetQuestStatusFloat("q") })
	expectPanic(t, "SetQuestStatus", func() { ns.SetQuestStatus(1, "q") })
	expectPanic(t, "SetQuestStatusFloat", func() { ns.SetQuestStatusFloat(1, "q") })
	expectPanic(t, "ResetQuestStatus", func() { ns.ResetQuestStatus("q") })
	expectPanic(t, "JournalEdit", func() { ns.JournalEdit(nil, "m", 0) })
	expectPanic(t, "JournalDelete", func() { ns.JournalDelete(nil, "m") })
	expectPanic(t, "JournalEntryStr", func() { ns.JournalEntryStr(nil, "m", 0) })
	expectPanic(t, "JournalEditStr", func() { ns.JournalEditStr(nil, "m", 0) })
	expectPanic(t, "JournalDeleteStr", func() { ns.JournalDeleteStr(nil, "m") })

	ns.JournalEntry(nil, "TestQuestMsg", 1)
	ns.JournalEntry(ns.toObj(uHost), "TestQuestMsg", 0x1)
	ns.JournalEntry(ns.toObj(uHost), "TestQuestMsg", 0)

	// 8. script_ns_unknown.go
	_ = ns.Unused5e("unknown_str")
	ns.Unused74(1, 2)
	expectPanic(t, "Unknownb8", func() { ns.Unknownb8(1) })
	expectPanic(t, "Unknownb9", func() { ns.Unknownb9(1) })
	ns.Unknownc4()
}

func TestDifferentialScriptNSPlayerAndWalls(t *testing.T) {
	env := setupDiffSpellEnv(t, "", "")
	s := env.s
	noxflags.SetGame(noxflags.GameHost)
	env.c.r.SetPixBuffer(noximage.NewImage16(image.Rect(0, 0, 640, 480)))
	s.MapGroups.Init()
	origGuiCon := guiCon
	origEnd := dword_587000_311372
	origEndMask := dword_5d4594_2516476
	origClosing := nox_xxx_serverIsClosing_825764
	origDisableDraw := legacy.Get_nox_gameDisableMapDraw_5d4594_2650672()
	orig2386828 := memmap.Uint32(0x5D4594, 2386828)
	orig2386832 := memmap.Uint32(0x5D4594, 2386832)
	t.Cleanup(func() {
		s.MapGroups.Free()
		guiCon = origGuiCon
		dword_587000_311372 = origEnd
		dword_5d4594_2516476 = origEndMask
		nox_xxx_serverIsClosing_825764 = origClosing
		legacy.Set_nox_gameDisableMapDraw_5d4594_2650672(origDisableDraw)
		*memmap.PtrUint32(0x5D4594, 2386828) = orig2386828
		*memmap.PtrUint32(0x5D4594, 2386832) = orig2386832
	})
	guiCon.root = env.c.GUI.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
	guiCon.input = env.c.GUI.NewWindowRaw(guiCon.root, 0, 0, 0, 100, 20, nil)
	guiCon.scrollbox = env.c.GUI.NewWindowRaw(guiCon.root, 0, 0, 0, 100, 80, nil)

	ns := s.noxScriptP()

	// 1. script_ns_player.go
	if ns.toPlayer(nil) != nil || ns.asPlayer(nil) != nil {
		t.Fatalf("nil player conversion failed")
	}
	pHost, uHost := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "PlrHost", player.Warrior, types.Ptf(100, 100))
	s.Players.SetHost(pHost, uHost)
	if ns.asPlayer(ns.HostPlayer()) != pHost {
		t.Fatalf("asPlayer(HostPlayer) mismatch")
	}
	if ns.GetHost() == nil || len(ns.Players()) != 1 {
		t.Fatalf("GetHost / Players mismatch")
	}

	// GetCharacterData 0..6 including IsFemale true & false.
	hostInfo := legacy.Nox_xxx_getHostInfoPtr_431770()
	var origFemale byte
	if hostInfo.IsFemale() {
		origFemale = 1
	}
	t.Cleanup(func() { hostInfo.SetIsFemale(origFemale) })
	hostInfo.SetIsFemale(1)
	for f := 0; f <= 6; f++ {
		_ = ns.GetCharacterData(f)
	}
	if ns.GetCharacterData(5) != 1 {
		t.Fatalf("GetCharacterData(5) when female = %d, want 1", ns.GetCharacterData(5))
	}
	hostInfo.SetIsFemale(0)
	if ns.GetCharacterData(5) != 0 {
		t.Fatalf("GetCharacterData(5) when male = %d, want 0", ns.GetCharacterData(5))
	}

	// Print / PrintStr / PrintToAll / PrintStrToAll with nil caller, non-player caller, player caller.
	diffSetNoxScriptCallerTrigger(s, nil, nil)
	ns.Print("msg_nil")
	ns.PrintStr("str_nil")

	nonPlr := diffNewServerObj(s)
	nonPlr.ObjClass = object.ClassSimple
	diffSetNoxScriptCallerTrigger(s, nonPlr, nil)
	ns.Print("msg_nonplr")
	ns.PrintStr("str_nonplr")

	diffSetNoxScriptCallerTrigger(s, uHost, nil)
	ns.Print("msg_plr")
	ns.PrintStr("str_plr")
	ns.PrintToAll("msg_all")
	ns.PrintStrToAll("str_all")

	// Blind / UnBlind / WideScreen / ImmediateBlind / EndGame / StartupScreen / DeathScreen.
	ns.Blind()
	ns.UnBlind()
	ns.WideScreen(true)
	ns.WideScreen(false)
	ns.ImmediateBlind()
	noxflags.UnsetGame(noxflags.GameModeQuest)
	ns.EndGame(player.Warrior)
	legacy.Set_nox_gameDisableMapDraw_5d4594_2650672(1)
	ns.StartupScreen(2)
	ns.DeathScreen(3)

	expectPanic(t, "IsTalking", func() { ns.IsTalking() })
	expectPanic(t, "IsTrading", func() { ns.IsTrading() })
	expectPanic(t, "SetHalberd", func() { ns.SetHalberd(1) })

	// Player hooks: OnPlayerJoin, OnPlayerLeave, OnPlayerDeath.
	var joined, left, died int
	ns.OnPlayerJoin(func(p ns4.Player) bool { joined++; return true })
	ns.OnPlayerLeave(func(p ns4.Player) { left++ })
	ns.OnPlayerDeath(func(p ns4.Player, killer ns4.Obj) { died++ })
	_ = s.CallOnPlayerJoin(pHost)
	s.CallOnPlayerLeave(pHost)
	s.CallOnPlayerDeath(pHost, nonPlr)
	if joined != 1 || left != 1 || died != 1 {
		t.Fatalf("player hooks counts = (%d, %d, %d)", joined, left, died)
	}

	// nsPlayer methods with unit and without unit.
	plNoUnit := s.Players.ResetInd(3)
	plNoUnit.Active = 1
	plNoUnit.SetName("NoUnit")
	nsPlNil := ns.toPlayer(plNoUnit)
	if nsPlNil.Unit() != nil || nsPlNil.Team() != nil || nsPlNil.HasTeam(nil) {
		t.Fatalf("nsPlayer without unit should return nil/false")
	}
	nsPlNil.ChangeScore(10)
	nsPlNil.Print("x")
	nsPlNil.PrintStr("x")

	tm := s.Teams.Create(1)
	asObjectS(uHost).SetTeam(tm)
	nsPl := ns.HostPlayer()
	nsPl.(nsPlayer).SetCameraTarget(ns.toObj(nonPlr))
	if nsPl.(nsPlayer).CameraTarget() == nil {
		t.Fatalf("CameraTarget nil after SetCameraTarget")
	}
	_ = nsPl.Name()
	_ = nsPl.Pos()
	_ = nsPl.CursorPos()
	if nsPl.Unit() == nil || nsPl.Team() == nil || !nsPl.HasTeam(nsTeam{s, tm}) {
		t.Fatalf("nsPlayer unit/team mismatch")
	}
	nsPl.ChangeScore(7)
	if nsPl.GetScore() != 7 {
		t.Fatalf("GetScore() = %d, want 7", nsPl.GetScore())
	}
	nsPl.Print("hello_id")
	nsPl.PrintStr("hello_str")
	nsPl.Blind(true)
	nsPl.Blind(false)

	// 2. script_ns_walls.go
	ns.NoWallSound(true)
	if !s.Walls.NoWallSounds {
		t.Fatalf("NoWallSound(true) did not set flag")
	}
	ns.NoWallSound(false)

	if ns.WallByHandle(nil) != nil || ns.Wall(5, 5) != nil {
		t.Fatalf("missing wall should be nil")
	}
	// Register a breakable/secret wall def so Toggle() and Destroy() work cleanly.
	wdef := diffRegisterWallDef(t, s, "DiffScriptWall", 0xFFFFFFFF)
	wl1 := s.Walls.CreateAtGrid(image.Pt(10, 10))
	wl2 := s.Walls.CreateAtGrid(image.Pt(12, 10))
	if wl1 == nil || wl2 == nil {
		t.Fatalf("CreateAtGrid failed")
	}
	wl1.Tile1 = byte(wdef)
	wl2.Tile1 = byte(wdef)
	wl1.Flags4 = wall.FlagSecret | wall.FlagBreakable
	wl2.Flags4 = wall.FlagSecret | wall.FlagBreakable
	sd1, freeSD1 := alloc.New(server.SecretWallData{})
	t.Cleanup(freeSD1)
	sd2, freeSD2 := alloc.New(server.SecretWallData{})
	t.Cleanup(freeSD2)
	wl1.Data = unsafe.Pointer(sd1)
	wl2.Data = unsafe.Pointer(sd2)

	h1 := stubWallHandle((10 << 16) | 10)
	if ns.WallByHandle(h1) == nil || ns.Wall(10, 10) == nil {
		t.Fatalf("WallByHandle / Wall failed")
	}

	// WallGroupByHandle (nil, missing, wrong type MapGroupWalls, matching type MapGroupObjects) & WallGroup.
	if ns.WallGroupByHandle(nil) != nil || ns.WallGroupByHandle(stubWallGroupHandle(999)) != nil {
		t.Fatalf("missing WallGroupByHandle should be nil")
	}
	if ns.WallGroup("NoSuchWG") != nil {
		t.Fatalf("missing WallGroup should be nil")
	}
	s.MapGroups.MapLoadAddGroup57C0C0("WG_Walls", 21, byte(server.MapGroupWalls))
	s.MapGroups.Sub57C130([]uint32{10, 10}, 21)
	s.MapGroups.Sub57C130([]uint32{12, 10}, 21)
	// Note: WallGroupByHandle checks MapGroupType(g) == MapGroupObjects!
	if ns.WallGroupByHandle(stubWallGroupHandle(21)) != nil {
		t.Fatalf("WallGroupByHandle(MapGroupWalls) expected nil per implementation")
	}
	s.MapGroups.MapLoadAddGroup57C0C0("WG_AsObjs", 22, byte(server.MapGroupObjects))
	if ns.WallGroupByHandle(stubWallGroupHandle(22)) == nil {
		t.Fatalf("WallGroupByHandle(MapGroupObjects) expected non-nil")
	}

	wg := ns.WallGroup("WG_Walls")
	if wg == nil || wg.ScriptID() != 21 || wg.WallGroupScriptID() != 21 || wg.Name() != "WG_Walls" {
		t.Fatalf("WallGroup accessors mismatch: %v", wg)
	}
	wg.Enable(false)
	if !wg.Toggle() {
		t.Fatalf("WallGroup.Toggle() expected true")
	}
	wg.Enable(true)
	wg.Destroy()

	// Recreate walls for FindWalls tests (raw, InRectf, InCirclef, wallAND false, iter stop, iter nil).
	wl3 := s.Walls.CreateAtGrid(image.Pt(14, 10))
	wl4 := s.Walls.CreateAtGrid(image.Pt(16, 10))
	if wl3 == nil || wl4 == nil {
		t.Fatalf("CreateAtGrid failed for FindWalls")
	}
	if cnt := ns.FindWalls(nil); cnt < 2 {
		t.Fatalf("FindWalls(raw, nil iter) = %d, want >= 2", cnt)
	}
	if cnt := ns.FindWalls(func(it ns4.WallObj) bool { return false }); cnt != 1 {
		t.Fatalf("FindWalls(stop at 1) = %d, want 1", cnt)
	}
	if cnt := ns.FindWalls(nil, stubWallCond(false)); cnt != 0 {
		t.Fatalf("FindWalls(false cond) = %d, want 0", cnt)
	}
	p3 := wl3.Pos()
	if cnt := ns.FindWalls(nil, ns4.InRectf{Min: p3.Sub(types.Ptf(50, 50)), Max: p3.Add(types.Ptf(50, 50))}); cnt < 1 {
		t.Fatalf("FindWalls(InRectf) = %d", cnt)
	}
	if cnt := ns.FindWalls(nil, ns4.InCirclef{Center: p3, R: 100}); cnt < 1 {
		t.Fatalf("FindWalls(InCirclef) = %d", cnt)
	}
}
