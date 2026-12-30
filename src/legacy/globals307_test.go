package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestSmallLegacyFiles307(t *testing.T) {
	h := sha1.New()
	writeU32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}
	writeI32 := func(v int32) { writeU32(uint32(v)) }

	_ = newTestServer(t)

	// 1. nox_xxx_tile_422C10 version < 3 -> 0
	writeI32(ctest_nox_xxx_tile_422C10(2, nil))

	// 2. set_bitmask_flags_from_plus_separated_names_423930
	{
		sA, freeA := alloc.CString("ALPHA")
		defer freeA()
		sB, freeB := alloc.CString("BETA")
		defer freeB()
		sC, freeC := alloc.CString("GAMMA")
		defer freeC()
		allowed, freeAl := alloc.Make([]*byte{}, 4)
		defer freeAl()
		allowed[0] = sA
		allowed[1] = sB
		allowed[2] = sC
		allowed[3] = nil

		mask, freeM := alloc.New(uint32(0))
		defer freeM()

		inNull, freeNull := alloc.CString("NULL")
		defer freeNull()
		ctest_set_bitmask_flags_from_plus_separated_names_423930(inNull, mask, &allowed[0])
		writeU32(*mask)

		inAC, freeAC := alloc.CString("ALPHA+GAMMA")
		defer freeAC()
		ctest_set_bitmask_flags_from_plus_separated_names_423930(inAC, mask, &allowed[0])
		writeU32(*mask)

		inB, freeB2 := alloc.CString("BETA")
		defer freeB2()
		ctest_set_bitmask_flags_from_plus_separated_names_423930(inB, mask, &allowed[0])
		writeU32(*mask)
	}

	// 3. List functions: nox_common_list_append_4258E0, sub_425790 (asc), sub_4257F0 (desc)
	{
		type node struct {
			prev uint32
			next uint32
			val  int32
		}
		head, freeH := alloc.New(node{})
		defer freeH()
		n1, freeN1 := alloc.New(node{val: 30})
		defer freeN1()
		n2, freeN2 := alloc.New(node{val: 10})
		defer freeN2()
		n3, freeN3 := alloc.New(node{val: 20})
		defer freeN3()

		ctest_list_clear_307((*nox_list_item_t)(unsafe.Pointer(head)))
		writeI32(ctest_sub_425790((*nox_list_item_t)(unsafe.Pointer(head)), unsafe.Pointer(n1)))
		writeI32(ctest_sub_425790((*nox_list_item_t)(unsafe.Pointer(head)), unsafe.Pointer(n2)))
		writeI32(ctest_sub_425790((*nox_list_item_t)(unsafe.Pointer(head)), unsafe.Pointer(n3)))
		for it := ctest_list_next_307((*nox_list_item_t)(unsafe.Pointer(head))); it != nil; it = ctest_list_next_307((*nox_list_item_t)(it)) {
			writeI32((*node)(it).val)
		}

		// Descending list
		ctest_list_clear_307((*nox_list_item_t)(unsafe.Pointer(head)))
		n1.prev, n1.next = 0, 0
		n2.prev, n2.next = 0, 0
		n3.prev, n3.next = 0, 0
		ctest_sub_4257F0((*nox_list_item_t)(unsafe.Pointer(head)), unsafe.Pointer(n2))
		ctest_sub_4257F0((*nox_list_item_t)(unsafe.Pointer(head)), unsafe.Pointer(n1))
		ctest_sub_4257F0((*nox_list_item_t)(unsafe.Pointer(head)), unsafe.Pointer(n3))
		for it := ctest_list_next_307((*nox_list_item_t)(unsafe.Pointer(head))); it != nil; it = ctest_list_next_307((*nox_list_item_t)(it)) {
			writeI32((*node)(it).val)
		}
	}

	// 4. sub_425CA0, sub_425F10, nox_xxx_net_4263C0 with game flags cleared
	{
		origFlags := noxflags.GetGame()
		noxflags.ResetGame()
		writeU32(uint32(ctest_sub_425CA0(nil, nil)))
		ctest_sub_425F10(nil)
		writeU32(uint32(ctest_nox_xxx_net_4263C0()))
		noxflags.SetGame(noxflags.GameFlag(0x2000))
		writeU32(uint32(ctest_sub_425CA0(nil, nil)))
		ctest_sub_425F10(nil)
		noxflags.ResetGame()
		noxflags.SetGame(origFlags)
	}

	// 5. nox_xxx_comRemoveEntryAll_427680
	{
		entry, freeE := alloc.CString("test_entry")
		defer freeE()
		writeI32(ctest_nox_xxx_comRemoveEntryAll_427680(entry))
	}

	// 6. sub_427DF0 (point-to-segment projection)
	{
		seg, freeSeg := alloc.Make([]int32{}, 4)
		defer freeSeg()
		seg[0], seg[1], seg[2], seg[3] = 0, 0, 100, 0

		pt, freePt := alloc.Make([]int32{}, 2)
		defer freePt()

		// Inside distance, projects to (50, 0)
		pt[0], pt[1] = 50, 3
		writeI32(ctest_sub_427DF0((*int2)(unsafe.Pointer(&pt[0])), (*int4)(unsafe.Pointer(&seg[0])), 5.0))
		writeI32(pt[0])
		writeI32(pt[1])

		// Too far perpendicularly
		pt[0], pt[1] = 50, 20
		writeI32(ctest_sub_427DF0((*int2)(unsafe.Pointer(&pt[0])), (*int4)(unsafe.Pointer(&seg[0])), 5.0))

		// Past end of segment
		pt[0], pt[1] = 120, 1
		writeI32(ctest_sub_427DF0((*int2)(unsafe.Pointer(&pt[0])), (*int4)(unsafe.Pointer(&seg[0])), 5.0))

		// Before start of segment
		pt[0], pt[1] = -10, 1
		writeI32(ctest_sub_427DF0((*int2)(unsafe.Pointer(&pt[0])), (*int4)(unsafe.Pointer(&seg[0])), 5.0))
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "2b4a3c3d330a124e60eb049f489c921f54f85230"
	if got != want {
		t.Fatalf("hash mismatch:\ngot:  %s\nwant: %s", got, want)
	}
}
