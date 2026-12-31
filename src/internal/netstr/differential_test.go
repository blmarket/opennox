package netstr

import (
	"bytes"
	"errors"
	"io"
	"net"
	"net/netip"
	"syscall"
	"testing"
	"time"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/log"
	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server/netlib"
)

type stubAddr string

func (a stubAddr) Network() string { return "stub" }
func (a stubAddr) String() string  { return string(a) }

type customAddrPort struct {
	ap netip.AddrPort
}

func (c customAddrPort) Network() string          { return "custom" }
func (c customAddrPort) String() string           { return c.ap.String() }
func (c customAddrPort) AddrPort() netip.AddrPort { return c.ap }

type mockPacketConn struct {
	localAddr net.Addr
	readFn    func(p []byte) (int, net.Addr, error)
	writeFn   func(p []byte, addr net.Addr) (int, error)
	closeFn   func() error
	closed    bool
}

func (m *mockPacketConn) ReadFrom(p []byte) (int, net.Addr, error) {
	if m.readFn != nil {
		return m.readFn(p)
	}
	return 0, nil, io.EOF
}

func (m *mockPacketConn) WriteTo(p []byte, addr net.Addr) (int, error) {
	if m.writeFn != nil {
		return m.writeFn(p, addr)
	}
	return len(p), nil
}

func (m *mockPacketConn) Close() error {
	m.closed = true
	if m.closeFn != nil {
		return m.closeFn()
	}
	return nil
}

func (m *mockPacketConn) LocalAddr() net.Addr {
	if m.localAddr != nil {
		return m.localAddr
	}
	return net.UDPAddrFromAddrPort(netip.MustParseAddrPort("127.0.0.1:18590"))
}

func (m *mockPacketConn) SetDeadline(time.Time) error      { return nil }
func (m *mockPacketConn) SetReadDeadline(time.Time) error  { return nil }
func (m *mockPacketConn) SetWriteDeadline(time.Time) error { return nil }

type mockRawConn struct {
	controlFn func(f func(fd uintptr)) error
}

func (r *mockRawConn) Control(f func(fd uintptr)) error {
	if r.controlFn != nil {
		return r.controlFn(f)
	}
	return nil
}

func (r *mockRawConn) Read(func(fd uintptr) (done bool)) error  { return nil }
func (r *mockRawConn) Write(func(fd uintptr) (done bool)) error { return nil }

type mockSyscallPacketConn struct {
	*mockPacketConn
	syscallConnFn func() (syscall.RawConn, error)
}

func (m *mockSyscallPacketConn) SyscallConn() (syscall.RawConn, error) {
	return m.syscallConnFn()
}

type failingMsg struct{}

func (failingMsg) NetOp() netmsg.Op                { return netmsg.MSG_KEEP_ALIVE }
func (failingMsg) EncodeSize() int                 { return 4 }
func (failingMsg) Encode([]byte) (int, error)      { return 0, errors.New("encode failed") }
func (failingMsg) Decode(data []byte) (int, error) { return 0, errors.New("decode failed") }

type binaryMarshalerFunc func() ([]byte, error)

func (f binaryMarshalerFunc) MarshalBinary() ([]byte, error) { return f() }

type testPlayer ntype.PlayerInd

func (p testPlayer) PlayerIndex() ntype.PlayerInd { return ntype.PlayerInd(p) }

func newTestLogger() *log.Logger {
	return log.New("netstr-test")
}

func newTestStreams(t *testing.T) *Streams {
	t.Helper()
	var now time.Duration
	var frame uint32
	s := NewStreams(func() uint32 { return frame })
	s.Log = newTestLogger()
	s.Now = func() time.Duration { return now }
	s.Sleep = func(dt time.Duration) { now += dt }
	s.GetMaxPlayers = func() int { return 8 }
	s.OnDiscover = func(src, dst []byte) int { return 0 }
	s.OnExtPacket = func(net.PacketConn, []byte, netip.AddrPort) {}
	return s
}

func mustPanic(t *testing.T, fn func()) (recovered any) {
	t.Helper()
	defer func() {
		recovered = recover()
		if recovered == nil {
			t.Fatalf("expected panic, but function returned normally")
		}
	}()
	fn()
	return nil
}

