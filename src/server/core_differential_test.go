package server

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/balance"
	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	"github.com/opennox/nat"
	ns4 "github.com/opennox/noxscript/ns/v4"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/internal/binfile"
)

type stubPlatform struct {
	seed int64
}

func (p stubPlatform) Ticks() time.Duration  { return 0 }
func (p stubPlatform) Sleep(time.Duration)   {}
func (p stubPlatform) TimeSeed() int64       { return p.seed }
func (p stubPlatform) RandInt() int          { return 0 }
func (p stubPlatform) RandSeed(int64)        {}
func (p stubPlatform) RandSeedTime()         {}

func TestDifferentialCompatAndSave(t *testing.T) {
	var nilTS *SystemTime
	if got := nilTS.Time(); !got.IsZero() {
		t.Fatalf("nil SystemTime.Time() = %v, want zero", got)
	}
	ts := SystemTime{
		Year:         2025,
		Month:        5,
		Day:          17,
		Hour:         12,
		Minute:       34,
		Second:       56,
		Milliseconds: 789,
	}
	gotTime := ts.Time()
	if gotTime.Year() != 2025 || gotTime.Month() != time.May || gotTime.Day() != 17 ||
		gotTime.Hour() != 12 || gotTime.Minute() != 34 || gotTime.Second() != 56 ||
		gotTime.Nanosecond() != 789*int(time.Millisecond) {
		t.Fatalf("SystemTime.Time() = %v", gotTime)
	}

	var nilSavePlayer *SavePlayerInfo
	if got := nilSavePlayer.PlayerClass(); got != 0 {
		t.Fatalf("nil SavePlayerInfo.PlayerClass() = %v, want 0", got)
	}
	var spi SavePlayerInfo
	spi.SetName("WizardOne")
	spi.PlayerClassVal = byte(player.Wizard)
	if spi.Name() != "WizardOne" || spi.PlayerClass() != player.Wizard {
		t.Fatalf("SavePlayerInfo = (%q, %v)", spi.Name(), spi.PlayerClass())
	}

	var sgi SaveGameInfo
	copy(sgi.PathBuf[:], "save/slot1.sav\x00tail")
	if got := sgi.Path(); got != "save/slot1.sav" {
		t.Fatalf("SaveGameInfo.Path() = %q", got)
	}
}

func TestDifferentialSettingsAndRandom(t *testing.T) {
	flags := ServerNoWarrior | ServerClosed
	if !flags.Has(ServerNoWarrior) || flags.Has(ServerPrivate) {
		t.Fatalf("ServerFlags.Has unexpected: %v", flags)
	}
	flags2 := Server2Flag1 | ServerLimitMaxRes
	if !flags2.Has(ServerLimitMaxRes) || flags2.Has(Server2Flag0) {
		t.Fatalf("ServerFlags2.Has unexpected: %v", flags2)
	}
	var st Settings
	st2 := st.Settings2()
	st2.Field48 = 0x12345678
	if st.Settings2().Field48 != 0x12345678 {
		t.Fatalf("Settings2 pointer mismatch")
	}

	var r serverRandom
	r.init(nil)
	r.Reset()
	_ = r.RandomColor3()

	r.init(stubPlatform{seed: 42})
	r.Reset()
	c1 := r.RandomColor3()
	r.Reset()
	c2 := r.RandomColor3()
	if c1 != c2 {
		t.Fatalf("deterministic RandomColor3 mismatch: %v != %v", c1, c2)
	}
	var _ platform.Platform = stubPlatform{}
}

