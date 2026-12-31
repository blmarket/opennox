package opennox

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"log/slog"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	noxlog "github.com/opennox/libs/log"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/types"
	"github.com/opennox/lobby"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/discover"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/interp"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/netlib"
)

func TestDifferentialMiscHelpers(t *testing.T) {
	if got := abs(-5); got != 5 {
		t.Fatalf("abs(-5) = %d, want 5", got)
	}
	if got := abs(7); got != 7 {
		t.Fatalf("abs(7) = %d, want 7", got)
	}
	if got := abs(float32(-2.5)); got != 2.5 {
		t.Fatalf("abs(-2.5) = %v, want 2.5", got)
	}

	if got := clamp(-3, 0, 10); got != 0 {
		t.Fatalf("clamp low = %d", got)
	}
	if got := clamp(15, 0, 10); got != 10 {
		t.Fatalf("clamp high = %d", got)
	}
	if got := clamp(4, 0, 10); got != 4 {
		t.Fatalf("clamp mid = %d", got)
	}

	if bool2int(true) != 1 || bool2int(false) != 0 {
		t.Fatal("bool2int mismatch")
	}

	if got := rotl(0x12345678, 0); got != 0x12345678 {
		t.Fatalf("rotl(0) = %#x", got)
	}
	if got := rotl(0x12345678, 32); got != 0x12345678 {
		t.Fatalf("rotl(32) = %#x", got)
	}
	if got := rotl(0x12345678, 8); got != 0x34567812 {
		t.Fatalf("rotl(8) = %#x", got)
	}

	if got := rotl16(0x1234, 0); got != 0x1234 {
		t.Fatalf("rotl16(0) = %#x", got)
	}
	if got := rotl16(0x1234, 16); got != 0x1234 {
		t.Fatalf("rotl16(16) = %#x", got)
	}
	if got := rotl16(0x1234, 4); got != 0x2341 {
		t.Fatalf("rotl16(4) = %#x", got)
	}

	buf := []byte{1, 2, 3, 4}
	swap4(buf)
	if !bytes.Equal(buf, []byte{4, 3, 2, 1}) {
		t.Fatalf("swap4 = %v", buf)
	}

	if idx := find([]string{"a", "b", "c"}, "b"); idx != 1 {
		t.Fatalf("find hit = %d", idx)
	}
	if idx := find([]string{"a", "b", "c"}, "z"); idx != -1 {
		t.Fatalf("find miss = %d", idx)
	}
}

func TestDifferentialNoxMath(t *testing.T) {
	if got := nox_xxx_math_roundDirI16(257); got != 1 {
		t.Fatalf("roundDirI16(257) = %d, want 1", got)
	}
	if got := nox_xxx_math_roundDirI16(-1); got != 255 {
		t.Fatalf("roundDirI16(-1) = %d, want 255", got)
	}
	if got := fabs(-3.25); got != 3.25 {
		t.Fatalf("fabs(-3.25) = %v", got)
	}
	if got := fabs(3.25); got != 3.25 {
		t.Fatalf("fabs(3.25) = %v", got)
	}
	if got := fabs(float32(math.Copysign(0, -1))); math.Float32bits(got) != 0 {
		t.Fatalf("fabs(-0) bits = %#x", math.Float32bits(got))
	}
	if len(sincosTable16) != 256 || sincosTable16[0] != (image.Point{16, 0}) {
		t.Fatalf("sincosTable16 invariant broken: len=%d [0]=%v", len(sincosTable16), sincosTable16[0])
	}
}

