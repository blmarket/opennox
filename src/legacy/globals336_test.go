package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/things"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestSmallLegacyFiles336(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer{s: s}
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

	oldFlags := noxflags.GetGame()
	defer func() { noxflags.UnsetGame(noxflags.GetGame()); noxflags.SetGame(oldFlags) }()
	noxflags.SetGame(noxflags.GameHost)

	s.Types.Free()
	for _, name := range []string{"StreetSneakers", "WizardRobe", "WoodenShield", "SteelShield", "PlateBreast", "LeatherBoots"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatalf("ReadObjectType %s: %v", name, err)
		}
	}
	s.Nox_xxx_equipArmor_415AB0()
	for _, off := range []uintptr{2488712, 2488716} {
		old := memmap.Uint32(0x5D4594, off)
		*memmap.PtrUint32(0x5D4594, off) = 0
		offCopy := off
		defer func() { *memmap.PtrUint32(0x5D4594, offCopy) = old }()
	}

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

	plrObj := s.Objs.NewObject(s.Types.ByID("PlateBreast"))
	plrBuf := unsafe.Slice((*byte)(plrObj.CObj()), 768)
	npcObj := s.Objs.NewObject(s.Types.ByID("PlateBreast"))
	npcBuf := unsafe.Slice((*byte)(npcObj.CObj()), 768)
	sh1Obj := s.Objs.NewObject(s.Types.ByID("WoodenShield"))
	sh1Buf := unsafe.Slice((*byte)(sh1Obj.CObj()), 768)
	sh2Obj := s.Objs.NewObject(s.Types.ByID("SteelShield"))
	sh2Buf := unsafe.Slice((*byte)(sh2Obj.CObj()), 768)
	robeObj := s.Objs.NewObject(s.Types.ByID("WizardRobe"))
	robeBuf := unsafe.Slice((*byte)(robeObj.CObj()), 768)

	udBuf, freeUD := alloc.Make([]byte{}, 2560)
	defer freeUD()
	plBuf, freePl := alloc.Make([]byte{}, int(unsafe.Sizeof(server.Player{})))
	defer freePl()
	npcUD, freeNpcUD := alloc.Make([]byte{}, 2560)
	defer freeNpcUD()
	modifArr, freeModifArr := alloc.Make([]byte{}, 64)
	defer freeModifArr()
	posBuf, freePos := alloc.Make([]byte{}, 16)
	defer freePos()

	plrPtr := plrObj.CObj()
	npcPtr := npcObj.CObj()
	sh1Ptr := sh1Obj.CObj()
	sh2Ptr := sh2Obj.CObj()
	robePtr := robeObj.CObj()

	putU32(plrBuf, 8, uint32(object.ClassPlayer))
	putU32(plrBuf, 36, 1)
	putF32(plrBuf, 56, 500.0)
	putF32(plrBuf, 60, 500.0)
	putU32(plrBuf, 748, uint32(uintptr(unsafe.Pointer(&udBuf[0]))))
	putU32(udBuf, 276, uint32(uintptr(unsafe.Pointer(&plBuf[0]))))
	plBuf[2064] = 1
	plBuf[2251] = 0
	plBuf[2262] = 100

	putU32(npcBuf, 8, uint32(object.ClassMonster))
	putU32(npcBuf, 12, 0x10)
	putU32(npcBuf, 748, uint32(uintptr(unsafe.Pointer(&npcUD[0]))))

	for _, b := range [][]byte{sh1Buf, sh2Buf, robeBuf} {
		putU32(b, 8, 0x2000000) // ClassArmor
		putU32(b, 692, uint32(uintptr(unsafe.Pointer(&modifArr[0]))))
	}
	putU16(sh1Buf, 4, uint16(s.Types.IndByID("WoodenShield")))
	putU32(sh1Buf, 12, 0x2) // shield subclass
	putU16(sh1Buf, 24, 0x10)
	putU16(sh2Buf, 4, uint16(s.Types.IndByID("SteelShield")))
	putU32(sh2Buf, 12, 0x2)
	putU16(sh2Buf, 24, 0x8)
	putU16(robeBuf, 4, uint16(s.Types.IndByID("WizardRobe")))
	putU32(robeBuf, 12, 0x4)
	putU16(robeBuf, 24, 0x2)

	// --- 1. NPC armor equip & dequip ---
	{
		putU32(npcBuf, 504, uint32(uintptr(sh1Ptr)))
		putU32(sh1Buf, 496, uint32(uintptr(sh2Ptr)))
		putU32(sh2Buf, 496, 0)
		r1 := g336NPCEquipArmor(npcPtr, sh1Ptr)
		rec32("npc_eq1", uint32(r1), getU32(sh1Buf, 16))
		// Equip sh2 (same subclass 0x2) -> dequips sh1
		r2 := g336NPCEquipArmor(npcPtr, sh2Ptr)
		rec32("npc_eq2", uint32(r2), getU32(sh1Buf, 16), getU32(sh2Buf, 16))
		// Dequip sh2 via sub_53E430 (dispatches to NPC sub_53E3A0)
		r3 := g336Sub53E430(npcPtr, (*nox_object_t)(sh2Ptr), 1, 1)
		rec32("npc_deq", uint32(r3), getU32(sh2Buf, 16))
		putU32(npcBuf, 504, 0)
		putU32(sh1Buf, 496, 0)
	}

	// --- 2. Player armor equip, dequip, sub_53E600 ---
	{
		putU32(plrBuf, 504, uint32(uintptr(sh1Ptr)))
		putU32(sh1Buf, 496, uint32(uintptr(sh2Ptr)))
		putU32(sh2Buf, 496, 0)
		udBuf[88] = 15 // shield block state

		r1 := g336PlayerEquipArmor(plrPtr, (*nox_object_t)(sh1Ptr), 1, 1)
		rec32("plr_eq1", uint32(r1), getU32(sh1Buf, 16), getU32(plBuf, 0))
		// Equip sh2 (replaces sh1)
		r2 := g336PlayerEquipArmor(plrPtr, (*nox_object_t)(sh2Ptr), 1, 1)
		rec32("plr_eq2", uint32(r2), getU32(sh1Buf, 16), getU32(sh2Buf, 16), getU32(plBuf, 0))
		// Dequip sh2 (resets state 15 -> 13)
		r3 := g336Sub53E430(plrPtr, (*nox_object_t)(sh2Ptr), 1, 1)
		rec32("plr_deq", uint32(r3), getU32(sh2Buf, 16), getU32(plBuf, 0))
		g336Sub53E600(nil)
		g336Sub53E600(plrPtr)
	}

	// --- 3. PickupArmor & DropArmor ---
	{
		noxflags.SetGame(noxflags.GameFlag(4096))
		putU32(plrBuf, 504, 0)
		putU32(sh1Buf, 16, 0)
		putU32(sh2Buf, 16, 0)
		putU32(robeBuf, 16, 0)
		rP1 := g336PickupArmor(plrPtr, sh1Ptr, 0, 1)
		rec32("pick_sh1", uint32(rP1), getU32(sh1Buf, 16))
		rP2 := g336PickupArmor(plrPtr, sh2Ptr, 0, 1)
		rec32("pick_sh2", uint32(rP2), getU32(sh2Buf, 16))
		rP3 := g336PickupArmor(plrPtr, robePtr, 0, 1)
		rec32("pick_robe", uint32(rP3), getU32(robeBuf, 16))

		// Drop armor
		putF32(posBuf, 0, 510.0)
		putF32(posBuf, 4, 510.0)
		rDrop := g336DropArmor((*nox_object_t)(plrPtr), robePtr, (*float2)(unsafe.Pointer(&posBuf[0])))
		rec32("drop_arm", uint32(rDrop))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "d60bc5ab7657c6d971c08a0bf18e88ecd445f508"
	if got != want {
		t.Fatalf("336 hash mismatch: got %s, want %s", got, want)
	}
}

