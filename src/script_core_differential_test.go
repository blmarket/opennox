package opennox

import (
	"context"
	"encoding/binary"
	"errors"
	"image"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/script"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
	"github.com/opennox/opennox/v1/internal/timers"
)

func diffSetObjID(t *testing.T, obj *server.Object, id string) {
	t.Helper()
	p, free := alloc.CString(id)
	t.Cleanup(free)
	obj.IDPtr = unsafe.Pointer(p)
}

func diffSetNoxScriptCallerTrigger(s *Server, caller, trigger *server.Object) {
	idx := s.noxScript.AsFuncIndex("diff_noop", func() {})
	_ = s.noxScript.CallByIndex(idx, caller, trigger)
}

func expectPanic(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("%s: expected panic, got none", name)
		}
	}()
	fn()
}

type diffMockVM struct {
	execVal    reflect.Value
	execErr    error
	execCalls  []string
	events     []script.EventType
	panicEvent bool
	closed     bool
}

func (m *diffMockVM) Exec(s string) (reflect.Value, error) {
	m.execCalls = append(m.execCalls, s)
	return m.execVal, m.execErr
}

func (m *diffMockVM) ExecFile(path string) error { return nil }
func (m *diffMockVM) OnEvent(typ script.EventType) {
	m.events = append(m.events, typ)
	if m.panicEvent {
		panic("mock vm event panic")
	}
}
func (m *diffMockVM) OnFrame() {}
func (m *diffMockVM) GetSymbol(name string, typ reflect.Type) (reflect.Value, bool, error) {
	return reflect.Value{}, false, nil
}
func (m *diffMockVM) Close() error {
	m.closed = true
	return nil
}

