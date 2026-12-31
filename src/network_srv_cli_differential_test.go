package opennox

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/binenc"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/gamenet"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialNetworkServerPackets(t *testing.T) {
	s, c := setupDiffServerClient(t)
	s.NetList.Init()
	s.Teams.Reset()
	s.Map.Init()
	s.Walls.Init()
	s.Walls.Reset()
	tmp := t.TempDir()
	datapath.SetData(tmp)
	saveMemmapBytes(t, 0x5D4594, 3540, 24)

	origGameGet := dword_5d4594_1563080
	origClosing := nox_xxx_serverIsClosing_825764
	origQuitCnt := dword_5d4594_825752
	origCliNetCode := legacy.ClientPlayerNetCode()
	t.Cleanup(func() {
		dword_5d4594_1563080 = origGameGet
		nox_xxx_serverIsClosing_825764 = origClosing
		dword_5d4594_825752 = origQuitCnt
		legacy.ClientSetPlayerNetCode(origCliNetCode)
		s.NetList.Free()
		s.Teams.Reset()
		s.Walls.Reset()
	})

	// Setup Host player (31), Remote player (1), Nil-unit player (2), and NPC object.
	plHost, uHost := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "SrvHost", player.Warrior, types.Ptf(100, 100))
	plHost.PlayerInd = server.HostPlayerIndex
	plHost.NetCodeVal = 100
	uHost.NetCode = 100
	plRem, uRem := setupDiffPlayerWithUnit(t, s, 1, "SrvRem", player.Wizard, types.Ptf(150, 150))
	plRem.PlayerInd = 1
	plRem.NetCodeVal = 101
	uRem.NetCode = 101
	plNilUnit := s.Players.ResetInd(2)
	plNilUnit.Active = 1
	plNilUnit.PlayerUnit = nil

	// 1. onPacket & onPacketRaw early paths:
	_ = s.onPacket(server.HostPlayerIndex, []byte{0x25})
	if !s.onPacketRaw(server.HostPlayerIndex, nil) {
		t.Fatalf("onPacketRaw(host, nil) should return true")
	}
	if !s.onPacketRaw(5, nil) { // pl == nil
		t.Fatalf("onPacketRaw(nil pl, empty) should return true")
	}
	if !s.onPacketRaw(5, []byte{byte(netmsg.MSG_KEEP_ALIVE)}) { // pl == nil non-empty
		t.Fatalf("onPacketRaw(nil pl) should return true")
	}
	if !s.onPacketRaw(2, []byte{byte(netmsg.MSG_KEEP_ALIVE)}) { // u == nil
		t.Fatalf("onPacketRaw(nil unit) should return true")
	}

	// - ReplayWrite path (with replay file nil/inactive, safe call)
	noxflags.SetEngine(noxflags.EngineReplayWrite)
	s.onPacketRaw(server.HostPlayerIndex, []byte{0x25})
	noxflags.UnsetEngine(noxflags.EngineReplayWrite)

	// - op 0x20 (newPlayerFromPacket returns 0 -> SendServerClose), op 0x22 (forceDisconnect), op 0x25 (heartbeat).
	pkt20 := make([]byte, 154)
	pkt20[0] = 0x20
	if !s.onPacketRaw(1, pkt20) {
		t.Fatalf("op 0x20 should return true")
	}
	if !s.onPacketRaw(1, []byte{0x22}) {
		t.Fatalf("op 0x22 should return true")
	}
	// Restore plRem after 0x22 forceDisconnect.
	plRem.Active = 1
	plRem.PlayerUnit = uRem
	if !s.onPacketRaw(1, []byte{0x25}) {
		t.Fatalf("op 0x25 should return true")
	}

	// - Debug logging + OnPacketOpSub ok (MSG_KEEP_ALIVE) + OnPacketOpSub err (truncated MSG_MOUSE) + overflow panic (0x26 len 1)!
	s.NetStr.Debug = true
	if !s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_KEEP_ALIVE)}) {
		t.Fatalf("MSG_KEEP_ALIVE should return true")
	}
	if s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_MOUSE)}) {
		t.Fatalf("truncated MSG_MOUSE should return false")
	}
	expectPanic(t, "onPacketRaw overflow", func() {
		s.onPacketRaw(server.HostPlayerIndex, []byte{0x26}) // returns n=2 > len=1
	})
	s.NetStr.Debug = false

	// 2. Simple opcodes in onPacketOp:
	// MSG_NEED_TIMESTAMP
	if !s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_NEED_TIMESTAMP)}) {
		t.Fatalf("MSG_NEED_TIMESTAMP failed")
	}
	// MSG_TRY_ABILITY: short -> false, valid -> true
	if s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_TRY_ABILITY)}) {
		t.Fatalf("short MSG_TRY_ABILITY should fail")
	}
	noxflags.UnsetGame(noxflags.GameModeChat)
	plHost.Field3680 = 0
	if !s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_TRY_ABILITY), byte(server.AbilityBerserk)}) {
		t.Fatalf("valid MSG_TRY_ABILITY failed")
	}
	// MSG_CLIENT_READY
	if !s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_CLIENT_READY)}) {
		t.Fatalf("MSG_CLIENT_READY failed")
	}
	// MSG_SERVER_QUIT_ACK
	dword_5d4594_825752 = 2
	if !s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_SERVER_QUIT_ACK)}) {
		t.Fatalf("MSG_SERVER_QUIT_ACK failed")
	}
	// MSG_INCOMING_CLIENT & MSG_OUTGOING_CLIENT
	if !s.onPacketRaw(1, []byte{byte(netmsg.MSG_INCOMING_CLIENT)}) {
		t.Fatalf("MSG_INCOMING_CLIENT failed")
	}
	if !s.onPacketRaw(1, []byte{byte(netmsg.MSG_OUTGOING_CLIENT)}) {
		t.Fatalf("MSG_OUTGOING_CLIENT failed")
	}
	plRem.Active = 1
	plRem.PlayerUnit = uRem
	// MSG_REQUEST_TIMER_STATUS
	if !s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_REQUEST_TIMER_STATUS)}) {
		t.Fatalf("MSG_REQUEST_TIMER_STATUS failed")
	}

	// 3. MSG_TEXT_MESSAGE: ALL branches!
	// 3a. Invalid decode -> false.
	if s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_TEXT_MESSAGE)}) {
		t.Fatalf("truncated MSG_TEXT_MESSAGE should fail")
	}
	encText := func(flags noxnet.TextFlags, nc uint16, txt string) []byte {
		m := &noxnet.MsgText{
			NetCode: nc,
			Flags:   flags,
			Size:    byte(len(txt)),
			Data:    []byte(txt + "\x00"),
		}
		return mustAppendNetMsg(m)
	}
	// 3b. Muted player ((Field3680 >> 2) & 1 != 0) -> early return true.
	plHost.Field3680 = 0x4
	if !s.onPacketRaw(server.HostPlayerIndex, encText(noxnet.TextUTF8, 100, "muted")) {
		t.Fatalf("muted chat should return true")
	}
	plHost.Field3680 = 0

	// 3c. Global chat: muted by OnChat hook, then modified by OnChat hook (broadcast to host & remote!).
	noxflags.SetGame(noxflags.GameClient)
	s.OnChat(func(tm *server.Team, p *server.Player, u *server.Object, msg string) string {
		if msg == "blockme" {
			return ""
		}
		if msg == "rewriteme" {
			return "rewritten"
		}
		return msg
	})
	if !s.onPacketRaw(server.HostPlayerIndex, encText(noxnet.TextUTF8, 100, "blockme")) {
		t.Fatalf("blocked global chat should return true")
	}
	if !s.onPacketRaw(server.HostPlayerIndex, encText(noxnet.TextUTF8, 100, "rewriteme")) {
		t.Fatalf("rewritten global chat should return true")
	}

	// 3d. Team chat (requires GameHost for nox_xxx_objGetTeamByNetCode_418C80 server lookup!):
	noxflags.SetGame(noxflags.GameHost)
	uHost.ObjFlags &^= 0x20
	uRem.ObjFlags &^= 0x20
	// - tm == nil || !tm.Has() -> early return
	if !s.onPacketRaw(server.HostPlayerIndex, encText(noxnet.TextUTF8|noxnet.TextTeam, 9999, "noteam")) {
		t.Fatalf("team chat missing obj team should return true")
	}
	// - tm.Has() == true, but s.Teams.ByID(tm.ID) == nil!
	uHost.ObjNext = uRem
	uRem.ObjNext = nil
	s.Objs.List = uHost
	uHost.TeamVal.ID = 55 // non-existent team ID
	if !s.onPacketRaw(server.HostPlayerIndex, encText(noxnet.TextUTF8|noxnet.TextTeam, 100, "badteamid")) {
		t.Fatalf("team chat bad team id should return true")
	}
	// - Valid team! Register uHost and uRem as members via Nox_xxx_createAtImpl_4191D0 so teamCompare2 succeeds!
	tm := s.Teams.Create(1)
	legacy.Nox_xxx_createAtImpl_4191D0(tm.ID(), uHost.TeamPtr(), 1, int(uHost.NetCode), 0)
	legacy.Nox_xxx_createAtImpl_4191D0(tm.ID(), uRem.TeamPtr(), 1, int(uRem.NetCode), 0)
	legacy.ClientSetPlayerNetCode(100)
	// Muted team chat -> early return.
	if !s.onPacketRaw(server.HostPlayerIndex, encText(noxnet.TextUTF8|noxnet.TextTeam, 100, "blockme")) {
		t.Fatalf("blocked team chat should return true")
	}
	// Rewritten team chat -> iterates plHost (local client), plRem (remote), plNilUnit (uit == nil continue)!
	if !s.onPacketRaw(server.HostPlayerIndex, encText(noxnet.TextUTF8|noxnet.TextTeam, 100, "rewriteme")) {
		t.Fatalf("rewritten team chat should return true")
	}

	// 4. MSG_SYSOP_PW: short -> false, wrong pass -> buf[1]=0, matching pass -> grants access!
	if s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_SYSOP_PW), 0}) {
		t.Fatalf("short MSG_SYSOP_PW should fail")
	}
	sysPkt := make([]byte, 21)
	sysPkt[0] = byte(netmsg.MSG_SYSOP_PW)
	alloc.StrCopy16((*(*[10]uint16)(unsafe.Pointer(&sysPkt[1])))[:], "wrong")
	alloc.StrCopy16((*(*[10]uint16)(memmap.PtrOff(0x5D4594, 3540)))[:], "op123")
	if !s.onPacketRaw(server.HostPlayerIndex, sysPkt) {
		t.Fatalf("wrong MSG_SYSOP_PW failed")
	}
	alloc.StrCopy16((*(*[10]uint16)(unsafe.Pointer(&sysPkt[1])))[:], "op123")
	if !s.onPacketRaw(server.HostPlayerIndex, sysPkt) {
		t.Fatalf("correct MSG_SYSOP_PW failed")
	}

	// 5. MSG_SERVER_CMD: len < 7 -> false, len(wtext) < 2*sz -> false, valid -> true!
	if s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_SERVER_CMD), 0, 0}) {
		t.Fatalf("short MSG_SERVER_CMD should fail")
	}
	if s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_SERVER_CMD), 0, 0, 0, 10, 0, 0}) {
		t.Fatalf("truncated wtext MSG_SERVER_CMD should fail")
	}
	cmdPkt := make([]byte, 5+2*2)
	cmdPkt[0] = byte(netmsg.MSG_SERVER_CMD)
	cmdPkt[1] = 1
	cmdPkt[4] = 2
	binary.LittleEndian.PutUint16(cmdPkt[5:], 'h')
	binary.LittleEndian.PutUint16(cmdPkt[7:], 'i')
	if !s.onPacketRaw(server.HostPlayerIndex, cmdPkt) {
		t.Fatalf("valid MSG_SERVER_CMD failed")
	}

	// 6. MSG_IMPORTANT_ACK: short -> false, valid -> true!
	if s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_IMPORTANT_ACK), 1}) {
		t.Fatalf("short MSG_IMPORTANT_ACK should fail")
	}
	if !s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_IMPORTANT_ACK), 1, 0, 0, 0}) {
		t.Fatalf("valid MSG_IMPORTANT_ACK failed")
	}

	// 7. MSG_REQUEST_MAP
	if !s.onPacketRaw(1, []byte{byte(netmsg.MSG_REQUEST_MAP)}) {
		t.Fatalf("MSG_REQUEST_MAP failed")
	}
	plRem.Field3680 = 0

	// 8. MSG_REQUEST_SAVE_PLAYER:
	if s.onPacketRaw(1, []byte{byte(netmsg.MSG_REQUEST_SAVE_PLAYER), 0}) {
		t.Fatalf("short MSG_REQUEST_SAVE_PLAYER should fail")
	}
	// 8a. Quest mode, non-host, active, Field138 == 1 -> PlayerDisconnect!
	noxflags.SetGame(noxflags.GameModeQuest)
	uRem.UpdateDataPlayer().Field138 = 1
	if !s.onPacketRaw(1, []byte{byte(netmsg.MSG_REQUEST_SAVE_PLAYER), 0, 0}) {
		t.Fatalf("quest MSG_REQUEST_SAVE_PLAYER failed")
	}
	// 8b. Else branch (saves player server data & calls sub41CFA0!).
	plRem.Active = 1
	plRem.PlayerUnit = uRem
	uRem.UpdateDataPlayer().Field138 = 0
	noxflags.UnsetGame(noxflags.GameModeQuest)
	if err := os.MkdirAll(datapath.Save(), 0o755); err != nil {
		t.Fatal(err)
	}
	noxflags.SetGame(noxflags.GameModeCoop)
	if !s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_REQUEST_SAVE_PLAYER), 0, 0}) {
		t.Fatalf("save MSG_REQUEST_SAVE_PLAYER failed")
	}
	noxflags.UnsetGame(noxflags.GameModeCoop)

	// 9. MSG_TEAM_MSG: short, case 10 (tm==nil & tm!=nil), case 11 (u2==nil, tm==nil, tm!=nil), default!
	if s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_TEAM_MSG), 10}) {
		t.Fatalf("short MSG_TEAM_MSG should fail")
	}
	makeTeamMsg := func(sub byte, tid uint32, nc uint16) []byte {
		b := make([]byte, 10)
		b[0] = byte(netmsg.MSG_TEAM_MSG)
		b[1] = sub
		binary.LittleEndian.PutUint32(b[2:], tid)
		binary.LittleEndian.PutUint16(b[6:], nc)
		return b
	}
	if !s.onPacketRaw(server.HostPlayerIndex, makeTeamMsg(10, 99, 100)) { // tm == nil
		t.Fatalf("MSG_TEAM_MSG(10, nil tm) failed")
	}
	if !s.onPacketRaw(server.HostPlayerIndex, makeTeamMsg(10, uint32(tm.ID()), 100)) { // tm != nil
		t.Fatalf("MSG_TEAM_MSG(10, valid tm) failed")
	}
	if !s.onPacketRaw(server.HostPlayerIndex, makeTeamMsg(11, uint32(tm.ID()), 9999)) { // u2 == nil
		t.Fatalf("MSG_TEAM_MSG(11, nil u2) failed")
	}
	if !s.onPacketRaw(server.HostPlayerIndex, makeTeamMsg(11, 99, 100)) { // u2 != nil, tm == nil
		t.Fatalf("MSG_TEAM_MSG(11, nil tm) failed")
	}
	if !s.onPacketRaw(server.HostPlayerIndex, makeTeamMsg(11, uint32(tm.ID()), 100)) { // u2 != nil, tm != nil
		t.Fatalf("MSG_TEAM_MSG(11, valid tm) failed")
	}
	if s.onPacketRaw(server.HostPlayerIndex, makeTeamMsg(99, 0, 0)) { // default -> false
		t.Fatalf("MSG_TEAM_MSG(99) should fail")
	}

	// 10. MSG_SOCIAL: short, 1, 2, 4!
	if s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_SOCIAL)}) {
		t.Fatalf("short MSG_SOCIAL should fail")
	}
	for _, em := range []byte{1, 2, 4} {
		if !s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_SOCIAL), em}) {
			t.Fatalf("MSG_SOCIAL(%d) failed", em)
		}
	}

	// 11. MSG_DIALOG: short, typ=1 (short, gameGet==true, Field3680&3!=0, valid obj), typ=2 (short, valid), other typ!
	if s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_DIALOG)}) {
		t.Fatalf("short MSG_DIALOG should fail")
	}
	if s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_DIALOG), 1, 0}) {
		t.Fatalf("short MSG_DIALOG(1) should fail")
	}
	dword_5d4594_1563080 = true
	if !s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_DIALOG), 1, 101, 0}) {
		t.Fatalf("MSG_DIALOG(1) with gameGet failed")
	}
	dword_5d4594_1563080 = false
	plHost.Field3680 = 1
	if !s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_DIALOG), 1, 101, 0}) {
		t.Fatalf("MSG_DIALOG(1) with Field3680&3 failed")
	}
	plHost.Field3680 = 0
	// Fresh NPC object with unique NetCode 777 so Nox_server_getObjectFromNetCode_4ECCB0 finds it!
	npcObj := diffNewServerObj(s)
	npcObj.NetCode = 777
	npcObj.ObjFlags = 0
	npcObj.ObjNext = s.Objs.List
	s.Objs.List = npcObj
	dlgPkt := []byte{byte(netmsg.MSG_DIALOG), 1, 0, 0}
	binary.LittleEndian.PutUint16(dlgPkt[2:], 777)
	if !s.onPacketRaw(server.HostPlayerIndex, dlgPkt) {
		t.Fatalf("MSG_DIALOG(1) with valid obj failed")
	}
	if s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_DIALOG), 2}) {
		t.Fatalf("short MSG_DIALOG(2) should fail")
	}
	if !s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_DIALOG), 2, 1}) {
		t.Fatalf("valid MSG_DIALOG(2) failed")
	}
	if s.onPacketRaw(server.HostPlayerIndex, []byte{byte(netmsg.MSG_DIALOG), 99}) {
		t.Fatalf("unknown MSG_DIALOG typ should fail")
	}

	// 12. default (legacy sdecode switch): invalid op -> false, valid vote op {0xEE, 4} -> true!
	if s.onPacketRaw(server.HostPlayerIndex, []byte{0xFF}) {
		t.Fatalf("unknown default op should fail")
	}
	legacy.Nox_xxx_allocVoteArray_5066D0()
	if !s.onPacketRaw(server.HostPlayerIndex, []byte{0xEE, 4}) {
		t.Fatalf("legacy default op {0xEE, 4} should succeed")
	}
	_ = c
}

