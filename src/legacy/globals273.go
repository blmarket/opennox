package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func sub_56F780(a1, a2 int32) *uint32 {
	result := (*uint32)(intPtr(a1))
	if int32(a1) >= 657757279 {
		p := sub_56F590(a1)
		result = (*uint32)(unsafe.Pointer(p))
		if result != nil {
			dword_5d4594_2516328 ^= p.value
			v3 := uint32(a2) ^ dword_5d4594_2516348
			p.value = v3
			dword_5d4594_2516328 ^= v3
			result = (*uint32)(intPtr(nox_xxx_protectData_56F5C0()))
		}
	}
	return result
}

func nox_xxx_playerResetProtectionCRC_56F7D0(a1, a2 int32) *uint32 {
	result := (*uint32)(intPtr(a1))
	if int32(a1) >= 657757279 {
		p := sub_56F590(a1)
		result = (*uint32)(unsafe.Pointer(p))
		if result != nil {
			dword_5d4594_2516328 ^= p.value
			v3 := uint32(a2) ^ dword_5d4594_2516348
			p.value = v3
			dword_5d4594_2516328 ^= v3
			result = (*uint32)(intPtr(nox_xxx_protectData_56F5C0()))
		}
	}
	return result
}

func sub_56F820(a1 int32, a2 uint8) *uint32 {
	result := (*uint32)(intPtr(a1))
	if int32(a1) >= 657757279 {
		p := sub_56F590(a1)
		result = (*uint32)(unsafe.Pointer(p))
		if result != nil {
			dword_5d4594_2516328 ^= p.value
			v3 := dword_5d4594_2516348 ^ uint32(uint8(a2))
			p.value = v3
			dword_5d4594_2516328 ^= v3
			result = (*uint32)(intPtr(nox_xxx_protectData_56F5C0()))
		}
	}
	return result
}

func nox_xxx_protectPlayerHPMana_56F870(a1 int32, a2 uint16) *uint32 {
	result := (*uint32)(intPtr(a1))
	if int32(a1) >= 657757279 {
		p := sub_56F590(a1)
		result = (*uint32)(unsafe.Pointer(p))
		if result != nil {
			dword_5d4594_2516328 ^= p.value
			v3 := dword_5d4594_2516348 ^ uint32(uint16(a2))
			p.value = v3
			dword_5d4594_2516328 ^= v3
			result = (*uint32)(intPtr(nox_xxx_protectData_56F5C0()))
		}
	}
	return result
}

func sub_56F8C0(a1 int32, a2 float32) *uint32 {
	result := (*uint32)(intPtr(a1))
	if int32(a1) >= 657757279 {
		v3 := sub_56F590(a1)
		result = (*uint32)(unsafe.Pointer(v3))
		if result != nil {
			dword_5d4594_2516328 ^= v3.value
			v4 := dword_5d4594_2516348 ^ uint32(uint64(int64(float32(a2))))
			v3.value = v4
			dword_5d4594_2516328 ^= v4
			result = (*uint32)(intPtr(nox_xxx_protectData_56F5C0()))
		}
	}
	return result
}

func sub_56F920(a1, a2 int32) *uint32 {
	result := (*uint32)(intPtr(a1))
	if int32(a1) >= 657757279 {
		p := sub_56F590(a1)
		result = (*uint32)(unsafe.Pointer(p))
		if result != nil {
			dword_5d4594_2516328 ^= p.value
			v3 := dword_5d4594_2516348 ^ (uint32(a2) + (dword_5d4594_2516348 ^ p.value))
			p.value = v3
			dword_5d4594_2516328 ^= v3
			result = (*uint32)(intPtr(nox_xxx_protectData_56F5C0()))
		}
	}
	return result
}

