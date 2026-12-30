package legacy

import (
	"github.com/opennox/opennox/v1/server/mapgen"
	"unsafe"
)

func g352Sub51DED0() int32 {
	return int32(sub_51DED0())
}

func g352GoStr(p unsafe.Pointer) string {
	return GoString((*int8)(p))
}

func g352MapSaveMap(path string, compress int32) int32 {
	cpath := CString(path)
	defer StrFree(cpath)
	return int32(nox_xxx_mapSaveMap_51E010(cpath, int32(compress)))
}

func g352Map51E140() int32 {
	return int32(nox_xxx_map_51E140())
}

func g352MapGenSpellIdByName(name string) int32 {
	cname := CString(name)
	defer StrFree(cname)
	return int32(nox_xxx_mapGenSpellIdByName_51E1D0(cname))
}

func g352MapGenReadTheme(dst *mapgen.Theme, name string) int32 {
	cname := CString(name)
	defer StrFree(cname)
	return int32(nox_xxx_mapGenReadTheme_51E260(dst, int32(uintptr(unsafe.Pointer(cname)))))
}

func g352MapGenReadLine(f *FILE, buf unsafe.Pointer) int32 {
	return int32(nox_xxx_mapGenReadLine_51E540(f, (*uint8)(buf)))
}

func g352Sub51E670(f *FILE) int32 {
	return int32(sub_51E670(f))
}

func g352Sub51E720(f *FILE) int32 {
	return int32(sub_51E720(f))
}

func g352Sub51E780(f *FILE) int32 {
	return int32(sub_51E780(f))
}

func g352Sub51E800(f, out unsafe.Pointer) int32 {
	return int32(sub_51E800(int32(uintptr(f)), (*uint32)(out)))
}

func g352Sub51EAF0(f, out unsafe.Pointer) int32 {
	return int32(sub_51EAF0(int32(uintptr(f)), (*uint32)(out)))
}

func g352GenReadAlgData(dst *mapgen.Theme, f *FILE) int32 {
	return int32(nox_xxx_genReadAlgData_51EBB0(dst, f))
}
