package legacy

import (
	"github.com/opennox/opennox/v1/server/mapgen"
	"unsafe"
)

func g353GenReadSpellSet(dst *mapgen.Theme, f *FILE) int32 {
	return int32(nox_xxx_genReadSpellSet_51EFB0(dst, f))
}

func g353GenReadWeaponSet(dst *mapgen.Theme, f *FILE) int32 {
	return int32(nox_xxx_genReadWeaponSet_51F030(dst, f))
}

func g353Sub51F230(item *nox_mapgen_itemSet_t, f *FILE) int32 {
	return int32(sub_51F230(item, f))
}

func g353GenReadArmorSet(dst *mapgen.Theme, f *FILE) int32 {
	return int32(nox_xxx_genReadArmorSet_51F640(dst, f))
}

func g353GenReadExit(dst *mapgen.Theme, f *FILE) int32 {
	return int32(nox_xxx_genReadExit_51F800(dst, f))
}

func g353GenReadDecor(dst *mapgen.Theme, f *FILE) int32 {
	return int32(nox_xxx_genReadDecor_51F9F0(dst, f))
}

func g353GenDecorReadWallFloor(decor *nox_mapgen_decor_t, f *FILE) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_genDecorReadWallFloor_51FE00(decor, f))
}

func g353Sub51FEC0(wf *nox_mapgen_wallFloor_t, kind int32, f *FILE) int32 {
	return int32(sub_51FEC0(wf, int32(kind), f))
}

func g353GetTmplPtr() uint32 {
	return uint32(dword_5d4594_2487524)
}

func g353SetTmplPtr(v uint32) {
	dword_5d4594_2487524 = uint32(v)
}

func g353FreeItemSetList(head *nox_mapgen_itemSet_t) {
	for p := head; p != nil; {
		next := p.next
		nox_xxx_mapGenFreeStr_51F1F0(p)
		p = next
	}
}
