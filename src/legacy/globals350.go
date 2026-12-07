package legacy

/*
#include <stdint.h>
#include <stdlib.h>
#include "defs.h"
#include "GAME1.h"
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func g350CStrLen(p unsafe.Pointer) uint32 {
	if p == nil {
		return 0
	}
	n := uint32(0)
	for *(*byte)(unsafe.Add(p, n)) != 0 {
		n++
	}
	return n
}

func g350XferInvFinish(ver int16, obj unsafe.Pointer, saved136 uint32) C.int {
	if ldU32(obj, 136) == 0 || nox_crypt_IsReadOnly() != 1 ||
		nox_xxx_xfer_4F3E30(C.ushort(ver), (*C.nox_object_t)(obj), C.int(ldU32(obj, 136))) != 0 {
		stU32(obj, 136, saved136)
		return 1
	}
	return 0
}

//export nox_xxx_XFerSpellPagePedistal_4F4A20
func nox_xxx_XFerSpellPagePedistal_4F4A20(a1 C.int) C.int {
	v1 := intPtr(a1)
	v2 := ldU32(v1, 136)
	ver := int16(60)
	g349RW(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(ver)) == 0 {
		return 0
	}
	g349RW(ldPtr(v1, 700), 4)
	return g350XferInvFinish(ver, v1, v2)
}

//export nox_xxx_XFerReadable_4F4AB0
func nox_xxx_XFerReadable_4F4AB0(a1 C.int) C.int {
	v1 := intPtr(a1)
	v2 := ldPtr(v1, 736)
	v3 := ldU32(v1, 136)
	v5 := g350CStrLen(v2) + 1
	ver := int16(60)
	g349RW(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(ver)) == 0 {
		return 0
	}
	if ver >= 2 {
		g349RW(unsafe.Pointer(&v5), 4)
		g349RW(v2, uintptr(v5))
	} else {
		g349RW(v2, uintptr(v5))
	}
	if nox_crypt_IsReadOnly() == 1 {
		stU32(v2, 256, 0)
	}
	return g350XferInvFinish(ver, v1, v3)
}

//export nox_xxx_XFerExit_4F4B90
func nox_xxx_XFerExit_4F4B90(a1 C.int) C.int {
	v1 := intPtr(a1)
	v2 := ldPtr(v1, 700)
	v3 := ldU32(v1, 136)
	v6 := g350CStrLen(v2) + 1
	ver := int16(60)
	g349RW(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(ver)) == 0 {
		return 0
	}
	if ver >= 2 {
		g349RW(unsafe.Pointer(&v6), 4)
		g349RW(v2, uintptr(v6))
	} else if nox_crypt_IsReadOnly() == 1 {
		for i := uintptr(0); ; i++ {
			p := unsafe.Add(v2, i)
			g349RW(p, 1)
			if *(*byte)(p) == 0 {
				break
			}
		}
	} else {
		g349RW(v2, uintptr(v6))
	}
	if ver >= 31 {
		g349RW(unsafe.Add(v2, 80), 4)
		g349RW(unsafe.Add(v2, 84), 4)
	}
	return g350XferInvFinish(ver, v1, v3)
}

//export nox_xxx_XFerDoor_4F4CB0
func nox_xxx_XFerDoor_4F4CB0(a1 C.int) C.int {
	v1 := intPtr(a1)
	v2 := ldPtr(v1, 748)
	v10 := ldU32(v1, 136)
	v7 := int16(60)
	g349RW(unsafe.Pointer(&v7), 2)
	if v7 > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(v7)) == 0 {
		return 0
	}
	var angle, v8, v6 int32
	if nox_crypt_IsReadOnly() == 0 {
		angle = ldI32(v2, 12)
		v8 = int32(ldU8(v2, 1))
		v6 = ldI32(v2, 4)
	}
	g349RW(unsafe.Pointer(&angle), 4)
	g349RW(unsafe.Pointer(&v8), 4)
	if v7 < 41 {
		v6 = angle
	} else {
		g349RW(unsafe.Pointer(&v6), 4)
	}
	if nox_crypt_IsReadOnly() == 1 {
		stU32(v2, 12, uint32(angle))
		stU16(v2, 40, uint16((angle<<8)/32))
		stU32(v2, 4, uint32(v6))
		stU32(v2, 8, uint32(angle))
		v9x := memmap.Int32(0x587000, 196184+uintptr(8*v6)) / 2
		v4 := int32(int64((float64(v9x) + float64(ldF32(v1, 56))) * 0.043478262))
		v9y := memmap.Int32(0x587000, 196188+uintptr(8*v6)) / 2
		v5 := int32(int64((float64(v9y) + float64(ldF32(v1, 60))) * 0.043478262))
		nox_xxx_doorAttachWall_410360(C.int(uintptr(v1)), C.int(v4), C.int(v5))
		stU32(v2, 16, uint32(v4))
		stU32(v2, 20, uint32(v5))
		stU8(v2, 1, uint8(v8))
	}
	return g350XferInvFinish(v7, v1, v10)
}

//export nox_xxx_unitTriggerXfer_4F4E50
func nox_xxx_unitTriggerXfer_4F4E50(a1 C.float) C.int {
	v1 := unsafe.Pointer(uintptr(math.Float32bits(float32(a1))))
	v2 := ldPtr(v1, 748)
	v13 := ldU32(v1, 136)
	v11 := int16(61)
	g349RW(unsafe.Pointer(&v11), 2)
	if v11 > 61 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(v11)) == 0 {
		return 0
	}
	var w, h int32
	if nox_crypt_IsReadOnly() != 0 {
		g349RW(unsafe.Pointer(&w), 4)
		g349RW(unsafe.Pointer(&h), 4)
		wf := float32(float64(w))
		hf := float32(float64(h))
		stF32(v1, 184, wf)
		stF32(v1, 188, hf)
		if wf > 60.0 {
			stU32(v1, 184, 1114636288) // 60.0f
		}
		if float64(h) > 60.0 {
			stU32(v1, 188, 1114636288) // 60.0f
		}
	} else {
		w = int32(int64(ldF32(v1, 184)))
		h = int32(int64(ldF32(v1, 188)))
		g349RW(unsafe.Pointer(&w), 4)
		g349RW(unsafe.Pointer(&h), 4)
	}
	nox_shape_box_calc((*C.nox_shape)(unsafe.Add(v1, 172)))
	if v11 < 41 {
		var tmp [4]byte
		g349RW(unsafe.Pointer(&tmp[0]), 3)
		g349RW(unsafe.Pointer(&tmp[0]), 3)
		g349RW(unsafe.Pointer(&tmp[0]), 3)
	} else {
		for off := uintptr(54); off <= 59; off++ {
			g349RW(unsafe.Add(v2, off), 1)
		}
	}
	g349RW(v2, 4)
	if v11 >= 3 {
		v7 := ldPtr(v1, 756)
		var v8, v9, v10 *C.char
		if v7 != nil {
			v8 = (*C.char)(unsafe.Add(v7, 256))
			v9 = (*C.char)(unsafe.Add(v7, 384))
			v10 = (*C.char)(unsafe.Add(v7, 512))
		}
		nox_xxx_xferReadScriptHandler_4F5580(C.int(uintptr(unsafe.Add(v2, 20))), v8)
		nox_xxx_xferReadScriptHandler_4F5580(C.int(uintptr(unsafe.Add(v2, 28))), v9)
		if v11 >= 31 {
			nox_xxx_xferReadScriptHandler_4F5580(C.int(uintptr(unsafe.Add(v2, 12))), v10)
		}
	} else {
		sub_4F5540(C.int(uintptr(unsafe.Add(v2, 20))))
		sub_4F5540(C.int(uintptr(unsafe.Add(v2, 28))))
	}
	if nox_crypt_IsReadOnly() == 1 && v11 < 31 {
		for k := 0; k < 4; k++ {
			var n uint8
			g349RW(unsafe.Pointer(&n), 1)
			nox_xxx_cryptSeekCur_40E0A0(4 * int(n))
		}
	}
	g349RW(unsafe.Add(v2, 44), 4)
	g349RW(unsafe.Add(v2, 48), 4)
	if nox_crypt_IsReadOnly() == 1 {
		stU8(v2, 52, 0)
		stU8(v2, 53, 0)
	}
	if nox_crypt_IsReadOnly() == 0 || v11 >= 21 {
		g349RW(unsafe.Add(v2, 52), 1)
		g349RW(unsafe.Add(v2, 53), 1)
	}
	if v11 >= 61 {
		g349RW(unsafe.Add(v2, 8), 1)
		g349RW(unsafe.Add(v2, 9), 1)
		g349RW(unsafe.Add(v1, 132), 4)
		if nox_crypt_IsReadOnly() == 1 {
			nox_xxx_servMarkObjAnimFrame_4E4880(C.int(uintptr(v1)), C.int(ldU32(v1, 132)))
		}
	}
	return g350XferInvFinish(v11, v1, v13)
}

//export nox_xxx_XFerHole_4F51D0
func nox_xxx_XFerHole_4F51D0(a1 C.int) C.int {
	v1 := intPtr(a1)
	v2 := ldPtr(v1, 756)
	v3 := ldPtr(v1, 700)
	v6 := ldU32(v1, 136)
	ver := int16(60)
	g349RW(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(ver)) == 0 {
		return 0
	}
	if ver < 42 {
		stU32(v3, 24, 0)
	} else {
		g349RW(unsafe.Add(v3, 24), 4)
	}
	if ver < 41 {
		g349RW(unsafe.Add(v3, 8), 8)
		stU32(v3, 4, 0xFFFFFFFF)
		stU32(v3, 0, 0)
		stU32(v3, 16, 0)
		stU16(v3, 20, 0)
	} else {
		var v5 *C.char
		if v2 != nil {
			v5 = (*C.char)(unsafe.Add(v2, 128))
		}
		nox_xxx_xferReadScriptHandler_4F5580(C.int(uintptr(v3)), v5)
		g349RW(unsafe.Add(v3, 8), 8)
		g349RW(unsafe.Add(v3, 16), 4)
		g349RW(unsafe.Add(v3, 20), 2)
	}
	return g350XferInvFinish(ver, v1, v6)
}

//export nox_xxx_XFerTransporter_4F5300
func nox_xxx_XFerTransporter_4F5300(a1 C.int) C.int {
	v1 := intPtr(a1)
	v2 := ldPtr(v1, 748)
	v3 := ldU32(v1, 136)
	ver := int16(60)
	g349RW(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(ver)) == 0 {
		return 0
	}
	if nox_crypt_IsReadOnly() != 0 {
		g349RW(unsafe.Add(v2, 16), 4)
	} else {
		v5 := uint32(0)
		if ldU32(v2, 12) != 0 {
			v5 = ldU32(v2, 16)
		}
		g349RW(unsafe.Pointer(&v5), 4)
	}
	return g350XferInvFinish(ver, v1, v3)
}

//export nox_xxx_XFerElevator_4F53D0
func nox_xxx_XFerElevator_4F53D0(a1 C.int) C.int {
	v1 := intPtr(a1)
	v2 := ldPtr(v1, 748)
	v3 := ldU32(v1, 136)
	ver := int16(61)
	g349RW(unsafe.Pointer(&ver), 2)
	if ver > 61 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(ver)) == 0 {
		return 0
	}
	g349RW(unsafe.Add(v2, 8), 4)
	if ver >= 41 {
		g349RW(unsafe.Add(v2, 16), 4)
	}
	if ver >= 61 {
		g349RW(unsafe.Add(v2, 12), 1)
	}
	return g350XferInvFinish(ver, v1, v3)
}

//export nox_xxx_XFerElevatorShaft_4F54A0
func nox_xxx_XFerElevatorShaft_4F54A0(a1 C.int) C.int {
	v1 := intPtr(a1)
	v2 := ldPtr(v1, 748)
	v3 := ldU32(v1, 136)
	ver := int16(60)
	g349RW(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(ver)) == 0 {
		return 0
	}
	g349RW(unsafe.Add(v2, 8), 4)
	return g350XferInvFinish(ver, v1, v3)
}

//export sub_4F5540
func sub_4F5540(a1 C.int) C.int {
	res := C.int(nox_crypt_IsReadOnly())
	if nox_crypt_IsReadOnly() == 1 {
		v2 := nox_xxx_mapgenGetSomeFile_426A60()
		nox_xxx_mapgenMakeScript_502790(v2, (*C.char)(intPtr(a1)))
		if bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
			res = 1
		} else {
			res = 0
			stU32(intPtr(a1), 4, 0xFFFFFFFF)
		}
	}
	return res
}

//export nox_xxx_XFerMover_4F5730
func nox_xxx_XFerMover_4F5730(a1 C.int) C.int {
	v1 := intPtr(a1)
	v2 := ldPtr(v1, 748)
	v3 := ldU32(v1, 136)
	v7 := int16(60)
	g349RW(unsafe.Pointer(&v7), 2)
	if v7 > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(v7)) == 0 {
		return 0
	}
	g349RW(unsafe.Add(v2, 4), 4)
	g349RW(unsafe.Add(v2, 8), 4)
	g349RW(unsafe.Add(v2, 32), 4)
	if v7 >= 41 {
		g349RW(v2, 1)
		if nox_crypt_IsReadOnly() != 0 {
			g349RW(unsafe.Add(v2, 16), 4)
			g349RW(unsafe.Add(v2, 24), 4)
		} else {
			val := uint32(0)
			if v5 := ldPtr(v2, 12); v5 != nil {
				val = ldU32(v5, 0)
			}
			g349RW(unsafe.Pointer(&val), 4)
			val = 0
			if v6 := ldPtr(v2, 20); v6 != nil {
				val = ldU32(v6, 0)
			}
			g349RW(unsafe.Pointer(&val), 4)
		}
	}
	if v7 >= 42 {
		g349RW(unsafe.Add(v1, 548), 4)
		g349RW(unsafe.Add(v1, 544), 4)
	}
	return g350XferInvFinish(v7, v1, v3)
}

//export nox_xxx_XFerGlyph_4F5890
func nox_xxx_XFerGlyph_4F5890(a1 C.int) C.int {
	v1 := intPtr(a1)
	v13 := ldPtr(v1, 692)
	v14 := ldU32(v1, 136)
	v12 := int16(60)
	g349RW(unsafe.Pointer(&v12), 2)
	if v12 > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(v12)) == 0 {
		return 0
	}
	if v12 < 41 {
		var v15 uint32
		g349RW(unsafe.Pointer(&v15), 4)
	}
	g349RW(unsafe.Add(v1, 124), 1)
	g349RW(unsafe.Add(v13, 28), 4)
	g349RW(unsafe.Add(v13, 32), 4)
	g349RW(unsafe.Add(v13, 20), 1)
	cnt := int(ldU8(v13, 20))
	if nox_crypt_IsReadOnly() == 1 {
		if v12 < 31 {
			g349RW(v13, 20)
		} else {
			var v16 [256]byte
			for k := 0; k < cnt; k++ {
				var slen uint8
				g349RW(unsafe.Pointer(&slen), 1)
				g349RW(unsafe.Pointer(&v16[0]), uintptr(slen))
				v16[slen] = 0
				stU32(v13, k*4, uint32(nox_xxx_spellNameToN_4243F0((*C.char)(unsafe.Pointer(&v16[0])))))
			}
		}
		stU16(v1, 126, ldU16(v1, 124))
		stU32(v13, 24, 0)
	} else {
		for k := 0; k < cnt; k++ {
			sp := nox_xxx_spellNameByN_424870(int(ldU32(v13, k*4)))
			slen := uint8(g350CStrLen(unsafe.Pointer(sp)))
			g349RW(unsafe.Pointer(&slen), 1)
			g349RW(unsafe.Pointer(sp), uintptr(slen))
		}
	}
	return g350XferInvFinish(v12, v1, v14)
}

//export nox_xxx_XFerInvLight_4F5AA0
func nox_xxx_XFerInvLight_4F5AA0(a1 *C.int) C.int {
	p1 := unsafe.Pointer(a1)
	v5 := ldU32(p1, 34*4)
	var v6 [140]byte
	v3 := int16(60)
	g349RW(unsafe.Pointer(&v3), 2)
	if v3 > 60 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(p1), C.int(v3)) == 0 {
		return 0
	}
	if nox_crypt_IsReadOnly() == 0 {
		var v2 *nox_drawable
		if bool(C.nox_common_gameFlags_check_40A5C0(6291456)) {
			for cur := sub_45A060(); cur != nil; cur = nox_drawable_next_45A070(cur) {
				if ldU32(unsafe.Pointer(cur), 32*4) == ldU32(p1, 10*4) {
					v2 = cur
					break
				}
			}
		} else {
			if (ldU32(p1, 2*4) & 0x20400000) != 0 {
				v2 = nox_xxx_netSpriteByCodeStatic_45A720(int(ldU32(p1, 10*4)))
			} else {
				v2 = nox_xxx_netSpriteByCodeDynamic_45A6F0(int(ldU32(p1, 9*4)))
			}
			if v2 == nil {
				C.abort()
			}
		}
		if v2 != nil {
			copy(v6[:], unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(v2), 34*4)), 140))
		}
	}
	copyToEdit := false
	if v3 >= 2 {
		g349RW(unsafe.Pointer(&v6[0]), 4)
		g349RW(unsafe.Pointer(&v6[4]), 4)
		g349RW(unsafe.Pointer(&v6[8]), 4)
		g349RW(unsafe.Pointer(&v6[12]), 4)
		g349RW(unsafe.Pointer(&v6[16]), 12)
		g349RW(unsafe.Pointer(&v6[28]), 2)
		g349RW(unsafe.Pointer(&v6[30]), 2)
		g349RW(unsafe.Pointer(&v6[32]), 4)
		g349RW(unsafe.Pointer(&v6[40]), 2)
		g349RW(unsafe.Pointer(&v6[42]), 48)
		g349RW(unsafe.Pointer(&v6[90]), 16)
		g349RW(unsafe.Pointer(&v6[106]), 16)
		g349RW(unsafe.Pointer(&v6[122]), 2)
		g349RW(unsafe.Pointer(&v6[124]), 2)
		g349RW(unsafe.Pointer(&v6[126]), 2)
		g349RW(unsafe.Pointer(&v6[128]), 4)
		g349RW(unsafe.Pointer(&v6[134]), 2)
		g349RW(unsafe.Pointer(&v6[136]), 2)
		g349RW(unsafe.Pointer(&v6[138]), 1)
		if v3 > 40 {
			if v3 >= 42 {
				g349RW(unsafe.Pointer(&v6[36]), 4)
			} else {
				var v4 uint8
				g349RW(unsafe.Pointer(&v4), 1)
				*(*uint32)(unsafe.Pointer(&v6[36])) = uint32(v4)
			}
			if nox_crypt_IsReadOnly() == 1 {
				copyToEdit = true
			}
		} else if nox_crypt_IsReadOnly() == 1 {
			*(*uint32)(unsafe.Pointer(&v6[36])) = 0
			copyToEdit = true
		}
	} else {
		g349RW(unsafe.Pointer(&v6[0]), 4)
		g349RW(unsafe.Pointer(&v6[4]), 4)
		g349RW(unsafe.Pointer(&v6[8]), 4)
		g349RW(unsafe.Pointer(&v6[12]), 4)
		g349RW(unsafe.Pointer(&v6[16]), 12)
		g349RW(unsafe.Pointer(&v6[28]), 2)
		g349RW(unsafe.Pointer(&v6[30]), 2)
		g349RW(unsafe.Pointer(&v6[32]), 4)
		*(*uint16)(unsafe.Pointer(&v6[40])) = 0
		*(*uint16)(unsafe.Pointer(&v6[122])) = 0
		*(*uint16)(unsafe.Pointer(&v6[124])) = 0
		*(*uint16)(unsafe.Pointer(&v6[126])) = 0
		*(*uint32)(unsafe.Pointer(&v6[128])) = 0
		*(*uint16)(unsafe.Pointer(&v6[134])) = 0
		v6[138] = 0x80
		if nox_crypt_IsReadOnly() == 1 {
			if *(*float32)(unsafe.Pointer(&v6[4])) > 63.0 ||
				float64(*(*int32)(unsafe.Pointer(&v6[12])))*memmap.Float64(0x581450, 9752) > memmap.Float64(0x581450, 9744) {
				sub_484CE0(C.int(uintptr(unsafe.Pointer(&v6[0]))), 63.0)
			}
			copyToEdit = true
		}
	}
	if copyToEdit && bool(C.nox_common_gameFlags_check_40A5C0(6291456)) {
		editData := ldPtr(p1, 189*4)
		copy(unsafe.Slice((*byte)(unsafe.Add(editData, 2432)), 140), v6[:])
	}
	return g350XferInvFinish(v3, p1, v5)
}

//export nox_xxx_XFerSentry_4F5E50
func nox_xxx_XFerSentry_4F5E50(a1 C.int) C.int {
	v1 := intPtr(a1)
	v2 := ldPtr(v1, 748)
	v3 := ldU32(v1, 136)
	ver := int16(61)
	g349RW(unsafe.Pointer(&ver), 2)
	if ver > 61 {
		return 0
	}
	if nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(v1), C.int(ver)) == 0 {
		return 0
	}
	g349RW(unsafe.Add(v2, 4), 4)
	g349RW(unsafe.Add(v2, 8), 4)
	if nox_crypt_IsReadOnly() == 1 || bool(C.nox_common_gameFlags_check_40A5C0(0x200000)) {
		stU32(v2, 0, ldU32(v2, 4))
	}
	if ver >= 61 {
		g349RW(v2, 4)
	}
	return g350XferInvFinish(ver, v1, v3)
}
