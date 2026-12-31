package netstr

import (
	"bytes"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server/netlib"
)

func TestDifferentialStreamsHelpersAndStats(t *testing.T) {
	var frame uint32 = 100
	var now time.Duration = 10 * time.Second
	s := NewStreams(func() uint32 { return frame })
	s.Log = newTestLogger()

	// Exercise default closures created by NewStreams
	if r := s.KeyRand(1, 255); r < 1 || r >= 255 {
		t.Fatalf("KeyRand out of range: %d", r)
	}
	if r := s.PacketDropRand(1, 99); r < 1 || r >= 99 {
		t.Fatalf("PacketDropRand out of range: %d", r)
	}
	if s.IsHost() || s.IsFlag4() {
		t.Fatalf("expected default IsHost/IsFlag4 false")
	}

	s.Now = func() time.Duration { return now }
	s.Sleep = func(dt time.Duration) { now += dt }
	s.GetMaxPlayers = func() int { return 8 }

	// newStreamAt buffer size rounding & default
	c0 := s.newStreamAt(0, -1, &Options{BufferSize: 19})
	if len(c0.sendBuf) != 2+16 {
		t.Fatalf("expected rounded sendBuf 18, got %d", len(c0.sendBuf))
	}
	c1 := s.newStreamAt(1, 1, &Options{BufferSize: 0})
	if len(c1.sendBuf) != 2+1024 {
		t.Fatalf("expected default sendBuf 1026, got %d", len(c1.sendBuf))
	}

	// Lookup helpers
	s.timing[1].field28 = 77
	if s.ConnByPlayerInd(0) != c1 {
		t.Fatalf("ConnByPlayerInd mismatch")
	}
	if s.ByPlayer(testPlayer(0)) != c1 {
		t.Fatalf("ByPlayer mismatch")
	}
	if s.StreamByPlayerInd(0) != c1 {
		t.Fatalf("StreamByPlayerInd mismatch")
	}
	if s.HostStream() != c0 || s.Host() != c0 {
		t.Fatalf("HostStream/Host mismatch")
	}
	if got := s.GetTimingByInd1(0); got != 77 {
		t.Fatalf("GetTimingByInd1 = %d, want 77", got)
	}

	// reset closes non-nil pc
	mc := &mockPacketConn{}
	c1.pc = mc
	s.reset()
	if !mc.closed || s.streams[0] != nil || s.streams[1] != nil {
		t.Fatalf("reset did not close/clear")
	}

	// Full slots for getFreeIndex, newStream, getFreeIndexWithAddr, getFreeNetStruct2Ind
	addrA := netip.MustParseAddrPort("127.0.0.1:20001")
	addrB := netip.MustParseAddrPort("127.0.0.1:20002")
	for i := 0; i < maxStructs; i++ {
		ns := s.newStream(i, &Options{BufferSize: 32})
		if ns == nil {
			t.Fatalf("expected free slot %d", i)
		}
		ns.setAddr(netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), uint16(30000+i)))
	}
	if idx, ok := s.getFreeIndex(); idx != -1 || ok {
		t.Fatalf("expected full getFreeIndex")
	}
	if ns := s.newStream(0, &Options{}); ns != nil {
		t.Fatalf("expected nil newStream when full")
	}
	if idx, ok := s.getFreeIndexWithAddr(addrA); idx != -1 || ok {
		t.Fatalf("expected full getFreeIndexWithAddr")
	}
	s.streams[0].setAddr(addrA)
	if idx, ok := s.getFreeIndexWithAddr(addrA); idx != 0 || ok {
		t.Fatalf("expected duplicate addr at 0, got %d %v", idx, ok)
	}
	if s.connByAddr(addrA) != s.streams[0] || s.connByAddr(addrB) != nil {
		t.Fatalf("connByAddr mismatch")
	}
	s.streams[5] = nil // exercise nil-slot continue in connByAddr and hasConnWithIndAndAddr
	if s.connByAddr(addrB) != nil {
		t.Fatalf("expected nil for addrB")
	}
	if !s.hasConnWithIndAndAddr(s.getForPacket(0), addrA) || s.hasConnWithIndAndAddr(s.getForPacket(1), addrA) {
		t.Fatalf("hasConnWithIndAndAddr mismatch")
	}

	for i := range s.streams2 {
		s.streams2[i].active = true
	}
	if ind := s.getFreeNetStruct2Ind(); ind != -1 {
		t.Fatalf("expected -1 when streams2 full, got %d", ind)
	}
	s.streams2[3].active = false
	if ind := s.getFreeNetStruct2Ind(); ind != 3 {
		t.Fatalf("expected 3, got %d", ind)
	}
	s.streams2[3].addr = addrB
	if ind := s.struct2IndByAddr(addrB); ind != 3 || s.struct2IndByAddr(addrA) != -1 {
		t.Fatalf("struct2IndByAddr mismatch")
	}

	// Update / maybeSendCode11
	s.reset()
	c0 = s.newStreamAt(0, -1, &Options{BufferSize: 64})
	c1 = s.newStreamAt(1, 1, &Options{BufferSize: 64})
	c1.pc = &mockPacketConn{}
	c1.field38 = 1
	c1.frame40 = 10
	frame = 311 // 10 + 300 < 311 -> closes c1
	s.Update()
	if s.streams[1] != nil {
		t.Fatalf("expected maybeSendCode11 to close stale stream")
	}

	// netCrypt / netCryptDst
	netCrypt(0x55, nil)
	data := []byte{1, 2, 3, 4}
	netCrypt(0x55, data)
	netCrypt(0x55, data)
	if !bytes.Equal(data, []byte{1, 2, 3, 4}) {
		t.Fatalf("netCrypt roundtrip failed: %x", data)
	}
	netCryptDst(0x55, nil, data)
	netCryptDst(0x55, data, nil)
	dst := make([]byte, 4)
	netCryptDst(0x55, data, dst)
	netCryptDst(0x55, dst, dst)
	if !bytes.Equal(dst, data) {
		t.Fatalf("netCryptDst roundtrip failed")
	}

	// recvRaw / recvRoot (error, extension, xor, packet drop)
	s.reset()
	c0 = s.newStreamAt(0, 0, &Options{BufferSize: 64})
	c0.setAddr(addrA)
	c0.xorKey = 0x5A
	s.Xor = true

	var extCalls int
	s.OnExtPacket = func(net.PacketConn, []byte, netip.AddrPort) { extCalls++ }

	// readFrom error
	var rb bytes.Buffer
	errPC := &mockPacketConn{
		readFn: func([]byte) (int, net.Addr, error) { return 0, nil, errors.New("boom") },
	}
	if n, _ := s.recvRoot(&rb, errPC); n != 0 {
		t.Fatalf("recvRoot error n=%d", n)
	}

	// extension packet
	extPC := &mockPacketConn{
		readFn: func(p []byte) (int, net.Addr, error) {
			return copy(p, []byte{0x3a, 0xf1, 9, 0}), net.UDPAddrFromAddrPort(addrA), nil
		},
	}
	if n, _ := s.recvRoot(&rb, extPC); n != 0 || extCalls != 1 {
		t.Fatalf("extension recvRoot n=%d extCalls=%d", n, extCalls)
	}

	// XOR decryption + packet drop
	plain := []byte{0, 1, 2, 3}
	enc := append([]byte(nil), plain...)
	netCrypt(c0.xorKey, enc)
	xorPC := &mockPacketConn{
		readFn: func(p []byte) (int, net.Addr, error) {
			return copy(p, enc), net.UDPAddrFromAddrPort(addrA), nil
		},
	}
	s.PacketDrop = 50
	s.PacketDropRand = func(int, int) int { return 10 } // < 50 -> dropped
	rb.Reset()
	if n, _ := s.recvRoot(&rb, xorPC); n != 0 {
		t.Fatalf("expected dropped packet, got n=%d", n)
	}
	s.PacketDropRand = func(int, int) int { return 75 } // >= 50 -> kept
	rb.Reset()
	if n, src := s.recvRoot(&rb, xorPC); n != len(plain) || src != addrA || !bytes.Equal(rb.Bytes(), plain) {
		t.Fatalf("xor recvRoot mismatch: n=%d src=%v data=%x", n, src, rb.Bytes())
	}

	// writeTo / SendSelfRaw with xorKey==0, xorKey!=0 && Xor==true, xorKey!=0 && Xor==false
	var written [][]byte
	c0.pc = &mockPacketConn{
		writeFn: func(p []byte, _ net.Addr) (int, error) {
			written = append(written, append([]byte(nil), p...))
			return len(p), nil
		},
	}
	if n := c0.SendSelfRaw([]byte{1, 2}); n != 2 {
		t.Fatalf("SendSelfRaw = %d", n)
	}
	if n, err := c0.writeTo(nil, addrA); n != 0 || err != nil {
		t.Fatalf("empty writeTo = %d, %v", n, err)
	}
	// Xor=true, xorKey=0x5A
	if n, err := c0.writeTo([]byte{0x10, 0x20}, addrA); n != 2 || err != nil {
		t.Fatalf("writeTo xor=true = %d, %v", n, err)
	}
	if !bytes.Equal(written[len(written)-1], []byte{0x10 ^ 0x5A, 0x20 ^ 0x5A}) {
		t.Fatalf("expected xor-encoded bytes, got %x", written[len(written)-1])
	}
	// Xor=false, xorKey=0x5A -> plain copy
	s.Xor = false
	if n, err := c0.writeTo([]byte{0x10, 0x20}, addrA); n != 2 || err != nil {
		t.Fatalf("writeTo xor=false = %d, %v", n, err)
	}
	if !bytes.Equal(written[len(written)-1], []byte{0x10, 0x20}) {
		t.Fatalf("expected plain bytes when Xor=false, got %x", written[len(written)-1])
	}
	// xorKey==0 -> raw write
	c0.xorKey = 0
	if n, err := c0.writeTo([]byte{0x30}, addrA); n != 1 || err != nil {
		t.Fatalf("writeTo xorKey=0 = %d, %v", n, err)
	}

	// processPong & ProcessStats
	s.reset()
	lisConn := s.newStreamAt(0, -1, &Options{BufferSize: 64})
	var statsSent [][]byte
	lisConn.pc = &mockPacketConn{
		writeFn: func(p []byte, _ net.Addr) (int, error) {
			statsSent = append(statsSent, append([]byte(nil), p...))
			return len(p), nil
		},
	}
	s.lis = Server{lisConn}

	out := make([]byte, 32)
	if n := s.processPong(out, []byte{0, 0, 0}, addrA); n != 0 {
		t.Fatalf("short processPong = %d", n)
	}
	pongPkt := make([]byte, 8)
	pongPkt[2] = byte(netmsg.MSG_SERVER_PONG)
	if n := s.processPong(out, pongPkt, addrA); n != 0 {
		t.Fatalf("unknown addr processPong = %d", n)
	}
	s.streams2[0] = stream2{active: true, addr: addrA, cur: 0}
	pongPkt[3] = 5 // mismatch cur
	if n := s.processPong(out, pongPkt, addrA); n != 0 {
		t.Fatalf("wrong cur processPong = %d", n)
	}
	// Feed 10 valid pongs (cur 0..9)
	now = 1000 * time.Millisecond
	for i := 0; i < 10; i++ {
		pongPkt[3] = byte(i)
		binary.LittleEndian.PutUint32(pongPkt[4:], uint32((now-50*time.Millisecond)/time.Millisecond))
		n := s.processPong(out, pongPkt, addrA)
		if i < 9 && n != 8 {
			t.Fatalf("processPong i=%d returned %d, want 8", i, n)
		}
		if i == 9 && n != 0 {
			t.Fatalf("processPong final returned %d, want 0", n)
		}
	}

	// ProcessStats: lost > MaxPacketLoss when cur >= 10
	s.streams2[0].lost = byte(s.MaxPacketLoss + 1)
	statsSent = nil
	s.ProcessStats(-1, -1)
	if len(statsSent) != 2 || statsSent[0][2] != byte(netmsg.MSG_SERVER_ERROR) || statsSent[1][2] != byte(netmsg.MSG_SERVER_JOIN_OK) {
		t.Fatalf("expected ErrHighPing + JoinOK for high loss, got %x", statsSent)
	}

	// ProcessStats: cur >= 10, normal loss, avg < min AND avg > max (test both)
	// Note: ProcessStats inner loop uses outer `i`, so place at index 10 to match post-loop `i=10`.
	s.reset()
	lisConn = s.newStreamAt(0, -1, &Options{BufferSize: 64})
	lisConn.pc = &mockPacketConn{
		writeFn: func(p []byte, _ net.Addr) (int, error) {
			statsSent = append(statsSent, append([]byte(nil), p...))
			return len(p), nil
		},
	}
	s.lis = Server{lisConn}
	s.streams2[10] = stream2{
		active:  true,
		addr:    addrA,
		cur:     10,
		samples: [10]time.Duration{-1, 50 * time.Millisecond, 50 * time.Millisecond, 50 * time.Millisecond, 50 * time.Millisecond, 50 * time.Millisecond, 50 * time.Millisecond, 50 * time.Millisecond, 50 * time.Millisecond, 50 * time.Millisecond},
	}
	statsSent = nil
	// min=100ms (> 50ms avg -> ErrLowPing) AND max=10ms (< 50ms avg -> ErrHighPing) + JoinOK
	s.ProcessStats(100*time.Millisecond, 10*time.Millisecond)
	if len(statsSent) != 3 ||
		statsSent[0][3] != byte(noxnet.ErrLowPing) ||
		statsSent[1][3] != byte(noxnet.ErrHighPing) ||
		statsSent[2][2] != byte(netmsg.MSG_SERVER_JOIN_OK) {
		t.Fatalf("unexpected ProcessStats outputs: %x", statsSent)
	}

	// ProcessStats: cur < 10 -> timeout <= 2s (no-op), > 2s with lost <= MaxPacketLoss (sendTime), > 2s with lost > MaxPacketLoss (sendCode19)
	s.streams2[1] = stream2{active: true, addr: addrB, cur: 0, ticks: now}
	statsSent = nil
	s.ProcessStats(-1, -1) // 0s <= 2s
	if len(statsSent) != 0 {
		t.Fatalf("expected no send before 2s")
	}
	now += 3 * time.Second
	s.ProcessStats(-1, -1) // lost=1 <= 3 -> cur++ and sendTime
	if len(statsSent) != 1 || statsSent[0][2] != byte(netmsg.MSG_SERVER_PING) || s.streams2[1].cur != 1 {
		t.Fatalf("expected sendTime ping, got %x cur=%d", statsSent, s.streams2[1].cur)
	}
	s.streams2[1].lost = byte(s.MaxPacketLoss)
	now += 3 * time.Second
	statsSent = nil
	s.ProcessStats(-1, -1) // lost becomes MaxPacketLoss+1 -> sendCode19(ErrHighPing)
	if len(statsSent) != 1 || statsSent[0][2] != byte(netmsg.MSG_SERVER_ERROR) || statsSent[0][3] != byte(noxnet.ErrHighPing) {
		t.Fatalf("expected ErrHighPing on exceeded loss, got %x", statsSent)
	}
}

