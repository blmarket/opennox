package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of GAME1.c and GAME1_1.c that use globals, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

func nox_xxx_getServerSubFlags_409E60() int32 { return int32(dword_5d4594_3484) }

func nox_server_gameSettingsUpdated_40A670() { nox_server_gameSettingsUpdated = 1 }

func nox_server_gameDoSwitchMap_40A680() int32 { return nox_server_gameSettingsUpdated }

func nox_server_gameUnsetMapLoad_40A690() { nox_server_gameSettingsUpdated = 0 }

func sub_409E40(a1 int32) int32 {
	if dword_5d4594_3484 != uint32(a1) {
		dword_5d4594_3484 = uint32(a1)
		nox_server_gameSettingsUpdated = 1
	}
	return a1
}

func sub_409EC0(a1 int32) int32 {
	if dword_5d4594_3484&uint32(a1) == 0 {
		return a1
	}
	nox_server_gameSettingsUpdated = 1
	dword_5d4594_3484 &^= uint32(a1)
	return ^a1
}

func nox_xxx_servSetPlrLimit_409F80(a1 int32) int32 {
	if p := memmap.PtrUint32(0x5D4594, 3464); *p != uint32(a1) {
		*p = uint32(a1)
		nox_server_gameSettingsUpdated = 1
	}
	return a1
}

func sub_40E090() { dword_5d4594_10984 = 0 }

func nox_xxx_wallSecretBlock_410760(a1 *nox_wall_secret_t) *nox_wall_secret_t {
	a1.next = (*nox_wall_secret_t)(dword_5d4594_251560)
	dword_5d4594_251560 = unsafe.Pointer(a1)
	return a1
}

func nox_xxx_wallSecretGetFirstWall_410780() unsafe.Pointer { return dword_5d4594_251560 }

func sub_4134D0() int32 {
	dword_5d4594_251708 = 0
	dword_5d4594_251712 = 0
	dword_5d4594_251716 = 0
	dword_5d4594_251720 = 0
	return 0
}

func sub_4139B0() int32 { return bool2Cint(dword_5d4594_251744 != 0) }

func sub_4164F0() { dword_5d4594_371692 = 0 }

func sub_417DC0() int32 { return int32(dword_5d4594_526276) }

func sub_41E2F0() int32 { return int32(dword_5d4594_527988) }

func sub_41E370() int32 {
	dword_5d4594_528252 = 0
	dword_5d4594_528256 = 0
	dword_5d4594_528260 = 0
	dword_5d4594_528264 = 0
	return 0
}

func sub_41F790(a1 *int8) *uint32 {
	// The entry (of the list at dword_5d4594_531648) with the name a1 (at 36 of its first field).
	if a1 == nil || dword_5d4594_531648 == 0 {
		return nil
	}
	type soundRecInfo1 struct {
		_    [36]byte
		Name [1]byte
	}
	type soundRec1 struct {
		Info *soundRecInfo1
		_    [16]byte
		Next uint32
	}
	for v := intPtr(int32(dword_5d4594_531648)); v != nil; v = intPtr(int32((*soundRec1)(v).Next)) {
		name := &(*soundRec1)(v).Info.Name[0]
		if cstrEq(unsafe.Pointer(name), unsafe.Pointer(a1)) {
			return (*uint32)(v)
		}
	}
	return nil
}

func sub_41FBE0(a1, a2 *uint32) int32 {
	idx := uint32(dword_587000_60044)
	if int32(idx) == -1 {
		return 0
	}
	*a1 = uint32(uintptr(memmap.PtrOff(0x5D4594, uintptr(531660+24*idx))))
	*a2 = uint32(uintptr(memmap.PtrOff(0x5D4594, uintptr(531670+24*idx))))
	return 1
}

func nox_xxx_getDefaultSoundSet_424350(a1 *int8) **int8 {
	if a1 == nil || dword_5d4594_588120 == 0 {
		return nil
	}
	for v := (*nox_monster_soundset_t)(intPtr(int32(dword_5d4594_588120))); v != nil; v = v.next {
		if cstrEq(unsafe.Pointer(v.name), unsafe.Pointer(a1)) {
			return (**int8)(unsafe.Pointer(v))
		}
	}
	return nil
}

// Spell pairs: dword_587000_66116 ints at 0x587000+66000.

func sub_424CB0(a1 int32) int8 {
	// The number of the spells (of the pairs) of the buffs of the unit.
	n := int32(dword_587000_66116)
	tbl := memmap.PtrOff(0x587000, 66000)
	var res int8
	for i := int32(0); i < n; i++ {
		if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(intPtr(a1)), int8(int8(unsafe.Slice((*uint32)(tbl), n)[i]))) != 0 {
			res++
		}
	}
	return int8(res)
}

func sub_424D00() int32 {
	if int32(dword_587000_66116) <= 0 {
		return -1
	}
	return int32(memmap.Uint32(0x587000, 66000))
}

func sub_424D20(a1 int32) int32 {
	// The int after the first a1 (but the last) of the pairs.
	n := int32(dword_587000_66116)
	if n <= 0 {
		return -1
	}
	tbl := memmap.PtrOff(0x587000, 66000)
	v := int32(0)
	for int32(unsafe.Slice((*uint32)(tbl), n)[v]) != int32(a1) || v >= n-1 {
		v++
		if v >= n {
			return -1
		}
	}
	return int32(unsafe.Slice((*uint32)(tbl), n)[v+1])
}