func TestSub53E430ShieldSubclassCheck(t *testing.T) {
	setGameFlags(t, noxflags.GameHost)
	s := newTestServer(t)
	ts := &testServer{s: s}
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

	var setStateCalls []server.PlayerState
	oldSetState := Nox_xxx_playerSetState_4FA020
	Nox_xxx_playerSetState_4FA020 = func(u *server.Object, st server.PlayerState) bool {
		setStateCalls = append(setStateCalls, st)
		return true
	}
	defer func() { Nox_xxx_playerSetState_4FA020 = oldSetState }()

	s.Types.Free()
	for _, name := range []string{"PlateBreast", "SteelShield"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatalf("ReadObjectType %s: %v", name, err)
		}
	}
	s.Nox_xxx_equipArmor_415AB0()

	putU32 := func(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:off+4], v) }
	putU16 := func(b []byte, off int, v uint16) { binary.LittleEndian.PutUint16(b[off:off+2], v) }

	plrObj := s.Objs.NewObject(s.Types.ByID("PlateBreast"))
	plrBuf := unsafe.Slice((*byte)(plrObj.CObj()), 768)
	shObj := s.Objs.NewObject(s.Types.ByID("SteelShield"))
	shBuf := unsafe.Slice((*byte)(shObj.CObj()), 768)

	udBuf, freeUD := alloc.Make([]byte{}, 2560)
	defer freeUD()
	plBuf, freePl := alloc.Make([]byte{}, int(unsafe.Sizeof(server.Player{})))
	defer freePl()
	modifArr, freeModifArr := alloc.Make([]byte{}, 64)
	defer freeModifArr()

	plrPtr := plrObj.CObj()
	shPtr := shObj.CObj()

	putU32(plrBuf, 8, uint32(object.ClassPlayer))
	putU32(plrBuf, 504, uint32(uintptr(shPtr)))
	putU32(plrBuf, 748, uint32(uintptr(unsafe.Pointer(&udBuf[0]))))
	putU32(udBuf, 276, uint32(uintptr(unsafe.Pointer(&plBuf[0]))))
	udBuf[88] = 15 // shield block state

	putU16(shBuf, 4, uint16(s.Types.IndByID("SteelShield")))
	putU32(shBuf, 8, 0x2000000) // ClassArmor
	putU32(shBuf, 496, 0)
	putU32(shBuf, 692, uint32(uintptr(unsafe.Pointer(&modifArr[0]))))

	// Shield (obj_subclass at offset 12 has bit 0x2, field_12 at offset 48 is 0):
	// original binary checks *(byte*)(obj+12) & 2 -> resets state 15 to 13.
	putU32(shBuf, 16, 0x100) // equipped
	putU32(shBuf, 12, 0x2)   // obj_subclass = shield
	putU32(shBuf, 48, 0x0)   // field_12 = 0
	setStateCalls = nil
	if got := g336Sub53E430(plrPtr, (*nox_object_t)(shPtr), 0, 0); got != 1 {
		t.Fatalf("expected dequip to succeed, got %d", got)
	}
	if len(setStateCalls) != 1 || setStateCalls[0] != 13 {
		t.Fatalf("expected playerSetState(13) for shield subclass, got %v", setStateCalls)
	}

	// Non-shield (obj_subclass=0, field_12=0x2): must NOT reset player state.
	putU32(shBuf, 16, 0x100)
	putU32(shBuf, 12, 0x0)
	putU32(shBuf, 48, 0x2)
	setStateCalls = nil
	if got := g336Sub53E430(plrPtr, (*nox_object_t)(shPtr), 0, 0); got != 1 {
		t.Fatalf("expected dequip to succeed, got %d", got)
	}
	if len(setStateCalls) != 0 {
		t.Fatalf("expected no playerSetState call for non-shield, got %v", setStateCalls)
	}
}
