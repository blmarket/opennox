package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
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

func sub_4E8390(a1 int32) int32 {
	(*updateFlag38)(AsObjectP(intPtr(a1)).UpdateData).Field48 = 1
	return sub_4D6A20(255, (*server.Object)(intPtr(a1)))
}

func sub_4E82C0(a1 uint8, a2, a3 int8, a4 int16) int32 {
	// Sets the status of the flag a1 (of 6 bytes, at 1567740), and reports it.
	s := (*flagStatus38)(memmap.PtrOff(0x5D4594, 1567740+6*uintptr(a1)))
	s.ID = uint8(a1)
	s.A3 = uint8(a3)
	s.A2 = uint8(a2)
	s.State = uint16(a4)
	return nox_xxx_netSendFlagStatus_4D95A0(255, int8(a1), a2, a3, a4)
}

func nox_xxx_mobInformOwnerHP_4EE4C0(obj *nox_object_t) {
	// Reports the health of the unit to its owner (at 508), of a player.
	p := unsafe.Pointer(obj)
	if p == nil {
		return
	}
	if owner := unsafe.Pointer(AsObjectP(p).ObjOwner); owner != nil && uint8(AsObjectP(owner).ObjClass)&4 != 0 {
		nox_xxx_netReportUnitCurrentHP_4D8620(unitPlayer((*server.Object)(owner)), (*uint32)(p))
	}
}

// resetRate resets the rate a1 (of 12 bytes, at 1565124) of important messages.
func resetRate(a1 int32) int32 {
	r := (*rateEntry38)(memmap.PtrOff(0x5D4594, uintptr(1565124+12*a1)))
	r.Field1 = 2
	r.Field0 = 1
	r.Field2 = uint8(nox_xxx_rateGet_40A6C0())
	return sub_4E4E50(a1)
}

func nox_xxx_playerResetImportantCtr_4E4F40(a1 int32) int32 {
	return resetRate(a1)
}

func sub_4E4ED0() int32 {
	// Resets the sequences of important messages of the players.
	clear(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 1565524)), 0x40))
	return 0
}

func sub_4E4F30(a1 int32) int32 {
	*(*uint16)(memmap.PtrOff(0x5D4594, uintptr(1565524+2*a1))) = 0
	return a1
}

func sub_4E4EF0() int32 {
	// Resets the rates of important messages of the 32 players.
	clear(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 1565124)), 384))
	var res int32
	for i := int32(0); i < 32; i++ {
		res = resetRate(i)
	}
	return res
}
