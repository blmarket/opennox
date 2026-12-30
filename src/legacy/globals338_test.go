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
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapgen"
)

type testServer338 struct {
	testServer
	h hash.Hash
}

func (s *testServer338) CreateObjectAt(obj, owner server.Obj, pt types.Pointf) {
	var tmp [8]byte
	binary.LittleEndian.PutUint32(tmp[0:4], math.Float32bits(pt.X))
	binary.LittleEndian.PutUint32(tmp[4:8], math.Float32bits(pt.Y))
	s.h.Write([]byte("createAt"))
	s.h.Write(tmp[:])
}

func TestSmallLegacyFiles338(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer338{testServer: testServer{s: s}, h: h}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.SetTickRate(30)
	s.NetList.Init()
	defer s.NetList.Free()
	s.Walls.Init()
	defer s.Walls.Free()
	s.Map.Init()
	defer s.Map.Free()
	s.Objs.Init(64)
	defer s.Objs.FreeObjects()
	s.Rand.Logic.Reset(338)

	s.Types.Free()
	for _, name := range []string{"ReleasedSoul", "TestMon338"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatalf("ReadObjectType %s: %v", name, err)
		}
	}
	oldSoulID := memmap.Uint32(0x5D4594, 2489456)
	*memmap.PtrUint32(0x5D4594, 2489456) = 0
	defer func() { *memmap.PtrUint32(0x5D4594, 2489456) = oldSoulID }()

	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	oldBalance := *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr()))
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	defer func() { *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = oldBalance }()
	zArr := balance.Array{30, 60}
	gd.Global["ZombieDeadDuration"] = zArr
	gd.Global[strings.ToLower("ZombieDeadDuration")] = zArr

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

	// --- 1. sub_5435C0 & sub_543620 ---
	{
		cs, freeCs := alloc.CString("hello")
		defer freeCs()
		s1 := g338Sub5435C0(unsafe.Pointer(cs), 1, 2, 3)
		s2 := g338Sub543620(unsafe.Pointer(cs), 99)
		h.Write([]byte("5435C0:" + s1 + "|543620:" + s2))
	}

	// --- 2. sub_542BF0 (empty lists) ---
	{
		r := g338Sub542BF0(1, 2, 3)
		rec32("542BF0_empty", boolU32(r != nil))
	}

	// --- 3. sub_543680 & sub_5437E0 ---
	{
		old356 := g338Get3835356()
		defer g338Set3835356(old356)
		ptBuf, freePt := alloc.Make([]byte{}, 16)
		defer freePt()
		// 3835356 == 255 -> returns 1
		g338Set3835356(255)
		rec32("543680_255", uint32(g338Sub543680(unsafe.Pointer(&ptBuf[0]))))

		// sub_5437E0 out-of-bounds coords (v5 <= 0) -> returns 1
		iBuf, freeI := alloc.Make([]byte{}, 16)
		defer freeI()
		a2Buf, freeA2 := alloc.Make([]byte{}, 32)
		defer freeA2()
		putU32(iBuf, 0, 0)
		putU32(iBuf, 4, 0)
		r := g338Sub5437E0((*mapgen.Int2)(unsafe.Pointer(&iBuf[0])), (*mapgen.TilePlacement)(unsafe.Pointer(&a2Buf[0])), 46)
		rec32("5437E0_oob", uint32(r))
	}

	// --- 4. nox_xxx_mobActionFlee_544760 ---
	{
		monObj := s.Objs.NewObject(s.Types.ByID("TestMon338"))
		monBuf := unsafe.Slice((*byte)(monObj.CObj()), 768)
		monUD, freeMonUD := alloc.Make([]byte{}, 2560)
		defer freeMonUD()
		binBuf, freeBin := alloc.Make([]byte{}, 512)
		defer freeBin()
		enObj := s.Objs.NewObject(s.Types.ByID("TestMon338"))
		enBuf := unsafe.Slice((*byte)(enObj.CObj()), 768)

		putU32(monBuf, 8, uint32(object.ClassMonster))
		putF32(monBuf, 56, 500.0)
		putF32(monBuf, 60, 500.0)
		putU32(monBuf, 748, uint32(uintptr(unsafe.Pointer(&monUD[0]))))
		putU32(monUD, 484, uint32(uintptr(unsafe.Pointer(&binBuf[0]))))

		// Not moving (speed 0) -> pops action
		putF32(binBuf, 8, 0.0)
		r1 := g338MobActionFlee(monObj.CObj())
		rec32("flee_still", uint32(uint8(r1)))

		// Moving + enemy + recent path -> moves
		s.SetFrame(100)
		putF32(binBuf, 8, 2.0)
		putF32(enBuf, 56, 520.0)
		putF32(enBuf, 60, 500.0)
		putU32(monUD, 1196, uint32(uintptr(enObj.CObj())))
		putF32(monUD, 1356, 100.0)
		putU32(monUD, 280, 95)
		putU32(monUD, 8, 2)
		r2 := g338MobActionFlee(monObj.CObj())
		rec32("flee_move", uint32(uint8(r2)), getU32(monUD, 8))
	}

	// --- 5. nox_xxx_mobActionDead1_544D80 & nox_xxx_createReleasedSoul_544E60 ---
	{
		monObj := s.Objs.NewObject(s.Types.ByID("TestMon338"))
		monBuf := unsafe.Slice((*byte)(monObj.CObj()), 768)
		monUD, freeMonUD := alloc.Make([]byte{}, 2560)
		defer freeMonUD()
		binBuf, freeBin := alloc.Make([]byte{}, 512)
		defer freeBin()

		putU32(monBuf, 8, uint32(object.ClassMonster))
		putU32(monBuf, 12, 0x10000) // releases soul on dmgType 14
		putU32(monBuf, 16, 0)
		putF32(monBuf, 56, 500.0)
		putF32(monBuf, 60, 500.0)
		putU16(monBuf, 124, 64)
		putU32(monBuf, 131*4, 14)
		putF32(monBuf, 80, 5.0)
		putU32(monBuf, 748, uint32(uintptr(unsafe.Pointer(&monUD[0]))))
		putU32(monUD, 484, uint32(uintptr(unsafe.Pointer(&binBuf[0]))))
		putU32(binBuf, 232, g338DeathCbPtr())

		g338ResetDeath()
		r := g338MobActionDead1(monObj.CObj())
		rec32("dead1", uint32(uint8(r)), getU32(monBuf, 16), getU32(monBuf, 80), uint32(g338GetDeathCalls()))

		// Direct createReleasedSoul
		g338CreateReleasedSoul(monObj)
		rec32("soul", memmap.Uint32(0x5D4594, 2489456))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "b2c13dd2ba2866eafc6359d7c771729d4936f664"
	if got != want {
		t.Fatalf("338 hash mismatch: got %s, want %s", got, want)
	}
}
