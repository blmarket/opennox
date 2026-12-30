package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"hash"
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/balance"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testServer328 struct {
	testServer
	h hash.Hash
}

func (s *testServer328) CreateObjectAt(obj, owner server.Obj, pt types.Pointf) {
	var tmp [8]byte
	binary.LittleEndian.PutUint32(tmp[0:4], math.Float32bits(pt.X))
	binary.LittleEndian.PutUint32(tmp[4:8], math.Float32bits(pt.Y))
	s.h.Write([]byte("createAt"))
	s.h.Write(tmp[:])
}

func (s *testServer328) DelayedDelete(obj *server.Object) {
	s.h.Write([]byte("delDel"))
}

func TestSmallLegacyFiles328(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer328{testServer: testServer{s: s}, h: h}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.NetList.Init()
	defer s.NetList.Free()
	s.Walls.Init()
	defer s.Walls.Free()
	s.Map.Init()
	defer s.Map.Free()
	s.Objs.Init(32)
	defer s.Objs.FreeObjects()
	s.Rand.Logic.Reset(42)

	oldUnitMove := Nox_xxx_unitMove_4E7010
	Nox_xxx_unitMove_4E7010 = func(a1 *server.Object, pos types.Pointf) {
		a1.PosVec = pos
		var tmp [8]byte
		binary.LittleEndian.PutUint32(tmp[0:4], math.Float32bits(pos.X))
		binary.LittleEndian.PutUint32(tmp[4:8], math.Float32bits(pos.Y))
		h.Write([]byte("unitMove"))
		h.Write(tmp[:])
	}
	defer func() { Nox_xxx_unitMove_4E7010 = oldUnitMove }()

	// Register TeleportWake object type with CollideData >= 8 bytes.
	s.Types.Free()
	if err := s.Types.ReadObjectType(&things.Thing{
		Name: "TeleportWake",
	}); err != nil {
		t.Fatalf("ReadObjectType TeleportWake: %v", err)
	}
	wakeColBuf, freeWakeCol := alloc.Make([]byte{}, 16)
	defer freeWakeCol()
	twType := s.Types.ByID("TeleportWake")
	twType.CollideDataSize = 8
	twType.CollideData = unsafe.Pointer(&wakeColBuf[0])
	oldWakeId := memmap.Uint32(0x5D4594, 2487916)
	*memmap.PtrUint32(0x5D4594, 2487916) = 0
	defer func() { *memmap.PtrUint32(0x5D4594, 2487916) = oldWakeId }()

	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	oldBalance := *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr()))
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	defer func() { *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = oldBalance }()
	tdArr := balance.Array{10, 20, 30, 40, 50}
	gd.Global["TeleportDelay"] = tdArr
	gd.Global[strings.ToLower("TeleportDelay")] = tdArr

	oldFlags := noxflags.GetGame()
	defer func() { noxflags.UnsetGame(noxflags.GetGame()); noxflags.SetGame(oldFlags) }()

	putU32 := func(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:off+4], v) }
	putU16 := func(b []byte, off int, v uint16) { binary.LittleEndian.PutUint16(b[off:off+2], v) }
	putF32 := func(b []byte, off int, v float32) { binary.LittleEndian.PutUint32(b[off:off+4], math.Float32bits(v)) }
	getU32 := func(b []byte, off int) uint32 { return binary.LittleEndian.Uint32(b[off : off+4]) }
	rec32 := func(tag string, vals ...uint32) {
		h.Write([]byte(tag))
		var tmp [4]byte
		for _, v := range vals {
			binary.LittleEndian.PutUint32(tmp[:], v)
			h.Write(tmp[:])
		}
	}

	spBuf, freeSp := alloc.Make([]byte{}, 256)
	defer freeSp()
	u1Buf, freeU1 := alloc.Make([]byte{}, 1024)
	defer freeU1()
	u2Buf, freeU2 := alloc.Make([]byte{}, 1024)
	defer freeU2()
	udBuf, freeUD := alloc.Make([]byte{}, 1024)
	defer freeUD()
	plBuf, freePl := alloc.Make([]byte{}, 2560)
	defer freePl()
	markBuf, freeMark := alloc.Make([]byte{}, 1024)
	defer freeMark()
	homeBuf, freeHome := alloc.Make([]byte{}, 256)
	defer freeHome()

	spPtr := unsafe.Pointer(&spBuf[0])
	u1Ptr := unsafe.Pointer(&u1Buf[0])
	u2Ptr := unsafe.Pointer(&u2Buf[0])
	udPtr := uint32(uintptr(unsafe.Pointer(&udBuf[0])))
	plPtr := uint32(uintptr(unsafe.Pointer(&plBuf[0])))
	markPtr := uint32(uintptr(unsafe.Pointer(&markBuf[0])))
	homePtr := uint32(uintptr(unsafe.Pointer(&homeBuf[0])))

	putU32(u1Buf, 8, uint32(object.ClassPlayer))
	putU32(u1Buf, 36, 11)
	putF32(u1Buf, 56, 300.0)
	putF32(u1Buf, 60, 320.0)
	putU32(u1Buf, 748, udPtr)
	putU32(udBuf, 276, plPtr)
	putU16(plBuf, 10, 400) // view half-width
	putU16(plBuf, 12, 300) // view half-height

	putU32(u2Buf, 8, uint32(object.ClassMonster))
	putU32(u2Buf, 36, 22)
	putF32(u2Buf, 56, 350.0)
	putF32(u2Buf, 60, 360.0)

	putF32(markBuf, 56, 600.0)
	putF32(markBuf, 60, 620.0)

	putF32(homeBuf, 56, 450.0) // v4 + 7 float2 = offset 56
	putF32(homeBuf, 60, 460.0)

	// --- 1. nox_xxx_spellTeleportCreateWake_530560 ---
	{
		posBuf, freePos := alloc.Make([]byte{}, 16)
		defer freePos()
		dstBuf, freeDst := alloc.Make([]byte{}, 16)
		defer freeDst()
		putF32(posBuf, 0, 120.0)
		putF32(posBuf, 4, 140.0)
		putF32(dstBuf, 0, 220.0)
		putF32(dstBuf, 4, 240.0)
		s.SetFrame(50)
		wake := g328TeleportCreateWake((*nox_object_t)(u1Ptr), (*float2)(unsafe.Pointer(&posBuf[0])), (*float2)(unsafe.Pointer(&dstBuf[0])))
		rec32("wake_ret", uint32(uintptr(wake)))
	}

	// --- 2. nox_xxx_spellBlink1_530380 ---
	{
		clear(spBuf)
		s.SetFrame(100)
		// a1[12] == 0 -> 1
		rec32("b1_nil", uint32(g328SpellBlink1((*server.DurSpell)(spPtr))))
		// dead -> 1
		putU32(spBuf, 48, uint32(uintptr(u1Ptr)))
		putU32(spBuf, 16, uint32(uintptr(u1Ptr)))
		putU32(spBuf, 4, 11)
		putU32(u1Buf, 16, 0x20)
		rec32("b1_dead", uint32(g328SpellBlink1((*server.DurSpell)(spPtr))))
		putU32(u1Buf, 16, 0)
		// frame mismatch -> 0
		putU32(spBuf, 68, 105)
		rec32("b1_wait", uint32(g328SpellBlink1((*server.DurSpell)(spPtr))))
		// buff 14 (anchor) -> 1
		putU32(spBuf, 68, 101)
		putU32(u1Buf, 360, 1<<14)
		rec32("b1_anchor", uint32(g328SpellBlink1((*server.DurSpell)(spPtr))))
		putU32(u1Buf, 360, 0)
		// flag 4096 + player + home (ud+308 != 0), no invis
		noxflags.SetGame(noxflags.GameFlag(4096))
		putU32(udBuf, 308, homePtr)
		r := g328SpellBlink1((*server.DurSpell)(spPtr))
		rec32("b1_home", uint32(r), getU32(u1Buf, 56), getU32(u1Buf, 60))
		// flag 4096 + player + no home + invis (buff 0)
		putU32(udBuf, 308, 0)
		putU32(u1Buf, 360, 1<<0)
		r = g328SpellBlink1((*server.DurSpell)(spPtr))
		rec32("b1_invis_plr", uint32(r))
		putU32(u1Buf, 360, 0)
		// non-4096 + monster with invis (buff 0)
		noxflags.UnsetGame(noxflags.GameFlag(4096))
		putU32(spBuf, 48, uint32(uintptr(u2Ptr)))
		putU32(u2Buf, 360, 1<<0)
		r = g328SpellBlink1((*server.DurSpell)(spPtr))
		rec32("b1_invis_mon", uint32(r))
		putU32(u2Buf, 360, 0)
	}

	// --- 3. sub_5305D0 ---
	{
		clear(spBuf)
		s.SetFrame(100)
		putU32(spBuf, 12, uint32(uintptr(u1Ptr)))
		putU32(spBuf, 4, 122) // 4*122 - 372 = 116
		putU32(spBuf, 8, 2)
		// no mark -> 1
		putU32(udBuf, 116, 0)
		rec32("5305D0_nomark", uint32(g328Sub5305D0((*server.DurSpell)(spPtr))))
		// with mark, flag 2048 set -> TeleportDelay[1]=20
		putU32(udBuf, 116, markPtr)
		noxflags.SetGame(noxflags.GameFlag(2048))
		r := g328Sub5305D0((*server.DurSpell)(spPtr))
		rec32("5305D0_2048", uint32(r), getU32(spBuf, 68))
		// flag 2048 unset -> frame+1
		noxflags.UnsetGame(noxflags.GameFlag(2048))
		r = g328Sub5305D0((*server.DurSpell)(spPtr))
		rec32("5305D0_no2048", uint32(r), getU32(spBuf, 68))
	}

	// --- 4. sub_530650 ---
	{
		clear(spBuf)
		s.SetFrame(200)
		// a1[3] == 0 -> 1
		rec32("530650_nil3", uint32(g328Sub530650((*server.DurSpell)(spPtr))))
		putU32(spBuf, 12, uint32(uintptr(u1Ptr)))
		putU32(spBuf, 16, uint32(uintptr(u1Ptr)))
		putU32(spBuf, 48, uint32(uintptr(u1Ptr)))
		putU32(spBuf, 4, 122)
		// a1[3] dead -> 1
		putU32(u1Buf, 16, 0x20)
		rec32("530650_dead3", uint32(g328Sub530650((*server.DurSpell)(spPtr))))
		putU32(u1Buf, 16, 0)
		// a1[12] != a1[3] && !a1[5] -> 1
		putU32(spBuf, 48, uint32(uintptr(u2Ptr)))
		rec32("530650_diff", uint32(g328Sub530650((*server.DurSpell)(spPtr))))
		// frame mismatch -> 0
		putU32(spBuf, 48, uint32(uintptr(u1Ptr)))
		putU32(spBuf, 68, 205)
		rec32("530650_wait", uint32(g328Sub530650((*server.DurSpell)(spPtr))))
		// buff 14 -> 1
		putU32(spBuf, 68, 201)
		putU32(u1Buf, 360, 1<<14)
		rec32("530650_anchor", uint32(g328Sub530650((*server.DurSpell)(spPtr))))
		putU32(u1Buf, 360, 0)
		// no mark -> 1
		putU32(udBuf, 116, 0)
		rec32("530650_nomark", uint32(g328Sub530650((*server.DurSpell)(spPtr))))
		// valid teleport with charges 2 -> 1, no invis
		putU32(udBuf, 116, markPtr)
		udBuf[156] = 2
		r := g328Sub530650((*server.DurSpell)(spPtr))
		rec32("530650_ok1", uint32(r), uint32(udBuf[156]), getU32(markBuf, 136), getU32(u1Buf, 56), getU32(u1Buf, 60))
		// valid teleport with charges 1 -> 0 (deletes mark!), with invis on player
		putU32(u1Buf, 360, 1<<0)
		r = g328Sub530650((*server.DurSpell)(spPtr))
		rec32("530650_ok2", uint32(r), uint32(udBuf[156]), getU32(udBuf, 116))
		putU32(u1Buf, 360, 0)
		// trap teleporting monster with invis (buff 0)
		putU32(udBuf, 116, markPtr)
		udBuf[156] = 2
		putU32(spBuf, 20, 1)
		putU32(spBuf, 48, uint32(uintptr(u2Ptr)))
		putU32(u2Buf, 360, 1<<0)
		r = g328Sub530650((*server.DurSpell)(spPtr))
		rec32("530650_mon_invis", uint32(r))
		putU32(u2Buf, 360, 0)
	}

	// --- 5. nox_xxx_castTele_530820 ---
	{
		clear(spBuf)
		s.SetFrame(300)
		putU32(spBuf, 8, 3)
		noxflags.SetGame(noxflags.GameFlag(2048))
		r1 := g328CastTele((*server.DurSpell)(spPtr))
		rec32("tele_2048", uint32(r1), getU32(spBuf, 68))
		noxflags.UnsetGame(noxflags.GameFlag(2048))
		r2 := g328CastTele((*server.DurSpell)(spPtr))
		rec32("tele_no2048", uint32(r2), getU32(spBuf, 68))
	}

	// --- 6. sub_530880 ---
	{
		clear(spBuf)
		s.SetFrame(400)
		rec32("530880_nil4", uint32(g328Sub530880((*server.DurSpell)(spPtr))))
		putU32(spBuf, 16, uint32(uintptr(u1Ptr)))
		putU32(spBuf, 48, uint32(uintptr(u2Ptr)))
		putU32(u1Buf, 16, 0x20)
		rec32("530880_dead4", uint32(g328Sub530880((*server.DurSpell)(spPtr))))
		putU32(u1Buf, 16, 0)
		putU32(u2Buf, 16, 0x8000)
		rec32("530880_dead12", uint32(g328Sub530880((*server.DurSpell)(spPtr))))
		putU32(u2Buf, 16, 0)
		putU32(spBuf, 68, 405)
		rec32("530880_wait", uint32(g328Sub530880((*server.DurSpell)(spPtr))))
		putU32(spBuf, 68, 401)
		putU32(u2Buf, 360, 1<<14)
		rec32("530880_anchor", uint32(g328Sub530880((*server.DurSpell)(spPtr))))
		putU32(u2Buf, 360, 0)
		// 0 marks -> 1
		for i := 0; i < 4; i++ {
			putU32(udBuf, 116+4*i, 0)
		}
		rec32("530880_nomarks", uint32(g328Sub530880((*server.DurSpell)(spPtr))))
		// 1 mark in slot 2 with charge 1 -> teleports & deletes mark
		putU32(udBuf, 116+8, markPtr)
		udBuf[156+2] = 1
		r := g328Sub530880((*server.DurSpell)(spPtr))
		rec32("530880_ok", uint32(r), uint32(udBuf[156+2]), getU32(udBuf, 116+8), getU32(u2Buf, 56), getU32(u2Buf, 60))
	}

	// --- 7. nox_xxx_castTTT_530B70 ---
	{
		clear(spBuf)
		s.SetFrame(500)
		rec32("ttt_nil12", uint32(g328CastTTT((*server.DurSpell)(spPtr))))
		putU32(spBuf, 48, uint32(uintptr(u1Ptr)))
		putU32(spBuf, 16, uint32(uintptr(u1Ptr)))
		putU32(spBuf, 4, 15)
		putF32(spBuf, 52, 700.0)
		putF32(spBuf, 56, 720.0)
		putU32(u1Buf, 16, 0x20)
		rec32("ttt_dead", uint32(g328CastTTT((*server.DurSpell)(spPtr))))
		putU32(u1Buf, 16, 0)
		putU32(spBuf, 68, 505)
		rec32("ttt_wait", uint32(g328CastTTT((*server.DurSpell)(spPtr))))
		putU32(spBuf, 68, 501)
		putU32(u1Buf, 360, 1<<14)
		rec32("ttt_anchor", uint32(g328CastTTT((*server.DurSpell)(spPtr))))
		putU32(u1Buf, 360, 0)
		// normal
		r := g328CastTTT((*server.DurSpell)(spPtr))
		rec32("ttt_ok", uint32(r), getU32(u1Buf, 56), getU32(u1Buf, 60))
		// invis player
		putU32(u1Buf, 360, 1<<0)
		r = g328CastTTT((*server.DurSpell)(spPtr))
		rec32("ttt_invis_plr", uint32(r))
		putU32(u1Buf, 360, 0)
		// invis monster
		putU32(spBuf, 48, uint32(uintptr(u2Ptr)))
		putU32(u2Buf, 360, 1<<0)
		r = g328CastTTT((*server.DurSpell)(spPtr))
		rec32("ttt_invis_mon", uint32(r))
		putU32(u2Buf, 360, 0)
	}

	// --- 8. sub_530CA0 ---
	{
		clear(spBuf)
		s.SetFrame(600)
		rec32("530CA0_nil16", uint32(g328Sub530CA0((*server.DurSpell)(spPtr))))
		putU32(spBuf, 16, uint32(uintptr(u1Ptr)))
		spBuf[88] = 0x20
		rec32("530CA0_flag88", uint32(g328Sub530CA0((*server.DurSpell)(spPtr))))
		spBuf[88] = 0
		rec32("530CA0_nil48", uint32(g328Sub530CA0((*server.DurSpell)(spPtr))))
		putU32(spBuf, 48, uint32(uintptr(u1Ptr)))
		rec32("530CA0_same", uint32(g328Sub530CA0((*server.DurSpell)(spPtr))))
		putU32(spBuf, 48, uint32(uintptr(u2Ptr)))
		putU32(u2Buf, 16, 0x20)
		rec32("530CA0_dead", uint32(g328Sub530CA0((*server.DurSpell)(spPtr))))
		putU32(u2Buf, 16, 0)
		putU32(u2Buf, 12, 0x4000)
		rec32("530CA0_sub4000", uint32(g328Sub530CA0((*server.DurSpell)(spPtr))))
		putU32(u2Buf, 12, 0)
		putU32(spBuf, 8, 4)
		noxflags.SetGame(noxflags.GameFlag(2048))
		r := g328Sub530CA0((*server.DurSpell)(spPtr))
		rec32("530CA0_2048", uint32(r), getU32(spBuf, 68))
		noxflags.UnsetGame(noxflags.GameFlag(2048))
		r = g328Sub530CA0((*server.DurSpell)(spPtr))
		rec32("530CA0_no2048", uint32(r), getU32(spBuf, 68))
	}

	// --- 9. sub_530D30 ---
	{
		clear(spBuf)
		s.SetFrame(700)
		rec32("530D30_nil12", uint32(g328Sub530D30((*server.DurSpell)(spPtr))))
		putU32(spBuf, 48, uint32(uintptr(u2Ptr)))
		putU32(spBuf, 16, uint32(uintptr(u1Ptr)))
		putU32(spBuf, 4, 16)
		putU32(u1Buf, 16, 0x20)
		rec32("530D30_dead", uint32(g328Sub530D30((*server.DurSpell)(spPtr))))
		putU32(u1Buf, 16, 0)
		putU32(spBuf, 68, 705)
		rec32("530D30_wait", uint32(g328Sub530D30((*server.DurSpell)(spPtr))))
		putU32(spBuf, 68, 701)
		putU32(u2Buf, 360, 1<<14)
		rec32("530D30_anchor", uint32(g328Sub530D30((*server.DurSpell)(spPtr))))
		putU32(u2Buf, 360, 0)
		// out of player view rect -> returns 1
		putF32(u1Buf, 56, 300.0)
		putF32(u1Buf, 60, 300.0)
		putF32(u2Buf, 56, 1500.0)
		putF32(u2Buf, 60, 1500.0)
		rec32("530D30_outview", uint32(g328Sub530D30((*server.DurSpell)(spPtr))))
		// in view rect -> swaps positions!
		putF32(u2Buf, 56, 350.0)
		putF32(u2Buf, 60, 360.0)
		r := g328Sub530D30((*server.DurSpell)(spPtr))
		rec32("530D30_swap", uint32(r), getU32(u1Buf, 56), getU32(u1Buf, 60), getU32(u2Buf, 56), getU32(u2Buf, 60))
		// trap bypass (a1[5] != 0)
		putU32(spBuf, 20, 1)
		r = g328Sub530D30((*server.DurSpell)(spPtr))
		rec32("530D30_trap", uint32(r), getU32(u1Buf, 56), getU32(u1Buf, 60), getU32(u2Buf, 56), getU32(u2Buf, 60))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "d36936f8878d6a65a139f887f7490502d9724c21"
	if got != want {
		t.Fatalf("328 hash mismatch: got %s, want %s", got, want)
	}
}
