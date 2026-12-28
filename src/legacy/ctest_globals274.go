package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func ctest_prot_freeList(headPtr uint32) {
	p := (*nox_protection_t)(intPtr(int32(headPtr)))
	for p != nil {
		nxt := p.next
		alloc.FreePinned(unsafe.Pointer(p))
		p = nxt
	}
}

func ctest_prot_walk(headPtr uint32) (keys, vals []uint32) {
	for p := (*nox_protection_t)(intPtr(int32(headPtr))); p != nil; p = p.next {
		keys = append(keys, uint32(p.key))
		vals = append(vals, uint32(p.value))
	}
	return keys, vals
}

func ctest_list_items_ptr(head unsafe.Pointer) []unsafe.Pointer {
	var out []unsafe.Pointer
	for it := nox_common_list_getFirstSafe_425890((*nox_list_item_t)(head)); it != nil; it = nox_common_list_getNextSafe_4258A0(it) {
		out = append(out, unsafe.Pointer(it))
	}
	return out
}

func ctest_sub_57ADF0_ptr(a1 unsafe.Pointer) {
	sub_57ADF0((*int32)(a1))
}

func ctest_sub_453FA0_i32(a1, a2, a3 int32) int32 {
	return int32(sub_453FA0(int32(a1), int32(a2), int32(a3)))
}

func ctestvar_dword_5d4594_2523764() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_2523764), int(unsafe.Sizeof(dword_5d4594_2523764))
}

func ctest_nox_server_makeServerInfoPacket_554040(inBuf unsafe.Pointer, inSz int32, out unsafe.Pointer) uint32 {
	return uint32(nox_server_makeServerInfoPacket_554040((*int8)(inBuf), int32(inSz), (*int8)(out)))
}

func ctest_sub_56F1C0() int32 {
	return int32(sub_56F1C0())
}

func ctest_nox_xxx_protectionCreateStructForFloat_56F480(a1 int32, val float32) int32 {
	return int32(nox_xxx_protectionCreateStructForFloat_56F480(int32(a1), float32(val)))
}

func ctest_nox_xxx_protectData_56F5C0() int32 {
	return int32(nox_xxx_protectData_56F5C0())
}

func ctest_sub_57A1E0(a1, a2, a3 unsafe.Pointer, a4 int8, a5 int16) int8 {
	return int8(sub_57A1E0((*int32)(a1), (*int8)(a2), (*int32)(a3), int8(a4), int16(a5)))
}

func ctest_sub_57A3F0(a1 unsafe.Pointer, a2, a3, a4 int32) int32 {
	return int32(sub_57A3F0((*int8)(a1), int32(a2), int32(a3), int32(a4)))
}

func ctest_sub_57A4D0(a1 unsafe.Pointer, a2, a3, a4 int32) {
	sub_57A4D0((*uint16)(a1), int32(a2), int32(a3), int32(a4))
}

func ctest_sub_57A620(a1 uint8, a2 unsafe.Pointer, a3, a4 int32) int32 {
	return int32(sub_57A620(uint8(a1), (**uint16)(a2), int32(a3), int32(a4)))
}

func ctest_sub_57A950(a1 unsafe.Pointer) int32 {
	return int32(sub_57A950((*int8)(a1)))
}

func ctest_sub_57AAA0(a1, a2, a3 unsafe.Pointer) int8 {
	return int8(sub_57AAA0((*int8)(a1), (*int8)(a2), (*int32)(a3)))
}

func ctest_sub_57CDB0(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(sub_57CDB0((*int2)(a1), (*float32)(a2), (*float2)(a3)))
}