func TestDifferentialGamedataAndStorage(t *testing.T) {
	saveGameFlags(t)
	origData := datapath.Data()
	t.Cleanup(func() {
		datapath.SetData(origData)
	})

	dir := t.TempDir()
	datapath.SetData(dir)

	var bal serverBalance
	if err := bal.Read(); err == nil {
		t.Fatalf("expected error reading missing gamedata")
	}

	yml := "hp:\n  SOLO: 250\n  ARENA: 150\narr: [10, 20, 30]\n"
	if err := os.WriteFile(filepath.Join(dir, "gamedata.yml"), []byte(yml), 0644); err != nil {
		t.Fatalf("write gamedata.yml: %v", err)
	}
	if err := bal.Read(); err != nil {
		t.Fatalf("Balance.Read: %v", err)
	}

	noxflags.ResetGame()
	if bal.Tag() != balance.TagArena || bal.Float("hp") != 150 {
		t.Fatalf("arena tag=%v hp=%v", bal.Tag(), bal.Float("hp"))
	}
	noxflags.SetGame(noxflags.GameModeCoop)
	if bal.Tag() != balance.TagSolo || bal.Float("hp") != 250 {
		t.Fatalf("solo tag=%v hp=%v", bal.Tag(), bal.Float("hp"))
	}
	if bal.FloatInd("arr", -1) != 0 || bal.FloatInd("arr", 10) != 0 || bal.FloatInd("arr", 1) != 20 {
		t.Fatalf("FloatInd unexpected: %v %v %v", bal.FloatInd("arr", -1), bal.FloatInd("arr", 10), bal.FloatInd("arr", 1))
	}
	bal.Free()
	if bal.file != nil {
		t.Fatalf("Balance.Free did not nil file")
	}

	// Storage
	var st serverStorage
	st.init()
	if st.Session("s1") == nil || st.Persistent("p1") == nil {
		t.Fatalf("global storage nil")
	}
	var pl Player
	pl.SetSerial("SER123")
	pl.SetName("Alice")
	if st.PlayerSession(&pl, "ps") == nil || st.PlayerPersistent(&pl, "pp") == nil {
		t.Fatalf("player storage nil")
	}
}