func TestDifferentialLists(t *testing.T) {
	var head listHead[listItem, *listItem]
	nox_common_list_clear_425760(unsafe.Pointer(&head))

	if first := nox_common_list_getFirstSafe_425890(unsafe.Pointer(&head)); first != nil {
		t.Fatalf("empty list first = %v, want nil", first)
	}
	if next := nox_common_list_getNextSafe_4258A0(nil); next != nil {
		t.Fatalf("next(nil) = %v, want nil", next)
	}
	var nilItem *listItem
	if nilItem.Next() != nil {
		t.Fatal("nilItem.Next() != nil")
	}

	var a, b listItem
	nox_common_list_append_4258E0(unsafe.Pointer(&head), &a)
	nox_common_list_append_4258E0(unsafe.Pointer(&head), &b)

	if first := nox_common_list_getFirstSafe_425890(unsafe.Pointer(&head)); first != unsafe.Pointer(&a) {
		t.Fatalf("first = %p, want %p", first, &a)
	}
	if next := nox_common_list_getNextSafe_4258A0(&a); next != unsafe.Pointer(&b) {
		t.Fatalf("next(a) = %p, want %p", next, &b)
	}
	if next := nox_common_list_getNext_425940(&b); next != nil {
		t.Fatalf("next(b) = %p, want nil", next)
	}

	a.Remove()
	if first := head.First(); first != &b {
		t.Fatalf("after remove(a), first = %p, want %p", first, &b)
	}
	b.Remove()
	if first := head.First(); first != nil {
		t.Fatalf("after remove(b), first = %p, want nil", first)
	}

	// Uninitialized head (it == nil) append branch.
	var uninitHead listHead[listItem, *listItem]
	var c listItem
	uninitHead.Append(&c)
	if uninitHead.prev != &c || c.prev != nil {
		t.Fatalf("uninit append failed: prev=%p c.prev=%p", uninitHead.prev, c.prev)
	}

	// Panic on nil list or nil item.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic on Append(nil)")
			}
		}()
		head.Append(nil)
	}()
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic on nil head Append")
			}
		}()
		var nh *listHead[listItem, *listItem]
		nh.Append(&a)
	}()
}

func TestDifferentialVersion(t *testing.T) {
	orig := versionCode
	t.Cleanup(func() {
		versionCode = orig
	})

	if got := noxProtoVersionLegacy.String(); got != "0.1.922" {
		t.Fatalf("legacy version = %q, want 0.1.922", got)
	}
	if got := noxProtoVersionHighRes.String(); got != "0.15.922" {
		t.Fatalf("highres version = %q, want 0.15.922", got)
	}
	v := NoxVersion(0x02030405)
	if v.Major() != 2 || v.Minor() != 3 || v.Build() != 0x0405 || v.String() != "2.3.1029" {
		t.Fatalf("unexpected version parts: %s", v.String())
	}

	nox_client_setVersion_409AE0(uint32(noxProtoVersionLegacy))
	if getVersionCode() != noxProtoVersionLegacy {
		t.Fatalf("getVersionCode = %v", getVersionCode())
	}
	// Setting the same version again takes the no-op branch.
	setVersionCode(noxProtoVersionLegacy)
	// Setting a different version triggers settings update.
	setVersionCode(noxProtoVersionHighRes)
	if getVersionCode() != noxProtoVersionHighRes {
		t.Fatalf("getVersionCode = %v", getVersionCode())
	}
}

func TestDifferentialPlatformAndTimerImports(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	origE2E := isE2EFunc
	origTicks := nox_gameTicks_371764
	origFrame := nox_gameFrame_371772
	t.Cleanup(func() {
		isE2EFunc = origE2E
		nox_gameTicks_371764 = origTicks
		nox_gameFrame_371772 = origFrame
	})

	if interp.PlatformTicks == nil {
		t.Fatal("interp.PlatformTicks should be wired by timer_imports.go init")
	}

	isE2EFunc = func() bool { return false }
	t1 := platformTicks()
	isE2EFunc = func() bool { return true }
	t2 := platformTicks()
	if t2 < t1 {
		t.Fatalf("expected e2e ns ticks (%d) >= ms ticks (%d)", t2, t1)
	}
	if interp.PlatformTicks() == 0 && platform.Ticks() != 0 {
		t.Fatal("interp.PlatformTicks returned 0")
	}

	isE2EFunc = func() bool { return false }
	noxflags.SetEngine(noxflags.EnginePause)
	s.SetFrame(100)
	nox_ticks_reset_416D40()
	if noxflags.HasEngine(noxflags.EnginePause) {
		t.Fatal("nox_ticks_reset_416D40 should unset EnginePause")
	}
	if nox_gameFrame_371772 != 100 {
		t.Fatalf("nox_gameFrame_371772 = %d, want 100", nox_gameFrame_371772)
	}
	s.SetFrame(103)
	dt := nox_ticks_getNext()
	if dt <= 0 || dt > 120*time.Millisecond {
		t.Fatalf("nox_ticks_getNext = %v, expected ~100ms", dt)
	}
}

