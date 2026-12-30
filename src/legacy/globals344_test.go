package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestSmallLegacyFiles344(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer{s: s}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.SetTickRate(30)
	s.SetFrame(250)
	s.NetList.Init()
	defer s.NetList.Free()
	s.Walls.Init()
	defer s.Walls.Free()
	s.Map.Init()
	defer s.Map.Free()
	s.Objs.Init(64)
	defer s.Objs.FreeObjects()
	s.Rand.Logic.Reset(1337)
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)

	oldFlags := noxflags.GetGame()
	defer func() { noxflags.UnsetGame(noxflags.GetGame()); noxflags.SetGame(oldFlags) }()
	noxflags.SetGame(noxflags.GameHost)

	s.Types.Free()
	for _, name := range []string{"TestObj344", "Crown", "Glyph", "Torch", "Lantern"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatalf("ReadObjectType %s: %v", name, err)
		}
	}

	putU32 := func(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:off+4], v) }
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

	plr := s.Objs.NewObject(s.Types.ByID("TestObj344"))
	plrBuf := unsafe.Slice((*byte)(plr.CObj()), 768)
	plrUD, freePlrUD := alloc.Make([]byte{}, 512)
	defer freePlrUD()
	plBuf, freePl := alloc.Make([]byte{}, 4700)
	defer freePl()
	putU32(plrBuf, 8, uint32(object.ClassPlayer))
	putU32(plrBuf, 36, 7)
	putF32(plrBuf, 56, 500.0)
	putF32(plrBuf, 60, 500.0)
	putU32(plrBuf, 748, uint32(uintptr(unsafe.Pointer(&plrUD[0]))))
	putU32(plrUD, 276, uint32(uintptr(unsafe.Pointer(&plBuf[0]))))

	pos, freePos := alloc.Make([]byte{}, 8)
	defer freePos()
	putF32(pos, 0, 520.0)
	putF32(pos, 4, 500.0)
	outPos, freeOut := alloc.Make([]byte{}, 8)
	defer freeOut()

	attachInv := func(itemBuf []byte, itemPtr unsafe.Pointer) {
		putU32(plrBuf, 504, uint32(uintptr(itemPtr)))
		putU32(itemBuf, 492, uint32(uintptr(plr.CObj())))
		putU32(itemBuf, 496, 0)
		putU32(itemBuf, 500, 0)
	}

	// --- 1. sub_4ED0C0 & nox_xxx_dropDefault_4ED290 ---
	{
		it := s.Objs.NewObject(s.Types.ByID("Torch"))
		itBuf := unsafe.Slice((*byte)(it.CObj()), 768)
		putU32(itBuf, 8, 0x40)
		// Not held by plr -> returns 0
		r0 := g344DropDefault((*nox_object_t)(plr.CObj()), (*nox_object_t)(it.CObj()), (*float2)(unsafe.Pointer(&pos[0])))
		attachInv(itBuf, it.CObj())
		r1 := g344DropDefault((*nox_object_t)(plr.CObj()), (*nox_object_t)(it.CObj()), (*float2)(unsafe.Pointer(&pos[0])))
		rec32("dropDef", uint32(r0), uint32(r1), getU32(itBuf, 492), getU32(plrBuf, 504))
	}

	// --- 2. nox_GlyphDrop_4ED500 & nox_xxx_dropTrap_4ED580 ---
	{
		gl := s.Objs.NewObject(s.Types.ByID("Glyph"))
		glBuf := unsafe.Slice((*byte)(gl.CObj()), 768)
		glData, freeGlData := alloc.Make([]byte{}, 64)
		defer freeGlData()
		putU32(glBuf, 692, uint32(uintptr(unsafe.Pointer(&glData[0]))))
		attachInv(glBuf, gl.CObj())
		negPos, freeNeg := alloc.Make([]byte{}, 8)
		defer freeNeg()
		putF32(negPos, 0, -10.0)
		putF32(negPos, 4, -10.0)
		rGl := g344GlyphDrop(plr.CObj(), gl.CObj(), (*float2)(unsafe.Pointer(&negPos[0])))
		rec32("glyph", uint32(rGl), uint32(getU16(glBuf, 124)), uint32(getU16(glBuf, 126)), getU32(glData, 28), getU32(glData, 32))
	}

	// --- 3. sub_4ED050 & nox_xxx_dropCrown_4ED5E0 ---
	{
		cr := s.Objs.NewObject(s.Types.ByID("Crown"))
		crBuf := unsafe.Slice((*byte)(cr.CObj()), 768)
		crUD, freeCrUD := alloc.Make([]byte{}, 64)
		defer freeCrUD()
		putU32(crBuf, 748, uint32(uintptr(unsafe.Pointer(&crUD[0]))))
		attachInv(crBuf, cr.CObj())
		putU32(plrBuf, 516, uint32(uintptr(cr.CObj())))
		putU32(crBuf, 512, 0)
		g344Sub4ED050(plr.CObj(), unsafe.Pointer(uintptr(0x1234)))
		putU32(plrBuf, 516, 0)
		rec32("crown", getU32(crUD, 4), getU32(crBuf, 492))
	}

	// --- 4. nox_xxx_dropTreasure_4ED710, sub_4EDDE0, nox_xxx_dropFood_4EDE50 ---
	{
		it := s.Objs.NewObject(s.Types.ByID("TestObj344"))
		itBuf := unsafe.Slice((*byte)(it.CObj()), 768)

		attachInv(itBuf, it.CObj())
		rTr := g344DropTreasure(plr.CObj(), (*nox_object_t)(it.CObj()), (*float2)(unsafe.Pointer(&pos[0])))

		attachInv(itBuf, it.CObj())
		rDE := g344Sub4EDDE0((*nox_object_t)(plr.CObj()), (*nox_object_t)(it.CObj()), (*float2)(unsafe.Pointer(&pos[0])))

		attachInv(itBuf, it.CObj())
		rFd := g344DropFood((*nox_object_t)(plr.CObj()), it.CObj(), (*float2)(unsafe.Pointer(&pos[0])))
		rFdNil := g344DropFood(nil, it.CObj(), (*float2)(unsafe.Pointer(&pos[0])))
		rec32("dropMisc", uint32(rTr), uint32(rDE), uint32(rFd), uint32(rFdNil))
	}

	// --- 5. nox_xxx_drop_4ED790, nox_xxx_drop_4ED810, nox_xxx_invForceDropItem_4ED930, sub_4ED970, dropAllItems ---
	{
		g344Sub4ED970(50.0, (*float2)(unsafe.Pointer(&pos[0])), (*float2)(unsafe.Pointer(&outPos[0])))
		rec32("4ED970", getU32(outPos, 0), getU32(outPos, 4))

		it := s.Objs.NewObject(s.Types.ByID("TestObj344"))
		itBuf := unsafe.Slice((*byte)(it.CObj()), 768)
		rNil := g344Drop4ED790((*nox_object_t)(plr.CObj()), nil, (*float2)(unsafe.Pointer(&pos[0])))
		attachInv(itBuf, it.CObj())
		// Distance > 75 -> clamped to 75
		farPos, freeFar := alloc.Make([]byte{}, 8)
		defer freeFar()
		putF32(farPos, 0, 700.0)
		putF32(farPos, 4, 500.0)
		r810 := g344Drop4ED810(plr.CObj(), it.CObj(), unsafe.Pointer(&farPos[0]))

		attachInv(itBuf, it.CObj())
		rForce := g344InvForceDropItem(plr.CObj(), (*nox_object_t)(it.CObj()))

		// dropAllItems on empty inventory
		g344DropAllItems(plr.CObj())
		// dropAllItems with 1 item
		attachInv(itBuf, it.CObj())
		putF32(itBuf, 176, 8.0)
		g344DropAllItems(plr.CObj())
		rec32("dropAll", uint32(rNil), uint32(r810), uint32(rForce), getU32(plrBuf, 504), memmap.Uint32(0x5D4594, 1568252))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "c4764a9598e503246e45d27b461fccd0184654cc"
	if got != want {
		t.Fatalf("344 hash mismatch: got %s, want %s", got, want)
	}
}
