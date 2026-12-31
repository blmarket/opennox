package discover

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	noxdiscover "github.com/opennox/libs/noxnet/discover"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/lobby"
	"github.com/opennox/xwis"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

func saveRegistries(t *testing.T) {
	t.Helper()
	origBackends := make(map[string]SearchFunc, len(backends))
	for k, v := range backends {
		origBackends[k] = v
	}
	origFallback := make(map[string]SearchFunc, len(fallback))
	for k, v := range fallback {
		origFallback[k] = v
	}
	t.Cleanup(func() {
		backends = origBackends
		fallback = origFallback
	})
}

func buildServerInfoPacket(token uint32, name, mname string, cur, max byte, status1, status2 byte, flags uint16, questStage uint16) []byte {
	msg := &noxdiscover.MsgServerInfo{
		PlayersCur: cur,
		PlayersMax: max,
		MapName:    mname,
		Status1:    status1,
		Status2:    status2,
		Flags:      flags,
		Token:      token,
		ServerName: name,
	}
	data := make([]byte, 2, 128)
	data[0] = 0
	data[1] = 0
	data, err := netmsg.Append(data, msg)
	if err != nil {
		panic(err)
	}
	if len(data) < 70 {
		data = append(data, make([]byte, 70-len(data))...)
	}
	binary.LittleEndian.PutUint16(data[68:], questStage)
	return data
}

func decodeDiscoverToken(buf []byte) (uint32, bool) {
	if len(buf) < 2 {
		return 0, false
	}
	var m noxdiscover.MsgDiscover
	if _, err := netmsg.Decode(buf[2:], &m); err != nil {
		return 0, false
	}
	return m.Token, true
}

func TestDifferentialHelpersAndRegistration(t *testing.T) {
	saveRegistries(t)

	// RegisterBackend and duplicate panic.
	backends = make(map[string]SearchFunc)
	fallback = make(map[string]SearchFunc)
	called := false
	RegisterBackend("custom", func(ctx context.Context, log *slog.Logger, out chan<- Server) error {
		called = true
		return nil
	})
	require.Panics(t, func() {
		RegisterBackend("custom", func(ctx context.Context, log *slog.Logger, out chan<- Server) error { return nil })
	})
	require.NoError(t, backends["custom"](context.Background(), testLogger(), nil))
	require.True(t, called)

	// RegisterFallback and duplicate panic.
	RegisterFallback("fb", func(ctx context.Context, log *slog.Logger, out chan<- Server) error { return nil })
	require.Panics(t, func() {
		RegisterFallback("fb", func(ctx context.Context, log *slog.Logger, out chan<- Server) error { return nil })
	})

	// isTimeout.
	require.False(t, isTimeout(nil))
	require.True(t, isTimeout(context.Canceled))
	require.True(t, isTimeout(context.DeadlineExceeded))
	require.False(t, isTimeout(errors.New("boom")))

	// mergeInfo.
	base := lobby.Game{Name: "A", Map: "estate", Mode: lobby.ModeArena, Players: lobby.PlayersInfo{Cur: 1, Max: 8}}
	require.Equal(t, base, mergeInfo(base, nil))
	merged := mergeInfo(lobby.Game{}, &lobby.Game{Name: "B", Map: "bunker", Mode: lobby.ModeCTF, Players: lobby.PlayersInfo{Cur: 3, Max: 16}})
	require.Equal(t, "B", merged.Name)
	require.Equal(t, "bunker", merged.Map)
	require.Equal(t, lobby.ModeCTF, merged.Mode)
	require.Equal(t, 3, merged.Players.Cur)
	require.Equal(t, 16, merged.Players.Max)
	merged2 := mergeInfo(base, &lobby.Game{Name: "Other", Map: "other", Mode: lobby.ModeQuest, Players: lobby.PlayersInfo{Cur: 5, Max: 12}})
	require.Equal(t, "A", merged2.Name)
	require.Equal(t, "estate", merged2.Map)
	require.Equal(t, lobby.ModeArena, merged2.Mode)
	require.Equal(t, 5, merged2.Players.Cur)
	require.Equal(t, 12, merged2.Players.Max)

	// gameFlagsToMode for all modes + custom.
	modeCases := []struct {
		flag noxflags.GameFlag
		want lobby.GameMode
	}{
		{noxflags.GameModeKOTR, lobby.ModeKOTR},
		{noxflags.GameModeCTF, lobby.ModeCTF},
		{noxflags.GameModeFlagBall, lobby.ModeFlagBall},
		{noxflags.GameModeChat, lobby.ModeChat},
		{noxflags.GameModeArena, lobby.ModeArena},
		{noxflags.GameModeElimination, lobby.ModeElimination},
		{noxflags.GameModeQuest, lobby.ModeQuest},
		{noxflags.GameModeCoop, lobby.ModeCoop},
		{0, lobby.ModeCustom},
	}
	for _, tc := range modeCases {
		require.Equal(t, tc.want, gameFlagsToMode(tc.flag))
	}

	// encodeGameDiscovery / decodeGameInfo / convGameInfo.
	disc := encodeGameDiscovery(0x12345678)
	tok, ok := decodeDiscoverToken(disc)
	require.True(t, ok)
	require.Equal(t, uint32(0x12345678), tok)

	require.Nil(t, decodeGameInfo([]byte{0}))
	require.Nil(t, decodeGameInfo([]byte{0, 0, 0xFF, 0xFF}))

	addr := netip.MustParseAddrPort("127.0.0.1:18590")
	pktOpen := buildServerInfoPacket(42, "SrvOpen", "ESTATE", 2, 16, 0x00, 0x00, uint16(noxflags.GameModeArena), 0)
	mOpen := decodeGameInfo(pktOpen)
	require.NotNil(t, mOpen)
	gOpen := convGameInfo(addr, mOpen, pktOpen)
	require.Equal(t, lobby.AccessOpen, gOpen.Access)
	require.Equal(t, "estate", gOpen.Map)
	require.Equal(t, "SrvOpen", gOpen.Name)
	require.Equal(t, 2, gOpen.Players.Cur)
	require.Equal(t, 16, gOpen.Players.Max)
	require.Nil(t, gOpen.Quest)

	pktClosed := buildServerInfoPacket(43, "SrvClosed", "bunker", 1, 8, 0x00, 0x10, uint16(noxflags.GameModeQuest), 7)
	mClosed := decodeGameInfo(pktClosed)
	require.NotNil(t, mClosed)
	gClosed := convGameInfo(addr, mClosed, pktClosed)
	require.Equal(t, lobby.AccessClosed, gClosed.Access)
	require.NotNil(t, gClosed.Quest)
	require.Equal(t, 7, gClosed.Quest.Stage)

	pktPass := buildServerInfoPacket(44, "SrvPass", "bunker", 1, 8, 0x00, 0x20, uint16(noxflags.GameModeCTF), 0)
	mPass := decodeGameInfo(pktPass)
	require.NotNil(t, mPass)
	gPass := convGameInfo(addr, mPass, pktPass)
	require.Equal(t, lobby.AccessPassword, gPass.Access)

	// infoSetDefaults.
	var xi xwis.GameInfo
	infoSetDefaults(&xi)
	require.Equal(t, "OpenNox Server", xi.Name)
	require.Equal(t, "estate", xi.Map)
	require.Equal(t, xwis.MapTypeChat, xi.MapType)
	require.Equal(t, xwis.Res1024x768, xi.Resolution)
	require.Equal(t, 32, xi.MaxPlayers)

	xi2 := xwis.GameInfo{Name: "N", Map: "M", MapType: xwis.MapTypeArena, Resolution: xwis.Res800x600, MaxPlayers: 10}
	infoSetDefaults(&xi2)
	require.Equal(t, "N", xi2.Name)
	require.Equal(t, "M", xi2.Map)
	require.Equal(t, xwis.MapTypeArena, xi2.MapType)
	require.Equal(t, xwis.Res800x600, xi2.Resolution)
	require.Equal(t, 10, xi2.MaxPlayers)
}