func TestDifferentialScriptVMsAndAPIs(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	s.Players.ResetAll()
	t.Cleanup(func() {
		s.VMsShutdown()
		s.Players.ResetAll()
	})

	con, pr := newDiffConsole(s.Strings())
	ctx := console.WithCheats(console.AsServer(context.Background()))

	// Find lua console command registered by script.go init().
	var luaCmd *console.Command
	for _, cmd := range noxConsole.Commands() {
		if cmd.Token == "lua" {
			luaCmd = cmd
			break
		}
	}
	if luaCmd == nil {
		t.Fatalf("lua console command not registered")
	}

	// 1. Empty tokens -> false.
	if luaCmd.Func(ctx, con, nil) {
		t.Fatalf("lua with empty tokens = true, want false")
	}
	// 2. VM not running -> prints error and returns true.
	s.VMs.VMByName = map[string]script.VM{}
	if !luaCmd.Func(ctx, con, []string{"1+1"}) || !strings.Contains(pr.joined(), "is not running") {
		t.Fatalf("lua with nil vm failed: %q", pr.joined())
	}

	// 3. VM running: error return, value return, invalid-kind return.
	mock := &diffMockVM{execErr: errors.New("boom")}
	s.VMs.VMByName["lua"] = mock
	pr.clear()
	if !luaCmd.Func(ctx, con, []string{"bad()"}) || !strings.Contains(pr.joined(), "boom") {
		t.Fatalf("lua bad() failed: %q", pr.joined())
	}
	mock.execErr = nil
	mock.execVal = reflect.ValueOf(123)
	pr.clear()
	if !luaCmd.Func(ctx, con, []string{"ok()"}) || !strings.Contains(pr.joined(), "123") {
		t.Fatalf("lua ok() failed: %q", pr.joined())
	}
	mock.execVal = reflect.Value{}
	pr.clear()
	if !luaCmd.Func(ctx, con, []string{"void()"}) {
		t.Fatalf("void exec returned false")
	}

	// 4. registerScriptAPIs: whitespace body, nil VM, exec ok, exec error.
	s.registerScriptAPIs("/diffscriptapi")
	const testTok = "diff-script-api-tok"
	apiTokens[testTok] = struct{}{}
	t.Cleanup(func() { delete(apiTokens, testTok) })
	donePump := make(chan struct{})
	go func() {
		for {
			select {
			case <-donePump:
				return
			default:
				s.RunLoopHooks()
			}
		}
	}()
	t.Cleanup(func() { close(donePump) })
	runReq := func(body string) {
		req := httptest.NewRequest(http.MethodPost, "/diffscriptapi/lua", strings.NewReader(body))
		req.Header.Set("X-Token", testTok)
		rec := httptest.NewRecorder()
		s.HTTP().ServeHTTP(rec, req)
		// Synchronize so any QueueInLoop callback finishes before we mutate VMs.
		done := make(chan struct{})
		s.QueueInLoop(context.Background(), func() { close(done) })
		<-done
	}
	runReq("   \t\n ")
	s.VMs.VMByName["lua"] = nil
	runReq("x = 1")
	mock.execErr = nil
	s.VMs.VMByName["lua"] = mock
	runReq("x = 2")
	mock.execErr = errors.New("api fail")
	runReq("x = 3")

	// 5. vmsMaybeInitMap + vmsInitMap: no scripts, valid lua map script, syntax-error lua map script.
	tmpDir := t.TempDir()
	datapath.SetData(tmpDir)
	saveMemmapBytes(t, 0x5D4594, 2598188, 64)

	// Map with no scripts (lua still loads default runtime).
	s.nox_xxx_gameSetMapPath_409D70("noscripts.map")
	s.VMs.Curmap = ""
	s.vmsMaybeInitMap()
	if s.VMs.Curmap != "noscripts.map" {
		t.Fatalf("expected Curmap=noscripts.map, got %q", s.VMs.Curmap)
	}
	// Second call with same map returns immediately.
	s.vmsMaybeInitMap()

	// Map with valid lua script.
	luaPath := filepath.Join(tmpDir, "maps", "withlua", "withlua.lua")
	diffWriteFile(t, luaPath, []byte("x = 42\n"))
	s.nox_xxx_gameSetMapPath_409D70("withlua.map")
	s.vmsMaybeInitMap()
	if len(s.VMs.VMs) == 0 || s.VMs.VMByName["lua"] == nil {
		t.Fatalf("expected lua VM loaded for withlua.map")
	}

	// Map with invalid lua AND invalid go script (triggers error branch + len(VMs)==0 branch in vmsInitMap).
	badLuaPath := filepath.Join(tmpDir, "maps", "badlua", "badlua.lua")
	diffWriteFile(t, badLuaPath, []byte("function ??? invalid syntax"))
	badGoPath := filepath.Join(tmpDir, "maps", "badlua", "badlua.go")
	diffWriteFile(t, badGoPath, []byte("package ??? invalid syntax"))
	s.nox_xxx_gameSetMapPath_409D70("badlua.map")
	s.vmsMaybeInitMap()
	if len(s.VMs.VMs) != 0 {
		t.Fatalf("expected 0 VMs for badlua.map, got %d", len(s.VMs.VMs))
	}

	// 6. scriptOnEvent: MapInitialize, MapEntry (with player join legacy), MapExit (with player leave legacy), and panic recovery in VM.OnEvent.
	s.VMsShutdown()
	panicVM := &diffMockVM{panicEvent: true}
	s.VMs.VMs = []script.VM{panicVM}
	s.VMs.Curmap = "badlua.map"

	p1, _ := setupDiffPlayerWithUnit(t, s, 0, "EvtPlr", player.Warrior, types.Ptf(100, 100))
	var joined, left []string
	s.OnPlayerJoinLegacy(func(p script.Player) { joined = append(joined, p.Name()) })
	s.OnPlayerLeaveLegacy(func(p script.Player) { left = append(left, p.Name()) })

	s.scriptOnEvent(script.EventMapInitialize)
	s.scriptOnEvent(script.EventMapEntry)
	s.scriptOnEvent(script.EventMapExit)
	if len(joined) == 0 || joined[0] != p1.Name() {
		t.Fatalf("expected OnPlayerJoinLegacy for %q, got %v", p1.Name(), joined)
	}
	if len(left) == 0 || left[0] != p1.Name() {
		t.Fatalf("expected OnPlayerLeaveLegacy for %q, got %v", p1.Name(), left)
	}
	if len(panicVM.events) != 3 {
		t.Fatalf("expected 3 events delivered to VM despite panic, got %d", len(panicVM.events))
	}
	_ = slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestDifferentialScriptCgoAndCompat(t *testing.T) {
	env := setupDiffSpellEnv(t, "", "")
	s := env.s
	noxflags.SetGame(noxflags.GameHost)
	env.c.r.SetPixBuffer(noximage.NewImage16(image.Rect(0, 0, 640, 480)))
	origGuiCon := guiCon
	t.Cleanup(func() { guiCon = origGuiCon })
	guiCon.root = env.c.GUI.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
	guiCon.input = env.c.GUI.NewWindowRaw(guiCon.root, 0, 0, 0, 100, 20, nil)
	guiCon.scrollbox = env.c.GUI.NewWindowRaw(guiCon.root, 0, 0, 0, 100, 80, nil)
	s.MapGroups.Init()
	t.Cleanup(func() {
		s.MapGroups.Free()
		s.WPs.Sub_579A30()
	})

	// 1. script_cgo.go: Nox_script_event_playerLeave & scriptCallByEvent for every case.
	pl, uPl := setupDiffPlayerWithUnit(t, s, 0, "LeavePlr", player.Warrior, types.Ptf(100, 100))
	s.Players.SetHost(pl, uPl)
	leaveNew, leaveLegacy := 0, 0
	s.OnPlayerLeave(func(p *server.Player) { leaveNew++ })
	s.OnPlayerLeaveLegacy(func(p script.Player) { leaveLegacy++ })
	s.Nox_script_event_playerLeave(pl)
	if leaveNew != 1 || leaveLegacy != 1 {
		t.Fatalf("Nox_script_event_playerLeave counts = (%d, %d), want (1, 1)", leaveNew, leaveLegacy)
	}

	a1 := diffNewServerObj(s)
	a2 := diffNewServerObj(s)
	var trigAct, trigDeact, monDone, monAtk, monSee, monLost, monIdle, monDead int
	sc2 := scrObject{asObjectS(a2)}
	sc2.OnTriggerActivate(func(u script.Object) { trigAct++ })
	sc2.OnTriggerDeactivate(func() { trigDeact++ })
	sc2.OnUnitDone(func() { monDone++ })
	sc2.OnUnitAttack(func(targ script.Unit) { monAtk++ })
	sc2.OnUnitSeeEnemy(func(targ script.Unit) { monSee++ })
	sc2.OnUnitLostEnemy(func(targ script.Unit) { monLost++ })
	sc2.OnUnitIdle(func() { monIdle++ })
	sc2.OnUnitDeath(func() { monDead++ })

	for _, ev := range []server.ScriptEventType{
		server.NoxEventCollide,
		server.NoxEventMonsterCollide,
		server.NoxEventMonsterHearEnemy,
		server.NoxEventMonsterIsHit,
		server.NoxEventTriggerActivated,
		server.NoxEventTriggerDeactivated,
		server.NoxEventMonsterDone,
		server.NoxEventMonsterFightStart,
		server.NoxEventMonsterSeeEnemy,
		server.NoxEventMonsterLostEnemy,
		server.NoxEventPolygonPlayerEnter,
		server.NoxEventPolygonEnterYYY,
		server.NoxEventMonsterIdle,
		server.NoxEventMonsterDead,
	} {
		s.noxScript.scriptCallByEvent(ev, a1, a2)
	}
	if trigAct != 1 || trigDeact != 1 || monDone != 1 || monAtk != 1 || monSee != 1 || monLost != 1 || monIdle != 1 || monDead != 1 {
		t.Fatalf("scriptCallByEvent callback counts mismatch: %d %d %d %d %d %d %d %d",
			trigAct, trigDeact, monDone, monAtk, monSee, monLost, monIdle, monDead)
	}

	// 2. script_compat.go: scrPlayer, scrObject, noxScriptImpl, noxScriptObjType, scriptConsole, scriptGlobalPrint.
	sp := scrPlayer{pl}
	sp.SetPos(types.Ptf(150, 160))
	if !sp.IsHost() {
		t.Fatalf("scrPlayer.IsHost = false, want true")
	}
	sp.Print("hello player")
	sp.Blind(true)
	sp.Blind(false)
	sp.Cinema(true)
	sp.Cinema(false)
	if sp.Unit() == nil || sp.GetObject() == nil {
		t.Fatalf("scrPlayer Unit/GetObject should be non-nil")
	}
	plNoUnit := s.Players.ResetInd(2)
	plNoUnit.Active = 1
	spNil := scrPlayer{plNoUnit}
	if spNil.Unit() != nil || spNil.GetObject() != nil {
		t.Fatalf("scrPlayer with nil unit should return nil")
	}

	// scrObject methods
	nilObj := scrObject{nil}
	if nilObj.GetObject() != nil || nilObj.Owner() != nil || nilObj.CanSee(sc2) {
		t.Fatalf("nil scrObject invariants failed")
	}
	if sc2.GetObject() == nil {
		t.Fatalf("non-nil scrObject.GetObject returned nil")
	}
	sc2.LookAngle(45)
	if sc2.Owner() != nil {
		t.Fatalf("expected nil owner initially")
	}
	sc1 := scrObject{asObjectS(a1)}
	sc2.SetOwner(sc1)
	if sc2.Owner() == nil {
		t.Fatalf("expected non-nil owner after SetOwner")
	}
	sc2.SetOwner(nil)
	if sc2.Owner() != nil {
		t.Fatalf("expected nil owner after SetOwner(nil)")
	}
	if sc2.CanSee(nil) {
		t.Fatalf("CanSee(nil) = true, want false")
	}
	_ = sc2.CanSee(sc1)
	expectPanic(t, "scrObject.Guard", func() { sc2.Guard() })
	expectPanic(t, "scrObject.Destroy", func() { sc2.Destroy() })
	expectPanic(t, "scrObject.Say", func() { sc2.Say("hi", script.Frames(1)) })
	expectPanic(t, "scrObject.Mute", func() { sc2.Mute() })
	sc2.Follow(sc1)
	sc2.Flee(sc1, script.Frames(5))
	sc2.Attack(sc1)

	// noxScriptImpl methods
	impl := noxScriptImpl{s}
	s.SetTickRate(30)
	s.SetFrame(90)
	if impl.Frame() != 90 {
		t.Fatalf("impl.Frame() = %d, want 90", impl.Frame())
	}
	if impl.Time() != 3*time.Second {
		t.Fatalf("impl.Time() = %v, want 3s", impl.Time())
	}
	impl.BlindPlayers(true)
	impl.BlindPlayers(false)
	impl.CinemaPlayers(false)
	if len(impl.Players()) < 1 {
		t.Fatalf("impl.Players() empty")
	}
	if impl.HostPlayer() == nil {
		t.Fatalf("impl.HostPlayer() nil")
	}
	impl.OnPlayerJoin(func(p script.Player) {})
	impl.OnPlayerLeave(func(p script.Player) {})

	// ObjectTypeByID + CreateObject
	if impl.ObjectTypeByID("NoSuchTypeXYZ") != nil {
		t.Fatalf("expected nil for missing type")
	}
	if err := s.Types.ReadObjectType(&things.Thing{Name: "CompatBox"}); err != nil {
		t.Fatalf("ReadObjectType: %v", err)
	}
	tp := impl.ObjectTypeByID("CompatBox")
	if tp == nil {
		t.Fatalf("ObjectTypeByID(CompatBox) nil")
	}
	created := tp.CreateObject(types.Ptf(200, 200))
	if created == nil {
		t.Fatalf("CreateObject returned nil")
	}

	// ObjectByID: missing, non-unit, unit
	if impl.ObjectByID("missing_obj") != nil {
		t.Fatalf("ObjectByID(missing) != nil")
	}
	boxObj := diffNewServerObj(s)
	diffSetObjID(t, boxObj, "compat_box_id")
	boxObj.ObjClass = object.ClassSimple
	s.CreateObjectAt(boxObj, nil, types.Ptf(210, 210))
	s.AttachPending()
	if impl.ObjectByID("compat_box_id") == nil {
		t.Fatalf("ObjectByID(compat_box_id) nil")
	}
	diffRegisterMonsterType(t, s, "CompatMon")
	unitObj := s.NewObjectByTypeID("CompatMon")
	diffSetObjID(t, unitObj, "compat_unit_id")
	s.CreateObjectAt(unitObj, nil, types.Ptf(220, 220))
	s.AttachPending()
	if impl.ObjectByID("compat_unit_id") == nil {
		t.Fatalf("ObjectByID(compat_unit_id) nil")
	}

	// ObjectGroupByID, WaypointByID, WaypointGroupByID
	if impl.ObjectGroupByID("no_og") != nil {
		t.Fatalf("expected nil ObjectGroup")
	}
	boxObj.ScriptIDVal = 701
	s.MapGroups.MapLoadAddGroup57C0C0("CompatOG", 1, byte(server.MapGroupObjects))
	s.MapGroups.Sub57C130([]uint32{701}, 1)
	if impl.ObjectGroupByID("CompatOG") == nil {
		t.Fatalf("expected CompatOG")
	}

	if impl.WaypointByID("no_wp") != nil {
		t.Fatalf("expected nil Waypoint")
	}
	wp := s.NoxScript().NewWaypoint("CompatWP", types.Ptf(300, 300))
	if impl.WaypointByID("CompatWP") == nil {
		t.Fatalf("expected CompatWP")
	}
	if impl.WaypointGroupByID("no_wpg") != nil {
		t.Fatalf("expected nil WaypointGroup")
	}
	s.MapGroups.MapLoadAddGroup57C0C0("CompatWPG", 2, byte(server.MapGroupWaypoints))
	s.MapGroups.Sub57C130([]uint32{uint32(wp.ScriptID())}, 2)
	if impl.WaypointGroupByID("CompatWPG") == nil {
		t.Fatalf("expected CompatWPG")
	}

	// WallAt, WallNear, WallAtGrid, WallGroupByID
	if impl.WallAt(types.Ptf(500, 500)) != nil || impl.WallNear(types.Ptf(500, 500)) != nil || impl.WallAtGrid(image.Pt(25, 25)) != nil {
		t.Fatalf("expected nil walls on empty grid")
	}
	wl := s.Walls.CreateAtGrid(image.Pt(10, 10))
	if wl == nil {
		t.Fatalf("CreateAtGrid failed")
	}
	if impl.WallAtGrid(image.Pt(10, 10)) == nil || impl.WallAt(wl.Pos()) == nil || impl.WallNear(wl.Pos()) == nil {
		t.Fatalf("expected wall lookups to succeed")
	}
	_ = impl.WallGroupByID("no_wg")

	// Console, AudioEffect, Global
	impl.Console(true).Print("err msg")
	impl.Console(false).Print("warn msg")
	impl.AudioEffect("TestSound", sc1)
	impl.Global().Print("global msg")
}

func TestDifferentialNoxScriptAndBuiltins(t *testing.T) {
	env := setupDiffSpellEnv(t, "", "")
	s := env.s
	noxflags.SetGame(noxflags.GameHost)
	env.c.r.SetPixBuffer(noximage.NewImage16(image.Rect(0, 0, 640, 480)))
	origGuiCon := guiCon
	t.Cleanup(func() { guiCon = origGuiCon })
	guiCon.root = env.c.GUI.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
	guiCon.input = env.c.GUI.NewWindowRaw(guiCon.root, 0, 0, 0, 100, 20, nil)
	guiCon.scrollbox = env.c.GUI.NewWindowRaw(guiCon.root, 0, 0, 0, 100, 80, nil)
	s.MapGroups.Init()
	s.Activators.CancelAll()
	t.Cleanup(func() {
		s.MapGroups.Free()
		s.Activators.CancelAll()
	})

	origTele := nox_script_objTelekinesisHand
	origRem := nox_script_objCinemaRemove
	origImag := nox_xxx_imagCasterUnit_1569664
	origEnd := dword_587000_311372
	origEndMask := dword_5d4594_2516476
	origClosing := nox_xxx_serverIsClosing_825764
	origMover := legacy.Get_dword_5d4594_2386836()
	orig2386844 := memmap.Uint32(0x5D4594, 2386844)
	orig2386828 := memmap.Uint32(0x5D4594, 2386828)
	origDisableDraw := legacy.Get_nox_gameDisableMapDraw_5d4594_2650672()
	t.Cleanup(func() {
		nox_script_objTelekinesisHand = origTele
		nox_script_objCinemaRemove = origRem
		nox_xxx_imagCasterUnit_1569664 = origImag
		dword_587000_311372 = origEnd
		dword_5d4594_2516476 = origEndMask
		nox_xxx_serverIsClosing_825764 = origClosing
		legacy.Set_dword_5d4594_2386836(origMover)
		*memmap.PtrUint32(0x5D4594, 2386844) = orig2386844
		*memmap.PtrUint32(0x5D4594, 2386828) = orig2386828
		legacy.Set_nox_gameDisableMapDraw_5d4594_2650672(origDisableDraw)
	})

	// 1. scriptsReset & Reset & nox_xxx_scriptRunFirst_507290.
	legacy.Set_dword_5d4594_2386836(0)
	if err := s.Types.ReadObjectType(&things.Thing{Name: "Mover"}); err != nil {
		t.Fatalf("ReadObjectType Mover: %v", err)
	}
	s.scriptsReset()
	if legacy.Get_dword_5d4594_2386836() == 0 {
		t.Fatalf("scriptsReset should cache Mover type index")
	}
	s.noxScript.nox_xxx_scriptRunFirst_507290()

	// 2. ScriptToObject + PopObject + PopObjectNS + PopWallGroupNS + PopObjGroupNS + ActResolveObjs + NoxScript.
	if s.noxScript.NoxScript() == nil {
		t.Fatalf("noxScript.NoxScript() nil")
	}
	// -1 (caller) nil & destroyed & valid; -2 (trigger) nil & destroyed & valid.
	diffSetNoxScriptCallerTrigger(s, nil, nil)
	if s.noxScript.ScriptToObject(-1) != nil || s.noxScript.ScriptToObject(-2) != nil {
		t.Fatalf("nil caller/trigger should return nil")
	}
	caller := diffNewServerObj(s)
	trigger := diffNewServerObj(s)
	caller.ObjFlags = object.FlagDestroyed
	trigger.ObjFlags = object.FlagDestroyed
	diffSetNoxScriptCallerTrigger(s, caller, trigger)
	if s.noxScript.ScriptToObject(-1) != nil || s.noxScript.ScriptToObject(-2) != nil {
		t.Fatalf("destroyed caller/trigger should return nil")
	}
	caller.ObjFlags = 0
	trigger.ObjFlags = 0
	if s.noxScript.ScriptToObject(-1) != caller || s.noxScript.ScriptToObject(-2) != trigger {
		t.Fatalf("valid caller/trigger lookup failed")
	}

	// List obj, sub-item obj, pending obj, and cached obj (via 511C50 after PrepareFoundUnit).
	listObj := diffNewServerObj(s)
	listObj.ScriptIDVal = 8101
	subItem := diffNewServerObj(s)
	subItem.ScriptIDVal = 8102
	s.CreateObjectAt(listObj, nil, types.Ptf(100, 100))
	s.ObjectsAddPending()
	listObj.InvFirstItem = subItem

	pendObj := diffNewServerObj(s)
	pendObj.ScriptIDVal = 8103
	s.CreateObjectAt(pendObj, nil, types.Ptf(110, 110))

	if got := s.noxScript.ScriptToObject(8101); got != listObj {
		t.Fatalf("ScriptToObject(listObj) = %v", got)
	}
	// Second lookup hits legacy.Nox_xxx_script_511C50 cache!
	if got := s.noxScript.ScriptToObject(8101); got != listObj {
		t.Fatalf("ScriptToObject(cached) = %v", got)
	}
	if got := s.noxScript.ScriptToObject(8102); got != subItem {
		t.Fatalf("ScriptToObject(subItem) = %v", got)
	}
	if got := s.noxScript.ScriptToObject(8103); got != pendObj {
		t.Fatalf("ScriptToObject(pendObj) = %v", got)
	}
	if got := s.noxScript.ScriptToObject(999999); got != nil {
		t.Fatalf("ScriptToObject(missing) = %v, want nil", got)
	}

	s.noxScript.PushI32(8101)
	if got := s.noxScript.PopObject(); got != listObj {
		t.Fatalf("PopObject mismatch")
	}
	s.noxScript.PushI32(8101)
	if got := s.noxScript.PopObjectNS(); got == nil {
		t.Fatalf("PopObjectNS nil")
	}

	// PopWallGroupNS and PopObjGroupNS (nil, wrong type, right type).
	s.MapGroups.MapLoadAddGroup57C0C0("WG1", 11, byte(server.MapGroupWalls))
	s.MapGroups.MapLoadAddGroup57C0C0("OG1", 12, byte(server.MapGroupObjects))
	s.noxScript.PushI32(999)
	if s.noxScript.PopWallGroupNS() != nil {
		t.Fatalf("PopWallGroupNS(missing) != nil")
	}
	s.noxScript.PushI32(12)
	if s.noxScript.PopWallGroupNS() != nil {
		t.Fatalf("PopWallGroupNS(wrong type) != nil")
	}
	s.noxScript.PushI32(11)
	if s.noxScript.PopWallGroupNS() == nil {
		t.Fatalf("PopWallGroupNS(valid) == nil")
	}
	s.noxScript.PushI32(999)
	if s.noxScript.PopObjGroupNS() != nil {
		t.Fatalf("PopObjGroupNS(missing) != nil")
	}
	s.noxScript.PushI32(11)
	if s.noxScript.PopObjGroupNS() != nil {
		t.Fatalf("PopObjGroupNS(wrong type) != nil")
	}
	s.noxScript.PushI32(12)
	if s.noxScript.PopObjGroupNS() == nil {
		t.Fatalf("PopObjGroupNS(valid) == nil")
	}

	// ActResolveObjs with a pending activator referencing ScriptID 8101.
	actFile := filepath.Join(t.TempDir(), "act.bin")
	if cf, err := cryptfile.OpenFile(actFile, cryptfile.WriteOnly, -1); err != nil {
		t.Fatalf("cryptfile write: %v", err)
	} else {
		if err := timers.Encode(cf, s.Frame(), []timers.Record{{Frame: s.Frame() + 10, Callback: 1, TriggerID: 8101}}); err != nil {
			t.Fatalf("timers.Encode: %v", err)
		}
		cf.Close()
	}
	if cf, err := cryptfile.OpenFile(actFile, cryptfile.ReadOnly, -1); err != nil {
		t.Fatalf("cryptfile read: %v", err)
	} else {
		if err := s.LoadActivators(cf); err != nil {
			t.Fatalf("LoadActivators: %v", err)
		}
		cf.Close()
	}
	s.noxScript.ActResolveObjs()

	// ScriptCallback.
	cb := &server.ScriptCallback{Func: -1}
	_ = s.noxScript.ScriptCallback(cb, caller, trigger, server.NoxEventCollide)

	// 3. noxScriptEndGame, noxScriptStartupScreen, sub5165D0.
	noxflags.UnsetGame(noxflags.GameModeQuest)
	noxScriptEndGame(2)
	if dword_587000_311372 != 2 || dword_5d4594_2516476&(1<<2) == 0 {
		t.Fatalf("noxScriptEndGame state mismatch")
	}
	// With disableMapDraw==1, FadeInScreen immediately invokes the callback (legacy.Sub_516570()).
	pHost, uHost := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "StartupHost", player.Warrior, types.Ptf(100, 100))
	s.Players.SetHost(pHost, uHost)
	legacy.Set_nox_gameDisableMapDraw_5d4594_2650672(1)
	noxScriptStartupScreen(3)
	if got := memmap.Uint32(0x5D4594, 2386828); got != 2 {
		t.Fatalf("sub5165D0 wrote %d, want 2", got)
	}

	// 4. CinemaPlayers (enable=true, inFade=true re-entry, enable=false).
	nox_script_objTelekinesisHand = 0
	nox_script_objCinemaRemove = nil
	for _, nm := range []string{"TelekinesisHand", "ToxicCloud", "SmallToxicCloud", "Meteor", "SmallFist", "MediumFist", "LargeFist", "Pixie"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: nm}); err != nil {
			t.Fatalf("ReadObjectType(%s): %v", nm, err)
		}
	}
	tkObj := s.NewObjectByTypeID("TelekinesisHand")
	s.CreateObjectAt(tkObj, nil, types.Ptf(120, 120))
	tkObj.ObjFlags &^= object.FlagNoCollide
	cloudObj := s.NewObjectByTypeID("ToxicCloud")
	s.CreateObjectAt(cloudObj, caller, types.Ptf(130, 130))
	s.ObjectsAddPending()
	misObj := diffNewServerObj(s)
	misObj.TypeInd = 1234
	s.Objs.MissileList = misObj

	// First call: enable=true -> fades in, removes missile + owned cloud, sets FlagNoCollide on TelekinesisHand.
	s.CinemaPlayers(true)
	if !tkObj.Flags().Has(object.FlagNoCollide) {
		t.Fatalf("TelekinesisHand should have FlagNoCollide in cinema mode")
	}
	// Second call while already in fade -> hits `if inFade { return }`.
	s.CinemaPlayers(true)
	// Disable cinema -> fades out, clears FlagNoCollide on TelekinesisHand.
	s.CinemaPlayers(false)
	if tkObj.Flags().Has(object.FlagNoCollide) {
		t.Fatalf("TelekinesisHand should clear FlagNoCollide after cinema mode")
	}

	// 5. nox_setImaginaryCaster: missing type -> 0, registered type -> 1.
	if got := s.nox_setImaginaryCaster(); got != 0 {
		t.Fatalf("nox_setImaginaryCaster(missing) = %d, want 0", got)
	}
	if err := s.Types.ReadObjectType(&things.Thing{Name: "ImaginaryCaster"}); err != nil {
		t.Fatalf("ReadObjectType ImaginaryCaster: %v", err)
	}
	if got := s.nox_setImaginaryCaster(); got != 1 || nox_xxx_imagCasterUnit_1569664 == nil {
		t.Fatalf("nox_setImaginaryCaster(present) = %d, caster=%v", got, nox_xxx_imagCasterUnit_1569664)
	}

	// 6. nox_script_readWriteZzz_541670: all error & branch paths.
	cStr := func(str string) *byte {
		b := append([]byte(str), 0)
		return &b[0]
	}
	if nox_script_readWriteZzz_541670(nil, cStr("b"), cStr("c")) != 0 {
		t.Fatalf("nil cpath should return 0")
	}
	if nox_script_readWriteZzz_541670(cStr("a"), nil, cStr("c")) != 0 {
		t.Fatalf("nil cpath2 should return 0")
	}
	if nox_script_readWriteZzz_541670(cStr("a"), cStr("b"), nil) != 0 {
		t.Fatalf("nil cdst should return 0")
	}
	tmp := t.TempDir()
	missing := filepath.Join(tmp, "missing.bin")
	empty1 := filepath.Join(tmp, "empty1.bin")
	empty2 := filepath.Join(tmp, "empty2.bin")
	nonEmpty1 := filepath.Join(tmp, "nonempty1.bin")
	nonEmpty2 := filepath.Join(tmp, "nonempty2.bin")
	dst1 := filepath.Join(tmp, "dst1.bin")
	dst2 := filepath.Join(tmp, "dst2.bin")
	dst3 := filepath.Join(tmp, "dst3.bin")
	diffWriteFile(t, empty1, nil)
	diffWriteFile(t, nonEmpty1, makeMinimalScriptObjData())
	if nox_script_readWriteZzz_541670(cStr(missing), cStr(empty1), cStr(dst1)) != 0 {
		t.Fatalf("missing f1 should return 0")
	}
	if nox_script_readWriteZzz_541670(cStr(empty1), cStr(missing), cStr(dst1)) != 0 {
		t.Fatalf("missing f2 should return 0")
	}
	// f1 empty -> renames f2 to dst1
	if nox_script_readWriteZzz_541670(cStr(empty1), cStr(nonEmpty1), cStr(dst1)) != 1 {
		t.Fatalf("f1 empty merge should return 1")
	}
	// f2 empty -> renames f1 to dst2
	diffWriteFile(t, nonEmpty1, makeMinimalScriptObjData())
	diffWriteFile(t, empty2, nil)
	if nox_script_readWriteZzz_541670(cStr(nonEmpty1), cStr(empty2), cStr(dst2)) != 1 {
		t.Fatalf("f2 empty merge should return 1")
	}
	// both non-empty, dst missing -> OpenFile O_RDWR fails -> returns 0
	diffWriteFile(t, nonEmpty1, makeMinimalScriptObjData())
	diffWriteFile(t, nonEmpty2, makeMinimalScriptObjData())
	if nox_script_readWriteZzz_541670(cStr(nonEmpty1), cStr(nonEmpty2), cStr(filepath.Join(tmp, "nodir", "dst.bin"))) != 0 {
		t.Fatalf("unopenable dst should return 0")
	}
	// both non-empty, dst exists -> runs Nox_script_readWriteWww_5417C0 -> returns 1
	diffWriteFile(t, dst3, nil)
	if nox_script_readWriteZzz_541670(cStr(nonEmpty1), cStr(nonEmpty2), cStr(dst3)) != 1 {
		t.Fatalf("both non-empty merge should return 1")
	}

	// 7. script_noxscript_builtins.go
	for _, bi := range []asm.Builtin{9, 10, 46, 47, 190, 126} {
		if !nox_script_shouldReadMoreXxx(bi) {
			t.Fatalf("shouldReadMore(%d) = false", bi)
		}
	}
	if nox_script_shouldReadMoreXxx(0) {
		t.Fatalf("shouldReadMore(0) = true")
	}
	if !nox_script_shouldReadEvenMoreXxx(asm.BuiltinSetDialog) || nox_script_shouldReadEvenMoreXxx(0) {
		t.Fatalf("shouldReadEvenMore mismatch")
	}

	// Builtin timers & cancel via callBuiltinNative.
	s.SetTickRate(30)
	s.noxScript.PushU32(2) // dt
	s.noxScript.PushU32(1) // fnc
	if err := s.noxScript.callBuiltinNative(asm.BuiltinSecondTimer); err != nil {
		t.Fatalf("BuiltinSecondTimer: %v", err)
	}
	id1 := s.noxScript.PopU32()
	if id1 == 0 {
		t.Fatalf("BuiltinSecondTimer returned 0")
	}

	s.noxScript.PushU32(5) // df
	s.noxScript.PushU32(1) // fnc
	if err := s.noxScript.callBuiltinNative(asm.BuiltinFrameTimer); err != nil {
		t.Fatalf("BuiltinFrameTimer: %v", err)
	}
	_ = s.noxScript.PopU32()

	s.noxScript.PushU32(3)  // dt
	s.noxScript.PushU32(77) // arg
	s.noxScript.PushU32(1)  // fnc
	if err := s.noxScript.callBuiltinNative(asm.BuiltinSecondTimerWithArg); err != nil {
		t.Fatalf("BuiltinSecondTimerWithArg: %v", err)
	}
	_ = s.noxScript.PopU32()

	s.noxScript.PushU32(7)  // df
	s.noxScript.PushU32(88) // arg
	s.noxScript.PushU32(1)  // fnc
	if err := s.noxScript.callBuiltinNative(asm.BuiltinFrameTimerWithArg); err != nil {
		t.Fatalf("BuiltinFrameTimerWithArg: %v", err)
	}
	_ = s.noxScript.PopU32()

	s.noxScript.PushU32(id1)
	if err := s.noxScript.callBuiltinNative(asm.BuiltinCancelTimer); err != nil {
		t.Fatalf("BuiltinCancelTimer: %v", err)
	}
	if !s.noxScript.PopBool() {
		t.Fatalf("BuiltinCancelTimer should return true for valid id")
	}

	// callBuiltinNative: noxscript.CallBuiltin path (BuiltinStopScript -> errStopScript),
	// invalid index path, legacy.CallScriptBuiltin path (BuiltinIsTalking -> returns 0),
	// and non-zero failure path (register a temporary failing builtin or use a failing one).
	if err := s.noxScript.callBuiltinNative(asm.BuiltinStopScript); !errors.Is(err, errStopScript) {
		t.Fatalf("BuiltinStopScript err = %v, want errStopScript", err)
	}
	if err := s.noxScript.callBuiltinNative(asm.Builtin(9999)); err == nil {
		t.Fatalf("invalid builtin 9999 should error")
	}
	if err := s.noxScript.callBuiltinNative(asm.BuiltinIsTalking); err != nil {
		t.Fatalf("BuiltinIsTalking err = %v", err)
	}
	_ = s.noxScript.PopI32()

	// Exercise non-zero error return in callBuiltinNative using a temporary slot in noxScriptBuiltins.
	origSlot := noxScriptBuiltins[asm.BuiltinFrameTimer]
	noxScriptBuiltins[asm.BuiltinFrameTimer] = func(vm noxscript.VM) int { return 1 }
	t.Cleanup(func() { noxScriptBuiltins[asm.BuiltinFrameTimer] = origSlot })
	if err := s.noxScript.callBuiltinNative(asm.BuiltinFrameTimer); err == nil {
		t.Fatalf("failing builtin should return error")
	}
	_ = unsafe.Sizeof(0)
	_ = os.O_RDONLY
	_ = alloc.GoString
	_ = spell.SPELL_INVALID
}