func TestDifferentialStrman(t *testing.T) {
	origSM := strMan
	origDone := strManDone
	t.Cleanup(func() {
		strMan = origSM
		strManDone = origDone
	})

	Nox_strman_free_410020()
	if strManDone {
		t.Fatal("strManDone should be false after free")
	}
	if err := StrmanReadFile(filepath.Join(t.TempDir(), "missing.csf")); err == nil {
		t.Fatal("expected error reading missing csf")
	}
	if strManDone {
		t.Fatal("strManDone should remain false after error")
	}

	dataDir := diffDataPath(t)
	csfPath := filepath.Join(dataDir, "nox.csf")
	if err := StrmanReadFile(csfPath); err != nil {
		t.Fatalf("StrmanReadFile(%s): %v", csfPath, err)
	}
	if !strManDone {
		t.Fatal("strManDone should be true after successful read")
	}
	// Second call is an early-return no-op even with nonexistent path.
	if err := StrmanReadFile(filepath.Join(t.TempDir(), "ignored.csf")); err != nil {
		t.Fatalf("second StrmanReadFile should be no-op, got %v", err)
	}
	Nox_strman_free_410020()
	if strManDone {
		t.Fatal("strManDone should be false after second free")
	}
}

func TestDifferentialLog(t *testing.T) {
	origDedicated := logIsDedicatedServer
	t.Cleanup(func() {
		closeLog()
		logIsDedicatedServer = origDedicated
	})

	// defaultLogDir without Snap env.
	t.Setenv("SNAP_NAME", "")
	t.Setenv("SNAP_USER_COMMON", "")
	d1 := defaultLogDir()
	if filepath.Base(d1) != "logs" {
		t.Fatalf("defaultLogDir = %q", d1)
	}

	// defaultLogDir with Snap env.
	snapDir := t.TempDir()
	t.Setenv("SNAP_NAME", "opennox")
	t.Setenv("SNAP_USER_COMMON", snapDir)
	d2 := defaultLogDir()
	if want := filepath.Join(snapDir, "logs"); d2 != want {
		t.Fatalf("snap defaultLogDir = %q, want %q", d2, want)
	}

	// writeLogsToDir success (client + server) and closeLog flush/close.
	logDir := filepath.Join(t.TempDir(), "outlogs")
	logIsDedicatedServer = false
	if err := writeLogsToDir(logDir); err != nil {
		t.Fatalf("writeLogsToDir client: %v", err)
	}
	noxlog.New("test").Println("hello client log")
	logIsDedicatedServer = true
	if err := writeLogsToDir(logDir); err != nil {
		t.Fatalf("writeLogsToDir server: %v", err)
	}
	noxlog.New("test").Println("hello server log")
	closeLog()

	if _, err := os.Stat(filepath.Join(logDir, "opennox.log")); err != nil {
		t.Fatalf("missing opennox.log: %v", err)
	}
	if _, err := os.Stat(filepath.Join(logDir, "opennox-server.log")); err != nil {
		t.Fatalf("missing opennox-server.log: %v", err)
	}

	// writeLogsToDir error: MkdirAll fails when parent is a regular file.
	blocker := filepath.Join(t.TempDir(), "file")
	diffWriteFile(t, blocker, []byte("x"))
	if err := writeLogsToDir(filepath.Join(blocker, "sub")); err == nil {
		t.Fatal("expected MkdirAll error")
	}

	// writeLogsToDir error: os.Create fails when target filename is a directory.
	badLogDir := t.TempDir()
	logIsDedicatedServer = false
	if err := os.MkdirAll(filepath.Join(badLogDir, "opennox.log"), 0o755); err != nil {
		t.Fatalf("mkdir opennox.log: %v", err)
	}
	if err := writeLogsToDir(badLogDir); err == nil {
		t.Fatal("expected os.Create error when opennox.log is a directory")
	}
}