func startLocalUDPResponder(t *testing.T, handler func(conn *net.UDPConn, buf []byte, addr *net.UDPAddr)) (*net.UDPConn, netip.AddrPort) {
	t.Helper()
	srv, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	require.NoError(t, err)
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 256)
		for {
			n, addr, err := srv.ReadFromUDP(buf)
			if err != nil {
				return
			}
			handler(srv, append([]byte(nil), buf[:n]...), addr)
		}
	}()
	t.Cleanup(func() {
		_ = srv.Close()
		<-done
	})
	ap := srv.LocalAddr().(*net.UDPAddr).AddrPort()
	return srv, ap
}

func TestDifferentialPingerAndPingAll(t *testing.T) {
	// Responder that sends malformed, wrong-token, then valid response.
	_, srvAddr := startLocalUDPResponder(t, func(conn *net.UDPConn, buf []byte, addr *net.UDPAddr) {
		tok, ok := decodeDiscoverToken(buf)
		if !ok {
			return
		}
		_, _ = conn.WriteToUDP([]byte{0x01}, addr)                                                          // malformed (<2 bytes)
		_, _ = conn.WriteToUDP(buildServerInfoPacket(tok+1, "Wrong", "m", 1, 2, 0, 0, 0, 0), addr)          // unknown token
		_, _ = conn.WriteToUDP(buildServerInfoPacket(tok, "EchoSrv", "ESTATE", 3, 12, 0, 0, 0, 0), addr)    // valid
	})

	// Second responder that replies from a DIFFERENT socket (triggers "cannot find server" in PingAll).
	altReplyConn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	require.NoError(t, err)
	t.Cleanup(func() { _ = altReplyConn.Close() })
	_, mismatchAddr := startLocalUDPResponder(t, func(_ *net.UDPConn, buf []byte, addr *net.UDPAddr) {
		tok, ok := decodeDiscoverToken(buf)
		if !ok {
			return
		}
		_, _ = altReplyConn.WriteToUDP(buildServerInfoPacket(tok, "Alt", "m", 1, 4, 0, 0, 0, 0), addr)
	})

	// Silent responder (never replies -> timeout).
	_, silentAddr := startLocalUDPResponder(t, func(_ *net.UDPConn, _ []byte, _ *net.UDPAddr) {})

	pc, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	require.NoError(t, err)
	defer pc.Close()

	// Pinger direct tests.
	p := NewPinger(testLogger(), pc)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	g, err := p.Ping(ctx, srvAddr)
	require.NoError(t, err)
	require.Equal(t, "EchoSrv", g.Name)

	// Ping timeout.
	shortCtx, shortCancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer shortCancel()
	_, err = p.Ping(shortCtx, silentAddr)
	require.ErrorIs(t, err, context.DeadlineExceeded)

	// Unbuffered out channel blocked -> Close() interrupts `case <-p.stop: return`.
	blockedCh := make(chan *lobby.Game)
	require.NoError(t, p.SendPing(blockedCh, srvAddr))
	time.Sleep(25 * time.Millisecond)
	require.NoError(t, p.Close())
	// Double close returns nil.
	require.NoError(t, p.Close())

	// PingAll: without deadline in ctx (Wait: keep fast by having all respond), and with deadline + timeout + mismatch + SendPing error.
	arrFast := []Server{
		{IP: srvAddr.Addr(), Game: lobby.Game{Port: int(srvAddr.Port())}},
	}
	require.NoError(t, PingAll(context.Background(), testLogger(), pc, arrFast))
	require.Equal(t, "EchoSrv", arrFast[0].Name)
	require.True(t, arrFast[0].NoPing)

	arrMixed := []Server{
		{IP: srvAddr.Addr(), Game: lobby.Game{Port: int(srvAddr.Port())}},
		{IP: mismatchAddr.Addr(), Game: lobby.Game{Port: int(mismatchAddr.Port())}},
		{IP: silentAddr.Addr(), Game: lobby.Game{Port: int(silentAddr.Port())}},
		// IPv6 address on udp4 socket triggers WriteTo error in SendPing.
		{IP: netip.MustParseAddr("::1"), Game: lobby.Game{Port: 18590}},
	}
	ctxMixed, cancelMixed := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancelMixed()
	err = PingAll(ctxMixed, testLogger(), pc, arrMixed)
	require.Error(t, err)
	require.Equal(t, "EchoSrv", arrMixed[0].Name)

	// Closing pc externally causes read() to record p.err, then SendPing & Ping return p.err.
	pcClosed, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	require.NoError(t, err)
	pErr := NewPinger(testLogger(), pcClosed)
	_ = pcClosed.Close()
	<-pErr.done
	_, err = pErr.Ping(context.Background(), srvAddr)
	require.Error(t, err)
	require.NoError(t, pErr.Close())
}