func TestDifferentialNetworkClientPackets(t *testing.T) {
	s, c := setupDiffServerClient(t)
	s.NetList.Init()
	s.Teams.Reset()
	s.Map.Init()
	s.Walls.Init()
	s.Walls.Reset()
	s.MapGroups.Init()
	legacy.Nox_xxx_tileAlloc_410F60_init()
	c.Objs.Init(64)
	tmp := t.TempDir()
	datapath.SetData(tmp)

	origD815704 := dword_5d4594_815704
	origD815708 := dword_5d4594_815708
	origD2650652 := legacy.Get_dword_5d4594_2650652()
	origPlayState := gameGetPlayState()
	origCurPlr := getCurPlayer()
	origCliNC := legacy.ClientPlayerNetCode()
	saveMemmapBytes(t, 0x85B3FC, 120, 4)
	saveMemmapBytes(t, 0x85B3FC, 12204, 32)
	saveMemmapBytes(t, 0x587000, 91876, 4)
	t.Cleanup(func() {
		dword_5d4594_815704 = origD815704
		dword_5d4594_815708 = origD815708
		legacy.Set_dword_5d4594_2650652(origD2650652)
		gameSetPlayState(origPlayState)
		setCurPlayer(origCurPlr)
		legacy.ClientSetPlayerNetCode(origCliNC)
		nox_xxx_gameSetCliConnected(false)
		s.NetList.Free()
		s.Teams.Reset()
		s.MapGroups.Free()
		legacy.Nox_xxx_tileFree_410FC0_free()
		c.Objs.Free()
	})

	// Setup c.Conn for MSG_SERVER_QUIT.
	cliConn, err := s.NetStr.NewClient(&netstr.Options{BufferSize: 2048})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	origConn := c.Conn
	c.Conn = cliConn
	t.Cleanup(func() {
		cliConn.Close()
		c.Conn = origConn
	})

	// Setup c.mapsend with safe stub callbacks & dummy window.
	c.mapsend.Init(c)
	c.mapsend.iface.setMapPath = func(string) {}
	c.mapsend.iface.sendCancelMap = func() int { return 1 }
	c.mapsend.iface.sendReceivedMap = func() int { return 1 }
	rootWin := c.GUI.NewWindowRaw(nil, 0, 0, 0, 200, 200, nil)
	child1603 := c.GUI.NewWindowRaw(rootWin, 0, 0, 0, 50, 20, nil)
	child1603.SetID(1603)
	c.mapsend.win = rootWin
	t.Cleanup(func() { c.mapsend.CloseDialog() })

	// 1. nox_xxx_netHandleCliPacket_43C860:
	// - MSG_SERVER_CLOSE_ACK + dword_5d4594_815704 + dword_5d4594_815708
	dword_5d4594_815704 = true
	dword_5d4594_815708 = true
	nox_xxx_netHandleCliPacket_43C860(nil, []byte{byte(netmsg.MSG_SERVER_CLOSE_ACK)})
	if dword_5d4594_815704 || dword_5d4594_815708 {
		t.Fatalf("expected 815704 & 815708 cleared")
	}
	// - MSG_PING
	pingPkt := []byte{byte(netmsg.MSG_PING), 25, 0, 0, 0}
	nox_xxx_netHandleCliPacket_43C860(nil, pingPkt)
	// - op >= MSG_TIMESTAMP with connected == true
	nox_xxx_gameSetCliConnected(true)
	nox_xxx_netHandleCliPacket_43C860(nil, []byte{byte(netmsg.MSG_REPORT_INVENTORY_LOADED)})

	// 2. nox_xxx_netOnPacketRecvCli_48EA70 wrapper & empty slice to switch.
	bInv := []byte{byte(netmsg.MSG_REPORT_INVENTORY_LOADED)}
	if nox_xxx_netOnPacketRecvCli_48EA70(server.HostPlayerIndex, &bInv[0], len(bInv)) != 1 {
		t.Fatalf("netOnPacketRecvCli wrapper failed")
	}
	var lf uint32
	var lf16 uint16
	if c.nox_xxx_netOnPacketRecvCli48EA70_switch(server.HostPlayerIndex, 0, nil, &lf, &lf16) != 0 {
		t.Fatalf("empty data switch should return 0")
	}

	// 3. OnClientPacketOpSub: ok (MSG_SERVER_CLOSE_ACK) & err (truncated MSG_STAT_MULTIPLIERS).
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_SERVER_CLOSE_ACK)}) != 1 {
		t.Fatalf("MSG_SERVER_CLOSE_ACK failed")
	}
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_STAT_MULTIPLIERS)}) != 0 {
		t.Fatalf("truncated MSG_STAT_MULTIPLIERS should return 0")
	}

	// 4. MSG_FULL_TIMESTAMP, MSG_SIMULATED_TIMESTAMP, MSG_TIMESTAMP:
	plCur, _ := setupDiffPlayerWithUnit(t, s, 0, "CliPlr", player.Warrior, types.Ptf(100, 100))
	plCur.NetCodeVal = 200
	setCurPlayer(plCur)

	// Truncated MSG_FULL_TIMESTAMP -> 0.
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_FULL_TIMESTAMP)}) != 0 {
		t.Fatalf("truncated MSG_FULL_TIMESTAMP should fail")
	}
	// Valid MSG_FULL_TIMESTAMP (frame = 0xC005 -> upper = 3).
	ftPkt := mustAppendNetMsg(&noxnet.MsgFullTimestamp{T: 0xC005})
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, ftPkt) != 1 {
		t.Fatalf("valid MSG_FULL_TIMESTAMP failed")
	}
	// MSG_SIMULATED_TIMESTAMP: combined with MSG_TIMESTAMP to set localFrame16, with sub_43C790 large enough.
	sub_43C7A0(100)
	noxflags.UnsetGame(noxflags.GameHost)
	// Truncated MSG_TIMESTAMP -> 0.
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_TIMESTAMP)}) != 0 {
		t.Fatalf("truncated MSG_TIMESTAMP should fail")
	}
	// MSG_TIMESTAMP with curPlayer Field3680 & 0x40 != 0 -> early return!
	plCur.Field3680 = 0x40
	tsPkt1 := []byte{byte(netmsg.MSG_TIMESTAMP), 0x06, 0xC0}
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, tsPkt1) != 1 {
		t.Fatalf("MSG_TIMESTAMP status 0x40 failed")
	}
	plCur.Field3680 = 0
	// MSG_TIMESTAMP wrap-around: tsUpperPrev is 3 (0xC005), send 0x0010 (upper == 0 == (3+1)&3 -> fullFrame += 0x10000, > prevFrame+1 -> latePackets += ...)!
	tsWrap := []byte{byte(netmsg.MSG_TIMESTAMP), 0x10, 0x00}
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, tsWrap) != 1 {
		t.Fatalf("MSG_TIMESTAMP wrap failed")
	}
	// MSG_TIMESTAMP out-of-order upper (upper == 2 != (0+1)&3 -> v9 = false -> latePackets-- & memmap++)!
	tsBadUpper := []byte{byte(netmsg.MSG_TIMESTAMP), 0x00, 0x80}
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, tsBadUpper) != 1 {
		t.Fatalf("MSG_TIMESTAMP bad upper failed")
	}
	// MSG_TIMESTAMP backward frame (upper == 0, 0x0001 < 0x10010 -> fullFrame < Frame() -> v9 = false)!
	tsBack := []byte{byte(netmsg.MSG_TIMESTAMP), 0x01, 0x00}
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, tsBack) != 1 {
		t.Fatalf("MSG_TIMESTAMP backward failed")
	}
	// MSG_SIMULATED_TIMESTAMP after MSG_TIMESTAMP sets localFrame16=0x0005 < tsFullPRev + 100!
	simCombo := []byte{
		byte(netmsg.MSG_TIMESTAMP), 0x05, 0x00,
		byte(netmsg.MSG_SIMULATED_TIMESTAMP), 0, 0, 0, 0,
	}
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, simCombo) != 1 {
		t.Fatalf("MSG_SIMULATED_TIMESTAMP combo failed")
	}

	// 5. MSG_RATE_CHANGE & MSG_SERVER_QUIT:
	nox_xxx_gameSetCliConnected(true)
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_RATE_CHANGE), 5}) != 1 {
		t.Fatalf("MSG_RATE_CHANGE failed")
	}
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_SERVER_QUIT)}) != 1 {
		t.Fatalf("MSG_SERVER_QUIT failed")
	}

	// 6. MSG_USE_MAP: truncated -> 0; valid (!GameHost, dword_5d4594_2650652 != 0)!
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_USE_MAP)}) != 0 {
		t.Fatalf("truncated MSG_USE_MAP should fail")
	}
	legacy.Set_dword_5d4594_1200804(0)
	legacy.Set_dword_5d4594_2650652(1)
	noxflags.UnsetGame(noxflags.GameHost)
	useMapPkt := mustAppendNetMsg(&noxnet.MsgUseMap{MapName: binenc.String{Value: "bunker.map"}, CRC: 0x99, T: 500})
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, useMapPkt) != 1 {
		t.Fatalf("valid MSG_USE_MAP failed")
	}
	legacy.Set_dword_5d4594_2650652(0)

	// 7. MSG_JOIN_DATA: truncated -> 0; valid (pl != nil); full table (pl == nil)!
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_JOIN_DATA)}) != 0 {
		t.Fatalf("truncated MSG_JOIN_DATA should fail")
	}
	jdPkt := mustAppendNetMsg(&noxnet.MsgJoinData{NetCode: 201, Unk2: 7})
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, jdPkt) != 1 {
		t.Fatalf("valid MSG_JOIN_DATA failed")
	}

	// 8. MSG_DESTROY_OBJECT: short -> 0; disconnected -> 1; connected -> 1.
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_DESTROY_OBJECT)}) != 0 {
		t.Fatalf("short MSG_DESTROY_OBJECT should fail")
	}
	nox_xxx_gameSetCliConnected(false)
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_DESTROY_OBJECT), 1, 0}) != 1 {
		t.Fatalf("disconnected MSG_DESTROY_OBJECT failed")
	}
	nox_xxx_gameSetCliConnected(true)
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_DESTROY_OBJECT), 1, 0}) != 1 {
		t.Fatalf("connected MSG_DESTROY_OBJECT failed")
	}

	// 9. MSG_NEW_PLAYER: short -> 0; valid (!GameHost, d2650652!=0, playState==3, matching client netcode with different name); full table (pl==nil)!
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_NEW_PLAYER), 0}) != 0 {
		t.Fatalf("short MSG_NEW_PLAYER should fail")
	}
	npPkt := make([]byte, 129)
	npPkt[0] = byte(netmsg.MSG_NEW_PLAYER)
	binary.LittleEndian.PutUint16(npPkt[1:], 201)
	pinfo := (*server.PlayerInfo)(unsafe.Pointer(&npPkt[3]))
	pinfo.SetName("NewCliPlr")
	legacy.ClientSetPlayerNetCode(201)
	alloc.StrCopy16((*(*[16]uint16)(memmap.PtrOff(0x85B3FC, 12204)))[:], "DifferentName")
	legacy.Set_dword_5d4594_2650652(1)
	gameSetPlayState(3)
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, npPkt) != 1 {
		t.Fatalf("valid MSG_NEW_PLAYER failed")
	}
	legacy.Set_dword_5d4594_2650652(0)

	// Fill all 32 player slots to hit pl == nil in BOTH MSG_JOIN_DATA and MSG_NEW_PLAYER!
	for i := 0; i < 32; i++ {
		p := s.Players.ResetInd(ntype.PlayerInd(i))
		p.Active = 1
		p.NetCodeVal = uint32(500 + i)
	}
	jdFull := mustAppendNetMsg(&noxnet.MsgJoinData{NetCode: 999, Unk2: 1})
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, jdFull) != 1 {
		t.Fatalf("full MSG_JOIN_DATA failed")
	}
	binary.LittleEndian.PutUint16(npPkt[1:], 999)
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, npPkt) != 1 {
		t.Fatalf("full MSG_NEW_PLAYER failed")
	}
	// Reset players back for remaining tests.
	for i := 0; i < 32; i++ {
		s.Players.ResetInd(ntype.PlayerInd(i)).Active = 0
	}

	// 10. MSG_PLAYER_QUIT: short -> 0; disconnected -> 1; connected with known player + team; connected with unknown player!
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_PLAYER_QUIT)}) != 0 {
		t.Fatalf("short MSG_PLAYER_QUIT should fail")
	}
	nox_xxx_gameSetCliConnected(false)
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_PLAYER_QUIT), 1, 0}) != 1 {
		t.Fatalf("disconnected MSG_PLAYER_QUIT failed")
	}
	nox_xxx_gameSetCliConnected(true)
	plQuit, uQuit := setupDiffPlayerWithUnit(t, s, 3, "Quitter", player.Warrior, types.Ptf(50, 50))
	plQuit.NetCodeVal = 300
	uQuit.NetCode = 300
	tmQ := s.Teams.Create(1)
	uQuit.TeamVal.ID = tmQ.ID()
	uQuit.ObjNext = nil
	s.Objs.List = uQuit
	noxflags.SetGame(noxflags.GameHost)
	pqPkt := []byte{byte(netmsg.MSG_PLAYER_QUIT), 0, 0}
	binary.LittleEndian.PutUint16(pqPkt[1:], 300)
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, pqPkt) != 1 {
		t.Fatalf("MSG_PLAYER_QUIT known failed")
	}
	noxflags.UnsetGame(noxflags.GameHost)
	binary.LittleEndian.PutUint16(pqPkt[1:], 888) // unknown
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, pqPkt) != 1 {
		t.Fatalf("MSG_PLAYER_QUIT unknown failed")
	}

	// 11. MSG_REPORT_SPELL_START, MSG_FX_DEATH_RAY, MSG_FX_PARTICLEFX:
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_REPORT_SPELL_START)}) != 0 {
		t.Fatalf("short MSG_REPORT_SPELL_START should fail")
	}
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_REPORT_SPELL_START), 1}) != 1 {
		t.Fatalf("valid MSG_REPORT_SPELL_START failed")
	}
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_FX_DEATH_RAY), 0}) != 0 {
		t.Fatalf("short MSG_FX_DEATH_RAY should fail")
	}
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, make([]byte, 9)) != 0 {
		// byte[0]==0 -> unknown
	}
	drPkt := make([]byte, 9)
	drPkt[0] = byte(netmsg.MSG_FX_DEATH_RAY)
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, drPkt) != 1 {
		t.Fatalf("valid MSG_FX_DEATH_RAY failed")
	}
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_FX_PARTICLEFX), 0}) != 0 {
		t.Fatalf("short MSG_FX_PARTICLEFX should fail")
	}
	pfxPkt := make([]byte, 14)
	pfxPkt[0] = byte(netmsg.MSG_FX_PARTICLEFX)
	pfxPkt[1] = 255 // unknown fx type returns cleanly after entering onParticleFx
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, pfxPkt) != 1 {
		t.Fatalf("valid MSG_FX_PARTICLEFX failed")
	}

	// 12. MSG_IMPORTANT (Host len 5 & short; non-Host len 1):
	noxflags.SetGame(noxflags.GameHost)
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_IMPORTANT), 1}) != 0 {
		t.Fatalf("short host MSG_IMPORTANT should fail")
	}
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_IMPORTANT), 1, 2, 3, 4}) != 1 {
		t.Fatalf("host MSG_IMPORTANT failed")
	}
	noxflags.UnsetGame(noxflags.GameHost)
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_IMPORTANT)}) != 1 {
		t.Fatalf("client MSG_IMPORTANT failed")
	}

	// 13. MSG_MAP_SEND_START / PACKET / ABORT:
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_MAP_SEND_START)}) != 0 {
		t.Fatalf("short MSG_MAP_SEND_START should fail")
	}
	msStart := make([]byte, 88)
	msStart[0] = byte(netmsg.MSG_MAP_SEND_START)
	binary.LittleEndian.PutUint32(msStart[4:], 10)
	copy(msStart[8:], "clipkt.map")
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, msStart) != 1 {
		t.Fatalf("valid MSG_MAP_SEND_START failed")
	}
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_MAP_SEND_PACKET)}) != 0 {
		t.Fatalf("short MSG_MAP_SEND_PACKET should fail")
	}
	msPart := make([]byte, 10)
	msPart[0] = byte(netmsg.MSG_MAP_SEND_PACKET)
	binary.LittleEndian.PutUint16(msPart[2:], 1)
	binary.LittleEndian.PutUint16(msPart[4:], 4)
	copy(msPart[6:], "abcd")
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, msPart) != 1 {
		t.Fatalf("valid MSG_MAP_SEND_PACKET failed")
	}
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_MAP_SEND_ABORT)}) != 0 {
		t.Fatalf("short MSG_MAP_SEND_ABORT should fail")
	}
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_MAP_SEND_ABORT), 0}) != 1 {
		t.Fatalf("valid MSG_MAP_SEND_ABORT failed")
	}

	// 14. MSG_FADE_BEGIN: truncated -> 0; connected & !NoRendering & Out==1!
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_FADE_BEGIN)}) != 0 {
		t.Fatalf("short MSG_FADE_BEGIN should fail")
	}
	noxflags.UnsetEngine(noxflags.EngineNoRendering)
	fadePkt := mustAppendNetMsg(&noxnet.MsgFadeBegin{Out: 1, Menu: 0})
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, fadePkt) != 1 {
		t.Fatalf("valid MSG_FADE_BEGIN failed")
	}

	// Setup minimal Dialog.wnd and init NPC dialog root window via legacy.Sub_4799A0()!
	dlgWnd := `WINDOW
  3900 0 0 640 120 USER;
  STATUS = ENABLED;
  CHILD
    WINDOW
      3901 10 10 320 100 SCROLLLISTBOX;
      STATUS = ENABLED;
      DATA = 128 10 0 1 0 0 0;
    END
    WINDOW
      3902 330 95 10 15 PUSHBUTTON;
      STATUS = ENABLED;
    END
    WINDOW
      3903 330 10 10 15 PUSHBUTTON;
      STATUS = ENABLED;
    END
    WINDOW
      3904 330 25 16 70 VERTSLIDER;
      STATUS = ENABLED;
      DATA = 0 100 0 0;
    END
    WINDOW
      3905 440 10 80 80 USER;
      STATUS = ENABLED;
    END
    WINDOW
      3906 345 95 92 23 PUSHBUTTON;
      STATUS = ENABLED;
    END
    WINDOW
      3907 345 65 92 23 PUSHBUTTON;
      STATUS = ENABLED;
    END
    WINDOW
      3908 345 5 92 23 PUSHBUTTON;
      STATUS = ENABLED;
    END
    WINDOW
      3909 345 35 92 23 PUSHBUTTON;
      STATUS = ENABLED;
    END
    WINDOW
      3910 10 0 200 20 STATICTEXT;
      STATUS = ENABLED;
      DATA = 0 0 "";
    END
  END
END
`
	diffWriteFile(t, filepath.Join(tmp, "window", "Dialog.wnd"), []byte(dlgWnd))
	t.Chdir(tmp)
	if legacy.Sub_4799A0() == 0 {
		t.Fatalf("Sub_4799A0 failed")
	}

	// 15. MSG_DIALOG: short, DialogOpen (invalid & valid), close (4), unknown typ!
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_DIALOG)}) != 0 {
		t.Fatalf("short MSG_DIALOG should fail")
	}
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_DIALOG), gamenet.DialogOpen}) != 0 {
		t.Fatalf("truncated DialogOpen should fail")
	}
	setCurPlayer(plQuit)
	dlgOpen := make([]byte, gamenet.DialogSize)
	dlgOpen[0] = byte(netmsg.MSG_DIALOG)
	dlgOpen[1] = gamenet.DialogOpen
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, dlgOpen) != 1 {
		t.Fatalf("valid DialogOpen failed")
	}
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_DIALOG), 4}) != 1 {
		t.Fatalf("valid DialogClose failed")
	}
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_DIALOG), 99}) != 0 {
		t.Fatalf("unknown MSG_DIALOG typ should fail")
	}

	// 16. MSG_TEXT_MESSAGE: ALL branches!
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_TEXT_MESSAGE)}) != 0 {
		t.Fatalf("truncated MSG_TEXT_MESSAGE should fail")
	}
	// Disconnected early return
	nox_xxx_gameSetCliConnected(false)
	c.HandleMessage(server.HostPlayerIndex, &noxnet.MsgText{Flags: noxnet.TextLocalized, Size: 2, Data: []byte("hi\x00")})
	// Connected but playState != 3 early return
	nox_xxx_gameSetCliConnected(true)
	gameSetPlayState(1)
	c.HandleMessage(server.HostPlayerIndex, &noxnet.MsgText{Flags: noxnet.TextTeam | noxnet.TextUTF8, Size: 2, Data: []byte("hi\x00")})
	// playState == 3: Notice, Server (netcode==0), Player (pl!=nil), Object (pl==nil with drawable & type)!
	gameSetPlayState(3)
	c.HandleMessage(server.HostPlayerIndex, &noxnet.MsgText{Flags: noxnet.TextNotice | noxnet.TextUTF8, Size: 3, Data: []byte("msg\x00")})
	c.HandleMessage(server.HostPlayerIndex, &noxnet.MsgText{NetCode: 0, Flags: noxnet.TextUTF8, Size: 3, Data: []byte("srv\x00")})
	plTalk, _ := setupDiffPlayerWithUnit(t, s, 4, "Talker", player.Wizard, types.Ptf(50, 50))
	plTalk.NetCodeVal = 400
	plTalk.Field3680 = 0
	c.HandleMessage(server.HostPlayerIndex, &noxnet.MsgText{NetCode: 400, Flags: noxnet.TextUTF8, Size: 3, Data: []byte("plr\x00")})

	// Object text with drawable + registered client ThingType!
	c.Things.Nox_things_free_44C580_B()
	t.Cleanup(func() { c.Things.Nox_things_free_44C580_B() })
	var tb bytes.Buffer
	tb.WriteByte(byte(len("DiffCliThing")))
	tb.WriteString("DiffCliThing")
	tb.WriteByte(0)
	tb.WriteByte(0)
	rawT := tb.Bytes()
	if err := c.Things.ReadType(binfile.NewMemFile(unsafe.Pointer(&rawT[0]), len(rawT)), make([]byte, 256)); err != nil {
		t.Fatalf("c.Things.ReadType: %v", err)
	}
	drObj, freeDrObj := alloc.New(client.Drawable{})
	defer freeDrObj()
	drObj.NetCode32 = 450
	drObj.TypeIDVal = 1
	c.Objs.List1 = drObj
	t.Cleanup(func() { c.Objs.List1 = nil })
	c.HandleMessage(server.HostPlayerIndex, &noxnet.MsgText{NetCode: 450, Flags: noxnet.TextUTF8, Size: 3, Data: []byte("obj\x00")})

	// 17. HandleMessage panic on encode error!
	expectPanic(t, "HandleMessage encode err", func() {
		c.HandleMessage(server.HostPlayerIndex, diffErrNetMsg{})
	})

	// 18. n == 0 stop-earlier branch (MSG_UPDATE_STREAM len 2 returns n==0 from cdecodePartB!) & n > len(data) overflow panic with iters!
	if c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{byte(netmsg.MSG_UPDATE_STREAM), 0}) != 1 {
		t.Fatalf("MSG_UPDATE_STREAM stop-earlier should return 1")
	}
	expectPanic(t, "cli packet overflow", func() {
		c.nox_xxx_netOnPacketRecvCli48EA70(server.HostPlayerIndex, []byte{
			byte(netmsg.MSG_REPORT_INVENTORY_LOADED),
			byte(netmsg.MSG_SIMULATED_TIMESTAMP), // returns 5 > remaining len 1!
		})
	})
}
