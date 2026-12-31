package server

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/script"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"
	ns4 "github.com/opennox/noxscript/ns/v4"
	"github.com/opennox/noxscript/ns/v4/audio"
	"github.com/opennox/noxscript/ns/v4/effect"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

type stubScriptVM struct {
	onFrame func()
	symbols map[string]reflect.Value
	symErr  map[string]error
	closed  bool
}

func (m *stubScriptVM) Exec(string) (reflect.Value, error) { return reflect.Value{}, nil }
func (m *stubScriptVM) ExecFile(string) error              { return nil }
func (m *stubScriptVM) OnFrame() {
	if m.onFrame != nil {
		m.onFrame()
	}
}
func (m *stubScriptVM) OnEvent(script.EventType) {}
func (m *stubScriptVM) GetSymbol(name string, typ reflect.Type) (reflect.Value, bool, error) {
	if err, ok := m.symErr[name]; ok {
		return reflect.Value{}, false, err
	}
	if v, ok := m.symbols[name]; ok {
		return v, true, nil
	}
	return reflect.Value{}, false, nil
}
func (m *stubScriptVM) Close() error { m.closed = true; return nil }

type stubNSObj struct {
	*Object
	typIdx int
	monSt  object.MonsterStatus
}

type stubObjType struct {
	ns4.ObjType
	idx int
}

func (t stubObjType) Index() int { return t.idx }

type mockNSObj struct {
	ns4.Obj
	obj    *Object
	typIdx int
	monSt  object.MonsterStatus
}

func (m mockNSObj) SObj() *Object                     { return m.obj }
func (m mockNSObj) ScriptID() int                     { return m.obj.ScriptIDVal }
func (m mockNSObj) Type() ns4.ObjType                 { return stubObjType{idx: m.typIdx} }
func (m mockNSObj) MonsterStatus() object.MonsterStatus { return m.monSt }

type stubTimerHandle int

func (h stubTimerHandle) ScriptID() int      { return int(h) }
func (h stubTimerHandle) TimerScriptID() int { return int(h) }

type stubWpHandle int

func (h stubWpHandle) ScriptID() int         { return int(h) }
func (h stubWpHandle) WaypointScriptID() int { return int(h) }

type stubWpGroupHandle int

func (h stubWpGroupHandle) ScriptID() int              { return int(h) }
func (h stubWpGroupHandle) WaypointGroupScriptID() int { return int(h) }

type stubPos types.Pointf

func (p stubPos) Pos() types.Pointf { return types.Pointf(p) }

func encodeNoxScript(stringsTbl []string, funcs []asm.FuncDef) []byte {
	var buf bytes.Buffer
	writeU32 := func(v uint32) {
		_ = binary.Write(&buf, binary.LittleEndian, v)
	}
	writeStr := func(s string) {
		writeU32(uint32(len(s)))
		buf.WriteString(s)
	}
	buf.WriteString("SCRIPT03")
	buf.WriteString("STRG")
	writeU32(uint32(len(stringsTbl)))
	for _, s := range stringsTbl {
		writeStr(s)
	}
	buf.WriteString("CODE")
	writeU32(uint32(len(funcs)))
	for _, f := range funcs {
		buf.WriteString("FUNC")
		writeStr(f.Name)
		writeU32(uint32(f.Return))
		writeU32(uint32(f.Args))
		buf.WriteString("SYMB")
		writeU32(uint32(len(f.Vars)))
		writeU32(uint32(f.Unused))
		for _, v := range f.Vars {
			writeU32(uint32(v.Size))
		}
		buf.WriteString("DATA")
		writeU32(uint32(len(f.Code) * 4))
		for _, w := range f.Code {
			writeU32(w)
		}
	}
	buf.WriteString("DONE")
	return buf.Bytes()
}

func TestDifferentialScriptEventsAndVMs(t *testing.T) {
	// ScriptEventType.String() for all values 0..31 and unknown.
	for i := ScriptEventType(0); i <= 32; i++ {
		if i.String() == "" {
			t.Fatalf("empty ScriptEventType(%d).String()", i)
		}
	}

	s := newTestServer(t)
	s.Objs.Init(16)
	t.Cleanup(func() { s.Objs.FreeObjects() })

	// Player join/leave/death/legacy/chat hooks.
	var joinCalls, leaveCalls, deathCalls, joinLeg, leaveLeg int
	s.OnPlayerJoin(func(p *Player) bool { joinCalls++; return true })
	if !s.CallOnPlayerJoin(nil) || joinCalls != 1 {
		t.Fatalf("CallOnPlayerJoin true failed")
	}
	s.OnPlayerJoin(func(p *Player) bool { return false })
	if s.CallOnPlayerJoin(nil) {
		t.Fatalf("CallOnPlayerJoin false failed")
	}
	s.OnPlayerLeave(func(p *Player) { leaveCalls++ })
	s.CallOnPlayerLeave(nil)
	s.OnPlayerDeath(func(p *Player, k *Object) { deathCalls++ })
	s.CallOnPlayerDeath(nil, nil)
	s.OnPlayerJoinLegacy(func(p script.Player) { joinLeg++ })
	s.CallOnPlayerJoinLegacy(nil)
	s.OnPlayerLeaveLegacy(func(p script.Player) { leaveLeg++ })
	s.CallOnPlayerLeaveLegacy(nil)
	if leaveCalls != 1 || deathCalls != 1 || joinLeg != 1 || leaveLeg != 1 {
		t.Fatalf("player event counts unexpected")
	}

	// Chat hooks: modify then drop.
	s.OnChat(func(tm *Team, p *Player, o *Object, msg string) string {
		if msg == "drop" {
			return ""
		}
		return msg + "!"
	})
	s.OnChat(func(tm *Team, p *Player, o *Object, msg string) string {
		return msg + "?"
	})
	if got := s.CallOnChat(nil, nil, nil, "hi"); got != "hi!?" {
		t.Fatalf("CallOnChat = %q, want hi!?", got)
	}
	if got := s.CallOnChat(nil, nil, nil, "drop"); got != "" {
		t.Fatalf("CallOnChat drop = %q, want empty", got)
	}

	// Frame & MapEvent hooks including panic recovery.
	var frameRan, mapEvRan int
	s.OnScriptFrame(func() { frameRan++ })
	s.OnScriptFrame(func() { panic("frame boom") })
	s.OnMapEvent(script.EventMapInitialize, func() { mapEvRan++ })
	s.OnMapEvent(script.EventMapInitialize, func() { panic("event boom") })
	s.CallOnMapEvent(script.EventMapInitialize)
	if mapEvRan != 1 {
		t.Fatalf("mapEvRan = %d", mapEvRan)
	}

	// ScriptTick with normal & panicking VMs, plus VMsShutdown (empty and non-empty).
	s.VMsShutdown() // empty
	var vmFrame int
	vm1 := &stubScriptVM{onFrame: func() { vmFrame++ }}
	vm2 := &stubScriptVM{onFrame: func() { panic("vm boom") }}
	s.VMs.Curmap = "testmap"
	s.VMs.VMs = []script.VM{vm1, vm2}
	s.ScriptTick()
	if vmFrame != 1 || frameRan != 1 {
		t.Fatalf("ScriptTick counts=(%d,%d)", vmFrame, frameRan)
	}
	s.VMsShutdown()
	if !vm1.closed || !vm2.closed || len(s.VMs.VMs) != 0 {
		t.Fatalf("VMsShutdown did not close VMs")
	}

	// Object handlers: nil receiver (h == nil), then with handlers registered.
	var nilObj *Object
	nilObj.CallOnMonsterDead()
	nilObj.CallOnMonsterIdle()
	nilObj.CallOnMonsterDone()
	nilObj.CallOnMonsterAttack(nil)
	nilObj.CallOnMonsterSeeEnemy(nil)
	nilObj.CallOnMonsterLostEnemy(nil)
	nilObj.CallOnTriggerActivated(nil)
	nilObj.CallOnTriggerDeactivated()

	obj := &Object{serverHandle: s.handle}
	obj.CallOnPolygonPlayerEnter()

	var objHits int
	obj.OnUnitDeath(func() { objHits++ })
	obj.OnUnitIdle(func() { objHits++ })
	obj.OnUnitDone(func() { objHits++ })
	obj.OnUnitAttack(func(script.Unit) { objHits++ })
	obj.OnUnitSeeEnemy(func(script.Unit) { objHits++ })
	obj.OnUnitLostEnemy(func(script.Unit) { objHits++ })
	obj.OnTriggerActivate(func(script.Object) { objHits++ })
	obj.OnTriggerDeactivate(func() { objHits++ })
	obj.CallOnMonsterDead()
	obj.CallOnMonsterIdle()
	obj.CallOnMonsterDone()
	obj.CallOnMonsterAttack(nil)
	obj.CallOnMonsterSeeEnemy(nil)
	obj.CallOnMonsterLostEnemy(nil)
	obj.CallOnTriggerActivated(nil)
	obj.CallOnTriggerDeactivated()
	if objHits != 8 {
		t.Fatalf("objHits = %d, want 8", objHits)
	}

	s.ClearScriptTriggers()
}