func TestDifferentialEachServerAndListServers(t *testing.T) {
	saveRegistries(t)
	origListenUDP := listenUDP
	t.Cleanup(func() { listenUDP = origListenUDP })

	_, srvAddr := startLocalUDPResponder(t, func(conn *net.UDPConn, buf []byte, addr *net.UDPAddr) {
		tok, ok := decodeDiscoverToken(buf)
		if !ok {
			return
		}
		_, _ = conn.WriteToUDP(buildServerInfoPacket(tok, "LiveSrv", "estate", 4, 16, 0, 0, 0, 0), addr)
	})
	_, silentAddr := startLocalUDPResponder(t, func(_ *net.UDPConn, _ []byte, _ *net.UDPAddr) {})

	altConn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	require.NoError(t, err)
	t.Cleanup(func() { _ = altConn.Close() })
	_, mismatchAddr := startLocalUDPResponder(t, func(_ *net.UDPConn, buf []byte, addr *net.UDPAddr) {
		tok, ok := decodeDiscoverToken(buf)
		if !ok {
			return
		}
		_, _ = altConn.WriteToUDP(buildServerInfoPacket(tok, "Mismatch", "estate", 1, 2, 0, 0, 0, 0), addr)
	})

	// 1. Primary finds servers + multiple backend errors + fnc error.
	backends = map[string]SearchFunc{
		"b1": func(ctx context.Context, log *slog.Logger, out chan<- Server) error {
			out <- Server{IP: srvAddr.Addr(), Source: "b1", Game: lobby.Game{Port: int(srvAddr.Port())}}
			return errors.New("b1 err")
		},
		"b2": func(ctx context.Context, log *slog.Logger, out chan<- Server) error {
			return errors.New("b2 err")
		},
		"b3": func(ctx context.Context, log *slog.Logger, out chan<- Server) error {
			return context.DeadlineExceeded // ignored timeout
		},
	}
	fallback = map[string]SearchFunc{}

	var got []Server
	err = EachServer(context.Background(), testLogger(), func(s Server) error {
		got = append(got, s)
		return nil
	})
	require.Error(t, err)
	require.Len(t, got, 1)

	stopErr := errors.New("stop early")
	err = EachServer(context.Background(), testLogger(), func(s Server) error {
		return stopErr
	})
	require.ErrorIs(t, err, stopErr)

	// 2. Fallback paths: fallback finds servers; fallback fails with err1!=nil; fallback fails with err1==nil; fallback empty with nil.
	backends = map[string]SearchFunc{
		"empty": func(ctx context.Context, log *slog.Logger, out chan<- Server) error { return nil },
	}
	fallback = map[string]SearchFunc{
		"fb": func(ctx context.Context, log *slog.Logger, out chan<- Server) error {
			out <- Server{IP: srvAddr.Addr(), Source: "fb", NoPing: true, Game: lobby.Game{Port: int(srvAddr.Port())}}
			return nil
		},
	}
	got = nil
	ctxDL, cancelDL := context.WithTimeout(context.Background(), time.Second)
	defer cancelDL()
	require.NoError(t, EachServer(ctxDL, testLogger(), func(s Server) error {
		got = append(got, s)
		return nil
	}))
	require.Len(t, got, 1)

	// Fallback fails, primary succeeds with 0 servers.
	fallback = map[string]SearchFunc{
		"fb": func(ctx context.Context, log *slog.Logger, out chan<- Server) error { return errors.New("fb fail") },
	}
	require.NoError(t, EachServer(context.Background(), testLogger(), func(s Server) error { return nil }))

	// Both primary and fallback fail with 0 servers.
	backends = map[string]SearchFunc{
		"p": func(ctx context.Context, log *slog.Logger, out chan<- Server) error { return errors.New("p fail") },
	}
	require.Error(t, EachServer(context.Background(), testLogger(), func(s Server) error { return nil }))

	// Fallback succeeds with 0 servers.
	fallback = map[string]SearchFunc{
		"fb": func(ctx context.Context, log *slog.Logger, out chan<- Server) error { return nil },
	}
	require.Error(t, EachServer(context.Background(), testLogger(), func(s Server) error { return nil }))

	// 3. PingEachServer: listenUDP error, pc==nil success (ping ok + ping error + NoPing), and >10 servers filling final channel -> ctx.Done().
	listenUDP = func(network string, laddr *net.UDPAddr) (*net.UDPConn, error) {
		return nil, errors.New("udp listen fail")
	}
	require.Error(t, PingEachServer(context.Background(), testLogger(), nil, func(s Server) error { return nil }))
	_, err = ListServers(context.Background(), testLogger())
	require.Error(t, err)
	listenUDP = origListenUDP

	backends = map[string]SearchFunc{
		"mix": func(ctx context.Context, log *slog.Logger, out chan<- Server) error {
			out <- Server{IP: srvAddr.Addr(), Source: "mix", Game: lobby.Game{Port: int(srvAddr.Port())}}
			out <- Server{IP: netip.MustParseAddr("::1"), Source: "mix", Game: lobby.Game{Port: 18590}} // ping error
			out <- Server{IP: srvAddr.Addr(), Source: "mix", NoPing: true, Game: lobby.Game{Name: "NoPing", Port: 1}}
			return nil
		},
	}
	got = nil
	ctxPing, cancelPing := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancelPing()
	require.NoError(t, PingEachServer(ctxPing, testLogger(), nil, func(s Server) error {
		got = append(got, s)
		return nil
	}))
	require.Len(t, got, 3)

	// >10 NoPing servers block on final (cap 10) until ctx cancels.
	backends = map[string]SearchFunc{
		"many": func(ctx context.Context, log *slog.Logger, out chan<- Server) error {
			for i := 0; i < 15; i++ {
				select {
				case out <- Server{IP: srvAddr.Addr(), NoPing: true, Game: lobby.Game{Port: 1000 + i}}:
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			return nil
		},
	}
	ctxMany, cancelMany := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancelMany()
	_ = PingEachServer(ctxMany, testLogger(), nil, func(s Server) error { return nil })

	// 4. ListServers (without deadline) where server replies before pingIn closes (remaining <= 0 branch) + priority dedup.
	backends = map[string]SearchFunc{
		"fast": func(ctx context.Context, log *slog.Logger, out chan<- Server) error {
			// Emit higher priority (2), then lower priority (-1) for same key, then higher (3) ignored.
			out <- Server{IP: srvAddr.Addr(), Priority: 2, Game: lobby.Game{Name: "Low", Port: int(srvAddr.Port())}}
			out <- Server{IP: srvAddr.Addr(), Priority: -1, Game: lobby.Game{Name: "High", Port: int(srvAddr.Port())}}
			out <- Server{IP: srvAddr.Addr(), Priority: 3, Game: lobby.Game{Name: "Ignored", Port: int(srvAddr.Port())}}
			// Wait briefly so ping response arrives while pingIn is still open.
			time.Sleep(30 * time.Millisecond)
			return nil
		},
	}
	list, err := ListServers(context.Background(), testLogger())
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.Equal(t, "High", list[0].Name)
	require.True(t, list[0].NoPing)

	// 5. ListServersWith: delayed reply (arrives in second loop), mismatch reply ("cannot find server"), timeout, SendPing error, backend error.
	_, delayedAddr := startLocalUDPResponder(t, func(conn *net.UDPConn, buf []byte, addr *net.UDPAddr) {
		tok, ok := decodeDiscoverToken(buf)
		if !ok {
			return
		}
		time.Sleep(25 * time.Millisecond)
		_, _ = conn.WriteToUDP(buildServerInfoPacket(tok, "Delayed", "estate", 2, 8, 0, 0, 0, 0), addr)
	})
	backends = map[string]SearchFunc{
		"all": func(ctx context.Context, log *slog.Logger, out chan<- Server) error {
			out <- Server{IP: delayedAddr.Addr(), Game: lobby.Game{Port: int(delayedAddr.Port())}}
			out <- Server{IP: mismatchAddr.Addr(), Game: lobby.Game{Port: int(mismatchAddr.Port())}}
			out <- Server{IP: silentAddr.Addr(), Game: lobby.Game{Port: int(silentAddr.Port())}}
			out <- Server{IP: netip.MustParseAddr("::1"), Game: lobby.Game{Port: 18590}} // SendPing error
			return errors.New("backend warning")
		},
	}
	pc, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	require.NoError(t, err)
	defer pc.Close()
	ctxList, cancelList := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancelList()
	list, err = ListServersWith(ctxList, testLogger(), pc)
	require.Error(t, err)
	require.Len(t, list, 4)

	// 6. ListServersWith with already-canceled ctx exercises `case <-ctx.Done():` when sending to pingIn.
	backends = map[string]SearchFunc{
		"canceled": func(ctx context.Context, log *slog.Logger, out chan<- Server) error {
			// Emit multiple servers ignoring ctx so EachServer's callback sees ctx.Done().
			for i := 0; i < 5; i++ {
				out <- Server{IP: srvAddr.Addr(), Game: lobby.Game{Port: 2000 + i}}
			}
			return nil
		},
	}
	canceledCtx, cancelNow := context.WithCancel(context.Background())
	cancelNow()
	_, _ = ListServersWith(canceledCtx, testLogger(), pc)
}

func TestDifferentialStaticBackend(t *testing.T) {
	origDir, err := os.Getwd()
	require.NoError(t, err)
	tmp := t.TempDir()
	require.NoError(t, os.Chdir(tmp))
	t.Cleanup(func() { _ = os.Chdir(origDir) })

	staticBackend := backends["static"]
	require.NotNil(t, staticBackend)

	// Missing file.
	out := make(chan Server, 10)
	require.NoError(t, staticBackend(context.Background(), testLogger(), out))
	require.Empty(t, out)

	// Unreadable file (chmod 0000) -> os.Open non-IsNotExist error.
	unreadable := filepath.Join(tmp, "unreadable.txt")
	require.NoError(t, os.WriteFile(unreadable, []byte("127.0.0.1\n"), 0o600))
	require.NoError(t, os.Chmod(unreadable, 0o000))
	t.Cleanup(func() { _ = os.Chmod(unreadable, 0o600) })
	if os.Geteuid() != 0 {
		_, err = staticIPs(testLogger(), unreadable)
		require.Error(t, err)
	}

	// Directory -> scanner read error (EISDIR).
	dirPath := filepath.Join(tmp, "adir")
	require.NoError(t, os.Mkdir(dirPath, 0o755))
	_, err = staticIPs(testLogger(), dirPath)
	require.Error(t, err)

	// Valid game_ip.txt with comment, ip:port, plain ip, and invalid line.
	content := "# comment\n127.0.0.1:18591\n127.0.0.2\nnot-an-ip\n"
	require.NoError(t, os.WriteFile(filepath.Join(tmp, StaticFile), []byte(content), 0o600))

	list, err := staticIPs(testLogger(), StaticFile)
	require.Error(t, err) // invalid line recorded in last
	require.Len(t, list, 2)
	require.Equal(t, 18591, list[0].Port)
	require.Equal(t, 18590, list[1].Port)

	// Registered backend sends servers with Priority=-1.
	out = make(chan Server, 10)
	require.NoError(t, staticBackend(context.Background(), testLogger(), out))
	require.Len(t, out, 2)
	s1 := <-out
	require.Equal(t, -1, s1.Priority)

	// Canceled ctx + unbuffered out -> returns ctx.Err().
	cctx, ccancel := context.WithCancel(context.Background())
	ccancel()
	err = staticBackend(cctx, testLogger(), make(chan Server))
	require.ErrorIs(t, err, context.Canceled)
}

func TestDifferentialLobbyBackend(t *testing.T) {
	origLobby := LobbyServer
	t.Cleanup(func() { LobbyServer = origLobby })

	lobbyBackend := backends["lobby"]
	require.NotNil(t, lobbyBackend)

	// Error response from lobby server.
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "fail", http.StatusInternalServerError)
	}))
	defer errSrv.Close()
	LobbyServer = errSrv.URL
	require.Error(t, lobbyBackend(context.Background(), testLogger(), make(chan Server, 5)))

	// Valid response with 1 invalid IP and 2 valid IPs.
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := struct {
			Data lobby.ServerListResp `json:"data"`
		}{
			Data: lobby.ServerListResp{
				{Game: lobby.Game{Name: "Bad", Address: "invalid-ip", Port: 18590}},
				{Game: lobby.Game{Name: "Good1", Address: "127.0.0.1", Port: 18590}},
				{Game: lobby.Game{Name: "Good2", Address: "127.0.0.2", Port: 18591}},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer okSrv.Close()
	LobbyServer = okSrv.URL

	out := make(chan Server, 10)
	require.NoError(t, lobbyBackend(context.Background(), testLogger(), out))
	require.Len(t, out, 2)
	s := <-out
	require.Equal(t, "Good1", s.Name)
	require.Equal(t, "lobby", s.Source)

	// Canceled ctx while sending to unbuffered out.
	ctx, cancel := context.WithCancel(context.Background())
	// Cancel right after HTTP response is written by using a server that lets the GET succeed,
	// and an unbuffered out channel with a goroutine canceling ctx shortly after.
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	err := lobbyBackend(ctx, testLogger(), make(chan Server))
	require.ErrorIs(t, err, context.Canceled)
}

type mockLANPacket struct {
	data []byte
	addr netip.AddrPort
	err  error
}

type mockLANConn struct {
	writeErr error
	packets  chan mockLANPacket
	closed   chan struct{}
	once     sync.Once
	onWrite  func(token uint32)
}

func (m *mockLANConn) Close() error {
	m.once.Do(func() { close(m.closed) })
	return nil
}

func (m *mockLANConn) WriteTo(b []byte, addr net.Addr) (int, error) {
	if m.writeErr != nil {
		return 0, m.writeErr
	}
	if m.onWrite != nil {
		if tok, ok := decodeDiscoverToken(b); ok {
			m.onWrite(tok)
		}
	}
	return len(b), nil
}

func (m *mockLANConn) ReadFromUDPAddrPort(b []byte) (int, netip.AddrPort, error) {
	select {
	case <-m.closed:
		return 0, netip.AddrPort{}, net.ErrClosed
	case p := <-m.packets:
		if p.err != nil {
			return 0, netip.AddrPort{}, p.err
		}
		n := copy(b, p.data)
		return n, p.addr, nil
	}
}

func TestDifferentialLANBackend(t *testing.T) {
	origLanListen := lanListen
	origListenUDP := listenUDP
	t.Cleanup(func() {
		lanListen = origLanListen
		listenUDP = origListenUDP
	})

	// Exercise default lanListen (both success and error).
	c, err := lanListen()
	require.NoError(t, err)
	require.NoError(t, c.Close())

	lanBackend := backends["lan"]
	require.NotNil(t, lanBackend)

	// 1. lanListen error.
	lanListen = func() (lanConn, error) { return nil, errors.New("listen fail") }
	require.Error(t, lanBackend(context.Background(), testLogger(), make(chan Server, 5)))

	// 2. WriteTo error.
	lanListen = func() (lanConn, error) {
		return &mockLANConn{writeErr: errors.New("write fail"), packets: make(chan mockLANPacket), closed: make(chan struct{})}, nil
	}
	require.Error(t, lanBackend(context.Background(), testLogger(), make(chan Server, 5)))

	// 3. Full packet flow: malformed, wrong token, IPv6 skip, valid IPv4, then read error.
	lanListen = func() (lanConn, error) {
		mc := &mockLANConn{packets: make(chan mockLANPacket, 10), closed: make(chan struct{})}
		mc.onWrite = func(tok uint32) {
			mc.packets <- mockLANPacket{data: []byte{0}, addr: netip.MustParseAddrPort("127.0.0.1:18590")}
			mc.packets <- mockLANPacket{data: buildServerInfoPacket(tok+1, "BadTok", "m", 1, 2, 0, 0, 0, 0), addr: netip.MustParseAddrPort("127.0.0.1:18590")}
			mc.packets <- mockLANPacket{data: buildServerInfoPacket(tok, "IPv6", "m", 1, 2, 0, 0, 0, 0), addr: netip.MustParseAddrPort("[::1]:18590")}
			mc.packets <- mockLANPacket{data: buildServerInfoPacket(tok, "LANSrv", "estate", 2, 8, 0, 0, 0, 0), addr: netip.MustParseAddrPort("127.0.0.1:18590")}
			mc.packets <- mockLANPacket{err: errors.New("read fail")}
		}
		return mc, nil
	}
	out := make(chan Server, 5)
	err = lanBackend(context.Background(), testLogger(), out)
	require.Error(t, err)
	require.Len(t, out, 1)
	srv := <-out
	require.Equal(t, "LANSrv", srv.Name)
	require.Equal(t, "lan", srv.Source)
	require.True(t, srv.NoPing)

	// 4. Context deadline > lanTimeout (triggers clamping) and ctx cancellation while reading.
	lanListen = func() (lanConn, error) {
		return &mockLANConn{packets: make(chan mockLANPacket), closed: make(chan struct{})}, nil
	}
	ctxLong, cancelLong := context.WithTimeout(context.Background(), 2*time.Second)
	go func() {
		time.Sleep(25 * time.Millisecond)
		cancelLong()
	}()
	err = lanBackend(ctxLong, testLogger(), make(chan Server, 5))
	require.ErrorIs(t, err, context.Canceled)

	// 5. Context canceled while blocked on out <- Server{...}.
	lanListen = func() (lanConn, error) {
		mc := &mockLANConn{packets: make(chan mockLANPacket, 2), closed: make(chan struct{})}
		mc.onWrite = func(tok uint32) {
			mc.packets <- mockLANPacket{data: buildServerInfoPacket(tok, "Block", "estate", 1, 4, 0, 0, 0, 0), addr: netip.MustParseAddrPort("127.0.0.1:18590")}
		}
		return mc, nil
	}
	ctxBlk, cancelBlk := context.WithCancel(context.Background())
	go func() {
		time.Sleep(25 * time.Millisecond)
		cancelBlk()
	}()
	err = lanBackend(ctxBlk, testLogger(), make(chan Server))
	require.ErrorIs(t, err, context.Canceled)
}

func startMockXWISServer(t *testing.T, onLine func(conn net.Conn, w *bufio.Writer, line string)) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				sc := bufio.NewScanner(c)
				w := bufio.NewWriter(c)
				for sc.Scan() {
					line := sc.Text()
					onLine(c, w, line)
				}
			}(conn)
		}
	}()
	return ln.Addr().String()
}

