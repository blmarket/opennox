package server

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/noxnet/netxfer"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/internal/netstr"
)

type failingNetMsg struct{}

func (failingNetMsg) NetOp() netmsg.Op         { return netmsg.MSG_KEEP_ALIVE }
func (failingNetMsg) EncodeSize() int          { return 1 }
func (failingNetMsg) Encode([]byte) (int, error) { return 0, errors.New("encode fail") }
func (failingNetMsg) Decode([]byte) (int, error) { return 0, errors.New("decode fail") }

type unregisteredXferExt struct {
	Bad func()
}

func (*unregisteredXferExt) CBORType() string { return "Unregistered.Test" }

type stubSendStream struct {
	relCount   int
	unrelCount int
}

func (s *stubSendStream) String() string                                        { return "stub" }
func (s *stubSendStream) IsHost() bool                                          { return false }
func (s *stubSendStream) Player() ntype.PlayerInd                               { return 0 }
func (s *stubSendStream) IP() netip.Addr                                        { return netip.Addr{} }
func (s *stubSendStream) Addr() netip.AddrPort                                  { return netip.AddrPort{} }
func (s *stubSendStream) SendUnreliable([]byte, bool) (int, error)              { return 0, nil }
func (s *stubSendStream) SendUnreliableMsg(netmsg.Message, bool) (int, error)   { s.unrelCount++; return 1, nil }
func (s *stubSendStream) SendReliable([]byte) (int, error)                      { return 0, nil }
func (s *stubSendStream) SendReliableMsg(netmsg.Message) (int, error)           { s.relCount++; return 1, nil }
func (s *stubSendStream) ReliableInQueue(...netmsg.Op) int                      { return 0 }
func (s *stubSendStream) Flush() error                                          { return nil }
func (s *stubSendStream) FlushAndPoll() error                                   { return nil }
func (s *stubSendStream) SendCode6() int                                        { return 0 }
func (s *stubSendStream) SendClientClose()                                      {}
func (s *stubSendStream) SendServerClose()                                      {}