func TestDifferentialServerCoreHooksHTTPNAT(t *testing.T) {
	saveGameFlags(t)

	// New with explicit logger exercises the else branch in New.
	sm := strman.New()
	customLog := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := New(customLog, testPrinter{}, sm)
	t.Cleanup(func() {
		s.stopHTTP()
		s.stopNAT()
		s.Types.Free()
		s.Close()
	})
	if getServer(s.handle) != s {
		t.Fatalf("getServer mismatch")
	}
	if s.Strings() != sm {
		t.Fatalf("Strings mismatch")
	}

	// Exercise NetStr closures registered in New.
	noxflags.ResetGame()
	if s.NetStr.IsHost() || s.NetStr.IsFlag4() {
		t.Fatalf("unexpected NetStr flags when reset")
	}
	noxflags.SetGame(noxflags.GameHost | noxflags.GameFlag4)
	if !s.NetStr.IsHost() || !s.NetStr.IsFlag4() {
		t.Fatalf("expected NetStr flags true")
	}

	// Frame / TickRate / conversions.
	s.SetTickRate(30)
	s.SetInitialFrame()
	if s.Frame() != 1 {
		t.Fatalf("SetInitialFrame host = %d, want 1", s.Frame())
	}
	noxflags.UnsetGame(noxflags.GameHost)
	s.SetInitialFrame()
	if s.Frame() != 0 {
		t.Fatalf("SetInitialFrame client = %d, want 0", s.Frame())
	}
	s.IncFrame()
	s.SetFrame(60)
	if s.FrameTS() != 2*time.Second {
		t.Fatalf("FrameTS = %v, want 2s", s.FrameTS())
	}
	if s.SecToFrames(3) != 90 || s.SecToFramesF(1.5) != 45 || s.DurToFrames(500*time.Millisecond) != 15 {
		t.Fatalf("frame conversions mismatch")
	}
	if s.AsFrames(ns4.Infinite()) != 0 {
		t.Fatalf("AsFrames(Infinite) != 0")
	}
	if s.AsFrames(ns4.Frames(12)) != 12 {
		t.Fatalf("AsFrames(Frames(12)) != 12")
	}
	if s.AsFrames(ns4.Seconds(2)) != 60 {
		t.Fatalf("AsFrames(Seconds(2)) != 60")
	}

	// Update / Update2.
	if !s.Update() || !s.Update2() {
		t.Fatalf("nil update funcs should return true")
	}
	s.SetUpdateFunc(func() bool { return false })
	s.SetUpdateFunc2(func() bool { return false })
	if s.Update() || s.Update2() {
		t.Fatalf("false update funcs should return false")
	}
	s.SetUpdateFunc(func() bool { return true })
	s.SetUpdateFunc2(func() bool { return true })
	if !s.Update() || !s.Update2() {
		t.Fatalf("true update funcs should return true")
	}

	// TickHooks.
	var hookCalls, cbCalls int
	s.TickHook(func() { hookCalls++ })
	s.TickCallback(func() { cbCalls++ })
	s.RunTickHooks()
	s.RunTickHooks()
	if hookCalls != 2 || cbCalls != 1 {
		t.Fatalf("tick hooks=(%d,%d), want (2,1)", hookCalls, cbCalls)
	}

	// LoopSleep / QueueInLoop / RunLoopHooks / RateLimit / RateWait.
	s.LoopSleep(0)
	var ran atomic.Bool
	go s.QueueInLoop(context.Background(), func() {
		ran.Store(true)
	})
	s.LoopSleep(20 * time.Millisecond)
	if !ran.Load() {
		t.Fatalf("queued loop hook did not run")
	}
	// Cancelled context path of QueueInLoop.
	cctx, ccancel := context.WithCancel(context.Background())
	ccancel()
	s.QueueInLoop(cctx, func() {})
	s.RunLoopHooks()

	s.SetRateLimit(0)
	s.SetRateLimit(1000)
	s.RateWait()

	// Port helpers.
	s.SetServerPort(0)
	if s.ServerPort() != common.GamePort {
		t.Fatalf("default ServerPort = %d", s.ServerPort())
	}
	s.port = 0
	if s.ServerPort() != common.GamePort {
		t.Fatalf("zero port fallback = %d", s.ServerPort())
	}

	// HTTP service.
	if s.HTTP() == nil {
		t.Fatalf("HTTP mux nil")
	}
	// Grab an ephemeral free port.
	probe, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("probe listen: %v", err)
	}
	freePort := probe.Addr().(*net.TCPAddr).Port
	_ = probe.Close()

	s.SetServerPort(freePort)
	if s.HTTPPort() != freePort {
		t.Fatalf("HTTPPort = %d, want %d", s.HTTPPort(), freePort)
	}
	if err := s.startHTTP(); err != nil {
		t.Fatalf("startHTTP: %v", err)
	}
	// Calling startHTTP while already running is a no-op.
	if err := s.startHTTP(); err != nil {
		t.Fatalf("second startHTTP: %v", err)
	}
	// A second server binding the same port should fail.
	s2 := newTestServer(t)
	s2.SetServerPort(freePort)
	if err := s2.startHTTP(); err == nil {
		s2.stopHTTP()
		t.Fatalf("expected error binding occupied HTTP port")
	}
	s.stopHTTP()
	s.stopHTTP()

	// NAT service with deterministic mock seam.
	origNAT := natMapFunc
	t.Cleanup(func() { natMapFunc = origNAT })

	// Disabled / offline path.
	s.UseNAT = false
	s.startNAT()
	s.UseNAT = true
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameOnline)
	mapped := make(chan struct{})
	stopped := make(chan struct{})
	natMapFunc = func(ctx context.Context, ports []nat.Port) (func(), error) {
		close(mapped)
		return func() { close(stopped) }, nil
	}
	s.startNAT()
	<-mapped
	s.stopNAT()
	<-stopped
	s.stopNAT()
}

func makeAUDFile(t *testing.T, name string, flags uint16, dist int16, field20 uint8, samples int) File {
	t.Helper()
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, uint32(1))
	buf.WriteByte(byte(len(name)))
	buf.WriteString(name)
	_ = binary.Write(&buf, binary.LittleEndian, flags)
	buf.WriteByte(1) // field8
	_ = binary.Write(&buf, binary.LittleEndian, dist)
	buf.WriteByte(field20)
	buf.Write([]byte{0, 0, 0})
	for i := 0; i < samples; i++ {
		buf.WriteByte(1)
		buf.WriteByte('a')
	}
	buf.WriteByte(0)
	b := buf.Bytes()
	return binfile.NewMemFile(unsafe.Pointer(&b[0]), len(b))
}

