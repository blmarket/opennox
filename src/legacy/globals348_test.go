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
	"github.com/opennox/libs/things"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testServer348 struct {
	testServer
}

func TestSmallLegacyFiles348(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer348{testServer: testServer{s: s}}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.SetTickRate(30)
	s.SetFrame(4000)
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
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)

	oldFlags := noxflags.GetGame()
	defer func() {
		noxflags.UnsetGame(^oldFlags)
		noxflags.SetGame(oldFlags)
	}()
	noxflags.UnsetGame(64 | 8)
	noxflags.SetGame(noxflags.GameHost)

	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	oldBalance := *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr()))
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	defer func() { *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = oldBalance }()
	gd.Global["ForceOfNatureStaffLimit"] = balance.Float(2)
	gd.Global[strings.ToLower("ForceOfNatureStaffLimit")] = balance.Float(2)

	old1568280 := g348GetDword1568280()
	old1568288 := g348GetDword1568288()
	g348SetDword1568280(0)
	g348SetDword1568288(0)
	defer func() {
		g348SetDword1568280(old1568280)
		g348SetDword1568288(old1568288)
	}()
	cmemmap(0x5D4594, 1568284, 16).restored(t)
	*memmap.PtrUint32(0x5D4594, 1568284) = 0
	*memmap.PtrUint32(0x5D4594, 1568292) = 0
	*memmap.PtrUint32(0x5D4594, 1568296) = 0
	cmemmap(0x5D4594, 1568356, 52).restored(t)
	for off := uintptr(1568356); off <= 1568404; off += 4 {
		*memmap.PtrUint32(0x5D4594, off) = 0
	}

	s.Types.Free()
	initZero, freeInitZero := alloc.Make([]byte{}, 256)
	defer freeInitZero()
	useZero, freeUseZero := alloc.Make([]byte{}, 64)
	defer freeUseZero()

	typeNames := []string{
		"TestPotion348", "QuestGoldChest", "QuestGoldPile",
		"DiamondGem", "EmeraldGem", "RubyGem",
		"RewardMarker", "RewardMarkerPlus", "Ankh",
		"RedPotion", "BluePotion", "CurePoisonPotion", "HastePotion",
		"InvisibilityPotion", "ShieldPotion", "VampirismPotion",
		"FireProtectPotion", "ShockProtectPotion", "PoisonProtectPotion",
		"InvulnerabilityPotion", "InfravisionPotion", "InfinitePainWand",
		"TestPlayer348", "TestCrown348", "TestTreasure348", "Quiver",
	}
	for _, name := range typeNames {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatalf("ReadObjectType(%s): %v", name, err)
		}
		ot := s.Types.ByID(name)
		ot.InitDataSize = 256
		ot.InitData = unsafe.Pointer(&initZero[0])
		ot.UseDataSize = 64
		ot.UseData.SetPtr(unsafe.Pointer(&useZero[0]))
	}
	wReady := reflect.ValueOf(&s.Weapons).Elem().FieldByName("ready")
	*(*bool)(unsafe.Pointer(wReady.UnsafeAddr())) = false
	s.Nox_xxx_equipWeapon_4157C0()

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

	// --- 1. nox_xxx_rewardMakePotion_4F1C40 ---
	{
		cmemmap(0x587000, 208176, 40).restored(t)
		tbl := unsafe.Slice((*byte)(memmap.PtrOff(0x587000, 208176)), 40)
		for i := range tbl {
			tbl[i] = 0
		}
		// Empty table -> nil
		if p := g348RewardMakePotion(nil, 2); p != nil {
			t.Fatalf("expected nil on empty potion table")
		}
		rec32("potion_empty", 0)

		potName, freePotName := alloc.CString("TestPotion348")
		defer freePotName()
		potType := s.Types.ByID("TestPotion348")
		tbl[0] = 10
		putU32(tbl, 4, uint32(uintptr(unsafe.Pointer(potName))))
		putU32(tbl, 8, uint32(potType.Ind()))
		tbl[12] = 4 // potion category
		putU32(tbl, 16, 0x1F)

		s.Rand.Logic.Reset(101)
		for _, lvl := range []uint32{0, 2, 4, 8} {
			p := g348RewardMakePotion(nil, lvl)
			if p != nil {
				pBuf := unsafe.Slice((*byte)(p), 768)
				rec32("potion", lvl, 1, uint32(getU16(pBuf, 4)))
			} else {
				rec32("potion", lvl, 0, 0)
			}
		}
	}

	// --- 2. nox_xxx_createGem_4F1D30 & nox_xxx_createGem2_4F1F00 ---
	{
		cmemmap(0x587000, 211136, 40).restored(t)
		ranges := [10]int32{10, 20, 30, 50, 60, 100, 110, 200, 210, 400}
		for i, v := range ranges {
			*memmap.PtrInt32(0x587000, 211136+uintptr(i*4)) = v
		}
		s.Rand.Logic.Reset(202)
		for i := 0; i < 20; i++ {
			lvl := uint32(i % 12)
			var g unsafe.Pointer
			if i%2 == 0 {
				g = g348CreateGem(nil, lvl)
			} else {
				g = g348CreateGem2(nil, lvl)
			}
			if g != nil {
				gBuf := unsafe.Slice((*byte)(g), 768)
				idPtr := unsafe.Pointer(uintptr(getU32(gBuf, 692)))
				gold := uint32(0)
				if idPtr != nil {
					gold = *(*uint32)(idPtr)
				}
				rec32("gem", uint32(i), uint32(getU16(gBuf, 4)), gold)
			} else {
				rec32("gem", uint32(i), 0, 0)
			}
		}
	}

	// --- 3. sub_4F2210 & sub_4F2110 ---
	{
		s.Rand.Logic.Reset(303)
		// Create 4 RewardMarkers (one with bit 1 set), 1 RewardMarkerPlus, 3 RedPotions
		addToList := func(obj *server.Object) {
			obj.ObjNext = s.Objs.List
			s.Objs.List = obj
		}
		var markers [4]unsafe.Pointer
		for i := 0; i < 4; i++ {
			obj := s.Objs.NewObject(s.Types.ByID("RewardMarker"))
			ob := unsafe.Slice((*byte)(obj.CObj()), 768)
			putF32(ob, 56, float32(100+i*10))
			putF32(ob, 60, float32(200+i*10))
			idPtr := unsafe.Pointer(uintptr(getU32(ob, 692)))
			if i == 0 {
				*(*uint8)(unsafe.Add(idPtr, 216)) = 1
			}
			addToList(obj)
			markers[i] = obj.CObj()
		}
		plusObj := s.Objs.NewObject(s.Types.ByID("RewardMarkerPlus"))
		plusBuf := unsafe.Slice((*byte)(plusObj.CObj()), 768)
		putF32(plusBuf, 56, 300)
		putF32(plusBuf, 60, 400)
		addToList(plusObj)

		var pots [3]unsafe.Pointer
		for i := 0; i < 3; i++ {
			obj := s.Objs.NewObject(s.Types.ByID("RedPotion"))
			addToList(obj)
			pots[i] = obj.CObj()
		}

		// Set quest stage = 1 so v28 = 0.5
		cmemmap(0x587000, 202028, 4).restored(t)
		*memmap.PtrUint32(0x587000, 202028) = 1
		r := g348Sub4F2210()
		rec32("sub4F2210", uint32(r))
		for i, m := range markers {
			mb := unsafe.Slice((*byte)(m), 768)
			idPtr := unsafe.Pointer(uintptr(getU32(mb, 692)))
			rec32("m216", uint32(i), uint32(*(*uint8)(unsafe.Add(idPtr, 216))))
		}
		plusIdPtr := unsafe.Pointer(uintptr(getU32(plusBuf, 692)))
		rec32("plus216", uint32(*(*uint8)(unsafe.Add(plusIdPtr, 216))))

		// Now mark bit 0x80 at offset 0 of init_data on two markers and run sub_4F2110
		for i := 0; i < 2; i++ {
			mb := unsafe.Slice((*byte)(markers[i]), 768)
			idPtr := unsafe.Pointer(uintptr(getU32(mb, 692)))
			*(*uint8)(idPtr) = 0x80
		}
		g348Sub4F2110()
		ankhCount := uint32(0)
		ankhType := uint16(s.Types.ByID("Ankh").Ind())
		for _, head := range []*server.Object{s.Objs.List, s.Objs.Pending} {
			for o := head; o != nil; o = o.Next() {
				ob := unsafe.Slice((*byte)(o.CObj()), 768)
				if getU16(ob, 4) == ankhType {
					ankhCount++
				}
			}
		}
		rec32("ankh_count", ankhCount)
	}

	// --- 4. sub_4F2C30 ---
	{
		rec32("4F2C30_nil", uint32(g348Sub4F2C30(nil)))
		nonPlr := s.Objs.NewObject(s.Types.ByID("TestPotion348"))
		rec32("4F2C30_nonplr", uint32(g348Sub4F2C30(nonPlr.CObj())))

		plr := s.Objs.NewObject(s.Types.ByID("TestPlayer348"))
		pb := unsafe.Slice((*byte)(plr.CObj()), 768)
		putU32(pb, 8, uint32(object.ClassPlayer))
		rec32("4F2C30_empty", uint32(g348Sub4F2C30(plr.CObj())))

		// Put 3 InfinitePainWand in inventory (limit is 2 -> should return 0)
		var prev unsafe.Pointer
		for i := 0; i < 3; i++ {
			w := s.Objs.NewObject(s.Types.ByID("InfinitePainWand"))
			wb := unsafe.Slice((*byte)(w.CObj()), 768)
			putU32(wb, 496, uint32(uintptr(prev)))
			prev = w.CObj()
		}
		putU32(pb, 504, uint32(uintptr(prev)))
		rec32("4F2C30_wand3", uint32(g348Sub4F2C30(plr.CObj())))

		// Put 10 RedPotions in inventory (> 9 -> should return 0)
		prev = nil
		for i := 0; i < 10; i++ {
			rp := s.Objs.NewObject(s.Types.ByID("RedPotion"))
			rpb := unsafe.Slice((*byte)(rp.CObj()), 768)
			putU32(rpb, 496, uint32(uintptr(prev)))
			prev = rp.CObj()
		}
		putU32(pb, 504, uint32(uintptr(prev)))
		rec32("4F2C30_pot10", uint32(g348Sub4F2C30(plr.CObj())))
	}

	// --- 5. nox_xxx_playerTryEquip_4F2F70 & nox_xxx_playerTryDequip_4F2FB0 ---
	{
		plr := s.Objs.NewObject(s.Types.ByID("TestPlayer348"))
		item := s.Objs.NewObject(s.Types.ByID("TestPotion348"))
		rec32("try_equip", uint32(g348PlayerTryEquip((*nox_object_t)(plr.CObj()), (*nox_object_t)(item.CObj()))))
		rec32("try_dequip", uint32(g348PlayerTryDequip((*nox_object_t)(plr.CObj()), (*nox_object_t)(item.CObj()))))
	}

	// --- 6. sub_4F3400 (CrownPickup) ---
	{
		oldPickupDef := Nox_xxx_pickupDefault_4F31E0
		Nox_xxx_pickupDefault_4F31E0 = func(who, it *server.Object, a3, a4 int) bool {
			return true
		}
		defer func() { Nox_xxx_pickupDefault_4F31E0 = oldPickupDef }()

		nonPlr := s.Objs.NewObject(s.Types.ByID("TestPotion348"))
		crown := s.Objs.NewObject(s.Types.ByID("TestCrown348"))
		crownUD, freeCrownUD := alloc.Make([]byte{}, 64)
		defer freeCrownUD()
		putU32(crownUD, 4, 99)
		cb := unsafe.Slice((*byte)(crown.CObj()), 768)
		putU32(cb, 748, uint32(uintptr(unsafe.Pointer(&crownUD[0]))))

		r0 := g348Sub4F3400(nonPlr.CObj(), crown.CObj(), 0)
		rec32("crown_nonplr", uint32(r0), getU32(crownUD, 4))

		plr := s.Objs.NewObject(s.Types.ByID("TestPlayer348"))
		pb := unsafe.Slice((*byte)(plr.CObj()), 768)
		putU32(pb, 8, uint32(object.ClassPlayer))
		putU32(pb, 36, 1234) // netCode
		plrUD, freePlrUD := alloc.Make([]byte{}, 512)
		defer freePlrUD()
		putU32(pb, 748, uint32(uintptr(unsafe.Pointer(&plrUD[0]))))
		pl := s.Players.NewRaw(0)
		putU32(plrUD, 276, uint32(uintptr(pl.C())))
		putU32(cb, 8, uint32(object.ClassPickup))

		r1 := g348Sub4F3400(plr.CObj(), crown.CObj(), 0)
		rec32("crown_plr", uint32(r1), getU32(plrUD, 264), getU32(crownUD, 4))
	}

	// --- 7. nox_xxx_pickupTreasure_4F3580 ---
	{
		plr := s.Objs.NewObject(s.Types.ByID("TestPlayer348"))
		pb := unsafe.Slice((*byte)(plr.CObj()), 768)
		putU32(pb, 8, uint32(object.ClassPlayer))
		plrUD, freePlrUD := alloc.Make([]byte{}, 512)
		defer freePlrUD()
		putU32(pb, 748, uint32(uintptr(unsafe.Pointer(&plrUD[0]))))
		pl := s.Players.NewRaw(1)
		plBuf := unsafe.Slice((*byte)(pl.C()), 2200)
		putU32(plBuf, 2152, 0)
		putU32(plBuf, 2156, 0)
		putU32(plrUD, 276, uint32(uintptr(pl.C())))

		tr := s.Objs.NewObject(s.Types.ByID("TestTreasure348"))
		tb := unsafe.Slice((*byte)(tr.CObj()), 768)
		putU32(tb, 8, uint32(object.ClassPickup))

		// Without game flag 64
		r0 := g348PickupTreasure(plr.CObj(), (*nox_object_t)(tr.CObj()), 0)
		rec32("treasure_noflag", uint32(r0))

		// With game flag 64
		noxflags.SetGame(noxflags.GameHost | 64)
		tr2 := s.Objs.NewObject(s.Types.ByID("TestTreasure348"))
		tb2 := unsafe.Slice((*byte)(tr2.CObj()), 768)
		putU32(tb2, 8, uint32(object.ClassPickup))
		r1 := g348PickupTreasure(plr.CObj(), (*nox_object_t)(tr2.CObj()), 0)
		rec32("treasure_flag", uint32(r1), getU32(plBuf, 2152), getU32(plBuf, 2156))
		noxflags.UnsetGame(64 | 8)
	}

	// --- 8. nox_xxx_pickupAmmo_4F3B00 ---
	{
		plr := s.Objs.NewObject(s.Types.ByID("TestPlayer348"))
		pb := unsafe.Slice((*byte)(plr.CObj()), 768)
		putU32(pb, 8, uint32(object.ClassPlayer))
		plrUD, freePlrUD := alloc.Make([]byte{}, 512)
		defer freePlrUD()
		putU32(pb, 748, uint32(uintptr(unsafe.Pointer(&plrUD[0]))))
		pl := s.Players.NewRaw(2)
		putU32(plrUD, 276, uint32(uintptr(pl.C())))

		// Existing ammo in inventory
		invAmmo := s.Objs.NewObject(s.Types.ByID("Quiver"))
		iab := unsafe.Slice((*byte)(invAmmo.CObj()), 768)
		putU32(iab, 8, uint32(object.ClassWeapon)|0x1000000)
		invUse := unsafe.Slice((*byte)(unsafe.Pointer(uintptr(getU32(iab, 736)))), 16)
		invUse[0] = 10 // cur charges
		invUse[1] = 10 // max charges
		invUse[2] = 0
		putU32(pb, 504, uint32(uintptr(invAmmo.CObj())))

		// Picked up ammo matching invAmmo
		newAmmo := s.Objs.NewObject(s.Types.ByID("Quiver"))
		nab := unsafe.Slice((*byte)(newAmmo.CObj()), 768)
		putU32(nab, 8, uint32(object.ClassWeapon))
		newUse := unsafe.Slice((*byte)(unsafe.Pointer(uintptr(getU32(nab, 736)))), 16)
		newUse[0] = 5
		newUse[1] = 5

		r := g348PickupAmmo(plr.CObj(), (*nox_object_t)(newAmmo.CObj()), 0, 0)
		rec32("ammo_stack", uint32(r), uint32(invUse[0]), uint32(invUse[1]))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "11ce5a389b1da155d2aa8db578b350d222be7060"
	if got != want {
		t.Fatalf("348 hash mismatch: got %s, want %s\ntrace: %s", got, want, strings.Join(trace, " "))
	}
}
