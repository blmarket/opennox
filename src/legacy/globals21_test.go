package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions that free trade sessions (with their objects), remove units of the
// list of units, decay objects, and find monsters and game balls of the objects of the server.
// The expected values are those of the original C code.

// testDeleted are the objects of DelayedDelete of the test servers, in their order: as addresses,
// as the memory of the objects is freed after the tests (and the Go heap can take it).
var testDeleted []uintptr

func (s *testServer) DelayedDelete(obj *server.Object) {
	testDeleted = append(testDeleted, uintptr(unsafe.Pointer(obj)))
}

// serverObjs are objects of the class of objects of a test server.
type serverObjs struct {
	s    *server.Server
	objs []*server.Object
}

// newServerObjs makes a class of n objects for the server, until the end of the test.
func newServerObjs(t testing.TB, s *server.Server, n int) *serverObjs {
	require.True(t, s.Objs.Init(n))
	t.Cleanup(s.Objs.FreeObjects)
	return &serverObjs{s: s}
}

// add adds a new object of the type, as an address (0 for none).
func (o *serverObjs) add(typ string) uint32 {
	obj := o.s.NewObjectByTypeID(typ)
	if obj == nil {
		return 0
	}
	o.objs = append(o.objs, obj)
	return uint32(uintptr(unsafe.Pointer(obj)))
}

// addAt adds the object at the address (if any), made by the C code.
func (o *serverObjs) addAt(p *server.Object) {
	if p != nil {
		o.objs = append(o.objs, p)
	}
}

// mems are the objects as memory, for refs to them.
func (o *serverObjs) mems() testMems {
	var res testMems
	for _, obj := range o.objs {
		res = append(res, cmemAt(unsafe.Pointer(obj), ctestObjectSize))
	}
	return res
}

// dead are whether the objects are freed, and their types; it frees the others.
func (o *serverObjs) dead() []any {
	var res []any
	for _, obj := range o.objs {
		dead := *(*uint32)(unsafe.Pointer(obj)) == alloc.DeadWord
		res = append(res, dead)
		if !dead {
			res = append(res, obj.TypeInd)
			o.s.Objs.FreeObject(obj)
		}
	}
	o.objs = nil
	return res
}

// wordsRefs are the words of ms, with the pointers into refs as refs.
func wordsRefs(ms, refs testMems) []uint32 {
	var res []uint32
	for _, m := range ms {
		for off := 0; off+4 <= len(m); off += 4 {
			res = append(res, refs.ref(m.u32(off)))
		}
	}
	return res
}

func TestTradeSessionsFree(t *testing.T) {
	s := newTestServer(t)
	objs := newServerObjs(t, s, 80)
	sessionsCls := cvar(ctestvar_nox_alloc_tradeSession_2386492()).restored(t)
	itemsCls := cvar(ctestvar_nox_alloc_tradeItems_2386496()).restored(t)
	head := cvar(ctestvar_dword_5d4594_2386500()).restored(t)
	shops := cmemmap(0x5D4594, 2386364, 0x80+8).restored(t)
	var res []any
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		if r.IntN(4) == 0 {
			setTestTypes(t, s, "Sword")
		} else {
			setTestTypes(t, s, "Sword", "Gold")
		}
		sh := newTestClass(t, 64, 6)
		ih := newTestClass(t, 16, 40)
		sessionsCls.set32(0, uint32(uintptr(sh)))
		itemsCls.set32(0, uint32(uintptr(ih)))
		sessions := classObjects(sh, r.IntN(7), 64)
		var items testMems
		itemList := func(n int) uint32 {
			l := classObjects(ih, n, 16)
			for _, it := range l {
				it.set32(0, objs.add("Sword"))
				it.set32(4, uint32(r.IntN(100)))
			}
			items = append(items, l...)
			h, _ := linkList(l, 8, 12)
			return h
		}
		for _, se := range sessions {
			se.set32(4, uint32(r.IntN(100)))
			se.set32(16, uint32(r.IntN(2)))
			se.set32(20, itemList(r.IntN(3)))
			se.set32(32, itemList(r.IntN(3)))
			se.set32(36, itemList(r.IntN(2)))
			se.set32(48, objs.add("Sword"))
			se.set32(52, objs.add("Sword"))
		}
		h, _ := linkList(sessions, 56, 60)
		head.set32(0, h)
		for i := range shops {
			shops[i] = 0xEE
		}
		alive := s.Objs.Alive
		mems := append(append(testMems{}, sessions...), items...)
		switch op := r.IntN(4); {
		case op == 3:
			// The session (or none) of a player, freed.
			a1 := r.IntN(32)
			if len(sessions) > 0 && r.IntN(4) != 0 {
				shops.setPtr(4*a1, sessions[r.IntN(len(sessions))])
			} else {
				shops.set32(4*a1, 0)
			}
			ctest_sub_510E20(int32(a1))
			res = append(res, shops.clone())
		case op == 2:
			p := ctest_nox_xxx_createShopStruct_50E870()
			res = append(res, p == nil)
			if p != nil {
				se := cmemAt(p, 64)
				mems = append(mems, se)
				objs.addAt((*server.Object)(intPtr(int32(se.u32(48)))))
				objs.addAt((*server.Object)(intPtr(int32(se.u32(52)))))
			}
		case op == 0 || len(sessions) == 0:
			if r.IntN(4) == 0 {
				// (No class of sessions, so they stay.)
				sessionsCls.set32(0, 0)
			}
			res = append(res, ctest_sub_50E360(), shops.clone())
			sessionsCls.set32(0, uint32(uintptr(sh)))
		default:
			ctest_sub_510000((*server.TradeSession)(sessions[r.IntN(len(sessions))].ptr(0)))
		}
		refs := append(append(testMems{}, mems...), objs.mems()...)
		res = append(res, refs.ref(head.u32(0)), s.Objs.Alive-alive, wordsRefs(mems, refs))
		res = append(res, freeOrder(sh, sessions), freeOrder(ih, items), objs.dead())
	}
	require.Equal(t, "359c9ab286fc05f7bd64b371eb4b9de5ee578cb7", hashResults(res...))
}