func TestDifferentialProtection(t *testing.T) {
	setupDiffServerClient(t)
	saveMemmapBytes(t, 0x587000, 311204, 2)
	*memmap.PtrUint16(0x587000, 311204) = 0
	origCreateInt := protectCreateInt
	origCreateFloat := protectCreateFloat
	t.Cleanup(func() {
		protectCreateInt = origCreateInt
		protectCreateFloat = origCreateFloat
	})

	// Real legacy calls for int, uint16, uint32, float32.
	id1 := protectInt(42)
	id2 := protectUint16(0x1234)
	id3 := protectUint32(0x56789abc)
	id4 := protectFloat32(3.5)
	if !(id2 == id1+1 && id3 == id2+1 && id4 == id3+1) {
		t.Fatalf("expected sequential protection ids, got %d %d %d %d", id1, id2, id3, id4)
	}

	// Failure return-0 paths.
	protectCreateInt = func(int, int) int { return 0 }
	protectCreateFloat = func(int, float32) int { return 0 }
	if got := protectInt(1); got != 0 {
		t.Fatalf("protectInt failure = %d, want 0", got)
	}
	if got := protectFloat32(1.0); got != 0 {
		t.Fatalf("protectFloat32 failure = %d, want 0", got)
	}

	// protectBytes / protectStr / protectWStr XOR checksums.
	if got := protectBytes([]byte{1, 2, 3}); got != 0 {
		t.Fatalf("short protectBytes = %#x, want 0", got)
	}
	if got := protectStr("ABCDABCD"); got != 0 {
		t.Fatalf("equal 4-byte blocks XOR = %#x, want 0", got)
	}
	if got := protectStr("ABCD"); got != 0x44434241 {
		t.Fatalf("protectStr(ABCD) = %#x, want 0x44434241", got)
	}
	if got := protectWStr("AB"); got != 0x00420041 {
		t.Fatalf("protectWStr(AB) = %#x, want 0x00420041", got)
	}
}

func TestDifferentialDebugMapData(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	noxflags.SetGame(noxflags.GameHost)
	noxflags.UnsetGame(noxflags.GameFlag23)

	// No key present -> no theme change.
	sub_57C490_2("missing_key")

	// Write debug data and read it back via CryptFile.
	tmp := filepath.Join(t.TempDir(), "debug.dat")
	s.Map.Debug.Add("theme", "forest_theme")
	sub_57C490_2("theme")

	cfW, err := cryptfile.OpenFile(tmp, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatalf("OpenFile write: %v", err)
	}
	if err := nox_server_mapRWDebugData_5060D0(cfW, nil); err != nil {
		cfW.Close()
		t.Fatalf("write debug data: %v", err)
	}
	cfW.Close()

	s.Map.Debug.Reset()
	cfR, err := cryptfile.OpenFile(tmp, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatalf("OpenFile read: %v", err)
	}
	defer cfR.Close()
	if err := nox_server_mapRWDebugData_5060D0(cfR, nil); err != nil {
		t.Fatalf("read debug data: %v", err)
	}
	if vals := s.Map.Debug.Get("theme"); len(vals) != 1 || vals[0] != "forest_theme" {
		t.Fatalf("debug data round-trip mismatch: %v", vals)
	}
}

func TestDifferentialFlagball(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	saveMemmapBytes(t, 0x5D4594, 1567736, 4)

	var sent []byte
	s.NetSendPacketXxx = func(ind int, buf []byte, a4, a5, a6 int) int {
		sent = append([]byte(nil), buf...)
		return 1
	}

	res := sub_4E8290(3, 0x1234)
	if res != 1 {
		t.Fatalf("sub_4E8290 = %d, want 1", res)
	}
	if memmap.Uint8(0x5D4594, 1567736) != 3 || memmap.Uint16(0x5D4594, 1567738) != 0x1234 {
		t.Fatalf("flagball memmap mismatch: %d %#x", memmap.Uint8(0x5D4594, 1567736), memmap.Uint16(0x5D4594, 1567738))
	}
	if len(sent) == 0 {
		t.Fatal("expected ball status packet to be sent")
	}
}