func makeAVNTFile(t *testing.T, name string, field16 uint8, field20 uint8, samples int) File {
	t.Helper()
	var buf bytes.Buffer
	buf.WriteByte(byte(len(name)))
	buf.WriteString(name)
	buf.WriteByte(2)
	buf.WriteByte(field16)
	buf.WriteByte(4)
	buf.WriteByte(field20)
	buf.WriteByte(7)
	for i := 0; i < samples; i++ {
		buf.WriteByte(1)
		buf.WriteByte('x')
	}
	buf.WriteByte(0)
	buf.WriteByte(0) // terminator
	b := buf.Bytes()
	return binfile.NewMemFile(unsafe.Pointer(&b[0]), len(b))
}

func TestDifferentialAudioEventsAndHitSounds(t *testing.T) {
	saveGameFlags(t)
	s := newTestServer(t)

	sndName := sound.SoundHitWoodBreakable.String()
	snd2Name := sound.SoundHitMetalBreakable.String()
	// Uninitialized ReadAUD / ReadAVNT branches.
	if !s.Audio.ReadAUD(makeAUDFile(t, sndName, 0x5, 10, 2, 1)) {
		t.Fatalf("uninit ReadAUD failed")
	}
	if !s.Audio.ReadAVNT(makeAVNTFile(t, sndName, 0x10, 2, 1)) {
		t.Fatalf("uninit ReadAVNT failed")
	}

	s.Audio.Init(s)
	s.Audio.Init(s) // already inited branch

	sndID := sound.ByName(sndName)
	if sndID == 0 {
		t.Fatalf("%s sound ID not found", sndName)
	}
	if !s.Audio.ReadAUD(makeAUDFile(t, sndName, 0x7, 20, 2, 1)) {
		t.Fatalf("init ReadAUD failed")
	}
	if !s.Audio.ReadAVNT(makeAVNTFile(t, sndName, 0x10, 2, 1)) {
		t.Fatalf("init ReadAVNT failed")
	}
	if s.Audio.Flags(sndID) != 0x7 || s.Audio.MaxDist(sndID) != 300 || s.Audio.Field12(sndID) != 2 || s.Audio.Field20(sndID) != 2 {
		t.Fatalf("audio def fields unexpected: flags=%d dist=%d f12=%d f20=%d",
			s.Audio.Flags(sndID), s.Audio.MaxDist(sndID), s.Audio.Field12(sndID), s.Audio.Field20(sndID))
	}

	var traced int
	s.Audio.Trace = func(id sound.ID, obj *Object, pos *types.Pointf, kind int, code uint32) {
		traced++
	}
	var onSoundCalls int
	s.Audio.OnSound(func(id sound.ID, kind int, obj *Object, pos types.Pointf) {
		onSoundCalls++
	})

	// Queue delayed events while inAudio == false.
	obj := &Object{ObjFlags: 0, PosVec: types.Pointf{X: 10, Y: 20}}
	s.Audio.EventObj(sndID, obj, 1, 2)
	s.Audio.EventPos(sndID, types.Pointf{X: 30, Y: 40}, 3, 4)
	if onSoundCalls != 0 || traced != 2 {
		t.Fatalf("before Reset: onSound=%d traced=%d", onSoundCalls, traced)
	}

	// Reset replays delayed events and enters inAudio=true.
	s.Audio.Reset()
	if onSoundCalls != 2 {
		t.Fatalf("after Reset: onSound=%d, want 2", onSoundCalls)
	}

	// Guard branches in eventObj/eventPos and newAudioEventObj/Pos.
	noxflags.SetGame(noxflags.GameFlag20)
	s.Audio.EventObj(sndID, obj, 0, 0)
	s.Audio.EventPos(sndID, types.Pointf{}, 0, 0)
	s.Audio.newAudioEventObj(sndID, obj, 0, 0)
	s.Audio.newAudioEventPos(sndID, types.Pointf{}, 0, 0)
	noxflags.UnsetGame(noxflags.GameFlag20)

	s.Audio.EventObj(0, obj, 0, 0)
	s.Audio.EventObj(sndID, nil, 0, 0)
	s.Audio.EventPos(0, types.Pointf{}, 0, 0)
	s.Audio.newAudioEventObj(0, obj, 0, 0)
	s.Audio.newAudioEventPos(0, types.Pointf{}, 0, 0)

	// Quest player CheckXxx skip in eventObj.
	noxflags.SetGame(noxflags.GameModeQuest)
	var pl Player
	pl.PlayerInd = 2
	var pud PlayerUpdateData
	pud.Player = &pl
	pobj := &Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(&pud)}
	s.Players.playersXxx = 1 << 2
	prevSound := onSoundCalls
	s.Audio.EventObj(sndID, pobj, 0, 0)
	if onSoundCalls != prevSound {
		t.Fatalf("expected Quest CheckXxx player audio event to be skipped")
	}
	noxflags.UnsetGame(noxflags.GameModeQuest)

	// Destroyed object sets ev.Obj = nil.
	destObj := &Object{ObjFlags: object.FlagDestroyed}
	s.Audio.EventObj(sndID, destObj, 0, 0)

	// Exercise EachEvent and AddAudio / addToList branches:
	// First insert into empty list, then higher perc, lower perc (within <5 with 0x10 flag),
	// lower perc (>=5 diff), exceeding Field20 limit (2).
	e1 := &AudioEvent{Sound: sndID}
	e2 := &AudioEvent{Sound: sndID}
	e3 := &AudioEvent{Sound: sndID}
	e4 := &AudioEvent{Sound: sndID}
	e5 := &AudioEvent{Sound: sndID}
	s.Audio.AddAudio(e1, 50) // empty head
	s.Audio.AddAudio(e2, 80) // v7>=5 && v5>v6 -> insert at head
	s.Audio.AddAudio(e3, 78) // v7<5 && Field16&0x10 != 0 -> insert at head
	s.Audio.AddAudio(e4, 20) // walk past > Field20 (2) -> dropped
	// Also test a sound without Field16&0x10 to hit tail append (result == nil) and middle insert.
	snd2 := sound.ByName(snd2Name)
	s.Audio.ReadAUD(makeAUDFile(t, snd2Name, 0, 10, 3, 1))
	m1 := &AudioEvent{Sound: snd2}
	m2 := &AudioEvent{Sound: snd2}
	m3 := &AudioEvent{Sound: snd2}
	m4 := &AudioEvent{Sound: snd2}
	s.Audio.AddAudio(m1, 50)
	s.Audio.AddAudio(m2, 30) // walk to tail (result == nil)
	s.Audio.AddAudio(m3, 40) // insert in middle (result != v8)
	s.Audio.AddAudio(m4, 49) // v7<5 without 0x10 -> walks and exceeds Field20=3
	_ = e5

	var evCount int
	s.Audio.EachEvent(func(ev *AudioEvent) { evCount++ })
	if evCount == 0 {
		t.Fatalf("EachEvent saw 0 events")
	}
	var bmpCount int
	s.Audio.EachEventBitmap(func(ev *AudioEvent) { bmpCount++ })
	if bmpCount == 0 {
		t.Fatalf("EachEventBitmap saw 0 events")
	}
	s.Audio.ResetBitmap()

	// Exhaust 128-slot allocator to hit p == nil in both newAudioEventObj and newAudioEventPos.
	s.Audio.Reset()
	for i := 0; i < 130; i++ {
		s.Audio.newAudioEventObj(sndID, obj, 0, 0)
	}
	s.Audio.newAudioEventPos(sndID, types.Pointf{}, 0, 0)
	s.Audio.Free()
	s.Audio.Free() // already freed branch

	// Hit sounds (sound.go).
	s.Audio.Trace = func(id sound.ID, obj *Object, pos *types.Pointf, kind int, code uint32) {
		traced++
	}
	o1 := &Object{serverHandle: s.handle, Material: 0x8, Field131: 2}
	o2 := &Object{serverHandle: s.handle, Material: 0x20}
	s.Sub_533010(0x8, nil)
	s.Sub_533010(0x8, o1)
	s.Sub_533010(0x9999, o1) // unknown material
	s.Sub_532FE0(0x8, nil)
	s.Sub_532FE0(0x20, o1)
	s.Sub_532FE0(0x9999, o1)

	// Nox_xxx_soundDefaultDamageSound_532E20 branches:
	// 1) held weapon early return
	heldWep := &Object{serverHandle: s.handle, ObjClass: object.ClassWeapon, InvHolder: o2}
	if Nox_xxx_soundDefaultDamageSound_532E20(heldWep, o2) != 1 {
		t.Fatalf("held weapon return != 1")
	}
	// 2) non-matching Field131 / nil obj2 / 0x4000 material
	oBad := &Object{serverHandle: s.handle, Material: 0x8, Field131: 99}
	Nox_xxx_soundDefaultDamageSound_532E20(oBad, o2)
	Nox_xxx_soundDefaultDamageSound_532E20(o1, nil)
	// 3) breakable with HealthData.Max != 0 and sub_532FB0(mat) != 0
	var hp HealthData
	hp.Max = 10
	oBreak := &Object{serverHandle: s.handle, Material: 32, Field131: 10, HealthData: &hp}
	Nox_xxx_soundDefaultDamageSound_532E20(oBreak, o2)
	// 4) impact fallback (no HealthData or non-breakable mat)
	Nox_xxx_soundDefaultDamageSound_532E20(o1, o2)
	if sub_532F70(0) != 1 || sub_532F70(99) != 0 {
		t.Fatalf("sub_532F70 unexpected")
	}
	if sub_532FB0(64) != 1 || sub_532FB0(1) != 0 {
		t.Fatalf("sub_532FB0 unexpected")
	}
}