func makeMinimalScriptObjData() []byte {
	var buf []byte
	u32 := func(v uint32) { buf = binary.LittleEndian.AppendUint32(buf, v) }
	// 8 bytes header ("SCRIPT03")
	buf = append(buf, []byte("SCRIPT03")...)
	// STRG section: 4-byte tag + 0 strings
	buf = append(buf, []byte("STRG")...)
	u32(0)
	// CODE section: 4-byte tag + 2 functions (GLOBAL + MAP, so v11-2 == 0)
	buf = append(buf, []byte("CODE")...)
	u32(2)
	// Func 0 (GLOBAL) in readWriteVvv:
	buf = append(buf, []byte("FUNC")...) // 4
	u32(0)                               // name len = 0
	u32(0)                               // v9
	u32(0)                               // v8
	buf = append(buf, []byte("SYMB")...) // 4
	u32(0)                               // v7/v11 = 0
	u32(0)                               // v10 = 0
	buf = append(buf, []byte("DATA")...) // 4
	u32(0)                               // v13/v14 = 0
	u32(0)                               // v15 = 0
	// Func 1 (MAP) in readWriteVvv:
	buf = append(buf, []byte("FUNC")...) // 4
	u32(0)                               // name len = 0
	u32(0)                               // v9
	u32(0)                               // v8
	buf = append(buf, []byte("SYMB")...) // 4
	u32(4)                               // v7/v11 = 4 (reads 4 vars)
	u32(0)                               // v10 = 0
	u32(0)                               // var 0
	u32(0)                               // var 1
	u32(0)                               // var 2
	u32(0)                               // var 3
	buf = append(buf, []byte("DATA")...) // 4
	u32(4)                               // v13/v14 = 4 bytes (one 0x48 opcode)
	u32(0x48)                            // OpReturn -> exits readWriteYyy immediately!
	// 4-byte trailer ("DONE")
	buf = append(buf, []byte("DONE")...)
	return buf
}
