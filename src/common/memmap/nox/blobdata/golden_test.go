//go:build linux && 386

package blobdata

import (
	"testing"

	"github.com/opennox/opennox/v1/internal/difftest/golden"
)

// Compare the embedded images before Init relocates pointers to Go addresses.
func TestGoldenStaticMemory(t *testing.T) {
	golden.RequireData(t)
	for _, b := range []struct {
		addr, size int
		data       []byte
	}{
		{0x581450, 23472, data581450},
		{0x587000, 316820, data587000},
	} {
		if len(b.data) != b.size {
			t.Fatalf("static blob at %#x: got %d bytes, want %d", b.addr, len(b.data), b.size)
		}
		want := golden.StaticBytes(t, b.addr, b.size)
		for i, got := range b.data {
			addr := b.addr + i
			// normalWndBits defaults to 8 in OpenNox and 16 in this modified 1.2b build.
			if addr == 0x5b1350 && got == 8 && want[i] == 16 {
				t.Logf("%#x normalWndBits: OpenNox %d, Game.exe %d", addr, got, want[i])
				continue
			}
			if got != want[i] {
				t.Fatalf("static memory at %#x: OpenNox %#x, Game.exe %#x", addr, got, want[i])
			}
		}
	}
}