func TestDifferentialBuiltinAIActions(t *testing.T) {
	s := newTestServer(t)
	s.SetFrame(100)

	var md MonsterUpdateData
	md.AIStackInd = 0
	md.AIStack[0].Action = uint32(ai.ACTION_WAIT)
	md.AIStack[0].Args[0] = 100
	md.Field137 = 50
	u := &Object{serverHandle: s.handle, ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(&md)}

	// AIActionWait
	var waitAct AIActionWait
	if waitAct.Type() != ai.ACTION_WAIT {
		t.Fatalf("AIActionWait type mismatch")
	}
	waitAct.Start(u)
	waitAct.End(u)
	waitAct.Update(u) // frame 100 >= 100 -> pops
	md.AIStackInd = 0
	waitAct.Cancel(u)

	// AIActionWaitRel
	var waitRel AIActionWaitRel
	if waitRel.Type() != ai.ACTION_WAIT_RELATIVE {
		t.Fatalf("AIActionWaitRel type mismatch")
	}
	waitRel.Start(u)
	waitRel.End(u)
	md.AIStackInd = 0
	md.AIStack[0].Args[0] = 40 // 50+40=90 < 100 -> pops
	waitRel.Update(u)
	md.AIStackInd = 0
	waitRel.Cancel(u)

	// AIActionMorphIntoChest
	var morphIn AIActionMorphIntoChest
	if morphIn.Type() != ai.ACTION_MORPH_INTO_CHEST {
		t.Fatalf("AIActionMorphIntoChest type mismatch")
	}
	morphIn.Start(u)
	morphIn.End(u)
	morphIn.Cancel(u)
	md.AIStackInd = 0
	md.Field120_3 = 1
	morphIn.Update(u)
	if md.StatusFlags&object.MonStatusMorphed == 0 {
		t.Fatalf("expected MonStatusMorphed set")
	}

	// AIActionMorphBackToSelf
	var morphOut AIActionMorphBackToSelf
	if morphOut.Type() != ai.ACTION_MORPH_BACK_TO_SELF {
		t.Fatalf("AIActionMorphBackToSelf type mismatch")
	}
	morphOut.Start(u)
	morphOut.End(u)
	morphOut.Cancel(u)
	md.AIStackInd = 0
	md.Field120_3 = 1
	morphOut.Update(u)
	if md.StatusFlags&object.MonStatusMorphed != 0 {
		t.Fatalf("expected MonStatusMorphed cleared")
	}

	// AIActionDropObj & AIActionFindObj
	var dropAct AIActionDropObj
	if dropAct.Type() != ai.ACTION_DROP_OBJECT {
		t.Fatalf("AIActionDropObj type mismatch")
	}
	dropAct.Start(u)
	dropAct.Update(u)
	dropAct.End(u)
	dropAct.Cancel(u)

	var findAct AIActionFindObj
	if findAct.Type() != ai.ACTION_FIND_OBJECT {
		t.Fatalf("AIActionFindObj type mismatch")
	}
	findAct.Start(u)
	findAct.Update(u)
	findAct.End(u)
	findAct.Cancel(u)
}