func TestDifferentialPlayersAndCamperAndCtrlBuf(t *testing.T) {
	saveGameFlags(t)
	origData := datapath.Data()
	t.Cleanup(func() { datapath.SetData(origData) })

	s := newTestServer(t)
	s.NetSendPacketXxx = func(a1 int, buf []byte, a4, a5, a6 int) int { return len(buf) }

	// Balance for CalcClassStats & Camper.Reset.
	dir := t.TempDir()
	datapath.SetData(dir)
	balYml := `BaseHealth: 100
BaseMana: 50
BaseSpeed: 10
BaseStrength: 20
WarriorMaxHealth: 150
WarriorMaxMana: 0
WarriorMaxSpeed: 12
WarriorMaxStrength: 30
WizardMaxHealth: 75
WizardMaxMana: 150
WizardMaxSpeed: 10
WizardMaxStrength: 15
ConjurerMaxHealth: 100
ConjurerMaxMana: 125
ConjurerMaxSpeed: 11
ConjurerMaxStrength: 20
CamperRadiusSq: 100
CamperStartTime: 10
CamperFadeTime: 20
`
	if err := os.WriteFile(filepath.Join(dir, "gamedata.yml"), []byte(balYml), 0644); err != nil {
		t.Fatalf("write gamedata.yml: %v", err)
	}
	if err := s.Balance.Read(); err != nil {
		t.Fatalf("Balance.Read: %v", err)
	}

	// Stats / Mult / SaveStats2 / LoadStats2 / DefaultStatMult / OnClassStats.
	s.Players.DefaultStatMult()
	s.Players.SaveStats2()
	s.OnClassStats(player.Warrior, ClassStats{Health: 2, Mana: 1, Speed: 1, Strength: 2})
	s.OnClassStats(player.Wizard, ClassStats{Health: 2, Mana: 2, Speed: 1, Strength: 1})
	s.OnClassStats(player.Conjurer, ClassStats{Health: 2, Mana: 2, Speed: 2, Strength: 1})
	s.Players.LoadStats2()
	s.CalcClassStats()

	if s.Players.BaseStats().Health != 100 ||
		s.Players.ClassStats(player.Warrior).Health != 450 ||
		s.Players.ClassStats(player.Wizard).Mana != 450 ||
		s.Players.ClassStats(player.Conjurer).Mana != 375 ||
		s.Players.ClassStats(player.Class(99)) != s.Players.BaseStats() {
		t.Fatalf("ClassStats mismatch")
	}
	if s.Players.ClassStatsMult(player.Warrior) == nil ||
		s.Players.ClassStatsMult(player.Wizard) == nil ||
		s.Players.ClassStatsMult(player.Conjurer) == nil ||
		s.Players.ClassStatsMult(player.Class(99)) != nil {
		t.Fatalf("ClassStatsMult mismatch")
	}

	// Empty serverPlayers queries.
	s.Players.ResetAll()
	if s.Players.First() != nil || s.Players.Next(nil) != nil || s.Players.FirstUnit() != nil ||
		s.Players.NextUnit(nil) != nil || s.Players.ByID(1) != nil || s.Players.ByInd(-1) != nil ||
		s.Players.ByInd(0) != nil || s.Players.ByIndRaw(-1) != nil || s.Players.HasUnits() ||
		len(s.Players.List()) != 0 || len(s.Players.ListUnits()) != 0 || s.Players.Count() != 0 ||
		len(s.Players.ListSlots()) != common.MaxPlayers || s.Players.IsHost(nil) || s.Players.AnyXxx() {
		t.Fatalf("empty serverPlayers checks failed")
	}
	// Non-player and nil-UpdateDataPlayer NextUnit checks.
	if s.Players.NextUnit(&Object{ObjClass: object.ClassMonster}) != nil {
		t.Fatalf("NextUnit non-player != nil")
	}
	if s.Players.NextUnit(&Object{ObjClass: object.ClassPlayer}) != nil {
		t.Fatalf("NextUnit nil ud != nil")
	}

	// Nil Player & PlayerInfo method checks.
	var nilPl *Player
	if nilPl.IsActive() || nilPl.Index() != -1 || nilPl.PlayerIndex() != -1 || nilPl.NetCode() != -1 ||
		nilPl.Gold() != 0 || nilPl.Pos() != (types.Pointf{}) || nilPl.CursorPos() != (types.Pointf{}) ||
		nilPl.Pos3632() != (types.Pointf{}) || nilPl.SObj() != nil || nilPl.Info() != nil ||
		nilPl.PlayerClass() != 0 || nilPl.CameraTarget() != nil || nilPl.ObserveTarget() != nil ||
		nilPl.dump() != nil {
		t.Fatalf("nil Player accessors unexpected")
	}
	nilPl.CameraUnlock()
	nilPl.CameraFollow(nil)
	nilPl.CameraToggle(nil)
	nilPl.Sub422140()

	var nilInfo *PlayerInfo
	if nilInfo.PlayerClass() != 0 || nilInfo.IsFemale() {
		t.Fatalf("nil PlayerInfo accessors unexpected")
	}

	// Create players, attach units, test iterators, CheckName, Host, Xxx, Minimap, Sub4E8210.
	p0 := s.Players.ResetInd(0)
	p0.NetCodeVal = 100
	p0.GoldVal = 500
	p0.Info().SetName("Hero")
	p0.Info().SetPlayerClass(player.Wizard)
	p0.Info().SetIsFemale(1)
	p0.Info().SetNameSuff(" Jr")
	p0.Info().SetField2235(11)
	p0.Info().SetField2239(22)
	p0.SetName("Hero")
	p0.SetSerial("SERIAL0")
	p0.SetField2096("F2096")
	copy(p0.SaveNameBuf[:], "hero.sav\x00")
	p0.SetCursorPos(image.Pt(10, 20))
	p0.SetPos3632(types.Ptf(30, 40))
	p0.InitColors()
	p0.Sub422140()
	if p0.C() == nil || p0.String() != `Player("Hero")` || !p0.IsActive() || p0.Index() != 0 ||
		p0.PlayerIndex() != 0 || p0.NetCode() != 100 || p0.Gold() != 500 ||
		p0.CursorPos() != types.Ptf(10, 20) || p0.Pos3632() != types.Ptf(30, 40) ||
		p0.OrigName() != "Hero" || p0.PlayerClass() != player.Wizard || p0.SaveName() != "hero.sav" ||
		p0.Serial() != "SERIAL0" || p0.Field2096() != "F2096" ||
		p0.Info().C() == nil || !p0.Info().IsFemale() || p0.Info().NameSuff() != " Jr" ||
		p0.Info().Field2235() != 11 || p0.Info().Field2239() != 22 ||
		p0.Info().Field2243() != 0 || p0.Info().Field2247() != 0 {
		t.Fatalf("Player/PlayerInfo fields mismatch")
	}
	if eq, arr := p0.ArmorData(); eq != 0 || arr == nil {
		t.Fatalf("ArmorData mismatch")
	}
	if eq, arr := p0.WeaponData(); eq != 0 || arr == nil {
		t.Fatalf("WeaponData mismatch")
	}

	var pud0 PlayerUpdateData
	pud0.Player = p0
	u0 := &Object{serverHandle: s.handle, ObjClass: object.ClassPlayer, PosVec: types.Ptf(100, 100), UpdateData: unsafe.Pointer(&pud0)}
	p0.PlayerUnit = u0
	if p0.Pos() != types.Ptf(100, 100) || p0.SObj() != u0 {
		t.Fatalf("Player unit Pos/SObj mismatch")
	}
	if _, err := json.Marshal(p0); err != nil {
		t.Fatalf("Player.MarshalJSON: %v", err)
	}

	// Camera / ObserveTarget.
	camObj := &Object{serverHandle: s.handle, PosVec: types.Ptf(50, 50)}
	p0.CameraToggle(camObj)
	if p0.CameraTarget() != camObj || p0.ObserveTarget() != nil {
		t.Fatalf("CameraToggle on mismatch")
	}
	p0.Field3680 = 2
	if p0.ObserveTarget() != camObj {
		t.Fatalf("ObserveTarget mismatch")
	}
	p0.CameraToggle(camObj)
	if p0.CameraTarget() != nil {
		t.Fatalf("CameraToggle off mismatch")
	}
	p0.Field3680 = 0

	// NewRaw existing ID + new IDs + CheckName duplicate resolution.
	if s.Players.NewRaw(100) != p0 {
		t.Fatalf("NewRaw existing ID mismatch")
	}
	p1 := s.Players.NewRaw(101)
	p1.Info().SetName("Hero")
	p1.SetName("Hero")
	s.Players.CheckName(p1)
	if p1.Name() != "Hero 2" {
		t.Fatalf("CheckName = %q, want Hero 2", p1.Name())
	}
	var pud1 PlayerUpdateData
	pud1.Player = p1
	u1 := &Object{serverHandle: s.handle, ObjClass: object.ClassPlayer, PosVec: types.Ptf(200, 200), UpdateData: unsafe.Pointer(&pud1)}
	p1.PlayerUnit = u1

	// ByInd, HasUnits, List, ListUnits, Count, FirstUnit/NextUnit, Each (early break + full).
	if s.Players.ByInd(0) != p0 || !s.Players.HasUnits() || len(s.Players.List()) != 2 ||
		len(s.Players.ListUnits()) != 2 || s.Players.Count() != 2 {
		t.Fatalf("serverPlayers active queries mismatch")
	}
	if s.Players.FirstUnit() != u0 || s.Players.NextUnit(u0) != u1 || s.Players.NextUnit(u1) != nil {
		t.Fatalf("FirstUnit/NextUnit mismatch")
	}
	var eachCnt int
	s.Players.Each(func(it *Player) bool { eachCnt++; return false })
	if eachCnt != 1 {
		t.Fatalf("Each early stop failed")
	}
	eachCnt = 0
	s.Players.Each(func(it *Player) bool { eachCnt++; return true })
	if eachCnt != 2 {
		t.Fatalf("Each full failed")
	}

	// EachReplaceable (empty, early stop, full consumption by clearing Field3680 bit 1).
	s.Players.EachReplaceable(func(it *Player) bool { t.Fatalf("should be empty"); return true })
	p0.Field3680 = 1
	p1.Field3680 = 1
	s.Players.EachReplaceable(func(it *Player) bool { return false })
	var repCnt int
	s.Players.EachReplaceable(func(it *Player) bool {
		repCnt++
		it.Field3680 &^= 1
		return true
	})
	if repCnt != 2 {
		t.Fatalf("EachReplaceable count = %d, want 2", repCnt)
	}

	// Host & SetXxx / CheckXxx / AnyXxx.
	s.Players.SetHost(p0, u0)
	if s.Players.Host() != p0 || s.Players.HostUnit() != u0 || !s.Players.IsHost(p0) || s.Players.IsHost(p1) {
		t.Fatalf("Host helpers mismatch")
	}
	if s.Players.CheckXxx(nil) || s.Players.CheckXxx(&Object{ObjClass: object.ClassMonster}) {
		t.Fatalf("CheckXxx invalid obj should be false")
	}
	s.Players.SetXxx(u0, 1)
	if !s.Players.CheckXxx(u0) || !s.Players.AnyXxx() {
		t.Fatalf("SetXxx(1) failed")
	}
	s.Players.SetXxx(u0, 0)
	if s.Players.CheckXxx(u0) || s.Players.AnyXxx() {
		t.Fatalf("SetXxx(0) failed")
	}

	// Minimap mark / unmark / Sub_4172C0.
	mObj1 := &Object{serverHandle: s.handle}
	mObj2 := &Object{serverHandle: s.handle}
	mObj3 := &Object{serverHandle: s.handle}
	if s.Players.Nox_xxx_netMarkMinimapObject_417190(-1, mObj1, 1) != 0 ||
		s.Players.Nox_xxx_netMarkMinimapObject_417190(0, nil, 1) != 0 {
		t.Fatalf("MarkMinimap invalid args should return 0")
	}
	if s.Players.Sub_4172C0(-1) != nil || s.Players.Sub_4172C0(0) != nil {
		t.Fatalf("Sub_4172C0 invalid/empty should return nil")
	}
	// Mark mObj1 (empty list), mark mObj1 again (head match), mark mObj2 (circular prepend), mark mObj1 again (loop match).
	if s.Players.Nox_xxx_netMarkMinimapObject_417190(0, mObj1, 1) != 1 ||
		s.Players.Nox_xxx_netMarkMinimapObject_417190(0, mObj1, 2) != 1 ||
		s.Players.Nox_xxx_netMarkMinimapObject_417190(0, mObj2, 1) != 1 ||
		s.Players.Nox_xxx_netMarkMinimapObject_417190(0, mObj1, 4) != 1 {
		t.Fatalf("MarkMinimap failed")
	}
	if got := s.Players.Sub_4172C0(0); got == nil {
		t.Fatalf("Sub_4172C0 returned nil")
	}
	// Unmark invalid args, missing object, partial flag clear, full removal of head & non-head & last item.
	if s.Players.Nox_xxx_netUnmarkMinimapObj_417300(-1, mObj1, 1) != 0 ||
		s.Players.Nox_xxx_netUnmarkMinimapObj_417300(0, nil, 1) != 0 ||
		s.Players.Nox_xxx_netUnmarkMinimapObj_417300(1, mObj1, 1) != 0 ||
		s.Players.Nox_xxx_netUnmarkMinimapObj_417300(0, mObj3, 1) != 0 {
		t.Fatalf("UnmarkMinimap invalid/missing should return 0")
	}
	if s.Players.Nox_xxx_netUnmarkMinimapObj_417300(0, mObj1, 1) != 0 {
		t.Fatalf("partial flag unmark should return 0")
	}
	// Test nil Field8 break branch in UnmarkMinimapObj.
	p1.Field4580 = &MinimapItem{Field4: mObj2, Field8: nil}
	if s.Players.Nox_xxx_netUnmarkMinimapObj_417300(1, mObj3, 1) != 0 {
		t.Fatalf("nil Field8 unmark should return 0")
	}
	p1.Field4580 = nil

	// Unmark mObj1 completely (removing one of two items), then mObj2 via Unmark4All (removing last item).
	if s.Players.Nox_xxx_netUnmarkMinimapObj_417300(0, mObj1, 0xFF) != 1 {
		t.Fatalf("full unmark mObj1 failed")
	}
	s.Players.Nox_xxx_netMinimapUnmark4All_417430(mObj2)
	// Also test removing head when >1 items remain.
	s.Players.Nox_xxx_netMarkMinimapObject_417190(0, mObj1, 1)
	s.Players.Nox_xxx_netMarkMinimapObject_417190(0, mObj2, 1)
	headObj := p0.Field4580.Field4
	s.Players.Nox_xxx_netUnmarkMinimapSpec_417470(headObj, 1)
	s.Players.Nox_xxx_netMinimapUnmark4All_417430(mObj1)
	s.Players.Nox_xxx_netMinimapUnmark4All_417430(mObj2)

	// Sub4E8210: nil Field77 -> false, then populated Field77 -> true.
	if _, ok := s.Sub4E8210(u0); ok {
		t.Fatalf("Sub4E8210 expected false when Field77 nil")
	}
	var score uint32 = 5
	node := &Object{PosVec: types.Ptf(150, 150), CollideData: unsafe.Pointer(&score)}
	pud1.Field77 = unsafe.Pointer(node)
	s.Walls.Init()
	t.Cleanup(func() { s.Walls.Free() })
	if _, ok := s.Sub4E8210(u0); !ok {
		t.Fatalf("Sub4E8210 expected true")
	}

	// Camper.Reset & Camper.Update (dead skip, standing still -> camping on with bell, then moved & faded -> camping off).
	s.Players.Camper.Reset()
	u1.ObjFlags |= object.FlagDead
	pud0.Field62 = 100
	pud0.Field63 = 100
	s.SetFrame(20)
	s.Players.Camper.Update() // LastCheck=20, Field64=20, IsCamping becomes 1
	if pud0.IsCamping != 1 {
		t.Fatalf("expected IsCamping == 1")
	}
	// Move far away and advance past StartTime + FadeTime so LastCheck - Field64 > FadeTime -> IsCamping becomes 0.
	u0.PosVec = types.Ptf(500, 500)
	s.SetFrame(60)
	s.Players.Camper.Update()
	if pud0.IsCamping != 0 {
		t.Fatalf("expected IsCamping == 0")
	}
	u1.ObjFlags &^= object.FlagDead

	// Player ctrlbuf.
	if s.Players.Control.Player(0) == nil {
		t.Fatalf("Control.Player(0) nil")
	}

	// Exhaust all 32 player slots to hit NewRaw returning nil.
	for i := 0; i < common.MaxPlayers; i++ {
		_ = s.Players.NewRaw(1000 + i)
	}
	if s.Players.NewRaw(99999) != nil {
		t.Fatalf("expected NewRaw nil when full")
	}
}

