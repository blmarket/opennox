package legacy

/*
#include <stdint.h>
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the rates and sequences of important messages of players, and of reports of flags,
// owners and units to players, ported to Go. They keep their C names and signatures, for the C
// code that calls them.

type updateFlag38 struct {
	_       [48]byte
	Field48 uint8
}

type flagStatus38 struct {
	ID    uint8
	A3    uint8
	A2    uint8
	_     byte
	State uint16
}

type rateEntry38 struct {
	Field0 uint8
	Field1 uint8
	Field2 uint8
}

//export sub_4E8390
func sub_4E8390(a1 C.int) C.int {
	(*updateFlag38)(AsObjectP(intPtr(a1)).UpdateData).Field48 = 1
	return sub_4D6A20(255, a1)
}

//export sub_4E82C0
func sub_4E82C0(a1 C.uchar, a2, a3 C.char, a4 C.short) C.int {
	// Sets the status of the flag a1 (of 6 bytes, at 1567740), and reports it.
	s := (*flagStatus38)(memmap.PtrOff(0x5D4594, 1567740+6*uintptr(a1)))
	s.ID = uint8(a1)
	s.A3 = uint8(a3)
	s.A2 = uint8(a2)
	s.State = uint16(a4)
	return nox_xxx_netSendFlagStatus_4D95A0(255, C.char(a1), a2, a3, a4)
}

//export nox_xxx_mobInformOwnerHP_4EE4C0
func nox_xxx_mobInformOwnerHP_4EE4C0(obj *nox_object_t) {
	// Reports the health of the unit to its owner (at 508), of a player.
	p := unsafe.Pointer(obj)
	if p == nil {
		return
	}
	if owner := unsafe.Pointer(AsObjectP(p).ObjOwner); owner != nil && uint8(AsObjectP(owner).ObjClass)&4 != 0 {
		nox_xxx_netReportUnitCurrentHP_4D8620(unitPlayer(owner), (*C.uint32_t)(p))
	}
}

// resetRate resets the rate a1 (of 12 bytes, at 1565124) of important messages.
func resetRate(a1 C.int) C.int {
	r := (*rateEntry38)(memmap.PtrOff(0x5D4594, uintptr(1565124+12*a1)))
	r.Field1 = 2
	r.Field0 = 1
	r.Field2 = uint8(nox_xxx_rateGet_40A6C0())
	return sub_4E4E50(a1)
}

//export nox_xxx_playerResetImportantCtr_4E4F40
func nox_xxx_playerResetImportantCtr_4E4F40(a1 C.int) C.int {
	return resetRate(a1)
}

//export sub_4E4ED0
func sub_4E4ED0() C.int {
	// Resets the sequences of important messages of the players.
	clear(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 1565524)), 0x40))
	return 0
}

//export sub_4E4F30
func sub_4E4F30(a1 C.int) C.int {
	*(*uint16)(memmap.PtrOff(0x5D4594, uintptr(1565524+2*a1))) = 0
	return a1
}

//export sub_4E4EF0
func sub_4E4EF0() C.int {
	// Resets the rates of important messages of the 32 players.
	clear(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 1565124)), 384))
	var res C.int
	for i := C.int(0); i < 32; i++ {
		res = resetRate(i)
	}
	return res
}