func TestDifferentialDiscover(t *testing.T) {
	origList := discoverListServersWith
	t.Cleanup(func() {
		discoverListServersWith = origList
		for {
			select {
			case <-discoverDone:
			default:
				return
			}
		}
	})

	// gameModeToFlags coverage for all modes + default.
	cases := []struct {
		mode lobby.GameMode
		want uint16
	}{
		{lobby.ModeKOTR, uint16(noxflags.GameModeKOTR)},
		{lobby.ModeCTF, uint16(noxflags.GameModeCTF)},
		{lobby.ModeFlagBall, uint16(noxflags.GameModeFlagBall)},
		{lobby.ModeChat, uint16(noxflags.GameModeChat)},
		{lobby.ModeArena, uint16(noxflags.GameModeArena)},
		{lobby.ModeElimination, uint16(noxflags.GameModeElimination)},
		{lobby.ModeQuest, uint16(noxflags.GameModeQuest)},
		{lobby.ModeCoop, uint16(noxflags.GameModeCoop)},
		{lobby.GameMode("unknown"), 0},
	}
	for _, tc := range cases {
		if got := gameModeToFlags(tc.mode); got != tc.want {
			t.Fatalf("gameModeToFlags(%q) = %#x, want %#x", tc.mode, got, tc.want)
		}
	}

	if !isCtxTimeout(context.Canceled) || !isCtxTimeout(context.DeadlineExceeded) || isCtxTimeout(nil) || isCtxTimeout(errors.New("other")) {
		t.Fatal("isCtxTimeout mismatch")
	}

	// Drain discoverDone first.
	select {
	case <-discoverDone:
	default:
	}

	// Success case -> sent on discoverDone.
	discoverListServersWith = func(ctx context.Context, log *slog.Logger, pc *net.UDPConn) ([]discover.Server, error) {
		return []discover.Server{{Source: "test"}}, nil
	}
	discoverAndPingServers(context.Background(), diffQuietLogger())
	select {
	case list := <-discoverDone:
		if len(list) != 1 || list[0].Source != "test" {
			t.Fatalf("unexpected servers: %+v", list)
		}
	default:
		t.Fatal("expected result on discoverDone")
	}

	// Non-timeout error + pre-filled discoverDone hits both error log and discarded branch.
	discoverListServersWith = func(ctx context.Context, log *slog.Logger, pc *net.UDPConn) ([]discover.Server, error) {
		return nil, errors.New("backend failure")
	}
	discoverDone <- nil
	discoverAndPingServers(context.Background(), diffQuietLogger())
	<-discoverDone
}

type fakeStreamStats struct {
	netlib.Stream
	host  bool
	plr   ntype.PlayerInd
	stats uint32
}

func (f fakeStreamStats) IsHost() bool            { return f.host }
func (f fakeStreamStats) Player() ntype.PlayerInd { return f.plr }
func (f fakeStreamStats) TransferStats() uint32   { return f.stats }

type fakeStreams struct {
	netlib.Streams
	host  netlib.Stream
	peers map[ntype.PlayerInd]netlib.Stream
}

func (f fakeStreams) HostStream() netlib.Stream { return f.host }
func (f fakeStreams) StreamByPlayerInd(ind ntype.PlayerInd) netlib.Stream {
	return f.peers[ind]
}

func TestDifferentialPerfmon(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	saveMemmapBytes(t, 0x5D4594, 1565124, 3*common.MaxPlayers*4)

	pm := newPerfmon()
	pm.logger = noxlog.New("perfmon-test")

	if pm.enabled {
		t.Fatal("perfmon should start disabled")
	}
	pm.Toggle()
	if !pm.enabled {
		t.Fatal("perfmon should be enabled after Toggle")
	}

	// Profile client/server helpers.
	doneCli := pm.startProfileClient()
	doneCli()
	doneSrv := pm.startProfileServer()
	doneSrv()

	// packetSize: non-host vs host.
	noxflags.UnsetGame(noxflags.GameHost)
	pm.packetSizeCli = 77
	nl := netlist.New()
	nl.Init()
	t.Cleanup(nl.Free)
	if got := pm.packetSize(nl); got != 77 {
		t.Fatalf("non-host packetSize = %d, want 77", got)
	}
	noxflags.SetGame(noxflags.GameHost)
	nl.AddToMsgListCli(server.HostPlayerIndex, netlist.Kind1, []byte{1, 2, 3})
	if got := pm.packetSize(nl); got != 3 {
		t.Fatalf("host packetSize = %d, want 3", got)
	}

	// TransferStats: host + non-host + cached within 1 second.
	pm.transferTick[0] = -2 * time.Second
	pm.transferTick[1] = -2 * time.Second
	hostSt := fakeStreamStats{host: true, plr: server.HostPlayerIndex, stats: 1234}
	peerSt := fakeStreamStats{host: false, plr: 2, stats: 5678}
	if got := pm.TransferStats(hostSt); got != 1234 {
		t.Fatalf("host TransferStats = %d, want 1234", got)
	}
	if got := pm.TransferStats(fakeStreamStats{host: true, stats: 9999}); got != 1234 {
		t.Fatalf("cached host TransferStats = %d, want 1234", got)
	}
	if got := pm.TransferStats(peerSt); got != 5678 {
		t.Fatalf("peer TransferStats = %d, want 5678", got)
	}

	// LogBandwidth: early return when recently logged, then full log with host + remote player.
	pm.logBandLast = platform.Ticks()
	streams := fakeStreams{
		host:  hostSt,
		peers: map[ntype.PlayerInd]netlib.Stream{2: peerSt},
	}
	pm.LogBandwidth(s.Server, streams)
	if pm.loggerHdr {
		t.Fatal("LogBandwidth should throttle within 1 second")
	}

	// Create host player (ind 31) and remote player (ind 2) in s.Players.
	s.Players.ResetAll()
	pHost := s.Players.NewRaw(100)
	pHost.PlayerInd = server.HostPlayerIndex
	pHost.SetName("HostPlr")
	pHost.Active = 1
	pPeer := s.Players.NewRaw(101)
	pPeer.PlayerInd = 2
	pPeer.SetName("PeerPlr")
	pPeer.Active = 1
	t.Cleanup(func() {
		s.Players.ResetAll()
	})
	streams = fakeStreams{
		host:  hostSt,
		peers: map[ntype.PlayerInd]netlib.Stream{2: peerSt},
	}

	arr := memmap.PtrT[[3 * common.MaxPlayers]uint32](0x5D4594, 1565124)[:]
	arr[3*2+0] = 0x0503 // ri=5, rpu=3
	arr[3*2+1] = 4096

	pm.logBandLast = -2 * time.Second
	pm.LogBandwidth(s.Server, streams)
	if !pm.loggerHdr {
		t.Fatal("LogBandwidth should have written header")
	}
}