func TestDifferentialTeams(t *testing.T) {
	saveGameFlags(t)
	s := newTestServer(t)
	s.NetSendPacketXxx = func(a1 int, buf []byte, a4, a5, a6 int) int { return len(buf) }

	var hookCalls int
	s.Teams.OnCreateOrRemove(func() { hookCalls++ })

	// Nil Team / ObjectTeam guards.
	var nilTeam *Team
	if nilTeam.Ind() != 0 || nilTeam.Ind60() != 0 || nilTeam.Active() || nilTeam.dump() != nil {
		t.Fatalf("nil Team accessors unexpected")
	}
	if s.Teams.Next(nil) != nil || s.Teams.GetTeamColor(nil) != nil || s.Teams.ByID(1) != nil || s.Teams.ByXxx(1) != nil {
		t.Fatalf("empty serverTeams queries unexpected")
	}
	var ot1, ot2 ObjectTeam
	if ot1.Has() || ot1.C() == nil || ot1.SameAs(nil) || ot1.SameAs(&ot2) {
		t.Fatalf("empty ObjectTeam unexpected")
	}
	ot1.ID = 1
	ot2.ID = 1
	if !ot1.Has() || !ot1.SameAs(&ot2) {
		t.Fatalf("populated ObjectTeam unexpected")
	}

	// Create teams, GetOrCreate, TeamTitle, GetTeamColor, Teams, ByXxx, ByID, SetNameAnd68, MarshalJSON, Reset.
	t1 := s.Teams.GetOrCreate(0)
	if t1 == nil || t1.C() == nil || !t1.Active() || t1.ID() != 1 || t1.Ind() != 1 {
		t.Fatalf("Create team 1 failed")
	}
	if s.Teams.GetOrCreate(1) != t1 {
		t.Fatalf("GetOrCreate existing failed")
	}
	t1.field_60 = 42
	t1.SetNameAnd68("RedTeam", 7)
	if t1.Name() != "RedTeam" || s.Teams.ByXxx(42) != t1 || s.Teams.ByID(1) != t1 {
		t.Fatalf("Team lookup/name failed")
	}
	if _, err := json.Marshal(t1); err != nil {
		t.Fatalf("Team.MarshalJSON: %v", err)
	}
	if s.Teams.GetTeamColor(t1) == nil || s.Teams.TeamTitle(TeamRed) == "" || s.Teams.TeamTitle(TeamColor(99)) == "" {
		t.Fatalf("TeamColor/Title failed")
	}
	t1.ColorInd = TeamColor(99)
	if s.Teams.GetTeamColor(t1) != nil {
		t.Fatalf("unknown TeamColor should return nil")
	}

	// TeamChangeLessons & TeamsResetYyy (non-host vs host).
	s.TeamChangeLessons(nil, 5)
	noxflags.ResetGame()
	s.TeamChangeLessons(t1, 10)
	if t1.Lessons != 10 {
		t.Fatalf("TeamChangeLessons non-host failed")
	}
	if s.TeamsResetYyy() != 0 {
		t.Fatalf("TeamsResetYyy non-host != 0")
	}
	noxflags.SetGame(noxflags.GameHost)
	s.TeamChangeLessons(t1, 20)
	if s.TeamsResetYyy() == 0 {
		t.Fatalf("TeamsResetYyy host == 0")
	}

	// Fill all remaining teams to test Max, exceeding Create, getInactive nil, getFreeID 0.
	for s.Teams.Count() < s.Teams.Max() {
		if s.Teams.Create(0) == nil {
			t.Fatalf("Create failed before Max")
		}
	}
	if len(s.Teams.Teams()) != s.Teams.Max() {
		t.Fatalf("Teams len mismatch")
	}
	if s.Teams.Create(0) != nil {
		t.Fatalf("Create past Max should return nil")
	}
	if tm, idx := s.Teams.getInactive(); tm != nil || idx != -1 {
		t.Fatalf("getInactive full unexpected")
	}
	if id := s.Teams.getFreeID(); id != 0 {
		t.Fatalf("getFreeID full = %d, want 0", id)
	}
	t1.Reset()
	s.TeamsReset()
	if hookCalls == 0 {
		t.Fatalf("OnCreateOrRemove never fired")
	}
}

