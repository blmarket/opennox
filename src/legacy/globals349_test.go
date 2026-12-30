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
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/xfer"
)

type testServer349 struct {
	testServer
}

func TestSmallLegacyFiles349(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer349{testServer: testServer{s: s}}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.SetTickRate(30)
	s.SetFrame(5000)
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
	noxflags.UnsetGame(0x400000 | 0x200000)
	noxflags.SetGame(noxflags.GameHost)

	s.Types.Free()
	for _, name := range []string{"TestObj349A", "TestObj349B"} {
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: name}))
	}

	putU32 := func(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:off+4], v) }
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

	// --- 1. nox_xxx_servMapLoadPlaceObj_4F3F50 ---
	{
		// Allowed with 0x200000 -> CreateAt
		noxflags.SetGame(0x200000)
		obj1 := s.Objs.NewObject(s.Types.ByID("TestObj349A"))
		b1 := unsafe.Slice((*byte)(obj1.CObj()), 768)
		putF32(b1, 56, 100.0)
		putF32(b1, 60, 200.0)
		var offXY [2]int32
		offXY[0] = 50
		offXY[1] = 60
		r1 := g349ServMapLoadPlaceObj((*nox_object_t)(obj1.CObj()), nil, (*xfer.Int2)(unsafe.Pointer(&offXY[0])))
		rec32("place_200000", uint32(r1), getU32(b1, 56), getU32(b1, 60))
		noxflags.UnsetGame(0x200000)

		// Disallowed type (SetAllowed(false)) without 0x400000 -> frees object and returns 0
		s.Types.ByID("TestObj349B").SetAllowed(false)
		obj2 := s.Objs.NewObject(s.Types.ByID("TestObj349B"))
		r2 := g349ServMapLoadPlaceObj((*nox_object_t)(obj2.CObj()), nil, nil)
		rec32("place_disallowed", uint32(r2))
		s.Types.ByID("TestObj349B").SetAllowed(true)
	}

	// --- 2. nox_xxx_readObjectOldVer_4F4170 write + read roundtrip ---
	{
		p := filepath.Join(tmpDir, "oldver.bin")
		src := s.Objs.NewObject(s.Types.ByID("TestObj349A"))
		sb := unsafe.Slice((*byte)(src.CObj()), 768)
		nameCStr, freeName := alloc.CString("OldObj")
		defer freeName()
		putU32(sb, 0, uint32(uintptr(unsafe.Pointer(nameCStr))))
		putU32(sb, 16, 0x01000042) // flags
		putU32(sb, 20, 0x16)       // xstatus
		putU32(sb, 40, 777)        // field 40
		putU32(sb, 44, 888)        // scriptID
		sb[52] = 3                 // team
		putF32(sb, 56, 123.5)
		putF32(sb, 60, 456.25)

		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.WriteOnly, -1))
		rw := g349ReadObjectOldVer(src, 5, 40)
		cryptfile.Close()
		rec32("oldver_w", uint32(rw))

		dst := s.Objs.NewObject(s.Types.ByID("TestObj349A"))
		db := unsafe.Slice((*byte)(dst.CObj()), 768)
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.ReadOnly, -1))
		rr := g349ReadObjectOldVer(dst, 5, 40)
		cryptfile.Close()
		var dstName string
		if np := getU32(db, 0); np != 0 {
			dstName = alloc.GoString((*byte)(unsafe.Pointer(uintptr(np))))
		}
		rec32("oldver_r", uint32(rr), getU32(db, 16), getU32(db, 40), getU32(db, 44),
			uint32(db[52]), getU32(db, 56), getU32(db, 60), getU32(db, 64), getU32(db, 68),
			uint32(len(dstName)))
		h.Write([]byte(dstName))
	}

	// --- 3. nox_xxx_mapReadWriteObjData_4F4530 write + read roundtrip ---
	{
		p := filepath.Join(tmpDir, "objdata.bin")
		src := s.Objs.NewObject(s.Types.ByID("TestObj349A"))
		sb := unsafe.Slice((*byte)(src.CObj()), 768)
		nameCStr, freeName := alloc.CString("NewObj")
		defer freeName()
		putU32(sb, 0, uint32(uintptr(unsafe.Pointer(nameCStr))))
		putU32(sb, 16, 0x01400042) // includes 0x400000 and 0x1000000
		putU32(sb, 20, 0x0A)
		putU32(sb, 40, 321)
		putU32(sb, 44, 654)
		sb[52] = 2
		putF32(sb, 56, 333.5)
		putF32(sb, 60, 444.5)
		putU32(sb, 136, 5120) // timer frame (5120 - 5000 = 120)

		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.WriteOnly, -1))
		rw := g349MapReadWriteObjData((*nox_object_t)(src.CObj()), 60)
		cryptfile.Close()
		rec32("objdata_w", uint32(rw))

		dst := s.Objs.NewObject(s.Types.ByID("TestObj349A"))
		db := unsafe.Slice((*byte)(dst.CObj()), 768)
		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.ReadOnly, -1))
		rr := g349MapReadWriteObjData((*nox_object_t)(dst.CObj()), 60)
		cryptfile.Close()
		var dstName string
		if np := getU32(db, 0); np != 0 {
			dstName = alloc.GoString((*byte)(unsafe.Pointer(uintptr(np))))
		}
		rec32("objdata_r", uint32(rr), getU32(db, 16), getU32(db, 40), getU32(db, 44),
			uint32(db[52]), getU32(db, 56), getU32(db, 60), getU32(db, 128), uint32(len(dstName)))
		h.Write([]byte(dstName))

		// Version > 64 -> returns 0
		pBad := filepath.Join(tmpDir, "badver.bin")
		var badVer [2]byte
		binary.LittleEndian.PutUint16(badVer[:], 65)
		require.NoError(t, os.WriteFile(pBad, badVer[:], 0644))
		require.NoError(t, cryptfile.OpenGlobal(pBad, cryptfile.ReadOnly, -1))
		rBad := g349MapReadWriteObjData((*nox_object_t)(dst.CObj()), 60)
		cryptfile.Close()
		rec32("objdata_badver", uint32(rBad))
	}

	// --- 4. nox_xxx_xfer_4F3E30 ---
	{
		oldXferDef := Nox_xxx_XFerDefault4F49A0
		Nox_xxx_XFerDefault4F49A0 = func(cf *cryptfile.CryptFile, obj *server.Object, a2 unsafe.Pointer) error {
			if g349MapReadWriteObjData((*nox_object_t)(obj.CObj()), 60) == 0 {
				return fmt.Errorf("mapReadWriteObjData failed")
			}
			return nil
		}
		defer func() { Nox_xxx_XFerDefault4F49A0 = oldXferDef }()

		holder := s.Objs.NewObject(s.Types.ByID("TestObj349A"))
		// a3 <= 0 -> returns 1
		rec32("xfer_zero", uint32(g349Xfer(50, (*nox_object_t)(holder.CObj()), 0)))

		// Build a file with 1 inventory item (a1=50 < 60: 1-byte len + name + 4-byte crc + DefaultXfer data)
		p := filepath.Join(tmpDir, "xfer.bin")
		itemSrc := s.Objs.NewObject(s.Types.ByID("TestObj349B"))
		ib := unsafe.Slice((*byte)(itemSrc.CObj()), 768)
		putU32(ib, 40, 999)
		putU32(ib, 44, 555)
		putF32(ib, 56, 12.5)
		putF32(ib, 60, 34.5)

		// First write DefaultXfer data to a buffer by writing with mapReadWriteObjData
		pItem := filepath.Join(tmpDir, "xfer_item.bin")
		require.NoError(t, cryptfile.OpenGlobal(pItem, cryptfile.WriteOnly, -1))
		require.Equal(t, int32(1), g349MapReadWriteObjData((*nox_object_t)(itemSrc.CObj()), 60))
		cryptfile.Close()
		itemBytes, err := os.ReadFile(pItem)
		require.NoError(t, err)

		var buf []byte
		name := "TestObj349B"
		buf = append(buf, byte(len(name)))
		buf = append(buf, []byte(name)...)
		buf = append(buf, 0, 0, 0, 0) // crc placeholder (4 bytes)
		buf = append(buf, itemBytes...)
		require.NoError(t, os.WriteFile(p, buf, 0644))

		require.NoError(t, cryptfile.OpenGlobal(p, cryptfile.ReadOnly, -1))
		rx := g349Xfer(50, (*nox_object_t)(holder.CObj()), 1)
		cryptfile.Close()
		hb := unsafe.Slice((*byte)(holder.CObj()), 768)
		invPtr := unsafe.Pointer(uintptr(getU32(hb, 504)))
		invTyp := uint32(0)
		invF40 := uint32(0)
		if invPtr != nil {
			invB := unsafe.Slice((*byte)(invPtr), 768)
			invTyp = uint32(getU16(invB, 4))
			invF40 = getU32(invB, 40)
		}
		rec32("xfer_read", uint32(rx), invTyp, invF40)
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "44f8b633850ef2726d0a723e5997896e08dd1a9b"
	if got != want {
		t.Fatalf("349 hash mismatch: got %s, want %s\ntrace: %s", got, want, strings.Join(trace, " "))
	}
}
