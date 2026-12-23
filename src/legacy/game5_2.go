package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions of GAME5_2.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export nullsub_8
func nullsub_8(a1, a2 C.int) C.int { return 0 }

//export nullsub_9
func nullsub_9(a1 C.uint32_t) {}

//export nullsub_10
func nullsub_10(a1 C.uint32_t) {}

//export nullsub_35
func nullsub_35(a1, a2 C.uint32_t) {}

//export nullsub_24
func nullsub_24(a1 C.uint32_t) {}

//export nullsub_28
func nullsub_28(a1 C.uint32_t) {}

//export nullsub_29
func nullsub_29() {}

//export nullsub_30
func nullsub_30(a1 C.uint32_t) {}

//export nullsub_31
func nullsub_31(a1 C.uint32_t) {}

//export nox_xxx_protectionStringCRC_56FAC0
func nox_xxx_protectionStringCRC_56FAC0(a1 *C.int, a2 C.uint) C.int {
	var res uint32
	for _, v := range unsafe.Slice((*uint32)(unsafe.Pointer(a1)), a2>>2) {
		res ^= v
	}
	return C.int(res)
}

//export sub_56FCB0
func sub_56FCB0(a1, a2 C.int) C.int {
	if a2 == 0 {
		return 0
	}
	// The C code shifts by a1%32, below 0 for a1 below 0, which x86 takes modulo 32.
	return C.int(uint32(1) << (uint32(a1) & 31))
}

//export nox_xxx_netGetUnitCodeCli_578B00
func nox_xxx_netGetUnitCodeCli_578B00(a1 C.int) C.uint {
	if a1 == 0 {
		return 0
	}
	p := intPtr(a1)
	res := AsDrawableP(p).NetCode32
	if res >= 0x8000 {
		return 0
	}
	if uint32(AsDrawableP(p).ObjClass)&0x20400000 != 0 {
		res |= 0x8000
	}
	return C.uint(res)
}

//export nox_xxx_netClearHighBit_578B30
func nox_xxx_netClearHighBit_578B30(a1 C.short) C.int {
	return C.int(a1) & 0x7FFF
}

//export nox_xxx_netTestHighBit_578B70
func nox_xxx_netTestHighBit_578B70(a1 C.uint) C.uint {
	return (a1 >> 15) & 1
}

//export nox_xxx_waypointNext_579870
func nox_xxx_waypointNext_579870(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return C.int(uint32(uintptr(unsafe.Pointer(asWaypoint(intPtr(a1)).WpNext))))
}

//export sub_5798A0
func sub_5798A0(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return C.int(*(*uint32)(unsafe.Pointer(&asWaypoint(intPtr(a1)).WpNext)))
}

//export sub_579EE0
func sub_579EE0(a1 *C.nox_waypoint_t, a2 C.uchar) C.int {
	return C.int(bool2int(uint8(a2)&asWaypoint(unsafe.Pointer(a1)).Flags2 != 0))
}

//export sub_57B920
func sub_57B920(a1 unsafe.Pointer) C.int {
	clear(unsafe.Slice((*byte)(a1), 0x7F8))
	return 0
}

type aliasEntGame52 struct {
	A, B uint16
	Time uint32
}

//export nox_xxx_cliGenerateAlias_57B9A0
func nox_xxx_cliGenerateAlias_57B9A0(a1, a2, a3 C.int, a4 C.uint) C.char {
	// The alias of (a2, a3) in the table of 255 (a2, a3, time) at a1, or of the first entry older
	// than a4, from the low byte of a2 on; -1 for none.
	tbl := unsafe.Slice((*aliasEntGame52)(intPtr(a1)), 255)
	start := int(uint8(a2))
	if start == 255 || start == 0 {
		start = 1
	}
	for i := start; ; {
		e := &tbl[i]
		if (C.int(e.A) == a2 && C.int(e.B) == a3) || e.Time < uint32(a4) {
			return C.char(int8(i))
		}
		if i++; i == 255 {
			i = 1
		}
		if i == start {
			return -1
		}
	}
}

//export sub_57BA10
func sub_57BA10(a1 C.int, a2, a3 C.short, a4 C.int) C.int {
	e := (*aliasEntGame52)(intPtr(a1))
	e.A = uint16(a2)
	e.B = uint16(a3)
	e.Time = uint32(a4)
	return a1
}

//export nox_server_getNextMapGroup_57C090
func nox_server_getNextMapGroup_57C090(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	type mapGroupNextGame52 struct {
		_    [88]byte
		Next uint32
	}
	return C.int((*mapGroupNextGame52)(intPtr(a1)).Next)
}
