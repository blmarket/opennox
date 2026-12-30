package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/ccall"
	"github.com/opennox/opennox/v1/server"
)

var testPrefabXferCbPtr = ccall.Register("test_prefab_xfer", func(a *ccall.Args) ccall.Ret {
	*(*unsafe.Pointer)(a.Ptr(1)) = a.Ptr(0)
	return ccall.RetInt(-7)
})

func g319Sub502B10() int32 {
	return sub_502B10()
}

func g319Sub502D70(a1 int32) int32 {
	return sub_502D70(a1)
}

func g319MapgenSaveMap(a1 int32) int32 {
	return nox_xxx_mapgenSaveMap_503830(a1)
}

func g319TileAlloc(a1, a2 int32, slot byte) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_tileAllocTileInCoordList_5040A0(a1, a2, slot))
}

func g319TileInit(a1, a2 int32) int32 {
	return nox_xxx_tileInit_504150(a1, a2)
}

func g319Sub504330(a1, a2 int32) int32 {
	return sub_504330(a1, a2)
}

func g319Sub504560(a1, a2 int32) int32 {
	return sub_504560(a1, a2)
}

func g319Sub504980() int32 {
	return sub_504980()
}

func g319Sub506870(a1, a2 int32, a3 unsafe.Pointer) int8 {
	return sub_506870(a1, a2, (*uint16)(a3))
}

func g319Sub5068E0(a1, a2 int32, a3 unsafe.Pointer) int8 {
	return sub_5068E0(a1, a2, (*uint16)(a3))
}

func g319Sub509120(a1 *server.Object, a2 int32, a3 unsafe.Pointer) {
	sub_509120(a1, a2, (*int8)(a3))
}

func g319Sub5096F0() int32 {
	return sub_5096F0()
}

func g319SetMapgenState(v480, v476, v396, v596 uint32, p540, p532, p556, p548 unsafe.Pointer) {
	dword_5d4594_1599480 = v480
	dword_5d4594_1599476 = v476
	dword_5d4594_3835396 = v396
	dword_5d4594_1599596 = v596
	dword_5d4594_1599540 = p540
	dword_5d4594_1599532 = p532
	dword_5d4594_1599556 = p556
	dword_5d4594_1599548 = p548
}

func g319GetTileListHead() unsafe.Pointer {
	return dword_5d4594_1599556
}

func g319Clear502B10Path() {
	if dword_5d4594_1599588 != nil {
		*(*byte)(dword_5d4594_1599588) = 0
	}
}

func g319SetGameFlags(flags uint32) {
	nox_xxx_setGameFlags_40A4D0(flags)
}

func g319UnsetGameFlags(flags uint32) {
	nox_common_gameFlags_unset_40A540(flags)
}

func g319CFree(p unsafe.Pointer) {
	alloc.FreePinned(p)
}

func testPrefabXferPtr() unsafe.Pointer { return testPrefabXferCbPtr }