func TestDifferentialNoxScriptNS(t *testing.T) {
	saveGameFlags(t)
	noxflags.SetGame(noxflags.GameHost)
	s := newTestServer(t)
	s.SetTickRate(30)
	s.SetFrame(90)
	s.NetList.Init()
	t.Cleanup(func() { s.NetList.Free() })
	s.NetSendPacketXxx = func(a1 int, buf []byte, a4, a5, a6 int) int { return len(buf) }
	s.Objs.Init(16)
	s.Map.Init()
	s.MapGroups.Init()
	t.Cleanup(func() {
		s.WPs.Sub_579A30()
		s.MapGroups.Free()
		s.Map.Free()
		s.Objs.FreeObjects()
	})

	ns := s.NoxScriptNS()
	if ns.Frame() != 90 || ns.FrameRate() != 30 || ns.Time() != 3*1e9 {
		t.Fatalf("NS frame/rate/time mismatch")
	}
	_ = ns.RandomFloat(0, 1)
	_ = ns.Random(0, 10)

	// StopScript panics with passed value.
	func() {
		defer func() {
			if r := recover(); r != "stop!" {
				t.Fatalf("StopScript panic = %v", r)
			}
		}()
		ns.StopScript("stop!")
	}()

	// Timers.
	if ns.TimerByHandle(nil) != nil || ns.TimerByHandle(stubTimerHandle(0)) != nil {
		t.Fatalf("TimerByHandle invalid should be nil")
	}
	tmH := ns.TimerByHandle(stubTimerHandle(5))
	if tmH == nil || tmH.ScriptID() != 5 || tmH.TimerScriptID() != 5 {
		t.Fatalf("TimerByHandle(5) mismatch")
	}
	// NewTimer panics: infinite & >1 args.
	for _, fn := range []func(){
		func() { ns.NewTimer(ns4.Infinite(), func() {}) },
		func() { ns.NewTimer(ns4.Frames(5), func() {}, 1, 2) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("expected NewTimer panic")
				}
			}()
			fn()
		}()
	}
	t0 := ns.NewTimer(ns4.Frames(5), func() {})
	t1 := ns.NewTimer(ns4.Frames(5), func() {}, 42)
	if !t0.Cancel() || !t1.Cancel() {
		t.Fatalf("nsTimer.Cancel failed")
	}

	// Hooks.
	ns.OnFrame(func() {})
	ns.OnMapEvent(ns4.MapInitialize, func() {})
	ns.OnMapEvent(ns4.MapEntry, func() {})
	ns.OnMapEvent(ns4.MapExit, func() {})
	ns.OnMapEvent(ns4.MapShutdown, func() {})

	// AudioEvent.
	ns.AudioEvent(audio.Name(sound.SoundHitWoodBreakable.String()), nil)
	ns.AudioEvent(audio.Name(sound.SoundHitWoodBreakable.String()), stubPos{X: 1, Y: 2})

	// Dialog.
	if err := s.Types.ReadObjectType(&things.Thing{Name: "TestNPC"}); err != nil {
		t.Fatalf("ReadObjectType: %v", err)
	}
	npcType := uint16(s.Types.IndByID("TestNPC"))
	var md MonsterUpdateData
	mon := &Object{serverHandle: s.handle, TypeInd: npcType, ObjClass: object.ClassMonster, ScriptIDVal: 77, UpdateData: unsafe.Pointer(&md)}
	mObj := mockNSObj{obj: mon, typIdx: 0, monSt: 1 << 7}
	ns.SetDialog(nil, ns4.DialogNormal, nil, nil)
	ns.CancelDialog(nil)
	ns.StoryPic(nil, "pic")
	if ns.GetAnswer(nil) != 0 {
		t.Fatalf("GetAnswer(nil) != 0")
	}
	ns.SetDialog(mObj, ns4.DialogNormal, func() {}, func() {})
	ns.StoryPic(mObj, "portrait")
	_ = ns.GetAnswer(mObj)
	ns.CancelDialog(mObj)

	// Object helpers.
	if nsToObj(nil) != nil || nsToObj(mObj) != mon {
		t.Fatalf("nsToObj mismatch")
	}
	if ns.IsTrigger(nil) || ns.IsCaller(nil) || ns.IsGameBall(nil) || ns.IsCrown(nil) || ns.IsSummoned(nil) {
		t.Fatalf("NS nil object checks should be false")
	}
	s.NoxScriptVM.vm.trigger = mon
	s.NoxScriptVM.vm.caller = mon
	if !ns.IsTrigger(mObj) || !ns.IsCaller(mObj) || !ns.IsSummoned(mObj) {
		t.Fatalf("IsTrigger/IsCaller/IsSummoned should be true")
	}
	_ = ns.IsGameBall(mObj)
	_ = ns.IsCrown(mObj)

	// ClearMessages.
	ns.ClearMessages(nil)
	pl := s.Players.ResetInd(0)
	var pud PlayerUpdateData
	pud.Player = pl
	pu := &Object{serverHandle: s.handle, ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(&pud)}
	ns.ClearMessages(mockNSObj{obj: pu})

	// Effect: all 6 switch branches + nil positioners.
	p1, p2 := stubPos{X: 10, Y: 20}, stubPos{X: 30, Y: 40}
	ns.Effect(effect.SMOKE_BLAST, nil, nil)
	ns.Effect(effect.SMOKE_BLAST, p1, p2)
	ns.Effect(effect.LIGHTNING, p1, p2)
	ns.Effect(effect.SPARK_EXPLOSION, p1, p2)
	ns.Effect(effect.JIGGLE, p1, p2)
	ns.Effect(effect.GREEN_BOLT, p1, p2)
	ns.Effect(effect.VAMPIRISM, p1, p2)

	// Unknown/Unused stubs.
	ns.Unused1f(0)
	ns.Unused20(0)
	ns.Unused50()
	ns.Unused58(0, 0)
	ns.Unused59(0, 0)
	ns.Unused5a(0, 0)
	ns.Unused5b(0, 0)
	ns.Unused5c(0, 0)
	ns.Unused5d(0, 0)

	// Waypoints & WaypointGroups.
	if ns.WaypointByHandle(nil) != nil || ns.WaypointByHandle(stubWpHandle(999)) != nil || ns.Waypoint("missing") != nil {
		t.Fatalf("missing waypoint queries should be nil")
	}
	wp := ns.NewWaypoint("WP1", types.Ptf(10, 20))
	if len(ns.Waypoints()) != 1 || ns.Waypoint("WP1") == nil || ns.WaypointByHandle(stubWpHandle(wp.ScriptID())) == nil {
		t.Fatalf("waypoint creation/lookup failed")
	}
	if ns.WaypointGroupByHandle(nil) != nil || ns.WaypointGroupByHandle(stubWpGroupHandle(999)) != nil || ns.WaypointGroup("missing") != nil {
		t.Fatalf("missing wp group should be nil")
	}
	// Create a MapGroupWaypoints group with our waypoint.
	s.MapGroups.MapLoadAddGroup57C0C0("WPG1", 10, byte(MapGroupWaypoints))
	s.MapGroups.Sub57C130([]uint32{uint32(wp.ScriptID())}, 10)
	wpg := ns.WaypointGroup("WPG1")
	if wpg == nil || ns.WaypointGroupByHandle(stubWpGroupHandle(10)) == nil {
		t.Fatalf("WaypointGroup lookup failed")
	}
	if wpg.ScriptID() != 10 || wpg.WaypointGroupScriptID() != 10 || wpg.Name() != "WPG1" {
		t.Fatalf("nsWpGroup accessors mismatch")
	}
	wpg.Enable(false)
	if !wpg.Toggle() {
		t.Fatalf("nsWpGroup.Toggle expected true")
	}
	wpg.Enable(true)
}

