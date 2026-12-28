package netstr

import (
	"net"
	"net/netip"
	"testing"
)

func TestCanReadConn(t *testing.T) {
	srv, err := Listen(netip.AddrPortFrom(netip.AddrFrom4([4]byte{127, 0, 0, 1}), 0))
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer srv.Close()

	n, err := canReadConn(false, Log, srv)
	if err != nil {
		t.Fatalf("canReadConn empty: %v", err)
	}
	if n != 0 {
		t.Fatalf("expected 0 readable bytes on empty socket, got %d", n)
	}

	cli, err := net.DialUDP("udp4", nil, srv.LocalAddr().(*net.UDPAddr))
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer cli.Close()

	payload := []byte("opennox-netstr-fionread")
	if _, err := cli.Write(payload); err != nil {
		t.Fatalf("write: %v", err)
	}

	n, err = canReadConn(false, Log, srv)
	if err != nil {
		t.Fatalf("canReadConn after write: %v", err)
	}
	if n != len(payload) {
		t.Fatalf("expected %d readable bytes, got %d", len(payload), n)
	}
}
