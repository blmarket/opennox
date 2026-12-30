package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"hash"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testServer331 struct {
	testServer
	h hash.Hash
}

func (s *testServer331) CreateObjectAt(obj, owner server.Obj, pt types.Pointf) {
	var tmp [8]byte
	binary.LittleEndian.PutUint32(tmp[0:4], math.Float32bits(pt.X))
	binary.LittleEndian.PutUint32(tmp[4:8], math.Float32bits(pt.Y))
	s.h.Write([]byte("createAt"))
	s.h.Write(tmp[:])
}

func (s *testServer331) DelayedDelete(obj *server.Object) {
	s.h.Write([]byte("delDel"))
}

func TestSmallLegacyFiles331(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer331{testServer: testServer{s: s}, h: h}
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
	s.Objs.Init(64)
	defer s.Objs.FreeObjects()
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)
	pl := s.Players.NewRaw(1)
	s.Rand.Logic.Reset(99)

	s.Types.Free()
	for _, name := range []string{"SmallFist", "MediumFist", "LargeFist", "ScorchMark", "ScorchMarkSmall", "ScorchMarkLarge"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatalf("ReadObjectType %s: %v", name, err)
		}
	}
	for _, off := range []uintptr{2488624, 2488628, 2488632, 2488636} {
		old := memmap.Uint32(0x5D4594, off)
		*memmap.PtrUint32(0x5D4594, off) = 0
		offCopy := off
		defer func() { *memmap.PtrUint32(0x5D4594, offCopy) = old }()
	}
	oldFlags := noxflags.GetGame()
	defer func() { noxflags.UnsetGame(noxflags.GetGame()); noxflags.SetGame(oldFlags) }()

	putU32 := func(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:off+4], v) }
	putU16 := func(b []byte, off int, v uint16) { binary.LittleEndian.PutUint16(b[off:off+2], v) }
	putF32 := func(b []byte, off int, v float32) { binary.LittleEndian.PutUint32(b[off:off+4], math.Float32bits(v)) }
	getU32 := func(b []byte, off int) uint32 { return binary.LittleEndian.Uint32(b[off : off+4]) }
	getU16 := func(b []byte, off int) uint16 { return binary.LittleEndian.Uint16(b[off : off+2]) }
	rec32 := func(tag string, vals ...uint32) {
		h.Write([]byte(tag))
		var tmp [4]byte
		for _, v := range vals {
			binary.LittleEndian.PutUint32(tmp[:], v)
			h.Write(tmp[:])
		}
	}

	ownerObj := s.Objs.NewObject(s.Types.ByID("SmallFist"))
	ownerBuf := unsafe.Slice((*byte)(ownerObj.CObj()), 768)
	monObj := s.Objs.NewObject(s.Types.ByID("SmallFist"))
	monBuf := unsafe.Slice((*byte)(monObj.CObj()), 768)
	projObj := s.Objs.NewObject(s.Types.ByID("ScorchMark"))
	projBuf := unsafe.Slice((*byte)(projObj.CObj()), 768)

	ownerUD, freeOwnerUD := alloc.Make([]byte{}, 1024)
	defer freeOwnerUD()
	plBuf, freePl := alloc.Make([]byte{}, 2560)
	defer freePl()
	monUD, freeMonUD := alloc.Make([]byte{}, 2560)
	defer freeMonUD()
	binBuf, freeBin := alloc.Make([]byte{}, 512)
	defer freeBin()

	ownerPtr := ownerObj.CObj()
	monPtr := monObj.CObj()
	projPtr := projObj.CObj()

	putU32(ownerBuf, 8, uint32(object.ClassPlayer))
	putF32(ownerBuf, 56, 400.0)
	putF32(ownerBuf, 60, 420.0)
	putU32(ownerBuf, 748, uint32(uintptr(unsafe.Pointer(&ownerUD[0]))))
	putU32(ownerUD, 276, uint32(uintptr(pl.C())))
	_ = plBuf
	putU32(ownerBuf, 516, uint32(uintptr(monPtr))) // owned unit list head

	putU32(monBuf, 8, uint32(object.ClassMonster))
	putF32(monBuf, 56, 500.0)
	putF32(monBuf, 60, 500.0)
	putU16(monBuf, 124, 0)
	putU32(monBuf, 508, uint32(uintptr(ownerPtr)))
	putU32(monBuf, 748, uint32(uintptr(unsafe.Pointer(&monUD[0]))))
	putU32(monUD, 484, uint32(uintptr(unsafe.Pointer(&binBuf[0]))))
	putU32(monUD, 1440, 0x80) // obey orders flag
	putF32(binBuf, 8, 1.0)    // speed > 0 so monsterIsMoveing is true
	binBuf[148] = 'A'         // can shoot

	// --- 1. nox_xxx_orderUnit_533900 & nox_xxx_enactUnitOrder_5339A0 ---
	{
		// Broadcast orders 2 (IDLE), 3 (GUARD), 4 (ESCORT), 5 (HUNT), 99 (default)
		for _, ord := range []int32{2, 3, 4, 5, 99} {
			g331OrderUnit((*nox_object_t)(ownerPtr), nil, ord)
			rec32(fmt.Sprintf("ord_%d", ord), getU32(monUD, 326*4), getU32(monUD, 328*4), getU32(monUD, 360*4), uint32(monUD[544]))
		}
		// Direct order to creature
		g331OrderUnit((*nox_object_t)(ownerPtr), (*nox_object_t)(monPtr), 2)
		rec32("ord_direct", uint32(monUD[544]))
	}

	// --- 2. nox_xxx_mobCalcDir_533CC0 ---
	{
		ptBuf, freePt := alloc.Make([]byte{}, 8)
		defer freePt()
		putF32(ptBuf, 0, 500.0)
		putF32(ptBuf, 4, 600.0)
		g331MobCalcDir((*server.Object)(monPtr), unsafe.Pointer(&ptBuf[0]))
		rec32("calcdir", uint32(getU16(monBuf, 126)))
		g331MobCalcDir(nil, unsafe.Pointer(&ptBuf[0]))
	}

	// --- 3. sub_533EB0 ---
	{
		// Projectile moving toward monPtr from +X (-X velocity)
		putU32(projBuf, 8, uint32(object.ClassMissile))
		putF32(projBuf, 56, 540.0)
		putF32(projBuf, 60, 500.0)
		putF32(projBuf, 72, 540.0)
		putF32(projBuf, 76, 500.0)
		putF32(projBuf, 80, -10.0)
		putF32(projBuf, 84, 0.0)
		putU16(monBuf, 124, 0) // facing +X
		*memmap.PtrUint32(0x5D4594, 2487956) = 0
		*memmap.PtrFloat32(0x5D4594, 2487988) = 1000.0
		g331Sub533EB0(projPtr, monPtr)
		rec32("533EB0", boolU32(memmap.Uint32(0x5D4594, 2487956) == uint32(uintptr(projPtr))), math.Float32bits(memmap.Float32(0x5D4594, 2487988)))
	}

	// --- 4. nox_xxx_projectileTraceHit_537850 & sub_537770 ---
	{
		outHit, freeHit := alloc.Make([]byte{}, 8)
		defer freeHit()
		outNorm, freeNorm := alloc.Make([]byte{}, 16)
		defer freeNorm()

		// Short step (<= 36 sq dist), open space -> no hit (0)
		putF32(projBuf, 56, 500.0)
		putF32(projBuf, 60, 500.0)
		putF32(projBuf, 64, 504.0)
		putF32(projBuf, 68, 500.0)
		putU32(projBuf, 696, g331CollideCbPtr())
		r1 := g331ProjectileTraceHit(projPtr, unsafe.Pointer(&outHit[0]), (*float2)(unsafe.Pointer(&outNorm[0])))
		rec32("trace_short", uint32(uint8(r1)), getU32(outHit, 0), g331GetWallHit())

		// Long step (> 36 sq dist), open space -> multi-step loop, no hit (0)
		putF32(projBuf, 64, 540.0)
		putF32(projBuf, 68, 500.0)
		r2 := g331ProjectileTraceHit(projPtr, unsafe.Pointer(&outHit[0]), (*float2)(unsafe.Pointer(&outNorm[0])))
		rec32("trace_long", uint32(uint8(r2)), getU32(outHit, 0))

		// sub_537770 open space -> initializes SmallFist/MediumFist/LargeFist IDs
		g331ResetCol()
		g331Sub537770((*nox_object_t)(projPtr))
		rec32("537770_open", uint32(g331GetColCalls()), memmap.Uint32(0x5D4594, 2488624))
	}

	// --- 5. nox_xxx_sMakeScorch_537AF0 ---
	{
		posBuf, freePos := alloc.Make([]byte{}, 8)
		defer freePos()
		putF32(posBuf, 0, 300.0)
		putF32(posBuf, 4, 310.0)
		*memmap.PtrUint32(0x5D4594, 2488636) = 1
		*memmap.PtrUint32(0x587000, 276828) = uint32(s.Types.IndByID("ScorchMark"))
		*memmap.PtrUint32(0x587000, 276836) = uint32(s.Types.IndByID("ScorchMarkSmall"))
		*memmap.PtrUint32(0x587000, 276844) = uint32(s.Types.IndByID("ScorchMarkLarge"))

		noxflags.UnsetGame(noxflags.GameFlag(4096))
		g331SMakeScorch(unsafe.Pointer(&posBuf[0]), 0)
		g331SMakeScorch(unsafe.Pointer(&posBuf[0]), 1)
		noxflags.SetGame(noxflags.GameFlag(4096))
		g331SMakeScorch(unsafe.Pointer(&posBuf[0]), 2)
		g331SMakeScorch(unsafe.Pointer(&posBuf[0]), 3) // invalid -> returns
		rec32("scorch_done", 1)
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "fbf4bfef99592a71f0dbf31a8dda408743689820"
	if got != want {
		t.Fatalf("331 hash mismatch: got %s, want %s", got, want)
	}
}