func TestDifferentialNoxScriptVMAndOpcodesAndPanic(t *testing.T) {
	saveGameFlags(t)
	noxflags.SetGame(noxflags.GameHost)
	s := newTestServer(t)
	vm := &s.NoxScriptVM
	s.Map.Init()
	s.MapGroups.Init()
	t.Cleanup(func() {
		s.WPs.Sub_579A30()
		s.MapGroups.Free()
		s.Map.Free()
	})

	// Empty VM state tests.
	vm.Reset()
	vm.RunFirst(false) // "no init function"
	if _, idx := vm.FuncByPref("x"); idx != -1 {
		t.Fatalf("empty FuncByPref != -1")
	}
	if _, idx := vm.FuncByName("x"); idx != -1 {
		t.Fatalf("empty FuncByName != -1")
	}
	if vm.getFuncVarPtr(-1, 0) != nil || vm.getFuncVarPtr(5, 0) != nil || vm.getFuncVarPtrFor(nil, 0) != nil {
		t.Fatalf("invalid getFuncVarPtr should be nil")
	}
	if _, ok := vm.GetGlobal(0); ok || vm.SetGlobal(0, 1) {
		t.Fatalf("empty global get/set should fail")
	}
	if _, err := vm.CallFunc("missing", nil); err == nil {
		t.Fatalf("CallFunc missing should error")
	}
	if _, err := vm.CallFuncInd(-1, nil); err == nil || func() error { _, e := vm.CallFuncInd(5, nil); return e }() == nil {
		t.Fatalf("CallFuncInd invalid should error")
	}
	if _, err := vm.callFuncPtr(nil, nil); err == nil {
		t.Fatalf("callFuncPtr(nil) should error")
	}
	if err := vm.CallByIndex(0, nil, nil); err == nil {
		t.Fatalf("CallByIndex empty should error")
	}

	// AsValue: all types + unsupported panic.
	neg5 := int32(-5)
	if vm.AsValue(nil) != 0 || vm.AsValue(true) != 1 || vm.AsValue(false) != 0 ||
		vm.AsValue(int(-5)) != uint32(neg5) || vm.AsValue(int32(7)) != 7 ||
		vm.AsValue(uint32(8)) != 8 || vm.AsValue(float32(1.5)) != math.Float32bits(1.5) ||
		vm.AsValue(stubTimerHandle(9)) != 9 {
		t.Fatalf("AsValue mismatch")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected AsValue panic on unsupported type")
			}
		}()
		vm.AsValue("unsupported")
	}()

	// Stack / String / Handle / Waypoint / Group helpers.
	vm.resetStack()
	vm.PushU32(1)
	vm.PushI32(-2)
	vm.PushF32(3.5)
	vm.PushBool(true)
	vm.PushString("hello")
	if got := vm.PopString(); got != "hello" {
		t.Fatalf("PopString = %q", got)
	}
	if s0, ok := vm.LookupString(0); !ok || s0 != "hello" {
		t.Fatalf("LookupString(0) = (%q, %v)", s0, ok)
	}
	if !vm.PopBool() || vm.PopF32() != 3.5 || vm.PopI32() != -2 || vm.PopU32() != 1 {
		t.Fatalf("stack pop mismatch")
	}
	vm.PushI32(10)
	vm.PushI32(20)
	if pt := vm.PopPoint(); pt != image.Pt(10, 20) {
		t.Fatalf("PopPoint = %v", pt)
	}
	vm.PushF32(1.5)
	vm.PushF32(2.5)
	if ptf := vm.PopPointf(); ptf != types.Ptf(1.5, 2.5) {
		t.Fatalf("PopPointf = %v", ptf)
	}
	vm.PushHandleNS(nil)
	if vm.PopI32() != 0 {
		t.Fatalf("PushHandleNS(nil) != 0")
	}
	wp := s.NewWaypoint(types.Ptf(5, 6))
	vm.PushHandleNS(wp)
	if vm.PopWaypointNS() == nil {
		t.Fatalf("PopWaypointNS failed")
	}
	vm.PushI32(9999)
	if vm.PopWaypointNS() != nil {
		t.Fatalf("PopWaypointNS missing should be nil")
	}
	s.MapGroups.MapLoadAddGroup57C0C0("G1", 20, byte(MapGroupWaypoints))
	vm.PushI32(20)
	if vm.PopWpGroupNS() == nil {
		t.Fatalf("PopWpGroupNS failed")
	}
	vm.PushI32(9999)
	if vm.PopWpGroupNS() != nil {
		t.Fatalf("PopWpGroupNS missing should be nil")
	}

	// ReadScript errors: truncated & function name >= 1024 chars.
	if err := vm.ReadScript(bytes.NewReader([]byte("BAD"))); err == nil {
		t.Fatalf("expected ReadScript bad header error")
	}
	longNameScript := encodeNoxScript(nil, []asm.FuncDef{{Name: strings.Repeat("a", 1024)}})
	if err := vm.ReadScript(bytes.NewReader(longNameScript)); err == nil {
		t.Fatalf("expected ReadScript long name error")
	}

	// Build a comprehensive real NoxScript binary exercising EVERY opcode & variable mode!
	// Func 0: GLOBAL (empty)
	// Func 1: GLOBAL (vars: [0]=s0, [1]=s1, [2]=s2, [3]=s3, [4]=intVar, [5]=floatVar, [6]=strVar, [7]=arr[3])
	// Func 2: MapInitialize_Main (comprehensive opcode test: math, cmp, logic, jumps, stores, strings, arrays, builtins, script call)
	// Func 3: Helper (1 arg, 1 return; returns arg + 10)
	// Func 4: NoVarsFunc (no vars/values -> hits nil varOffPtr/varPtr/varIndPtr & LoadVarPtr empty branch)
	// Func 5: OOBIntFunc (hits OpIndexInt out-of-bounds error)
	// Func 6: OOBFloatFunc (hits OpIndexFloat out-of-bounds error)
	// Func 7: OOBPtrFunc (hits OpIndexPtr out-of-bounds error)
	// Func 8: BuiltinErrFunc (hits OpCallBuiltin error)
	// Func 9: CallErrFunc (hits OpCallScript error)
	// Func 10: PanicErrFunc (calls builtin that panics with error)
	// Func 11: PanicStrFunc (calls builtin that panics with string)
	// Func 12: TriggerVarFunc (uses negative vari to hit trigger.ScriptVarPtr paths)
	// Func 13: ReturnValFunc (returns 777 for ScriptCallbackRaw)
	f2f := math.Float32bits
	var mainCode []uint32
	emit := func(w ...uint32) { mainCode = append(mainCode, w...) }
	// LoadVarInt/Float/String (global + local), LoadVarPtr (global scalar + global array sz>1 + local scalar)
	emit(uint32(asm.OpLoadVarInt), 1, 4)     // global var 4
	emit(uint32(asm.OpLoadVarFloat), 1, 5)   // global var 5
	emit(uint32(asm.OpLoadVarString), 0, 0)  // local var 0
	emit(uint32(asm.OpLoadVarFloat), 0, 1)   // local var 1
	// Int arithmetic: +, -, *, /, %, &, |, ^, <<, >>, ~, -
	emit(uint32(asm.OpPushInt), 10, uint32(asm.OpPushInt), 3, uint32(asm.OpIntAdd))
	emit(uint32(asm.OpPushInt), 2, uint32(asm.OpIntSub))
	emit(uint32(asm.OpPushInt), 4, uint32(asm.OpIntMul))
	emit(uint32(asm.OpPushInt), 2, uint32(asm.OpIntDiv))
	emit(uint32(asm.OpPushInt), 5, uint32(asm.OpIntMod))
	emit(uint32(asm.OpPushInt), 7, uint32(asm.OpIntAnd))
	emit(uint32(asm.OpPushInt), 8, uint32(asm.OpIntOr))
	emit(uint32(asm.OpPushInt), 3, uint32(asm.OpIntXOr))
	emit(uint32(asm.OpPushInt), 1, uint32(asm.OpIntLSh))
	emit(uint32(asm.OpPushInt), 1, uint32(asm.OpIntRSh))
	emit(uint32(asm.OpIntNot), uint32(asm.OpIntNeg))
	// Float arithmetic: +, -, *, /, neg
	emit(uint32(asm.OpPushFloat), f2f(4.0), uint32(asm.OpPushFloat), f2f(2.0), uint32(asm.OpFloatAdd))
	emit(uint32(asm.OpPushFloat), f2f(1.0), uint32(asm.OpFloatSub))
	emit(uint32(asm.OpPushFloat), f2f(2.0), uint32(asm.OpFloatMul))
	emit(uint32(asm.OpPushFloat), f2f(2.0), uint32(asm.OpFloatDiv))
	emit(uint32(asm.OpFloatNeg))
	// StoreInt/Float/String + all compound StoreInt* + StoreFloat* + StoreStringAdd
	emit(uint32(asm.OpLoadVarPtr), 1, 4, uint32(asm.OpPushInt), 10, uint32(asm.OpStoreInt))
	for _, sop := range []asm.Op{
		asm.OpStoreIntMul, asm.OpStoreIntDiv, asm.OpStoreIntAdd, asm.OpStoreIntSub, asm.OpStoreIntMod,
		asm.OpStoreIntLSh, asm.OpStoreIntRSh, asm.OpStoreIntAnd, asm.OpStoreIntOr, asm.OpStoreIntXOr,
	} {
		emit(uint32(asm.OpLoadVarPtr), 1, 4, uint32(asm.OpPushInt), 1, uint32(sop))
	}
	emit(uint32(asm.OpLoadVarPtr), 1, 5, uint32(asm.OpPushFloat), f2f(10.0), uint32(asm.OpStoreFloat))
	for _, sop := range []asm.Op{
		asm.OpStoreFloatMul, asm.OpStoreFloatDiv, asm.OpStoreFloatAdd, asm.OpStoreFloatSub,
	} {
		emit(uint32(asm.OpLoadVarPtr), 1, 5, uint32(asm.OpPushFloat), f2f(2.0), uint32(sop))
	}
	emit(uint32(asm.OpLoadVarPtr), 1, 6, uint32(asm.OpPushString), 0, uint32(asm.OpStoreString))
	emit(uint32(asm.OpLoadVarPtr), 1, 6, uint32(asm.OpPushString), 1, uint32(asm.OpStoreStringAdd))
	emit(uint32(asm.OpPushString), 0, uint32(asm.OpPushString), 1, uint32(asm.OpStringAdd))
	// Local store
	emit(uint32(asm.OpLoadVarPtr), 0, 0, uint32(asm.OpPushInt), 5, uint32(asm.OpStoreInt))
	// Comparisons: int, float, string (==, !=, <, >, <=, >=) + BoolAnd/Or/Not
	for _, cop := range []asm.Op{asm.OpIntEq, asm.OpIntNeq, asm.OpIntLt, asm.OpIntGt, asm.OpIntLte, asm.OpIntGte} {
		emit(uint32(asm.OpPushInt), 1, uint32(asm.OpPushInt), 2, uint32(cop))
	}
	for _, cop := range []asm.Op{asm.OpFloatEq, asm.OpFloatNeq, asm.OpFloatLt, asm.OpFloatGt, asm.OpFloatLte, asm.OpFloatGte} {
		emit(uint32(asm.OpPushFloat), f2f(1.0), uint32(asm.OpPushFloat), f2f(2.0), uint32(cop))
	}
	for _, cop := range []asm.Op{asm.OpStringEq, asm.OpStringNeq, asm.OpStringLt, asm.OpStringGt, asm.OpStringLte, asm.OpStringGte} {
		emit(uint32(asm.OpPushString), 0, uint32(asm.OpPushString), 1, uint32(cop))
	}
	emit(uint32(asm.OpPushInt), 1, uint32(asm.OpPushInt), 0, uint32(asm.OpBoolAnd))
	emit(uint32(asm.OpPushInt), 0, uint32(asm.OpPushInt), 1, uint32(asm.OpBoolOr))
	emit(uint32(asm.OpBoolNot))
	// Array indexing (global array var 7, size 3 + local array var 2, size 2): IndexInt, IndexFloat, IndexPtr
	emit(uint32(asm.OpLoadVarPtr), 1, 7, uint32(asm.OpPushInt), 1, uint32(asm.OpIndexPtr), uint32(asm.OpPushInt), 42, uint32(asm.OpStoreInt))
	emit(uint32(asm.OpLoadVarPtr), 1, 7, uint32(asm.OpPushInt), 1, uint32(asm.OpIndexInt))
	emit(uint32(asm.OpLoadVarPtr), 1, 7, uint32(asm.OpPushInt), 1, uint32(asm.OpIndexFloat))
	emit(uint32(asm.OpLoadVarPtr), 0, 2, uint32(asm.OpPushInt), 0, uint32(asm.OpIndexInt))
	// Builtin calls: one needing dpos (BuiltinWall) and one not (BuiltinPrint)
	emit(uint32(asm.OpCallBuiltin), uint32(asm.BuiltinWall))
	emit(uint32(asm.OpCallBuiltin), uint32(asm.BuiltinPrint))
	// CallScript (calls Func 3 with arg 5)
	emit(uint32(asm.OpPushInt), 5, uint32(asm.OpCallScript), 3)
	// Jumps: JumpIf (taken), JumpIfNot (taken), Jump (taken)
	jmp1Pos := len(mainCode) + 4
	emit(uint32(asm.OpPushInt), 1, uint32(asm.OpJumpIf), uint32(jmp1Pos))
	jmp2Pos := len(mainCode) + 4
	emit(uint32(asm.OpPushInt), 0, uint32(asm.OpJumpIfNot), uint32(jmp2Pos))
	jmp3Pos := len(mainCode) + 2
	emit(uint32(asm.OpJump), uint32(jmp3Pos))
	emit(uint32(asm.OpReturn))

	funcs := []asm.FuncDef{
		{Name: "GLOBAL"},
		{
			Name: "GLOBAL",
			Vars: []asm.VarDef{
				{Size: 1}, {Size: 1}, {Size: 1}, {Size: 1}, // 0..3 reserved
				{Size: 1}, {Size: 1}, {Size: 1}, // 4=int, 5=float, 6=str
				{Size: 3},  // 7=array[3]
				{Size: 10}, // 8=padding so i=3 OOB check executes cleanly without slice panic
			},
			Code: []uint32{uint32(asm.OpReturn)},
		},
		{
			Name: "MapInitialize_Main%suf%10%20",
			Vars: []asm.VarDef{{Size: 1}, {Size: 1}, {Size: 2}},
			Code: mainCode,
		},
		{
			Name:   "Helper",
			Args:   1,
			Return: 1,
			Vars:   []asm.VarDef{{Size: 1}},
			Code: []uint32{
				uint32(asm.OpLoadVarInt), 0, 0,
				uint32(asm.OpPushInt), 10,
				uint32(asm.OpIntAdd),
				uint32(asm.OpReturn),
			},
		},
		{
			// NoVarsFunc: nil Values -> covers nil ptr branches in LoadVarInt/Float, LoadVarPtr, StoreInt/Float/String/Add, IndexInt/Float
			Name: "NoVarsFunc",
			Code: []uint32{
				uint32(asm.OpLoadVarInt), 0, 0,
				uint32(asm.OpLoadVarFloat), 0, 0,
				uint32(asm.OpLoadVarPtr), 0, 0, uint32(asm.OpPushInt), 1, uint32(asm.OpStoreInt),
				uint32(asm.OpLoadVarPtr), 0, 0, uint32(asm.OpPushFloat), f2f(1), uint32(asm.OpStoreFloat),
				uint32(asm.OpLoadVarPtr), 0, 0, uint32(asm.OpPushInt), 1, uint32(asm.OpStoreIntAdd),
				uint32(asm.OpLoadVarPtr), 0, 0, uint32(asm.OpPushFloat), f2f(1), uint32(asm.OpStoreFloatAdd),
				uint32(asm.OpLoadVarPtr), 0, 0, uint32(asm.OpPushString), 0, uint32(asm.OpStoreStringAdd),
				uint32(asm.OpPushInt), 1, uint32(asm.OpPushInt), 0, uint32(asm.OpPushInt), 0, uint32(asm.OpPushInt), 0, uint32(asm.OpIndexInt),
				uint32(asm.OpPushInt), 1, uint32(asm.OpPushInt), 0, uint32(asm.OpPushInt), 0, uint32(asm.OpPushInt), 0, uint32(asm.OpIndexFloat),
				uint32(asm.OpReturn),
			},
		},
		{
			Name: "OOBIntFunc",
			Code: []uint32{
				uint32(asm.OpLoadVarPtr), 1, 7, uint32(asm.OpPushInt), 3, uint32(asm.OpIndexInt),
				uint32(asm.OpReturn),
			},
		},
		{
			Name: "OOBFloatFunc",
			Code: []uint32{
				uint32(asm.OpLoadVarPtr), 1, 7, uint32(asm.OpPushInt), 3, uint32(asm.OpIndexFloat),
				uint32(asm.OpReturn),
			},
		},
		{
			Name: "OOBPtrFunc",
			Code: []uint32{
				uint32(asm.OpLoadVarPtr), 1, 7, uint32(asm.OpPushInt), 9, uint32(asm.OpIndexPtr),
				uint32(asm.OpReturn),
			},
		},
		{
			Name: "BuiltinErrFunc",
			Code: []uint32{uint32(asm.OpCallBuiltin), uint32(asm.BuiltinGetScore), uint32(asm.OpReturn)},
		},
		{
			Name: "CallErrFunc",
			Code: []uint32{uint32(asm.OpCallScript), 999, uint32(asm.OpReturn)},
		},
		{
			Name: "PanicErrFunc",
			Code: []uint32{uint32(asm.OpCallBuiltin), uint32(asm.BuiltinWallOpen), uint32(asm.OpReturn)},
		},
		{
			Name: "PanicStrFunc",
			Code: []uint32{uint32(asm.OpCallBuiltin), uint32(asm.BuiltinWallClose), uint32(asm.OpReturn)},
		},
		{
			Name: "TriggerVarFunc",
			Code: func() []uint32 {
				i32u := func(v int32) uint32 { return uint32(v) }
				return []uint32{
					uint32(asm.OpLoadVarInt), 0, i32u(-4),
					uint32(asm.OpLoadVarPtr), 0, i32u(-4), uint32(asm.OpPushInt), 99, uint32(asm.OpStoreInt),
					uint32(asm.OpLoadVarPtr), 0, i32u(-7), uint32(asm.OpPushInt), 0, uint32(asm.OpIndexInt),
					uint32(asm.OpLoadVarPtr), 0, i32u(-7), uint32(asm.OpPushInt), 0, uint32(asm.OpIndexPtr),
					uint32(asm.OpReturn),
				}
			}(),
		},
		{
			Name:   "ReturnValFunc",
			Return: 1,
			Code:   []uint32{uint32(asm.OpPushInt), 777, uint32(asm.OpReturn)},
		},
	}

	raw := encodeNoxScript([]string{"foo", "bar"}, funcs)
	if err := vm.ReadScript(bytes.NewReader(raw)); err != nil {
		t.Fatalf("ReadScript: %v", err)
	}
	// Check ScriptFunc accessors.
	if vm.FuncsCnt() != len(funcs) || vm.Funcs()[0].Args() != nil || len(vm.Funcs()[3].Args()) != 1 ||
		vm.Funcs()[3].Locals() != nil || len(vm.Funcs()[2].Locals()) == 0 {
		t.Fatalf("ScriptFunc accessors unexpected")
	}
	if sc, idx := vm.FuncByPref("MapInit"); sc == nil || idx != 2 {
		t.Fatalf("FuncByPref = (%v, %d)", sc, idx)
	}
	// Test getFuncVarPtrFor negative/out-of-range vari and out-of-range off.
	if vm.getFuncVarPtrFor(&vm.vm.funcs[2], -1) != nil || vm.getFuncVarPtrFor(&vm.vm.funcs[2], 99) != nil {
		t.Fatalf("getFuncVarPtrFor bounds failed")
	}
	badOffFunc := ScriptFunc{FuncDef: asm.FuncDef{Vars: []asm.VarDef{{Offs: 99}}}, Values: make([]uint32, 1)}
	if vm.getFuncVarPtrFor(&badOffFunc, 0) != nil {
		t.Fatalf("getFuncVarPtrFor bad offs failed")
	}

	// Hook CallBuiltinNative for our opcode tests.
	var seenDPos image.Point
	var seenSuff string
	vm.CallBuiltinNative = func(fi asm.Builtin) error {
		switch fi {
		case asm.BuiltinWall:
			seenDPos = vm.DPos()
			_ = vm.DPosf()
			seenSuff = vm.NameSuff()
		case asm.BuiltinGetScore:
			return errors.New("builtin err")
		case asm.BuiltinWallOpen:
			panic(errors.New("panic err"))
		case asm.BuiltinWallClose:
			panic("panic str")
		}
		return nil
	}

	// RunFirst (solo & normal), OnEvent (both ok and error log).
	vm.RunFirst(true)
	vm.RunFirst(false)
	vm.OnEvent(script.EventMapInitialize)
	if seenSuff != "%suf" || seenDPos.X == 0 {
		t.Fatalf("builtin suff/dpos not set: suff=%q dpos=%v", seenSuff, seenDPos)
	}
	// Make OnEvent hit the error-logging branch too via a failing func matching prefix.
	vm.OnEvent(script.EventType("BuiltinErr"))

	// Execute all remaining test funcs!
	if _, err := vm.CallFunc("NoVarsFunc", nil); err != nil {
		t.Fatalf("NoVarsFunc: %v", err)
	}
	if _, err := vm.CallFunc("Helper", nil); err == nil {
		t.Fatalf("Helper wrong arg count should error")
	}
	if _, err := vm.CallFunc("Helper", []uint32{5}); err != nil {
		t.Fatalf("Helper(5): %v", err)
	}
	if _, err := vm.CallFunc("OOBIntFunc", nil); err == nil {
		t.Fatalf("OOBIntFunc should error")
	}
	if _, err := vm.CallFunc("OOBFloatFunc", nil); err == nil {
		t.Fatalf("OOBFloatFunc should error")
	}
	if _, err := vm.CallFunc("OOBPtrFunc", nil); err == nil {
		t.Fatalf("OOBPtrFunc should error")
	}
	if _, err := vm.CallFunc("BuiltinErrFunc", nil); err == nil {
		t.Fatalf("BuiltinErrFunc should error")
	}
	if _, err := vm.CallFunc("CallErrFunc", nil); err == nil {
		t.Fatalf("CallErrFunc should error")
	}
	if _, err := vm.CallFunc("PanicErrFunc", nil); err == nil {
		t.Fatalf("PanicErrFunc should return error")
	}
	if _, err := vm.CallFunc("PanicStrFunc", nil); err == nil {
		t.Fatalf("PanicStrFunc should return error")
	}
	// TriggerVarFunc with trigger == nil hits trigger.ScriptVarPtr paths safely (including negative vari - i in varIndPtr).
	if err := vm.CallByIndex(12, nil, nil); err != nil {
		t.Fatalf("TriggerVarFunc: %v", err)
	}
	if err := vm.CallByIndex(-1, nil, nil); err == nil || vm.CallByIndex(999, nil, nil) == nil {
		t.Fatalf("CallByIndex invalid index should error")
	}
	// RunFirst with failing func[1] hits RunFirst error log branch.
	savedF1Code := vm.vm.funcs[1].Code
	vm.vm.funcs[1].Code = []uint32{uint32(asm.OpCallBuiltin), uint32(asm.BuiltinGetScore), uint32(asm.OpReturn)}
	vm.RunFirst(false)
	vm.vm.funcs[1].Code = savedF1Code

	// NoxScriptNSVM wrapper (script_vm_old_ns.go).
	nsvm := s.NoxScriptNSVM()
	sid := nsvm.NewString("nsvm_str")
	if nsvm.GetString(sid) != "nsvm_str" || nsvm.GetFuncInd("Helper") != 3 {
		t.Fatalf("NoxScriptNSVM string/funcInd failed")
	}
	nsvm.SetFuncVar(1, 4, 1234)
	if nsvm.GetFuncVar(1, 4) != 1234 {
		t.Fatalf("NoxScriptNSVM Get/SetFuncVar failed")
	}
	_ = nsvm.CallFunc(3, []uint32{7})
	if v, ok := vm.GetGlobal(4); !ok || v != 1234 || !vm.SetGlobal(4, 5678) {
		t.Fatalf("GetGlobal/SetGlobal failed")
	}

	// Virtual functions, AsFuncIndex, ScriptIndexByName, ScriptNameByIndex, CallByIndex recover.
	if vm.AsFuncIndex("d", nil) != -1 || vm.AsFuncIndex("d", -1) != -1 || vm.AsFuncIndex("d", 999) != -1 || vm.AsFuncIndex("d", 3) != 3 {
		t.Fatalf("AsFuncIndex nil/int mismatch")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected AsFuncIndex panic on unsupported type")
			}
		}()
		vm.AsFuncIndex("d", 3.14)
	}()
	// Func closures: normal, cached, panic with error, panic with string.
	var virtCalls int
	cbNormal := func() { virtCalls++ }
	vi1 := vm.AsFuncIndex("v1", cbNormal)
	if vm.AsFuncIndex("v1", cbNormal) != vi1 {
		t.Fatalf("AsFuncIndex closure cache miss")
	}
	if vm.ScriptNameByIndex(vi1) != "v1" || vm.ScriptNameByIndex(3) != "Helper" {
		t.Fatalf("ScriptNameByIndex mismatch")
	}
	if err := vm.CallByIndex(vi1, nil, nil); err != nil || virtCalls != 1 {
		t.Fatalf("CallByIndex virtual normal failed")
	}
	viPanicErr := vm.AsFuncIndex("vpe", func() { panic(errors.New("v err")) })
	if err := vm.CallByIndex(viPanicErr, nil, nil); err == nil {
		t.Fatalf("expected virtual panic error")
	}
	viPanicStr := vm.AsFuncIndex("vps", func() { panic("v str") })
	if err := vm.CallByIndex(viPanicStr, nil, nil); err == nil {
		t.Fatalf("expected virtual panic string")
	}
	// Direct panicking raw virtual func to exercise CallByIndex's own defer recover (both error and string).
	rawErrIdx := vm.addVirtual("rawErr", func() error { panic(errors.New("raw err")) })
	if err := vm.CallByIndex(rawErrIdx, nil, nil); err == nil {
		t.Fatalf("expected CallByIndex raw panic err")
	}
	rawStrIdx := vm.addVirtual("rawStr", func() error { panic("raw str") })
	if err := vm.CallByIndex(rawStrIdx, nil, nil); err == nil {
		t.Fatalf("expected CallByIndex raw panic str")
	}

	// ScriptIndexByName with VMs (symbol error, symbol found, cached hit, compiled func, missing).
	var vmSymCalled int
	svm := &stubScriptVM{
		symbols: map[string]reflect.Value{"VMFunc": reflect.ValueOf(func() { vmSymCalled++ })},
		symErr:  map[string]error{"VMBad": errors.New("wrong type")},
	}
	s.VMs.VMs = []script.VM{svm}
	idxBad := vm.ScriptIndexByName("VMBad")
	if vm.ScriptIndexByName("VMBad") != idxBad {
		t.Fatalf("ScriptIndexByName cache miss")
	}
	if err := vm.CallByIndex(idxBad, nil, nil); err == nil {
		t.Fatalf("VMBad call should error")
	}
	idxGood := vm.AsFuncIndex("vm", "VMFunc")
	if err := vm.CallByIndex(idxGood, nil, nil); err != nil || vmSymCalled != 1 {
		t.Fatalf("VMFunc call failed")
	}
	if vm.ScriptIndexByName("Helper") != 3 || vm.ScriptIndexByName("NoSuchFunc") != -1 {
		t.Fatalf("ScriptIndexByName compiled/missing mismatch")
	}
	s.VMs.VMs = nil

	// addVirtual overflow panic.
	savedLast := vm.virtual.last
	vm.virtual.last = vm.FuncsCnt()
	func() {
		defer func() {
			vm.virtual.last = savedLast
			if recover() == nil {
				t.Fatalf("expected addVirtual overflow panic")
			}
		}()
		vm.addVirtual("overflow", func() error { return nil })
	}()

	// ScriptCallbackRaw: flags&1 disabled, virtual ok + virtual err, -1, flags&2 one-shot,
	// nested queue when stack non-empty, Return != 0, error in CallByIndex.
	var out uint32
	if vm.ScriptCallbackRaw(&ScriptCallback{Flags: 1}, nil, nil, &out) != nil {
		t.Fatalf("disabled callback should return nil")
	}
	if vm.ScriptCallbackRaw(&ScriptCallback{Func: int32(vi1)}, nil, nil, &out) == nil {
		t.Fatalf("virtual callback should return non-nil")
	}
	if vm.ScriptCallbackRaw(&ScriptCallback{Func: int32(viPanicErr)}, nil, nil, &out) == nil {
		t.Fatalf("virtual error callback should return non-nil")
	}
	if vm.ScriptCallbackRaw(&ScriptCallback{Func: -1}, nil, nil, &out) != nil {
		t.Fatalf("-1 callback should return nil")
	}
	// Non-empty stack queues callback!
	cbQueued := &ScriptCallback{Func: 13} // ReturnValFunc -> returns 777
	vm.PushU32(1)
	_ = vm.ScriptCallbackRaw(cbQueued, nil, nil, &out)
	vm.resetStack()
	// Now execute a flags&2 callback that also drains the queued cbQueued!
	cbOneShot := &ScriptCallback{Flags: 2, Func: 8} // BuiltinErrFunc -> hits CallByIndex error log + drains cbQueued (ReturnValFunc -> 777)!
	vm.ScriptCallbackRaw(cbOneShot, nil, nil, &out)
	if cbOneShot.Flags&1 == 0 || out != 777 {
		t.Fatalf("ScriptCallbackRaw one-shot/drain mismatch: flags=%d out=%d", cbOneShot.Flags, out)
	}

	// Nox_script_objCallbackName_508CB0 & ScriptHandler all cases.
	var editData ObjectEditData
	copy(editData.Handlers[0][:], "MyPickup\x00")
	var monUD MonsterUpdateData
	var trigUD TriggerUpdateData
	var genUD MonsterGenUpdateData
	var holeCB ScriptCallback
	oEdit := &Object{
		Field189:    &editData,
		CollideData: unsafe.Pointer(&holeCB),
	}
	oEdit.ScriptPickup.Func = 3 // Helper
	noxflags.ResetGame()
	if name, ok := vm.Nox_script_objCallbackName_508CB0(oEdit, 14); !ok || name != "Helper" {
		t.Fatalf("compiled callback name = (%q, %v)", name, ok)
	}
	if _, ok := vm.Nox_script_objCallbackName_508CB0(oEdit, 999); ok {
		t.Fatalf("missing callback should be false")
	}
	noxflags.SetGame(noxflags.GameFlag22)
	if name, ok := vm.Nox_script_objCallbackName_508CB0(oEdit, 14); !ok || name != "MyPickup" {
		t.Fatalf("editor callback name = (%q, %v)", name, ok)
	}
	noxflags.ResetGame()

	// Exercise all ScriptHandler branches (editor & runtime, plus unknown event per class).
	for _, tc := range []struct {
		cl     object.Class
		ud     unsafe.Pointer
		events []int
	}{
		{object.ClassSimple, nil, []int{0}},
		{object.ClassTrigger, unsafe.Pointer(&trigUD), []int{0, 1, 2, 99}},
		{object.ClassMonster, unsafe.Pointer(&monUD), []int{3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 99}},
		{object.ClassHole, nil, []int{12, 99}},
		{object.ClassMonsterGenerator, unsafe.Pointer(&genUD), []int{15, 16, 17, 18, 99}},
	} {
		oEdit.ObjClass = tc.cl
		oEdit.UpdateData = tc.ud
		for _, ev := range tc.events {
			oEdit.ScriptHandler(ev, true)
			oEdit.ScriptHandler(ev, false)
		}
	}
	oEdit.Field189 = nil
	if n, i := oEdit.ScriptHandler(14, false); n != nil || i != nil {
		t.Fatalf("nil Field189 ScriptHandler should be nil")
	}

	// ActRun: triggered timer with arg (Helper) and failing callback (BuiltinErrFunc).
	s.SetFrame(100)
	s.NewTimer(1, 3, 42)
	s.NewTimer(1, 8, 0)
	s.SetFrame(102)
	vm.ActRun()

	// Panic compiler exploit check & PanicScriptCall (script_vm_old_panic.go).
	if _, ok := vm.PanicScriptCall(185); ok {
		t.Fatalf("PanicScriptCall should be false before enable")
	}
	// 1) stackOff < 0 / > 4096
	if vm.panicCompilerCheck(0) {
		t.Fatalf("out-of-range builtin should fail panicCompilerCheck")
	}
	// 2) valid stackInd=2 (on 32-bit uintptr, 0x587000+245900+4*1072804057 wraps to 2290672, giving stackOff==8), wrong stackAt
	const panicFnc = asm.Builtin(1072804057)
	vm.resetStack()
	for i := 0; i < 40; i++ {
		vm.PushU32(0)
	}
	if vm.panicCompilerCheck(panicFnc) {
		t.Fatalf("wrong stackAt should fail")
	}
	// 3) stackInd + len4 >= 1024 (stackInd=1012)
	vm.resetStack()
	for i := 0; i < 1020; i++ {
		vm.PushU32(0x97974c)
	}
	if vm.panicCompilerCheck(panicFnc + 1010) {
		t.Fatalf("overflow stackInd should fail")
	}
	// 4) stackAt == 0x97974c, payload mismatch
	vm.resetStack()
	vm.PushU32(0)
	vm.PushU32(0)
	vm.PushU32(0x97974c)
	for i := 0; i < 40; i++ {
		vm.PushU32(0xDEADBEEF)
	}
	if vm.panicCompilerCheck(panicFnc) {
		t.Fatalf("payload mismatch should fail")
	}
	// 5) exact Panic exploit payload -> enables panic mode via callBuiltin!
	stackExp := []byte{
		0x56,
		0xbe, 0x90, 0x10, 0x75, 0x00,
		0xc7, 0x06, 0x68, 0x50, 0x72, 0x50,
		0xc7, 0x46, 0x04, 0x00, 0x68, 0x30, 0x72,
		0xc7, 0x46, 0x08, 0x50, 0x00, 0xff, 0x54,
		0xc7, 0x46, 0x0c, 0x24, 0x04, 0xff, 0x30,
		0xc7, 0x46, 0x10, 0xff, 0x54, 0x24, 0x04,
		0xc7, 0x46, 0x14, 0x83, 0xc4, 0x0c, 0x31,
		0xc7, 0x46, 0x18, 0xc0, 0xc3, 0x90, 0x90,
		0xc7, 0x46, 0x1c, 0x56, 0x68, 0x50, 0x72,
		0xc7, 0x46, 0x20, 0x50, 0x00, 0xff, 0x14,
		0xc7, 0x46, 0x24, 0x24, 0x8b, 0xf0, 0xff,
		0xc7, 0x46, 0x28, 0x14, 0x24, 0x89, 0x30,
		0xc7, 0x46, 0x2c, 0x83, 0xc4, 0x04, 0x5e,
		0xc7, 0x46, 0x30, 0xc3, 0x90, 0x90, 0x90,
		0x89, 0x35, 0x70, 0x33, 0x5c, 0x00,
		0xc7, 0x5, 0xf0, 0x31, 0x5c, 0x00, 0xac,
		0x10, 0x75, 0x00,
		0x5e,
		0xc3,
		0x90, 0x90,
	}
	vm.resetStack()
	vm.PushU32(0)
	vm.PushU32(0)
	vm.PushU32(0x97974c)
	for i := 0; i < len(stackExp)/4; i++ {
		vm.PushU32(binary.LittleEndian.Uint32(stackExp[4*i:]))
	}
	if err := vm.callBuiltin(&vm.vm.funcs[2], panicFnc); err != nil {
		t.Fatalf("callBuiltin panic exploit failed: %v", err)
	}
	// Now PanicScriptCall(185), PanicScriptCall(89), and PanicScriptCall(0).
	vm.PushU32(0x1000)
	if v, ok := vm.PanicScriptCall(185); !ok || v != 0 || vm.PopU32() != 0 {
		t.Fatalf("PanicScriptCall(185) failed")
	}
	vm.PushU32(0x1000)
	vm.PushU32(42)
	if v, ok := vm.PanicScriptCall(89); !ok || v != 0 {
		t.Fatalf("PanicScriptCall(89) failed")
	}
	if _, ok := vm.PanicScriptCall(1); ok {
		t.Fatalf("PanicScriptCall(1) should be false")
	}

	// Nox_server_mapRWScriptData_504F90: Write (has==0 & has==1) and Read (has==0, has==1, bad vers, truncated EOFs).
	dir := t.TempDir()
	// 1) Write with has==0 (non-host) -> Read has==0.
	pNoData := filepath.Join(dir, "sd0.bin")
	noxflags.ResetGame()
	wf0, err := cryptfile.OpenFile(pNoData, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatalf("open sd0 write: %v", err)
	}
	if err := s.Nox_server_mapRWScriptData_504F90(wf0, nil); err != nil {
		t.Fatalf("write sd0: %v", err)
	}
	_ = wf0.Close()
	rf0, err := cryptfile.OpenFile(pNoData, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatalf("open sd0 read: %v", err)
	}
	if err := s.Nox_server_mapRWScriptData_504F90(rf0, nil); err != nil {
		t.Fatalf("read sd0: %v", err)
	}
	_ = rf0.Close()

	// 2) Write with has==1 (host) -> Read has==1.
	pFull := filepath.Join(dir, "sd1.bin")
	noxflags.SetGame(noxflags.GameHost)
	wf1, err := cryptfile.OpenFile(pFull, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatalf("open sd1 write: %v", err)
	}
	if err := s.Nox_server_mapRWScriptData_504F90(wf1, nil); err != nil {
		t.Fatalf("write sd1: %v", err)
	}
	_ = wf1.Close()
	rf1, err := cryptfile.OpenFile(pFull, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatalf("open sd1 read: %v", err)
	}
	if err := s.Nox_server_mapRWScriptData_504F90(rf1, nil); err != nil {
		t.Fatalf("read sd1: %v", err)
	}
	_ = rf1.Close()

	// 3) Read error paths: empty file (vers EOF), vers > 1, missing has byte, truncated vars.
	writeErrFile := func(name string, fn func(*cryptfile.CryptFile)) string {
		p := filepath.Join(dir, name)
		f, err := cryptfile.OpenFile(p, cryptfile.WriteOnly, -1)
		if err != nil {
			t.Fatalf("open %s: %v", name, err)
		}
		fn(f)
		_ = f.Close()
		return p
	}
	for _, p := range []string{
		writeErrFile("e_empty.bin", func(f *cryptfile.CryptFile) {}),
		writeErrFile("e_vers.bin", func(f *cryptfile.CryptFile) { f.WriteU16(2) }),
		writeErrFile("e_nohas.bin", func(f *cryptfile.CryptFile) { f.WriteU16(1) }),
		writeErrFile("e_truncvar.bin", func(f *cryptfile.CryptFile) { f.WriteU16(1); f.WriteU8(1) }),
	} {
		rf, err := cryptfile.OpenFile(p, cryptfile.ReadOnly, -1)
		if err != nil {
			t.Fatalf("open err file %s: %v", p, err)
		}
		if err := s.Nox_server_mapRWScriptData_504F90(rf, nil); err == nil {
			t.Fatalf("expected error reading %s", p)
		}
		_ = rf.Close()
	}
}
