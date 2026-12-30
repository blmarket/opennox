package legacy

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func net360Setup(t *testing.T) (*testNetList, func(float32, float32) (cmem, cmem)) {
	setGameFlags(t, 0)
	s := newTestServer(t)
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)
	id := 100
	return newTestNetList(t, s), func(x, y float32) (cmem, cmem) {
		pl := cmemAt(s.Players.NewRaw(id).C(), 4800)
		id++
		u, ud := newObject(t), newCmem(t, 2200)
		u.set32(8, 4)
		u.set32(56, math.Float32bits(x))
		u.set32(60, math.Float32bits(y))
		u.setPtr(748, ud)
		ud.setPtr(276, pl)
		pl.setPtr(2056, u)
		pl.set16(10, 100)
		pl.set16(12, 50)
		return u, pl
	}
}

func TestNet360Visibility(t *testing.T) {
	nl, add := net360Setup(t)
	p := newCmem(t, 8)
	require.Zero(t, g360Point((*float2)(p.ptr(0))))
	require.Empty(t, nl.take())
	_, pl := add(0, 0)
	_, observer := add(1000, 1000)
	_, other := add(2000, 2000)
	watch := newObject(t)
	observer.setPtr(3628, watch)
	observer.set8(3680, 2)
	other.setPtr(3628, watch)
	other.set8(3680, 4)
	pl.set8(3680, 1) // missing camera falls back to the player's unit
	for _, tc := range []struct {
		x, y    float32
		visible bool
	}{
		{-150, 0, false}, {150, 0, false}, {0, -100, false}, {0, 100, false},
		{-149.99, 99.99, true}, {149.99, -99.99, true}, {0, 0, true},
	} {
		p.set32(0, math.Float32bits(tc.x))
		p.set32(4, math.Float32bits(tc.y))
		require.Zero(t, g360Point((*float2)(p.ptr(0))))
		if !tc.visible {
			require.Empty(t, nl.take())
			continue
		}
		packet := []byte{254, byte(int(tc.x)), byte(int(tc.x) >> 8), byte(int(tc.y)), byte(int(tc.y) >> 8)}
		require.Equal(t, []any{0, 1, packet, 1, 1, packet}, nl.take())
	}
}

func TestNet360Packets(t *testing.T) {
	nl, add := net360Setup(t)
	u, _ := add(-3, 513)
	p := newCmem(t, 8)
	p.set32(0, math.Float32bits(-3.75))
	p.set32(4, math.Float32bits(513.5))
	expect := func(b ...byte) { t.Helper(); require.Equal(t, []any{0, 1, b}, nl.take()) }
	require.Zero(t, g360Point((*float2)(p.ptr(0))))
	expect(254, 253, 255, 1, 2)
	require.Zero(t, g360Pair(p.ptr(0)))
	expect(254, 13, 253, 255, 1, 2)
	require.Zero(t, g360Spark(p.ptr(0)))
	expect(147, 253, 255, 1, 2, 253)
	g360Break(p.ptr(0))
	expect(240, 25, 253, 255, 1, 2, 253)
	g360Trap(p.ptr(0))
	expect(161, 253, 255, 1, 2, 253)
	cvar(ctestvar_dword_587000_230092()).restored(t).set32(0, 0)
	dirs := cmemmap(0x587000, 192088, 8*256).restored(t)
	clear(dirs)
	dirs.set32(0, 1)
	dirs.set32(64*8+4, 1)
	u.set16(124, 64)
	u.set32(36, 0x1234)
	require.Zero(t, g360Shield(u.ptr(0), nil))
	expect(128, 52, 18, 7)
	p.set32(0, math.Float32bits(-10))
	p.set32(4, math.Float32bits(513))
	require.Zero(t, g360Shield(u.ptr(0), p.ptr(0)))
	expect(128, 52, 18, 5)

	// Both packets truncate coordinates. Only the spawn uses full signed
	// coordinates to decide which client sees the effect.
	add(65533, 513)
	box := newCmem(t, 16)
	box.set32(0, 0x12345678)
	box.set32(4, 0x9abcdef0)
	box.set32(8, 0xfffffffd)
	box.set32(12, 513)
	require.Zero(t, g360Vamp((*int4)(box.ptr(0))))
	require.Equal(t, []any{1, 1, []byte{17, 120, 86, 240, 222, 253, 255, 1, 2, 133, 255}}, nl.take())
	g360Spawn((*int4)(box.ptr(0)))
	expect(240, 16, 120, 86, 240, 222, 253, 255, 1, 2, 133, 255)
}

func TestNet360Special(t *testing.T) {
	nl, add := net360Setup(t)
	u, pl := add(0, 0)
	net := newTestNet(t)
	net.reset(t, newTestRand(360))
	net.mask.set32(0, 1)
	cmemmap(0x5D4594, 1556320, 4).restored(t).set32(0, 77)
	require.Equal(t, 1, g360Update((*nox_object_t)(u.ptr(0)), nil))
	u.set32(560, 0x80000001)
	require.Zero(t, g360Update((*nox_object_t)(u.ptr(0)), (*nox_object_t)(u.ptr(0))))
	pl.set8(2064, 32)
	require.Equal(t, 1, g360Update((*nox_object_t)(u.ptr(0)), (*nox_object_t)(u.ptr(0))))
	pl.set8(2064, 0)
	u.set32(36, 0x1234)
	u.set32(20, 0x20)
	u.set32(104, math.Float32bits(7))
	u.set32(108, math.Float32bits(8))
	u.set32(116, math.Float32bits(9))
	hp := newCmem(t, 8)
	hp.set16(0, 90)
	u.setPtr(556, hp)
	u.set32(560, 0x8fff0001)
	u.set32(564, 0xffffffff)
	require.Equal(t, 1, g360Update((*nox_object_t)(u.ptr(0)), (*nox_object_t)(u.ptr(0))))
	require.Equal(t, uint32(0x89300001), u.u32(560))
	require.Equal(t, uint32(0xffffffff), u.u32(564))
	require.Equal(t, []any{0, 1, []byte{159, 52, 18, 7, 8, 9}}, nl.take())
	require.NotEmpty(t, net.sent())
}
