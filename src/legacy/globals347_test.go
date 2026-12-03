package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"testing"
	"unsafe"

	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type testServer347 struct {
	testServer
}

func TestSmallLegacyFiles347(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer347{testServer: testServer{s: s}}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.SetTickRate(30)
	s.SetFrame(3000)
	s.Objs.Init(128)
	defer s.Objs.FreeObjects()

	s.Types.Free()
	if err := s.Types.ReadObjectType(&things.Thing{Name: "TestArmor347"}); err != nil {
		t.Fatalf("ReadObjectType armor: %v", err)
	}
	if err := s.Types.ReadObjectType(&things.Thing{Name: "TestWeapon347"}); err != nil {
		t.Fatalf("ReadObjectType weapon: %v", err)
	}
	armorType := s.Types.ByID("TestArmor347")
	weaponType := s.Types.ByID("TestWeapon347")

	// Seed reward item table at 0x587000 + 208176 (3 entries * 20 bytes = 60 bytes)
	cmemmap(0x587000, 208176, 60).restored(t)
	tbl := unsafe.Slice((*byte)(memmap.PtrOff(0x587000, 208176)), 60)
	for i := range tbl {
		tbl[i] = 0
	}
	armorName, freeArmorName := alloc.CString("TestArmor347")
	defer freeArmorName()
	weaponName, freeWeaponName := alloc.CString("TestWeapon347")
	defer freeWeaponName()

	// Entry 0: armor (cat & 2)
	tbl[0] = 10 // weight
	binary.LittleEndian.PutUint32(tbl[4:8], uint32(uintptr(unsafe.Pointer(armorName))))
	binary.LittleEndian.PutUint32(tbl[8:12], uint32(armorType.Ind()))
	tbl[12] = 2 // armor
	binary.LittleEndian.PutUint32(tbl[16:20], 0x1F)

	// Entry 1: weapon (cat & 1)
	tbl[20] = 10 // weight
	binary.LittleEndian.PutUint32(tbl[24:28], uint32(uintptr(unsafe.Pointer(weaponName))))
	binary.LittleEndian.PutUint32(tbl[28:32], uint32(weaponType.Ind()))
	tbl[32] = 1 // weapon
	binary.LittleEndian.PutUint32(tbl[36:40], 0x1F)

	// Zero out modifier table sentinels so we don't depend on uninitialized pointers
	cmemmap(0x587000, 210852, 48).restored(t)
	cmemmap(0x587000, 210708, 48).restored(t)
	cmemmap(0x587000, 210996, 48).restored(t)
	cmemmap(0x587000, 209336, 56).restored(t)
	*memmap.PtrUint32(0x587000, 210856) = 0
	*memmap.PtrUint32(0x587000, 210712) = 0
	*memmap.PtrUint32(0x587000, 211000) = 0
	*memmap.PtrUint32(0x587000, 209344) = 0

	rec32 := func(tag string, vals ...uint32) {
		h.Write([]byte(tag))
		var tmp [4]byte
		for _, v := range vals {
			binary.LittleEndian.PutUint32(tmp[:], v)
			h.Write(tmp[:])
		}
	}

	s.Rand.Logic.Reset(777)
	for _, lvl := range []uint32{0, 2, 4, 6, 8, 10} {
		a := g347RewardMakeArmor(nil, lvl)
		if a != nil {
			aBuf := unsafe.Slice((*byte)(a), 768)
			rec32("armor", lvl, 1, uint32(binary.LittleEndian.Uint16(aBuf[4:6])))
		} else {
			rec32("armor", lvl, 0, 0)
		}

		w := g347RewardMakeWeapon(nil, lvl)
		if w != nil {
			wBuf := unsafe.Slice((*byte)(w), 768)
			rec32("weapon", lvl, 1, uint32(binary.LittleEndian.Uint16(wBuf[4:6])))
		} else {
			rec32("weapon", lvl, 0, 0)
		}
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "900e2525a33200f8def69a84ffb80e971495cda2"
	if got != want {
		t.Fatalf("347 hash mismatch: got %s, want %s", got, want)
	}
}
