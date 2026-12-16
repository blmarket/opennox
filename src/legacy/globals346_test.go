package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/balance"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/things"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testServer346 struct {
	testServer
}

func TestSmallLegacyFiles346(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer346{testServer: testServer{s: s}}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.SetTickRate(30)
	s.SetFrame(2000)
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

	oldFlags := noxflags.GetGame()
	defer func() { noxflags.UnsetGame(noxflags.GetGame()); noxflags.SetGame(oldFlags) }()
	noxflags.SetGame(noxflags.GameHost)

	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	oldBalance := *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr()))
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	defer func() { *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = oldBalance }()
	xpArr := balance.Array{0, 100, 300, 600, 1000, 1500, 2100, 2800, 3600, 4500, 5500}
	gd.Global["XPTable"] = xpArr
	gd.Global[strings.ToLower("XPTable")] = xpArr

	bs := s.Players.BaseStats()
	oldBS := *bs
	*bs = server.ClassStats{Health: 75, Mana: 50, Strength: 50, Speed: 80}
	defer func() { *bs = oldBS }()
	cs0 := s.Players.ClassStats(player.Warrior)
	oldCS0 := *cs0
	*cs0 = server.ClassStats{Health: 150, Mana: 60, Strength: 120, Speed: 100}
	defer func() { *cs0 = oldCS0 }()

	cmemmap(0x581450, 10216, 8).restored(t)
	*memmap.PtrFloat64(0x581450, 10216) = 1.0
	cmemmap(0x5D4594, 1568276, 4).restored(t)
	*memmap.PtrUint32(0x5D4594, 1568276) = 0

	s.Types.Free()
	useBuf, freeUseBuf := alloc.Make([]byte{}, 64)
	defer freeUseBuf()
	for _, name := range []string{"TestObj346", "RewardMarkerPlus", "CommonSpellBook", "ConjurerSpellBook", "WizardSpellBook", "FieldGuide"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatalf("ReadObjectType(%s): %v", name, err)
		}
		ot := s.Types.ByID(name)
		ot.UseDataSize = 64
		ot.UseData.SetPtr(unsafe.Pointer(&useBuf[0]))
	}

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

	// --- 1. nox_server_rewardGen_pickRandomSlots_4F0B60 ---
	{
		s.Rand.Logic.Reset(42)
		for lvl := uint32(0); lvl <= 12; lvl++ {
			r := g346PickRandomSlots(lvl)
			rec32("slots", lvl, uint32(r))
		}
	}

	// --- 2. nox_xxx_rewardSpellBook_4F09F0 & nox_xxx_rewardFieldGuide_4F0D20 & activateMarker ---
	{
		s.Rand.Logic.Reset(100)
		marker := s.Objs.NewObject(s.Types.ByID("RewardMarkerPlus"))
		mBuf := unsafe.Slice((*byte)(marker.CObj()), 768)
		initBuf, freeInit := alloc.Make([]byte{}, 256)
		defer freeInit()
		putU32(mBuf, 692, uint32(uintptr(unsafe.Pointer(&initBuf[0]))))

		// Direct SpellBook with custom bitmask
		initBuf[4] = 1
		initBuf[8+5] = 1
		sb := g346RewardSpellBook(marker.CObj(), 2)
		if sb != nil {
			sbBuf := unsafe.Slice((*byte)(sb), 768)
			ud := unsafe.Pointer(uintptr(getU32(sbBuf, 736)))
			rec32("sb1", 1, uint32(*(*byte)(ud)))
		} else {
			rec32("sb1", 0, 0)
		}

		// Direct FieldGuide with custom bitmask
		cmemmap(0x587000, 70500+4*3, 4).restored(t)
		gName, freeGName := alloc.CString("Goblin")
		defer freeGName()
		*memmap.PtrPtr(0x587000, 70500+4*3) = unsafe.Pointer(gName)
		initBuf[4] = 4
		initBuf[151+3] = 1
		fg := g346RewardFieldGuide(marker.CObj(), 2)
		if fg != nil {
			fgBuf := unsafe.Slice((*byte)(fg), 768)
			ud := unsafe.Pointer(uintptr(getU32(fgBuf, 736)))
			rec32("fg1", 1, uint32(*(*byte)(ud)))
		} else {
			rec32("fg1", 0, 0)
		}

		// ActivateMarker with bit 0 (spellbook) enabled, rarity 0 (always drop)
		putU32(initBuf, 0, 1) // reward mask = spellbook
		initBuf[4] = 1
		initBuf[8+5] = 1
		putU32(initBuf, 53*4, 0) // rarity 0
		am := g346ActivateMarker(marker.CObj(), 1)
		if am != nil {
			amBuf := unsafe.Slice((*byte)(am), 768)
			ud := unsafe.Pointer(uintptr(getU32(amBuf, 736)))
			rec32("am1", 1, uint32(*(*byte)(ud)))
		} else {
			rec32("am1", 0, 0)
		}
	}

	// --- 3. playerMakeDefItems, unitInitPlayer, sub_4EFF10 ---
	{
		oldCancelAbils := Nox_xxx_playerCancelAbils_4FC180
		Nox_xxx_playerCancelAbils_4FC180 = func(u *server.Object) {
			rec32("cancelAbils", 1)
		}
		defer func() { Nox_xxx_playerCancelAbils_4FC180 = oldCancelAbils }()

		oldSetState := Nox_xxx_playerSetState_4FA020
		Nox_xxx_playerSetState_4FA020 = func(u *server.Object, st server.PlayerState) bool {
			rec32("setState", uint32(st))
			return true
		}
		defer func() { Nox_xxx_playerSetState_4FA020 = oldSetState }()

		oldAw1 := Nox_xxx_spellAwardAll1_4EFD80
		Nox_xxx_spellAwardAll1_4EFD80 = func(p *server.Player) { rec32("aw1", 1) }
		defer func() { Nox_xxx_spellAwardAll1_4EFD80 = oldAw1 }()

		oldAw2 := Nox_xxx_spellAwardAll2_4EFC80
		Nox_xxx_spellAwardAll2_4EFC80 = func(p *server.Player) { rec32("aw2", 1) }
		defer func() { Nox_xxx_spellAwardAll2_4EFC80 = oldAw2 }()

		oldAw3 := Nox_xxx_spellAwardAll3_4EFE10
		Nox_xxx_spellAwardAll3_4EFE10 = func(p *server.Player) { rec32("aw3", 1) }
		defer func() { Nox_xxx_spellAwardAll3_4EFE10 = oldAw3 }()
		plr := s.Objs.NewObject(s.Types.ByID("TestObj346"))
		plrBuf := unsafe.Slice((*byte)(plr.CObj()), 768)
		plrUD, freePlrUD := alloc.Make([]byte{}, 512)
		defer freePlrUD()
		plBuf, freePl := alloc.Make([]byte{}, 4800)
		defer freePl()
		hpBuf, freeHP := alloc.Make([]byte{}, 24)
		defer freeHP()

		putU32(plrBuf, 8, uint32(object.ClassPlayer))
		putU32(plrBuf, 16, 0x0014C018)
		putF32(plrBuf, 28, 350.0)
		putU32(plrBuf, 556, uint32(uintptr(unsafe.Pointer(&hpBuf[0]))))
		putU32(plrBuf, 748, uint32(uintptr(unsafe.Pointer(&plrUD[0]))))
		putU32(plrUD, 276, uint32(uintptr(unsafe.Pointer(&plBuf[0]))))
		putU16(hpBuf, 0, 40)
		putU16(hpBuf, 4, 100)
		putU16(plrUD, 4, 20)
		putU16(plrUD, 8, 80)
		plBuf[2251] = 0 // warrior
		plBuf[3684] = 3
		putU32(plBuf, 4700, 1) // skip respawn packet weapon-table lookup

		// playerMakeDefItems with a2=1, a3=1
		_ = g346PlayerMakeDefItems(plr.CObj(), 1, 1)
		rec32("defItems", getU32(plrBuf, 16), uint32(getU16(hpBuf, 0)), uint32(getU16(plrUD, 4)), getU32(plBuf, 4700))

		// unitInitPlayer (pl[4700] is already 1)
		_ = g346UnitInitPlayer(plr.CObj())
		rec32("initPlr", uint32(plBuf[3684]), uint32(getU16(hpBuf, 4)))

		// sub_4EFF10
		rFF10 := g346Sub4EFF10(plr.CObj())
		rec32("4EFF10", uint32(rFF10), uint32(plBuf[3684]), getU32(plBuf, 3660), getU32(plBuf, 3664), uint32(getU16(plrUD, 4)))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "6a5de2052aa178fb4a01c82cf11877563cdfa1da"
	if got != want {
		t.Fatalf("346 hash mismatch: got %s, want %s", got, want)
	}
}