func TestDifferentialCodecAndStreamOps(t *testing.T) {
	// decodeMessage / encodeMessage
	if decodeMessage([]byte{0, 0, 0}, &noxnet.MsgServerPass{}) {
		t.Fatalf("expected decodeMessage failure on truncated buffer")
	}
	passMsg := &noxnet.MsgServerPass{Pass: "secret"}
	encBuf := make([]byte, 64)
	n := encodeMessage(encBuf, passMsg)
	if n <= 2 {
		t.Fatalf("encodeMessage returned %d", n)
	}
	var decPass noxnet.MsgServerPass
	if !decodeMessage(encBuf[:n], &decPass) || decPass.Pass != "secret" {
		t.Fatalf("decodeMessage failed: %+v", decPass)
	}
	if encodeMessage(encBuf, nil) != 0 {
		t.Fatalf("encodeMessage(nil) should return 0")
	}
	mustPanic(t, func() {
		encodeMessage(make([]byte, 2), passMsg)
	})

	s := newTestStreams(t)
	var now time.Duration = 5 * time.Second
	s.Now = func() time.Duration { return now }
	s.Debug = true

	var received [][]byte
	var sent [][]byte
	pc := &mockPacketConn{
		writeFn: func(p []byte, _ net.Addr) (int, error) {
			sent = append(sent, append([]byte(nil), p...))
			return len(p), nil
		},
	}

	srv := s.newStreamAt(0, -1, &Options{
		BufferSize: 128,
		OnReceive: func(_ netlib.StreamID, buf []byte) int {
			received = append(received, append([]byte(nil), buf...))
			return len(buf)
		},
	})
	srv.pc = pc
	from1 := netip.MustParseAddrPort("127.0.0.1:25001")
	from2 := netip.MustParseAddrPort("127.0.0.1:25002")
	out := make([]byte, 128)

	// processStreamOp: short packet & unknown op
	if n := srv.processStreamOp([]byte{0}, out, from1); n != 0 {
		t.Fatalf("short packet = %d", n)
	}
	if n := srv.processStreamOp([]byte{0, 0, 0xFE}, out, from1); n != 0 {
		t.Fatalf("unknown op = %d", n)
	}

	// processStreamOp0: IsHost && IsFlag4 -> 0
	s.IsHost = func() bool { return true }
	s.IsFlag4 = func() bool { return true }
	if n := srv.processStreamOp([]byte{anyID, 0, byte(netmsg.MSG_SERVER_CONNECT)}, out, from1); n != 0 {
		t.Fatalf("flag4 op0 = %d", n)
	}
	s.IsHost = func() bool { return false }
	s.IsFlag4 = func() bool { return false }

	// processStreamOp0: max players reached
	s.GetMaxPlayers = func() int { return 1 }
	if n := srv.processStreamOp([]byte{anyID, 0, byte(netmsg.MSG_SERVER_CONNECT)}, out, from1); n != 3 || out[2] != byte(codeErr2) {
		t.Fatalf("max players op0 = %d %x", n, out[:3])
	}
	s.GetMaxPlayers = func() int { return 8 }

	// processStreamOp0: pid != -1
	if n := srv.processStreamOp([]byte{1, 0, byte(netmsg.MSG_SERVER_CONNECT)}, out, from1); n != 3 || out[2] != byte(codeErr2) {
		t.Fatalf("non -1 pid op0 = %d %x", n, out[:3])
	}

	// processStreamOp0: success with p1==0 (hdr[1]==p1 -> hdr[1]++) and Xor=true
	s.Xor = true
	s.KeyRand = func(int, int) int { return 0x42 }
	if n := srv.processStreamOp([]byte{anyID, 0, byte(netmsg.MSG_SERVER_CONNECT)}, out, from1); n != 0 {
		t.Fatalf("op0 success = %d", n)
	}
	c1 := s.streams[1]
	if c1 == nil || c1.xorKey != 0x42 || c1.data2hdr()[1] != 1 {
		t.Fatalf("unexpected c1 after op0: %+v", c1)
	}

	// processStreamOp0: duplicate address -> codeAlreadyJoined4
	if n := srv.processStreamOp([]byte{anyID, 0, byte(netmsg.MSG_SERVER_CONNECT)}, out, from1); n != 3 || out[2] != byte(codeAlreadyJoined4) {
		t.Fatalf("already joined op0 = %d %x", n, out[:3])
	}

	// processStreamOp0: success with Xor=false and p1!=0
	s.Xor = false
	if n := srv.processStreamOp([]byte{anyID, 5, byte(netmsg.MSG_SERVER_CONNECT)}, out, from2); n != 0 {
		t.Fatalf("op0 Xor=false = %d", n)
	}
	if s.streams[2] == nil || s.streams[2].xorKey != 0 {
		t.Fatalf("expected xorKey=0 when Xor=false")
	}

	// processStreamOp0: no free streams left -> codeErr2
	for i := 3; i < maxStructs; i++ {
		s.streams[i] = &Conn{g: s, ind: i}
	}
	s.GetMaxPlayers = func() int { return 200 }
	if n := srv.processStreamOp([]byte{anyID, 0, byte(netmsg.MSG_SERVER_CONNECT)}, out, netip.MustParseAddrPort("127.0.0.1:25099")); n != 3 || out[2] != byte(codeErr2) {
		t.Fatalf("no free slots op0 = %d %x", n, out[:3])
	}
	for i := 3; i < maxStructs; i++ {
		s.streams[i] = nil
	}
	s.GetMaxPlayers = func() int { return 8 }

	// MSG_SERVER_ACCEPT, codeErr2, code3, codeAlreadyJoined4, code5
	cli := s.newStreamAt(3, 0, &Options{BufferSize: 64})
	cli.pc = pc
	if n := cli.processStreamOp([]byte{0, 0, byte(netmsg.MSG_SERVER_ACCEPT), 1, 2}, out, from1); n != 0 {
		t.Fatalf("short accept = %d", n)
	}
	if n := cli.processStreamOp([]byte{0, 0, byte(netmsg.MSG_SERVER_ACCEPT), 4, 0, 0, 0, 0x77}, out, from1); n != 0 || cli.id != 4 || cli.xorKey != 0x77 || !s.Responded {
		t.Fatalf("accept failed: id=%d xor=%x resp=%v", cli.id, cli.xorKey, s.Responded)
	}
	cli.processStreamOp([]byte{0, 0, byte(codeErr2)}, out, from1)
	if cli.id != -18 {
		t.Fatalf("codeErr2 id=%d", cli.id)
	}
	cli.processStreamOp([]byte{0, 0, byte(code3)}, out, from1)
	if cli.id != -12 {
		t.Fatalf("code3 id=%d", cli.id)
	}
	cli.processStreamOp([]byte{0, 0, byte(codeAlreadyJoined4)}, out, from1)
	if cli.id != -13 {
		t.Fatalf("codeAlreadyJoined4 id=%d", cli.id)
	}
	if n := cli.processStreamOp([]byte{0, 0, byte(code5), 1, 2}, out, from1); n != 0 {
		t.Fatalf("short code5 = %d", n)
	}
	if n := cli.processStreamOp([]byte{0, 0, byte(code5), 0x11, 0x22, 0x33, 0x44}, out, from1); n != 7 || out[2] != byte(code7) {
		t.Fatalf("code5 = %d %x", n, out[:7])
	}

	// Op 6 (MSG_CLIENT_PING), Op 7 (code7), Op 8 (MSG_CLIENT_PONG), Op 9 (code9)
	// Op 6: nil ns2, short buf, ns.id == -1, ns.id != -1
	if n := srv.processStreamOp([]byte{99, 0, byte(netmsg.MSG_CLIENT_PING), 1, 2, 3, 4}, out, from1); n != 0 {
		t.Fatalf("op6 nil ns2 = %d", n)
	}
	if n := srv.processStreamOp([]byte{1, 0, byte(netmsg.MSG_CLIENT_PING), 1, 2}, out, from1); n != 0 {
		t.Fatalf("op6 short = %d", n)
	}
	if n := srv.processStreamOp([]byte{1, 0, byte(netmsg.MSG_CLIENT_PING), 10, 0, 0, 0}, out, from1); n != 7 || out[2] != byte(netmsg.MSG_CLIENT_PONG) {
		t.Fatalf("op6 srv = %d %x", n, out[:7])
	}
	cli.id = 3
	if n := cli.processStreamOp([]byte{1, 0, byte(netmsg.MSG_CLIENT_PING), 20, 0, 0, 0}, out, from1); n != 7 || out[0] != 3 {
		t.Fatalf("op6 cli = %d %x", n, out[:7])
	}

	// Op 7: nil ns2, ms==0, ms>=1, ns.id==-1 and ns.id!=-1
	if n := srv.processStreamOp([]byte{99, 0, byte(code7)}, out, from1); n != 0 {
		t.Fatalf("op7 nil ns2 = %d", n)
	}
	s.now = 100 * time.Millisecond
	c1.ticks24 = 100 * time.Millisecond // ms == 0 -> speed = -1
	received = nil
	srv.processStreamOp([]byte{1, 0, byte(code7)}, out, from1)
	if len(received) != 1 || int32(binary.LittleEndian.Uint32(received[0][1:])) != -1 {
		t.Fatalf("op7 ms=0 unexpected: %x", received)
	}
	s.now = 200 * time.Millisecond // ms == 100 -> speed = 2560
	cli.onReceive = srv.onReceive
	received = nil
	cli.processStreamOp([]byte{1, 0, byte(code7)}, out, from1)
	if len(received) != 1 || int32(binary.LittleEndian.Uint32(received[0][1:])) != 2560 {
		t.Fatalf("op7 ms=100 unexpected: %x", received)
	}

	// Op 8: nil ns2, mismatch, match (ns.id==-1 and ns.id!=-1)
	if n := srv.processStreamOp([]byte{99, 0, byte(netmsg.MSG_CLIENT_PONG), 0, 0, 0, 0}, out, from1); n != 0 {
		t.Fatalf("op8 nil = %d", n)
	}
	c1.SendCode6() // sets c1.ticks22 = s.now (200ms)
	pkt8 := []byte{1, 0, byte(netmsg.MSG_CLIENT_PONG), 0, 0, 0, 0}
	binary.LittleEndian.PutUint32(pkt8[3:], 999) // mismatch
	if n := srv.processStreamOp(pkt8, out, from1); n != 0 {
		t.Fatalf("op8 mismatch = %d", n)
	}
	binary.LittleEndian.PutUint32(pkt8[3:], 200)
	s.now = 250 * time.Millisecond
	if n := srv.processStreamOp(pkt8, out, from1); n != 7 || out[2] != byte(code9) {
		t.Fatalf("op8 srv = %d %x", n, out[:7])
	}
	if n := cli.processStreamOp(pkt8, out, from1); n != 7 || out[2] != byte(code9) {
		t.Fatalf("op8 cli = %d %x", n, out[:7])
	}

	// Op 9: short, dv==0, dv>=1000, 5 samples computing average field28
	if n := srv.processStreamOp([]byte{1, 0, byte(code9), 1, 2}, out, from1); n != 0 {
		t.Fatalf("op9 short = %d", n)
	}
	s.timing[1] = timingStruct{field4: 100}
	pkt9 := []byte{1, 0, byte(code9), 0, 0, 0, 0}
	binary.LittleEndian.PutUint32(pkt9[3:], 100) // dv=0 -> ignored
	srv.processStreamOp(pkt9, out, from1)
	binary.LittleEndian.PutUint32(pkt9[3:], 1200) // dv=1100 >= 1000 -> ignored
	srv.processStreamOp(pkt9, out, from1)
	for i := 0; i < 5; i++ {
		binary.LittleEndian.PutUint32(pkt9[3:], 120) // dv=20
		srv.processStreamOp(pkt9, out, from1)
	}
	if s.timing[1].field28 != 20 {
		t.Fatalf("op9 avg field28 = %d, want 20", s.timing[1].field28)
	}

	// MSG_SERVER_TRY_JOIN (processTryJoin)
	if n := srv.processStreamOp([]byte{0, 0, byte(netmsg.MSG_SERVER_TRY_JOIN)}, out, from1); n != 0 {
		t.Fatalf("bad tryJoin = %d", n)
	}
	tryJoinMsg := &noxnet.MsgServerTryJoin{PlayerName: "Hero"}
	tryJoinBuf := make([]byte, 2+1+tryJoinMsg.EncodeSize())
	tryJoinBuf[0] = 0
	tryJoinBuf[1] = 7
	n = encodeMessage(tryJoinBuf, tryJoinMsg)
	tryJoinBuf = tryJoinBuf[:n]

	var joinA4A bool
	var addFirst, addSecond bool
	var joinReply netmsg.Message
	srv.onJoin = func(_ *noxnet.MsgServerTryJoin, a4a bool, add func(ntype.Player) bool) netmsg.Message {
		joinA4A = a4a
		addFirst = add(testPlayer(0))  // maps to c1 (ind=1)
		addSecond = add(testPlayer(0)) // duplicate -> false
		return joinReply
	}
	srv.accepted = 10 // >= GetMaxPlayers()-1 => a4a=true
	joinReply = &noxnet.MsgJoinFailed{}
	if n := srv.processStreamOp(tryJoinBuf, out, from1); n <= 2 || !joinA4A || !addFirst || addSecond {
		t.Fatalf("tryJoin with reply failed: n=%d a4a=%v add1=%v add2=%v", n, joinA4A, addFirst, addSecond)
	}
	// onJoin returns nil, free streams2 slot -> ping packet
	srv.accepted = 0
	joinReply = nil
	if n := srv.processStreamOp(tryJoinBuf, out, from1); n != 8 || out[2] != byte(netmsg.MSG_SERVER_PING) {
		t.Fatalf("tryJoin ok ping = %d %x", n, out[:8])
	}
	// onJoin returns nil, no free streams2 slot -> MSG_SERVER_JOIN_OK
	for i := range s.streams2 {
		s.streams2[i].active = true
	}
	if n := srv.processStreamOp(tryJoinBuf, out, from1); n != 3 || out[2] != byte(netmsg.MSG_SERVER_JOIN_OK) {
		t.Fatalf("tryJoin full streams2 = %d %x", n, out[:3])
	}
	for i := range s.streams2 {
		s.streams2[i].active = false
	}

	// MSG_SERVER_PASSWORD (processCheckPass)
	if n := srv.processStreamOp([]byte{0, 0, byte(netmsg.MSG_SERVER_PASSWORD)}, out, from1); n != 0 {
		t.Fatalf("bad checkPass = %d", n)
	}
	passBuf := make([]byte, 64)
	passBuf = passBuf[:encodeMessage(passBuf, passMsg)]
	var passReply netmsg.Message = &noxnet.MsgJoinFailed{}
	srv.checkPass = func(*noxnet.MsgServerPass) netmsg.Message { return passReply }
	if n := srv.processStreamOp(passBuf, out, from1); n <= 2 {
		t.Fatalf("checkPass reject = %d", n)
	}
	passReply = nil
	if n := srv.processStreamOp(passBuf, out, from1); n != 8 || out[2] != byte(netmsg.MSG_SERVER_PING) {
		t.Fatalf("checkPass ok ping = %d", n)
	}
	for i := range s.streams2 {
		s.streams2[i].active = true
	}
	if n := srv.processStreamOp(passBuf, out, from1); n != 3 || out[2] != byte(netmsg.MSG_SERVER_JOIN_OK) {
		t.Fatalf("checkPass full streams2 = %d", n)
	}
	for i := range s.streams2 {
		s.streams2[i].active = false
	}

	// MSG_SERVER_PONG via processStreamOp
	if n := srv.processStreamOp([]byte{0, 0, byte(netmsg.MSG_SERVER_PONG)}, out, from1); n != 0 {
		t.Fatalf("short server pong = %d", n)
	}

	// MSG_ACCEPTED via processStreamOp
	if n := srv.processStreamOp([]byte{1, 0, byte(netmsg.MSG_ACCEPTED)}, out, from1); n != 0 {
		t.Fatalf("short accepted = %d", n)
	}
	if n := srv.processStreamOp([]byte{99, 0, byte(netmsg.MSG_ACCEPTED), 1}, out, from1); n != 0 {
		t.Fatalf("nil ns8 accepted = %d", n)
	}
	c1.seqRecv = 0
	received = nil
	srv.processStreamOp([]byte{1, 0, byte(netmsg.MSG_ACCEPTED), 3}, out, from1)
	if c1.seqRecv != 3 || len(received) != 1 || received[0][0] != byte(code38) {
		t.Fatalf("MSG_ACCEPTED seq=3 failed: seqRecv=%d received=%x", c1.seqRecv, received)
	}
	// Duplicate seq -> no callback
	received = nil
	srv.processStreamOp([]byte{1, 0, byte(netmsg.MSG_ACCEPTED), 3}, out, from1)
	if len(received) != 0 {
		t.Fatalf("duplicate MSG_ACCEPTED should not trigger callback")
	}

	// readXxx edge cases
	if srv.readXxx(nil, 0, nil) {
		t.Fatalf("readXxx nil should be false")
	}
	c2 := s.streams[2]
	c2.field38 = 1
	c2.seq39 = 5
	if srv.readXxx(c2, 4, []byte{0, 0, 0, 0, 32}) {
		t.Fatalf("readXxx seq39 > a3 should be false")
	}
	// len(buf) >= 4 && buf[4] == 32 -> transitions field38 to 2 and invokes onReceive
	srv.accepted = 1
	received = nil
	if !srv.readXxx(c2, 5, []byte{0, 0, 0, 0, 32, 99}) || c2.field38 != 2 || len(received) != 1 {
		t.Fatalf("readXxx accept transition failed: field38=%d received=%x", c2.field38, received)
	}
	// buf[4] != 32 -> returns true without transitioning
	c2.field38 = 1
	c2.seq39 = 5
	if !srv.readXxx(c2, 5, []byte{0, 0, 0, 0, 33}) || c2.field38 != 1 {
		t.Fatalf("readXxx non-32 failed")
	}
	// accepted > GetMaxPlayers()-1 -> calls SendServerClose
	srv.accepted = 10
	if !srv.readXxx(c2, 5, []byte{0, 0, 0, 0, 32}) || s.streams[2] != nil {
		t.Fatalf("readXxx overflow should close c2")
	}
	srv.accepted = 1

	// MSG_CLIENT_CLOSE (processClientClose)
	if n := srv.processStreamOp([]byte{99, 0, byte(netmsg.MSG_CLIENT_CLOSE)}, out, from1); n != 0 {
		t.Fatalf("client close nil = %d", n)
	}
	c1.field38 = 1
	if n := srv.processStreamOp([]byte{1, 0, byte(netmsg.MSG_CLIENT_CLOSE)}, out, from1); n != 0 || s.streams[1] == nil {
		t.Fatalf("client close field38==1 should be ignored")
	}
	c1.field38 = 2
	// c1 (ind=1) is in s.playerIDs from tryJoin above -> deletes it and decrements cntX
	cntBefore := s.cntX
	srv.processStreamOp([]byte{1, 0, byte(netmsg.MSG_CLIENT_CLOSE)}, out, from1)
	if s.streams[1] != nil || s.cntX != cntBefore-1 {
		t.Fatalf("client close did not remove player/stream")
	}
	// Close another stream not in playerIDs
	c4 := s.newStreamAt(4, 4, &Options{BufferSize: 64})
	c4.pc = pc
	c4.field38 = 2
	srv.processStreamOp([]byte{4, 0, byte(netmsg.MSG_CLIENT_CLOSE)}, out, from1)
	if s.streams[4] != nil {
		t.Fatalf("client close c4 failed")
	}

	// MSG_SERVER_CLOSE & SendClientClose
	if n := cli.processStreamOp([]byte{99, 0, byte(netmsg.MSG_SERVER_CLOSE)}, out, from1); n != 0 {
		t.Fatalf("server close nil ns7 = %d", n)
	}
	c5 := s.newStreamAt(5, 5, &Options{BufferSize: 64})
	c5.pc = &mockPacketConn{}
	received = nil
	cli.processStreamOp([]byte{5, 0, byte(netmsg.MSG_SERVER_CLOSE)}, out, from1)
	if len(received) != 1 || received[0][0] != byte(netmsg.MSG_SERVER_CLOSE_ACK) || s.streams[3] != nil {
		t.Fatalf("server close failed: received=%x slot3=%v", received, s.streams[3])
	}
	c5.SendClientClose()
	if s.streams[5] != nil {
		t.Fatalf("SendClientClose did not clear slot")
	}
}

