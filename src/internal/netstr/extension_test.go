package netstr

import (
	"bytes"
	"net"
	"net/netip"
	"testing"
)

type extensionConn struct {
	net.PacketConn
	data []byte
	from netip.AddrPort
}

func (c extensionConn) ReadFrom(b []byte) (int, net.Addr, error) {
	return copy(b, c.data), net.UDPAddrFromAddrPort(c.from), nil
}

func TestRecvRawExtensionLength(t *testing.T) {
	pc := extensionConn{data: []byte{0x3a, 0xf1, 9, 0}, from: netip.MustParseAddrPort("127.0.0.1:18590")}
	var calls int
	s := Streams{OnExtPacket: func(_ net.PacketConn, b []byte, from netip.AddrPort) {
		calls++
		if !bytes.Equal(b, pc.data) || from != pc.from {
			t.Fatalf("extension %x from %s", b, from)
		}
	}}
	buf := bytes.Repeat([]byte{0xff}, 32)
	if n, _, err := s.recvRaw(pc, buf); n != 0 || err != nil || calls != 1 {
		t.Fatalf("extension n=%d err=%v calls=%d", n, err, calls)
	}
	// A one-byte read must not match the magic using stale bytes.
	pc.data = pc.data[:1]
	if n, _, err := s.recvRaw(pc, buf); n != 1 || err != nil || calls != 1 {
		t.Fatalf("ordinary datagram n=%d err=%v calls=%d", n, err, calls)
	}
}
