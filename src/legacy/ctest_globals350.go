package legacy

/*
#include <stdint.h>
#include "defs.h"
#include "GAME3_3.h"
*/
import "C"
import (
	"math"
	"unsafe"
)

func g350XFerSpellPagePedistal(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_XFerSpellPagePedistal_4F4A20(C.int(uintptr(a1))))
}

func g350XFerReadable(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_XFerReadable_4F4AB0(C.int(uintptr(a1))))
}

func g350XFerExit(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_XFerExit_4F4B90(C.int(uintptr(a1))))
}

func g350XFerDoor(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_XFerDoor_4F4CB0(C.int(uintptr(a1))))
}

func g350UnitTriggerXfer(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_unitTriggerXfer_4F4E50(C.float(math.Float32frombits(uint32(uintptr(a1))))))
}

func g350XFerHole(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_XFerHole_4F51D0(C.int(uintptr(a1))))
}

func g350XFerTransporter(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_XFerTransporter_4F5300(C.int(uintptr(a1))))
}

func g350XFerElevator(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_XFerElevator_4F53D0(C.int(uintptr(a1))))
}

func g350XFerElevatorShaft(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_XFerElevatorShaft_4F54A0(C.int(uintptr(a1))))
}

func g350Sub4F5540(a1 unsafe.Pointer) int32 {
	return int32(C.sub_4F5540(C.int(uintptr(a1))))
}

func g350XFerMover(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_XFerMover_4F5730(C.int(uintptr(a1))))
}

func g350XFerGlyph(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_XFerGlyph_4F5890(C.int(uintptr(a1))))
}

func g350XFerInvLight(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_XFerInvLight_4F5AA0((*C.int)(a1)))
}

func g350XFerSentry(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_XFerSentry_4F5E50(C.int(uintptr(a1))))
}
