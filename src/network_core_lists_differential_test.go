package opennox

import (
	"context"
	"encoding/binary"
	"errors"
	"image"
	"net"
	"net/netip"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/netlib"
)

type diffStreamID ntype.PlayerInd

func (d diffStreamID) IsHost() bool            { return ntype.PlayerInd(d) == server.HostPlayerIndex }
func (d diffStreamID) Player() ntype.PlayerInd { return ntype.PlayerInd(d) }
func (d diffStreamID) Addr() netip.AddrPort    { return netip.AddrPort{} }
func (d diffStreamID) IP() netip.Addr          { return netip.Addr{} }
func (d diffStreamID) String() string          { return "diffStream" }

type diffErrNetMsg struct{}

func (diffErrNetMsg) NetOp() netmsg.Op           { return netmsg.MSG_MOUSE }
func (diffErrNetMsg) EncodeSize() int            { return 1 }
func (diffErrNetMsg) Encode([]byte) (int, error) { return 0, errors.New("encode failed") }
func (diffErrNetMsg) Decode([]byte) (int, error) { return 0, nil }

func TestDifferentialNetworkCoreAndJoin(t *testing.T) {
	s, c := setupDiffServerClient(t)
	s.NetList.Init()
	nox_common_list_clear_425760(memmap.PtrOff(0x5D4594, 371364))
	nox_common_list_clear_425760(memmap.PtrOff(0x5D4594, 371500))
	t.Cleanup(func() { s.NetList.Free() })

	origHost := noxServerHost
	origUseMapFrame := noxUseMapFrame
	origLobby := lobbyBroadcast
	origTicks815732 := ticks815732
	origD815704 := dword_5d4594_815704
	origD815708 := dword_5d4594_815708
	origSprite := legacy.Get_dword_5d4594_1096640()
	origCurPlr := getCurPlayer()
	saveMemmapBytes(t, 0x5D4594, 3528, 4)
	saveMemmapBytes(t, 0x587000, 91876, 4)
	nox_common_list_clear_425760(memmap.PtrOff(0x5D4594, 371364))
	nox_common_list_clear_425760(memmap.PtrOff(0x5D4594, 371500))
	t.Cleanup(func() {
		noxServerHost = origHost
		noxUseMapFrame = origUseMapFrame
		lobbyBroadcast = origLobby
		ticks815732 = origTicks815732
		dword_5d4594_815704 = origD815704
		dword_5d4594_815708 = origD815708
		legacy.Set_dword_5d4594_1096640(origSprite)
		setCurPlayer(origCurPlr)
		nox_common_list_clear_425760(memmap.PtrOff(0x5D4594, 371364))
		nox_common_list_clear_425760(memmap.PtrOff(0x5D4594, 371500))
	})

	// Logging helpers: Flag3 off vs on.
	noxflags.UnsetGame(noxflags.GameFlag3)
	networkLogPrint("silent")
	noxflags.SetGame(noxflags.GameFlag3)
	networkLogPrintf("hello %d", 42)

	// Host/port/frame/debug helpers.
	clientSetServerHost("127.0.0.1")
	if got := clientGetServerHost(); got != "127.0.0.1" {
		t.Fatalf("clientGetServerHost = %q", got)
	}
	nox_xxx_setClientNetPort_40A410(18590)
	if got := clientGetClientPort(); got != 18590 {
		t.Fatalf("clientGetClientPort = %d", got)
	}
	s.NetStr.Debug = true
	noxSetUseMapFrame(123)
	if got := noxGetUseMapFrame(); got != 123 {
		t.Fatalf("noxGetUseMapFrame = %d", got)
	}
	noxOnCliPacketDebug(netmsg.MSG_MOUSE, []byte{byte(netmsg.MSG_MOUSE), 1, 2, 3, 4})
	s.NetStr.Debug = false

	// convSendToServerErr
	if convSendToServerErr(0, client.ErrLobbyNoSocket) != -17 {
		t.Fatalf("ErrLobbyNoSocket != -17")
	}
	if convSendToServerErr(0, errors.New("boom")) != -1 {
		t.Fatalf("generic err != -1")
	}
	if convSendToServerErr(7, nil) != 7 {
		t.Fatalf("nil err != 7")
	}

	// mustAppendNetMsg: success & panic on encode error.
	if b := mustAppendNetMsg(&noxnet.MsgMouse{X: 1, Y: 2}); len(b) != 5 {
		t.Fatalf("unexpected encoded mouse len %d", len(b))
	}
	expectPanic(t, "mustAppendNetMsg", func() {
		mustAppendNetMsg(diffErrNetMsg{})
	})

	// nox_client_joinGame_438A90 & nox_client_createSockAndJoin_43B440 without socket (error) & with localhost UDP socket (success).
	lobbyBroadcast = nil
	if got := nox_client_joinGame_438A90(); got != -17 {
		t.Fatalf("joinGame without socket = %d, want -17", got)
	}
	if err := nox_client_createSockAndJoin_43B440(); err == nil {
		t.Fatalf("expected error without lobbyBroadcast")
	}

	udpConn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatalf("ListenUDP: %v", err)
	}
	defer udpConn.Close()
	lobbyBroadcast = udpConn
	recvAddr := udpConn.LocalAddr().(*net.UDPAddr)
	ap := netip.AddrPortFrom(netip.AddrFrom4([4]byte{127, 0, 0, 1}), uint16(recvAddr.Port))
	// With dword_5d4594_815056==0, joinGame sends to 0.0.0.0:0 (or valid if we set lobby server info).
	// Also test sendServerPassword directly to localhost UDP socket.
	passBuf := make([]byte, 16)
	if n, err := sendServerPassword(ap, passBuf); err != nil || n != 16 || passBuf[2] != 17 {
		t.Fatalf("sendServerPassword = (%d, %v)", n, err)
	}
	// Trigger nox_client_joinGame_438A90 with real socket (error) and with localhost seam (success -> 1).
	_ = nox_client_joinGame_438A90()
	origSend := networkSendToServer
	networkSendToServer = func(addr netip.AddrPort, data []byte) (int, error) {
		return sendToServer(ap, data)
	}
	if got := nox_client_joinGame_438A90(); got != 1 {
		networkSendToServer = origSend
		t.Fatalf("joinGame with localhost seam = %d, want 1", got)
	}
	networkSendToServer = origSend

	// Social, gauntlet, clientSendInput, clientSendInputMouse.
	nox_xxx_netClientSendSocial(server.HostPlayerIndex, 1, 0, 0)
	netSendGauntlet()

	c.ctrl.netBuf = nil
	if !c.clientSendInput(server.HostPlayerIndex) {
		t.Fatalf("empty clientSendInput should return true")
	}
	c.ctrl.netBuf = []byte{1, 2, 3, 4}
	if !c.clientSendInput(server.HostPlayerIndex) {
		t.Fatalf("valid clientSendInput should return true")
	}
	// Overflow Kind0 completely (2048 bytes) so first AddToMsgListCli returns false!
	s.NetList.ResetByInd(server.HostPlayerIndex, netlist.Kind0)
	for s.NetList.AddToMsgListCli(server.HostPlayerIndex, netlist.Kind0, make([]byte, 256)) {
	}
	if c.clientSendInput(server.HostPlayerIndex) {
		t.Fatalf("overflowed clientSendInput should return false (header)")
	}
	// Now leave just enough room for 2-byte header (e.g. 10 bytes left) but NOT 200-byte nbuf!
	s.NetList.ResetByInd(server.HostPlayerIndex, netlist.Kind0)
	c.ctrl.netBuf = make([]byte, 200)
	for i := 0; i < 7; i++ {
		s.NetList.AddToMsgListCli(server.HostPlayerIndex, netlist.Kind0, make([]byte, 256))
	}
	s.NetList.AddToMsgListCli(server.HostPlayerIndex, netlist.Kind0, make([]byte, 246))
	if c.clientSendInput(server.HostPlayerIndex) {
		t.Fatalf("overflowed clientSendInput should return false (body)")
	}
	s.NetList.ResetByInd(server.HostPlayerIndex, netlist.Kind0)

	// clientSendInputMouse: sprite override + duplicate skip + normal send.
	dr, freeDr := alloc.New(client.Drawable{})
	defer freeDr()
	dr.PosVec = image.Pt(10, 77)
	legacy.Set_dword_5d4594_1096640(dr)
	c.netPrevMouse = image.Pt(5, 77)
	if !c.clientSendInputMouse(server.HostPlayerIndex, image.Pt(5, 99)) {
		t.Fatalf("same mouse pos should return true")
	}
	if !c.clientSendInputMouse(server.HostPlayerIndex, image.Pt(12, 99)) {
		t.Fatalf("new mouse pos should return true")
	}
	legacy.Set_dword_5d4594_1096640(nil)

	// High bit helpers, sub_43C790/A0, cantTalk, sub_43C6E0/F40/F70, sub_554240.
	sub_43C7A0(0x55)
	if sub_43C790() != 0x55 {
		t.Fatalf("sub_43C790 mismatch")
	}
	if !nox_xxx_netTestHighBit_578B70(0x8001) || nox_xxx_netTestHighBit_578B70(0x0001) {
		t.Fatalf("netTestHighBit mismatch")
	}
	if nox_xxx_netClearHighBit_578B30(0x8123) != 0x0123 {
		t.Fatalf("netClearHighBit mismatch")
	}
	pl0, u0 := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "HostPlr", player.Warrior, types.Ptf(100, 100))
	pl0.PlayerInd = server.HostPlayerIndex
	pl0.Field3680 = 0x8
	if nox_xxx_playerCantTalkMB_57A160(nil) {
		t.Fatalf("nil cantTalk should be false")
	}
	noxflags.UnsetGame(noxflags.GameClient)
	if nox_xxx_playerCantTalkMB_57A160(pl0) {
		t.Fatalf("non-client cantTalk should be false")
	}
	noxflags.SetGame(noxflags.GameClient)
	if !nox_xxx_playerCantTalkMB_57A160(pl0) {
		t.Fatalf("client cantTalk should be true")
	}

	dword_5d4594_815704 = false
	dword_5d4594_815708 = false
	if sub_43C6E0() != 1 {
		t.Fatalf("sub_43C6E0 expected 1")
	}
	setCurPlayer(pl0)
	sub_43CF70()
	if sub_43C6E0() != 0 {
		t.Fatalf("sub_43C6E0 expected 0")
	}
	sub_43CF40()
	if sub_43C6E0() != 1 {
		t.Fatalf("sub_43C6E0 expected 1 after CF40")
	}

	_ = sub_554240(server.HostPlayerIndex)
	_ = sub_554240(1)

	// Discover packet helper.
	var srcDisc, dstDisc [128]byte
	_ = nox_xxx_servNetInitialPackets_552A80_discover(srcDisc[:], dstDisc[:])

	// noxnetCheckPassword & checkPingLimits.
	nox_xxx_mapSetDataDefault_416500()
	sst := getServerSettings()
	alloc.StrCopy16(sst.ServerPass78[:], "secret")
	if msg := noxnetCheckPassword(&noxnet.MsgServerPass{Pass: "wrong"}); msg == nil {
		t.Fatalf("expected ErrWrongPassword")
	}
	// Ping limits -1, -1 -> MsgJoinOK.
	*(*int16)(unsafe.Pointer(&sst.RestrictedPingMind105)) = -1
	*(*int16)(unsafe.Pointer(&sst.RestrictedPingMax107)) = -1
	if _, ok := noxnetCheckPassword(&noxnet.MsgServerPass{Pass: "secret"}).(*noxnet.MsgJoinOK); !ok {
		t.Fatalf("expected MsgJoinOK")
	}
	// Non-negative ping limits -> nil + checkPingLimits covers >= 0 branches.
	*(*int16)(unsafe.Pointer(&sst.RestrictedPingMind105)) = 10
	*(*int16)(unsafe.Pointer(&sst.RestrictedPingMax107)) = 200
	if msg := noxnetCheckPassword(&noxnet.MsgServerPass{Pass: "secret"}); msg != nil {
		t.Fatalf("expected nil when ping limits active, got %T", msg)
	}
	if !s.checkPingLimits() {
		t.Fatalf("checkPingLimits returned false")
	}

	// noxnetJoinCheck: cover EVERY SINGLE branch!
	// 1. Wrong version -> ErrWrongVer.
	if msg := noxnetJoinCheck(&noxnet.MsgServerTryJoin{Version: 1}, false, nil); msg == nil {
		t.Fatalf("expected ErrWrongVer")
	}
	baseReq := &noxnet.MsgServerTryJoin{
		Version:     uint32(NOX_CLIENT_VERS_CODE),
		PlayerName:  "Alice",
		Serial:      "SER123",
		PlayerClass: 0,
	}

	// 2. Team / observer cap checks (legacy.Sub_40A740() != 0 requires GameFlag 128 and Settings2.Field52 & 0x8000;
	// Nox_xxx_countObserverPlayers_425BF0 requires GameFlag 0x8000).
	noxflags.SetGame(128 | 0x8000)
	s2 := getSettings2ByInd(0)
	origF52 := s2.Field52
	s2.Field52 |= 0x8000
	t.Cleanup(func() { s2.Field52 = origF52 })

	// 2a. tid == 0 and observer count >= sst.Field53 -> ErrFull.
	sst.Field53 = 0
	if _, ok := noxnetJoinCheck(baseReq, false, nil).(*noxnet.MsgServerError); !ok {
		t.Fatalf("expected ErrFull when tid==0 and obs>=Field53")
	}
	// Setup an observer player (plObs) so countObserverPlayers > 0 and EachReplaceable finds someone!
	plObs, _ := setupDiffPlayerWithUnit(t, s, 1, "ObsPlr", player.Warrior, types.Ptf(50, 50))
	plObs.Field3680 = 0x1 // observer (bit 1 set, bit 0x20 clear)
	// 2b. tid != 0, Teams.ByXxx(tid) != nil, v46 > 0 -> v43 = true!
	s.Teams.Reset()
	tm := s.Teams.Create(1)
	*(*uint32)(unsafe.Add(unsafe.Pointer(tm), 60)) = 7
	reqTeam := *baseReq
	reqTeam.Team = 7
	sst.Field53 = 10
	// a4a == true, Field54 == 0 -> ErrFull!
	*(*uint32)(unsafe.Pointer(&sst.Field54)) = 0
	if _, ok := noxnetJoinCheck(&reqTeam, true, func(ntype.Player) bool { return false }).(*noxnet.MsgServerError); !ok {
		t.Fatalf("expected ErrFull when Field54==0")
	}
	// a4a == true, Field54 != 0, add returns false -> continues EachReplaceable, found == nil.
	// Clear Field3680 bit 1 inside callback so nextReplaceablePlayer advances past plObs.
	*(*uint32)(unsafe.Pointer(&sst.Field54)) = 1
	plObs.Field3680 = 0x1
	_ = noxnetJoinCheck(&reqTeam, true, func(ntype.Player) bool {
		plObs.Field3680 &^= 0x1
		return false
	})
	// a4a == true, Field54 != 0, add returns true -> disconnects replaceable & returns MsgJoinFailed!
	plObs.Active = 1
	plObs.Field3680 = 0x1
	if _, ok := noxnetJoinCheck(&reqTeam, true, func(ntype.Player) bool { return true }).(*noxnet.MsgJoinFailed); !ok {
		t.Fatalf("expected MsgJoinFailed when replaceable found")
	}
	// Re-activate plObs for remaining observer tests.
	plObs.Active = 1
	plObs.Field3680 = 0x1

	// 2c. tid != 0, Teams.ByXxx(tid) == nil:
	reqNoTeam := *baseReq
	reqNoTeam.Team = 999
	// Sub_417DE0() >= sst.Field52 && v46 >= sst.Field53 -> ErrFull.
	sst.Field52 = 0
	sst.Field53 = 0
	if _, ok := noxnetJoinCheck(&reqNoTeam, false, nil).(*noxnet.MsgServerError); !ok {
		t.Fatalf("expected ErrFull when teams>=Field52 and obs>=Field53")
	}
	// Sub_417DE0() < sst.Field52 && v46 > 0 -> v43 = true.
	sst.Field52 = 10
	sst.Field53 = 10
	_ = noxnetJoinCheck(&reqNoTeam, false, nil)
	noxflags.UnsetGame(128 | 0x8000)

	// 3. Allowed list (Flags100 & 0x10 != 0):
	sst.Flags100 = 0x10
	// Empty allowed list -> ErrClosed.
	if _, ok := noxnetJoinCheck(baseReq, false, nil).(*noxnet.MsgServerError); !ok {
		t.Fatalf("expected ErrClosed when not in allowed list")
	}
	// Add two allowed users: "Bob" then "Alice" (covers both sub_4168E0 and sub_4168F0!).
	au1, freeAU1 := alloc.New(allowedUser{})
	defer freeAU1()
	alloc.StrCopy16(au1.Name[:], "Bob")
	au2, freeAU2 := alloc.New(allowedUser{})
	defer freeAU2()
	alloc.StrCopy16(au2.Name[:], "Alice")
	nox_common_list_clear_425760(memmap.PtrOff(0x5D4594, 371364))
	nox_common_list_append_4258E0(memmap.PtrOff(0x5D4594, 371364), (*listItem)(unsafe.Pointer(au1)))
	nox_common_list_append_4258E0(memmap.PtrOff(0x5D4594, 371364), (*listItem)(unsafe.Pointer(au2)))
	// Alice is found -> passes allowed check, continues to ping check -> returns nil (since ping limits are 10..200)!
	if msg := noxnetJoinCheck(baseReq, false, nil); msg != nil {
		t.Fatalf("expected nil for allowed Alice with ping limits, got %T", msg)
	}

	// 4. Banned list (Flags100 & 0x10 == 0):
	sst.Flags100 = 0
	bu1, freeBU1 := alloc.New(bannedUser{})
	defer freeBU1()
	alloc.StrCopyZero(bu1.Serial[:], "0")
	alloc.StrCopy16(bu1.Name[:], "Other")
	bu2, freeBU2 := alloc.New(bannedUser{})
	defer freeBU2()
	alloc.StrCopyZero(bu2.Serial[:], "0")
	alloc.StrCopy16(bu2.Name[:], "Alice")
	nox_common_list_clear_425760(memmap.PtrOff(0x5D4594, 371500))
	nox_common_list_append_4258E0(memmap.PtrOff(0x5D4594, 371500), (*listItem)(unsafe.Pointer(bu1)))
	nox_common_list_append_4258E0(memmap.PtrOff(0x5D4594, 371500), (*listItem)(unsafe.Pointer(bu2)))
	// Banned by name (serial == "0") -> ErrBanned.
	if _, ok := noxnetJoinCheck(baseReq, false, nil).(*noxnet.MsgServerError); !ok {
		t.Fatalf("expected ErrBanned by name")
	}
	// Banned by serial -> ErrBanned.
	alloc.StrCopyZero(bu2.Serial[:], "ser123")
	if _, ok := noxnetJoinCheck(baseReq, false, nil).(*noxnet.MsgServerError); !ok {
		t.Fatalf("expected ErrBanned by serial")
	}
	// Clear bans.
	nox_common_list_clear_425760(memmap.PtrOff(0x5D4594, 371500))

	// 5. Illegal class -> ErrIllegalClass.
	sst.Flags100 = server.ServerFlags(1 << baseReq.PlayerClass)
	if _, ok := noxnetJoinCheck(baseReq, false, nil).(*noxnet.MsgServerError); !ok {
		t.Fatalf("expected ErrIllegalClass")
	}

	// 6. Private server -> MsgPasswordRequired.
	sst.Flags100 = server.ServerPrivate
	if _, ok := noxnetJoinCheck(baseReq, false, nil).(*noxnet.MsgPasswordRequired); !ok {
		t.Fatalf("expected MsgPasswordRequired")
	}

	// 7. Open server with -1/-1 ping limits -> MsgJoinOK.
	sst.Flags100 = 0
	*(*int16)(unsafe.Pointer(&sst.RestrictedPingMind105)) = -1
	*(*int16)(unsafe.Pointer(&sst.RestrictedPingMax107)) = -1
	if _, ok := noxnetJoinCheck(baseReq, false, nil).(*noxnet.MsgJoinOK); !ok {
		t.Fatalf("expected MsgJoinOK")
	}

	// Create client conn so c.Conn is valid for sub_43CC80 BEFORE s.listen (NewClient resets s.NetStr!).
	if cliConn, err := s.NetStr.NewClient(&netstr.Options{BufferSize: 2048}); err == nil {
		origConn := c.Conn
		c.Conn = cliConn
		sub_43CC80()
		cliConn.Close()
		c.Conn = origConn
	}

	// 8. Listen on a free local port with canceled ctx (skips external NAT lookup) + trigger OnReceive!
	probeConn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatalf("probe UDP: %v", err)
	}
	freePort := probeConn.LocalAddr().(*net.UDPAddr).Port
	_ = probeConn.Close()

	legacy.Nox_xxx_servSetPlrLimit_409F80(8)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // canceled ctx prevents any external NAT discovery
	if err := s.listen(ctx, freePort); err != nil {
		t.Fatalf("s.listen(%d): %v", freePort, err)
	}
	t.Cleanup(func() { s.Close() })

	// Trigger s.listen's OnReceive callback cleanly via a localhost UDP handshake!
	origMaxP := s.NetStr.GetMaxPlayers
	s.NetStr.GetMaxPlayers = func() int { return 8 }
	t.Cleanup(func() { s.NetStr.GetMaxPlayers = origMaxP })
	s.NetStr.Xor = false
	if host := s.NetStr.Host(); host != nil {
		if uc, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: freePort}); err == nil {
			defer uc.Close()
			// 1. op=0 (MSG_SERVER_CONNECT) with a0=0xFF opens stream (ind=1) with ns2.onReceive = s.listen's OnReceive.
			_, _ = uc.Write([]byte{0xFF, 0x00, 0x00})
			time.Sleep(5 * time.Millisecond)
			host.RecvLoop(false)
			// 2. Data packet on cid=1, seq=1 (differs from seqRecv=0) invokes callOnReceive -> s.onPacketRaw!
			_, _ = uc.Write([]byte{0x01, 0x01, byte(netmsg.MSG_KEEP_ALIVE)})
			time.Sleep(5 * time.Millisecond)
			host.RecvLoop(false)
		}
	}

	// Also exercise sendSettings (both branches of Sub_40A220 && GetFlag3592).
	saveMemmapBytes(t, 0x587000, 4660, 4)
	s.SetFrame(50)
	s.sendSettings(u0)
	s.flag3592 = true
	*memmap.PtrUint32(0x587000, 4660) = 5
	s.sendSettings(u0)
	*memmap.PtrUint32(0x587000, 4660) = 0
	s.flag3592 = false

	// nox_xxx_netUseMap_4DEE00: include one player with nil PlayerUnit (continue), one host, and one remote player!
	plNil := s.Players.ResetInd(3)
	plNil.Active = 1
	plNil.PlayerUnit = nil
	pl1, _ := setupDiffPlayerWithUnit(t, s, 2, "RemPlr", player.Wizard, types.Ptf(50, 50))
	pl1.PlayerInd = 2
	s.nox_xxx_netUseMap_4DEE00("bunker.map", 0x11223344)

	// nox_xxx_netSendBySock_40EE10: test both empty Kind1 (len(data)==0) and non-empty Kind1!
	s.NetList.ResetByInd(pl0.PlayerIndex(), netlist.Kind1)
	s.nox_xxx_netSendBySock_40EE10(s.NetStr.ByPlayer(pl0), pl0.PlayerIndex(), netlist.Kind1)
	s.NetList.AddToMsgListCli(pl0.PlayerIndex(), netlist.Kind1, []byte{byte(netmsg.MSG_KEEP_ALIVE)})
	s.nox_xxx_netSendBySock_40EE10(s.NetStr.ByPlayer(pl0), pl0.PlayerIndex(), netlist.Kind1)

	// Nox_xxx_netTimerStatus_4D8F50
	Nox_xxx_netTimerStatus_4D8F50(pl0.PlayerIndex(), 10)

	// netSendAudioEvent (u == ev.Obj and u != ev.Obj)
	videoSetWindowSize(image.Pt(640, 480))
	s.netSendAudioEvent(u0, &server.AudioEvent{Sound: 1, Pos: types.Ptf(120, 100), Obj: u0}, 10)
	s.netSendAudioEvent(u0, &server.AudioEvent{Sound: 1, Pos: types.Ptf(120, 100), Obj: nil}, 10)

	// nox_xxx_netPlayerObjSendCamera_519330
	if !s.nox_xxx_netPlayerObjSendCamera_519330(u0) {
		t.Fatalf("netPlayerObjSendCamera failed")
	}
	_ = time.Millisecond
}