func captureValidXWISPayload(t *testing.T) string {
	t.Helper()
	payloadCh := make(chan string, 1)
	addr := startMockXWISServer(t, func(c net.Conn, w *bufio.Writer, line string) {
		switch {
		case strings.HasPrefix(line, "USER "):
			_, _ = w.WriteString(":xwis 376 nick :End of /MOTD\r\n")
			_ = w.Flush()
		case strings.HasPrefix(line, "JOINGAME "):
			parts := strings.Fields(line)
			_, _ = w.WriteString(fmt.Sprintf(":xwis 366 nick %s :End of /NAMES\r\n", parts[1]))
			_ = w.Flush()
		case strings.HasPrefix(line, "TOPIC "):
			parts := strings.SplitN(line, " ", 3)
			if len(parts) == 3 {
				select {
				case payloadCh <- parts[2]:
				default:
				}
			}
		}
	})
	cli, err := xwis.NewClientWithAddress(context.Background(), addr, "capuser", "capuser")
	require.NoError(t, err)
	defer cli.Close()
	_, err = cli.RegisterGame(context.Background(), xwis.GameInfo{
		Name:       "XWISGame",
		Map:        "estate",
		MaxPlayers: 16,
		MapType:    xwis.MapTypeArena,
		Resolution: xwis.Res1024x768,
	})
	require.NoError(t, err)
	return <-payloadCh
}

