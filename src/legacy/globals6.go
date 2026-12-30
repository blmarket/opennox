package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of GAME3.c to GAME5_2.c (and some others) that use globals, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

func nox_gui_getWindowOffs_46AA20(win *nox_window, px, py *uint32) int32 {
	if win == nil {
		*px = 0
		*py = 0
		return -2
	}
	*px = uint32(win.off_x)
	*py = uint32(win.off_y)
	return 0
}

func sub_479680() { dword_5d4594_1098616 = 0 }

func sub_4A28B0() int32 { return bool2Cint(dword_5d4594_1307716 != 0) }

func sub_4A28C0(a1 int32) int32 {
	if int32(a1) >= int32(dword_5d4594_1307720) {
		return 0
	}
	return int32(memmap.Uint32(0x5D4594, uintptr(uint32(1307316+4*a1))))
}

func sub_4A7A60(a1 int32) int32 {
	dword_587000_171388 = uint32(a1)
	return a1
}

func nox_xxx_spriteScanForShield_4B81E0(a1 *client.Drawable, a2 int32) {
	// Sets dword_5d4594_1313788 if the drawable a1 is of a type of the 9 at 0x5D4594+1313748 and
	// has the value at a2.
	types := memmap.PtrT[[9]uint32](0x5D4594, 1313748)
	d := a1
	for _, typ := range types {
		if d.TypeIDVal == typ && d.UnionEffect().Field_108 == *(*uint32)(intPtr(a2)) {
			dword_5d4594_1313788 = 1
		}
	}
}

func sub_4BFD30() int32 { return int32(dword_5d4594_1319056) }

func sub_4C05F0(a1, a2 int32) int32 {
	dword_5d4594_1319264 = uint32(a1)
	dword_5d4594_1319260 = uint32(a2)
	return a1
}

func sub_4C12C0() int32 { return int32(dword_5d4594_1320964) }

func sub_4C5020(a1 int32) int32 {
	// Adds the pair of the ints at a1+1 to the 32 at 0x5D4594+1321540.
	type pairPkt6 struct {
		_ byte
		A [4]byte
		B [4]byte
	}
	res := int32(dword_5d4594_1321800)
	if res < 32 {
		res++
		pkt := (*pairPkt6)(intPtr(a1))
		*memmap.PtrUint32(0x5D4594, uintptr(uint32(1321532+8*res))) = binary.LittleEndian.Uint32(pkt.A[:])
		*memmap.PtrUint32(0x5D4594, uintptr(uint32(1321536+8*res))) = binary.LittleEndian.Uint32(pkt.B[:])
		dword_5d4594_1321800 = uint32(res)
	}
	return res
}

func sub_4C5050() { dword_5d4594_1321800 = 0 }

func nox_common_maplist_first_4D09B0() *nox_map_list_item {
	return (*nox_map_list_item)(unsafe.Pointer(nox_common_list_getFirstSafe_425890(&nox_common_maplist)))
}

func sub_4D71E0(a1 int32) int32 {
	dword_5d4594_1556136 = uint32(a1)
	return a1
}

func sub_4D72D0(a1 int32) int32 {
	res := dword_5d4594_1556128
	*memmap.PtrUint32(0x5D4594, 1556132) = uint32(res)
	dword_5d4594_1556128 = uint32(a1)
	return int32(res)
}

func nox_server_netCodeCache_nextUnused_4ECEF0() int32 {
	res := netCodeCache.firstFreeObject
	if res == 0 {
		return 0
	}
	netCodeCache.firstFreeObject = (*netCodeCacheEntry)(intPtr(int32(res))).prev
	return int32(res)
}

func sub_5049D0() unsafe.Pointer { return dword_5d4594_1599540 }

func nox_xxx_voteAddMB_506AD0(a1 *nox_vote_t) int32 {
	a1.prev = nil
	a1.next = (*nox_vote_t)(intPtr(int32(dword_5d4594_1599656)))
	if a1.next != nil {
		a1.next.prev = a1
	}
	dword_5d4594_1599656 = uint32(uintptr(unsafe.Pointer(a1)))
	return int32(uintptr(unsafe.Pointer(a1)))
}

func sub_5071C0() int32 { return bool2Cint(dword_5d4594_1599656 != 0) }

func sub_50E110(a1 *nox_spawn_t) int32 {
	a1.prev = nil
	a1.next = (*nox_spawn_t)(intPtr(int32(dword_5d4594_2386212)))
	if a1.next != nil {
		a1.next.prev = a1
	}
	dword_5d4594_2386212 = uint32(uintptr(unsafe.Pointer(a1)))
	return int32(uintptr(unsafe.Pointer(a1)))
}

func sub_510E50() { dword_5d4594_2386564 = 0 }

func sub_512E80(a1 *uint16) int32 {
	// Adds the string to the 1024 of the script at 0x973F18+26664.
	v := dword_5d4594_1599628
	if int32(v) < 1024 {
		*memmap.PtrUint32(0x973F18, uintptr(uint32(26664+4*v))) = uint32(uintptr(unsafe.Pointer(a1)))
		v++
		dword_5d4594_1599628 = v
	}
	return int32(v - 1)
}

func sub_537740() int32 { return int32(dword_5d4594_2488604) }

func sub_537760() uint32 {
	if dword_5d4594_2488620 == 0 {
		return 0
	}
	return uint32(uintptr(memmap.PtrOff(0x5D4594, 2488612)))
}

func nox_xxx_tileCheckByte3_544070(a1 int32) int32 {
	if a1 < 0 || int32(a1) >= int32(dword_5d4594_251572) {
		return 0
	}
	dword_5d4594_3835356 = uint32(a1)
	dword_5d4594_2489436 = 1
	return 1
}

func nox_xxx_tileCheckByte4_5440A0(a1 int32) int32 {
	if dword_5d4594_2489436 == 0 {
		return 1
	}
	if int32(dword_5d4594_3835356) == -1 || a1 < 0 || int32(a1) >= int32(memmap.Uint16(0x85B3FC, uintptr(uint32(28688+60*a1)))) {
		return 0
	}
	dword_5d4594_3835360 = uint32(a1)
	return 1
}

func sub_548830(a1 int32) {
	type doorListNode6 struct {
		_      [28]byte
		Active uint32
		_      [4]byte
		Next   uint32
	}
	d := (*doorListNode6)(intPtr(a1))
	if d.Active == 0 {
		d.Next = uint32(dword_5d4594_2491552)
		dword_5d4594_2491552 = uint32(a1)
		d.Active = 1
	}
}

func nox_xxx_get_57AF20() int32 { return int32(dword_5d4594_2523804) }