func TestDifferentialSprings(t *testing.T) {
	s, _ := setupDiffServerClient(t)

	o1, free1 := alloc.New(server.Object{})
	defer free1()
	o2, free2 := alloc.New(server.Object{})
	defer free2()
	o3, free3 := alloc.New(server.Object{})
	defer free3()
	o1.PosVec = types.Pointf{X: 100, Y: 100}
	o2.PosVec = types.Pointf{X: 110, Y: 100}
	o3.PosVec = types.Pointf{X: 120, Y: 100}

	// Guard branches in Add.
	s.springs.Add(nil, o2)
	s.springs.Add(o1, nil)
	o1.ObjFlags = object.FlagDestroyed
	s.springs.Add(o1, o2)
	o1.ObjFlags = 0
	if s.springs.head != nil {
		t.Fatal("invalid springs should not be added")
	}

	// Add 2 valid springs (so listAdd updates head.prev and listRemove hits middle/head/tail).
	s.springs.Add(o1, o2)
	s.springs.Add(o2, o3)
	// Stretch o1-o2 past 2*length so dl > it.length clamp triggers.
	o2.PosVec = types.Pointf{X: 150, Y: 100}
	nox_xxx_updateSprings_5113A0()

	// Remove middle/head via maxDist exceeded.
	o2.PosVec = types.Pointf{X: 600, Y: 100}
	s.springs.Update()
	if s.springs.head != nil {
		t.Fatal("springs exceeding maxDist should be removed")
	}

	// Remove tail spring (prev != nil) while head stays valid, then remove head.
	o2.PosVec = types.Pointf{X: 110, Y: 100}
	s.springs.Add(o1, o2)
	s.springs.Add(o2, o3)
	// s.springs.head is o2-o3, s.springs.head.next is o1-o2 (prev != nil).
	s.springs.head.next.obj1 = nil // nil obj removal on non-head element
	s.springs.Update()
	if s.springs.head == nil || s.springs.head.next != nil {
		t.Fatal("expected only tail spring to be removed")
	}
	o3.ObjFlags = object.FlagDestroyed
	s.springs.Update()
	if s.springs.head != nil {
		t.Fatal("destroyed spring should be removed")
	}
	o3.ObjFlags = 0

	// Reset clears list.
	o1.ObjFlags = 0
	s.springs.Add(o1, o2)
	s.springs.Reset()
	if s.springs.head != nil {
		t.Fatal("Reset should clear head")
	}
}

