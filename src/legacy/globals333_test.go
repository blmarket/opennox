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
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestSmallLegacyFiles333(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer{s: s}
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

	oldSetState := Nox_xxx_playerSetState_4FA020
	Nox_xxx_playerSetState_4FA020 = func(u *server.Object, st server.PlayerState) bool {
		h.Write([]byte("setState"))
		h.Write([]byte{byte(st)})
		return true
	}
	defer func() { Nox_xxx_playerSetState_4FA020 = oldSetState }()

	oldCanUse := Nox_xxx_playerClassCanUseItem_57B3D0
	Nox_xxx_playerClassCanUseItem_57B3D0 = func(item *server.Object, cl player.Class) bool { return true }
	defer func() { Nox_xxx_playerClassCanUseItem_57B3D0 = oldCanUse }()

	oldPickDef := Nox_xxx_pickupDefault_4F31E0
	Nox_xxx_pickupDefault_4F31E0 = func(who, it *server.Object, a3, a4 int) bool {
		it.InvNextItem = who.InvFirstItem
		who.InvFirstItem = it
		it.InvHolder = who
		h.Write([]byte("pickDef"))
		return true
	}
	defer func() { Nox_xxx_pickupDefault_4F31E0 = oldPickDef }()

	oldSub413A00 := Sub_413A00
	Sub_413A00 = func(a1 int) {}
	defer func() { Sub_413A00 = oldSub413A00 }()
	oldTicks := PlatformTicks
	PlatformTicks = func() uint64 { return 1000 }
	defer func() { PlatformTicks = oldTicks }()

	oldFlags := noxflags.GetGame()
	defer func() { noxflags.UnsetGame(noxflags.GetGame()); noxflags.SetGame(oldFlags) }()
	noxflags.SetGame(noxflags.GameHost)

	s.Types.Free()
	for _, name := range []string{"Bow", "CrossBow", "Quiver", "Longsword", "GreatSword", "FireStaff"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatalf("ReadObjectType %s: %v", name, err)
		}
	}
	s.Nox_xxx_equipWeapon_4157C0()

	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	oldBalance := *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr()))
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	defer func() { *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = oldBalance }()
	gd.Global["ForceOfNatureStaffLimit"] = balance.Float(1.0)
	gd.Global[strings.ToLower("ForceOfNatureStaffLimit")] = balance.Float(1.0)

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

	plrObj := s.Objs.NewObject(s.Types.ByID("Longsword"))
	plrBuf := unsafe.Slice((*byte)(plrObj.CObj()), 768)
	npcObj := s.Objs.NewObject(s.Types.ByID("Longsword"))
	npcBuf := unsafe.Slice((*byte)(npcObj.CObj()), 768)
	swordObj := s.Objs.NewObject(s.Types.ByID("Longsword"))
	swordBuf := unsafe.Slice((*byte)(swordObj.CObj()), 768)
	bowObj := s.Objs.NewObject(s.Types.ByID("Bow"))
	bowBuf := unsafe.Slice((*byte)(bowObj.CObj()), 768)
	quivObj := s.Objs.NewObject(s.Types.ByID("Quiver"))
	quivBuf := unsafe.Slice((*byte)(quivObj.CObj()), 768)

	udBuf, freeUD := alloc.Make([]byte{}, 2560)
	defer freeUD()
	plBuf, freePl := alloc.Make([]byte{}, 4096)
	defer freePl()
	npcUD, freeNpcUD := alloc.Make([]byte{}, 2560)
	defer freeNpcUD()
	useData, freeUseData := alloc.Make([]byte{}, 256)
	defer freeUseData()
	modifArr, freeModifArr := alloc.Make([]byte{}, 64)
	defer freeModifArr()
	posBuf, freePos := alloc.Make([]byte{}, 16)
	defer freePos()

	plrPtr := plrObj.CObj()
	npcPtr := npcObj.CObj()
	swordPtr := swordObj.CObj()
	bowPtr := bowObj.CObj()
	quivPtr := quivObj.CObj()

	putU32(plrBuf, 8, uint32(object.ClassPlayer))
	putU32(plrBuf, 36, 1)
	putF32(plrBuf, 56, 500.0)
	putF32(plrBuf, 60, 500.0)
	putU32(plrBuf, 748, uint32(uintptr(unsafe.Pointer(&udBuf[0]))))
	putU32(udBuf, 276, uint32(uintptr(unsafe.Pointer(&plBuf[0]))))
	plBuf[2064] = 1
	plBuf[2251] = 0   // Warrior
	plBuf[2262] = 100 // strength

	putU32(npcBuf, 8, uint32(object.ClassMonster))
	putU32(npcBuf, 12, 0x10) // NPC
	putU32(npcBuf, 748, uint32(uintptr(unsafe.Pointer(&npcUD[0]))))

	for _, b := range [][]byte{swordBuf, bowBuf, quivBuf} {
		putU32(b, 8, 0x1000000) // ClassWeapon
		putU32(b, 692, uint32(uintptr(unsafe.Pointer(&modifArr[0]))))
		putU32(b, 736, uint32(uintptr(unsafe.Pointer(&useData[0]))))
	}
	putU16(swordBuf, 4, uint16(s.Types.IndByID("Longsword")))
	putU16(bowBuf, 4, uint16(s.Types.IndByID("Bow")))
	putU32(bowBuf, 12, 0x4)
	putU16(quivBuf, 4, uint16(s.Types.IndByID("Quiver")))
	putU32(quivBuf, 12, 0x2)

	// --- 1. NPC weapon equip & dequip ---
	{
		// Not in inventory -> 0
		rec32("npc_noinv", uint32(g333NPCEquipWeapon(npcPtr, (*nox_object_t)(swordPtr))))
		// Add sword & bow to NPC inventory
		putU32(npcBuf, 504, uint32(uintptr(swordPtr)))
		putU32(swordBuf, 496, uint32(uintptr(bowPtr)))
		putU32(bowBuf, 496, 0)
		// Equip sword
		r1 := g333NPCEquipWeapon(npcPtr, (*nox_object_t)(swordPtr))
		rec32("npc_eq1", uint32(r1), getU32(swordBuf, 16), boolU32(getU32(npcUD, 2064) == uint32(uintptr(swordPtr))))
		// Equip already equipped -> 0
		rec32("npc_eq_dup", uint32(g333NPCEquipWeapon(npcPtr, (*nox_object_t)(swordPtr))))
		// Equip bow -> auto-dequips sword
		r2 := g333NPCEquipWeapon(npcPtr, (*nox_object_t)(bowPtr))
		rec32("npc_eq2", uint32(r2), getU32(swordBuf, 16), getU32(bowBuf, 16))
		// Dequip bow via playerDequipWeapon (dispatches to NPC)
		r3 := g333PlayerDequipWeapon(npcPtr, (*nox_object_t)(bowPtr), 1, 1)
		rec32("npc_deq", uint32(r3), getU32(bowBuf, 16), getU32(npcUD, 2064))
		// Cleanup NPC inv
		putU32(npcBuf, 504, 0)
		putU32(swordBuf, 496, 0)
	}

	// --- 2. Player weapon equip, quiver auto-bow, dequip ---
	{
		putU32(plrBuf, 504, uint32(uintptr(bowPtr)))
		putU32(bowBuf, 496, uint32(uintptr(quivPtr)))
		putU32(quivBuf, 496, uint32(uintptr(swordPtr)))
		putU32(swordBuf, 496, 0)
		udBuf[88] = 1

		// Equip quiver -> auto-equips bow via sub_53A680!
		r1 := g333PlayerEquipWeapon(plrPtr, (*nox_object_t)(quivPtr), 1, 1)
		rec32("plr_eq_quiv", uint32(r1), getU32(bowBuf, 16), getU32(quivBuf, 16), getU32(plBuf, 4))

		// Equip sword -> dequips bow (and quiver via sub_53A0F0)!
		r2 := g333PlayerEquipWeapon(plrPtr, (*nox_object_t)(swordPtr), 1, 1)
		rec32("plr_eq_sword", uint32(r2), getU32(bowBuf, 16), getU32(quivBuf, 16), getU32(swordBuf, 16), getU32(plBuf, 4))

		// Dequip sword
		r3 := g333PlayerDequipWeapon(plrPtr, (*nox_object_t)(swordPtr), 1, 1)
		rec32("plr_deq_sword", uint32(r3), getU32(swordBuf, 16), getU32(udBuf, 104), getU32(plBuf, 4))

		// sub_53A3D0 with nil and valid player
		g333Sub53A3D0(nil)
		g333Sub53A3D0(plrPtr)
		rec32("53A3D0", 1)

		// sub_53A680 when no bow in inv -> 0
		putU32(plrBuf, 504, uint32(uintptr(swordPtr)))
		putU32(swordBuf, 496, 0)
		rec32("53A680_nobow", uint32(g333Sub53A680(plrPtr)))
	}

	// --- 3. sub_53A720, nox_xxx_sendMsgOblivionPickup_53A9C0, nox_xxx_dropWeapon_53AB10 ---
	{
		// Drop sword
		putF32(posBuf, 0, 510.0)
		putF32(posBuf, 4, 510.0)
		putU32(swordBuf, 492, uint32(uintptr(plrPtr))) // inv_holder
		rDrop := g333DropWeapon((*nox_object_t)(plrPtr), (*nox_object_t)(swordPtr), (*float2)(unsafe.Pointer(&posBuf[0])))
		rec32("drop_w", uint32(rDrop))

		// Pickup sword via sub_53A720 (quest mode)
		noxflags.SetGame(noxflags.GameFlag(4096))
		putU32(plrBuf, 504, 0)
		putU32(udBuf, 104, 0)
		putU32(swordBuf, 492, 0)
		rPick := g333Sub53A720(plrPtr, (*nox_object_t)(swordPtr), 0, 1)
		rec32("pick_w", uint32(rPick), boolU32(getU32(udBuf, 104) == uint32(uintptr(swordPtr))))

		// Oblivion pickup messages (halberd 0x800000, heart 0x1000000, weirdling 0x2000000, orb 0x4000000)
		for _, sub := range []uint32{0x800000, 0x1000000, 0x2000000, 0x4000000} {
			putU32(bowBuf, 12, sub)
			putU32(bowBuf, 492, 0)
			putU32(bowBuf, 16, 0)
			rOb := g333OblivionPickup(plrPtr, (*nox_object_t)(bowPtr), 0, 1)
			rec32(fmt.Sprintf("ob_%x", sub), uint32(rOb))
		}
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "94afef4636b4e17619987f39fd0250993192389d"
	if got != want {
		t.Fatalf("333 hash mismatch: got %s, want %s", got, want)
	}
}
