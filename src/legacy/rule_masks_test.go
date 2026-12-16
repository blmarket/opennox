package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

func TestRuleMasks(t *testing.T) {
	a := server.Settings2{Field0: [24]byte{'a'}, Field52: 0x1234, Field54: 0x5678, Field56: 0x9a, Field57: 0xbc}
	require.EqualValues(t, 60, unsafe.Sizeof(a))
	resetRuleMasks(&a)
	raw := (*[58]byte)(unsafe.Pointer(&a))
	require.Equal(t, byte('a'), raw[0])
	for i, v := range raw[24:52] {
		require.EqualValues(t, 255, v, "offset %d", 24+i)
	}
	require.Equal(t, []byte{0x34, 0x12, 0x78, 0x56, 0x9a, 0xbc}, raw[52:])
	for i := range raw {
		b := a
		(*[58]byte)(unsafe.Pointer(&b))[i] ^= 1
		require.Equal(t, i < 24 || i >= 52, sameRuleMasks(&a, &b), "offset %d", i)
	}
}