func TestDifferentialTeams(t *testing.T) {
	s, c := setupDiffServerClient(t)
	s.Teams.Reset()
	t.Cleanup(func() {
		s.Teams.Reset()
	})
	s.NetSendPacketXxx = func(ind int, buf []byte, a4, a5, a6 int) int { return 1 }

	// Non-host lookup via client drawables.
	noxflags.UnsetGame(noxflags.GameHost)
	if got := nox_xxx_objGetTeamByNetCode_418C80(9999); got != nil {
		t.Fatalf("expected nil team for missing drawable, got %v", got)
	}
	dr, freeDr := alloc.New(client.Drawable{})
	defer freeDr()
	dr.NetCode32 = 42
	c.Objs.List1 = dr
	t.Cleanup(func() { c.Objs.List1 = nil })
	if got := nox_xxx_objGetTeamByNetCode_418C80(42); got != dr.TeamPtr() {
		t.Fatalf("client drawable TeamPtr mismatch")
	}

	// Host lookup via server objects + createCoopTeam + TeamRemove + TeamsRemoveActive.
	noxflags.SetGame(noxflags.GameHost)
	if got := nox_xxx_objGetTeamByNetCode_418C80(9999); got != nil {
		t.Fatalf("expected nil team for missing server object, got %v", got)
	}

	obj := diffNewServerObj(s)
	ud, freeUD := alloc.New(server.PlayerUpdateData{})
	defer freeUD()
	obj.NetCode = 77
	obj.UpdateData = unsafe.Pointer(ud)
	s.Objs.List = obj
	t.Cleanup(func() { s.Objs.List = nil })

	// Wire ClientPlayerNetCode to 77 via host player slot.
	pl := s.Players.NewRaw(77)
	pl.PlayerInd = server.HostPlayerIndex
	pl.Active = 1
	pl.NetCodeVal = 77
	pl.PlayerUnit = obj
	ud.Player = pl
	t.Cleanup(func() {
		pl.Active = 0
		pl.PlayerUnit = nil
	})
	origNetCode := legacy.ClientPlayerNetCode()
	legacy.ClientSetPlayerNetCode(77)
	t.Cleanup(func() { legacy.ClientSetPlayerNetCode(origNetCode) })

	if got := nox_xxx_objGetTeamByNetCode_418C80(77); got != obj.TeamPtr() {
		t.Fatalf("server object TeamPtr mismatch")
	}

	// createCoopTeam creates team 1 and attaches player object.
	s.createCoopTeam()
	tm1 := s.Teams.ByID(1)
	if tm1 == nil {
		t.Fatal("createCoopTeam should create team 1")
	}
	obj.TeamVal.ID = tm1.ID()

	// TeamRemove with nil / nonexistent team.
	s.TeamRemove(nil, false)
	var inactive server.Team
	s.TeamRemove(&inactive, false)

	// TeamRemove with netUpd=true and member player.
	s.TeamRemove(tm1, true)
	if s.Teams.ByID(1) != nil {
		t.Fatal("team 1 should be removed")
	}

	// TeamsRemoveActive with hooks=false and hooks=true.
	_ = s.Teams.GetOrCreate(1)
	if got := s.TeamsRemoveActive(false); got != 0 {
		t.Fatalf("TeamsRemoveActive(false) = %d, want 0", got)
	}
	_ = s.Teams.GetOrCreate(1)
	if got := s.TeamsRemoveActive(true); got != 1 {
		t.Fatalf("TeamsRemoveActive(true) = %d, want 1", got)
	}
}

func TestDifferentialScreenshot(t *testing.T) {
	_, c := setupDiffServerClient(t)

	// Init pixbuffer so CopyPixBuffer returns a valid small image.
	c.r.SetPixBuffer(noximage.NewImage16(image.Rect(0, 0, 8, 8)))
	c.r.ClearScreen(color.RGBA{R: 255, G: 0, B: 0, A: 255})

	// maybeScreenshot with no pending request times out cleanly.
	c.maybeScreenshot()

	// Screenshot with already-cancelled context (first select).
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Screenshot(canceledCtx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	// Screenshot cancelled after sending request (second select).
	ctx2, cancel2 := context.WithCancel(context.Background())
	go func() {
		<-c.screenshots.req
		cancel2()
	}()
	if _, err := c.Screenshot(ctx2); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled in second select, got %v", err)
	}

	// Successful maybeScreenshot + Screenshot round-trip.
	go c.maybeScreenshot()
	img, err := c.Screenshot(context.Background())
	if err != nil || img == nil {
		t.Fatalf("Screenshot failed: img=%v err=%v", img, err)
	}

	// HTTP handler: canceled context -> 500.
	reqErr := httptest.NewRequest(http.MethodGet, "/nox/screenshot", nil).WithContext(canceledCtx)
	recErr := httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(recErr, reqErr)
	if recErr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", recErr.Code)
	}

	// HTTP handler: nil image -> 501.
	go func() {
		out := <-c.screenshots.req
		out <- nil
		close(out)
	}()
	recNil := httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(recNil, httptest.NewRequest(http.MethodGet, "/nox/screenshot", nil))
	if recNil.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", recNil.Code)
	}

	// HTTP handler: PNG format.
	go c.maybeScreenshot()
	recPNG := httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(recPNG, httptest.NewRequest(http.MethodGet, "/nox/screenshot?f=png", nil))
	if recPNG.Code != http.StatusOK {
		t.Fatalf("png status = %d", recPNG.Code)
	}
	if _, err := png.Decode(bytes.NewReader(recPNG.Body.Bytes())); err != nil {
		t.Fatalf("invalid png: %v", err)
	}

	// HTTP handler: JPEG format (explicit f=jpg with valid quality q=85).
	go c.maybeScreenshot()
	recJPG := httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(recJPG, httptest.NewRequest(http.MethodGet, "/nox/screenshot?f=jpg&q=85", nil))
	if recJPG.Code != http.StatusOK {
		t.Fatalf("jpg status = %d", recJPG.Code)
	}
	if _, err := jpeg.Decode(bytes.NewReader(recJPG.Body.Bytes())); err != nil {
		t.Fatalf("invalid jpg: %v", err)
	}

	// HTTP handler: default format (jpeg) with out-of-range quality.
	go c.maybeScreenshot()
	recDef := httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(recDef, httptest.NewRequest(http.MethodGet, "/nox/screenshot?q=200", nil))
	if recDef.Code != http.StatusOK {
		t.Fatalf("default status = %d", recDef.Code)
	}
	if _, err := jpeg.Decode(bytes.NewReader(recDef.Body.Bytes())); err != nil {
		t.Fatalf("invalid default jpg: %v", err)
	}
}

