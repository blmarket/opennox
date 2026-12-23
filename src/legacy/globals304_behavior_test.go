package legacy

import (
	"encoding/binary"
	"image"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func setup304Connected(t *testing.T) (*server.Server, *client.Client, []*client.Drawable) {
	t.Helper()
	s := newTestServer(t)
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)
	s.Walls.Init()
	t.Cleanup(func() { s.Walls.Free() })

	cl := &client.Client{Server: s}
	var created []*client.Drawable
	rc := &testClient253{
		c: cl,
		load: func(thingInd int, pos image.Point) *client.Drawable {
			dr, freeDr := alloc.New(client.Drawable{})
			t.Cleanup(freeDr)
			dr.TypeIDVal = uint32(thingInd)
			dr.PosVec = pos
			created = append(created, dr)
			return dr
		},
		del:    func(dr *client.Drawable) {},
		static: func(dr *client.Drawable) {},
	}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })

	oldConn := Nox_client_isConnected
	Nox_client_isConnected = func() bool { return true }
	t.Cleanup(func() { Nox_client_isConnected = oldConn })

	oldFlags := noxflags.GetGame()
	t.Cleanup(func() { noxflags.SetGame(oldFlags) })
	noxflags.UnsetGame(noxflags.GameHost | noxflags.GameFlag(1024) | noxflags.GameFlag(4096))

	return s, cl, created
}