func TestDifferentialXWISBackend(t *testing.T) {
	origAddr := xwisAddress
	origNew := newXWISClient
	t.Cleanup(func() {
		xwisAddress = origAddr
		newXWISClient = origNew
	})

	xwisBackend := fallback["xwis"]
	require.NotNil(t, xwisBackend)

	// 1. Dial error via closed local port (exercises real newXWISClient error path).
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	closedAddr := ln.Addr().String()
	_ = ln.Close()
	xwisAddress = closedAddr
	require.Error(t, xwisBackend(context.Background(), testLogger(), make(chan Server, 5)))

	// 2. ListRooms error (server disconnects on LIST).
	xwisAddress = startMockXWISServer(t, func(c net.Conn, w *bufio.Writer, line string) {
		if strings.HasPrefix(line, "USER ") {
			_, _ = w.WriteString(":xwis 376 nick :End of /MOTD\r\n")
			_ = w.Flush()
		} else if strings.HasPrefix(line, "LIST ") {
			_ = c.Close()
		}
	})
	require.Error(t, xwisBackend(context.Background(), testLogger(), make(chan Server, 5)))

	// 3. Valid rooms: chat room (Game==nil), game with invalid addr, game with valid IPv4 (127.0.0.1 = 2130706433).
	payload := captureValidXWISPayload(t)
	xwisAddress = startMockXWISServer(t, func(c net.Conn, w *bufio.Writer, line string) {
		if strings.HasPrefix(line, "USER ") {
			_, _ = w.WriteString(":xwis 376 nick :End of /MOTD\r\n")
			_ = w.Flush()
		} else if strings.HasPrefix(line, "LIST ") {
			_, _ = w.WriteString(":xwis 327 nick #Lob_37_0 5 0 0\r\n")
			_, _ = w.WriteString(fmt.Sprintf(":xwis 326 nick #bad 1 8 37 0 0 notanip :%s\r\n", payload))
			_, _ = w.WriteString(fmt.Sprintf(":xwis 326 nick #good 1 8 37 0 0 2130706433 :%s\r\n", payload))
			_, _ = w.WriteString(":xwis 323 nick :End of /LIST\r\n")
			_ = w.Flush()
		}
	})
	out := make(chan Server, 5)
	require.NoError(t, xwisBackend(context.Background(), testLogger(), out))
	require.Len(t, out, 1)
	s := <-out
	require.Equal(t, "xwis", s.Source)
	require.Equal(t, netip.MustParseAddr("127.0.0.1"), s.IP)
	require.True(t, s.NoPing)

	// 4. Context canceled while sending to unbuffered out.
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()
	err = xwisBackend(ctx, testLogger(), make(chan Server))
	require.ErrorIs(t, err, context.Canceled)
}