func TestUnitsListRemove(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf")
	objs := newServerObjs(t, s, 16)
	list := cvar(ctestvar_dword_5d4594_1599540()).restored(t)
	var res []any
	for seed := uint64(0); seed < 200; seed++ {
		r := newTestRand(seed)
		fakes := testMems{newObject(t), newObject(t)}
		var nodes testMems
		for i := 0; i < r.IntN(5); i++ {
			n := newOwned(12)
			if r.IntN(6) != 0 {
				n.set32(0, objs.add("Wolf"))
			}
			nodes = append(nodes, n)
		}
		h, _ := linkList(nodes, 4, 8)
		list.set32(0, h)
		for _, obj := range objs.mems() {
			for _, off := range []int{444, 448} {
				if k := r.IntN(3); k < 2 {
					obj.setPtr(off, fakes[k])
				} else {
					obj.set32(off, 0)
				}
			}
		}
		for _, f := range fakes {
			f.set32(444, 0xEE)
			f.set32(448, 0xEE)
		}
		var a1 int32
		switch k := r.IntN(6); {
		case k < len(nodes):
			a1 = int32(nodes[k].u32(0))
		case k == 5:
			a1 = fakes[0].addr(0)
		}
		alive := s.Objs.Alive
		refs := append(append(testMems{}, fakes...), objs.mems()...)
		res = append(res, ctest_sub_504A10((*server.Object)(intPtr(a1))), s.Objs.Alive-alive)
		res = append(res, listOrder(list.u32(0), nodes, 4))
		var live testMems
		for p := list.u32(0); p != 0; p = live[len(live)-1].u32(4) {
			n := cmemAt(unsafe.Pointer(uintptr(p)), 12)
			live = append(live, n)
			res = append(res, refs.ref(n.u32(0)), nodes.ref(n.u32(8)))
		}
		res = append(res, wordsRefs(fakes, refs), objs.dead())
		for _, n := range live {
			ctestFree(n.ptr(0))
		}
	}
	require.Equal(t, "32bf0bfa0f5d59c0fa6f45e1dadaa97383c2535b", hashResults(res...))
}

func TestDecaysUpdate(t *testing.T) {
	s := newTestServer(t)
	head := cvar(ctestvar_dword_5d4594_2386576()).restored(t)
	var res []any
	for seed := uint64(0); seed < 200; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(uint32(r.IntN(10)))
		var objs testMems
		for i := 0; i < r.IntN(6); i++ {
			obj := newObject(t)
			obj.set32(16, []uint32{0x400000, 0x400000, 0x400010, 0}[r.IntN(4)])
			obj.set32(20, uint32(r.IntN(4))<<6|0x100)
			obj.set32(136, uint32(r.IntN(14)))
			obj.set32(492, uint32(r.IntN(3)/2))
			objs = append(objs, obj)
		}
		h, _ := linkList(objs, 468, -1)
		head.set32(0, h)
		testDeleted = nil
		ctest_nox_xxx_decay_511750()
		res = append(res, objs.ref(head.u32(0)))
		for _, obj := range objs {
			res = append(res, obj.u32(16), obj.u32(20), objs.ref(obj.u32(468)))
		}
		for _, p := range testDeleted {
			res = append(res, objs.ref(uint32(uintptr(p))))
		}
	}
	testDeleted = nil
	require.Equal(t, "7d487cb3fbd40ec15816cdab5585993ce496e252", hashResults(res...))
}

func TestServerObjectsFind(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(func() { s.Objs.List = nil })
	cur := cvar(ctestvar_dword_5d4594_1599696()).restored(t)
	ball := cvar(ctestvar_dword_5d4594_1565616()).restored(t)
	var res []any
	for seed := uint64(0); seed < 200; seed++ {
		r := newTestRand(seed)
		if r.IntN(2) == 0 {
			setTestTypes(t, s, "Wolf", "GameBall")
		} else {
			setTestTypes(t, s, "GameBall")
		}
		ball.set32(0, []uint32{0, 0, 1, 2, 0x10001}[r.IntN(5)])
		var objs testMems
		for i := 0; i < r.IntN(6); i++ {
			obj := newObject(t)
			obj.set32(8, []uint32{0, 2, 4, 6, 0x102}[r.IntN(5)])
			obj.set32(4, uint32(r.IntN(3))|uint32(r.IntN(2))<<16)
			objs = append(objs, obj)
		}
		h, _ := linkList(objs, ctestObjectNext, -1)
		s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
		res = append(res, objs.ref(uint32(ctest_sub_4E6230())), ball.u32(0))
		cur.set32(0, 0xEE)
		p := ctest_nox_xxx_minimapFirstMonster_50AAE0()
		res = append(res, objs.ref(uint32(p)), objs.ref(cur.u32(0)))
		for k := 0; k < 3 && r.IntN(4) != 0; k++ {
			if r.IntN(3) == 0 && len(objs) > 0 {
				cur.setPtr(0, objs[r.IntN(len(objs))])
			}
			if cur.u32(0) == 0 {
				// (The next of none is not an object.)
				break
			}
			p = ctest_nox_xxx_minimapNextMonster_50AB10()
			res = append(res, objs.ref(uint32(p)), objs.ref(cur.u32(0)))
		}
	}
	require.Equal(t, "fbd2c0dbbe977832751dc6cc243b2f5be3ec24a3", hashResults(res...))
}