func TestDifferentialNetworkAndXferAndMapSend(t *testing.T) {
	saveGameFlags(t)
	origData := datapath.Data()
	origExt := natExternalIPFunc
	origInt := natInternalIPsFunc
	origNAT := natMapFunc
	t.Cleanup(func() {
		datapath.SetData(origData)
		natExternalIPFunc = origExt
		natInternalIPsFunc = origInt
		natMapFunc = origNAT
	})

	s := newTestServer(t)
	s.SetTickRate(30)
	s.NetList.Init()
	t.Cleanup(func() {
		s.Nox_server_netCloseHandler_4DEC60()
		s.NetList.Free()
	})
	var sentPackets int
	s.NetSendPacketXxx = func(a1 int, buf []byte, a4, a5, a6 int) int {
		sentPackets++
		return len(buf)
	}

	// Pick free UDP/TCP port for Listen & StartServices.
	pc, err := net.ListenPacket("udp4", ":0")
	if err != nil {
		t.Fatalf("probe udp: %v", err)
	}
	udpPort := pc.LocalAddr().(*net.UDPAddr).Port
	_ = pc.Close()

	// Listen error path: nil options.
	if err := s.Listen(context.Background(), nil); err == nil {
		t.Fatalf("expected Listen error on nil options")
	}

	// Listen success path 1: natExternalIPFunc succeeds.
	natExternalIPFunc = func(ctx context.Context) (net.IP, error) {
		return net.IPv4(1, 2, 3, 4), nil
	}
	if err := s.Listen(context.Background(), &netstr.Options{Port: udpPort, Max: 4}); err != nil {
		t.Fatalf("Listen ext IP: %v", err)
	}
	if s.GetOwnIP() != "1.2.3.4" || s.OwnIP != netip.MustParseAddr("1.2.3.4") {
		t.Fatalf("GetOwnIP = %q", s.GetOwnIP())
	}
	// GetExtIP on host conn vs non-host conn.
	if got := s.GetExtIP(s.NetStr.Host()); got != s.OwnIP {
		t.Fatalf("GetExtIP(host) = %v, want %v", got, s.OwnIP)
	}
	if got := s.GetExtIP(s.NetStr.ConnByPlayerInd(0)); got.IsValid() {
		// Unconnected non-host conn returns invalid addr, just checking branch execution.
	}
	s.lis.Close()

	// Listen success path 2: ExternalIP fails, InternalIPs succeeds.
	natExternalIPFunc = func(ctx context.Context) (net.IP, error) {
		return nil, errors.New("no upnp")
	}
	natInternalIPsFunc = func(ctx context.Context) ([]*net.IPNet, error) {
		return []*net.IPNet{{IP: net.IPv4(10, 0, 0, 5)}}, nil
	}
	if err := s.Listen(context.Background(), &netstr.Options{Port: udpPort, Max: 4}); err != nil {
		t.Fatalf("Listen int IP: %v", err)
	}
	if s.GetOwnIP() != "10.0.0.5" {
		t.Fatalf("GetOwnIP fallback = %q", s.GetOwnIP())
	}

	// StartServices: dedicated=true, dedicated=false, and startHTTP error branch.
	s.UseNAT = false
	probeTCP, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("probe tcp: %v", err)
	}
	tcpPort := probeTCP.Addr().(*net.TCPAddr).Port
	_ = probeTCP.Close()
	s.SetServerPort(tcpPort)
	if err := s.StartServices(true); err != nil {
		t.Fatalf("StartServices(true): %v", err)
	}
	if err := s.StartServices(false); err != nil {
		t.Fatalf("StartServices(false): %v", err)
	}
	s2 := newTestServer(t)
	s2.SetServerPort(tcpPort)
	if err := s2.StartServices(false); err == nil {
		s2.stopHTTP()
		t.Fatalf("expected StartServices error on occupied HTTP port")
	}

	// Nox_xxx_netStructReadPackets2_4DEC50, Nox_xxx_netSendBySock_4DDDC0, Nox_server_netMaybeSendInitialPackets_4DEB30.
	s.Nox_xxx_netStructReadPackets2_4DEC50(0)
	s.NetList.AddToMsgListCli(0, netlist.Kind1, []byte{1, 2, 3})
	s.Nox_xxx_netSendBySock_4DDDC0(0) // sends queued bytes
	s.Nox_xxx_netSendBySock_4DDDC0(0) // empty queue -> hits len(data)==0 return
	s.Nox_server_netMaybeSendInitialPackets_4DEB30()

	// NetSendMsgXxx0 / NetSendMsgXxx1 panic paths on failing encoder.
	for _, fn := range []func(){
		func() { s.NetSendMsgXxx0(0, failingNetMsg{}, 0, 1) },
		func() { s.NetSendMsgXxx1(0, failingNetMsg{}, 0, 1) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("expected panic on failingNetMsg")
				}
			}()
			fn()
		}()
	}

	// Setup active players & units for packet/FX/report methods.
	p0 := s.Players.ResetInd(0)
	p0.NetCodeVal = 50
	p0.Info().SetName("P0")
	p0.SetName("P0")
	p0.Info().SetPlayerClass(player.Warrior)
	p0.Field10 = 300
	p0.Field12 = 300
	p0.Pos3632Vec = types.Ptf(100, 100)
	var pud0 PlayerUpdateData
	pud0.Player = p0
	u0 := &Object{serverHandle: s.handle, NetCode: 50, TypeInd: 1, ObjClass: object.ClassPlayer, PosVec: types.Ptf(100, 100), UpdateData: unsafe.Pointer(&pud0)}
	p0.PlayerUnit = u0

	p1 := s.Players.ResetInd(1)
	p1.NetCodeVal = 51
	p1.SetName("P1")
	p1.Info().SetPlayerClass(player.Class(99)) // invalid class for NetStatsMultiplier nil stats branch
	p1.Field10 = 300
	p1.Field12 = 300
	p1.Field3680 = 1
	p1.CameraFollowObj = &Object{PosVec: types.Ptf(100, 100)}
	var pud1 PlayerUpdateData
	pud1.Player = p1
	u1 := &Object{serverHandle: s.handle, NetCode: 51, ObjClass: object.ClassPlayer, PosVec: types.Ptf(900, 900), UpdateData: unsafe.Pointer(&pud1)}
	p1.PlayerUnit = u1

	// Inactive/nil-unit player for Nox_xxx_netKillChat_528D00 skip.
	p2 := s.Players.ResetInd(2)
	p2.PlayerUnit = nil

	// OnPacketOpSub: every switch case + error branches + unknown op.
	if n, ok, err := s.OnPacketOpSub(0, netmsg.MSG_KEEP_ALIVE, []byte{byte(netmsg.MSG_KEEP_ALIVE)}, p0, u0); n != 1 || !ok || err != nil {
		t.Fatalf("KEEP_ALIVE failed")
	}
	if n, ok, err := s.OnPacketOpSub(0, 0x26, []byte{0x26, 0}, p0, u0); n != 2 || !ok || err != nil {
		t.Fatalf("0x26 failed")
	}
	if _, _, err := s.OnPacketOpSub(0, netmsg.MSG_MOUSE, []byte{byte(netmsg.MSG_MOUSE)}, p0, u0); err == nil {
		t.Fatalf("short MSG_MOUSE should error")
	}
	mouseBuf := make([]byte, 5)
	mouseBuf[0] = byte(netmsg.MSG_MOUSE)
	binary.LittleEndian.PutUint16(mouseBuf[1:], 123)
	binary.LittleEndian.PutUint16(mouseBuf[3:], 456)
	if n, ok, err := s.OnPacketOpSub(0, netmsg.MSG_MOUSE, mouseBuf, p0, u0); !ok || err != nil || n != 5 || p0.CursorVec != image.Pt(123, 456) {
		t.Fatalf("MSG_MOUSE failed: n=%d ok=%v err=%v cur=%v", n, ok, err, p0.CursorVec)
	}

	// MSG_PLAYER_INPUT: Field3680&0x10 == 0 (skip) and != 0 (decode with DataSize==0 and DataSize!=0).
	ctrlPayload := []byte{
		byte(player.CCMoveForward), 0, 0, 0, // DataSize == 0
		byte(player.CCSpellGestureUpperRight), 0, 0, 0, // check another ctrl
	}
	// Find a CtrlCode with DataSize() > 0 to hit the sz != 0 branch in netDecodePlayerInput.
	for c := player.CtrlCode(0); c < 64; c++ {
		if sz := c.DataSize(); sz > 0 {
			ctrlPayload = append(ctrlPayload, byte(c), 0, 0, 0)
			for k := 0; k < sz; k++ {
				ctrlPayload = append(ctrlPayload, byte(k+1))
			}
			break
		}
	}
	inpBuf := append([]byte{byte(netmsg.MSG_PLAYER_INPUT), byte(len(ctrlPayload))}, ctrlPayload...)
	if _, ok, err := s.OnPacketOpSub(0, netmsg.MSG_PLAYER_INPUT, inpBuf, p0, u0); !ok || err != nil {
		t.Fatalf("MSG_PLAYER_INPUT skip failed")
	}
	p0.Field3680 |= 0x10
	if _, ok, err := s.OnPacketOpSub(0, netmsg.MSG_PLAYER_INPUT, inpBuf, p0, u0); !ok || err != nil {
		t.Fatalf("MSG_PLAYER_INPUT decode failed")
	}
	p0.Field3680 &^= 0x10

	// MSG_IMPORTANT: short & valid.
	if _, _, err := s.OnPacketOpSub(0, netmsg.MSG_IMPORTANT, []byte{byte(netmsg.MSG_IMPORTANT), 1}, p0, u0); err == nil {
		t.Fatalf("short MSG_IMPORTANT should error")
	}
	if n, ok, err := s.OnPacketOpSub(0, netmsg.MSG_IMPORTANT, []byte{byte(netmsg.MSG_IMPORTANT), 1, 2, 3, 4}, p0, u0); n != 5 || !ok || err != nil {
		t.Fatalf("MSG_IMPORTANT failed")
	}

	// MSG_CANCEL_MAP, MSG_RECEIVED_MAP.
	s.MapSend.Reset()
	if _, ok, err := s.OnPacketOpSub(0, netmsg.MSG_CANCEL_MAP, []byte{byte(netmsg.MSG_CANCEL_MAP)}, p0, u0); !ok || err != nil {
		t.Fatalf("MSG_CANCEL_MAP failed")
	}
	if _, ok, err := s.OnPacketOpSub(0, netmsg.MSG_RECEIVED_MAP, []byte{byte(netmsg.MSG_RECEIVED_MAP)}, p0, u0); !ok || err != nil || p0.Field3676 != 3 {
		t.Fatalf("MSG_RECEIVED_MAP failed")
	}

	// MSG_XFER_MSG: short error & valid decode.
	if _, _, err := s.OnPacketOpSub(0, netmsg.MSG_XFER_MSG, []byte{byte(netmsg.MSG_XFER_MSG)}, p0, u0); err == nil {
		t.Fatalf("short MSG_XFER_MSG should error")
	}
	xferBytes, err := netmsg.Append(nil, &netxfer.MsgXfer{Msg: &netxfer.MsgDone{RecvID: 1}})
	if err != nil {
		t.Fatalf("encode MsgXfer: %v", err)
	}
	if _, ok, err := s.OnPacketOpSub(0, netmsg.MSG_XFER_MSG, xferBytes, p0, u0); !ok || err != nil {
		t.Fatalf("MSG_XFER_MSG valid failed: %v", err)
	}
	// Unknown op.
	if n, ok, err := s.OnPacketOpSub(0, netmsg.Op(0xFF), []byte{0xFF}, p0, u0); n != 0 || ok || err != nil {
		t.Fatalf("unknown op mismatch")
	}

	// NetInformTextMsg, NetPriMsgToPlayer, NetPrintCompToAll.
	if s.NetInformTextMsg(-1, 0, 0) {
		t.Fatalf("NetInformTextMsg(-1) should be false")
	}
	s.NetInformTextMsg(0, 0, 123)
	s.NetInformTextMsg(0, 17, 0)
	if !s.NetInformTextMsg(0, 99, 0) {
		t.Fatalf("NetInformTextMsg default should be true")
	}
	s.NetPriMsgToPlayer(nil, "a", 0)
	for i := 0; i <= 3; i++ {
		s.NetPrintCompToAll(i)
	}

	// Team/Music/Harpoon/Shield/Fade/Lesson/ScriptMsg/Chat/Gauntlet/Quit/Ball/Sight/Shadows/Wall/Vote/FX/Stats/Order/Camping/Poison/Exp/Anim/XStatus.
	tm := s.Teams.Create(1)
	s.NetTeamRemove(tm)
	s.NetTeamChangeLessons(tm, 5)
	s.SendTeamPacket(0x09)
	s.NetMusic(1, 100)
	s.NetMusicPushEvent()
	s.NetMusicPopEvent()
	s.NetMusicEvent()
	s.NetHarpoonAttach(u0, u1)
	s.NetHarpoonBreak(u0, u1)
	noxflags.SetGame(noxflags.GameFlag28)
	s.Nox_xxx_netFxShield_0_4D9200(0, u0)
	noxflags.UnsetGame(noxflags.GameFlag28)
	s.Nox_xxx_netMsgFadeBegin_4D9800(true, true)
	s.Nox_xxx_netReportLesson_4D8EF0(u0)
	s.Nox_xxx_netScriptMessageKill_4D9760(&Object{ObjClass: object.ClassMonster})
	s.Nox_xxx_netScriptMessageKill_4D9760(u0)
	s.Nox_xxx_netKillChat_528D00(u0)
	s.Nox_xxx_sendGauntlet_4DCF80(0, 1)
	s.NetSendServerQuit()
	s.Nox_xxx_netSendBallStatus_4D95F0(0, 1, 2)
	s.Nox_xxx_netObjectOutOfSight_528A60(0, u0)
	s.Nox_xxx_netObjectInShadows_528A90(0, u0)
	wl := &Wall{Field10: 7}
	s.Nox_xxx_wallSendDestroyed_4DF0A0(wl, 0)
	s.Nox_xxx_wallSendDestroyed_4DF0A0(wl, 32)
	s.Sub_507190(0, 1)
	s.Sub_4D6A20(0, u0)
	s.Sub_4D7280(0, true)
	s.Sub_4D7280(0, false)

	s.Nox_xxx_netSendPointFx_522FF0(netmsg.MSG_FX_SMOKE_BLAST, types.Ptf(100, 100))
	s.Nox_xxx_netSparkExplosionFx_5231B0(types.Ptf(100, 100), 3)
	s.Nox_xxx_netSendFxGreenBolt_523790(image.Pt(90, 90), image.Pt(110, 110), 5)
	s.Nox_xxx_netSendVampFx_523270(netmsg.MSG_FX_DRAIN_MANA, image.Pt(90, 90), image.Pt(110, 110), 5)
	// Nox_xxx_netSendRayFx_5232F0 / Nox_xxx_servCode_523340: cover all outcode quadrants (<, >, X/Y swap).
	s.Nox_xxx_netSendRayFx_5232F0(netmsg.MSG_FX_LIGHTNING, image.Pt(90, 90), image.Pt(110, 110))
	s.Nox_xxx_netSendRayFx_5232F0(netmsg.MSG_FX_LIGHTNING, image.Pt(1000, 1000), image.Pt(-1000, -1000))
	s.Nox_xxx_netSendRayFx_5232F0(netmsg.MSG_FX_LIGHTNING, image.Pt(-1000, -1000), image.Pt(1000, 1000))

	s.Nox_xxx_earthquakeSend_4D9110(types.Ptf(100, 100), 10)
	if s.NetStatsMultiplier(nil) != 0 || s.NetStatsMultiplier(u1) != 0 || s.NetStatsMultiplier(u0) == 0 {
		t.Fatalf("NetStatsMultiplier mismatch")
	}
	s.Nox_xxx_orderUnitLocal_500C70(0, 2)
	pud0.IsCamping = 1
	s.Sub_4D7E50(&Object{ObjClass: object.ClassMonster})
	s.Sub_4D7EA0()
	s.Nox_xxx_netReportObjectPoison_4D7F40(u0, u1, 5)
	s.NetReportExperience(&Object{ObjClass: object.ClassMonster})
	s.NetReportExperience(u0)
	s.Nox_xxx_netReportAnimFrame_4D81F0(0, u0)
	s.nox_xxx_netReportXStatus_4D8230(0, u0)

	// Network Xfer (network_xfer.go).
	var stubStream stubSendStream
	xc := XferConn{Conn: &stubStream}
	_ = xc.SendReliable(&netxfer.MsgXfer{Msg: &netxfer.MsgDone{RecvID: 1}})
	_ = xc.SendUnreliable(&netxfer.MsgXfer{Msg: &netxfer.MsgDone{RecvID: 1}})
	if stubStream.relCount != 1 || stubStream.unrelCount != 1 {
		t.Fatalf("XferConn send counts mismatch")
	}
	if s.NetXferSend(0, netxfer.Data{}, nil, nil) {
		t.Fatalf("empty NetXferSend should return false")
	}
	// Host without GameClient -> false.
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost)
	if s.NetXferSend(0, netxfer.Data{Data: []byte("abc")}, nil, nil) {
		t.Fatalf("host without client should return false")
	}
	// Host + Client local send via NetXferSendHost.
	noxflags.SetGame(noxflags.GameClient)
	var localGot netxfer.Data
	s.NetXferLocal = func(data netxfer.Data) { localGot = data }
	if !s.NetXferSendHost(netxfer.Data{Action: NetXferMOTD, Data: []byte("hi")}, nil, nil) || string(localGot.Data) != "hi" {
		t.Fatalf("NetXferSendHost failed")
	}
	// Host + Client remote player send (pli != HostPlayerIndex).
	_ = s.NetXferSend(0, netxfer.Data{Action: NetXferMOTD, Data: []byte("remote")}, nil, nil)
	// Non-host client send via s.ClientConn().
	noxflags.UnsetGame(noxflags.GameHost)
	cli, err := s.NetStr.NewClient(&netstr.Options{Port: 0, Max: 1})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	t.Cleanup(func() { _ = cli.Close() })
	s.ClientConn = func() *netstr.Client { return cli }
	_ = s.NetXferSend(0, netxfer.Data{Action: NetXferMOTD, Data: []byte("cli")}, nil, nil)
	noxflags.SetGame(noxflags.GameHost)

	// NetXferSendExt: empty, valid, and unregistered panic.
	if !s.NetXferSendExt(0) {
		t.Fatalf("empty NetXferSendExt should return true")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected panic encoding unregistered NetXferExt")
			}
		}()
		s.NetXferSendExt(0, &unregisteredXferExt{})
	}()

	// NetXferHandle, OnXferExt, appendIncomingXfer, AsXferColor, XferColor, netSendObjectLabel.
	var extSeen int
	s.OnXferExt(func(ind ntype.PlayerInd, m NetXferExt) { extSeen++ })
	s.ObjectByNetCode = func(code int) *Object {
		if code == 50 {
			return u0
		}
		return nil
	}
	if s.NetXferHandle(0, netxfer.Data{Action: NetXferMOTD}) {
		t.Fatalf("non-ext action should return false")
	}
	// Bad CBOR bytes logs error safely.
	if !s.NetXferHandle(0, netxfer.Data{Action: NetXferExtOpenNox, Type: NetXferExtCBORType, Data: []byte{0xFF, 0xFF}}) {
		t.Fatalf("ext CBOR action should return true")
	}
	// Round-trip XferObjectSetLabel with color & nil color.
	if AsXferColor(nil) != nil || (*XferColor)(nil).Color() != nil {
		t.Fatalf("nil XferColor conversion unexpected")
	}
	s.netSendObjectLabel(u0, "BossLabel", color.NRGBA{R: 1, G: 2, B: 3, A: 255})
	cborData, err := netXferCBOR.Encode([]NetXferExt{&XferObjectSetLabel{
		Object: 50,
		Label:  "BossLabel",
		Color:  AsXferColor(color.NRGBA{R: 1, G: 2, B: 3, A: 255}),
	}})
	if err != nil {
		t.Fatalf("CBOR encode: %v", err)
	}
	if !s.NetXferHandle(0, netxfer.Data{Action: NetXferExtOpenNox, Type: NetXferExtCBORType, Data: cborData}) || extSeen != 1 {
		t.Fatalf("NetXferHandle CBOR round-trip failed")
	}
	extList := s.appendIncomingXfer(nil, &ObjectExt{Object: u0, Label: "BossLabel", LabelColor: color.White})
	if len(extList) != 1 {
		t.Fatalf("appendIncomingXfer len = %d", len(extList))
	}

	// MapSend (maps_send.go).
	msDir := t.TempDir()
	datapath.SetData(msDir)
	s.MapSend.Reset()
	if s.MapSend.Active() != 0 {
		t.Fatalf("MapSend.Active != 0")
	}
	(*playerMapSend)(nil).Clear(0)
	s.MapSend.abort(nil, 0)
	s.MapSend.SendMore(nil)
	s.MapSend.Update() // activeCnt == 0 early return
	s.MapSend.Sub_51A100()

	// ReadMapFile errors: empty map name, missing file, directory read error.
	s.CurrentMapXxx = func() string { return "" }
	s.CurrentMapYyy = func() string { return "mymap" }
	if err := s.MapSend.ReadMapFile(); err == nil {
		t.Fatalf("expected error on empty map name")
	}
	s.CurrentMapXxx = func() string { return "mymap" }
	if err := s.MapSend.ReadMapFile(); err == nil {
		t.Fatalf("expected error on missing map file")
	}
	mapSubDir := filepath.Join(msDir, "maps", "mymap")
	if err := os.MkdirAll(filepath.Join(mapSubDir, "mymap.nxz"), 0755); err != nil {
		t.Fatalf("mkdir fake nxz dir: %v", err)
	}
	if err := s.MapSend.ReadMapFile(); err == nil {
		t.Fatalf("expected io.ReadAll error on dir nxz")
	}
	_ = os.Remove(filepath.Join(mapSubDir, "mymap.nxz"))

	// Valid map file (multi-chunk >2048 bytes so SendMore hits both !done and done).
	bigMap := make([]byte, 5000)
	for i := range bigMap {
		bigMap[i] = byte(i)
	}
	if err := os.WriteFile(filepath.Join(mapSubDir, "mymap.nxz"), bigMap, 0644); err != nil {
		t.Fatalf("write nxz: %v", err)
	}
	// First: StartSendShared when currentData==nil, Update() triggers ReadMapFile() + first chunk (!done),
	// then second ReadMapFile() while active triggers ForceCopy().
	s.MapSend.StartSendShared(0)
	s.MapSend.Update()
	if err := s.MapSend.ReadMapFile(); err != nil {
		t.Fatalf("ReadMapFile while active (ForceCopy): %v", err)
	}
	// Now reset and read map file first so StartSendShared(0) has len(currentData)>0 (prints Sending),
	// then Update() sends multiple chunks (!done) and finishes with activeCnt==1 -> decrements to 0 (prints downloaddone).
	s.MapSend.Reset()
	if err := s.MapSend.ReadMapFile(); err != nil {
		t.Fatalf("ReadMapFile: %v", err)
	}
	s.MapSend.StartSendShared(0)
	for i := 0; i < 20 && s.MapSend.Active() > 0; i++ {
		s.MapSend.Update()
	}
	if s.MapSend.Active() != 0 {
		t.Fatalf("MapSend did not finish: active=%d", s.MapSend.Active())
	}
	// CountQueued(0) hits nind==0 early return.
	if s.MapSend.CountQueued(0) != 0 {
		t.Fatalf("CountQueued(0) != 0")
	}
	// StartSendShared twice on active player hits alreadyActive==true ("Sending"), then Sub_51A100 -> AbortAll -> abort.
	s.MapSend.StartSendShared(0)
	s.MapSend.StartSendShared(0)
	s.MapSend.Sub_51A100()
	// EndReceive callback.
	var endRecv ntype.PlayerInd = -1
	s.MapSend.OnEndReceive = func(pli ntype.PlayerInd) { endRecv = pli }
	s.MapSend.EndReceive(1)
	if endRecv != 1 {
		t.Fatalf("EndReceive got %d, want 1", endRecv)
	}
	// Cancel active player.
	s.MapSend.StartSendShared(0)
	s.MapSend.Cancel(0)
	// Re-open Listen so g.streams[0] == ConnByPlayerInd(-1) is active, covering non-zero CountQueued branch.
	if err := s.Listen(context.Background(), &netstr.Options{Port: udpPort, Max: 4}); err != nil {
		t.Fatalf("re-Listen: %v", err)
	}
	s.MapSend.players[2].PlayerInd = -1
	_ = s.MapSend.CountQueued(2)
	if sentPackets == 0 {
		t.Fatalf("expected sentPackets > 0")
	}
}