func TestDifferentialRecvLoop(t *testing.T) {
	s := newTestStreams(t)
	s.Debug = true

	// Real loopback sockets for authentic canReadConn behavior
	srvPC, err := Listen(netip.MustParseAddrPort("127.0.0.1:0"))
	if err != nil {
		t.Fatalf("Listen srvPC: %v", err)
	}
	defer srvPC.Close()
	cliPC, err := Listen(netip.MustParseAddrPort("127.0.0.1:0"))
	if err != nil {
		t.Fatalf("Listen cliPC: %v", err)
	}
	defer cliPC.Close()

	srvAP := GetAddr(srvPC.LocalAddr())
	cliAP := GetAddr(cliPC.LocalAddr())

	var hookCalls [][]byte
	srv := s.newStreamAt(0, -1, &Options{
		BufferSize: 256,
		OnReceive: func(_ netlib.StreamID, buf []byte) int {
			hookCalls = append(hookCalls, append([]byte(nil), buf...))
			return len(buf)
		},
	})
	srv.pc = srvPC

	// Empty socket -> RecvLoop returns -1
	if n := srv.RecvLoop(false); n != -1 {
		t.Fatalf("empty RecvLoop(false) = %d, want -1", n)
	}
	if n := srv.RecvLoop(true); n != -1 {
		t.Fatalf("empty RecvLoop(true) = %d, want -1", n)
	}

	// Short packets (n <= 2): RecvJustOne, RecvCanRead looping over 2 short packets, then argp == 0
	_, _ = WriteTo(cliPC, []byte{1}, srvAP)
	if n := srv.recvLoop(RecvCanRead | RecvJustOne); n != 1 {
		t.Fatalf("short RecvJustOne = %d", n)
	}
	_, _ = WriteTo(cliPC, []byte{1}, srvAP)
	_, _ = WriteTo(cliPC, []byte{1, 2}, srvAP)
	if n := srv.recvLoop(RecvCanRead); n != 2 {
		t.Fatalf("two short packets = %d", n)
	}

	// Close socket during OnExtPacket (which makes recvRoot return n=0 <= 2) so 2nd canReadConn returns error!
	tmpPC, err := Listen(netip.MustParseAddrPort("127.0.0.1:0"))
	if err != nil {
		t.Fatalf("Listen tmpPC: %v", err)
	}
	srv.pc = tmpPC
	s.OnExtPacket = func(pc net.PacketConn, _ []byte, _ netip.AddrPort) {
		_ = pc.Close()
	}
	_, _ = WriteTo(cliPC, []byte{0x3a, 0xf1, 1, 0}, GetAddr(tmpPC.LocalAddr()))
	if n := srv.recvLoop(RecvCanRead); n != -1 {
		t.Fatalf("expected -1 when 2nd canReadConn fails after n<=2, got %d", n)
	}
	s.OnExtPacket = func(net.PacketConn, []byte, netip.AddrPort) {}
	srv.pc = srvPC

	// MSG_SERVER_DISCOVER: OnDiscover returning >0 (writes reply) and 0 (no reply)
	s.OnDiscover = func(_, dst []byte) int {
		dst[0], dst[1], dst[2] = 0, 0, byte(netmsg.MSG_SERVER_INFO)
		return 3
	}
	_, _ = WriteTo(cliPC, []byte{0, 0, byte(netmsg.MSG_SERVER_DISCOVER)}, srvAP)
	if n := srv.recvLoop(RecvCanRead | RecvJustOne); n != 3 {
		t.Fatalf("discover reply n = %d", n)
	}
	replyBuf := make([]byte, 16)
	if n, _, err := readFrom(false, s.Log, cliPC, replyBuf); err != nil || n != 3 || replyBuf[2] != byte(netmsg.MSG_SERVER_INFO) {
		t.Fatalf("discover client recv = %d %v %x", n, err, replyBuf[:n])
	}
	s.OnDiscover = func(_, _ []byte) int { return 0 }
	_, _ = WriteTo(cliPC, []byte{0, 0, byte(netmsg.MSG_SERVER_DISCOVER)}, srvAP)
	if n := srv.recvLoop(RecvCanRead | RecvJustOne); n != 0 {
		t.Fatalf("discover silent n = %d", n)
	}

	// op in [MSG_SERVER_TRY_JOIN..MSG_SERVER_JOIN_OK]: sets inJoin=true, calls processStreamOp (n>0 and n==0)
	srv.checkPass = func(*noxnet.MsgServerPass) netmsg.Message { return &noxnet.MsgJoinFailed{} }
	passPkt := make([]byte, 64)
	passPkt = passPkt[:encodeMessage(passPkt, &noxnet.MsgServerPass{Pass: "x"})]
	_, _ = WriteTo(cliPC, passPkt, srvAP)
	_, _ = WriteTo(cliPC, []byte{0, 0, byte(netmsg.MSG_SERVER_TRY_JOIN)}, srvAP) // invalid decode -> n=0
	if n := srv.recvLoop(RecvCanRead); n != 0 {
		t.Fatalf("join range recvLoop = %d", n)
	}
	_, _, _ = readFrom(false, s.Log, cliPC, replyBuf) // drain MsgJoinFailed reply

	// Trigger !inJoin branch: Packet 1 has a0=5 (unknown conn) -> sets inJoin=false;
	// Packet 2 has a0=anyID (0xff) -> hits `if !inJoin { goto continueX }`!
	_, _ = WriteTo(cliPC, []byte{5, 0, byte(netmsg.MSG_KEEP_ALIVE)}, srvAP)
	_, _ = WriteTo(cliPC, []byte{anyID, 0, byte(netmsg.MSG_SERVER_CONNECT)}, srvAP)
	if n := srv.recvLoop(RecvCanRead); n != 3 {
		t.Fatalf("!inJoin sequence = %d", n)
	}

	// a0 == anyID with inJoin == true:
	// 1) op == 0 returning n > 0 (e.g. max players=0 -> codeErr2 reply)
	s.GetMaxPlayers = func() int { return 0 }
	_, _ = WriteTo(cliPC, []byte{anyID, 0, byte(netmsg.MSG_SERVER_CONNECT)}, srvAP)
	if n := srv.recvLoop(RecvCanRead | RecvJustOne); n != 3 {
		t.Fatalf("anyID op0 error reply = %d", n)
	}
	_, _, _ = readFrom(false, s.Log, cliPC, replyBuf) // drain codeErr2
	// 2) op == 0 returning n == 0 (accepted -> creates client stream 1)
	s.GetMaxPlayers = func() int { return 8 }
	s.Xor = false
	_, _ = WriteTo(cliPC, []byte{anyID, 0, byte(netmsg.MSG_SERVER_CONNECT)}, srvAP)
	if n := srv.recvLoop(RecvCanRead | RecvJustOne); n != 0 {
		t.Fatalf("anyID op0 accept = %d", n)
	}
	_, _, _ = readFrom(false, s.Log, cliPC, replyBuf) // drain MSG_SERVER_ACCEPT
	c1 := s.streams[1]
	if c1 == nil || c1.addr != cliAP {
		t.Fatalf("expected c1 stream registered for cliAP")
	}
	// 3) a0 == anyID with op != 0 and op >= MSG_CLIENT_ACCEPT (dst == streams[127] == nil -> skips hook)
	hookCalls = nil
	_, _ = WriteTo(cliPC, []byte{anyID, 0, byte(netmsg.MSG_KEEP_ALIVE)}, srvAP)
	if n := srv.recvLoop(RecvCanRead | RecvJustOne); n != 3 || len(hookCalls) != 0 {
		t.Fatalf("anyID op>=MSG_CLIENT_ACCEPT dst=nil: n=%d hooks=%d", n, len(hookCalls))
	}

	// Unreliable packet (a0 & reliableFlag == 0) for registered c1:
	// 1) seq != dst.seqRecv with readXxx returning true (v20 = false -> goto continueX after code38 hook)
	c1.field38 = 1
	c1.seq39 = 0
	c1.seqRecv = -1
	hookCalls = nil
	_, _ = WriteTo(cliPC, []byte{1, 0, byte(netmsg.MSG_KEEP_ALIVE), 0, 32}, srvAP)
	if n := srv.recvLoop(RecvCanRead | RecvJustOne); n != 5 || c1.field38 != 2 || len(hookCalls) != 2 {
		t.Fatalf("unreliable readXxx=true failed: n=%d field38=%d hooks=%d", n, c1.field38, len(hookCalls))
	}
	// 2) seq != dst.seqRecv with readXxx returning false (v20 = true -> calls code38 + payload hook)
	hookCalls = nil
	_, _ = WriteTo(cliPC, []byte{1, 1, byte(netmsg.MSG_KEEP_ALIVE), 0xAB}, srvAP)
	if n := srv.recvLoop(RecvCanRead | RecvJustOne); n != 4 || len(hookCalls) != 2 {
		t.Fatalf("unreliable readXxx=false failed: n=%d hooks=%d", n, len(hookCalls))
	}
	// 3) seq == dst.seqRecv with RecvNoHooks
	hookCalls = nil
	_, _ = WriteTo(cliPC, []byte{1, 1, byte(netmsg.MSG_KEEP_ALIVE), 0xCD}, srvAP)
	if n := srv.recvLoop(RecvCanRead | RecvJustOne | RecvNoHooks); n != 4 || len(hookCalls) != 0 {
		t.Fatalf("unreliable RecvNoHooks failed: n=%d hooks=%d", n, len(hookCalls))
	}

	// Reliable packet (a0 & reliableFlag != 0 && a0 != anyID) for registered c1:
	c1.data2hdr()[1] = 10
	// 1) hdr2[1] != seq -> goto continueX
	hookCalls = nil
	_, _ = WriteTo(cliPC, []byte{1 | reliableFlag, 9, byte(netmsg.MSG_KEEP_ALIVE)}, srvAP)
	if n := srv.recvLoop(RecvCanRead | RecvJustOne); n != 3 || len(hookCalls) != 0 {
		t.Fatalf("reliable wrong seq failed: n=%d hooks=%d", n, len(hookCalls))
	}
	// 2) hdr2[1] == seq with readXxx returning true -> increments hdr2[1], goto continueX
	c1.field38 = 1
	c1.seq39 = 10
	hookCalls = nil
	_, _ = WriteTo(cliPC, []byte{1 | reliableFlag, 10, byte(netmsg.MSG_KEEP_ALIVE), 0, 32}, srvAP)
	if n := srv.recvLoop(RecvCanRead | RecvJustOne); n != 5 || c1.data2hdr()[1] != 11 || c1.field38 != 2 {
		t.Fatalf("reliable readXxx=true failed: n=%d hdr1=%d field38=%d", n, c1.data2hdr()[1], c1.field38)
	}
	// 3) hdr2[1] == seq with readXxx returning false -> increments hdr2[1], dispatches payload hook
	hookCalls = nil
	_, _ = WriteTo(cliPC, []byte{1 | reliableFlag, 11, byte(netmsg.MSG_KEEP_ALIVE), 0xEF}, srvAP)
	if n := srv.recvLoop(RecvCanRead | RecvJustOne); n != 4 || c1.data2hdr()[1] != 12 || len(hookCalls) != 1 {
		t.Fatalf("reliable readXxx=false failed: n=%d hdr1=%d hooks=%d", n, c1.data2hdr()[1], len(hookCalls))
	}

	// continueX: 2nd canReadConn returns error (close socket inside OnReceive) -> returns -1
	tmpPC2, err := Listen(netip.MustParseAddrPort("127.0.0.1:0"))
	if err != nil {
		t.Fatalf("Listen tmpPC2: %v", err)
	}
	srv.pc = tmpPC2
	origOnRecv := srv.onReceive
	srv.onReceive = func(_ netlib.StreamID, _ []byte) int {
		_ = tmpPC2.Close()
		return 0
	}
	_, _ = WriteTo(cliPC, []byte{1, 1, byte(netmsg.MSG_KEEP_ALIVE)}, GetAddr(tmpPC2.LocalAddr()))
	if n := srv.recvLoop(RecvCanRead); n != -1 {
		t.Fatalf("expected -1 on 2nd canReadConn error at continueX, got %d", n)
	}
	srv.onReceive = origOnRecv
	srv.pc = srvPC

	// Non-RecvCanRead path (flag == 0) returns immediately after 1 packet
	_, _ = WriteTo(cliPC, []byte{1, 1, byte(netmsg.MSG_KEEP_ALIVE)}, srvAP)
	if n := srv.recvLoop(0); n != 3 {
		t.Fatalf("recvLoop(0) = %d, want 3", n)
	}
}
