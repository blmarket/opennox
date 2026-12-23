package legacy

/*
#include "GAME1.h"
#include "GAME3_3.h"

int nox_common_randomInt_415FA0(int a1, int a2);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func g347ModifAllow(desc *server.ModifierEff, weapon bool) uint32 {
	if weapon {
		return desc.AllowWeapons28
	}
	return desc.AllowArmor32
}

func g347CountModif(base uintptr, tierMask, itemMask uint32, weapon bool, exclOff uintptr, enchFlag uint8) int32 {
	if memmap.Uint32(0x587000, base+4) == 0 {
		return 0
	}
	cnt := int32(0)
	for off := base; ; off += 24 {
		desc := (*server.ModifierEff)(unsafe.Pointer(uintptr(memmap.Uint32(0x587000, off))))
		if (tierMask&memmap.Uint32(0x587000, off+8)) != 0 &&
			(itemMask&g347ModifAllow(desc, weapon)) != 0 &&
			(itemMask&memmap.Uint32(0x587000, off+exclOff)) == 0 &&
			(enchFlag == 0 || (uint8(desc.AllowPos36)&enchFlag) != 0) {
			cnt++
		}
		if memmap.Uint32(0x587000, off+28) == 0 {
			break
		}
	}
	return cnt
}

func g347PickModif(base uintptr, tierMask, itemMask uint32, weapon bool, exclOff uintptr, enchFlag uint8, pick int32) (val uint32, idx int, ok bool) {
	if memmap.Uint32(0x587000, base+4) == 0 {
		return 0, 0, false
	}
	cur := int32(0)
	for k := 0; ; k++ {
		off := base + uintptr(24*k)
		desc := (*server.ModifierEff)(unsafe.Pointer(uintptr(memmap.Uint32(0x587000, off))))
		if (tierMask&memmap.Uint32(0x587000, off+8)) != 0 &&
			(itemMask&g347ModifAllow(desc, weapon)) != 0 &&
			(itemMask&memmap.Uint32(0x587000, off+exclOff)) == 0 &&
			(enchFlag == 0 || (uint8(desc.AllowPos36)&enchFlag) != 0) {
			if cur == pick {
				return memmap.Uint32(0x587000, off), k, true
			}
			cur++
		}
		if memmap.Uint32(0x587000, off+28) == 0 {
			return 0, 0, false
		}
	}
}

func g347RandEnchTier(a2 uint32) uint32 {
	v := int32(a2 >> 1)
	if v >= 1 {
		if v >= 5 {
			v = 4
		}
	} else {
		v = 1
	}
	lo := v - 1
	hi := v + 1
	if lo < 1 {
		lo = 1
	}
	if hi >= 5 {
		hi = 4
	}
	return uint32(C.nox_common_randomInt_415FA0(C.int(lo), C.int(hi)))
}

//export nox_xxx_rewardMakeArmor_4F0E80
func nox_xxx_rewardMakeArmor_4F0E80(a1 C.int, a2 C.uint) *C.uint32_t {
	v65 := 0
	v64 := uint32(nox_server_rewardGen_pickRandomSlots_4F0B60(a2))
	if memmap.Uint32(0x587000, 208180) == 0 {
		return nil
	}
	v3 := int32(0)
	for off := uintptr(208192); ; off += 20 {
		if (memmap.Uint8(0x587000, off-4)&2) != 0 &&
			(v64&memmap.Uint32(0x587000, off)) != 0 &&
			C.nox_xxx_getUnitDefDd10_4E3BA0(C.int(memmap.Uint32(0x587000, off-8))) != 0 {
			v3 += int32(memmap.Uint8(0x587000, off-16))
		}
		if memmap.Uint32(0x587000, off+8) == 0 {
			break
		}
	}
	if v3 == 0 {
		return nil
	}
	v7 := int32(C.nox_common_randomInt_415FA0(0, C.int(v3-1)))
	if memmap.Uint32(0x587000, 208180) == 0 {
		return nil
	}
	v8 := int32(0)
	v9 := 0
	for off := uintptr(208192); ; off += 20 {
		if (memmap.Uint8(0x587000, off-4)&2) != 0 &&
			(v64&memmap.Uint32(0x587000, off)) != 0 &&
			C.nox_xxx_getUnitDefDd10_4E3BA0(C.int(memmap.Uint32(0x587000, off-8))) != 0 {
			v8 += int32(memmap.Uint8(0x587000, off-16))
			if v7 < v8 {
				break
			}
		}
		v9++
		if memmap.Uint32(0x587000, off+8) == 0 {
			return nil
		}
	}
	v12 := memmap.Uint32(0x587000, uintptr(208184+20*v9))
	if v12 == 0 {
		return nil
	}
	v13 := uint32(C.sub_415D10(C.int(v12)))
	v14 := C.nox_xxx_newObjectWithTypeInd_4E3450(C.int(v12))
	if v14 == nil {
		return nil
	}
	var v15 int32
	switch v64 {
	case 2:
		v15 = int32(C.nox_common_randomInt_415FA0(0, 1))
	case 4:
		v15 = int32(C.nox_common_randomInt_415FA0(0, 2))
	case 8:
		v15 = int32(C.nox_common_randomInt_415FA0(1, 3))
	case 16:
		v15 = int32(C.nox_common_randomInt_415FA0(2, 4))
	default:
		return (*C.uint32_t)(unsafe.Pointer(v14))
	}
	if v15 == 0 {
		return (*C.uint32_t)(unsafe.Pointer(v14))
	}

	v67, freeV67 := alloc.New(server.ModifierInitData{})
	defer freeV67()

	var v17 uint16
	switch v15 {
	case 1:
		v16 := int32(C.nox_common_randomInt_415FA0(1, 100))
		if v16 > 20 {
			if v16 > 50 {
				v17 = 2
			} else {
				v17 = 1
			}
		} else {
			v17 = 4
		}
	case 2:
		v18 := int32(C.nox_common_randomInt_415FA0(1, 100))
		if v18 > 12 {
			if v18 > 25 {
				v17 = 3
			} else {
				v17 = 6
			}
		} else {
			v17 = 5
		}
	case 3:
		v17 = 7
	default:
		v17 = 15
		if v15 != 4 {
			v17 = uint16(a2)
		}
	}

	if (v17 & 1) != 0 {
		if g347CountModif(210852, v64, v13, false, 12, 0) == 0 {
			if (v17 & 2) != 0 {
				if (v17 & 4) != 0 {
					if (v17 & 8) == 0 {
						v17 |= 8
					}
				} else {
					v17 |= 4
				}
			} else {
				v17 |= 2
			}
			v17 &^= 1
		}
	}
	if (v17 & 2) != 0 {
		if g347CountModif(210996, v64, v13, false, 12, 0) == 0 {
			if (v17 & 4) != 0 {
				if (v17 & 8) == 0 {
					v17 |= 8
				}
			} else {
				v17 |= 4
			}
			v17 &^= 2
		}
	}
	if (v17 & 4) != 0 {
		if g347CountModif(209340, v64, v13, false, 12, 1) == 0 {
			v17 &= 0xFFF3
		}
	}
	if v17 == 0 {
		return (*C.uint32_t)(unsafe.Pointer(v14))
	}

	if (v17 & 1) != 0 {
		if cnt := g347CountModif(210852, v64, v13, false, 12, 0); cnt != 0 {
			pick := int32(C.nox_common_randomInt_415FA0(0, C.int(cnt-1)))
			if val, _, ok := g347PickModif(210852, v64, v13, false, 12, 0, pick); ok {
				v67.Modifiers[0] = (*server.ModifierEff)(unsafe.Pointer(uintptr(val)))
			}
		}
	}
	if (v17 & 2) != 0 {
		if cnt := g347CountModif(210996, v64, v13, false, 12, 0); cnt != 0 {
			pick := int32(C.nox_common_randomInt_415FA0(0, C.int(cnt-1)))
			if val, _, ok := g347PickModif(210996, v64, v13, false, 12, 0, pick); ok {
				v67.Modifiers[1] = (*server.ModifierEff)(unsafe.Pointer(uintptr(val)))
			}
		}
	}
	if (v17 & 4) != 0 {
		if cnt := g347CountModif(209340, v64, v13, false, 12, 1); cnt != 0 {
			pick := int32(C.nox_common_randomInt_415FA0(0, C.int(cnt-1)))
			if val, idx, ok := g347PickModif(209340, v64, v13, false, 12, 1, pick); ok {
				v65 = idx
				v67.Modifiers[2] = (*server.ModifierEff)(unsafe.Pointer(uintptr(val)))
			}
		}
	}
	if (v17 & 8) != 0 {
		v55 := g347RandEnchTier(uint32(a2))
		if cnt := g347CountModif(209340, v55, v13, false, 12, 2); cnt != 0 {
			pick := int32(C.nox_common_randomInt_415FA0(0, C.int(cnt-1)))
			if val, idx, ok := g347PickModif(209340, v55, v13, false, 12, 2, pick); ok {
				if memmap.Uint8(0x587000, uintptr(209336+24*v65)) != memmap.Uint8(0x587000, uintptr(209336+24*idx)) {
					v67.Modifiers[3] = (*server.ModifierEff)(unsafe.Pointer(uintptr(val)))
				}
			}
		}
	}
	C.nox_xxx_modifSetItemAttrs_4E4990(v14, (*C.int)(unsafe.Pointer(v67)))
	return (*C.uint32_t)(unsafe.Pointer(v14))
}

//export nox_xxx_rewardMakeWeapon_4F14E0
func nox_xxx_rewardMakeWeapon_4F14E0(a1 C.int, a2 C.uint) C.int {
	v74 := 0
	v72 := uint32(nox_server_rewardGen_pickRandomSlots_4F0B60(a2))
	if memmap.Uint32(0x587000, 208180) == 0 {
		return 0
	}
	v3 := int32(0)
	for off := uintptr(208192); ; off += 20 {
		if (memmap.Uint8(0x587000, off-4)&1) != 0 &&
			(v72&memmap.Uint32(0x587000, off)) != 0 &&
			C.nox_xxx_getUnitDefDd10_4E3BA0(C.int(memmap.Uint32(0x587000, off-8))) != 0 {
			v3 += int32(memmap.Uint8(0x587000, off-16))
		}
		if memmap.Uint32(0x587000, off+8) == 0 {
			break
		}
	}
	if v3 == 0 {
		return 0
	}
	v7 := int32(C.nox_common_randomInt_415FA0(0, C.int(v3-1)))
	v8 := int32(0)
	v9 := 0
	v12 := uint32(a2)
	if memmap.Uint32(0x587000, 208180) != 0 {
		for off := uintptr(208192); ; off += 20 {
			if (memmap.Uint8(0x587000, off-4)&1) != 0 &&
				(v72&memmap.Uint32(0x587000, off)) != 0 &&
				C.nox_xxx_getUnitDefDd10_4E3BA0(C.int(memmap.Uint32(0x587000, off-8))) != 0 {
				v8 += int32(memmap.Uint8(0x587000, off-16))
				if v7 < v8 {
					v12 = memmap.Uint32(0x587000, uintptr(208184+20*v9))
					break
				}
			}
			v9++
			if memmap.Uint32(0x587000, off+8) == 0 {
				v12 = uint32(a2)
				break
			}
		}
	}
	if v12 == 0 {
		return 0
	}
	v73 := uint32(C.nox_xxx_ammoCheck_415880(C.int(v12)))
	v13 := C.nox_xxx_newObjectWithTypeInd_4E3450(C.int(v12))
	if v13 == nil {
		return 0
	}
	p14 := unsafe.Pointer(v13)
	v14 := C.int(uintptr(p14))

	v76, freeV76 := alloc.New(server.ModifierInitData{})
	defer freeV76()

	if (uint32(AsObjectP(p14).ObjClass)&0x1000) != 0 && (uint32(AsObjectP(p14).ObjSubClass)&0x47F0000) != 0 {
		namePtr := *memmap.PtrPtr(0x587000, uintptr(208180+20*v9))
		if *(*uint8)(namePtr) == 35 {
			v76.Modifiers[0] = nil
			v76.Modifiers[1] = nil
			csR1, freeR1 := alloc.CString("Replenishment1")
			v16 := C.nox_xxx_modifGetIdByName_413290((*C.char)(unsafe.Pointer(csR1)))
			freeR1()
			v76.Modifiers[2] = (*server.ModifierEff)(C.nox_xxx_modifGetDescById_413330(v16))
			v76.Modifiers[3] = nil
			v76.Field16 = 0
			C.nox_xxx_modifSetItemAttrs_4E4990(v13, (*C.int)(unsafe.Pointer(v76)))
		}
		return v14
	}

	var v17 int32
	switch v72 {
	case 2:
		v17 = int32(C.nox_common_randomInt_415FA0(0, 1))
	case 4:
		v17 = int32(C.nox_common_randomInt_415FA0(0, 2))
	case 8:
		v17 = int32(C.nox_common_randomInt_415FA0(1, 3))
	case 16:
		v17 = int32(C.nox_common_randomInt_415FA0(2, 4))
	default:
		return v14
	}
	if v17 == 0 {
		return v14
	}

	var v19 uint16
	switch v17 {
	case 1:
		v18 := int32(C.nox_common_randomInt_415FA0(1, 100))
		if v18 > 20 {
			if v18 > 50 {
				v19 = 2
			} else {
				v19 = 1
			}
		} else {
			v19 = 4
		}
	case 2:
		v20 := int32(C.nox_common_randomInt_415FA0(1, 100))
		if v20 > 12 {
			if v20 > 25 {
				v19 = 3
			} else {
				v19 = 6
			}
		} else {
			v19 = 5
		}
	case 3:
		v19 = 7
	case 4:
		v19 = 15
	}

	if (v19 & 1) != 0 {
		if g347CountModif(210708, v72, v73, true, 16, 0) == 0 {
			if (v19 & 2) != 0 {
				if (v19 & 4) != 0 {
					if (v19 & 8) == 0 {
						v19 |= 8
					}
					v19 &^= 1
				} else {
					v19 = (v19 | 4) &^ 1
				}
			} else {
				v19 = (v19 | 2) &^ 1
			}
		}
	}
	if (v19 & 2) != 0 {
		if g347CountModif(210996, v72, v73, true, 16, 0) == 0 {
			if (v19 & 4) != 0 {
				if (v19 & 8) == 0 {
					v19 |= 8
				}
			} else {
				v19 |= 4
			}
			v19 &^= 2
		}
	}
	if (v19 & 4) != 0 {
		if g347CountModif(209340, v72, v73, true, 16, 1) == 0 {
			v19 &= 0xFFF3
		}
	}
	if v19 == 0 {
		return v14
	}

	if (v19 & 1) != 0 {
		if cnt := g347CountModif(210708, v72, v73, true, 16, 0); cnt != 0 {
			pick := int32(C.nox_common_randomInt_415FA0(0, C.int(cnt-1)))
			if val, _, ok := g347PickModif(210708, v72, v73, true, 16, 0, pick); ok {
				v76.Modifiers[0] = (*server.ModifierEff)(unsafe.Pointer(uintptr(val)))
			}
		}
	}
	if (v19 & 2) != 0 {
		if cnt := g347CountModif(210996, v72, v73, true, 16, 0); cnt != 0 {
			pick := int32(C.nox_common_randomInt_415FA0(0, C.int(cnt-1)))
			if val, _, ok := g347PickModif(210996, v72, v73, true, 16, 0, pick); ok {
				v76.Modifiers[1] = (*server.ModifierEff)(unsafe.Pointer(uintptr(val)))
			}
		}
	}
	if (v19 & 4) != 0 {
		v50 := g347RandEnchTier(uint32(a2))
		if cnt := g347CountModif(209340, v50, v73, true, 16, 1); cnt != 0 {
			pick := int32(C.nox_common_randomInt_415FA0(0, C.int(cnt-1)))
			if val, idx, ok := g347PickModif(209340, v50, v73, true, 16, 1, pick); ok {
				v74 = idx
				v76.Modifiers[2] = (*server.ModifierEff)(unsafe.Pointer(uintptr(val)))
			}
		}
	}
	if (v19 & 8) != 0 {
		v62 := g347RandEnchTier(uint32(a2))
		if cnt := g347CountModif(209340, v62, v73, true, 16, 2); cnt != 0 {
			pick := int32(C.nox_common_randomInt_415FA0(0, C.int(cnt-1)))
			if val, idx, ok := g347PickModif(209340, v62, v73, true, 16, 2, pick); ok {
				if memmap.Uint8(0x587000, uintptr(209336+24*v74)) != memmap.Uint8(0x587000, uintptr(209336+24*idx)) {
					v76.Modifiers[3] = (*server.ModifierEff)(unsafe.Pointer(uintptr(val)))
				}
			}
		}
	}
	C.nox_xxx_modifSetItemAttrs_4E4990(v13, (*C.int)(unsafe.Pointer(v76)))
	return v14
}