func TestDifferentialHTTPControlPanel(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	origGetInfo := controlPanelGetGameInfo
	origMapsSrv := mapsend.srv
	t.Cleanup(func() {
		controlPanelGetGameInfo = origGetInfo
		mapsend.srv = origMapsSrv
	})

	// Trigger onDataPathSet callbacks (registers control panel handler on s.HTTP()).
	datapath.SetData(diffDataPath(t))
	for _, fn := range onDataPathSet {
		fn()
	}

	g := &gameControlHTTP{
		log:            s.Log,
		allowCmds:      true,
		allowMapChange: true,
	}

	// GameInfo error path.
	controlPanelGetGameInfo = func(ctx context.Context) (*gameInfoResp, error) {
		return nil, errors.New("boom")
	}
	if _, err := g.GameInfo(); err == nil {
		t.Fatal("expected GameInfo error")
	}

	// GameInfo success path with players.
	controlPanelGetGameInfo = func(ctx context.Context) (*gameInfoResp, error) {
		return &gameInfoResp{
			Name: "TestSrv",
			Map:  "estate",
			Mode: "arena",
			Vers: "1.0",
			Players: gameInfoPlayers{
				Cur:  1,
				Max:  16,
				List: []gameInfoPlayer{{Name: "Alice", Class: "Warrior"}},
			},
		}, nil
	}
	info, err := g.GameInfo()
	if err != nil {
		t.Fatalf("GameInfo: %v", err)
	}
	if info.Name != "TestSrv" || info.PlayerInfo.Cur != 1 || len(info.PlayerInfo.List) != 1 || info.PlayerInfo.List[0].Name != "Alice" {
		t.Fatalf("unexpected info: %+v", info)
	}

	// ListMaps against nox-data maps.
	mapsList, err := g.ListMaps()
	if err != nil {
		t.Fatalf("ListMaps: %v", err)
	}
	if len(mapsList) == 0 {
		t.Fatal("expected at least one map from nox-data")
	}

	// ChangeMap & Command when allowed, draining loopHooks immediately.
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = g.ChangeMap("")
		_ = g.Command("")
	}()
	for {
		select {
		case <-done:
			goto drained
		default:
			s.RunLoopHooks()
		}
	}
drained:

	// ChangeMap & Command when disallowed.
	gNo := &gameControlHTTP{log: s.Log}
	if err := gNo.ChangeMap("estate"); err != nil {
		t.Fatalf("ChangeMap disabled: %v", err)
	}
	if err := gNo.Command("help"); err != nil {
		t.Fatalf("Command disabled: %v", err)
	}

	// Verify HTTP route is mounted on s.HTTP().
	rec := httptest.NewRecorder()
	s.HTTP().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code == http.StatusNotFound && strings.TrimSpace(rec.Body.String()) == "404 page not found" {
		t.Fatal("expected control panel handler mounted at /")
	}
}
