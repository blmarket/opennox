package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestSmallLegacyFiles324(t *testing.T) {
	s := newTestServer(t)
	g := gui.New(nil)
	cl := &client.Client{Server: s, GUI: g}
	oldGetClient := GetClient
	GetClient = func() Client { return &testClient323{testClient253: &testClient253{c: cl}, r: &testRender323{}} }
	defer func() { GetClient = oldGetClient }()

	oldSpellTitle := Nox_xxx_spellTitle_424930
	Nox_xxx_spellTitle_424930 = func(ind int) (string, bool) {
		if ind == 1 {
			return "Fireball", true
		}
		return "", false
	}
	defer func() { Nox_xxx_spellTitle_424930 = oldSpellTitle }()

	h := sha1.New()
	writeU32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}

	// 1. sub_45D7D0 (count 0..20)
	*memmap.PtrUint32(0x5D4594, 1046680) = 0
	p1, freeP1 := alloc.Make([]int32{}, 2)
	defer freeP1()
	p2, freeP2 := alloc.Make([]int32{}, 2)
	defer freeP2()
	p1[0], p1[1] = 10, 20
	p2[0], p2[1] = 30, 40
	writeU32(uint32(g324Sub45D7D0((*int2)(unsafe.Pointer(&p1[0])), (*int2)(unsafe.Pointer(&p2[0])))))
	writeU32(*memmap.PtrUint32(0x5D4594, 1046684))
	writeU32(*memmap.PtrUint32(0x5D4594, 1046688))
	writeU32(*memmap.PtrUint32(0x5D4594, 1046692))
	writeU32(*memmap.PtrUint32(0x5D4594, 1046696))
	*memmap.PtrUint32(0x5D4594, 1046680) = 20
	writeU32(uint32(g324Sub45D7D0((*int2)(unsafe.Pointer(&p1[0])), (*int2)(unsafe.Pointer(&p2[0])))))

	// 2. sub_45D810 (inactive and active)
	w956 := g.NewWindowRaw(nil, 0, 0, 0, 30, 30, nil)
	defer w956.Destroy()
	pack, freePack := alloc.Make([]byte{}, 256)
	defer freePack()
	packPtr := unsafe.Pointer(&pack[0])
	*(*uint32)(unsafe.Add(packPtr, 204)) = uint32(uintptr(packPtr))
	*memmap.PtrUint32(0x5D4594, 1049476) = 0
	*memmap.PtrUint32(0x5D4594, 1046612) = 2

	g324SetGlobals(0, uint32(uintptr(w956.C())), 0, 0, packPtr)
	g324Sub45D810() // inactive
	writeU32(g324Get520())

	g324SetGlobals(0, uint32(uintptr(w956.C())), 1, 0, packPtr)
	g324Sub45D810() // active -> clears 520, hides w956, updates row to 2
	writeU32(g324Get520())
	writeU32(uint32(pack[200]))

	// 3. nox_xxx_book_45DBE0 & nox_xxx_spellKeyPackSetSpell_45DC40
	wSlot := g.NewWindowRaw(nil, 0, 0, 0, 30, 30, nil)
	defer wSlot.Destroy()
	*(*uint32)(unsafe.Add(packPtr, 212)) = uint32(uintptr(wSlot.C()))
	g324Book45DBE0(unsafe.Pointer(uintptr(1)), 1, 0) // a1 != 2
	h.Write(pack[:40])
	g324Book45DBE0(unsafe.Pointer(uintptr(2)), 0, 1) // a1 == 2, a2 == 0
	h.Write(pack[:40])
	g324Book45DBE0(unsafe.Pointer(uintptr(2)), 1, 2) // a1 == 2, a2 == 1
	h.Write(pack[:40])

	// 4. nox_xxx_guiSpellSetCursor_45DF60
	writeU32(uint32(g324SetCursor(0, 0)))
	writeU32(*memmap.PtrUint32(0x5D4594, 1047928))
	writeU32(uint32(g324SetCursor(5, 0)))
	writeU32(*memmap.PtrUint32(0x5D4594, 1047556))
	writeU32(*memmap.PtrUint32(0x5D4594, 1047928))

	// 5. sub_45DFC0
	writeU32(uint32(g324Sub45DFC0(0)))
	a, b := g324GetAbilCursor()
	writeU32(a)
	writeU32(b)
	*memmap.PtrUint32(0x5D4594, 1047764+24*1) = 77
	*memmap.PtrUint32(0x5D4594, 1047764+24*1+4) = 0
	writeU32(uint32(g324Sub45DFC0(1)))
	a, b = g324GetAbilCursor()
	writeU32(a)
	writeU32(b)

	// 6. nox_xxx_clientUpdateButtonRow_45E110 (bounds + valid)
	writeU32(uint32(g324UpdateButtonRow(-1)))
	writeU32(uint32(g324UpdateButtonRow(5)))
	writeU32(uint32(g324UpdateButtonRow(3)))
	writeU32(uint32(pack[200]))
	*memmap.PtrUint32(0x5D4594, 1049476) = 1
	writeU32(uint32(g324UpdateButtonRow(1)))
	writeU32(uint32(pack[200]))
	*memmap.PtrUint32(0x5D4594, 1049476) = 0

	// 7. Null-player guards for reward/disable functions
	g324SetGlobals(0, uint32(uintptr(w956.C())), 1, 0, packPtr)
	g324NetSpellReward(1, 1, 0, 0)
	g324NetGuideReward(1, 0)
	writeU32(uint32(g324Sub45D320(1)))
	writeU32(uint32(g324Sub45D400(1)))

	g324SetGlobals(0, 0, 0, 0, nil)

	got := hex.EncodeToString(h.Sum(nil))
	const want = "94fb67e6ebe7eb92eaafb7c3020d8ffccd3c0c63"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
