package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

// Functions of tables of the client: the flags of the abilities, the indexes of the found items,
// the summons, the allies, the lists of the options of the players, and a table of names, ported
// to Go. They keep their C names and signatures, for the C code that calls them.

func sub_461120(a1, a2 int32) *int8 {
	// Sets (for a2) or clears the bit a1 of the flags (at 12) of the abilities a1 (of the 5, of 24
	// bytes, at 1047788).
	bit := uint32(1) << (uint32(a1) & 31)
	for off := uintptr(1047788); off < 1047908; off += 24 {
		if memmap.Uint32(0x5D4594, off) == uint32(a1) {
			if a2 != 0 {
				*memmap.PtrUint32(0x5D4594, off+12) |= bit
			} else {
				*memmap.PtrUint32(0x5D4594, off+12) &^= bit
			}
		}
	}
	return (*int8)(memmap.PtrOff(0x5D4594, 1047920))
}

func sub_46FE60(a1 int32) uint8 {
	// The index of the found item a1 (of their count at 1090116, of 56 bytes, at 1087248), or 0.
	for i := 0; i < int(memmap.Uint8(0x5D4594, 1090116)); i++ {
		if memmap.Uint32(0x5D4594, uintptr(1087248+56*i)) == uint32(a1) {
			return uint8(i)
		}
	}
	return 0
}

func sub_4C2BF0() *int32 {
	// Clears the 2 pairs of words (of 8 bytes apart) at 1321180.
	for off := uintptr(1321180); off < 1321188; off += 4 {
		*memmap.PtrUint32(0x5D4594, off) = 0
		*memmap.PtrUint32(0x5D4594, off+8) = 0
	}
	return (*int32)(memmap.PtrOff(0x5D4594, 1321200))
}

func sub_4C2F20() *int8 {
	// The first of the 4 summons (of 32 bytes, at 1321052) not in use (at 8), cleared and set in
	// use, of its index (at 24), or nil.
	slots := summonSlots()
	for i := range slots {
		if slots[i].Active == 0 {
			slots[i] = summonSlotRec{Active: 1, Index: uint32(i)}
			return (*int8)(unsafe.Pointer(&slots[i]))
		}
	}
	return nil
}

type allyEntry78 struct {
	ID     uint32
	Field4 uint8
	_      byte
	X      uint16
	Y      uint16
	_      [2]byte
	Active uint32
}

func sub_495060(a1 int32, a2, a3 int16) int32 {
	// Whether the ally a1 is in use, or else whether it is added (at a free one, of (a2, a3)).
	for off := uintptr(1200916); off < 1201428; off += 16 {
		if memmap.Uint32(0x5D4594, off+12) == 1 && memmap.Uint32(0x5D4594, off) == uint32(a1) {
			return 1
		}
	}
	p := unsafe.Pointer(sub_494FF0())
	if p == nil {
		return 0
	}
	e := (*allyEntry78)(p)
	e.X = uint16(a2)
	e.Y = uint16(a3)
	e.Active = 1
	e.Field4 = 0
	e.ID = uint32(a1)
	return 1
}

func sub_456E40(a1, a2 int32) int32 {
	// The index of the item of the value a1 (at 60) of the list at 1045652, removed and freed for
	// a2, or -1.
	i := int32(0)
	for p := listNext((*nox_list_item_t)(memmap.PtrOff(0x5D4594, 1045652))); p != nil; p = listNext((*nox_list_item_t)(p)) {
		if uint32((*nox_playrlst_item_t)(p).field_60) == uint32(a1) {
			if a2 != 0 {
				nox_common_list_remove_425920(p)
				alloc.FreePinned(p)
			}
			return i
		}
		i++
	}
	return -1
}

func sub_4B9470(a1 **int8) int32 {
	// The value (at 4) of the name *a1 of the table (of 8 bytes, ending in none) at 177488, or 0.
	if a1 == nil {
		return 0
	}
	for off := uintptr(177488); ; off += 8 {
		name := (*int8)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, off)))
		if name == nil {
			return 0
		}
		if cStrcmp(*a1, name) == 0 {
			return int32(memmap.Int32(0x587000, off+4))
		}
	}
}
