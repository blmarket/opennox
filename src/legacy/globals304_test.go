package legacy

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestSmallLegacyFiles304(t *testing.T) {
	s := newTestServer(t)
	cl := &client.Client{Server: s}
	oldGetClient := GetClient
	GetClient = func() Client {
		return &testClient253{c: cl}
	}
	defer func() { GetClient = oldGetClient }()
	oldConnected := Nox_client_isConnected
	Nox_client_isConnected = func() bool { return false }
	defer func() { Nox_client_isConnected = oldConnected }()

	h := sha1.New()

	buf, freeBuf := alloc.Calloc(1, 256)
	defer freeBuf()

	// Unknown opcodes
	for _, op := range []int32{0, 1, 255} {
		fmt.Fprintf(h, "%d:%d,", op, ctest_nox_xxx_netOnPacketRecvCli_48EA70_switch(0, op, buf, 16))
	}

	// Short packet checks (sz = 1 -> returns -1 for multi-byte opcodes)
	for _, op := range []int32{
		47, 48, 50, 51, 52, 53, 55, 56, 57, 59, 60, 61, 62,
		65, 66, 67, 68, 69, 71, 72, 73, 74, 75, 76, 77, 78,
		79, 80, 81, 82, 83, 84, 85, 90, 91, 92, 93, 94, 95,
		96, 97, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111,
		0xB2, 0xB3, 0xB4, 0xB5, 0xDA, 0xDB, 0xDC, 0xDD, 0xDE, 0xDF, 0xE0, 0xE1, 0xE5, 0xE6, 0xE7,
	} {
		fmt.Fprintf(h, "s%d:%d,", op, ctest_nox_xxx_netOnPacketRecvCli_48EA70_switch(0, op, buf, 1))
	}

	// Valid-length packets with zeroed payload (missing sprites return byte count cleanly)
	for _, tc := range []struct {
		op int32
		sz int32
	}{
		{55, 3},
		{56, 3},
		{57, 4},
		{68, 7},
		{94, 4},
		{95, 4},
		{101, 7},
		{107, 7},
		{0xB2, 4},
		{0xB3, 4},
		{0xB4, 4},
		{0xDA, 4},
	} {
		fmt.Fprintf(h, "v%d:%d,", tc.op, ctest_nox_xxx_netOnPacketRecvCli_48EA70_switch(0, tc.op, buf, tc.sz))
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "da19ddc0611bafaf4a682187aad722d9848f6fde"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