type mockXWISGame struct {
	updateFn func(ctx context.Context, info xwis.GameInfo) error
}

func (g *mockXWISGame) Update(ctx context.Context, info xwis.GameInfo) error {
	return g.updateFn(ctx, info)
}

type mockXWISClient struct {
	regFn func(ctx context.Context, info xwis.GameInfo) (xwisGame, error)
}

func (c *mockXWISClient) Close() error { return nil }

func (c *mockXWISClient) ListRooms(ctx context.Context) ([]xwis.Room, error) { return nil, nil }

func (c *mockXWISClient) RegisterGame(ctx context.Context, info xwis.GameInfo) (xwisGame, error) {
	return c.regFn(ctx, info)
}

func TestDifferentialRegServer(t *testing.T) {
	origLobby := LobbyServer
	origInterval := lobbyInterval
	origRetry := xwisRetryInterval
	origAddr := xwisAddress
	origNew := newXWISClient
	t.Cleanup(func() {
		LobbyServer = origLobby
		lobbyInterval = origInterval
		xwisRetryInterval = origRetry
		xwisAddress = origAddr
		newXWISClient = origNew
	})

	lobbyInterval = 5 * time.Millisecond
	xwisRetryInterval = 5 * time.Millisecond

	// Part A: Real local lobby server + real local XWIS TCP server (covers xwisClientAdapter.RegisterGame,
	// ticker loop, doLobby normal + error, Update, double Close).
	var lobbyReqs atomic.Int32
	lobbySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := lobbyReqs.Add(1)
		// First 5 requests fail so lobby.KeepRegistered returns an error (>3 failures) -> covers lobbyLog.Println(err).
		if n <= 5 {
			http.Error(w, "err", http.StatusInternalServerError)
			return
		}
		lobby.NewServer(lobby.NewLobby()).ServeHTTP(w, r)
	}))
	defer lobbySrv.Close()
	LobbyServer = lobbySrv.URL

	var xwisUpdates atomic.Int32
	xwisAddress = startMockXWISServer(t, func(c net.Conn, w *bufio.Writer, line string) {
		switch {
		case strings.HasPrefix(line, "USER "):
			_, _ = w.WriteString(":xwis 376 nick :End of /MOTD\r\n")
			_ = w.Flush()
		case strings.HasPrefix(line, "JOINGAME "):
			parts := strings.Fields(line)
			_, _ = w.WriteString(fmt.Sprintf(":xwis 366 nick %s :End of /NAMES\r\n", parts[1]))
			_ = w.Flush()
		case strings.HasPrefix(line, "TOPIC "):
			xwisUpdates.Add(1)
		}
	})

	rs := NewServer(GameInfo{
		Game: lobby.Game{Name: "RegSrv", Map: "estate", Port: 18590, Vers: "1.0", Players: lobby.PlayersInfo{Max: 16}},
		XWIS: xwis.GameInfo{Name: "RegSrv", Map: "estate"},
	})
	// Wait until lobby has processed >5 requests and XWIS registered.
	require.Eventually(t, func() bool {
		return lobbyReqs.Load() >= 6 && xwisUpdates.Load() >= 1
	}, 2*time.Second, 5*time.Millisecond)

	// Call Update twice back-to-back to exercise channel send and default branches + xwisUpdateLoop success.
	rs.Update(GameInfo{
		Game: lobby.Game{Name: "RegSrv2", Map: "bunker", Port: 18590, Vers: "1.0", Players: lobby.PlayersInfo{Max: 16}},
	})
	rs.Update(GameInfo{
		Game: lobby.Game{Name: "RegSrv3", Map: "bunker", Port: 18590, Vers: "1.0", Players: lobby.PlayersInfo{Max: 16}},
	})
	require.Eventually(t, func() bool {
		return xwisUpdates.Load() >= 2
	}, 2*time.Second, 5*time.Millisecond)

	require.NoError(t, rs.Close())
	// Second Close is a no-op.
	require.NoError(t, rs.Close())

	// Part B: Blocked lobby handler so ticker goroutine fills s.ticks and hits `case <-ctx.Done(): return nil` on second select.
	blockRelease := make(chan struct{})
	blockHit := make(chan struct{}, 1)
	blockSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case blockHit <- struct{}{}:
		default:
		}
		select {
		case <-blockRelease:
		case <-r.Context().Done():
		}
	}))
	defer blockSrv.Close()
	LobbyServer = blockSrv.URL

	// Mock XWIS client that fails NewClient once, then exercises:
	// - try 0: RegisterGame fails (waits xwisRetryInterval)
	// - try 1..4: RegisterGame succeeds, Update fails (logs update failed)
	// - try 5: RegisterGame succeeds -> hits `if try >= 5 { return err }`
	// - next reopen: RegisterGame fails and blocks until ctx cancels -> hits `case <-ctx.Done(): return nil` in xwisReopenAndLoop
	var clientCalls atomic.Int32
	var regCalls atomic.Int32
	reachedTry5 := make(chan struct{}, 1)
	newXWISClient = func(ctx context.Context, login, pass string) (xwisClient, error) {
		c := clientCalls.Add(1)
		if c == 1 {
			return nil, errors.New("dial err")
		}
		return &mockXWISClient{
			regFn: func(ctx context.Context, info xwis.GameInfo) (xwisGame, error) {
				r := regCalls.Add(1)
				if r == 1 {
					return nil, errors.New("reg fail once")
				}
				if r <= 5 {
					return &mockXWISGame{
						updateFn: func(ctx context.Context, info xwis.GameInfo) error {
							return errors.New("update fail")
						},
					}, nil
				}
				if r == 6 {
					select {
					case reachedTry5 <- struct{}{}:
					default:
					}
					return &mockXWISGame{
						updateFn: func(ctx context.Context, info xwis.GameInfo) error { return nil },
					}, nil
				}
				return nil, errors.New("reg fail wait cancel")
			},
		}, nil
	}

	rs2 := NewServer(GameInfo{Game: lobby.Game{Name: "Block"}})
	<-blockHit
	// Pump updates to drive try 1..4 update failures until try 5 returns.
	donePump := make(chan struct{})
	go func() {
		defer close(donePump)
		ticker := time.NewTicker(2 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-reachedTry5:
				return
			case <-ticker.C:
				rs2.Update(GameInfo{Game: lobby.Game{Name: "Pump"}})
			}
		}
	}()
	select {
	case <-donePump:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for try >= 5")
	}
	// Let ticker fill s.ticks and block on second select, and let XWIS enter retry wait.
	time.Sleep(25 * time.Millisecond)
	close(blockRelease)
	require.NoError(t, rs2.Close())

	// Part C: Explicitly cover doXWIS exiting on `case <-ctx.Done(): return nil` during the retry sleep.
	xwisRetryInterval = time.Second
	newXWISClient = func(ctx context.Context, login, pass string) (xwisClient, error) {
		return nil, errors.New("always fail")
	}
	s3 := &RegServer{
		ticks: make(chan time.Time, 1),
		xwis:  make(chan struct{}, 1),
	}
	ctx3, cancel3 := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel3()
	require.NoError(t, s3.doXWIS(ctx3))

	// And cover xwisReopenAndLoop returning nil on ctx.Done() inside RegisterGame error wait.
	newXWISClient = func(ctx context.Context, login, pass string) (xwisClient, error) {
		return &mockXWISClient{
			regFn: func(ctx context.Context, info xwis.GameInfo) (xwisGame, error) {
				return nil, errors.New("reg err")
			},
		}, nil
	}
	ctx4, cancel4 := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel4()
	require.NoError(t, s3.doXWIS(ctx4))
}
