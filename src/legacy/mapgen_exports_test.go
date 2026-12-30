package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server/mapgen"
	"github.com/stretchr/testify/require"
)

// newTestDecors is a list of up to 4 map generation decors, at a1[0] of the settings a1.
func newTestDecors(t *testing.T, r interface{ IntN(int) int }) (a1 cmem, decors []cmem) {
	a1 = newCmem(t, 32)
	for i := range a1 {
		a1[i] = 0xEE
	}
	a1.set32(0, 0)
	for i := 0; i < r.IntN(5); i++ {
		d := newCmem(t, 224)
		d.set8(64, []uint8{0, 1, 2, 4, 8, 0x10, 0x20, 0x40, 0x3F, 0xFF, uint8(r.IntN(256))}[r.IntN(11)])
		d.set8(65, []uint8{0, 1, 2, 255}[r.IntN(4)])
		d.set8(66, 7)
		d.set32(72, []uint32{0, 1, 5, 0x80000000, 0xFFFFFFFF}[r.IntN(5)])
		if i == 0 {
			a1.setPtr(0, d)
		} else {
			decors[i-1].setPtr(220, d)
		}
		decors = append(decors, d)
	}
	return a1, decors
}

func TestMapgenCheckSettings(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		a1, decors := newTestDecors(t, r)
		mems := append(testMems{a1}, decors...)
		res = append(res, nox_xxx_mapgenCheckSettings_520AD0((*mapgen.DecorGroup)(a1.ptr(0))), mems.words())
	}
	require.Equal(t, "455c9dc1d9c2b546ea588dfe06a2cf714fa081db", hashResults(res...))
}

func TestMapGenDecorChkLimit(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		a1, decors := newTestDecors(t, r)
		for i := 1; i < 8; i++ {
			a1.set32(4*i, uint32(r.IntN(10)))
		}
		var d cmem
		if len(decors) > 0 && r.IntN(4) != 0 {
			d = decors[r.IntN(len(decors))]
		} else {
			d = newCmem(t, 224)
			d.set8(64, uint8(r.IntN(256)))
			d.set8(65, uint8(r.IntN(3)))
			d.set32(72, uint32(r.IntN(10)))
		}
		mems := append(testMems{a1, d}, decors...)
		alone := len(decors) == 1 && &decors[0][0] == &d[0]
		ret := nox_xxx_mapGenDecorChkLimit_524220((*mapgen.DecorGroup)(a1.ptr(0)), (*nox_mapgen_decor_t)(d.ptr(0)))
		if alone && d[65] == 0 && d[66] == 1 {
			// The last of its limit, alone in the list: the low byte of its address.
			require.Equal(t, int8(d.addr(0)), ret)
			ret = -128
		}
		res = append(res, ret, mems.words())
	}
	require.Equal(t, "f2c6038eb2d06d7cadcd312ff6c5fda4a423e0e0", hashResults(res...))
}

func TestMapgenRooms(t *testing.T) {
	require.Nil(t, sub_521720(nil))
	room, next := newCmem(t, 376), newCmem(t, 376)
	room.setPtr(56, next)
	require.Equal(t, (*nox_mapgen_room_t)(next.ptr(0)), sub_521720((*nox_mapgen_room_t)(room.ptr(0))))
	require.Nil(t, sub_521720((*nox_mapgen_room_t)(next.ptr(0))))

	var res []int32
	for seed := uint64(0); seed < 1000; seed++ {
		r := newTestRand(seed)
		room := newCmem(t, 376)
		var rooms []cmem
		for k := 0; k < 3; k++ {
			o := newCmem(t, 376)
			o.set32(0, uint32(k))
			rooms = append(rooms, o)
		}
		for i := 0; i < 32; i++ {
			if r.IntN(3) != 0 {
				room.setPtr(88+4*i, rooms[r.IntN(3)])
			}
		}
		a2 := r.IntN(4)
		cnt := r.IntN(9)
		if r.IntN(5) == 0 {
			cnt = r.IntN(32 - 8*a2 + 1)
		}
		room.set8(216+a2, uint8(cnt))
		res = append(res, sub_5218B0((*nox_mapgen_room_t)(room.ptr(0)), int32(a2)))
	}
	require.Equal(t, "4ac5ee5031880baae05ea03f734c398839706935", hashResults(res))
}
