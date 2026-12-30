package legacy

import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

// Functions of GAME5_2.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

func nullsub_8(a1, a2 int32) int32 { return 0 }

func nullsub_9(a1 uint32) {}

func nullsub_10(a1 uint32) {}

func nullsub_35(a1, a2 uint32) {}

func nullsub_24(a1 uint32) {}

func nullsub_28(a1 uint32) {}

func nullsub_29() {}

func nullsub_30(a1 uint32) {}

func nullsub_31(a1 uint32) {}

func nox_xxx_protectionStringCRC_56FAC0(a1 *int32, a2 uint32) int32 {
	var res uint32
	for _, v := range unsafe.Slice((*uint32)(unsafe.Pointer(a1)), a2>>2) {
		res ^= v
	}
	return int32(res)
}

func sub_56FCB0(a1, a2 int32) int32 {
	if a2 == 0 {
		return 0
	}
	// The C code shifts by a1%32, below 0 for a1 below 0, which x86 takes modulo 32.
	return int32(uint32(1) << (uint32(a1) & 31))
}

func nox_xxx_netGetUnitCodeCli_578B00(a1 *client.Drawable) uint32 {
	if a1 == nil {
		return 0
	}
	res := a1.NetCode32
	if res >= 0x8000 {
		return 0
	}
	if uint32(a1.ObjClass)&0x20400000 != 0 {
		res |= 0x8000
	}
	return uint32(res)
}

func nox_xxx_netClearHighBit_578B30(a1 int16) int32 {
	return int32(a1) & 0x7FFF
}

func nox_xxx_netTestHighBit_578B70(a1 uint32) uint32 {
	return (a1 >> 15) & 1
}

func nox_xxx_waypointNext_579870(a1 *server.Waypoint) int32 {
	if a1 == nil {
		return 0
	}
	return int32(uint32(uintptr(unsafe.Pointer(a1.WpNext))))
}

func sub_5798A0(a1 *server.Waypoint) int32 {
	if a1 == nil {
		return 0
	}
	return int32(*(*uint32)(unsafe.Pointer(&a1.WpNext)))
}

func sub_579EE0(a1 *nox_waypoint_t, a2 uint8) int32 {
	return bool2Cint(uint8(a2)&asWaypoint(unsafe.Pointer(a1)).Flags2 != 0)
}

func sub_57B920(a1 unsafe.Pointer) int32 {
	clear(unsafe.Slice((*byte)(a1), 0x7F8))
	return 0
}

type aliasEntGame52 struct {
	A, B uint16
	Time uint32
}

func nox_xxx_cliGenerateAlias_57B9A0(a1 *aliasEntGame52, a2 int32, a3 int32, a4 uint32) int8 {
	// The alias of (a2, a3) in the table of 255 (a2, a3, time) at a1, or of the first entry older
	// than a4, from the low byte of a2 on; -1 for none.
	tbl := unsafe.Slice(a1, 255)
	start := int(uint8(a2))
	if start == 255 || start == 0 {
		start = 1
	}
	for i := start; ; {
		e := &tbl[i]
		if (int32(e.A) == a2 && int32(e.B) == a3) || e.Time < uint32(a4) {
			return int8(int8(i))
		}
		if i++; i == 255 {
			i = 1
		}
		if i == start {
			return -1
		}
	}
}

func sub_57BA10(a1 int32, a2, a3 int16, a4 int32) int32 {
	e := (*aliasEntGame52)(intPtr(a1))
	e.A = uint16(a2)
	e.B = uint16(a3)
	e.Time = uint32(a4)
	return a1
}

func nox_server_getNextMapGroup_57C090(a1 int32) int32 {
	if a1 == 0 {
		return 0
	}
	type mapGroupNextGame52 struct {
		_    [88]byte
		Next uint32
	}
	return int32((*mapGroupNextGame52)(intPtr(a1)).Next)
}
