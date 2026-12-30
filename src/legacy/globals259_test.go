package legacy

import (
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the animations of the actions of the NPCs, the updates of the
// doors, the updates of the actions of the monsters (of their targets), the phonemes of the
// spells, and the next waypoints of the roams of the monsters. The expected values are those of
// the original C code.

func TestNpcAnimsDoorsMobActionsPhonemes(t *testing.T) {
	s := newTestServer(t)
	snd := traceSounds(t, s)
	setTestTypes(t, s, "Spike", "PeriodicSpike")
	spikes := []uint16{uint16(s.Types.IndByID("Spike")), uint16(s.Types.IndByID("PeriodicSpike"))}
	// The walls (of none: the traces of the visions of the monsters cross none of them).
	require.NotZero(t, s.Walls.Init())
	t.Cleanup(s.Walls.Free)
	t.Cleanup(func() {
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
	})
	t.Cleanup(s.Players.ResetAll)
	oldFlags := noxflags.GetGame()
	t.Cleanup(func() {
		noxflags.UnsetGame(noxflags.GetGame())
		noxflags.SetGame(oldFlags)
	})
	noxflags.UnsetGame(noxflags.GetGame())
	// The flag of the paths of the AI (of their objects indexed), not exported.
	calc := reflect.ValueOf(&s.AI.Paths).Elem().FieldByName("calculated")
	calcPtr := (*bool)(unsafe.Pointer(calc.UnsafeAddr()))
	t.Cleanup(func() { *calcPtr = false })
	// The frames of the animations of the players (of 300 of them, of random values of 0 to 299:
	// of the animations of the NPCs of any byte), not exported.
	fv := reflect.ValueOf(&s.Types).Elem().FieldByName("playerAnimFrames")
	frames := (*[][2]int)(unsafe.Pointer(fv.UnsafeAddr()))
	oldFrames := *frames
	t.Cleanup(func() { *frames = oldFrames })
	fr := newTestRand(259)
	newFrames := make([][2]int, 300)
	for i := range newFrames {
		newFrames[i] = [2]int{fr.IntN(300), fr.IntN(300)}
	}
	*frames = newFrames
	// The client (of the list 1 of its drawables, of their net codes at 128, their classes at
	// 112 and their nexts at 368).
	cl := &client.Client{}
	rc := &testClient{c: cl}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() {
		GetClient = oldClient
		cl.Objs.List1 = nil
	})
	drSize := int(unsafe.Sizeof(client.Drawable{}))
	// The cache of the net codes.
	cache := cvar(ctestvar_nox_server_netCodeCache()).restored(t)
	need := cvar(ctestvar_nox_server_needInitNetCodeCache()).restored(t)
	// The list of the objects of collides or updates (of its first and last), the list of the
	// turns of the monsters (dword_5d4594_2491552), the functions of the collides of the fists and
	// the undead killers.
	first := cvar(ctestvar_dword_5d4594_2488604()).restored(t)
	last := cvar(ctestvar_dword_5d4594_2488608()).restored(t)
	turns := cvar(ctestvar_dword_5d4594_2491552()).restored(t)
	fist, undead := uint32(uintptr(ctestfn_nox_xxx_collideFist_4EADF0())), uint32(uintptr(ctestfn_nox_xxx_collideUndeadKiller_4EBD40()))
	// The table of the actions of the monsters (of 16 bytes: the count of their arguments, of 0 to
	// 3 or negative, and their kinds; of 1 for the objects), of the actions of the tests (of 0 to
	// 19).
	const nacts = 20
	acts := cmemmap(0x587000, 230388, 16*nacts).restored(t)
	// The animation of the NPCs (of 16 bytes at 2487964), the table of the states of the weapons
	// (of their bits 2 to 26, at 215824), and the ids of the types of the mimics, the plants, the
	// zombies and the vile zombies (at 2488524, of the tests: not of the names).
	anim := cmemmap(0x5D4594, 2487964, 16).restored(t)
	animAddr := uint32(uintptr(anim.ptr(0)))
	states := cmemmap(0x587000, 215824, 4*28).restored(t)
	ids := cmemmap(0x5D4594, 2488524, 16).restored(t)
	typeIDs := []uint16{1001, 1002, 1003, 1004}
	for i, id := range typeIDs {
		ids.set32(4*i, uint32(id))
	}
	// Positions (of floats): of the grid of the walls, and past it (of no vision of the monsters
	// there).
	posIn := []float32{10, 33.5, 100, 777.25, 2000, 5000}
	posOut := []float32{6000, 9000.5}
	setPos := func(o cmem, ps []float32, r interface{ IntN(int) int }) {
		o.set32(56, math.Float32bits(ps[r.IntN(len(ps))]))
		o.set32(60, math.Float32bits(ps[r.IntN(len(ps))]))
	}

	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.Rand.Logic.Reset(int(seed))
		*calcPtr = true
		s.Objs.List, s.Objs.Pending, s.Objs.UpdatableList = nil, nil, nil
		cl.Objs.List1 = nil
		s.Players.ResetAll()
		need.set32(0, 1)
		for i := range cache {
			cache[i] = 0
		}
		var ret any
		switch k := r.IntN(5); k {
		case 0:
			// The next waypoint of the roam of the monster a1 (of the ring of 16 waypoints at 300 and
			// its index at 364, of -5 to 20: of the words around the ring too), of the links of the
			// waypoint a2 (of up to 32 of them at 92, of their count at 476), of the flags a3 (of the
			// waypoints of the flag 1 at 480 and of the flags a3 at 477).
			var wps testMems
			for i := 0; i < 6; i++ {
				wp := newCmem(t, 516)
				wp[477] = []uint8{0, 1, 2, 0x80, 0xFF, uint8(r.Uint32())}[r.IntN(6)]
				wp[480] = []uint8{0, 1, 1, 2, 3, uint8(r.Uint32())}[r.IntN(6)]
				wps = append(wps, wp)
			}
			wp := func() uint32 {
				if r.IntN(4) == 0 {
					return 0
				}
				return uint32(wps[r.IntN(len(wps))].addr(0))
			}
			a1 := newCmem(t, 512)
			for off := 260; off < 420; off += 4 {
				a1.set32(off, []uint32{0, wp(), wp(), wp(), r.Uint32() & 0xFFFF}[r.IntN(5)])
			}
			idx := []int32{0, 1, 7, 14, 15, int32(r.IntN(16)), int32(r.IntN(16)), -1, -5, 16, 20}[r.IntN(11)]
			a1.set32(364, uint32(idx))
			a2 := wps[r.IntN(len(wps))]
			if r.IntN(3) == 0 {
				a2 = newCmem(t, 516)
			}
			cnt := []int{0, 0, 1, 2, 3, 5, 16, 31, 32, r.IntN(33)}[r.IntN(10)]
			for i := 0; i < 32; i++ {
				a2.set32(92+8*i, wp())
				a2.set32(96+8*i, r.Uint32())
			}
			a2[476] = uint8(cnt)
			a3 := []uint8{0, 1, 2, 0x80, 0xFF, uint8(r.Uint32())}[r.IntN(6)]
			p := ctest_sub_545C60(a1.addr(0), a2.addr(0), a3)
			ret = []any{exactRef(wps, uint32(p)), s.Rand.Logic.IntClamp(0, 1<<20)}
		case 1:
			// The update of the targets of the actions of the monster a1 (of the class 2, of the
			// Go code of its checks of the actions; blinded or of infravision or not, at 340, and of
			// a position in the grid of the walls or not: of its visions): of the stack of its actions (at 552, of its
			// top at 544, of 24 actions at most), their arguments (of objects or not, of the table of
			// the actions), its enemy at 1196 and the object at 1216.
			o, ud := newObject(t), newCmem(t, 2200)
			o.setPtr(748, ud)
			o.set32(8, 2)
			o.set32(340, []uint32{0, 0, 4, 0x10, 0x14, 1 << 21, 1<<21 | 4}[r.IntN(7)])
			if r.IntN(4) == 0 {
				setPos(o, posOut, r)
			} else {
				setPos(o, posIn, r)
			}
			objs := testMems{o}
			for i := 0; i < 4; i++ {
				it := newObject(t)
				it.set32(8, []uint32{0, 2}[r.IntN(2)])
				it.set32(16, []uint32{0, 0, 0x20, 0x8000, 0x8020, 0x10, r.Uint32() & 0x7FFFFFFF}[r.IntN(7)])
				setPos(it, posIn, r)
				// (Invisible or not, at 340, of a speed at 80 or not: of the visions of the monster.)
				it.set32(340, []uint32{0, 0, 1}[r.IntN(3)])
				it.set32(80, math.Float32bits([]float32{0, 10}[r.IntN(2)]))
				objs = append(objs, it)
			}
			ptr := func() uint32 {
				if r.IntN(4) == 0 {
					return 0
				}
				return uint32(objs[r.IntN(len(objs))].addr(0))
			}
			for i := 0; i < nacts; i++ {
				acts.set32(16*i, []uint32{0, 0, 1, 2, 3, 3, 3, 0xFFFFFFFF, 0x80000000}[r.IntN(9)])
				for j := 1; j < 4; j++ {
					acts.set32(16*i+4*j, []uint32{0, 1, 1, 2, 3}[r.IntN(5)])
				}
			}
			types := []uint32{0, 1, 2, 3, 3, 4, 7, 7, 8, 8, 0xF, 0xF, 0x10, 0x11, 0x11, uint32(r.IntN(nacts))}
			for i := 0; i < 24; i++ {
				e := 552 + 24*i
				ud.set32(e, types[r.IntN(len(types))])
				ud.set32(e+4, ptr())
				ud.set32(e+8, r.Uint32()&0xFFFF)
				ud.set32(e+12, ptr())
				ud.set32(e+16, r.Uint32()&0xFFFF)
				ud.set32(e+20, ptr())
			}
			ud.set32(1196, ptr())
			ud.set32(1216, ptr())
			ud[544] = uint8([]int8{-1, -1, -128, -2, 0, 0, 1, 2, 3, 5, 10, 22, 23, int8(r.IntN(24))}[r.IntN(14)])
			v := ctest_nox_xxx_mobAction_50A910((*nox_object_t)(o.ptr(0)))
			var words []any
			for off := 552; off < 552+24*24; off += 4 {
				words = append(words, exactRef(objs, ud.u32(off)))
			}
			ret = []any{v, words, exactRef(objs, ud.u32(1196)), exactRef(objs, ud.u32(1216))}
		case 2:
			// The update of the door a1 (of its subclass at 12, its byte at 24, its flags at 16 and
			// the fields of its adds to the list of collides or updates), of its data (of its
			// states at 4, 8 and 12, the frame of its start at 44, and its turn at 28, 36 and 40),
			// of the frame and the rate of the server; of its list of the updatable objects (of
			// its neighbours or not).
			fps := []uint32{0, 1, 2, 30, 60, 0x80000000, 0xFFFFFFFF, uint32(r.IntN(100))}[r.IntN(8)]
			s.SetTickRate(fps)
			frame := []uint32{0, 1, 100, 0xFFFFFFFF, r.Uint32()}[r.IntN(5)]
			s.SetFrame(frame)
			d, ud := newObject(t), newCmem(t, 52)
			d.setPtr(748, ud)
			objs := testMems{d}
			for i := 0; i < 2; i++ {
				objs = append(objs, newObject(t))
			}
			d.set16(4, []uint16{0, spikes[0], spikes[1], 7, uint16(r.Uint32())}[r.IntN(5)])
			d.set32(8, []uint32{0, 0, 0x400000, 0x2008, 0x400008, 0x402000, 0x8000, r.Uint32()}[r.IntN(8)])
			d.set32(12, []uint32{0, 1, 4, 0x1000, 5, 0x1001, 0x1004, 0x1005, r.Uint32()}[r.IntN(9)])
			d[24] = []uint8{0, 8, 0xF7, uint8(r.Uint32())}[r.IntN(4)]
			fl := []uint32{0, 0x1000000, 0x1000004, 0x1000044, 0x100000C, 4, 0x44, r.Uint32()}[r.IntN(8)]
			d.set32(16, fl)
			d.set32(152, r.Uint32())
			// (Of the collides of the fists and the undead killers of an update only: the result is
			// the low byte of the collide of none, of the addresses of the C functions, which
			// differ between the builds.)
			d.set32(744, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
			d.set32(696, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
			if d.u32(744) != 0 && r.IntN(2) == 0 {
				d.set32(696, []uint32{fist, undead}[r.IntN(2)])
			}
			d.set32(460, r.Uint32()&0xFFFF)
			d[464] = []uint8{0, 1, 0xFE, uint8(r.Uint32())}[r.IntN(4)]
			// The list of the updatable objects (of the nexts at 476, the prevs at 480, the flags at
			// 484 and the fillers at 520, of no Go memory: the Go code stores its pointers over
			// them).
			var list testMems
			for i, o := range objs {
				o.set32(476, 0)
				o.set32(480, 0)
				o.set32(484, 0)
				o.set32(520, uint32(ctestFillers[r.IntN(2)]))
				if i == 0 && r.IntN(4) != 0 || i > 0 && r.IntN(2) == 0 {
					o.set32(484, 1)
					list = append(list, o)
				}
			}
			r.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
			if h, _ := linkList(list, 476, 480); h != 0 {
				s.Objs.UpdatableList = (*server.Object)(unsafe.Pointer(uintptr(h)))
			}
			if d.u32(484) == 0 && r.IntN(2) == 0 {
				// (Of a door not in the list, of its flag at 484 only.)
				d.set32(484, 1)
			}
			// The list of collides or updates (of none, or of a neighbour last).
			first.set32(0, 0)
			last.set32(0, 0)
			if r.IntN(2) == 0 {
				first.set32(0, uint32(objs[1].addr(0)))
				last.set32(0, uint32(objs[1+r.IntN(2)].addr(0)))
			}
			for _, o := range objs[1:] {
				o.set32(460, r.Uint32()&0xFFFF)
			}
			// The states (of 0 to 31, and others), of the same ones some, the frame of the start of
			// its moves, and its turn (of its direction at 40, its flag of the list of the turns
			// at 28 and its next at 36).
			st := func() uint32 {
				return []uint32{0, 1, 2, 8, 15, 16, 17, 30, 31, 32, 0xFFFFFFF0, uint32(r.IntN(32)), r.Uint32()}[r.IntN(13)]
			}
			for i := 1; i <= 3; i++ {
				ud.set32(4*i, st())
			}
			switch r.IntN(4) {
			case 0:
				ud.set32(8, ud.u32(4))
			case 1:
				ud.set32(12, ud.u32(4))
			case 2:
				ud.set32(8, ud.u32(12))
			}
			half := uint32(int32(fps) >> 1)
			ud.set32(44, frame-[]uint32{0, half, half + 1, half - 1, 1, 0xFFFFFFFF, r.Uint32()}[r.IntN(7)])
			ud.set32(28, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
			ud.set32(36, r.Uint32()&0xFFFF)
			ud.set16(40, []uint16{0, 1, 2, 253, 254, 255, 256, 0xFFFE, uint16(r.Uint32())}[r.IntN(9)])
			ud.set32(0, r.Uint32())
			ud.set32(48, r.Uint32())
			turns.set32(0, []uint32{0, uint32(objs[2].addr(0)), r.Uint32() & 0xFFFF}[r.IntN(3)])
			*calcPtr = r.IntN(2) == 0
			v := ctest_nox_xxx_updateDoor_53AC50(d.addr(0))
			all := append(append(testMems{}, objs...), ud)
			var words []any
			for _, o := range objs {
				words = append(words, o.u32(152), exactRef(objs, o.u32(460)), o[464], exactRef(objs, o.u32(476)), exactRef(objs, o.u32(480)), o.u32(484), o.u32(520))
			}
			for off := 0; off < 52; off += 4 {
				words = append(words, exactRef(all, ud.u32(off)))
			}
			ret = []any{v, snd.take(objs), words, exactRef(objs, first.u32(0)), exactRef(objs, last.u32(0)),
				exactRef(all, turns.u32(0)), exactRef(objs, uint32(uintptr(unsafe.Pointer(s.Objs.UpdatableList)))), *calcPtr}
		case 3:
			// The animation of the action of the NPC or the monster a1 (of the flag 0x10 at 12): of
			// the top of the stack of its actions (of 24 bytes at 552, of its top at 544), its
			// weapons at 2056 and the animation at 2068 of its NPC, of the frames of the animations
			// of the players; else of its animations at 476 (of none, a block or a small word of 4096
			// and up: the Go runtime rejects the pointers below 4096 in the stacks it copies), of
			// the animation of its action (of its type at 4, its flags at 1440, and the word at
			// 1196).
			for i := 0; i < 28; i++ {
				states.set32(4*i, uint32([]int{r.IntN(300), r.IntN(70), 21, 1, 47, 300, -1}[r.IntN(7)]))
			}
			o, ud := newObject(t), newCmem(t, 2200)
			o.setPtr(748, ud)
			o[12] = []uint8{0, 0x10, 0xFF, 0xEF, uint8(r.Uint32())}[r.IntN(5)]
			o.set16(4, []uint16{typeIDs[0], typeIDs[1], typeIDs[2], typeIDs[3], 0, 7}[r.IntN(6)])
			types := []uint32{0, 7, 9, 0xF, 0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17, 0x18, 0x1E, 0x1F, 0x20, r.Uint32()}
			for i := 0; i < 84; i++ {
				ud.set32(24*i, types[r.IntN(len(types))])
			}
			ud[544] = uint8([]int8{-1, -1, 0, 0, 1, 2, 5, 22, 23, -2, -23, 24, 60}[r.IntN(13)])
			bit := uint32(1) << uint(r.IntN(32))
			ud.set32(2056, []uint32{0, 0, 1, 2, 3, 4, 0x8000, 0x7FF8000, 0x10, bit, bit | 3, r.Uint32()}[r.IntN(12)])
			ud[2068] = []uint8{0, 1, 21, 40, 59, 60, uint8(r.Uint32())}[r.IntN(7)]
			table := newCmem(t, 16*16)
			ud.set32(476, []uint32{0, 0, uint32(table.addr(0)), uint32(table.addr(0)), 0x1000 + r.Uint32()&0xFFFF}[r.IntN(5)])
			ud.set32(1440, []uint32{0, 0x4000, 0x40000, 0x80000, 0xC4000, r.Uint32()}[r.IntN(6)])
			ud.set32(1196, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
			for i := 0; i < 16; i += 4 {
				anim.set32(i, r.Uint32())
			}
			p := uint32(uintptr(ctest_nox_xxx_unitNPCActionToAnim_533D00(o.addr(0))))
			var rp any = testMems{table}.ref(p)
			if p == animAddr {
				rp = "anim"
			}
			ret = []any{rp, anim.clone()}
		default:
			// The phoneme of the gesture a2 of the caster of the net code a1: of the host, of its
			// object (of its class at 8, of the flag 4 of the players); else of its drawable (of its
			// class at 112); of its player (of the net code, or none) and of its byte at 2252.
			fl := []uint32{0, 0, 1, 1, 0x11, 0xFFFFFFFE, 0xFFFFFFFF}[r.IntN(7)]
			noxflags.UnsetGame(noxflags.GetGame())
			noxflags.SetGame(noxflags.GameFlag(fl))
			a1 := int32(r.IntN(6)) | []int32{0, 0, 0, 0x10000, -0x80000000}[r.IntN(5)]
			cls := func() uint32 {
				return []uint32{0, 0, 4, 4, 0x80, 0x84, r.Uint32() &^ 0x20400000}[r.IntN(7)]
			}
			// (Of an object and a drawable of the net code always: the C code reads them before
			// their checks. The C code reads the class of the object at 8 objects past it, of its
			// pointer arithmetic of nox_object_t: of a byte there, past the object.)
			clsOff := 8 * ctestObjectSize
			var objs testMems
			for i, n := 0, 1+r.IntN(3); i < n; i++ {
				o := newCmem(t, clsOff+64)
				o.set32(8, cls())
				o.set32(clsOff, cls())
				o.set32(16, []uint32{0, 0, 0x20, r.Uint32()}[r.IntN(4)])
				o.set32(36, uint32(r.IntN(6)))
				objs = append(objs, o)
			}
			o := objs[r.IntN(len(objs))]
			o.set32(16, o.u32(16)&^0x20)
			o.set32(36, uint32(a1))
			r.Shuffle(len(objs), func(i, j int) { objs[i], objs[j] = objs[j], objs[i] })
			h, _ := linkList(objs, ctestObjectNext, -1)
			s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
			var drs testMems
			for i, n := 0, 1+r.IntN(3); i < n; i++ {
				d := newCmem(t, drSize)
				d.set32(112, []uint32{cls(), 0x20000000, 0x400000}[r.IntN(3)])
				d.set32(128, uint32(r.IntN(6)))
				drs = append(drs, d)
			}
			d := drs[r.IntN(len(drs))]
			d.set32(112, cls())
			d.set32(128, uint32(a1))
			r.Shuffle(len(drs), func(i, j int) { drs[i], drs[j] = drs[j], drs[i] })
			hd, _ := linkList(drs, 368, -1)
			cl.Objs.List1 = (*client.Drawable)(unsafe.Pointer(uintptr(hd)))
			for i, n := 0, r.IntN(3); i < n; i++ {
				id := []int{int(a1), int(a1), r.IntN(6)}[r.IntN(3)]
				pl := cmemAt(s.Players.NewRaw(id).C(), ctestPlayerSize)
				pl[2252] = []uint8{0, 1, 0x80, uint8(r.Uint32())}[r.IntN(4)]
			}
			a2 := []int8{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, -1, -128, int8(r.Uint32())}[r.IntN(13)]
			ret = ctest_nox_xxx_spellGetPhoneme_4FE1C0(a1, a2)
			noxflags.UnsetGame(noxflags.GetGame())
		}
		res = append(res, ret)
	}
	// And more animations of the actions of the NPCs: of the actions of the frames of the players
	// at the top of their stacks, and of the weapons of single bits (of the bits 14, 15, 26 and
	// 27, around the bounds of the mask 0x7FF8000) and of the bits 0 and 1.
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(1<<20 + seed)
		for i := 0; i < 28; i++ {
			states.set32(4*i, uint32(r.IntN(300)))
		}
		o, ud := newObject(t), newCmem(t, 2200)
		o.setPtr(748, ud)
		o[12] = 0x10
		top := r.IntN(24)
		ud[544] = uint8(top)
		ud.set32(552+24*top, []uint32{16, 17, 18, 19, 20, 21, 23, 23, 23, 30, 31}[r.IntN(11)])
		bit := uint32(1) << uint(r.IntN(32))
		ud.set32(2056, []uint32{0, 1, 2, 3, 0x4000, 0x8000, 0x8003, 0x10000, 0x4000000, 0x7FF8000, 0x8000000, bit, bit | 3}[r.IntN(13)])
		ud[2068] = uint8(r.Uint32())
		for i := 0; i < 16; i += 4 {
			anim.set32(i, r.Uint32())
		}
		p := uint32(uintptr(ctest_nox_xxx_unitNPCActionToAnim_533D00(o.addr(0))))
		res = append(res, p == animAddr, anim.clone())
	}
	require.Equal(t, "19b5bb0711f38e68ebbdfb34217d992c39cc3c93", hashResults(res...))
}
