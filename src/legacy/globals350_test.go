package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/things"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type testServer350 struct {
	testServer
}

func TestSmallLegacyFiles350(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer350{testServer: testServer{s: s}}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.SetTickRate(30)
	s.SetFrame(6000)
	s.NetList.Init()
	defer s.NetList.Free()
	s.Walls.Init()
	defer s.Walls.Free()
	s.Map.Init()
	defer s.Map.Free()
	s.Objs.List = nil
	s.Objs.Pending = nil
	s.Objs.Init(128)
	defer func() {
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.FreeObjects()
	}()

	oldCrypt := cryptfile.Global()
	cryptfile.SetGlobal(nil)
	defer func() {
		cryptfile.Close()
		cryptfile.SetGlobal(oldCrypt)
	}()

	oldFlags := noxflags.GetGame()
	defer func() {
		noxflags.UnsetGame(^oldFlags)
		noxflags.SetGame(oldFlags)
	}()
	noxflags.UnsetGame(0x600000)
	noxflags.SetGame(noxflags.GameHost)

	s.Types.Free()
	require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "TestObj350"}))
	ot := s.Types.ByID("TestObj350")

	putU32 := func(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:off+4], v) }
	putU16 := func(b []byte, off int, v uint16) { binary.LittleEndian.PutUint16(b[off:off+2], v) }
	putF32 := func(b []byte, off int, v float32) { binary.LittleEndian.PutUint32(b[off:off+4], math.Float32bits(v)) }
	getU32 := func(b []byte, off int) uint32 { return binary.LittleEndian.Uint32(b[off : off+4]) }
	getU16 := func(b []byte, off int) uint16 { return binary.LittleEndian.Uint16(b[off : off+2]) }
	var trace []string
	rec32 := func(tag string, vals ...uint32) {
		trace = append(trace, fmt.Sprintf("%s=%v", tag, vals))
		h.Write([]byte(tag))
		var tmp [4]byte
		for _, v := range vals {
			binary.LittleEndian.PutUint32(tmp[:], v)
			h.Write(tmp[:])
		}
	}

	tmpDir := t.TempDir()

	newObjWithBufs := func() (unsafe.Pointer, []byte, []byte, []byte, []byte, func()) {
		obj := s.Objs.NewObject(ot)
		ob := unsafe.Slice((*byte)(obj.CObj()), 768)
		idBuf, f1 := alloc.Make([]byte{}, 256)
		cdBuf, f2 := alloc.Make([]byte{}, 256)
		useBuf, f3 := alloc.Make([]byte{}, 320)
		udBuf, f4 := alloc.Make([]byte{}, 256)
		putU32(ob, 692, uint32(uintptr(unsafe.Pointer(&idBuf[0]))))
		putU32(ob, 700, uint32(uintptr(unsafe.Pointer(&cdBuf[0]))))
		putU32(ob, 736, uint32(uintptr(unsafe.Pointer(&useBuf[0]))))
		putU32(ob, 748, uint32(uintptr(unsafe.Pointer(&udBuf[0]))))
		return obj.CObj(), ob, cdBuf, useBuf, udBuf, func() { f4(); f3(); f2(); f1() }
	}

	// --- 1. XFerSpellPagePedistal ---
	{
		p := filepath.Join(tmpDir, "pedestal.bin")
		src, _, scd, _, _, f1 := newObjWithBufs()
		defer f1()
		putU32(scd, 0, 0x12345678)
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.WriteOnly, -1))
		rw := g350XFerSpellPagePedistal((*server.Object)(src))
		cryptfile.Close()

		dst, _, dcd, _, _, f2 := newObjWithBufs()
		defer f2()
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.ReadOnly, -1))
		rr := g350XFerSpellPagePedistal((*server.Object)(dst))
		cryptfile.Close()
		rec32("pedestal", uint32(rw), uint32(rr), getU32(dcd, 0))
	}

	// --- 2. XFerReadable ---
	{
		p := filepath.Join(tmpDir, "readable.bin")
		src, _, _, suse, _, f1 := newObjWithBufs()
		defer f1()
		copy(suse, "HelloNox\x00")
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.WriteOnly, -1))
		rw := g350XFerReadable((*server.Object)(src))
		cryptfile.Close()

		dst, _, _, duse, _, f2 := newObjWithBufs()
		defer f2()
		putU32(duse, 256, 999)
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.ReadOnly, -1))
		rr := g350XFerReadable((*server.Object)(dst))
		cryptfile.Close()
		gotStr := alloc.GoString(&duse[0])
		rec32("readable", uint32(rw), uint32(rr), getU32(duse, 256), uint32(len(gotStr)))
		h.Write([]byte(gotStr))
	}

	// --- 3. XFerExit ---
	{
		p := filepath.Join(tmpDir, "exit.bin")
		src, _, scd, _, _, f1 := newObjWithBufs()
		defer f1()
		copy(scd, "con01a.map\x00")
		putU32(scd, 80, 111)
		putU32(scd, 84, 222)
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.WriteOnly, -1))
		rw := g350XFerExit((*server.Object)(src))
		cryptfile.Close()

		dst, _, dcd, _, _, f2 := newObjWithBufs()
		defer f2()
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.ReadOnly, -1))
		rr := g350XFerExit((*server.Object)(dst))
		cryptfile.Close()
		gotStr := alloc.GoString(&dcd[0])
		rec32("exit", uint32(rw), uint32(rr), getU32(dcd, 80), getU32(dcd, 84), uint32(len(gotStr)))
		h.Write([]byte(gotStr))
	}

	// --- 4. XFerDoor ---
	{
		cmemmap(0x587000, 196184, 64).restored(t)
		*memmap.PtrInt32(0x587000, 196184+8*2) = 10
		*memmap.PtrInt32(0x587000, 196188+8*2) = 20

		p := filepath.Join(tmpDir, "door.bin")
		src, sb, _, _, sud, f1 := newObjWithBufs()
		defer f1()
		putF32(sb, 56, 230.0)
		putF32(sb, 60, 460.0)
		sud[1] = 7
		putU32(sud, 4, 2)  // dir
		putU32(sud, 12, 8) // angle
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.WriteOnly, -1))
		rw := g350XFerDoor((*server.Object)(src))
		cryptfile.Close()

		dst, _, _, _, dud, f2 := newObjWithBufs()
		defer f2()
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.ReadOnly, -1))
		rr := g350XFerDoor((*server.Object)(dst))
		cryptfile.Close()
		rec32("door", uint32(rw), uint32(rr), uint32(dud[1]), getU32(dud, 4), getU32(dud, 8),
			getU32(dud, 12), getU32(dud, 16), getU32(dud, 20), uint32(getU16(dud, 40)))
	}

	// --- 5. unitTriggerXfer ---
	{
		p := filepath.Join(tmpDir, "trigger.bin")
		src, sb, _, _, sud, f1 := newObjWithBufs()
		defer f1()
		putF32(sb, 184, 30.0)
		putF32(sb, 188, 75.0) // > 60 -> clamped to 60 on read
		putU32(sb, 132, 42)
		putU32(sud, 0, 0xABCDEF)
		sud[8] = 3
		sud[9] = 4
		putU32(sud, 16, 0xFFFFFFFF) // script handler at ud+12: index at +4
		putU32(sud, 24, 0xFFFFFFFF) // script handler at ud+20: index at +4
		putU32(sud, 32, 0xFFFFFFFF) // script handler at ud+28: index at +4
		putU32(sud, 44, 11)
		putU32(sud, 48, 22)
		sud[52] = 5
		sud[53] = 6
		for k := 0; k < 6; k++ {
			sud[54+k] = byte(10 + k)
		}
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.WriteOnly, -1))
		rw := g350UnitTriggerXfer((*server.Object)(src))
		cryptfile.Close()

		dst, db, _, _, dud, f2 := newObjWithBufs()
		defer f2()
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.ReadOnly, -1))
		rr := g350UnitTriggerXfer((*server.Object)(dst))
		cryptfile.Close()
		rec32("trigger", uint32(rw), uint32(rr), getU32(db, 184), getU32(db, 188),
			getU32(dud, 0), getU32(dud, 44), getU32(dud, 48),
			uint32(dud[8]), uint32(dud[9]), uint32(dud[52]), uint32(dud[53]),
			uint32(dud[54]), uint32(dud[59]))
	}

	// --- 6. XFerHole ---
	{
		p := filepath.Join(tmpDir, "hole.bin")
		src, _, scd, _, _, f1 := newObjWithBufs()
		defer f1()
		putU32(scd, 4, 0xFFFFFFFF) // script handler at cd+0: index at +4
		putU32(scd, 8, 100)
		putU32(scd, 12, 200)
		putU32(scd, 16, 300)
		putU16(scd, 20, 400)
		putU32(scd, 24, 500)
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.WriteOnly, -1))
		rw := g350XFerHole((*server.Object)(src))
		cryptfile.Close()

		dst, _, dcd, _, _, f2 := newObjWithBufs()
		defer f2()
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.ReadOnly, -1))
		rr := g350XFerHole((*server.Object)(dst))
		cryptfile.Close()
		rec32("hole", uint32(rw), uint32(rr), getU32(dcd, 8), getU32(dcd, 12),
			getU32(dcd, 16), uint32(getU16(dcd, 20)), getU32(dcd, 24))
	}

	// --- 7. XFerTransporter ---
	{
		p := filepath.Join(tmpDir, "transporter.bin")
		src, _, _, _, sud, f1 := newObjWithBufs()
		defer f1()
		putU32(sud, 12, 1) // has target
		putU32(sud, 16, 7777)
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.WriteOnly, -1))
		rw := g350XFerTransporter((*server.Object)(src))
		cryptfile.Close()

		dst, _, _, _, dud, f2 := newObjWithBufs()
		defer f2()
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.ReadOnly, -1))
		rr := g350XFerTransporter((*server.Object)(dst))
		cryptfile.Close()
		rec32("transporter", uint32(rw), uint32(rr), getU32(dud, 16))
	}

	// --- 8. XFerElevator & XFerElevatorShaft ---
	{
		p := filepath.Join(tmpDir, "elev.bin")
		src, _, _, _, sud, f1 := newObjWithBufs()
		defer f1()
		putU32(sud, 8, 123)
		sud[12] = 9
		putU32(sud, 16, 456)
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.WriteOnly, -1))
		rw := g350XFerElevator((*server.Object)(src))
		cryptfile.Close()

		dst, _, _, _, dud, f2 := newObjWithBufs()
		defer f2()
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.ReadOnly, -1))
		rr := g350XFerElevator((*server.Object)(dst))
		cryptfile.Close()
		rec32("elev", uint32(rw), uint32(rr), getU32(dud, 8), uint32(dud[12]), getU32(dud, 16))

		p2 := filepath.Join(tmpDir, "shaft.bin")
		require.NoError(t, cryptfile.OpenGlobal(p2, cryptfile.WriteOnly, -1))
		rw2 := g350XFerElevatorShaft((*server.Object)(src))
		cryptfile.Close()

		dst2, _, _, _, dud2, f3 := newObjWithBufs()
		defer f3()
		require.NoError(t, cryptfile.OpenGlobal(p2, cryptfile.ReadOnly, -1))
		rr2 := g350XFerElevatorShaft((*server.Object)(dst2))
		cryptfile.Close()
		rec32("shaft", uint32(rw2), uint32(rr2), getU32(dud2, 8))
	}

	// --- 9. sub_4F5540 (WriteOnly -> no-op returns 0) ---
	{
		p := filepath.Join(tmpDir, "sub4F5540.bin")
		buf, f1 := alloc.Make([]byte{}, 32)
		defer f1()
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.WriteOnly, -1))
		r := g350Sub4F5540((*server.ScriptCallback)(unsafe.Pointer(&buf[0])))
		cryptfile.Close()
		rec32("sub4F5540", uint32(r))
	}

	// --- 10. XFerMover ---
	{
		p := filepath.Join(tmpDir, "mover.bin")
		src, sb, _, _, sud, f1 := newObjWithBufs()
		defer f1()
		wp1, fw1 := alloc.Make([]byte{}, 8)
		defer fw1()
		wp2, fw2 := alloc.Make([]byte{}, 8)
		defer fw2()
		putU32(wp1, 0, 555)
		putU32(wp2, 0, 666)
		sud[0] = 2
		putU32(sud, 4, 10)
		putU32(sud, 8, 20)
		putU32(sud, 12, uint32(uintptr(unsafe.Pointer(&wp1[0]))))
		putU32(sud, 20, uint32(uintptr(unsafe.Pointer(&wp2[0]))))
		putU32(sud, 32, 30)
		putU32(sb, 544, 40)
		putU32(sb, 548, 50)
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.WriteOnly, -1))
		rw := g350XFerMover((*server.Object)(src))
		cryptfile.Close()

		dst, db, _, _, dud, f2 := newObjWithBufs()
		defer f2()
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.ReadOnly, -1))
		rr := g350XFerMover((*server.Object)(dst))
		cryptfile.Close()
		rec32("mover", uint32(rw), uint32(rr), uint32(dud[0]), getU32(dud, 4), getU32(dud, 8),
			getU32(dud, 16), getU32(dud, 24), getU32(dud, 32), getU32(db, 544), getU32(db, 548))
	}

	// --- 11. XFerGlyph ---
	{
		p := filepath.Join(tmpDir, "glyph.bin")
		src, sb, _, _, _, f1 := newObjWithBufs()
		defer f1()
		sid := unsafe.Slice((*byte)(unsafe.Pointer(uintptr(getU32(sb, 692)))), 64)
		sb[124] = 3
		sid[20] = 0 // 0 spells
		putU32(sid, 28, 70)
		putU32(sid, 32, 80)
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.WriteOnly, -1))
		rw := g350XFerGlyph((*server.Object)(src))
		cryptfile.Close()

		dst, db, _, _, _, f2 := newObjWithBufs()
		defer f2()
		did := unsafe.Slice((*byte)(unsafe.Pointer(uintptr(getU32(db, 692)))), 64)
		putU32(did, 24, 999)
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.ReadOnly, -1))
		rr := g350XFerGlyph((*server.Object)(dst))
		cryptfile.Close()
		rec32("glyph", uint32(rw), uint32(rr), uint32(getU16(db, 124)), uint32(getU16(db, 126)),
			getU32(did, 24), getU32(did, 28), getU32(did, 32))
	}

	// --- 12. XFerInvLight (ReadOnly with flag 0x600000) ---
	{
		p := filepath.Join(tmpDir, "invlight.bin")
		// Build a v60 InvLight file: 2-byte ver (60) + mapReadWriteObjData + 139 bytes light + 4 bytes field36
		src, _, _, _, _, f1 := newObjWithBufs()
		defer f1()
		pBase := filepath.Join(tmpDir, "invlight_base.bin")
		require.NoError(t, cryptfile.OpenGlobal(pBase, cryptfile.WriteOnly, -1))
		require.Equal(t, int32(1), g349MapReadWriteObjData((*nox_object_t)(src), 60))
		cryptfile.Close()
		baseBytes, err := os.ReadFile(pBase)
		require.NoError(t, err)

		var buf []byte
		var ver [2]byte
		binary.LittleEndian.PutUint16(ver[:], 60)
		buf = append(buf, ver[:]...)
		buf = append(buf, baseBytes...)
		// 19 reads totaling 4+4+4+4+12+2+2+4+2+48+16+16+2+2+2+4+2+2+1 = 133 bytes + 4 bytes field36 = 137 bytes
		lightPayload := make([]byte, 137)
		for i := range lightPayload {
			lightPayload[i] = byte((i*7 + 3) & 0xFF)
		}
		buf = append(buf, lightPayload...)
		require.NoError(t, os.WriteFile(p, buf, 0644))

		noxflags.SetGame(0x400000)
		dst, db, _, _, _, f2 := newObjWithBufs()
		defer f2()
		editData, fe := alloc.Make([]byte{}, 2572)
		defer fe()
		putU32(db, 189*4, uint32(uintptr(unsafe.Pointer(&editData[0]))))
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.ReadOnly, -1))
		rr := g350XFerInvLight((*server.Object)(dst))
		cryptfile.Close()
		noxflags.UnsetGame(0x400000)
		rec32("invlight", uint32(rr))
		h.Write(editData[2432:2572])
	}

	// --- 13. XFerSentry ---
	{
		p := filepath.Join(tmpDir, "sentry.bin")
		src, _, _, _, sud, f1 := newObjWithBufs()
		defer f1()
		putU32(sud, 0, 1111)
		putU32(sud, 4, 2222)
		putU32(sud, 8, 3333)
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.WriteOnly, -1))
		rw := g350XFerSentry((*server.Object)(src))
		cryptfile.Close()

		dst, _, _, _, dud, f2 := newObjWithBufs()
		defer f2()
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.ReadOnly, -1))
		rr := g350XFerSentry((*server.Object)(dst))
		cryptfile.Close()
		rec32("sentry", uint32(rw), uint32(rr), getU32(dud, 0), getU32(dud, 4), getU32(dud, 8))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "1239fa576ce02bd9236ef1496c4d2bb506f04904"
	if got != want {
		t.Fatalf("350 hash mismatch: got %s, want %s\ntrace: %s", got, want, strings.Join(trace, " "))
	}
}