func TestGlobals304PartAPointerBehavior(t *testing.T) {
	s, cl, _ := setup304Connected(t)
	gPlayerPtr := cvar(ctestvar_dword_8531A0_2576()).restored(t)
	gNetCode := cvar(ctestvar_nox_player_netCode_85319C()).restored(t)
	gFade := cvar(ctestvar_nox_client_fadeObjects_80836_304()).restored(t)
	gLocalDr := cmemmap(0x852978, 8, 4).restored(t)
	gWinTime := cvar(ctestvar_dword_5d4594_1200804_304()).restored(t)
	_ = gWinTime

	// Set up active player in server.Players with netcode 42.
	pl := s.Players.NewRaw(42)
	gPlayerPtr.set32(0, uint32(uintptr(unsafe.Pointer(pl))))
	gNetCode.set32(0, 42)

	// Set up a dynamic drawable with netcode 42 and animate draw data.
	dr, freeDr := alloc.New(client.Drawable{})
	defer freeDr()
	dr.NetCode32 = 42
	dr.ObjClass = object.Class(0x40000)
	dr.ObjFlags = object.Flags(0x01000000)
	drawData, freeDD := alloc.Calloc(4, 4)
	defer freeDD()
	stU32(drawData, 12, 1) // DrawData[3] == 1
	dr.DrawFuncPtr = ctestfn_nox_thing_animate_draw()
	dr.DrawData = drawData
	cl.Objs.List1 = dr
	gLocalDr.set32(0, uint32(uintptr(unsafe.Pointer(dr))))

	buf, freeBuf := alloc.Calloc(1, 128)
	defer freeBuf()
	send := func(op byte, payload []byte) int32 {
		b := unsafe.Slice((*byte)(buf), 128)
		clear(b)
		b[0] = op
		copy(b[1:], payload)
		return ctest_nox_xxx_netOnPacketRecvCli_48EA70_switch(0, int32(op), buf, int32(1+len(payload)))
	}

	// Case 50 (MSG_DESTROY_OBJECT): animate_draw with DrawData[3] == 1 returns early (3).
	var p2 [2]byte
	binary.LittleEndian.PutUint16(p2[:], 42)
	if n := send(50, p2[:]); n != 3 {
		t.Fatalf("case 50 returned %d, want 3", n)
	}

	// Case 51 (MSG_OBJECT_IN_SHADOWS): fade=0, animate_draw with DrawData[3] == 1 sets fields 120..122.
	gFade.set32(0, 0)
	if n := send(51, p2[:]); n != 3 {
		t.Fatalf("case 51 returned %d, want 3", n)
	}
	if dr.Field_120 != 1 || dr.Field_121 != 1 || dr.Field_122 != 1 {
		t.Fatalf("case 51 did not set shadow fields: %d %d %d", dr.Field_120, dr.Field_121, dr.Field_122)
	}

	// Case 56 (MSG_DISABLE_OBJECT): ObjClass & 0x40000 clears offset 300 (DrawFuncPtr) and clears 0x01000000 flag.
	if n := send(56, p2[:]); n != 3 {
		t.Fatalf("case 56 returned %d, want 3", n)
	}
	if ldU32(unsafe.Pointer(dr), 300) != 0 || uint32(dr.ObjFlags)&0x01000000 != 0 {
		t.Fatalf("case 56: offset300=0x%x flags=0x%x", ldU32(unsafe.Pointer(dr), 300), dr.ObjFlags)
	}

	// Case 59 & 60 (MSG_OPEN_WALL / MSG_CLOSE_WALL): wall with flag 4 and secret ptr at +28.
	{
		wl := s.Walls.CreateAtGrid(image.Pt(5, 6))
		if wl == nil {
			t.Fatal("CreateAtGrid returned nil")
		}
		wl.Flags4 |= 4
		wl.Field10 = 77
		sec, freeSec := alloc.Calloc(1, 64)
		defer freeSec()
		// nox_wall_secret_t: next at +0, wall at +12 (let's set wall at +12 and also check SecretWallData layout).
		secData, freeSecData := alloc.New(server.SecretWallData{})
		defer freeSecData()
		secData.Wall = wl
		wl.Data = unsafe.Pointer(secData)
		gSecHead := cvar(ctestvar_dword_5d4594_251560_304()).restored(t)
		gSecHead.set32(0, uint32(uintptr(unsafe.Pointer(secData))))

		var p2w [2]byte
		binary.LittleEndian.PutUint16(p2w[:], 77)
		if n := send(59, p2w[:]); n != 3 {
			t.Fatalf("case 59 returned %d, want 3", n)
		}
		if ldU8(unsafe.Pointer(secData), 21) != 3 || ldU8(unsafe.Pointer(secData), 22) != 23 {
			t.Fatalf("case 59 secret wall bytes=(%d,%d) want (3,23)",
				ldU8(unsafe.Pointer(secData), 21), ldU8(unsafe.Pointer(secData), 22))
		}
		if n := send(60, p2w[:]); n != 3 {
			t.Fatalf("case 60 returned %d, want 3", n)
		}
		if ldU8(unsafe.Pointer(secData), 21) != 1 || ldU8(unsafe.Pointer(secData), 22) != 0 {
			t.Fatalf("case 60 secret wall bytes=(%d,%d) want (1,0)",
				ldU8(unsafe.Pointer(secData), 21), ldU8(unsafe.Pointer(secData), 22))
		}
		_ = sec

		// Case 61 & 62 (MSG_CHANGE_OR_ADD_WALL_MAGIC / MSG_REMOVE_WALL_MAGIC) on even-sum grid (6, 8).
		w2 := s.Walls.CreateAtGrid(image.Pt(6, 8))
		if w2 == nil {
			t.Fatal("CreateAtGrid(6,8) returned nil")
		}
		if n := send(61, []byte{0x12, 0x34, 0x56, 6, 8}); n != 6 {
			t.Fatalf("case 61 returned %d, want 6", n)
		}
		if ldU8(unsafe.Pointer(w2), 0) != 0x34 || ldU8(unsafe.Pointer(w2), 1) != 0x12 || ldU8(unsafe.Pointer(w2), 2) != 0x56 {
			t.Fatalf("case 61 bytes=(%x,%x,%x) want (34,12,56)",
				ldU8(unsafe.Pointer(w2), 0), ldU8(unsafe.Pointer(w2), 1), ldU8(unsafe.Pointer(w2), 2))
		}
		if n := send(62, []byte{6, 8}); n != 3 {
			t.Fatalf("case 62 returned %d, want 3", n)
		}
		if s.Walls.GetWallAtGrid(image.Pt(6, 8)) != nil {
			t.Fatal("case 62 did not remove wall at (6,8)")
		}
	}

	// Case 72 (MSG_REPORT_STATS): writes player fields at offsets 2247, 2243, 2235, 2239, 3652, and Level.
	{
		var p13 [13]byte
		binary.LittleEndian.PutUint16(p13[0:], 42)    // netcode
		binary.LittleEndian.PutUint16(p13[2:], 0x1122) // -> +2247
		binary.LittleEndian.PutUint16(p13[4:], 0x3344) // -> +2243
		binary.LittleEndian.PutUint16(p13[6:], 0x5566) // -> +3652 ([1826]*2)
		binary.LittleEndian.PutUint16(p13[8:], 77)     // -> Field2235
		binary.LittleEndian.PutUint16(p13[10:], 88)    // -> Field2239
		p13[12] = 9                                    // -> Level
		if n := send(72, p13[:]); n != 14 {
			t.Fatalf("case 72 returned %d, want 14", n)
		}
		pp := unsafe.Pointer(pl)
		if binary.LittleEndian.Uint32(unsafe.Slice((*byte)(unsafe.Add(pp, 2247)), 4)) != 0x1122 ||
			binary.LittleEndian.Uint32(unsafe.Slice((*byte)(unsafe.Add(pp, 2243)), 4)) != 0x3344 ||
			ldU16(pp, 3652) != 0x5566 || pl.Level != 9 {
			t.Fatalf("case 72 player stats mismatch: +2247=%x +2243=%x +3652=%x level=%d",
				binary.LittleEndian.Uint32(unsafe.Slice((*byte)(unsafe.Add(pp, 2247)), 4)),
				binary.LittleEndian.Uint32(unsafe.Slice((*byte)(unsafe.Add(pp, 2243)), 4)),
				ldU16(pp, 3652), pl.Level)
		}
	}

	// Case 78 (MSG_REPORT_LESSON): updates Lessons, Field2140, Field2144 and checks Settings2[27] when GameFlag10 is set.
	{
		s.SetFrame(555)
		gd := ctest_nox_xxx_cliGamedataGet_416590_304(0)
		orig54 := ldU16(gd, 54)
		t.Cleanup(func() { stU16(gd, 54, orig54) })
		stU16(gd, 54, 10) // threshold at offset 54
		noxflags.SetGame(noxflags.GameFlag(1024))
		var p10 [10]byte
		binary.LittleEndian.PutUint16(p10[0:], 42)
		binary.LittleEndian.PutUint32(p10[2:], 0xFFFFFFFB) // -5 lessons
		binary.LittleEndian.PutUint32(p10[6:], 5)          // < 10
		if n := send(78, p10[:]); n != 11 {
			t.Fatalf("case 78 returned %d, want 11", n)
		}
		if pl.Lessons != -5 || pl.Field2140 != 5 || pl.Field2144 != 555 {
			t.Fatalf("case 78 mismatch: lessons=%d f2140=%d f2144=%d", pl.Lessons, pl.Field2140, pl.Field2144)
		}
		noxflags.UnsetGame(noxflags.GameFlag(1024))
	}

	// Case 85 (MSG_REPORT_TREASURE_COUNT): updates Field2152, Field2156, and frame at +2160.
	{
		s.SetFrame(700)
		stU32(unsafe.Pointer(pl), 2160, 100)
		var p6 [6]byte
		binary.LittleEndian.PutUint16(p6[0:], 42)
		binary.LittleEndian.PutUint16(p6[2:], 3)
		binary.LittleEndian.PutUint16(p6[4:], 10)
		if n := send(85, p6[:]); n != 7 {
			t.Fatalf("case 85 returned %d, want 7", n)
		}
		if pl.Field2152 != 3 || pl.Field2156 != 10 || ldU32(unsafe.Pointer(pl), 2160) != 700 {
			t.Fatalf("case 85 mismatch: f2152=%d f2156=%d +2160=%d", pl.Field2152, pl.Field2156, ldU32(unsafe.Pointer(pl), 2160))
		}
	}

	// Cases 86, 87, 88, 89: early-return path when timestamp <= dword_5d4594_1200804.
	{
		gWinTime.set32(0, 1000)
		var p7 [7]byte
		binary.LittleEndian.PutUint32(p7[3:], 500)
		for _, op := range []byte{86, 87, 88, 89} {
			if n := send(op, p7[:]); n != 8 {
				t.Fatalf("case %d returned %d, want 8", op, n)
			}
		}
	}

	// Case 90 (MSG_REPORT_ENCHANTMENT): writes buff bitmask at offset 124 ([31]*4).
	{
		var p6 [6]byte
		binary.LittleEndian.PutUint16(p6[0:], 42)
		binary.LittleEndian.PutUint32(p6[2:], 0x00001234)
		if n := send(90, p6[:]); n != 7 {
			t.Fatalf("case 90 returned %d, want 7", n)
		}
		if ldU32(unsafe.Pointer(dr), 124) != 0x1234 {
			t.Fatalf("case 90 offset124=0x%x want 0x1234", ldU32(unsafe.Pointer(dr), 124))
		}
	}

	// Case 102 (MSG_REPORT_PLAYER_STATUS): writes status word at offset 120 ([30]*4) of local player drawable.
	{
		var p4 [4]byte
		binary.LittleEndian.PutUint32(p4[:], 0xCAFEBABE)
		if n := send(102, p4[:]); n != 5 {
			t.Fatalf("case 102 returned %d, want 5", n)
		}
		if ldU32(unsafe.Pointer(dr), 120) != 0xCAFEBABE {
			t.Fatalf("case 102 offset120=0x%x want 0xCAFEBABE", ldU32(unsafe.Pointer(dr), 120))
		}
	}

	// Case 109 (MSG_REPORT_LOSE_CREATURE): tests //pointeraudit:ignore high-bit masking & pass-through.
	{
		var p2h [2]byte
		binary.LittleEndian.PutUint16(p2h[:], 0x8000|42)
		if n := send(109, p2h[:]); n != 3 {
			t.Fatalf("case 109 returned %d, want 3", n)
		}
		// High bit in the packet buffer is cleared in-place by case 109.
		if got := binary.LittleEndian.Uint16(unsafe.Slice((*byte)(buf), 3)[1:]); got != 42 {
			t.Fatalf("case 109 did not clear high bit in buffer: got 0x%x want 42", got)
		}
	}
}

