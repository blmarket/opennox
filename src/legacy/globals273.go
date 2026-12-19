package legacy

/*
#include "GAME4_2.h"
#include "GAME5_2.h"

extern uint32_t dword_5d4594_2516328;
extern uint32_t dword_5d4594_2516348;
extern uint32_t dword_5d4594_2516372;
extern uint32_t dword_5d4594_2516380;
extern uint32_t dword_5d4594_2523776;
extern uint32_t dword_5d4594_2523780;
extern uint32_t dword_5d4594_2523804;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export sub_56F780
func sub_56F780(a1, a2 C.int) *C.uint32_t {
	result := (*C.uint32_t)(intPtr(a1))
	if int32(a1) >= 657757279 {
		p := sub_56F590(a1)
		result = (*C.uint32_t)(unsafe.Pointer(p))
		if result != nil {
			C.dword_5d4594_2516328 ^= p.value
			v3 := C.uint32_t(a2) ^ C.dword_5d4594_2516348
			p.value = v3
			C.dword_5d4594_2516328 ^= v3
			result = (*C.uint32_t)(intPtr(C.nox_xxx_protectData_56F5C0()))
		}
	}
	return result
}

//export nox_xxx_playerResetProtectionCRC_56F7D0
func nox_xxx_playerResetProtectionCRC_56F7D0(a1, a2 C.int) *C.uint32_t {
	result := (*C.uint32_t)(intPtr(a1))
	if int32(a1) >= 657757279 {
		p := sub_56F590(a1)
		result = (*C.uint32_t)(unsafe.Pointer(p))
		if result != nil {
			C.dword_5d4594_2516328 ^= p.value
			v3 := C.uint32_t(a2) ^ C.dword_5d4594_2516348
			p.value = v3
			C.dword_5d4594_2516328 ^= v3
			result = (*C.uint32_t)(intPtr(C.nox_xxx_protectData_56F5C0()))
		}
	}
	return result
}

//export sub_56F820
func sub_56F820(a1 C.int, a2 C.uchar) *C.uint32_t {
	result := (*C.uint32_t)(intPtr(a1))
	if int32(a1) >= 657757279 {
		p := sub_56F590(a1)
		result = (*C.uint32_t)(unsafe.Pointer(p))
		if result != nil {
			C.dword_5d4594_2516328 ^= p.value
			v3 := C.dword_5d4594_2516348 ^ C.uint32_t(uint8(a2))
			p.value = v3
			C.dword_5d4594_2516328 ^= v3
			result = (*C.uint32_t)(intPtr(C.nox_xxx_protectData_56F5C0()))
		}
	}
	return result
}

//export nox_xxx_protectPlayerHPMana_56F870
func nox_xxx_protectPlayerHPMana_56F870(a1 C.int, a2 C.ushort) *C.uint32_t {
	result := (*C.uint32_t)(intPtr(a1))
	if int32(a1) >= 657757279 {
		p := sub_56F590(a1)
		result = (*C.uint32_t)(unsafe.Pointer(p))
		if result != nil {
			C.dword_5d4594_2516328 ^= p.value
			v3 := C.dword_5d4594_2516348 ^ C.uint32_t(uint16(a2))
			p.value = v3
			C.dword_5d4594_2516328 ^= v3
			result = (*C.uint32_t)(intPtr(C.nox_xxx_protectData_56F5C0()))
		}
	}
	return result
}

//export sub_56F8C0
func sub_56F8C0(a1 C.int, a2 C.float) *C.uint32_t {
	result := (*C.uint32_t)(intPtr(a1))
	if int32(a1) >= 657757279 {
		v3 := sub_56F590(a1)
		result = (*C.uint32_t)(unsafe.Pointer(v3))
		if result != nil {
			C.dword_5d4594_2516328 ^= v3.value
			v4 := C.dword_5d4594_2516348 ^ C.uint32_t(uint64(int64(float32(a2))))
			v3.value = v4
			C.dword_5d4594_2516328 ^= v4
			result = (*C.uint32_t)(intPtr(C.nox_xxx_protectData_56F5C0()))
		}
	}
	return result
}

//export sub_56F920
func sub_56F920(a1, a2 C.int) *C.uint32_t {
	result := (*C.uint32_t)(intPtr(a1))
	if int32(a1) >= 657757279 {
		p := sub_56F590(a1)
		result = (*C.uint32_t)(unsafe.Pointer(p))
		if result != nil {
			C.dword_5d4594_2516328 ^= p.value
			v3 := C.dword_5d4594_2516348 ^ (C.uint32_t(a2) + (C.dword_5d4594_2516348 ^ p.value))
			p.value = v3
			C.dword_5d4594_2516328 ^= v3
			result = (*C.uint32_t)(intPtr(C.nox_xxx_protectData_56F5C0()))
		}
	}
	return result
}

//export nox_xxx_protectMana_56F9E0
func nox_xxx_protectMana_56F9E0(a1 C.int, a2 C.short) *C.uint32_t {
	result := (*C.uint32_t)(intPtr(a1))
	if int32(a1) >= 657757279 {
		p := sub_56F590(a1)
		result = (*C.uint32_t)(unsafe.Pointer(p))
		if result != nil {
			C.dword_5d4594_2516328 ^= p.value
			v3 := C.dword_5d4594_2516348 ^ (C.uint32_t(int32(int16(a2))) + (C.dword_5d4594_2516348 ^ p.value))
			p.value = v3
			C.dword_5d4594_2516328 ^= v3
			result = (*C.uint32_t)(intPtr(C.nox_xxx_protectData_56F5C0()))
		}
	}
	return result
}

//export sub_56FA40
func sub_56FA40(a1 C.int, a2 C.float) *C.uint32_t {
	result := (*C.uint32_t)(intPtr(a1))
	if int32(a1) >= 657757279 {
		v3 := sub_56F590(a1)
		result = (*C.uint32_t)(unsafe.Pointer(v3))
		if result != nil {
			C.dword_5d4594_2516328 ^= v3.value
			v4 := C.dword_5d4594_2516348 ^ C.uint32_t(uint64(int64(float64(uint32(C.dword_5d4594_2516348^v3.value))+float64(float32(a2)))))
			v3.value = v4
			C.dword_5d4594_2516328 ^= v4
			result = (*C.uint32_t)(intPtr(C.nox_xxx_protectData_56F5C0()))
		}
	}
	return result
}

//export sub_56FF80
func sub_56FF80(a1, a2 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 2516376) = uint32(a2)
	C.dword_5d4594_2516380 = C.uint32_t(a1)
	C.dword_5d4594_2516372 = C.uint32_t(a2 - a1 + 1)
	v2 := int64(float64(nox_xxx_unkDoubleSmth_56FE30()) * float64(uint32(C.dword_5d4594_2516372)))
	if uint32(v2) < uint32(C.dword_5d4594_2516372) {
		return C.int(uint32(C.dword_5d4594_2516380) + uint32(v2))
	}
	return C.int(uint32(C.dword_5d4594_2516372) + uint32(C.dword_5d4594_2516380))
}

//export sub_57B0A0
func sub_57B0A0() {
	if C.dword_5d4594_2523804 == 0 {
		return
	}
	v1 := int32(C.dword_5d4594_2523780)
	if C.dword_5d4594_2523780 != 0 && (memmap.Uint32(0x5D4594, 2523772) == 0 || memmap.Uint32(0x5D4594, 2523772) == 1) {
		C.nox_xxx_netSendPointFx_522FF0(C.char(-102), (*C.float2)(unsafe.Pointer(&AsObjectP(intPtr(C.int(C.dword_5d4594_2523780))).PosVec)))
		v1 = int32(C.dword_5d4594_2523780)
	}
	if C.dword_5d4594_2523776 != 0 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(C.int(C.dword_5d4594_2523776))))
		v1 = int32(C.dword_5d4594_2523780)
	}
	C.dword_5d4594_2523776 = 0
	if v1 != 0 {
		nox_xxx_playerSetState_4FA020((*nox_object_t)(intPtr(C.int(v1))), 13)
	}
	C.dword_5d4594_2523780 = 0
	if sub_45D9B0() == 0 {
		sub_413A00(0)
	}
	C.dword_5d4594_2523804 = 0
}

//export sub_57F1D0
func sub_57F1D0(a1 *C.float2) C.char {
	p1 := unsafe.Pointer(a1)
	var v1 uint8
	v2 := int32(nox_float2int(C.float(*(*float32)(p1))))
	v7 := uint8(int32(nox_float2int(C.float((*[2]float32)(p1)[1]))) % 23)
	v3 := float64(uint8(v2 % 23))
	if v3 >= 11.5 {
		v4 := float64(v7)
		if v4 >= 11.5 {
			v1 = 4
		}
		if v4 <= 11.5 {
			v1 |= 1
		}
	}
	if v3 <= 11.5 {
		v5 := float64(v7)
		if v5 >= 11.5 {
			v1 |= 8
		}
		if v5 <= 11.5 {
			v1 |= 2
		}
	}
	return C.char(int8(v1))
}

//export sub_57F2A0
func sub_57F2A0(a1 *C.float2, a2, a3 C.int) C.int {
	p1 := unsafe.Pointer(a1)
	v7 := float32(float64(*(*float32)(p1)) - float64(23*int32(a2)))
	v3 := int32(nox_float2int(C.float(v7)))
	v8 := float32(float64((*[2]float32)(p1)[1]) - float64(23*int32(a3)))
	v4 := int32(nox_float2int(C.float(v8)))
	if v3 <= v4 {
		v4 = (v4 & ^int32(0xFF)) | int32(bool2int(22-v3 <= v4)&0xFF)
		v6 := v4 - 1
		v6 = (v6 & ^int32(0xFF)) | (v6 & 0xFD)
		return C.int(v6 + 3)
	}
	v4 = (v4 & ^int32(0xFF)) | int32(bool2int(22-v3 <= v4)&0xFF)
	return C.int(v4 + 1)
}