func nox_xxx_protectMana_56F9E0(a1 int32, a2 int16) *uint32 {
	result := (*uint32)(intPtr(a1))
	if int32(a1) >= 657757279 {
		p := sub_56F590(a1)
		result = (*uint32)(unsafe.Pointer(p))
		if result != nil {
			dword_5d4594_2516328 ^= p.value
			v3 := dword_5d4594_2516348 ^ (uint32(int32(int16(a2))) + (dword_5d4594_2516348 ^ p.value))
			p.value = v3
			dword_5d4594_2516328 ^= v3
			result = (*uint32)(intPtr(nox_xxx_protectData_56F5C0()))
		}
	}
	return result
}

func sub_56FA40(a1 int32, a2 float32) *uint32 {
	result := (*uint32)(intPtr(a1))
	if int32(a1) >= 657757279 {
		v3 := sub_56F590(a1)
		result = (*uint32)(unsafe.Pointer(v3))
		if result != nil {
			dword_5d4594_2516328 ^= v3.value
			v4 := dword_5d4594_2516348 ^ uint32(uint64(int64(float64(uint32(dword_5d4594_2516348^v3.value))+float64(float32(a2)))))
			v3.value = v4
			dword_5d4594_2516328 ^= v4
			result = (*uint32)(intPtr(nox_xxx_protectData_56F5C0()))
		}
	}
	return result
}

func sub_56FF80(a1, a2 int32) int32 {
	*memmap.PtrUint32(0x5D4594, 2516376) = uint32(a2)
	dword_5d4594_2516380 = uint32(a1)
	dword_5d4594_2516372 = uint32(a2 - a1 + 1)
	v2 := int64(float64(nox_xxx_unkDoubleSmth_56FE30()) * float64(uint32(dword_5d4594_2516372)))
	if uint32(v2) < uint32(dword_5d4594_2516372) {
		return int32(uint32(dword_5d4594_2516380) + uint32(v2))
	}
	return int32(uint32(dword_5d4594_2516372) + uint32(dword_5d4594_2516380))
}

func sub_57B0A0() {
	if dword_5d4594_2523804 == 0 {
		return
	}
	v1 := int32(dword_5d4594_2523780)
	if dword_5d4594_2523780 != 0 && (memmap.Uint32(0x5D4594, 2523772) == 0 || memmap.Uint32(0x5D4594, 2523772) == 1) {
		nox_xxx_netSendPointFx_522FF0(int8(-102), (*float2)(unsafe.Pointer(&AsObjectP(intPtr(int32(dword_5d4594_2523780))).PosVec)))
		v1 = int32(dword_5d4594_2523780)
	}
	if dword_5d4594_2523776 != 0 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(int32(dword_5d4594_2523776))))
		v1 = int32(dword_5d4594_2523780)
	}
	dword_5d4594_2523776 = 0
	if v1 != 0 {
		nox_xxx_playerSetState_4FA020((*nox_object_t)(intPtr(int32(v1))), 13)
	}
	dword_5d4594_2523780 = 0
	if sub_45D9B0() == 0 {
		sub_413A00(0)
	}
	dword_5d4594_2523804 = 0
}

func sub_57F1D0(a1 *float2) int8 {
	var v1 uint8
	v2 := int32(nox_float2int(a1.field_0))
	v7 := uint8(int32(nox_float2int(a1.field_4)) % 23)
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
	return int8(int8(v1))
}

func sub_57F2A0(a1 *float2, a2, a3 int32) int32 {
	v7 := float32(float64(a1.field_0) - float64(23*int32(a2)))
	v3 := int32(nox_float2int(float32(v7)))
	v8 := float32(float64(a1.field_4) - float64(23*int32(a3)))
	v4 := int32(nox_float2int(float32(v8)))
	if v3 <= v4 {
		v4 = (v4 & ^int32(0xFF)) | int32(bool2int(22-v3 <= v4)&0xFF)
		v6 := v4 - 1
		v6 = (v6 & ^int32(0xFF)) | (v6 & 0xFD)
		return int32(v6 + 3)
	}
	v4 = (v4 & ^int32(0xFF)) | int32(bool2int(22-v3 <= v4)&0xFF)
	return int32(v4 + 1)
}