func TestGlobals304PartBAndCPointerBehavior(t *testing.T) {
	s, cl, _ := setup304Connected(t)
	gNetCode := cvar(ctestvar_nox_player_netCode_85319C()).restored(t)
	gPlayerPtr := cvar(ctestvar_dword_8531A0_2576()).restored(t)
	_ = gPlayerPtr

	pl := s.Players.NewRaw(55)
	gNetCode.set32(0, 55)

	dr, freeDr := alloc.New(client.Drawable{})
	defer freeDr()
	dr.NetCode32 = 55
	cl.Objs.List1 = dr

	buf, freeBuf := alloc.Calloc(1, 256)
	defer freeBuf()
	send := func(op byte, payload []byte) int32 {
		b := unsafe.Slice((*byte)(buf), 256)
		clear(b)
		b[0] = op
		copy(b[1:], payload)
		return ctest_nox_xxx_netOnPacketRecvCli_48EA70_switch(0, int32(op), buf, int32(1+len(payload)))
	}

	// Case 0x9F (MSG_FX_DELTAZ_SPELL_START): writes Union words 0..3 (frame, float32s from bytes 3,4,5).
	{
		s.SetFrame(900)
		var p5 [5]byte
		binary.LittleEndian.PutUint16(p5[0:], 55)
		p5[2] = 12       // -> Union float32[1]
		p5[3] = 0xFB     // -5 as int8 -> Union float32[2]
		p5[4] = 7        // -> Union float32[3]
		if n := send(0x9F, p5[:]); n != 6 {
			t.Fatalf("case 0x9F returned %d, want 6", n)
		}
		up := unsafe.Pointer(&dr.Union)
		if ldU32(up, 0) != 900 ||
			math.Float32frombits(ldU32(up, 4)) != 12.0 ||
			math.Float32frombits(ldU32(up, 8)) != -5.0 ||
			math.Float32frombits(ldU32(up, 12)) != 7.0 {
			t.Fatalf("case 0x9F union mismatch: %d %v %v %v",
				ldU32(up, 0),
				math.Float32frombits(ldU32(up, 4)),
				math.Float32frombits(ldU32(up, 8)),
				math.Float32frombits(ldU32(up, 12)))
		}
	}

	// Case 0xB3 (MSG_OBELISK_CHARGE): when charge=50 sets frame=8 and clamps offset 308 ([77]*4) from 8 -> 7.
	{
		var p3 [3]byte
		binary.LittleEndian.PutUint16(p3[0:], 55)
		p3[2] = 50
		if n := send(0xB3, p3[:]); n != 4 {
			t.Fatalf("case 0xB3 returned %d, want 4", n)
		}
		if ldU32(unsafe.Pointer(dr), 308) != 7 {
			t.Fatalf("case 0xB3 offset308=%d want 7", ldU32(unsafe.Pointer(dr), 308))
		}
	}

	// Case 0x98 (MSG_FX_GREEN_BOLT): creates drawable and writes Union bytes 0, 1..4, 5..8, 9..12.
	{
		gZap := cmemmap(0x5D4594, 1200844, 4).restored(t)
		gZap.set32(0, 1)
		var p10 [10]byte
		binary.LittleEndian.PutUint16(p10[0:], 100)
		binary.LittleEndian.PutUint16(p10[2:], 200)
		binary.LittleEndian.PutUint16(p10[4:], 300)
		binary.LittleEndian.PutUint16(p10[6:], 400)
		binary.LittleEndian.PutUint16(p10[8:], 15)
		if n := send(0x98, p10[:]); n != 11 {
			t.Fatalf("case 0x98 returned %d, want 11", n)
		}
	}

	// Case 0x8A (smoke/puff): sets ZVal (offset 104 = [52]*2) on created drawables.
	{
		gSmoke := cmemmap(0x5D4594, 1200896, 8).restored(t)
		gSmoke.set32(0, 1)
		gSmoke.set32(4, 2)
		var p4 [4]byte
		binary.LittleEndian.PutUint16(p4[0:], 50)
		binary.LittleEndian.PutUint16(p4[2:], 60)
		if n := send(0x8A, p4[:]); n != 5 {
			t.Fatalf("case 0x8A returned %d, want 5", n)
		}
	}

	// Case 0x9E: invalid subOp returns -1.
	if n := send(0x9E, []byte{99, 0, 0, 0, 0, 0}); n != -1 {
		t.Fatalf("case 0x9E invalid subOp returned %d, want -1", n)
	}

	// Case 0xB0 (MSG_GAME_SETTINGS_2): copies Settings2 words 11 & 12 (offsets 44, 48).
	{
		gd := ctest_nox_xxx_cliGamedataGet_416590_304(0)
		saved := make([]byte, 58)
		copy(saved, unsafe.Slice((*byte)(gd), 58))
		t.Cleanup(func() { copy(unsafe.Slice((*byte)(gd), 58), saved) })
		_ = cmemmap(0x5D4594, 1200708, 58).restored(t)

		prevConn := Nox_client_isConnected
		Nox_client_isConnected = func() bool { return false }
		var p48 [48]byte
		copy(p48[0:], "testmap\x00")
		binary.LittleEndian.PutUint32(p48[36:], 0x11223344) // msg[37:] -> offset 44
		binary.LittleEndian.PutUint32(p48[40:], 0x55667788) // msg[41:] -> offset 48
		n := send(0xB0, p48[:])
		Nox_client_isConnected = prevConn
		if n != 49 {
			t.Fatalf("case 0xB0 returned %d, want 49", n)
		}
		if ldU32(gd, 44) != 0x11223344 || ldU32(gd, 48) != 0x55667788 {
			t.Fatalf("case 0xB0 Settings2 words 11,12 = (%x,%x) want (11223344,55667788)", ldU32(gd, 44), ldU32(gd, 48))
		}
	}

	// Case 0xC4 subOp 0xC: sets player byte 2282.
	{
		var p4 [4]byte
		p4[0] = 0xC
		binary.LittleEndian.PutUint16(p4[1:], 55)
		p4[3] = 0x7B
		if n := send(0xC4, p4[:]); n != 5 {
			t.Fatalf("case 0xC4 subOp 0xC returned %d, want 5", n)
		}
		if ldU8(unsafe.Pointer(pl), 2282) != 0x7B {
			t.Fatalf("case 0xC4 subOp 0xC player+2282=0x%x want 0x7B", ldU8(unsafe.Pointer(pl), 2282))
		}
	}

	// Part C: Case 0xD7 (MSG_REPORT_ALL_LATENCY): writes latency uint16 at player offset 2148 ([1074]*2).
	{
		var p4 [4]byte
		binary.LittleEndian.PutUint16(p4[0:], 55)
		binary.LittleEndian.PutUint16(p4[2:], 123)
		if n := send(0xD7, p4[:]); n != 5 {
			t.Fatalf("case 0xD7 returned %d, want 5", n)
		}
		if ldU16(unsafe.Pointer(pl), 2148) != 123 {
			t.Fatalf("case 0xD7 player+2148=%d want 123", ldU16(unsafe.Pointer(pl), 2148))
		}
	}

	// Part C: Case 0xF0 subOps 4, 0x15, 0x16, 0x17 write player offsets 4816, 4820, 4824, 4825.
	{
		var p4 [4]byte
		p4[0] = 4
		p4[1] = 0x2A
		binary.LittleEndian.PutUint16(p4[2:], 55)
		if n := send(0xF0, p4[:]); n != 5 {
			t.Fatalf("case 0xF0 sub 4 returned %d, want 5", n)
		}
		if ldU8(unsafe.Pointer(pl), 4816) != 0x2A {
			t.Fatalf("case 0xF0 sub 4 player+4816=0x%x want 0x2A", ldU8(unsafe.Pointer(pl), 4816))
		}

		var p7 [7]byte
		p7[0] = 0x15
		binary.LittleEndian.PutUint32(p7[1:], 0x10203040)
		binary.LittleEndian.PutUint16(p7[5:], 55)
		if n := send(0xF0, p7[:]); n != 8 {
			t.Fatalf("case 0xF0 sub 0x15 returned %d, want 8", n)
		}
		if ldU32(unsafe.Pointer(pl), 4820) != 0x10203040 {
			t.Fatalf("case 0xF0 sub 0x15 player+4820=0x%x want 0x10203040", ldU32(unsafe.Pointer(pl), 4820))
		}

		p4[0] = 0x16
		p4[1] = 0x3C
		binary.LittleEndian.PutUint16(p4[2:], 55)
		if n := send(0xF0, p4[:]); n != 5 {
			t.Fatalf("case 0xF0 sub 0x16 returned %d, want 5", n)
		}
		if ldU8(unsafe.Pointer(pl), 4824) != 0x3C {
			t.Fatalf("case 0xF0 sub 0x16 player+4824=0x%x want 0x3C", ldU8(unsafe.Pointer(pl), 4824))
		}

		p4[0] = 0x17
		p4[1] = 0x4D
		binary.LittleEndian.PutUint16(p4[2:], 55)
		if n := send(0xF0, p4[:]); n != 5 {
			t.Fatalf("case 0xF0 sub 0x17 returned %d, want 5", n)
		}
		if ldU8(unsafe.Pointer(pl), 4825) != 0x4D {
			t.Fatalf("case 0xF0 sub 0x17 player+4825=0x%x want 0x4D", ldU8(unsafe.Pointer(pl), 4825))
		}
	}

	// Part C: Case 0xE2 (MSG_INFO_BOOK_DATA): sets UnionEffect.Field_108 on dynamic drawable.
	{
		var p3 [3]byte
		binary.LittleEndian.PutUint16(p3[0:], 55)
		p3[2] = 0x6E
		if n := send(0xE2, p3[:]); n != 4 {
			t.Fatalf("case 0xE2 returned %d, want 4", n)
		}
		if dr.UnionEffect().Field_108 != 0x6E {
			t.Fatalf("case 0xE2 Field_108=0x%x want 0x6E", dr.UnionEffect().Field_108)
		}
	}

	// Part C: Case 0xEE (MSG_VOTE): subOp 6 (3), 7 (2), invalid (-1).
	if n := send(0xEE, []byte{6, 1}); n != 3 {
		t.Fatalf("case 0xEE sub 6 returned %d, want 3", n)
	}
	if n := send(0xEE, []byte{7, 0}); n != 2 {
		t.Fatalf("case 0xEE sub 7 returned %d, want 2", n)
	}
	if n := send(0xEE, []byte{99, 0}); n != -1 {
		t.Fatalf("case 0xEE invalid returned %d, want -1", n)
	}

	// Part C: simple packet-length checks when disconnected vs connected for remaining Part B/C cases.
	oldConn := Nox_client_isConnected
	Nox_client_isConnected = func() bool { return false }
	for _, tc := range []struct {
		op   byte
		want int32
		b1   byte
	}{
		{125, 9, 0}, {0x7E, 12, 0}, {0x7F, 3, 0}, {0x80, 4, 0},
		{0x81, 5, 0}, {0x82, 5, 0}, {0x83, 5, 0}, {0x84, 5, 0},
		{0x93, 6, 0}, {0x95, 9, 0}, {0x96, 5, 0}, {0xA1, 6, 0}, {0xA2, 11, 0},
		{0xA6, 4, 0}, {0xAB, 5, 0}, {0xBD, 2, 0},
		{0xC9, 2, 1}, {0xCA, 3, 0}, {0xCC, 7, 0}, // msg[3] set below
		{0xCD, 3, 0}, {0xCE, 3, 0}, {0xCF, 3, 0}, {0xD1, 3, 0}, {0xD2, 7, 0},
		{0xD3, 13, 0}, {0xD5, 68, 1}, {0xD6, 3, 0}, {0xD8, 6, 0}, {0xD9, 4, 0},
		{0xE8, 3, 0}, {0xE9, 9, 0}, {0xEA, 5, 0}, {0xEB, 2, 0}, {0xED, 2, 0},
	} {
		var p [80]byte
		p[0] = tc.b1
		if tc.op == 0xCC {
			p[2] = 3 // msg[3] = 3 -> returns 3+4 = 7
		}
		if got := send(tc.op, p[:]); got != tc.want {
			t.Errorf("op 0x%02X returned %d, want %d", tc.op, got, tc.want)
		}
	}
	Nox_client_isConnected = oldConn
}