func TestDifferentialNetworkLists(t *testing.T) {
	s, c := setupDiffServerClient(t)
	s.NetList.Init()
	nox_common_list_clear_425760(memmap.PtrOff(0x5D4594, 371364))
	nox_common_list_clear_425760(memmap.PtrOff(0x5D4594, 371500))
	t.Cleanup(func() { s.NetList.Free() })

	saveMemmapBytes(t, 0x587000, 4728, 4)
	*memmap.PtrUint32(0x587000, 4728) = 2 // rate = 2

	plHost, _ := setupDiffPlayerWithUnit(t, s, 0, "ListHost", player.Warrior, types.Ptf(100, 100))
	plHost.PlayerInd = server.HostPlayerIndex
	plRem, _ := setupDiffPlayerWithUnit(t, s, 1, "ListRem", player.Wizard, types.Ptf(100, 100))
	plRem.PlayerInd = 1

	// nox_xxx_rateGet_40A6C0
	if nox_xxx_rateGet_40A6C0() != 2 {
		t.Fatalf("rateGet != 2")
	}

	// nox_xxx_chkIsMsgTimestamp_4DF7F0
	if nox_xxx_chkIsMsgTimestamp_4DF7F0(nil) {
		t.Fatalf("nil should not be timestamp")
	}
	if !nox_xxx_chkIsMsgTimestamp_4DF7F0([]byte{byte(netmsg.MSG_TIMESTAMP)}) {
		t.Fatalf("MSG_TIMESTAMP should be true")
	}
	if !nox_xxx_chkIsMsgTimestamp_4DF7F0([]byte{byte(netmsg.MSG_FULL_TIMESTAMP)}) {
		t.Fatalf("MSG_FULL_TIMESTAMP should be true")
	}
	if nox_xxx_chkIsMsgTimestamp_4DF7F0([]byte{byte(netmsg.MSG_MOUSE)}) {
		t.Fatalf("MSG_MOUSE should be false")
	}

	// copyFull & zero3full
	if copyFull(make([]byte, 2), []byte{1, 2, 3}) != 0 {
		t.Fatalf("short copyFull should return 0")
	}
	dst := make([]byte, 4)
	if copyFull(dst, []byte{1, 2, 3}) != 3 {
		t.Fatalf("valid copyFull should return 3")
	}
	if zero3full(make([]byte, 2)) != 0 {
		t.Fatalf("short zero3full should return 0")
	}
	if zero3full(dst) != 3 || dst[0] != 0 || dst[1] != 0 || dst[2] != 0 {
		t.Fatalf("valid zero3full failed")
	}

	// sub_57B930: si==0/255 clamp, match with Frame4 >= frame, match with Frame4 < frame, wrap-around miss!
	var arr [255]server.PlayerNetData
	arr[1] = server.PlayerNetData{Field0: 0, Field2: 5, Frame4: 100}
	if got := sub_57B930(&arr, 0, 5, 50); got != 1 {
		t.Fatalf("sub_57B930(si=0 hit) = %d, want 1", got)
	}
	if got := sub_57B930(&arr, 0, 5, 200); got != 255 {
		t.Fatalf("sub_57B930(stale frame) = %d, want 255", got)
	}
	if got := sub_57B930(&arr, 255, 9, 10); got != 255 {
		t.Fatalf("sub_57B930(si=255 miss) = %d, want 255", got)
	}
	if got := sub_57B930(&arr, 254, 9, 10); got != 255 {
		t.Fatalf("sub_57B930(wrap miss) = %d, want 255", got)
	}

	// nox_netlist_addToMsgListSrv + nox_netlist_receiveCli_494E90 (overflow both host & remote!).
	// Put valid packets in Kind1 and Kind2 for host, then overflow Kind2 so callback calls receiveCli!
	s.NetList.AddToMsgListCli(server.HostPlayerIndex, netlist.Kind1, []byte{byte(netmsg.MSG_REPORT_INVENTORY_LOADED)})
	// Fill Kind2 until overflow triggers flush callback for HostPlayerIndex.
	tsPkt := []byte{byte(netmsg.MSG_FULL_TIMESTAMP), 1, 0, 0, 0}
	for i := 0; i < 600; i++ {
		nox_netlist_addToMsgListSrv(server.HostPlayerIndex, tsPkt)
	}
	// Trigger remote player overflow callback (FlushAndPoll on NetStr.ByPlayer(plRem)).
	for i := 0; i < 600; i++ {
		nox_netlist_addToMsgListSrv(plRem.PlayerIndex(), tsPkt)
	}
	// Direct call to receiveCli with both Kind1 and Kind2 packets.
	s.NetList.ResetByInd(server.HostPlayerIndex, netlist.Kind1)
	s.NetList.InitByInd(server.HostPlayerIndex)
	s.NetList.AddToMsgListCli(server.HostPlayerIndex, netlist.Kind1, []byte{byte(netmsg.MSG_REPORT_INVENTORY_LOADED)})
	nox_netlist_addToMsgListSrv(server.HostPlayerIndex, tsPkt)
	if res := c.nox_netlist_receiveCli_494E90(); res == 0 {
		t.Fatalf("receiveCli returned 0")
	}

	// sub_4DF810 & sub_4DF9B0 direct edge cases.
	s.SetFrame(10)
	netPlayerPlus16 = &plHost.NetData16
	plHost.NetData16[5] = server.PlayerNetData{Field0: 5, Field2: 7, Frame4: 20}

	makeObjPkt := func(op netmsg.Op, f1, f3, f5, f7 uint16, b9, b10, b11 byte) []byte {
		b := make([]byte, 12)
		b[0] = byte(op)
		binary.LittleEndian.PutUint16(b[1:], f1)
		binary.LittleEndian.PutUint16(b[3:], f3)
		binary.LittleEndian.PutUint16(b[5:], f5)
		binary.LittleEndian.PutUint16(b[7:], f7)
		b[9] = b9
		b[10] = b10
		b[11] = b11
		return b
	}

	// sub_4DF810 error paths (short dst / wrong op).
	if sub_4DF810(make([]byte, 10), makeObjPkt(netmsg.MSG_PLAYER_OBJ, 5, 7, 101, 201, 1, 2, 3)) != 0 {
		t.Fatalf("short sub_4DF810 should return 0")
	}
	if sub_4DF810(make([]byte, 20), makeObjPkt(netmsg.MSG_COMPLEX_OBJ, 5, 7, 101, 201, 1, 2, 3)) != 0 {
		t.Fatalf("wrong op sub_4DF810 should return 0")
	}
	// sub_4DF810 cached (v4 != 255) with b2[10] != 255, and uncached (v4 == 255) with b2[10] == 255.
	out := make([]byte, 64)
	if n := sub_4DF810(out, makeObjPkt(netmsg.MSG_PLAYER_OBJ, 5, 7, 101, 201, 1, 2, 3)); n == 0 {
		t.Fatalf("sub_4DF810 cached failed")
	}
	if n := sub_4DF810(out, makeObjPkt(netmsg.MSG_PLAYER_OBJ, 99, 99, 100, 200, 1, 255, 3)); n == 0 {
		t.Fatalf("sub_4DF810 uncached failed")
	}

	// sub_4DF9B0 edge cases:
	if sub_4DF9B0(make([]byte, 7), makeObjPkt(netmsg.MSG_COMPLEX_OBJ, 5, 7, 100, 200, 1, 2, 3), false) != -1 {
		t.Fatalf("sub_4DF9B0 len<8 should return -1")
	}
	if sub_4DF9B0(make([]byte, 9), makeObjPkt(netmsg.MSG_COMPLEX_OBJ, 5, 7, 100, 200, 1, 2, 3), true) != -1 {
		t.Fatalf("sub_4DF9B0 full len<10 should return -1")
	}
	// full with f5 > 6000 -> returns 0!
	if sub_4DF9B0(out, makeObjPkt(netmsg.MSG_COMPLEX_OBJ, 5, 7, 7000, 200, 1, 2, 3), true) != 0 {
		t.Fatalf("sub_4DF9B0 f5>6000 should return 0")
	}
	// full valid (uncached, MSG_PLAYER_OBJ with b2[10] != 255)
	if n := sub_4DF9B0(out, makeObjPkt(netmsg.MSG_PLAYER_OBJ, 88, 88, 300, 400, 1, 2, 3), true); n <= 0 {
		t.Fatalf("sub_4DF9B0 full player failed")
	}
	// delta valid (cached, MSG_COMPLEX_OBJ with b2[10] == 255)
	if n := sub_4DF9B0(out, makeObjPkt(netmsg.MSG_COMPLEX_OBJ, 5, 7, 310, 410, 1, 255, 0), false); n <= 0 {
		t.Fatalf("sub_4DF9B0 delta complex failed")
	}
	// delta valid (other opcode, neither complex nor player)
	if n := sub_4DF9B0(out, makeObjPkt(netmsg.MSG_SIMPLE_OBJ, 5, 7, 315, 415, 0, 0, 0), false); n <= 0 {
		t.Fatalf("sub_4DF9B0 simple failed")
	}

	// sub_4DF8F0 & sub_4DF5E0 edge cases:
	pli := plHost.PlayerIndex()
	s.NetList.InitByInd(pli)
	if sub_4DF8F0(pli, out) != 0 {
		t.Fatalf("empty Kind2 sub_4DF8F0 should return 0")
	}
	netPlayerK1 = 500
	netPlayerK2 = 500
	// Add short packet (<9 bytes), out-of-range dk1 (>4064), negative dk1/dk2 within 254, and far dk2 (>127).
	nox_netlist_addToMsgListSrv(pli, []byte{1, 2, 3})                                    // len < 9
	nox_netlist_addToMsgListSrv(pli, makeObjPkt(netmsg.MSG_SIMPLE_OBJ, 1, 1, 5000, 500, 0, 0, 0)) // dk1=4500 > 4064
	if sub_4DF8F0(pli, out) != 0 {
		t.Fatalf("only unreachable packets should return 0")
	}
	// Add packet with k1b < k1a and k2b < k2a, dk1=200 (needs v4=254 -> full=true, off=1), dk2=200.
	nox_netlist_addToMsgListSrv(pli, makeObjPkt(netmsg.MSG_SIMPLE_OBJ, 1, 1, 300, 300, 0, 0, 0))
	// Call with short p1 (len=8) so sub_4DF9B0 returns -1 -> returns off (1) without freeing!
	if got := sub_4DF8F0(pli, make([]byte, 8)); got != 1 {
		t.Fatalf("sub_4DF8F0 short buf = %d, want 1", got)
	}
	// Call with full buf -> succeeds and frees!
	if got := sub_4DF8F0(pli, out); got <= 1 {
		t.Fatalf("sub_4DF8F0 far packet = %d, want >1", got)
	}
	// Test dk2 >= max rejection path in sub_4DF5E0 (dk1 < 127, dk2 = 200 >= 127).
	s.NetList.InitByInd(pli)
	netPlayerK1 = 500
	netPlayerK2 = 500
	nox_netlist_addToMsgListSrv(pli, makeObjPkt(netmsg.MSG_SIMPLE_OBJ, 1, 1, 510, 700, 0, 0, 0))
	if sub_4DF5E0(pli, 127) != nil {
		t.Fatalf("expected nil when dk2 >= max")
	}

	// Server.sendPoll: exercise ALL branches!
	var connID netlib.StreamID = diffStreamID(plRem.PlayerIndex())
	rpli := plRem.PlayerIndex()

	// 1. sendPoll where sub_4DF810 returns 0 (buffer too small for MSG_PLAYER_OBJ -> off--; return off).
	s.NetList.InitByInd(rpli)
	s.NetList.ResetByInd(rpli, netlist.Kind1)
	nox_netlist_addToMsgListSrv(rpli, []byte{byte(netmsg.MSG_TIMESTAMP), 1, 0})
	nox_netlist_addToMsgListSrv(rpli, makeObjPkt(netmsg.MSG_PLAYER_OBJ, 5, 7, 100, 100, 1, 2, 3))
	if n := s.sendPoll(connID, make([]byte, 10)); n != 3 {
		t.Fatalf("sendPoll short player obj = %d, want 3", n)
	}

	// 2. sendPoll full flow: timestamp + player obj + extra Kind2 obj + Kind1 sentry ray skipped/sent + Kind1 overflow!
	s.NetList.InitByInd(rpli)
	s.NetList.ResetByInd(rpli, netlist.Kind1)
	nox_netlist_addToMsgListSrv(rpli, []byte{byte(netmsg.MSG_TIMESTAMP), 1, 0})
	nox_netlist_addToMsgListSrv(rpli, makeObjPkt(netmsg.MSG_PLAYER_OBJ, 5, 7, 100, 100, 1, 2, 3))
	nox_netlist_addToMsgListSrv(rpli, makeObjPkt(netmsg.MSG_SIMPLE_OBJ, 6, 8, 120, 120, 0, 0, 0))
	s.NetList.AddToMsgListCli(rpli, netlist.Kind1, []byte{byte(netmsg.MSG_FX_SENTRY_RAY), 1, 2})
	s.NetList.AddToMsgListCli(rpli, netlist.Kind1, []byte{byte(netmsg.MSG_KEEP_ALIVE)})
	s.SetFrame(1) // odd frame -> 1 % 2 != 0
	origD2650652 := legacy.Get_dword_5d4594_2650652()
	nox_common_list_clear_425760(memmap.PtrOff(0x5D4594, 371364))
	nox_common_list_clear_425760(memmap.PtrOff(0x5D4594, 371500))
	t.Cleanup(func() { legacy.Set_dword_5d4594_2650652(origD2650652) })
	legacy.Set_dword_5d4594_2650652(1)
	noxflags.UnsetGame(noxflags.GameFlag4)
	pollBuf := make([]byte, 256)
	if n := s.sendPoll(connID, pollBuf); n == 0 {
		t.Fatalf("sendPoll returned 0")
	}
	if getNetPlayerBufSize() == 0 {
		t.Fatalf("expected non-zero getNetPlayerBufSize")
	}

	// 3. sendPoll Kind1 copyFull == 0 early return!
	s.NetList.InitByInd(rpli)
	s.NetList.ResetByInd(rpli, netlist.Kind1)
	s.NetList.AddToMsgListCli(rpli, netlist.Kind1, []byte{byte(netmsg.MSG_KEEP_ALIVE), 1, 2, 3, 4})
	if n := s.sendPoll(connID, make([]byte, 2)); n != 0 {
		t.Fatalf("sendPoll Kind1 overflow = %d, want 0", n)
	}

	// 4. sendPoll important packets loop (normal copy + copyFull == 0 break)!
	s.SetTickRate(30)
	saveMemmapBytes(t, 0x5D4594, uintptr(1565124+12*int(rpli)), 12)
	*memmap.PtrUint8(0x5D4594, uintptr(1565125+12*int(rpli))) = 1
	s.NetList.ResetByInd(rpli, netlist.Kind1)
	s.NetList.InitByInd(rpli)
	legacy.Set_dword_5d4594_2650652(0)
	noxflags.SetGame(noxflags.GameHost)
	plRem.Field3680 |= 0x10
	legacy.Set_dword_5d4594_2649712(1 << uint(rpli))
	s.SetFrame(20)
	Nox_xxx_netTimerStatus_4D8F50(rpli, 99) // sends 13-byte MSG_TIMER_STATUS as important!
	s.NetList.ResetByInd(rpli, netlist.Kind1)
	if n := s.sendPoll(connID, make([]byte, 256)); n == 0 {
		t.Fatalf("expected important packet to be copied in sendPoll")
	}
	// Advance frame so retransmit triggers, and call sendPoll with 2-byte buf so important-drain copyFull returns 0 and breaks!
	s.SetFrame(200)
	Nox_xxx_netTimerStatus_4D8F50(rpli, 100)
	s.NetList.ResetByInd(rpli, netlist.Kind1)
	_ = s.sendPoll(connID, make([]byte, 2))
	legacy.Set_dword_5d4594_2649712(0)
}
