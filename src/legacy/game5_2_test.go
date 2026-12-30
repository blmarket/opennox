package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME5_2.c. The expected values are those of the original C code.

func TestNullsubs(t *testing.T) {
	ctest_nullsub_10(1)
	require.Equal(t, int32(0), ctest_nullsub_8(1, 2))
	ctest_nullsub_28(1)
	ctest_nullsub_30(1)
	ctest_nullsub_29()
	ctest_nullsub_35(1, 2)
	ctest_nullsub_24(1)
	ctest_nullsub_31(1)
	ctest_nullsub_9(1)
}

func TestProtectionStringCRC(t *testing.T) {
	var res []int32
	m := newCmem(t, 64)
	r := newTestRand(1)
	for i := range m {
		m[i] = byte(r.Uint32())
	}
	for n := uint32(0); n <= 64; n++ {
		res = append(res, ctest_nox_xxx_protectionStringCRC_56FAC0(m.ptr(0), n))
	}
	require.Equal(t, "a00a237781cbccd4e70b15cb01878a52f95c2bbc", hashResults(res))
}

func TestSub56FCB0(t *testing.T) {
	var res []int32
	for a1 := int32(-70); a1 <= 70; a1++ {
		res = append(res, ctest_sub_56FCB0(a1, 0), ctest_sub_56FCB0(a1, -1))
	}
	res = append(res, ctest_sub_56FCB0(-1<<31, 1), ctest_sub_56FCB0(1<<31-1, 1))
	require.Equal(t, "79161923e7d73d30ef2f67b82c1489cca85ea832", hashResults(res))
}

func TestNetCode(t *testing.T) {
	require.Equal(t, uint32(0), ctest_nox_xxx_netGetUnitCodeCli_578B00(nil))
	d := newCmem(t, ctestDrawableSize)
	for _, c := range []struct{ code, flags, exp uint32 }{
		{0, 0, 0}, {0x1234, 0, 0x1234}, {0x7FFF, 0, 0x7FFF}, {0x8000, 0, 0}, {0xFFFFFFFF, 0x20400000, 0},
		{0x1234, 0x400000, 0x9234}, {0x1234, 0x20000000, 0x9234}, {0x1234, 0xDFBFFFFF, 0x1234},
	} {
		d.set32(128, c.code)
		d.set32(112, c.flags)
		require.Equal(t, c.exp, ctest_nox_xxx_netGetUnitCodeCli_578B00((*client.Drawable)(intPtr(d.addr(0)))), "%x %x", c.code, c.flags)
	}
	for _, v := range []int16{0, 1, 0x7FFF, -1, -0x8000, -2} {
		require.Equal(t, int32(v)&0x7FFF, ctest_nox_xxx_netClearHighBit_578B30(v))
	}
	for _, v := range []uint32{0, 0x7FFF, 0x8000, 0xFFFF, 0x10000, 0x18000, 0xFFFFFFFF} {
		require.Equal(t, (v>>15)&1, ctest_nox_xxx_netTestHighBit_578B70(v))
	}
}

func TestNextLinks(t *testing.T) {
	m := newCmem(t, 488)
	m.set32(484, 0x1234)
	m.set32(88, 0x5678)
	require.Equal(t, int32(0), ctest_nox_xxx_waypointNext_579870(nil))
	require.Equal(t, int32(0), ctest_sub_5798A0(nil))
	require.Equal(t, int32(0), ctest_nox_server_getNextMapGroup_57C090(0))
	require.Equal(t, int32(0x1234), ctest_nox_xxx_waypointNext_579870((*server.Waypoint)(intPtr(m.addr(0)))))
	require.Equal(t, int32(0x1234), ctest_sub_5798A0((*server.Waypoint)(intPtr(m.addr(0)))))
	require.Equal(t, int32(0x5678), ctest_nox_server_getNextMapGroup_57C090(m.addr(0)))
}

func TestSub579EE0(t *testing.T) {
	m := newCmem(t, 480)
	m.set8(477, 0x5A)
	for a2 := 0; a2 < 256; a2++ {
		require.Equal(t, int32(bool2int(uint8(a2)&0x5A != 0)), ctest_sub_579EE0((*nox_waypoint_t)(m.ptr(0)), uint8(a2)))
	}
}

func TestSub57B920(t *testing.T) {
	m := newCmem(t, 0x800)
	for i := range m {
		m[i] = 0xAB
	}
	require.Equal(t, int32(0), ctest_sub_57B920(m.ptr(0)))
	for i := 0; i < 0x7F8; i++ {
		require.Zero(t, m[i])
	}
	for i := 0x7F8; i < 0x800; i++ {
		require.Equal(t, byte(0xAB), m[i])
	}
}

func TestCliGenerateAlias(t *testing.T) {
	var res []int8
	m := newCmem(t, 8*256)
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		// The table of aliases: (a2, a3, time).
		for i := 0; i < 256; i++ {
			m.set16(8*i, uint16(r.IntN(4)))
			m.set16(8*i+2, uint16(r.IntN(4)))
			m.set32(8*i+4, uint32(r.IntN(1000)+int(seed%3)*1000))
		}
		a2 := int32(r.IntN(4))
		switch seed % 5 {
		case 1:
			a2 |= 0xFF
		case 2:
			a2 |= int32(r.IntN(256))
		case 3:
			a2 |= 0x10000
		}
		res = append(res, ctest_nox_xxx_cliGenerateAlias_57B9A0((*aliasEntGame52)(intPtr(m.addr(0))), a2, int32(r.IntN(4)), uint32(r.IntN(3)*1000)))
	}
	require.Equal(t, "acb6292447d308b488407174effd5bf019380653", hashResults(res))

	// No room.
	for i := 0; i < 256; i++ {
		m.set32(8*i, 0xFFFFFFFF)
		m.set32(8*i+4, 100)
	}
	require.Equal(t, int8(-1), ctest_nox_xxx_cliGenerateAlias_57B9A0((*aliasEntGame52)(intPtr(m.addr(0))), 7, 0, 50))
	require.Equal(t, int8(-1), ctest_nox_xxx_cliGenerateAlias_57B9A0((*aliasEntGame52)(intPtr(m.addr(0))), 0xFF, 0, 50))
}

func TestSub57BA10(t *testing.T) {
	m := newCmem(t, 8)
	require.Equal(t, m.addr(0), ctest_sub_57BA10(m.addr(0), -2, 0x1234, -5))
	require.Equal(t, []uint32{0x1234FFFE, 0xFFFFFFFB}, []uint32{m.u32(0), m.u32(4)})
}
