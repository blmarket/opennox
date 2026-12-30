package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions that create protections (at random places), set rates of important
// messages, and set decay times of objects, with a server for the frame, rates and random numbers.
// The expected values are those of the original C code.

// testServer is the server of GetServer for the tests.
type testServer struct {
	Server
	s *server.Server
}

func (s *testServer) S() *server.Server { return s.s }

// newTestServer makes a server (with no strings) for GetServer, until the end of the test. (The
// servers are never freed, so a test makes one, and resets it with resetTestServer.)
func newTestServer(t testing.TB) *server.Server {
	// The global decay list contains pointers into the current server’s object pool.
	cvar(ctestvar_dword_5d4594_2386576()).restored(t).set32(0, 0)
	initHandles()
	s := server.New(nil, nil, strman.New())
	old := GetServer
	GetServer = func() Server { return &testServer{s: s} }
	t.Cleanup(func() { GetServer = old })
	return s
}

// resetTestServer resets the frame, the rate and the random numbers of the server, as new.
func resetTestServer(s *server.Server) {
	s.SetFrame(0)
	s.SetTickRate(0)
	s.Rand.Logic.Reset(0)
	s.Rand.Other.Reset(0)
}

func TestProtectionsCreate(t *testing.T) {
	head := cvar(ctestvar_dword_5d4594_2516344()).restored(t)
	tail := cvar(ctestvar_dword_5d4594_2516352()).restored(t)
	sum := cvar(ctestvar_dword_5d4594_2516328()).restored(t)
	key := cvar(ctestvar_dword_5d4594_2516348()).restored(t)
	next := cvar(ctestvar_dword_5d4594_2516356()).restored(t)
	cnt := cmemmap(0x587000, 311204, 2).restored(t)
	var res []any
	s := newTestServer(t)
	for seed := uint64(0); seed < 60; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		head.set32(0, 0)
		tail.set32(0, 0)
		cnt.set16(0, 0)
		sum.set32(0, r.Uint32())
		key.set32(0, []uint32{0, 0x5A5A, r.Uint32()}[r.IntN(3)])
		next.set32(0, uint32(r.IntN(100)))
		for k := 0; k < 1+r.IntN(6); k++ {
			switch r.IntN(3) {
			case 0:
				res = append(res, ctest_nox_xxx_protectionCreateInt_56F400(int32(r.IntN(1000))))
			case 1:
				res = append(res, ctest_sub_56F250())
			case 2:
				res = append(res, ctest_nox_xxx_protectionCreateStructForInt_56F280(int32(r.IntN(1000)), int32(r.IntN(1000))))
			}
		}
		var ps []uint32
		for p := head.u32(0); p != 0; p = cmemAt(unsafe.Pointer(uintptr(p)), 16).u32(8) {
			ps = append(ps, p)
		}
		idx := func(p uint32) int {
			for i, v := range ps {
				if v == p {
					return i
				}
			}
			return -1
		}
		for _, p := range ps {
			m := cmemAt(unsafe.Pointer(uintptr(p)), 16)
			res = append(res, m.u32(0), m.u32(4), idx(m.u32(12)))
		}
		res = append(res, idx(tail.u32(0)), sum.u32(0), next.u32(0), cnt.u16(0))
		for _, p := range ps {
			ctestFree(unsafe.Pointer(uintptr(p)))
		}
	}
	require.Equal(t, "2a840d3f05127562db6ad1fa7bf346539baa2907", hashResults(res...))
}

func TestImportantRates(t *testing.T) {
	rates := cmemmap(0x5D4594, 1565124, 384).restored(t)
	cls := cmemmap(0x5D4594, 1565508, 4).restored(t)
	acks := cmemmap(0x5D4594, 1565524, 0x40).restored(t)
	head := cvar(ctestvar_dword_5d4594_1565512()).restored(t)
	tail := cvar(ctestvar_dword_5d4594_1565516()).restored(t)
	rate := cmemmap(0x587000, 4728, 4).restored(t)
	flag := cvar(ctestvar_dword_5d4594_2650652()).restored(t)
	var res []any
	s := newTestServer(t)
	for seed := uint64(0); seed < 40; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetTickRate(uint32([]int{0, 1, 30, 31, 60}[r.IntN(5)]))
		rate.set32(0, uint32(1+r.IntN(4)))
		flag.set32(0, uint32(r.IntN(3)))
		for i := range rates {
			rates[i] = uint8(r.Uint32())
		}
		for k := 0; k < 4; k++ {
			a1 := r.IntN(32)
			rates.set8(12*a1+1, uint8(r.IntN(5)))
			res = append(res, ctest_sub_4E4E50(int32(a1)))
		}
		res = append(res, rates.clone())

		var h unsafe.Pointer
		if r.IntN(2) == 0 {
			h = newTestClass(t, 8, 2)
		}
		cls.set32(0, uint32(uintptr(h)))
		for i := range acks {
			acks[i] = 0xEE
		}
		head.set32(0, 0xEE)
		tail.set32(0, 0xEE)
		res = append(res, ctest_sub_4E4DE0(), rates.clone(), cls.u32(0), acks.clone(), head.u32(0), tail.u32(0))
		if h != nil {
			res = append(res, alloc.AsClass(h) == nil)
		}
	}
	require.Equal(t, "ce8533d32c3bec0dd7ab93a832adbdbb42ef5cdc", hashResults(res...))
}

func TestDecayTime(t *testing.T) {
	list := cvar(ctestvar_dword_5d4594_2386576()).restored(t)
	var res []any
	s := newTestServer(t)
	for seed := uint64(0); seed < 200; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame([]uint32{0, 10, 100, 0x7FFFFFF0, 0xFFFFFFF0}[r.IntN(5)])
		n := r.IntN(5)
		var objs testMems
		for i := 0; i < n+1; i++ {
			o := newObject(t)
			o.set32(16, []uint32{0, 0x10000, 0x400000, 0x1}[r.IntN(4)]&^0x400000)
			objs = append(objs, o)
		}
		// The first n in the list, by their times.
		tm := uint32(0)
		for i := 0; i < n; i++ {
			tm += uint32(r.IntN(30))
			if r.IntN(8) == 0 {
				tm = 0x80000000 + uint32(r.IntN(30))
			}
			objs[i].set32(136, tm)
			objs[i].set32(16, objs[i].u32(16)|0x400000)
		}
		h1, _ := linkList(objs[:n], 468, -1)
		list.set32(0, h1)
		o := objs[n]
		if n > 0 && r.IntN(3) == 0 {
			o = objs[r.IntN(n)]
		}
		ctest_nox_xxx_unitSetDecayTime_511660((*nox_object_t)(o.ptr(0)), int32(r.IntN(60)))
		res = append(res, listOrder(list.u32(0), objs, 468))
		for _, m := range objs {
			res = append(res, m.u32(16), m.u32(136))
		}
	}
	require.Equal(t, "c3ef833d15926546f0adf64fccd2a2ba56033e29", hashResults(res...))
}