func TestDifferentialErrorsAndHandles(t *testing.T) {
	// ErrIsInUse
	if !ErrIsInUse(syscall.EADDRINUSE) {
		t.Fatalf("expected EADDRINUSE to be in-use")
	}
	if !ErrIsInUse(errors.Join(errors.New("wrap"), syscall.EADDRINUSE)) {
		t.Fatalf("expected wrapped EADDRINUSE to be in-use")
	}
	if ErrIsInUse(errors.New("other")) || ErrIsInUse(nil) {
		t.Fatalf("unexpected ErrIsInUse true")
	}

	// NewConnectErr / Error / Unwrap
	inner := errors.New("boom")
	ce0 := NewConnectErr(0, inner)
	if ce0.Code != -1 {
		t.Fatalf("expected code -1 for 0, got %d", ce0.Code)
	}
	if !errors.Is(ce0, inner) || ce0.Unwrap() != inner {
		t.Fatalf("Unwrap mismatch")
	}
	if got := ce0.Error(); got != "CONNECT_SERVER failed: boom (code=-1)" {
		t.Fatalf("unexpected error string: %q", got)
	}
	ce15 := NewConnectErr(-15, inner)
	if ce15.Code != -15 {
		t.Fatalf("expected code -15, got %d", ce15.Code)
	}

	// errHandle
	hErr := errHandle(-3)
	if hErr.Valid() || hErr.Get() != nil || hErr.IP().IsValid() {
		t.Fatalf("expected invalid errHandle")
	}
	mustPanic(t, func() { errHandle(0) })
	mustPanic(t, func() { errHandle(5) })

	// handle valid / IsHost / Player / Get / IP
	s := newTestStreams(t)
	c0 := s.newStreamAt(0, 0, &Options{})
	c1 := s.newStreamAt(1, 1, &Options{})
	c1.setAddr(netip.MustParseAddrPort("127.0.0.1:18591"))

	h0 := s.getForPacket(0)
	if !h0.Valid() || !h0.IsHost() || h0.Get() != c0 {
		t.Fatalf("unexpected host handle state")
	}
	h1 := s.getForPacket(1)
	if !h1.Valid() || h1.IsHost() || h1.Player() != ntype.PlayerInd(0) || h1.Get() != c1 || h1.IP() != netip.MustParseAddr("127.0.0.1") {
		t.Fatalf("unexpected player handle state")
	}
	hOut := s.getForPacket(maxStructs)
	if hOut.Valid() || hOut.Get() != nil {
		t.Fatalf("expected out-of-range handle invalid")
	}

	// Nil Conn receiver checks
	var nilConn *Conn
	if nilConn.String() != "<nil>" {
		t.Fatalf("nil String = %q", nilConn.String())
	}
	if nilConn.IsHost() {
		t.Fatalf("nil IsHost should be false")
	}
	if nilConn.Player() != 0 {
		t.Fatalf("nil Player should be 0")
	}
	if nilConn.Addr().IsValid() || nilConn.IP().IsValid() {
		t.Fatalf("nil Addr/IP should be invalid")
	}
	if nilConn.handle().Valid() {
		t.Fatalf("nil handle should be invalid")
	}
	if *nilConn.data2hdr() != [2]byte{0, 0} {
		t.Fatalf("nil data2hdr mismatch")
	}
	if nilConn.TransferStats() != 0 {
		t.Fatalf("nil TransferStats should be 0")
	}
	nilConn.reset()
	if err := nilConn.Close(); err != nil {
		t.Fatalf("nil Close err: %v", err)
	}
	nilConn.SendServerClose()
	nilConn.SendClientClose()
	if code := nilConn.SendCode6(); code != -3 {
		t.Fatalf("nil SendCode6 = %d", code)
	}
	if n := nilConn.SendSelfRaw([]byte{1}); n != 0 {
		t.Fatalf("nil SendSelfRaw = %d", n)
	}
	if n, err := nilConn.writeToRaw([]byte{1}, netip.MustParseAddrPort("127.0.0.1:1234")); n != 0 || err != nil {
		t.Fatalf("nil writeToRaw = %d, %v", n, err)
	}
	if n, err := nilConn.writeTo([]byte{1}, netip.MustParseAddrPort("127.0.0.1:1234")); n != 0 || err != nil {
		t.Fatalf("nil writeTo = %d, %v", n, err)
	}
	if nilConn.sendDestBuf() != nil {
		t.Fatalf("nil sendDestBuf should be nil")
	}
	if n, err := nilConn.SendUnreliable([]byte{1}, false); n != -3 || err == nil {
		t.Fatalf("nil SendUnreliable = %d, %v", n, err)
	}
	if n, err := nilConn.SendReliable([]byte{1}); n != -3 || err == nil {
		t.Fatalf("nil SendReliable = %d, %v", n, err)
	}
	if err := nilConn.Flush(); err == nil {
		t.Fatalf("nil Flush expected error")
	}
	if err := nilConn.FlushAndPoll(); err == nil {
		t.Fatalf("nil FlushAndPoll expected error")
	}
	if n := nilConn.RecvLoop(false); n != -3 {
		t.Fatalf("nil RecvLoop = %d", n)
	}
	if n := nilConn.processStreamOp([]byte{0, 0, 0}, make([]byte, 16), netip.AddrPort{}); n != 0 {
		t.Fatalf("nil processStreamOp = %d", n)
	}

	// Non-nil Conn getters and Close
	if !c0.IsHost() || c1.IsHost() {
		t.Fatalf("IsHost mismatch")
	}
	if c1.Player() != ntype.PlayerInd(0) {
		t.Fatalf("Player mismatch: %d", c1.Player())
	}
	if c1.Addr() != netip.MustParseAddrPort("127.0.0.1:18591") || c1.IP() != netip.MustParseAddr("127.0.0.1") {
		t.Fatalf("Addr/IP mismatch")
	}
	if got := c1.String(); got != "Conn(ind: 1, id: 1, addr: 127.0.0.1:18591)" {
		t.Fatalf("unexpected String: %q", got)
	}
	if !c1.handle().Valid() {
		t.Fatalf("expected valid handle")
	}
	c1.addTransferStats(42)
	if v := c1.TransferStats(); v != 42 {
		t.Fatalf("TransferStats = %d, want 42", v)
	}
	if v := c1.TransferStats(); v != 0 {
		t.Fatalf("TransferStats second call = %d, want 0", v)
	}
	mc := &mockPacketConn{}
	c1.pc = mc
	s.Debug = true
	if err := c1.Close(); err != nil {
		t.Fatalf("Close err: %v", err)
	}
	if !mc.closed || s.streams[1] != nil {
		t.Fatalf("Close did not close pc or clear slot")
	}
}

