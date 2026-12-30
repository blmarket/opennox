package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Functions that find the names of actions and the kinds of spells (in tables), link the effects
// of drawables, average the pings of players, find the types of traps and of pairs of types,
// remove the members of teams, and copy names (of the client), ported to Go. They keep their C
// names and signatures, for the C code that calls them.

func sub_5345B0(a1 int32) *int8 {
	// The name (of the 39 actions at 261768) of the action a1, if of the 4 at 262056, or of the
	// action 38.
	for off := uintptr(262056); off < 262072; off += 4 {
		if memmap.Uint32(0x587000, off) == uint32(a1) && a1 >= 0 && a1 < 39 {
			return (*int8)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, uintptr(261768+4*a1))))
		}
	}
	return (*int8)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, 261920)))
}

func nox_xxx_spell_4F2E70(a1 int32) int32 {
	// Whether the spell a1 is of the spells (of ids and flags, of 12 bytes, ending in none) at
	// 207108 of a flag, or of the spells 46 to 49, 75 to 114, and 122 to 125.
	found := false
	for off := uintptr(207108); memmap.Uint32(0x587000, off) != 0; off += 12 {
		if memmap.Uint32(0x587000, off) == uint32(a1) && memmap.Uint32(0x587000, off+4) != 0 {
			found = true
			break
		}
	}
	switch a1 {
	case 46, 47, 48, 49, 122, 123, 124, 125:
		found = true
	}
	return bool2Cint(a1 >= 75 && a1 <= 114 || found)
}

func sub_495FC0(a1 unsafe.Pointer, a2p *nox_drawable) {
	// Links the effect a1 to the drawable a2 (at 60, and to its effects at 456, of the nexts at 64
	// and the previous at 68), and to the effects at 1203872 (of the nexts at 72 and the previous
	// at 76).
	a2 := unsafe.Pointer(a2p)
	if a1 == nil || a2 == nil {
		return
	}
	fx := (*client.DrawableFX)(a1)
	dr := AsDrawableP(a2)
	fx.Field60 = uint32(uintptr(a2))
	fx.Field72 = memmap.Uint32(0x5D4594, 1203872)
	fx.Field76 = 0
	if h := memmap.Uint32(0x5D4594, 1203872); h != 0 {
		(*client.DrawableFX)(intPtr(int32(h))).Field76 = uint32(uintptr(a1))
	}
	*memmap.PtrUint32(0x5D4594, 1203872) = uint32(uintptr(a1))
	fx.Field64 = uint32(uintptr(unsafe.Pointer(dr.Field_114)))
	fx.Field68 = 0
	if v := dr.Field_114; v != nil {
		v.Field68 = uint32(uintptr(a1))
	}
	dr.Field_114 = fx
}

func sub_554300() int32 {
	// The average of the pings (of more than 0) of the players, but the observer.
	var sum, n int32
	for pi := nox_common_playerInfoGetFirst_416EA0(); pi != nil; pi = nox_common_playerInfoGetNext_416EE0(pi) {
		ind := AsPlayerP(unsafe.Pointer(pi)).PlayerInd
		if ind != 31 && sub_554240(int(ind)) > 0 {
			sum += int32(sub_554240(int(ind)))
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return int32(sum / n)
}

func sub_554290() uint32 {
	// The least of the pings (of more than 0) of the players, but the observer.
	low := ^uint32(0)
	n := 0
	for pi := nox_common_playerInfoGetFirst_416EA0(); pi != nil; pi = nox_common_playerInfoGetNext_416EE0(pi) {
		ind := AsPlayerP(unsafe.Pointer(pi)).PlayerInd
		if ind != 31 && sub_554240(int(ind)) > 0 {
			if v := uint32(sub_554240(int(ind))); v < low {
				low = v
			}
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return uint32(low)
}

func sub_518770() int32 {
	// Sets the types of the traps (at 2386972), unless of none.
	for i, name := range []*int8{
		internCStr("TeleportPentagram"), internCStr("PressurePlate"),
		internCStr("Spike"), internCStr("PeriodicSpike"),
	} {
		id := nox_xxx_getNameId_4E3AA0(name)
		*memmap.PtrUint32(0x5D4594, uintptr(2386972+4*i)) = uint32(id)
		if id == 0 {
			return 0
		}
	}
	return 1
}

func sub_425B60(lpMem *nox_player_team_t, a2 int32) {
	// Removes the member of the player a2 of the team, and frees it, and the team, if of no more
	// members.
	for m := sub_425BC0(lpMem); m != nil; m = sub_425BE0(m) {
		if m.player_ind == a2 {
			nox_common_list_remove_425920(unsafe.Pointer(m))
			alloc.FreePinned(unsafe.Pointer(m))
			break
		}
	}
	p := unsafe.Pointer(lpMem)
	head := &lpMem.members
	if lpMem.members.field_1 == head {
		nox_common_list_remove_425920(p)
		alloc.FreePinned(p)
	}
}

// copyStr copies the string a1 (of its end) to off.
func copyStr(off uintptr, a1 *int8) {
	n := int(cStrlen(a1)) + 1
	copy(memmap.Slice(0x5D4594, off), unsafe.Slice((*byte)(unsafe.Pointer(a1)), n))
}

func sub_4A7BC0(a1 *int8) int32 {
	if a1 == nil {
		return 0
	}
	copyStr(1308324, a1)
	return 1
}

func sub_4A7C00(a1 *int8) int32 {
	if a1 == nil {
		return 0
	}
	copyStr(1308364, a1)
	return 1
}

func sub_4A7D00(a1 *int8) int32 {
	if a1 == nil || cStrlen(a1) > 0x80 {
		return 0
	}
	copyStr(1308192, a1)
	return 1
}

func sub_4A7B40(a1 *int8) int32 {
	// Sets the value (at 1308184) of the name a1, of the names and values (ending in none) at
	// 171856.
	if a1 == nil {
		return 0
	}
	for off := uintptr(171856); ; off += 8 {
		name := (*int8)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, off)))
		if name == nil {
			return 1
		}
		if nox_strcmpi(name, a1) == 0 {
			*memmap.PtrUint32(0x5D4594, 1308184) = memmap.Uint32(0x587000, off+4)
			return 1
		}
	}
}

func sub_51A550() *int8 {
	// Sets the types of the pairs of names (of 16 bytes, ending in none at 8) at 249896.
	for off := uintptr(249896); ; off += 16 {
		name := (*int8)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, off+8)))
		if name == nil {
			break
		}
		*memmap.PtrUint32(0x587000, off+12) = objectTypeIndByIDC(name)
		*memmap.PtrUint32(0x587000, off+4) = objectTypeIndByIDC((*int8)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, off))))
	}
	*memmap.PtrUint32(0x5D4594, 2388664) = 1
	return nil
}

func sub_51A500(a1 *server.Object) int32 {
	// The second type of the pair of the type of the object a1.
	if memmap.Uint32(0x5D4594, 2388664) == 0 {
		sub_51A550()
	}
	if a1 == nil || memmap.Uint32(0x587000, 249904) == 0 {
		return 0
	}
	for off := uintptr(249896); ; off += 16 {
		if memmap.Uint32(0x587000, off+4) == uint32(a1.TypeInd) {
			return int32(memmap.Uint32(0x587000, off+12))
		}
		if memmap.Uint32(0x587000, off+24) == 0 {
			return 0
		}
	}
}
