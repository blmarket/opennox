package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"testing"
)

func TestServerMessageSize(t *testing.T) {
	for _, tc := range []struct {
		op, sub byte
		n       int
	}{
		{0x40, 0, 7}, {0x72, 0, 7}, {0x73, 0, 3}, {0x74, 0, 3}, {0x75, 0, 3}, {0x76, 0, 3}, {0x78, 0, 4}, {0x79, 0, 22}, {0x7b, 0, 3}, {0xa5, 0, 10}, {0xe0, 0, 3}, {0xe2, 0, 4}, {0xf0, 0, 2}, {0xf1, 0, 3},
		{0xee, 0, 52}, {0xee, 1, 52}, {0xee, 2, 52}, {0xee, 3, 52}, {0xee, 4, 2}, {0xee, 5, 2}, {0xee, 6, -1},
		{0xc9, 14, 2}, {0xc9, 15, 4}, {0xc9, 16, 4}, {0xc9, 17, 2}, {0xc9, 18, 2}, {0xc9, 21, 4}, {0xc9, 22, 4}, {0xc9, 23, 5}, {0xc9, 24, 4}, {0xc9, 25, 5}, {0xc9, 26, 4}, {0xc9, 28, 4}, {0xc9, 30, 4}, {0xc9, 0xff, -1}, {0xff, 0, -1},
	} {
		b := newCmem(t, 64)
		b[0], b[1] = tc.op, tc.sub
		if got := serverMessageSize(b); got != tc.n {
			t.Fatalf("%x: %d", b[:2], got)
		}
		for n := 0; n < tc.n; n++ {
			if got := ctest_nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(1, b.ptr(0), int32(n), nil, nil, nil); got != -1 {
				t.Fatalf("%x: truncated %d returned %d", b[:2], n, got)
			}
		}
	}
}
func TestPlayerAliasBoundary(t *testing.T) {
	var p server.Player
	p.PlayerUnit = &server.Object{}
	unit := p.PlayerUnit
	b := []byte{0xa5, 254, 1, 2, 3, 4, 5, 6, 7, 8}
	if !readPlayerAlias(&p, b) || p.NetData16[254] != (server.PlayerNetData{Field0: 0x201, Field2: 0x403, Frame4: 0x8070605}) {
		t.Fatal(p.NetData16[254])
	}
	b[1] = 255
	if readPlayerAlias(&p, b) || readPlayerAlias(&p, b[:9]) || p.PlayerUnit != unit {
		t.Fatal("alias overflow")
	}
}
