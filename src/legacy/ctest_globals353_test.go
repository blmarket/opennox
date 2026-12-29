package legacy

import "unsafe"

func g353GenReadSpellSet(dst, f unsafe.Pointer) int32 {
	return int32(nox_xxx_genReadSpellSet_51EFB0(int32(uintptr(dst)), (*FILE)(f)))
}

func g353GenReadWeaponSet(dst, f unsafe.Pointer) int32 {
	return int32(nox_xxx_genReadWeaponSet_51F030(int32(uintptr(dst)), (*FILE)(f)))
}

func g353Sub51F230(item, f unsafe.Pointer) int32 {
	return int32(sub_51F230((*nox_mapgen_itemSet_t)(item), (*FILE)(f)))
}

func g353GenReadArmorSet(dst, f unsafe.Pointer) int32 {
	return int32(nox_xxx_genReadArmorSet_51F640(int32(uintptr(dst)), (*FILE)(f)))
}

func g353GenReadExit(dst, f unsafe.Pointer) int32 {
	return int32(nox_xxx_genReadExit_51F800(int32(uintptr(dst)), (*FILE)(f)))
}

func g353GenReadDecor(dst, f unsafe.Pointer) int32 {
	return int32(nox_xxx_genReadDecor_51F9F0((*uint32)(dst), (*FILE)(f)))
}

func g353GenDecorReadWallFloor(decor, f unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_genDecorReadWallFloor_51FE00((*nox_mapgen_decor_t)(decor), (*FILE)(f)))
}

func g353Sub51FEC0(wf unsafe.Pointer, kind int32, f unsafe.Pointer) int32 {
	return int32(sub_51FEC0((*nox_mapgen_wallFloor_t)(wf), int32(kind), (*FILE)(f)))
}

func g353GetTmplPtr() uint32 {
	return uint32(dword_5d4594_2487524)
}

func g353SetTmplPtr(v uint32) {
	dword_5d4594_2487524 = uint32(v)
}

func g353FreeItemSetList(head unsafe.Pointer) {
	for p := (*nox_mapgen_itemSet_t)(head); p != nil; {
		next := p.next
		nox_xxx_mapGenFreeStr_51F1F0(p)
		p = next
	}
}
