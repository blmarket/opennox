package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server/mapgen"
)

func TestSmallLegacyFiles319(t *testing.T) {
	h := sha1.New()
	writeU32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}

	// 1. sub_502B10 with empty path
	g319Clear502B10Path()
	writeU32(uint32(g319Sub502B10()))

	// 2. sub_502D70 & nox_xxx_mapgenSaveMap_503830 bounds
	g319SetMapgenState(0, 0, 0, 5, nil, nil, nil, nil)
	writeU32(uint32(g319Sub502D70(-1)))
	writeU32(uint32(g319Sub502D70(5)))
	writeU32(uint32(g319MapgenSaveMap(-1)))
	writeU32(uint32(g319MapgenSaveMap(5)))

	// 3. nox_xxx_tileAllocTileInCoordList_5040A0 (LOBYTE(a3)==1 vs 0)
	*memmap.PtrUint32(0x5D4594, 1599560) = 0
	p1 := g319TileAlloc(3, 4, math.Float32frombits(0x00000001))
	p2 := g319TileAlloc(5, 6, math.Float32frombits(0x00000000))
	if p1 == nil || p2 == nil {
		t.Fatalf("tileAlloc returned nil")
	}
	// struct nox_mapgen_tile_item_t:
	// 0: nox_tile_t* tile, 4: float x, 8: float y, 12: uint8 field_12, 16: next, 20: prev
	writeU32(*(*uint32)(unsafe.Add(p1, 4)))
	writeU32(*(*uint32)(unsafe.Add(p1, 8)))
	writeU32(uint32(*(*uint8)(unsafe.Add(p1, 12))))
	writeU32(*(*uint32)(unsafe.Add(p2, 4)))
	writeU32(*(*uint32)(unsafe.Add(p2, 8)))
	writeU32(uint32(*(*uint8)(unsafe.Add(p2, 12))))
	writeU32(*memmap.PtrUint32(0x5D4594, 1599560))
	if g319GetTileListHead() != p2 {
		t.Fatalf("unexpected tile list head")
	}
	if *(*unsafe.Pointer)(unsafe.Add(p2, 16)) != p1 {
		t.Fatalf("unexpected tile list next")
	}
	if *(*unsafe.Pointer)(unsafe.Add(p1, 20)) != p2 {
		t.Fatalf("unexpected tile list prev")
	}
	// Free allocated tiles and reset head
	g319CFree(*(*unsafe.Pointer)(unsafe.Add(p1, 0)))
	g319CFree(p1)
	g319CFree(*(*unsafe.Pointer)(unsafe.Add(p2, 0)))
	g319CFree(p2)
	g319SetMapgenState(0, 0, 0, 5, nil, nil, nil, nil)

	// 4. nox_xxx_tileInit_504150, sub_504330, sub_504560 with empty lists
	*memmap.PtrInt32(0x587000, 229704) = 0
	writeU32(uint32(g319TileInit(10, 20)))
	writeU32(uint32(g319Sub504330(10, 20)))
	writeU32(uint32(g319Sub504560(10, 20)))

	// 5. sub_504980
	sentinel, freeSentinel := alloc.Make([]uint32{}, 1)
	defer freeSentinel()
	sentinel[0] = 0x12345678
	g319SetMapgenState(2, 0, 2, 5, unsafe.Pointer(&sentinel[0]), nil, nil, nil)
	writeU32(uint32(g319Sub504980()))
	g319SetMapgenState(2, 0, 2, 5, nil, nil, nil, nil)
	writeU32(uint32(g319Sub504980()))

	// 6. sub_506870 & sub_5068E0
	obj, freeObj := alloc.Make([]uint32{}, 200)
	defer freeObj()
	objPtr := unsafe.Pointer(&obj[0])
	writeU32(uint32(int32(g319Sub506870(0, 0, nil))))
	*(*uint8)(unsafe.Add(objPtr, 8)) = 0
	// Avoid hashing pointer address bytes: check equality directly
	if g319Sub506870(0, int32(uintptr(objPtr)), nil) != int8(uintptr(objPtr)) {
		t.Fatalf("sub_506870 non-player mismatch")
	}
	*(*uint8)(unsafe.Add(objPtr, 8)) = 4
	if g319Sub506870(99, int32(uintptr(objPtr)), nil) != int8(uintptr(objPtr)) {
		t.Fatalf("sub_506870 default mismatch")
	}
	*memmap.PtrUint32(0x587000, 229980) = 0
	writeU32(uint32(int32(g319Sub506870(0, int32(uintptr(objPtr)), nil))))
	*memmap.PtrUint32(0x587000, 229980) = 33
	writeU32(uint32(int32(g319Sub5068E0(1, int32(uintptr(objPtr)), nil))))
	*memmap.PtrUint32(0x587000, 229980) = 5
	writeU32(uint32(int32(g319Sub5068E0(0, int32(uintptr(objPtr)), nil))))
	writeU32(uint32(int32(g319Sub5068E0(0, 0, objPtr))))

	// 7. sub_509120 across all flags and event codes (with 6291456 flag set)
	g319SetGameFlags(6291456)
	strBuf, freeStrBuf := alloc.Make([]byte{}, 2560)
	defer freeStrBuf()
	obj[189] = 0
	evStr, freeEvStr := alloc.CString("EvTest")
	defer freeEvStr()
	g319Sub509120(objPtr, 14, unsafe.Pointer(evStr))
	obj[189] = uint32(uintptr(unsafe.Pointer(&strBuf[0])))

	setEv := func(flags uint32, code int32, name string) {
		obj[2] = flags
		s, freeS := alloc.CString(name)
		g319Sub509120(objPtr, code, unsafe.Pointer(s))
		freeS()
	}
	setEv(0, 14, "ev14")
	setEv(0x200, 0, "ev200_0")
	setEv(0x200, 1, "ev200_1")
	setEv(0x200, 2, "ev200_2")
	setEv(0x200, 99, "ignored")
	for _, c := range []int32{3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 12} {
		setEv(0x2, c, "ev2_"+string(rune('a'+c)))
	}
	setEv(0x800, 12, "ev800_12")
	setEv(0x800, 5, "ignored")
	for _, c := range []int32{15, 16, 17, 18, 19} {
		setEv(0x20000, c, "ev20k_"+string(rune('a'+c-15)))
	}
	h.Write(strBuf)
	g319UnsetGameFlags(6291456)

	got := hex.EncodeToString(h.Sum(nil))
	const want = "6631b66e54cd26dd1cc0e6b86bf2fc1acc0575c8"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}

func TestPrefabObjectXfer(t *testing.T) {
	obj := newObject(t)
	obj.set32(704, uint32(uintptr(testPrefabXferPtr())))
	var bounds mapgen.Int4
	got := (legacyMapGenHost{}).CallObjectXFer(AsObjectP(obj.ptr(0)), &bounds)
	if got != -7 || bounds.X1 != obj.addr(0) {
		t.Fatalf("xfer returned %d, object %x, want -7 and %x", got, bounds.X1, obj.addr(0))
	}
}
