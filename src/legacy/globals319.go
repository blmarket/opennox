package legacy

/*
#include <errno.h>
#include <math.h>
#include <stdlib.h>
#include <string.h>
#include "defs.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME2.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5_2.h"
#include "common__binfile.h"
#include "common__crypt.h"
#include "common__net_list.h"
#include "common__system__team.h"
#include "common/fs/nox_fs.h"
#include "common__magic__speltree.h"
#include "operators.h"
#include "server__magic__plyrspel.h"
#include "server__magic__spell__execdur.h"
#include "server__script__file.h"
#include "server__script__script.h"

extern uint32_t dword_5d4594_3835368;
extern uint32_t dword_5d4594_1599644;
extern uint32_t dword_5d4594_3835392;
extern uint32_t dword_5d4594_3835312;
extern uint32_t dword_5d4594_1599616;
extern uint32_t dword_5d4594_3835396;
extern uint32_t dword_5d4594_1599596;
extern uint32_t dword_5d4594_1599576;
extern uint32_t dword_5d4594_1599656;
extern FILE* nox_file_8;
extern uint32_t dword_5d4594_1599480;
extern uint32_t dword_5d4594_1599476;
extern void* dword_5d4594_1599540;
extern void* dword_5d4594_1599532;
extern void* dword_5d4594_1599556;
extern void* dword_5d4594_1599548;
extern void* dword_5d4594_1599588;
extern void* dword_5d4594_1599592;
extern uint32_t nox_tile_def_cnt;
extern nox_tileDef_t nox_tile_defs_arr[176];

extern void nox_xxx_waypoint_5799C0();
extern void sub_579D20();
extern nox_waypoint_t* sub_579890();
extern void sub_579E90(nox_waypoint_t* a1);
extern int nox_server_mapLoadAddGroup_57C0C0(char* a1, unsigned int a2, unsigned char a3);
extern nox_waypoint_t* nox_xxx_waypointNewNotMap_579970(int a1, float a2, float a3);

static int g319_fseek_cur(FILE* f, int off) {
	return nox_fs_fseek_cur(f, off);
}
static int g319_call_xfer(uint32_t* v2, int4* v25) {
	return ((int (*)(uint32_t*, int4*))v2[176])(v2, v25);
}
static size_t g319_fread(unsigned char* a1, size_t a2) {
	return nox_xxx_fileReadWrite_426AC0_file3_fread(a1, a2);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export sub_502B10
func sub_502B10() C.int {
	C.dword_5d4594_1599596 = 0
	if C.dword_5d4594_1599588 == nil {
		C.dword_5d4594_1599588 = C.calloc(1, 0x800)
	}
	if C.dword_5d4594_1599592 == nil {
		C.dword_5d4594_1599592 = C.calloc(1, 0x800)
	}
	if C.dword_5d4594_1599576 == 0 {
		C.dword_5d4594_1599576 = C.uint32_t(uintptr(C.calloc(2048, C.sizeof_nox_mapgen_prefabIndex_t)))
	}
	if C.strlen((*C.char)(C.dword_5d4594_1599588)) != 0 {
		fp := C.sub_502DA0((*C.char)(C.dword_5d4594_1599588))
		if fp != nil {
			var v8 C.int
			C.nox_fs_fread(C.nox_file_8, unsafe.Pointer(&v8), 4)
			if v8 == -889266515 {
				arr := (*[2048]C.nox_mapgen_prefabIndex_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1599576)))
				var v4, v5 C.char
				var v6, v7 C.int
				var v9, v10 C.float
				var v11 [64]C.char
				for {
					v6 = 0
					C.nox_fs_fread(C.nox_file_8, unsafe.Pointer(&v6), 4)
					v1 := int32(v6)
					if v1 == 0 {
						break
					}
					if C.dword_5d4594_1599596 >= 2048 {
						C.sub_502DF0()
						return 0
					}
					idx := C.dword_5d4594_1599596
					arr[idx].fileOffset = C.uint32_t(C.nox_fs_ftell(C.nox_file_8) - 4)
					C.nox_fs_fread(C.nox_file_8, unsafe.Pointer(&v7), 1)
					n := uint8(v7)
					C.nox_fs_fread(C.nox_file_8, unsafe.Pointer(&v11[0]), C.int(n))
					v2 := -1 - int32(n)
					v11[n] = 0
					v3 := v2 + v1
					C.strcpy((*C.char)(unsafe.Pointer(&arr[idx])), &v11[0])
					C.nox_fs_fread(C.nox_file_8, unsafe.Pointer(&v4), 1)
					C.nox_fs_fread(C.nox_file_8, unsafe.Pointer(&v5), 1)
					C.nox_fs_fread(C.nox_file_8, unsafe.Pointer(&v9), 4)
					C.nox_fs_fread(C.nox_file_8, unsafe.Pointer(&v10), 4)
					arr[idx].field_64 = v9
					arr[idx].field_68 = v10
					C.dword_5d4594_1599596++
					C.g319_fseek_cur(C.nox_file_8, C.int(v3-10))
				}
				C.sub_502DF0()
				return 1
			}
			C.sub_502DF0()
			return 0
		}
	}
	return 0
}

//export sub_502D70
func sub_502D70(a1 C.int) C.int {
	if int32(a1) < 0 || int32(a1) >= int32(C.dword_5d4594_1599596) {
		return 0
	}
	C.dword_5d4594_3835396 = C.uint32_t(a1)
	if nox_xxx_mapgenSaveMap_503830(a1) == 0 {
		return 1
	}
	return 0
}

//export nox_xxx_mapgenSaveMap_503830
func nox_xxx_mapgenSaveMap_503830(a1 C.int) C.int {
	if int32(a1) < 0 || int32(a1) >= int32(C.dword_5d4594_1599596) {
		return 0
	}
	C.nox_xxx_free_503F40()
	*memmap.PtrInt32(0x5D4594, 1599572) = -1
	C.dword_5d4594_1599644 = 0
	C.sub_502DA0((*C.char)(C.dword_5d4594_1599588))
	if C.sub_502E10(a1) == nil {
		return 0
	}
	v1 := C.nox_xxx_mapgenGetSomeFile_426A60()
	var v5 C.uchar
	var v6 C.int
	var v7 C.char
	var v8, v9, v10 C.int
	v11, freeV11 := alloc.Make([]C.int{}, 8)
	defer freeV11()
	v19, freeV19 := alloc.Make([]C.int{}, 2)
	defer freeV19()
	var v21, v22, v23 C.int
	var v24 [4]C.char
	v25, freeV25 := alloc.New(C.int4{})
	defer freeV25()
	var v26 [64]C.char
	v27, freeV27 := alloc.Make([]C.char{}, 256)
	defer freeV27()

	C.nox_fs_fread(v1, unsafe.Pointer(&v22), 4)
	C.nox_fs_fread(v1, unsafe.Pointer(&v9), 1)
	C.nox_fs_fread(v1, unsafe.Pointer(&v26[0]), C.int(uint8(v9)))
	C.nox_fs_fread(v1, unsafe.Pointer(&v7), 1)
	C.nox_fs_fread(v1, unsafe.Pointer(&v5), 1)
	C.nox_fs_fread(v1, unsafe.Pointer(&v21), 4)
	C.nox_fs_fread(v1, unsafe.Pointer(&v23), 4)
	if uint8(v5) > 1 {
		C.nox_fs_fread(v1, unsafe.Pointer(&v6), 4)
		C.g319_fseek_cur(v1, v6)
	}
	C.nox_fs_fread(v1, unsafe.Pointer(&v10), 4)
	if v10 != -889266515 {
		return 0
	}
	C.nox_fs_fread(v1, unsafe.Pointer(&v19[0]), 4)
	C.nox_fs_fread(v1, unsafe.Pointer(&v19[1]), 4)
	C.nox_xxx_mapWall_426A80(&v19[0])
	C.nox_fs_fread(v1, unsafe.Pointer(&v11[0]), 4)
	C.nox_fs_fread(v1, unsafe.Pointer(&v11[1]), 4)
	C.nox_fs_fread(v1, unsafe.Pointer(&v11[6]), 4)
	C.nox_fs_fread(v1, unsafe.Pointer(&v11[7]), 4)
	C.nox_fs_fread(v1, unsafe.Pointer(&v11[2]), 4)
	C.nox_fs_fread(v1, unsafe.Pointer(&v11[3]), 4)
	C.nox_fs_fread(v1, unsafe.Pointer(&v11[4]), 4)
	C.nox_fs_fread(v1, unsafe.Pointer(&v11[5]), 4)
	C.sub_4D3C80((*C.uint32_t)(unsafe.Pointer(&v11[0])))
	C.memcpy(memmap.PtrOff(0x5D4594, 1599500), unsafe.Pointer(&v11[0]), 0x20)
	C.sub_428170(unsafe.Pointer(&v11[0]), v25)
	C.nox_xxx_cryptSetTypeMB_426A50(1)
	for {
		v6 = 0
		v8 = v8 &^ 0xFF
		C.g319_fread((*C.uchar)(unsafe.Pointer(&v8)), 1)
		if uint8(v8) == 0 {
			break
		}
		C.g319_fread((*C.uchar)(unsafe.Pointer(&v27[0])), C.size_t(uint8(v8)))
		C.g319_fread((*C.uchar)(unsafe.Pointer(&v24[0])), 4)
		if C.nox_xxx_mapReadSection_426EA0(unsafe.Pointer(&v11[0]), &v27[0], (*C.uint32_t)(unsafe.Pointer(&v6))) == 0 {
			if v6 == 1 {
				C.sub_502DF0()
				return 0
			}
			v2 := C.nox_xxx_newObjectByTypeID_4E3810(&v27[0])
			if v2 == nil {
				return 0
			}
			if C.g319_call_xfer((*C.uint32_t)(unsafe.Pointer(v2)), v25) == 0 {
				C.nox_xxx_objectFreeMem_4E38A0(v2)
				C.sub_502DF0()
				return 0
			}
			C.nox_xxx_servMapLoadPlaceObj_4F3F50(v2, 0, unsafe.Pointer(&v25.field_0))
		}
	}
	C.nox_xxx_cryptSetTypeMB_426A50(0)
	C.dword_5d4594_1599480 = C.uint32_t(a1)
	C.dword_5d4594_1599476 = 0
	C.dword_5d4594_3835396 = C.uint32_t(a1)
	C.sub_502DF0()
	return 1
}

//export sub_503B30
func sub_503B30(a1 *C.float2) C.int {
	var a2 C.float2
	result := C.nox_xxx_mapGenFixCoords_4D3D90(a1, &a2)
	if result == 0 {
		return result
	}
	v2 := C.dword_5d4594_3835396
	if C.dword_5d4594_1599480 != C.dword_5d4594_3835396 || int32(C.dword_5d4594_1599480) == -1 || C.dword_5d4594_1599476 == 1 {
		result = nox_xxx_mapgenSaveMap_503830(C.int(C.dword_5d4594_3835396))
		if result == 0 {
			return result
		}
		v2 = C.dword_5d4594_3835396
	}
	arr := (*[2048]C.nox_mapgen_prefabIndex_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1599576)))
	v18, freeV18 := alloc.Make([]C.int{}, 8)
	defer freeV18()
	var v13, v14 C.float2
	var v16 C.int2
	var v17 C.int4

	v18[2] = C.int(int64(a2.field_0))
	v18[3] = C.int(int64(a2.field_4))
	v13.field_0 = arr[v2].field_64 + a1.field_0
	v13.field_4 = arr[v2].field_68 + a1.field_4
	C.nox_xxx_mapGenFixCoords_4D3D90(&v13, &v14)
	v18[4] = C.int(int64(v14.field_0))
	v18[5] = C.int(int64(v14.field_4))
	v3 := float64(arr[C.dword_5d4594_3835396].field_64) + float64(a1.field_0)
	v13.field_4 = a1.field_4
	v13.field_0 = C.float(v3)
	C.nox_xxx_mapGenFixCoords_4D3D90(&v13, &v14)
	v18[0] = C.int(int64(v14.field_0))
	v18[1] = C.int(int64(v14.field_4))
	v13.field_0 = a1.field_0
	v13.field_4 = arr[C.dword_5d4594_3835396].field_68 + a1.field_4
	C.nox_xxx_mapGenFixCoords_4D3D90(&v13, &v14)
	v18[6] = C.int(int64(v14.field_0))
	v18[7] = C.int(int64(v14.field_4))
	C.sub_4D3C80((*C.uint32_t)(unsafe.Pointer(&v18[0])))
	C.sub_428170(unsafe.Pointer(&v18[0]), &v17)
	v5 := C.nox_xxx_mapGetWallSize_426A70()
	v7 := *(*uint32)(unsafe.Pointer(v5))
	*memmap.PtrUint32(0x5D4594, 1599484) = v7
	*memmap.PtrUint32(0x5D4594, 1599488) = *(*uint32)(unsafe.Add(unsafe.Pointer(v5), 4))
	*memmap.PtrFloat32(0x5D4594, 1599492) = float32(float64(int32(23 * v7)))
	*memmap.PtrFloat32(0x5D4594, 1599496) = float32(float64(int32(23 * *memmap.PtrUint32(0x5D4594, 1599488))))
	v8 := C.int(int64(float64(a2.field_0) - float64(*memmap.PtrInt32(0x5D4594, 1599508))))
	v9 := C.int(int64(float64(a2.field_4) - float64(*memmap.PtrInt32(0x5D4594, 1599512))))
	result = nox_xxx_tileInit_504150(v8, v9)
	if result == 0 {
		return result
	}
	result = sub_504330(v8, v9)
	if result == 0 {
		return result
	}
	result = sub_504560(v8, v9)
	if result == 0 {
		return result
	}
	result = C.sub_504910(v8, v9)
	if result == 0 {
		return result
	}
	C.sub_579D20()
	for i := C.int(uintptr(unsafe.Pointer(C.sub_579890()))); i != 0; i = C.sub_5798A0(i) {
		*(*uint32)(unsafe.Add(unsafe.Pointer(uintptr(i)), 480)) |= 0x80000000
	}
	C.dword_5d4594_3835392 = C.uint32_t(C.nox_xxx_interesting_xfer_4D0010((*C.uint32_t)(unsafe.Pointer(&v17)), C.int(C.dword_5d4594_3835392)))
	result = C.sub_504720(C.uint(v8), C.uint(v9))
	if result == 0 {
		return result
	}
	for j := C.int(uintptr(unsafe.Pointer(C.sub_579890()))); j != 0; j = C.sub_5798A0(j) {
		*(*uint32)(unsafe.Add(unsafe.Pointer(uintptr(j)), 4)) = 0
	}
	for k := C.nox_server_getFirstObjectUninited_4DA870(); k != nil; k = C.nox_server_getNextObjectUninited_4DA880(k) {
		*(*uint32)(unsafe.Add(unsafe.Pointer(k), 44)) = 0
	}
	C.nox_xxx_waypoint_5799C0()
	C.nox_xxx_unitClearPendingMB_4DB030()
	C.dword_5d4594_1599476 = 1
	if C.dword_5d4594_1599644 != 0 {
		*memmap.PtrUint32(0x973F18, 35880)++
		C.sub_542BF0(C.int(C.dword_5d4594_3835312), v8, v9)
		v16.field_0 = v8
		v16.field_4 = v9
		C.sub_543110((*C.char)(memmap.PtrOff(0x973F18, 30760)), (*C.int)(unsafe.Pointer(&v16)))
		if *memmap.PtrUint32(0x5D4594, 1599580) != 0 {
			C.nox_fs_remove((*C.char)(memmap.PtrOff(0x973F18, 36008)))
			C.nox_fs_move((*C.char)(memmap.PtrOff(0x973F18, 38056)), (*C.char)(memmap.PtrOff(0x973F18, 36008)))
			nox_script_readWriteZzz_541670(
				(*C.char)(memmap.PtrOff(0x973F18, 36008)),
				(*C.char)(memmap.PtrOff(0x973F18, 30760)),
				(*C.char)(memmap.PtrOff(0x973F18, 38056)),
			)
		} else {
			*memmap.PtrUint32(0x5D4594, 1599580) = 1
			C.nox_fs_move((*C.char)(memmap.PtrOff(0x973F18, 30760)), (*C.char)(memmap.PtrOff(0x973F18, 38056)))
		}
	}
	C.dword_5d4594_3835312++
	return 1
}

//export nox_xxx_tileAllocTileInCoordList_5040A0
func nox_xxx_tileAllocTileInCoordList_5040A0(a1 C.int, a2 C.int, a3 C.float) *C.uint32_t {
	v4 := (*C.nox_mapgen_tile_item_t)(C.calloc(1, C.sizeof_nox_mapgen_tile_item_t))
	if v4 == nil {
		return nil
	}
	v5 := (*C.nox_tile_t)(C.calloc(1, C.sizeof_nox_tile_t))
	v4.tile = v5
	if v5 == nil {
		C.free(unsafe.Pointer(v4))
		return nil
	}
	v4.prev = nil
	old := (*C.nox_mapgen_tile_item_t)(C.dword_5d4594_1599556)
	v4.next = old
	if old != nil {
		old.prev = v4
	}
	C.dword_5d4594_1599556 = unsafe.Pointer(v4)
	v6 := float64(a1) * 46.0
	*memmap.PtrUint32(0x5D4594, 1599560)++
	lob := uint8(math.Float32bits(float32(a3)))
	v4.field_12 = C.uint8_t(lob)
	v4.x = C.float(v6)
	v8 := float32(float64(a2) * 46.0)
	v4.y = C.float(v8)
	if lob == 1 {
		v4.x = C.float(v6 + 23.0)
	} else {
		v4.y = C.float(v8 + 23.0)
	}
	return (*C.uint32_t)(unsafe.Pointer(v4))
}

//export nox_xxx_tileInit_504150
func nox_xxx_tileInit_504150(a1 C.int, a2 C.int) C.int {
	if *memmap.PtrInt32(0x587000, 229704) == -1 {
		if C.nox_tile_def_cnt > 0 {
			v2 := 0
			s, freeS := alloc.CString("TransparentFloor")
			for i := 0; i < int(C.nox_tile_def_cnt); i++ {
				if C.strcmp(&C.nox_tile_defs_arr[i].name[0], (*C.char)(unsafe.Pointer(s))) == 0 {
					*memmap.PtrUint32(0x587000, 229704) = uint32(i)
					v2 = i
					break
				}
			}
			freeS()
			if v2 == -1 {
				return 0
			}
		}
	}
	v8, freeV8 := alloc.Make([]byte{}, 72)
	defer freeV8()
	C.memcpy(unsafe.Pointer(&v8[0]), unsafe.Pointer(C.sub_4D3C70()), 72)
	v5 := (*C.nox_mapgen_tile_item_t)(C.dword_5d4594_1599556)
	if v5 != nil {
		v9 := float32(float64(a1))
		v10 := float32(float64(a2))
		var a1a C.float2
		for v5 != nil {
			a1a.field_0 = C.float(v9 + float32(v5.x))
			a1a.field_4 = C.float(v10 + float32(v5.y))
			C.nox_xxx_tileCheckImage_51D540(C.int(v5.tile.image))
			C.nox_xxx_tileCheckImageVari_51D570(C.int(v5.tile.variation))
			C.nox_xxx_tile_51D5C0(1)
			if uint32(v5.tile.image) != *memmap.PtrUint32(0x587000, 229704) {
				C.sub_51D8F0(&a1a)
			}
			for i := v5.tile.next; i != nil; i = i.next {
				C.nox_xxx_tileCheckByte3_544070(C.int(i.field_8))
				C.nox_xxx_tileCheckByte4_5440A0(C.int(i.field_12))
				C.nox_xxx_tileCheckImage_51D540(C.int(i.image))
				C.nox_xxx_tileCheckImageVari_51D570(C.int(i.variation))
				C.nox_xxx_tileSubtile_544310(&a1a)
			}
			v5 = v5.next
		}
	}
	C.nox_xxx_tileInitdataClear_4D3C50(unsafe.Pointer(&v8[0]))
	return 1
}

//export sub_504330
func sub_504330(a1 C.int, a2 C.int) C.int {
	v2 := (*C.nox_dblLinkedList)(C.dword_5d4594_1599532)
	if v2 == nil {
		return 1
	}
	for v2 != nil {
		w := (*C.nox_wall_t)(v2.value)
		v3 := (int32(a1) + 23*int32(w.x)) / 23
		v6 := (int32(a2) + 23*int32(w.y)) / 23
		v7p := C.nox_server_getWallAtGrid_410580(C.int(v3), C.int(v6))
		if v7p != nil {
			v7 := (*[32]uint8)(unsafe.Pointer(v7p))
			v8 := uint8(w.dir)
			if C.dword_5d4594_3835368 != 0 {
				v7[0] = uint8(C.nox_xxx_wall_42A6C0(C.uchar(v7[0]), C.uchar(v8)))
			} else {
				v7[0] = v8
			}
		} else {
			v7p = C.nox_xxx_wallCreateAt_410250(C.int(v3), C.int(v6))
			if v7p == nil {
				return 0
			}
			*(*uint8)(unsafe.Pointer(v7p)) = uint8(w.dir)
		}
		v7 := (*[32]uint8)(unsafe.Pointer(v7p))
		v7[1] = uint8(w.tile)
		v7[2] = uint8(w.field_2)
		v7[7] = uint8(w.health)
		if (uint8(w.flags) & 0x80) != 0 {
			v7[4] |= 0x80
		}
		if int32(v7[2]) >= int32(C.nox_xxx_mapWallMaxVariation_410DD0(C.int(v7[1]), C.int(v7[0]), 0)) {
			v7[2] = 0
		}
		if (v7[4] & 4) != 0 {
			C.sub_4107A0(*(*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(v7p), 28)))
		}
		if (uint8(w.flags) & 4) != 0 {
			v7[4] |= 4
			v11 := w.data
			*(*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(v7p), 28)) = v11
			C.nox_xxx_wallSecretBlock_410760((*C.nox_wall_secret_t)(v11))
		}
		if (uint8(w.flags) & 8) != 0 {
			if (v7[4] & 8) == 0 {
				v12 := *(*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(v7p), 28))
				v7[4] |= 8
				C.nox_xxx_wallBreackableListAdd_410840(v12)
			}
		}
		if (uint8(w.flags) & 0x40) != 0 {
			v7[4] |= 0x40
		}
		v2 = (*C.nox_dblLinkedList)(v2.next)
	}
	return 1
}

//export sub_5044B0
func sub_5044B0(a1 C.int, a2 C.float, a3 C.float) *C.uint32_t {
	v4 := (*C.nox_dblLinkedList)(C.calloc(1, C.sizeof_nox_dblLinkedList))
	if v4 == nil {
		return nil
	}
	v5 := C.sub_579E70()
	v4.value = unsafe.Pointer(v5)
	if v5 == nil {
		C.free(unsafe.Pointer(v4))
		return nil
	}
	v4.prev = nil
	old := (*C.nox_dblLinkedList)(C.dword_5d4594_1599548)
	v4.next = unsafe.Pointer(old)
	if old != nil {
		old.prev = unsafe.Pointer(v4)
	}
	C.dword_5d4594_1599548 = unsafe.Pointer(v4)
	wp := (*C.nox_waypoint_t)(v4.value)
	wp.ind = C.uint32_t(a1)
	wp.pos.field_0 = a2
	wp.pos.field_4 = a3
	wp.prev = nil
	if v4.next != nil {
		nxtWp := (*C.nox_waypoint_t)((*C.nox_dblLinkedList)(v4.next).value)
		wp.next = nxtWp
		nxtWp.prev = wp
	} else {
		wp.next = nil
	}
	return (*C.uint32_t)(unsafe.Pointer(v4))
}

//export sub_504560
func sub_504560(a1 C.int, a2 C.int) C.int {
	v2 := (*C.nox_dblLinkedList)(C.dword_5d4594_1599548)
	if v2 != nil {
		v4 := float32(float64(a1))
		v5 := float32(float64(a2))
		for v2 != nil {
			wp := (*C.nox_waypoint_t)(v2.value)
			wp.pos.field_0 = C.float(v4 + float32(wp.pos.field_0))
			wp.pos.field_4 = C.float(v5 + float32(wp.pos.field_4))
			C.sub_579E90(wp)
			v2 = (*C.nox_dblLinkedList)(v2.next)
		}
	}
	return 1
}

//export sub_504980
func sub_504980() C.int {
	if ((C.dword_5d4594_1599480 == C.dword_5d4594_3835396 && int32(C.dword_5d4594_1599480) != -1 && C.dword_5d4594_1599476 != 1) ||
		nox_xxx_mapgenSaveMap_503830(C.int(C.dword_5d4594_3835396)) != 0) &&
		C.dword_5d4594_1599540 != nil {
		return C.int(*(*uint32)(C.dword_5d4594_1599540))
	}
	return 0
}

//export nox_server_mapRWMapIntro_505080
func nox_server_mapRWMapIntro_505080() C.int {
	var v0 *C.FILE
	var v18 C.int = 1
	var v17 C.size_t = 0
	var v16 C.char
	v19, freeV19 := alloc.Make([]C.char{}, 1024)
	defer freeV19()

	v1 := bool(C.nox_common_gameFlags_check_40A5C0(0x200000))
	C.sub_505060()
	v2 := C.nox_fs_root()
	v3 := *memmap.PtrUint16(0x587000, 229832)
	C.strcpy(&v19[0], v2)
	v4 := *memmap.PtrUint8(0x587000, 229834)
	n1 := C.strlen(&v19[0])
	v5 := unsafe.Pointer(&v19[n1])
	*(*uint32)(v5) = *memmap.PtrUint32(0x587000, 229828)
	*(*uint16)(unsafe.Add(v5, 4)) = v3
	*(*uint8)(unsafe.Add(v5, 6)) = v4
	C.strcat(&v19[0], C.nox_xxx_mapGetMapName_409B40())
	n2 := C.strlen(&v19[0])
	*(*uint16)(unsafe.Pointer(&v19[n2])) = *memmap.PtrUint16(0x587000, 229836)
	C.strcat(&v19[0], C.nox_xxx_mapGetMapName_409B40())
	n3 := C.strlen(&v19[0])
	v6 := unsafe.Pointer(&v19[n3])
	v7 := *memmap.PtrUint8(0x587000, 229844)
	v8 := int16(v18)
	*(*uint32)(v6) = *memmap.PtrUint32(0x587000, 229840)
	*(*uint8)(unsafe.Add(v6, 4)) = v7
	C.g319_fread((*C.uchar)(unsafe.Pointer(&v18)), 2)
	if v8 > int16(v18) {
		return 0
	}
	if C.nox_crypt_IsReadOnly() != 0 {
		if C.nox_crypt_IsReadOnly() != 1 {
			return 0
		}
		C.g319_fread((*C.uchar)(unsafe.Pointer(&v17)), 4)
		if int32(v17) <= 0 {
			return 1
		}
		if bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
			C.nox_xxx_cryptSeekCur_40E0A0(C.int(v17))
			return 1
		}
		var v14 uintptr
		if v1 {
			v0 = C.nox_fs_create(&v19[0])
			if v0 == nil {
				return 0
			}
		} else {
			v13 := C.calloc(1, v17)
			C.dword_5d4594_1599616 = C.uint32_t(uintptr(v13))
			if v13 == nil {
				return 0
			}
			v14 = uintptr(v13)
		}
		for i := int32(0); i < int32(v17); i++ {
			C.g319_fread((*C.uchar)(unsafe.Pointer(&v16)), 1)
			if v1 {
				C.nox_fs_fwrite(v0, unsafe.Pointer(&v16), 1)
			} else {
				*(*uint8)(unsafe.Pointer(v14)) = uint8(v16)
				v14++
			}
		}
		if v0 != nil {
			C.nox_fs_close(v0)
		}
		return 1
	}
	if v1 {
		if v11 := C.nox_fs_open(&v19[0]); v11 != nil {
			v17 = C.size_t(C.nox_fs_fsize(v11))
			C.g319_fread((*C.uchar)(unsafe.Pointer(&v17)), 4)
			for v9 := int32(0); v9 < int32(v17); v9++ {
				C.nox_fs_fread(v11, unsafe.Pointer(&v16), 1)
				C.g319_fread((*C.uchar)(unsafe.Pointer(&v16)), 1)
			}
			C.nox_fs_close(v11)
			return 1
		}
	}
	v17 = 0
	C.g319_fread((*C.uchar)(unsafe.Pointer(&v17)), 4)
	return 1
}

//export nox_server_mapRWGroupData_505C30
func nox_server_mapRWGroupData_505C30() C.int {
	var v15 C.int = 3
	v0 := C.nox_xxx_wallGet_426A30()
	C.g319_fread((*C.uchar)(unsafe.Pointer(&v15)), 2)
	if int16(v15) > 3 {
		return 0
	}
	var v12, v16, v17, v18 C.int
	v19, freeV19 := alloc.Make([]C.uint32_t{}, 2)
	defer freeV19()
	v23, freeV23 := alloc.Make([]C.char{}, 76)
	defer freeV23()
	v24, freeV24 := alloc.Make([]C.char{}, 76)
	defer freeV24()
	v25, freeV25 := alloc.Make([]C.char{}, 76)
	defer freeV25()
	v26, freeV26 := alloc.Make([]C.char{}, 76)
	defer freeV26()
	colon, freeColon := alloc.CString(":")
	defer freeColon()

	if C.nox_crypt_IsReadOnly() != 0 {
		var v13 C.int
		C.g319_fread((*C.uchar)(unsafe.Pointer(&v13)), 4)
		if int32(v13) <= 0 {
			return 1
		}
		for v2 := int32(0); v2 < int32(v13); v2++ {
			v17 = 0
			C.g319_fread((*C.uchar)(unsafe.Pointer(&v17)), 1)
			C.g319_fread((*C.uchar)(unsafe.Pointer(&v23[0])), C.size_t(uint8(v17)))
			v23[uint8(v17)] = 0
			v8 := uint16(v15) == 2
			if int16(v15) < 2 {
				if C.strlen(C.nox_server_currentMapGetFilename_409B30())+1+C.strlen(&v23[0]) >= 0x35 {
					return 0
				}
				v9 := C.nox_server_currentMapGetFilename_409B30()
				g319_sprintf_map(&v25[0], v9, &v23[0])
				C.strcpy(&v23[0], &v25[0])
				v8 = uint16(v15) == 2
			}
			if v8 {
				C.strcpy(&v24[0], C.nox_server_currentMapGetFilename_409B30())
				n := C.strlen(&v24[0])
				*(*uint16)(unsafe.Pointer(&v24[n])) = *memmap.PtrUint16(0x587000, 229976)
				C.strcpy(&v26[0], &v23[0])
				C.strtok(&v26[0], (*C.char)(unsafe.Pointer(colon)))
				v10 := C.strtok(nil, (*C.char)(unsafe.Pointer(colon)))
				if C.strlen(C.nox_server_currentMapGetFilename_409B30())+1+C.strlen(v10) >= 0x35 {
					return 0
				}
				C.strcat(&v24[0], v10)
				C.strcpy(&v23[0], &v24[0])
			}
			C.g319_fread((*C.uchar)(unsafe.Pointer(&v18)), 1)
			C.g319_fread((*C.uchar)(unsafe.Pointer(&v16)), 4)
			if (uint8(v0) & 4) == 0 {
				if bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
					C.sub_504600(&v23[0], C.uint(v16), C.uchar(v18))
				} else if bool(C.nox_common_gameFlags_check_40A5C0(2097153)) {
					C.nox_server_mapLoadAddGroup_57C0C0(&v23[0], C.uint(v16), C.uchar(v18))
				}
			}
			C.g319_fread((*C.uchar)(unsafe.Pointer(&v12)), 4)
			for v11 := int32(0); v11 < int32(v12); v11++ {
				t := uint8(v18)
				if t == 0 || t == 1 || t == 3 {
					C.g319_fread((*C.uchar)(unsafe.Pointer(&v19[0])), 4)
				} else if t == 2 {
					C.g319_fread((*C.uchar)(unsafe.Pointer(&v19[0])), 4)
					C.g319_fread((*C.uchar)(unsafe.Pointer(&v19[1])), 4)
				} else {
					return 0
				}
				if (uint8(v0) & 4) == 0 {
					if bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
						C.sub_5046A0(&v19[0], C.uint(v16))
					} else {
						sub_57C130((*uint32)(unsafe.Pointer(&v19[0])), uint32(v16))
					}
				}
			}
		}
		return 1
	}
	var v13 C.int
	for i := C.int(uintptr(unsafe.Pointer(C.nox_server_getFirstMapGroup_57C080()))); i != 0; i = C.nox_server_getNextMapGroup_57C090(i) {
		v13++
	}
	C.g319_fread((*C.uchar)(unsafe.Pointer(&v13)), 4)
	for v4p := C.int(uintptr(unsafe.Pointer(C.nox_server_getFirstMapGroup_57C080()))); v4p != 0; v4p = C.nox_server_getNextMapGroup_57C090(v4p) {
		v4 := uintptr(uint32(v4p))
		v17 = (v17 &^ 0xFF) | C.int(uint8(C.strlen((*C.char)(unsafe.Pointer(v4+8)))+1))
		C.g319_fread((*C.uchar)(unsafe.Pointer(&v17)), 1)
		C.g319_fread((*C.uchar)(unsafe.Pointer(v4+8)), C.size_t(uint8(v17)))
		C.g319_fread((*C.uchar)(unsafe.Pointer(v4)), 1)
		C.g319_fread((*C.uchar)(unsafe.Pointer(v4+4)), 4)
		v12 = 0
		for j := uintptr(*(*uint32)(unsafe.Pointer(v4 + 84))); j != 0; j = uintptr(*(*uint32)(unsafe.Pointer(j + 8))) {
			v12++
		}
		C.g319_fread((*C.uchar)(unsafe.Pointer(&v12)), 4)
		for v6 := uintptr(*(*uint32)(unsafe.Pointer(v4 + 84))); v6 != 0; v6 = uintptr(*(*uint32)(unsafe.Pointer(v6 + 8))) {
			v7 := *(*uint8)(unsafe.Pointer(v4))
			if v7 == 0 || v7 == 1 || v7 == 3 {
				C.g319_fread((*C.uchar)(unsafe.Pointer(v6)), 4)
			} else if v7 == 2 {
				C.g319_fread((*C.uchar)(unsafe.Pointer(v6)), 4)
				C.g319_fread((*C.uchar)(unsafe.Pointer(v6+4)), 4)
			} else {
				return 0
			}
		}
	}
	return 1
}

//export nox_server_mapRWWaypoints_506260
func nox_server_mapRWWaypoints_506260(a1 *C.uint32_t) C.int {
	var v18 C.int = 4
	C.g319_fread((*C.uchar)(unsafe.Pointer(&v18)), 2)
	if int16(v18) > 4 {
		return 0
	}
	var v19, v20, v25, v27 C.int
	var v21 C.uint
	var v22, v23 C.float
	var v26 C.int2
	var v30 C.int4
	v31, freeV31 := alloc.Make([]C.char{}, 76)
	defer freeV31()

	if C.nox_crypt_IsReadOnly() != 0 {
		C.g319_fread((*C.uchar)(unsafe.Pointer(&v19)), 4)
		for v24 := int32(0); v24 < int32(v19); v24++ {
			C.g319_fread((*C.uchar)(unsafe.Pointer(&v25)), 4)
			if int16(v18) < 4 {
				C.g319_fread((*C.uchar)(unsafe.Pointer(&v21)), 4)
				v22 = C.float(float64(v21))
				C.g319_fread((*C.uchar)(unsafe.Pointer(&v21)), 4)
				v23 = C.float(float64(v21))
			} else {
				C.g319_fread((*C.uchar)(unsafe.Pointer(&v22)), 4)
				C.g319_fread((*C.uchar)(unsafe.Pointer(&v23)), 4)
			}
			if int16(v18) >= 3 {
				C.g319_fread((*C.uchar)(unsafe.Pointer(&v20)), 1)
				if uint8(v20) != 0 {
					C.g319_fread((*C.uchar)(unsafe.Pointer(&v31[0])), C.size_t(uint8(v20)))
					v31[uint8(v20)] = 0
				} else {
					v31[0] = C.char(*memmap.PtrUint8(0x5D4594, 1599648))
				}
			}
			if a1 != nil {
				v7 := C.nox_xxx_mapGetWallSize_426A70()
				C.sub_428170(unsafe.Pointer(a1), &v30)
				v22 = C.float(float64(v22) - float64(int32(23**(*uint32)(unsafe.Pointer(v7)))) + float64(v30.field_0) - 11.0)
				v23 = C.float(float64(v23) - float64(int32(23**(*uint32)(unsafe.Add(unsafe.Pointer(v7), 4)))) + float64(v30.field_4) - 11.0)
			}
			var v9 unsafe.Pointer
			if bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
				v8 := sub_5044B0(v25, v22, v23)
				v9 = *(*unsafe.Pointer)(unsafe.Pointer(v8))
			} else {
				v9 = unsafe.Pointer(C.nox_xxx_waypointNewNotMap_579970(v25, v22, v23))
			}
			if v9 == nil {
				return 0
			}
			if int16(v18) >= 3 {
				C.strcpy((*C.char)(unsafe.Add(v9, 16)), &v31[0])
			}
			C.g319_fread((*C.uchar)(unsafe.Add(v9, 480)), 4)
			v10 := (*uint8)(unsafe.Add(v9, 476))
			if int16(v18) < 4 {
				C.g319_fread((*C.uchar)(unsafe.Pointer(&v21)), 4)
				*v10 = uint8(v21)
			} else {
				C.g319_fread((*C.uchar)(unsafe.Pointer(v10)), 1)
			}
			cnt := int(*v10)
			if int16(v18) >= 2 {
				for v14 := 0; v14 < cnt; v14++ {
					C.g319_fread((*C.uchar)(unsafe.Add(v9, 348+4*v14)), 4)
					C.g319_fread((*C.uchar)(unsafe.Add(v9, 96+8*v14)), 1)
				}
			} else {
				for v11 := 0; v11 < cnt; v11++ {
					C.g319_fread((*C.uchar)(unsafe.Add(v9, 348+4*v11)), 4)
					*(*uint8)(unsafe.Add(v9, 96+8*v11)) = 2
				}
			}
		}
		return 1
	}
	v19 = 0
	for v2p := C.int(uintptr(unsafe.Pointer(C.nox_xxx_waypointGetList_579860()))); v2p != 0; v2p = C.nox_xxx_waypointNext_579870(v2p) {
		v2 := (*[4]C.float)(unsafe.Pointer(uintptr(uint32(v2p))))
		if a1 == nil {
			v19++
		} else {
			v26.field_0 = C.int(int64(v2[2]))
			v26.field_4 = C.int(int64(v2[3]))
			if C.nox_xxx_wallMath_427F30(&v26, (*C.int)(unsafe.Pointer(a1))) != 0 {
				v19++
			}
		}
	}
	C.g319_fread((*C.uchar)(unsafe.Pointer(&v19)), 4)
	for v4p := C.int(uintptr(unsafe.Pointer(C.nox_xxx_waypointGetList_579860()))); v4p != 0; v4p = C.nox_xxx_waypointNext_579870(v4p) {
		v4 := unsafe.Pointer(uintptr(uint32(v4p)))
		include := a1 == nil
		if !include {
			v26.field_0 = C.int(int64(*(*C.float)(unsafe.Add(v4, 8))))
			v26.field_4 = C.int(int64(*(*C.float)(unsafe.Add(v4, 12))))
			include = C.nox_xxx_wallMath_427F30(&v26, (*C.int)(unsafe.Pointer(a1))) != 0
		}
		if include {
			C.g319_fread((*C.uchar)(v4), 4)
			C.g319_fread((*C.uchar)(unsafe.Add(v4, 8)), 4)
			C.g319_fread((*C.uchar)(unsafe.Add(v4, 12)), 4)
			v20 = (v20 &^ 0xFF) | C.int(uint8(C.strlen((*C.char)(unsafe.Add(v4, 16)))))
			C.g319_fread((*C.uchar)(unsafe.Pointer(&v20)), 1)
			C.g319_fread((*C.uchar)(unsafe.Add(v4, 16)), C.size_t(uint8(v20)))
			v27 = C.int(*(*uint32)(unsafe.Add(v4, 480)) & 1)
			C.g319_fread((*C.uchar)(unsafe.Pointer(&v27)), 4)
			C.g319_fread((*C.uchar)(unsafe.Add(v4, 476)), 1)
			cnt := int(*(*uint8)(unsafe.Add(v4, 476)))
			for v5 := 0; v5 < cnt; v5++ {
				v6 := unsafe.Add(v4, 96+8*v5)
				C.g319_fread(*(**C.uchar)(unsafe.Add(v6, -4)), 4)
				C.g319_fread((*C.uchar)(v6), 1)
			}
		}
	}
	return 1
}

//export sub_506870
func sub_506870(a1 C.int, a2 C.int, a3 *C.wchar2_t) C.char {
	result := C.char(a2)
	if a2 != 0 && (*(*uint8)(unsafe.Pointer(uintptr(uint32(a2)) + 8))&4) != 0 {
		switch a1 {
		case 0:
			return sub_5068E0(0, a2, a3)
		case 1:
			return sub_5068E0(1, a2, a3)
		case 2:
			return C.char(uintptr(unsafe.Pointer(C.sub_506B00(2, a2))))
		case 3:
			return C.char(uintptr(unsafe.Pointer(C.sub_506B80(3, a2, a3))))
		}
	}
	return result
}

//export sub_5068E0
func sub_5068E0(a1 C.int, a2 C.int, a3 *C.wchar2_t) C.char {
	v3 := C.int(*memmap.PtrUint8(0x587000, 229980))
	cnt := *memmap.PtrUint32(0x587000, 229980)
	if cnt > 0x20 || cnt == 0 || a3 == nil || a2 == 0 {
		return C.char(v3)
	}
	p2 := uintptr(uint32(a2))
	pl := *(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p2 + 748))) + 276))) + 2064))
	v4 := uint32(1) << uint(pl)
	v5p := C.nox_common_playerInfoGetFirst_416EA0()
	if v5p == nil {
		return 0
	}
	for {
		v5 := uintptr(unsafe.Pointer(v5p))
		if *(*uint32)(unsafe.Pointer(v5 + 2092)) == 1 {
			v3 = C.nox_wcscmp((*C.wchar2_t)(unsafe.Pointer(v5+4704)), a3)
			if v3 == 0 {
				break
			}
		}
		v5p = C.nox_common_playerInfoGetNext_416EE0(v5p)
		if v5p == nil {
			return 0
		}
	}
	v5 := uintptr(unsafe.Pointer(v5p))
	if *(*uint8)(unsafe.Pointer(v5 + 2064)) == 31 {
		return C.char(v3)
	}
	v6 := *(*uint32)(unsafe.Pointer(v5 + 2056))
	if v6 == 0 || uint32(a2) == v6 {
		return C.char(v3)
	}
	if !bool(C.nox_xxx_CheckGameplayFlags_417DA0(4)) || func() bool {
		v3 = C.nox_xxx_servCompareTeams_419150(C.int(p2+48), C.int(v6+48))
		return v3 != 0
	}() {
		v7 := (*C.nox_vote_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1599656)))
		for v7 != nil && (v7.kind != C.uint32_t(a1) || uint32(v7.target) != v6) {
			v7 = v7.next
		}
		if v7 == nil {
			v7 = C.sub_506A20(a1, a2)
			if v7 == nil {
				return 0
			}
			v7.target = C.uint32_t(v6)
			if bool(C.nox_xxx_CheckGameplayFlags_417DA0(4)) {
				v7.field_20 = 1
			}
		}
		v3 = C.int(v7.players)
		if (v4 & uint32(v3)) == 0 {
			nc := uint8(v7.count) + 1
			v7.players |= C.uint32_t(v4)
			v7.count = C.uint8_t(nc)
			v3 = C.int(nc)
		}
	}
	return C.char(v3)
}

//export sub_506F80
func sub_506F80(a1 *C.nox_vote_t) {
	v1 := uintptr(a1.target)
	if (*(*uint8)(unsafe.Pointer(v1 + 16)) & 0x20) != 0 {
		C.sub_5067B0(a1)
		return
	}
	a1.team = C.uint32_t(v1 + 48)
	if C.sub_507000(a1) == 1 {
		v3 := uintptr(*(*uint32)(unsafe.Pointer(v1 + 748)))
		pi := uintptr(*(*uint32)(unsafe.Pointer(v3 + 276)))
		C.nox_xxx_playerCallDisconnect_4DEAB0(C.int(*(*uint8)(unsafe.Pointer(pi + 2064))), 4)
		C.sub_416770(15, (*C.wchar2_t)(unsafe.Pointer(pi+4704)), (*C.char)(unsafe.Pointer(pi+2112)))
		C.sub_5067B0(a1)
	}
}

//export sub_507090
func sub_507090(a1 *C.nox_vote_t) {
	C.nox_xxx_player_4E3CE0()
	if uint32(a1.count) >= uint32(C.nox_xxx_player_4E3CE0()) {
		for ip := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); ip != nil; ip = C.nox_xxx_getNextPlayerUnit_4DA7F0(ip) {
			i := uintptr(unsafe.Pointer(ip))
			v3 := uintptr(*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(i + 748))) + 276)))
			if *(*uint32)(unsafe.Pointer(v3 + 4792)) == 1 {
				C.nox_xxx_playerRespawn_4F7EF0((*C.nox_object_t)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v3 + 2056))))))
			}
		}
		C.nox_game_setQuestStage_4E3CD0(0)
		v4 := C.nox_xxx_getQuestMapFile_4D0F60()
		C.nox_xxx_mapLoad_4D2450(v4)
		C.sub_5067B0(a1)
	}
}

//export sub_507100
func sub_507100(a1 *C.nox_vote_t) {
	v1 := uintptr(a1.target)
	if v1 == 0 || (*(*uint8)(unsafe.Pointer(v1+16))&0x20) != 0 {
		C.sub_5067B0(a1)
		return
	}
	v2 := uintptr(*(*uint32)(unsafe.Pointer(v1 + 748)))
	pi := uintptr(*(*uint32)(unsafe.Pointer(v2 + 276)))
	if *(*uint32)(unsafe.Pointer(pi + 4792)) == 0 {
		C.sub_5067B0(a1)
		return
	}
	if uint32(a1.count) < uint32(a1.needed) {
		v3 := uint32(C.nox_xxx_player_4E3CE0())
		if v3 <= 1 {
			C.sub_5067B0(a1)
			return
		}
		if !(uint32(a1.count) >= v3-1 && uint32(a1.count) >= 2) {
			return
		}
	}
	C.sub_4DCFB0((*C.nox_object_t)(unsafe.Pointer(v1)))
	C.sub_416770(15, (*C.wchar2_t)(unsafe.Pointer(pi+4704)), (*C.char)(unsafe.Pointer(pi+2112)))
	C.sub_5067B0(a1)
}

//export sub_509120
func sub_509120(a1 *C.uint32_t, a2 C.int, a3 *C.char) {
	a1u := (*[200]uint32)(unsafe.Pointer(a1))
	v3 := uintptr(a1u[189])
	if v3 == 0 {
		return
	}
	useStr := func() bool {
		return bool(C.nox_common_gameFlags_check_40A5C0(6291456))
	}
	if a2 == 14 {
		if useStr() {
			C.strcpy((*C.char)(unsafe.Pointer(v3)), a3)
		} else {
			a1u[192] = uint32(C.nox_script_indexByEvent(a3))
		}
		return
	}
	v4 := a1u[2]
	if (v4 & 0x200) != 0 {
		v5 := (*[16]uint32)(unsafe.Pointer(uintptr(a1u[187])))
		switch a2 {
		case 0:
			if useStr() {
				C.strcpy((*C.char)(unsafe.Pointer(v3+512)), a3)
			} else {
				v5[4] = uint32(C.nox_script_indexByEvent(a3))
			}
		case 1:
			if useStr() {
				C.strcpy((*C.char)(unsafe.Pointer(v3+256)), a3)
			} else {
				v5[6] = uint32(C.nox_script_indexByEvent(a3))
			}
		case 2:
			if useStr() {
				C.strcpy((*C.char)(unsafe.Pointer(v3+384)), a3)
			} else {
				v5[8] = uint32(C.nox_script_indexByEvent(a3))
			}
		}
		return
	}
	if (v4 & 2) != 0 {
		v7 := (*[330]uint32)(unsafe.Pointer(uintptr(a1u[187])))
		var strOff uintptr
		var idx int
		switch a2 {
		case 3:
			strOff, idx = 640, 309
		case 4:
			strOff, idx = 768, 307
		case 5:
			strOff, idx = 896, 317
		case 6:
			strOff, idx = 1024, 311
		case 7:
			strOff, idx = 1152, 313
		case 8:
			strOff, idx = 1280, 315
		case 9:
			strOff, idx = 1408, 319
		case 10:
			strOff, idx = 1536, 321
		case 11:
			strOff, idx = 1664, 323
		case 13:
			strOff, idx = 1792, 325
		default:
			return
		}
		if useStr() {
			C.strcpy((*C.char)(unsafe.Pointer(v3+strOff)), a3)
		} else {
			v7[idx] = uint32(C.nox_script_indexByEvent(a3))
		}
		return
	}
	if (v4 & 0x800) != 0 {
		if a2 != 12 {
			return
		}
		if useStr() {
			C.strcpy((*C.char)(unsafe.Pointer(v3+128)), a3)
		} else {
			*(*uint32)(unsafe.Pointer(uintptr(a1u[175]) + 4)) = uint32(C.nox_script_indexByEvent(a3))
		}
		return
	}
	if (v4 & 0x20000) != 0 {
		v9 := (*[24]uint32)(unsafe.Pointer(uintptr(a1u[187])))
		var strOff uintptr
		var idx int
		switch a2 {
		case 15:
			strOff, idx = 1920, 13
		case 16:
			strOff, idx = 2048, 15
		case 17:
			strOff, idx = 2304, 17
		case 18:
			strOff, idx = 2176, 19
		default:
			return
		}
		if useStr() {
			C.strcpy((*C.char)(unsafe.Pointer(v3+strOff)), a3)
		} else {
			v9[idx] = uint32(C.nox_script_indexByEvent(a3))
		}
	}
}

//export sub_5096F0
func sub_5096F0() C.int {
	result := C.sub_40A1A0()
	if result == 0 {
		return result
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		v1 := C.sub_4E8E50()
		C.nox_xxx_mapLoad_4D2450((*C.char)(unsafe.Pointer(v1)))
		s, freeS := alloc.CString("chklimit.c:AutoExitToNextMap")
		C.nox_xxx_netPrintLineToAll_4DA390((*C.char)(unsafe.Pointer(s)))
		freeS()
		for v2p := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); v2p != nil; v2p = C.nox_xxx_getNextPlayerUnit_4DA7F0(v2p) {
			v2 := uintptr(unsafe.Pointer(v2p))
			v3 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 748)))
			if *(*uint32)(unsafe.Pointer(v3+312)) == 0 && *(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v3+276)))+4792)) == 1 {
				C.sub_4D60E0(C.int(uintptr(unsafe.Pointer(v2p))))
			}
		}
		return C.sub_40A1F0(0)
	}
	if C.sub_40A300() == 0 {
		if bool(C.nox_common_gameFlags_check_40A5C0(96)) {
			C.sub_5099B0()
			return C.sub_40A1F0(0)
		}
		if bool(C.nox_common_gameFlags_check_40A5C0(272)) {
			C.sub_5098A0()
			return C.sub_40A1F0(0)
		}
		if bool(C.nox_common_gameFlags_check_40A5C0(1024)) {
			C.sub_5095E0()
		}
		return C.sub_40A1F0(0)
	}
	C.nox_xxx_setGameFlags_40A4D0(0x4000000)
	v6, freeV6 := alloc.Make([]byte{}, 5)
	defer freeV6()
	v6[0] = byte(256 - 102)
	for v4p := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); v4p != nil; v4p = C.nox_xxx_getNextPlayerUnit_4DA7F0(v4p) {
		v4 := uintptr(unsafe.Pointer(v4p))
		v5 := uintptr(*(*uint32)(unsafe.Pointer(v4 + 748)))
		if v5 != 0 {
			pi := uintptr(*(*uint32)(unsafe.Pointer(v5 + 276)))
			*(*uint16)(unsafe.Pointer(&v6[1])) = uint16(int64(*(*float32)(unsafe.Pointer(pi + 3632))))
			*(*uint16)(unsafe.Pointer(&v6[3])) = uint16(int64(*(*float32)(unsafe.Pointer(pi + 3636))))
			C.nox_netlist_addToMsgListCli_40EBC0(C.int(*(*uint8)(unsafe.Pointer(pi + 2064))), 1, (*C.uchar)(unsafe.Pointer(&v6[0])), 5)
		}
		C.nox_xxx_aud_501960(582, v4p, 2, C.int(*(*uint32)(unsafe.Pointer(v4 + 36))))
	}
	return C.sub_40A1F0(0)
}

func g319_sprintf_map(dst *C.char, a *C.char, b *C.char) {
	noxSprintfG(unsafe.Pointer(dst), "%s.map:%s", a, b)
}