func TestDifferentialSocketsAndCanRead(t *testing.T) {
	// GetAddr
	if ap := GetAddr(nil); ap.IsValid() {
		t.Fatalf("expected invalid addr for nil")
	}
	udpAP := netip.MustParseAddrPort("127.0.0.1:12345")
	if got := GetAddr(net.UDPAddrFromAddrPort(udpAP)); got != udpAP {
		t.Fatalf("UDPAddr GetAddr = %v, want %v", got, udpAP)
	}
	tcpAP := netip.MustParseAddrPort("127.0.0.1:12346")
	if got := GetAddr(net.TCPAddrFromAddrPort(tcpAP)); got != tcpAP {
		t.Fatalf("TCPAddr GetAddr = %v, want %v", got, tcpAP)
	}
	custAP := netip.MustParseAddrPort("127.0.0.1:12347")
	if got := GetAddr(customAddrPort{ap: custAP}); got != custAP {
		t.Fatalf("customAddrPort GetAddr = %v, want %v", got, custAP)
	}
	if got := GetAddr(stubAddr("unknown")); got.IsValid() {
		t.Fatalf("expected invalid addr for unsupported type, got %v", got)
	}

	// Listen + WriteTo + readFrom + writeTo
	srv, err := Listen(netip.MustParseAddrPort("127.0.0.1:0"))
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	defer srv.Close()
	cli, err := Listen(netip.MustParseAddrPort("127.0.0.1:0"))
	if err != nil {
		t.Fatalf("Listen cli: %v", err)
	}
	defer cli.Close()

	srvAP := GetAddr(srv.LocalAddr())
	if n, err := WriteTo(cli, []byte("hello"), srvAP); err != nil || n != 5 {
		t.Fatalf("WriteTo = %d, %v", n, err)
	}

	buf := make([]byte, 32)
	logger := newTestLogger()
	n, from, err := readFrom(true, logger, srv, buf)
	if err != nil || n != 5 || string(buf[:n]) != "hello" || from != GetAddr(cli.LocalAddr()) {
		t.Fatalf("readFrom = %d %v %v %q", n, from, err, string(buf[:n]))
	}

	// writeTo edge cases: nil conn, debug=true, error
	if n, err := writeTo(false, logger, nil, []byte("a"), srvAP); n != 0 || err == nil {
		t.Fatalf("writeTo nil conn expected error")
	}
	if n, err := writeTo(true, logger, cli, []byte("ok"), srvAP); err != nil || n != 2 {
		t.Fatalf("writeTo debug = %d, %v", n, err)
	}
	if _, _, err := readFrom(false, logger, srv, buf); err != nil {
		t.Fatalf("drain readFrom: %v", err)
	}
	errPC := &mockPacketConn{
		readFn:  func([]byte) (int, net.Addr, error) { return 0, nil, errors.New("read boom") },
		writeFn: func([]byte, net.Addr) (int, error) { return 0, errors.New("write boom") },
	}
	if _, _, err := readFrom(false, logger, errPC, buf); err == nil {
		t.Fatalf("expected readFrom error")
	}
	if n, err := writeTo(false, logger, errPC, []byte("x"), srvAP); n != 0 || err == nil {
		t.Fatalf("expected writeTo error")
	}

	// listenOnFreePort: invalid ports
	if _, _, err := listenOnFreePort(logger, 80); err == nil {
		t.Fatalf("expected invalid port error for 80")
	}
	if _, _, err := listenOnFreePort(logger, 0x10001); err == nil {
		t.Fatalf("expected invalid port error for 0x10001")
	}

	// listenOnFreePort: EADDRINUSE retry + success
	origListenUDP := listenUDP
	t.Cleanup(func() { listenUDP = origListenUDP })

	attempts := 0
	listenUDP = func(network string, laddr *net.UDPAddr) (*net.UDPConn, error) {
		attempts++
		if attempts == 1 {
			return nil, syscall.EADDRINUSE
		}
		return origListenUDP(network, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	}
	pc, port, err := listenOnFreePort(logger, 20000)
	if err != nil {
		t.Fatalf("listenOnFreePort retry failed: %v", err)
	}
	_ = pc.Close()
	if port != 20001 || attempts != 2 {
		t.Fatalf("listenOnFreePort port=%d attempts=%d, want 20001, 2", port, attempts)
	}

	// listenOnFreePort: non-EADDRINUSE error
	listenUDP = func(string, *net.UDPAddr) (*net.UDPConn, error) {
		return nil, errors.New("permission denied")
	}
	if _, _, err := listenOnFreePort(logger, 20000); err == nil {
		t.Fatalf("expected non-EADDRINUSE error")
	} else {
		var ce *ConnectFailErr
		if !errors.As(err, &ce) || ce.Code != -1 {
			t.Fatalf("expected ConnectFailErr(-1), got %v", err)
		}
	}
	listenUDP = origListenUDP

	// canReadConn edge cases
	if _, err := canReadConn(false, logger, nil); err == nil {
		t.Fatalf("expected error for nil conn")
	}
	mustPanic(t, func() {
		_, _ = canReadConn(false, logger, &mockPacketConn{})
	})
	mustPanic(t, func() {
		_, _ = canReadConn(false, logger, &mockSyscallPacketConn{
			mockPacketConn: &mockPacketConn{},
			syscallConnFn:  func() (syscall.RawConn, error) { return nil, errors.New("no raw conn") },
		})
	})
	ctrlErr := errors.New("control failed")
	if cnt, err := canReadConn(false, logger, &mockSyscallPacketConn{
		mockPacketConn: &mockPacketConn{},
		syscallConnFn: func() (syscall.RawConn, error) {
			return &mockRawConn{controlFn: func(func(uintptr)) error { return ctrlErr }}, nil
		},
	}); cnt != 0 || !errors.Is(err, ctrlErr) {
		t.Fatalf("Control error = %d, %v", cnt, err)
	}
	// Invalid fd triggers ierr != 0 (EBADF); test both debug=false and debug=true
	badFDConn := &mockSyscallPacketConn{
		mockPacketConn: &mockPacketConn{},
		syscallConnFn: func() (syscall.RawConn, error) {
			return &mockRawConn{controlFn: func(f func(uintptr)) error {
				f(^uintptr(0))
				return nil
			}}, nil
		},
	}
	if _, err := canReadConn(false, logger, badFDConn); !errors.Is(err, syscall.EBADF) {
		t.Fatalf("expected EBADF (debug=false), got %v", err)
	}
	if _, err := canReadConn(true, logger, badFDConn); !errors.Is(err, syscall.EBADF) {
		t.Fatalf("expected EBADF (debug=true), got %v", err)
	}

	// Real UDP socket empty and non-empty
	if cnt, err := canReadConn(false, logger, srv); err != nil || cnt != 0 {
		t.Fatalf("expected 0 readable on empty socket, got %d, %v", cnt, err)
	}
	if _, err := WriteTo(cli, []byte("123456"), srvAP); err != nil {
		t.Fatalf("WriteTo: %v", err)
	}
	if cnt, err := canReadConn(false, logger, srv); err != nil || cnt != 6 {
		t.Fatalf("expected 6 readable bytes, got %d, %v", cnt, err)
	}
}

func TestDifferentialSendAndReliable(t *testing.T) {
	s := newTestStreams(t)
	var now time.Duration
	s.Now = func() time.Duration { return now }

	var sent [][]byte
	pc := &mockPacketConn{
		writeFn: func(p []byte, _ net.Addr) (int, error) {
			sent = append(sent, append([]byte(nil), p...))
			return len(p), nil
		},
	}
	c := s.newStreamAt(0, 0, &Options{BufferSize: 16})
	c.pc = pc
	c.setAddr(netip.MustParseAddrPort("127.0.0.1:18590"))

	// SendUnreliable errors
	if n, err := c.SendUnreliable(nil, false); n != -2 || err == nil {
		t.Fatalf("empty SendUnreliable = %d, %v", n, err)
	}
	if n, err := c.SendUnreliable(make([]byte, 32), false); n != -7 || !errors.Is(err, io.ErrShortBuffer) {
		t.Fatalf("short buf SendUnreliable(flush=false) = %d, %v", n, err)
	}
	if n, err := c.SendUnreliable(make([]byte, 16), true); n != -7 || !errors.Is(err, io.ErrShortBuffer) {
		t.Fatalf("short buf SendUnreliable(flush=true) = %d, %v", n, err)
	}

	// SendUnreliableMsg error + success
	if _, err := c.SendUnreliableMsg(failingMsg{}, false); err == nil {
		t.Fatalf("expected SendUnreliableMsg error")
	}
	if n, err := c.SendUnreliableMsg(&noxnet.MsgKeepAlive{}, false); err != nil || n != 1 {
		t.Fatalf("SendUnreliableMsg = %d, %v", n, err)
	}
	if err := c.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if len(sent) != 1 || len(sent[0]) != 3 || c.TransferStats() != 3 {
		t.Fatalf("unexpected flushed packet: %x", sent)
	}
	// Second Flush with empty buffer sends nothing
	if err := c.Flush(); err != nil {
		t.Fatalf("empty Flush: %v", err)
	}
	if len(sent) != 1 {
		t.Fatalf("empty Flush should not send")
	}

	// FlushAndPoll with nil sendPoll and non-nil sendPoll
	if err := c.FlushAndPoll(); err != nil {
		t.Fatalf("FlushAndPoll nil poll: %v", err)
	}
	c.sendPoll = func(_ netlib.StreamID, dst []byte) int {
		dst[0] = 0xAA
		dst[1] = 0xBB
		return 2
	}
	if err := c.FlushAndPoll(); err != nil {
		t.Fatalf("FlushAndPoll: %v", err)
	}
	if len(sent) != 2 || !bytes.Equal(sent[1][2:], []byte{0xAA, 0xBB}) {
		t.Fatalf("FlushAndPoll payload mismatch: %x", sent[1])
	}

	// Flush error when pc == nil
	c.sendPoll = nil
	_, _ = c.SendUnreliable([]byte{1, 2}, false)
	c.pc = nil
	if err := c.Flush(); err == nil {
		t.Fatalf("expected Flush error with nil pc")
	}
	c.sendWrite = 2

	// SendUnreliable(flush=true) normal and n2 == -1 branch
	c.pc = pc
	if n, err := c.SendUnreliable([]byte{9, 8}, true); err != nil || n != 4 {
		t.Fatalf("SendUnreliable flush=true = %d, %v", n, err)
	}
	c.pc = &mockPacketConn{
		writeFn: func([]byte, net.Addr) (int, error) { return -1, nil },
	}
	if n, err := c.SendUnreliable([]byte{7}, true); n != -1 || err != nil {
		t.Fatalf("SendUnreliable n2=-1 = %d, %v", n, err)
	}
	c.pc = pc

	// SendReliable / SendReliableMsg / ReliableInQueue
	if n, err := c.SendReliable(nil); n != -2 || err == nil {
		t.Fatalf("empty SendReliable = %d, %v", n, err)
	}
	if _, err := c.SendReliableMsg(failingMsg{}); err == nil {
		t.Fatalf("expected SendReliableMsg error")
	}
	sent = nil
	seq0, err := c.SendReliableMsg(&noxnet.MsgKeepAlive{})
	if err != nil || seq0 != 0 {
		t.Fatalf("SendReliableMsg = %d, %v", seq0, err)
	}
	seq1, err := c.SendReliable([]byte{byte(netmsg.MSG_CLIENT_PING), 1, 2, 3, 4})
	if err != nil || seq1 != 1 {
		t.Fatalf("SendReliable = %d, %v", seq1, err)
	}
	if got := c.ReliableInQueue(); got != 2 {
		t.Fatalf("ReliableInQueue() = %d, want 2", got)
	}
	if got := c.ReliableInQueue(netmsg.MSG_KEEP_ALIVE); got != 1 {
		t.Fatalf("ReliableInQueue(KEEP_ALIVE) = %d, want 1", got)
	}
	if got := c.ReliableInQueue(netmsg.MSG_SERVER_CLOSE); got != 0 {
		t.Fatalf("ReliableInQueue(SERVER_CLOSE) = %d, want 0", got)
	}

	// MaybeSendReliable: within 1s no-op, after > 1s schedules & resends after 2s retry
	s.lastSendReliable = 0
	now = 500 * time.Millisecond
	s.MaybeSendReliable() // <= 1s, returns early
	if len(sent) != 2 {
		t.Fatalf("expected no resend within 1s")
	}
	now = 1500 * time.Millisecond
	s.MaybeSendReliable() // > 1s, retryAt is 2s so not yet due
	if len(sent) != 2 {
		t.Fatalf("expected no resend before retryAt")
	}
	now = 3 * time.Second
	s.MaybeSendReliable() // > 1s since 1.5s and >= 2s retryAt -> resends both
	if len(sent) != 4 {
		t.Fatalf("expected 2 resends, got total %d", len(sent))
	}

	// Direct reliableSender tests: default Now(), empty Send, sendAtSeq/Resend write errors, SetCurrent/ackOlder/remove
	var writeErr error
	var rsSent [][]byte
	rs := newReliableSender(func(data []byte) (int, error) {
		if writeErr != nil {
			return 0, writeErr
		}
		rsSent = append(rsSent, append([]byte(nil), data...))
		return len(data), nil
	})
	if seq, err := rs.Send(1, nil); seq != -1 || err == nil {
		t.Fatalf("rs.Send empty = %d, %v", seq, err)
	}
	// Exercises default Now() closure inside newReliableSender
	if _, err := rs.Send(1, []byte{10}); err != nil {
		t.Fatalf("rs.Send 0: %v", err)
	}
	if _, err := rs.Send(1, []byte{11}); err != nil {
		t.Fatalf("rs.Send 1: %v", err)
	}
	// sendAtSeq with write error hits break
	writeErr = errors.New("send fail")
	if _, err := rs.Send(1, []byte{12}); err != nil {
		t.Fatalf("rs.Send 2: %v", err)
	}
	// Resend with shouldSend=false skipped, shouldSend=true hitting write error break
	rs.queue.shouldSend = true
	rs.Resend()
	writeErr = nil
	rs.queue.shouldSend = true
	rs.Resend()

	// Test ackOlder for seq < 0x20, 0x20 <= seq <= 0xE0, and seq > 0xE0, removing both head and middle/tail
	rs.Clear()
	rs.seq = 0
	var rsNow time.Duration
	rs.Now = func() time.Duration { return rsNow }
	// seq 0, 1, 2, 3 (queue head is 3 -> 2 -> 1 -> 0)
	for i := 0; i < 4; i++ {
		_, _ = rs.Send(1, []byte{byte(i)})
	}
	// seq=2 (< 0x20): keeps 3, 2; removes 1, 0 (non-head removals)
	rs.SetCurrent(2)
	if rs.InQueue() != 2 {
		t.Fatalf("InQueue after ack 2 = %d, want 2", rs.InQueue())
	}
	// seq=0x30 (between 0x20 and 0xE0): removes head (3) and tail (2)
	rs.SetCurrent(0x30)
	if rs.InQueue() != 0 {
		t.Fatalf("InQueue after ack 0x30 = %d, want 0", rs.InQueue())
	}
	// Add packets around 0x30 and 0xF0 to hit both >= and < inside both branches
	rs.seq = 0x2F
	_, _ = rs.Send(1, []byte{1}) // 0x2F
	_, _ = rs.Send(1, []byte{2}) // 0x30
	rs.SetCurrent(0x30)          // keeps 0x30 (prev=it in else branch), removes 0x2F
	if rs.InQueue() != 1 {
		t.Fatalf("InQueue after mid ack = %d, want 1", rs.InQueue())
	}
	rs.Clear()
	rs.seq = 0xEE
	_, _ = rs.Send(1, []byte{1}) // 0xEE
	_, _ = rs.Send(1, []byte{2}) // 0xEF
	rs.SetCurrent(0xEF)          // seq > 0xE0 branch
	if rs.InQueue() != 1 {
		t.Fatalf("InQueue after high ack = %d, want 1", rs.InQueue())
	}
	rs.Clear()
	if rs.InQueue() != 0 || len(rsSent) == 0 {
		t.Fatalf("expected empty queue after Clear")
	}
}

func TestDifferentialDiscovery(t *testing.T) {
	srvAddr := netip.MustParseAddr("127.0.0.1")

	// RecvCanRead with nil conn -> error
	if _, err := WaitForLobbyResults(nil, srvAddr, RecvCanRead, LobbyWaitOptions{}); err == nil {
		t.Fatalf("expected error for nil conn")
	}

	// Real UDP socket for RecvCanRead tests
	rx, err := Listen(netip.MustParseAddrPort("127.0.0.1:0"))
	if err != nil {
		t.Fatalf("Listen rx: %v", err)
	}
	defer rx.Close()
	tx, err := Listen(netip.MustParseAddrPort("127.0.0.1:0"))
	if err != nil {
		t.Fatalf("Listen tx: %v", err)
	}
	defer tx.Close()
	rxAP := GetAddr(rx.LocalAddr())

	// Empty socket with RecvCanRead -> "nothing to read"
	if _, err := WaitForLobbyResults(rx, srvAddr, RecvCanRead, LobbyWaitOptions{}); err == nil {
		t.Fatalf("expected nothing to read error")
	}

	// !RecvCanRead with read error
	errPC := &mockPacketConn{
		readFn: func([]byte) (int, net.Addr, error) { return 0, nil, errors.New("read err") },
	}
	if _, err := WaitForLobbyResults(errPC, srvAddr, 0, LobbyWaitOptions{}); err == nil {
		t.Fatalf("expected readFrom error")
	}

	// Test every opcode via mockPacketConn (!RecvCanRead)
	var (
		gotResult   int
		gotPass     int
		gotPing     int
		gotErrCodes []noxnet.ConnectError
		gotJoinOK   int
		gotJoinFail int
		errRet      bool
	)
	opts := LobbyWaitOptions{
		OnResult:       func(netip.AddrPort, []byte) { gotResult++ },
		OnPassRequired: func() { gotPass++ },
		OnPing:         func(netip.AddrPort, []byte) { gotPing++ },
		OnConnectErr: func(c noxnet.ConnectError) bool {
			gotErrCodes = append(gotErrCodes, c)
			return errRet
		},
		OnJoinOK:   func() { gotJoinOK++ },
		OnJoinFail: func() { gotJoinFail++ },
	}

	sendOne := func(from net.Addr, pkt []byte) {
		pc := &mockPacketConn{
			readFn: func(p []byte) (int, net.Addr, error) {
				return copy(p, pkt), from, nil
			},
		}
		if n, err := WaitForLobbyResults(pc, srvAddr, 0, opts); err != nil || n != len(pkt) {
			t.Fatalf("WaitForLobbyResults(%x) = %d, %v", pkt, n, err)
		}
	}

	fromSrv := net.UDPAddrFromAddrPort(netip.MustParseAddrPort("127.0.0.1:18590"))
	fromOther := net.UDPAddrFromAddrPort(netip.MustParseAddrPort("127.0.0.2:18590"))

	sendOne(fromSrv, []byte{0, 0, byte(netmsg.MSG_CLIENT_ACCEPT)})                // >= MSG_CLIENT_ACCEPT ignored
	sendOne(fromOther, []byte{0, 0, byte(netmsg.MSG_SERVER_JOIN_OK)})             // wrong addr ignored
	sendOne(nil, []byte{0, 0, byte(netmsg.MSG_SERVER_INFO)})                      // invalid from addr -> OnResult skipped
	sendOne(fromOther, []byte{0, 0, byte(netmsg.MSG_SERVER_INFO), 1})             // valid addr -> OnResult called
	sendOne(fromSrv, []byte{0, 0, byte(netmsg.MSG_PASSWORD_REQUIRED)})            // OnPassRequired
	sendOne(fromSrv, []byte{0, 0, byte(netmsg.MSG_SERVER_PING), 0, 1, 2, 3, 4})   // OnPing
	errRet = false
	sendOne(fromSrv, []byte{0, 0, byte(netmsg.MSG_SERVER_ERROR), byte(noxnet.ErrHighPing)}) // OnConnectErr returns false
	errRet = true
	sendOne(fromSrv, []byte{0, 0, byte(netmsg.MSG_SERVER_ERROR), byte(noxnet.ErrLowPing)})  // OnConnectErr returns true
	sendOne(fromSrv, []byte{0, 0, byte(netmsg.MSG_SERVER_JOIN_OK)})               // OnJoinOK
	sendOne(fromSrv, []byte{0, 0, byte(netmsg.MSG_SERVER_JOIN_FAIL)})             // OnJoinFail

	if gotResult != 1 || gotPass != 1 || gotPing != 1 || len(gotErrCodes) != 2 || gotJoinOK != 1 || gotJoinFail != 1 {
		t.Fatalf("callback counts mismatch: res=%d pass=%d ping=%d errs=%v ok=%d fail=%d",
			gotResult, gotPass, gotPing, gotErrCodes, gotJoinOK, gotJoinFail)
	}

	// Real UDP socket: RecvCanRead | RecvJustOne
	_, _ = WriteTo(tx, []byte{0, 0, byte(netmsg.MSG_SERVER_JOIN_OK)}, rxAP)
	_, _ = WriteTo(tx, []byte{0, 0, byte(netmsg.MSG_SERVER_JOIN_FAIL)}, rxAP)
	if n, err := WaitForLobbyResults(rx, srvAddr, RecvCanRead|RecvJustOne, opts); err != nil || n != 3 {
		t.Fatalf("RecvJustOne = %d, %v", n, err)
	}
	if gotJoinOK != 2 || gotJoinFail != 1 {
		t.Fatalf("expected only first packet processed with RecvJustOne")
	}

	// Real UDP socket: RecvCanRead loops over 2 packets then exits when argp == 0
	_, _ = WriteTo(tx, []byte{0, 0, byte(netmsg.MSG_SERVER_JOIN_OK)}, rxAP)
	if n, err := WaitForLobbyResults(rx, srvAddr, RecvCanRead, opts); err != nil || n != 3 {
		t.Fatalf("RecvCanRead loop = %d, %v", n, err)
	}
	if gotJoinOK != 3 || gotJoinFail != 2 {
		t.Fatalf("expected both remaining packets processed: ok=%d fail=%d", gotJoinOK, gotJoinFail)
	}

	// Second canReadConn error inside loop (close socket during callback)
	rx2, err := Listen(netip.MustParseAddrPort("127.0.0.1:0"))
	if err != nil {
		t.Fatalf("Listen rx2: %v", err)
	}
	_, _ = WriteTo(tx, []byte{0, 0, byte(netmsg.MSG_SERVER_JOIN_OK)}, GetAddr(rx2.LocalAddr()))
	n, err := WaitForLobbyResults(rx2, srvAddr, RecvCanRead, LobbyWaitOptions{
		OnJoinOK: func() { _ = rx2.Close() },
	})
	if err == nil || n != 3 {
		t.Fatalf("expected error on second canReadConn after close, got n=%d err=%v", n, err)
	}
}

func TestDifferentialServerAndClient(t *testing.T) {
	origListenUDP := listenUDP
	origLookupIP := lookupIP
	t.Cleanup(func() {
		listenUDP = origListenUDP
		lookupIP = origLookupIP
	})

	// Streams.Listen error paths
	s := newTestStreams(t)
	if _, err := s.Listen(nil); err == nil {
		t.Fatalf("expected Listen(nil) error")
	}
	if _, err := s.Listen(&Options{Max: maxStructs + 1}); err == nil {
		t.Fatalf("expected Listen max error")
	}

	// Default port fallback + listenOnFreePort error
	var capturedPort int
	listenUDP = func(_ string, laddr *net.UDPAddr) (*net.UDPConn, error) {
		capturedPort = laddr.Port
		return nil, errors.New("listen denied")
	}
	if _, err := s.Listen(&Options{Port: 100}); err == nil {
		t.Fatalf("expected Listen error")
	}
	if capturedPort != common.GamePort {
		t.Fatalf("expected fallback to GamePort %d, got %d", common.GamePort, capturedPort)
	}

	// newStream returns nil inside Listen (all slots occupied during listenUDP)
	listenUDP = func(network string, _ *net.UDPAddr) (*net.UDPConn, error) {
		for i := range s.streams {
			s.streams[i] = &Conn{g: s, ind: i}
		}
		return origListenUDP(network, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	}
	if _, err := s.Listen(&Options{Port: 20100}); err == nil {
		t.Fatalf("expected no-slots error in Listen")
	}
	for i := range s.streams {
		s.streams[i] = nil
	}
	listenUDP = origListenUDP

	// Successful Listen
	srv, err := s.Listen(&Options{Port: 0x10000, Max: 8, BufferSize: 256})
	if err != nil {
		t.Fatalf("Listen failed: %v", err)
	}
	defer srv.Close()
	if s.Host() != srv.Conn || s.lis != srv {
		t.Fatalf("Listen did not register host/lis")
	}

	// NewClient error & success
	cs := newTestStreams(t)
	if _, err := cs.NewClient(nil); err == nil {
		t.Fatalf("expected NewClient(nil) error")
	}
	cli, err := cs.NewClient(&Options{BufferSize: 256})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	// Client.Dial validation errors
	var nilCli *Client
	if err := nilCli.Dial("127.0.0.1", 18590, 18591, nil); err == nil {
		t.Fatalf("expected nil Client.Dial error")
	}
	cs.Debug = true
	if err := cli.Dial("", 18590, 18591, nil); err == nil {
		t.Fatalf("expected empty host error")
	}
	if err := cli.Dial("127.0.0.1", 80, 18591, nil); err == nil {
		t.Fatalf("expected invalid low port error")
	}
	if err := cli.Dial("127.0.0.1", 0x10001, 18591, nil); err == nil {
		t.Fatalf("expected invalid high port error")
	}
	if err := cli.Dial("999.0.0.1", 18590, 18591, nil); err == nil {
		t.Fatalf("expected bad IP parse error")
	}

	// Hostname lookup failure
	lookupIP = func(string) ([]net.IP, error) { return nil, errors.New("dns fail") }
	if err := cli.Dial("example.invalid", 18590, 18591, nil); err == nil {
		t.Fatalf("expected lookup error")
	}
	lookupIP = func(string) ([]net.IP, error) { return nil, nil }
	if err := cli.Dial("example.invalid", 18590, 18591, nil); err == nil {
		t.Fatalf("expected empty lookup error")
	}

	// Dial listen non-EADDRINUSE error
	lookupIP = func(string) ([]net.IP, error) { return []net.IP{net.IPv4(127, 0, 0, 1)}, nil }
	listenUDP = func(string, *net.UDPAddr) (*net.UDPConn, error) { return nil, errors.New("bind fail") }
	if err := cli.Dial("localhost", 18590, 18591, nil); err == nil {
		t.Fatalf("expected bind fail error")
	}

	// Dial listen EADDRINUSE retry + timeout (-23)
	dialAttempts := 0
	listenUDP = func(network string, _ *net.UDPAddr) (*net.UDPConn, error) {
		dialAttempts++
		if dialAttempts == 1 {
			return nil, syscall.EADDRINUSE
		}
		return origListenUDP(network, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	}
	err = cli.Dial("localhost", 18590, 21000, nil)
	var ce *ConnectFailErr
	if !errors.As(err, &ce) || ce.Code != -23 || dialAttempts != 2 {
		t.Fatalf("expected timeout -23 after 2 attempts, got err=%v attempts=%d", err, dialAttempts)
	}
	_ = cli.Close()

	// Helper to run Dial against a background loopback responder
	listenUDP = func(network string, _ *net.UDPAddr) (*net.UDPConn, error) {
		return origListenUDP(network, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	}
	runDialWithResponder := func(t *testing.T, replyFn func(srvPC *net.UDPConn, from *net.UDPAddr), opts binaryMarshalerFunc) (*Client, error) {
		t.Helper()
		rspPC, err := origListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
		if err != nil {
			t.Fatalf("listen rsp: %v", err)
		}
		defer rspPC.Close()
		port := rspPC.LocalAddr().(*net.UDPAddr).Port

		done := make(chan struct{})
		go func() {
			defer close(done)
			_ = rspPC.SetReadDeadline(time.Now().Add(2 * time.Second))
			buf := make([]byte, 256)
			_, from, err := rspPC.ReadFromUDP(buf)
			if err != nil {
				return
			}
			replyFn(rspPC, from)
		}()

		cStreams := newTestStreams(t)
		cStreams.Sleep = func(time.Duration) { time.Sleep(time.Millisecond) }
		c, err := cStreams.NewClient(&Options{BufferSize: 256})
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		dialErr := c.Dial("127.0.0.1", port, 22000, opts)
		<-done
		return c, dialErr
	}

	// 1) Successful Dial with non-empty opts
	acceptReply := func(rspPC *net.UDPConn, from *net.UDPAddr) {
		// Unreliable packet from server: a0=0 (ind=0, non-reliable), seq=0 (acks seq 0),
		// payload = MSG_SERVER_ACCEPT (1) + ind(4 bytes=1) + xor(0)
		pkt := []byte{0, 0, byte(netmsg.MSG_SERVER_ACCEPT), 1, 0, 0, 0, 0}
		// Wait: client has ind=0 and addr=rspPC, so a0=0 passes hasConnWithIndAndAddr(0, rspPC)!
		_, _ = rspPC.WriteToUDP(pkt, from)
	}
	cOk, err := runDialWithResponder(t, acceptReply, func() ([]byte, error) { return []byte("hello"), nil })
	if err != nil {
		t.Fatalf("Dial success failed: %v", err)
	}
	_ = cOk.Close()

	// 2) Successful Dial with empty opts
	cEmpty, err := runDialWithResponder(t, acceptReply, func() ([]byte, error) { return nil, nil })
	if err != nil {
		t.Fatalf("Dial empty opts failed: %v", err)
	}
	_ = cEmpty.Close()

	// 3) Dial where opts.MarshalBinary fails
	marshalErr := errors.New("marshal fail")
	cFailM, err := runDialWithResponder(t, acceptReply, func() ([]byte, error) { return nil, marshalErr })
	if !errors.Is(err, marshalErr) {
		t.Fatalf("expected marshalErr, got %v", err)
	}
	_ = cFailM.Close()

	// 4) Dial where server rejects with codeErr2 (sets id=-18 -> invalid handle -> code -1)
	rejectReply := func(rspPC *net.UDPConn, from *net.UDPAddr) {
		pkt := []byte{0, 0, byte(codeErr2)}
		_, _ = rspPC.WriteToUDP(pkt, from)
	}
	cRej, err := runDialWithResponder(t, rejectReply, func() ([]byte, error) { return nil, nil })
	if !errors.As(err, &ce) || ce.Code != -1 {
		t.Fatalf("expected invalid handle ConnectFailErr(-1), got %v", err)
	}
	_ = cRej.Close()

	// DialWait: timeout and success
	dwStreams := newTestStreams(t)
	dwStreams.Debug = true
	dwCli, _ := dwStreams.NewClient(&Options{BufferSize: 64})
	dwCli.pc = nil // canReadConn fails cleanly -> recvLoop returns -1
	calls := 0
	if err := dwCli.DialWait(10*time.Millisecond, func() { calls++ }, func() bool { return calls >= 2 }); err != nil {
		t.Fatalf("DialWait success failed: %v", err)
	}
	if calls != 2 {
		t.Fatalf("DialWait calls = %d, want 2", calls)
	}
	if err := dwCli.DialWait(0, func() {}, func() bool { return false }); !errors.As(err, &ce) || ce.Code != -19 {
		t.Fatalf("DialWait timeout = %v, want -19", err)
	}

	// WaitServerResponse
	if code := nilCli.WaitServerResponse(0, 1, 0); code != -3 {
		t.Fatalf("nil WaitServerResponse = %d", code)
	}
	wsStreams := newTestStreams(t)
	wsStreams.Debug = true
	wsCli, _ := wsStreams.NewClient(&Options{BufferSize: 64})
	wsCli.seqRecv = 5
	if code := wsCli.WaitServerResponse(5, 1, 0); code != 0 {
		t.Fatalf("already-acked WaitServerResponse = %d", code)
	}
	if code := wsCli.WaitServerResponse(10, -1, 0); code != -23 {
		t.Fatalf("negative try WaitServerResponse = %d", code)
	}
	// try >= 0, seqRecv does NOT reach seq (hits FIXME return 0)
	if code := wsCli.WaitServerResponse(10, 0, 0); code != 0 {
		t.Fatalf("unreached WaitServerResponse = %d", code)
	}
	// try >= 0, seqRecv reaches seq inside recvLoop
	wsRX, err := origListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatalf("listen wsRX: %v", err)
	}
	defer wsRX.Close()
	wsTX, err := origListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatalf("listen wsTX: %v", err)
	}
	defer wsTX.Close()
	wsCli.pc = wsRX
	wsCli.setAddr(GetAddr(wsTX.LocalAddr()))
	_, _ = wsTX.WriteToUDP([]byte{0, 10, byte(netmsg.MSG_KEEP_ALIVE)}, wsRX.LocalAddr().(*net.UDPAddr))
	if code := wsCli.WaitServerResponse(10, 1, RecvNoHooks); code != 0 || wsCli.seqRecv != 10 {
		t.Fatalf("reached WaitServerResponse = %d seqRecv=%d", code, wsCli.seqRecv)
	}
}
