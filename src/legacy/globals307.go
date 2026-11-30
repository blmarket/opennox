package legacy

/*
#include <math.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME5_2.h"
#include "common__system__team.h"
#include "server__ability__ability.h"
#include "server__magic__plyrgide.h"
#include "server__magic__plyrspel.h"
#include "server__system__server.h"
#include "client__gui__guiinv.h"
#include "client__gui__guijourn.h"
#include "client__gui__servopts__guiserv.h"
#include "client__gui__servopts__playrlst.h"
#include "common__binfile.h"
#include "common__crypt.h"
#include "common__log.h"
#include "client__gui__guibook.h"
#include "client__video__draw_common.h"
#include "common/fs/nox_fs.h"
#include "common__magic__speltree.h"
#include "server__script__builtin.h"
#include "server__script__script.h"

extern uint32_t dword_5d4594_739392;
extern uint32_t dword_5d4594_600116;
extern uint32_t dword_5d4594_608316;
extern obj_5D4594_2650668_t** ptr_5D4594_2650668;
extern int ptr_5D4594_2650668_cap;

static void g307_fread(void* buf, unsigned int sz) {
	nox_xxx_fileReadWrite_426AC0_file3_fread(buf, sz);
}
*/
import "C"
import (
	"math"
	"math/bits"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func g307TileRow(x int) uintptr {
	base := uintptr(unsafe.Pointer(C.ptr_5D4594_2650668))
	return uintptr(*(*uint32)(unsafe.Pointer(base + uintptr(x)*4)))
}

func g307TileCell(x, y int) uintptr {
	return g307TileRow(x) + uintptr(y)*44
}

//export nox_server_mapRWFloorMap_422230
func nox_server_mapRWFloorMap_422230(a1 C.int) C.int {
	var v62 uint32 = 4
	C.g307_fread(unsafe.Pointer(&v62), 2)
	if int16(v62) > 4 {
		return 0
	}
	if int16(v62) <= 3 {
		return nox_xxx_tile_422C10(C.int(v62), a1)
	}
	var v60, v61, v66, v67 int32
	var v63, v64 int32
	var v70 C.int4
	if C.nox_crypt_IsReadOnly() != 0 {
		C.g307_fread(unsafe.Pointer(&v60), 4)
		C.g307_fread(unsafe.Pointer(&v61), 4)
		C.g307_fread(unsafe.Pointer(&v66), 4)
		C.g307_fread(unsafe.Pointer(&v67), 4)
		if a1 != 0 {
			C.sub_428170(unsafe.Pointer(uintptr(uint32(a1))), &v70)
			v41 := int32(v70.field_0)/23 - v60
			v42 := int32(v70.field_4)/23 - v61
			a1Off := v42
			v61 = int32(v70.field_4) / 23
			v60 = int32(v70.field_0) / 23
			var v59 uint32
			C.g307_fread(unsafe.Pointer(&v59), 2)
			for uint16(v59) != 0xFFFF {
				v43 := uint16(v59)
				v50 := v41 + int32(v43>>8)
				v51 := v42 + int32(uint8(v43))
				var v54 unsafe.Pointer
				if ((uint8(v42) + uint8(v43)) & 1) != 0 {
					v56 := (23*v50 - 23) / 46
					v58 := (23*v51 + 23) / 46
					if bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
						p := C.nox_xxx_tileAllocTileInCoordList_5040A0(C.int(v56), C.int(v58), C.float(math.Float32frombits(1)))
						v54 = unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p))))
					} else {
						cell := g307TileCell(int(v56), int(v58))
						*(*uint8)(unsafe.Pointer(cell)) |= 0x1
						v54 = unsafe.Pointer(cell + 4)
					}
				} else {
					v52 := 23 * v50 / 46
					v53 := 23 * v51 / 46
					if bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
						p := C.nox_xxx_tileAllocTileInCoordList_5040A0(C.int(v52), C.int(v53), C.float(math.Float32frombits(2)))
						v54 = unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p))))
					} else {
						cell := g307TileCell(int(v52), int(v53))
						*(*uint8)(unsafe.Pointer(cell)) |= 0x2
						v54 = unsafe.Pointer(cell + 24)
					}
				}
				C.nox_xxx_tileReadOne_422A40(C.int(v62), (*C.uint8_t)(v54))
				C.g307_fread(unsafe.Pointer(&v59), 2)
				v42 = a1Off
			}
			return 1
		}
		capN := int(C.ptr_5D4594_2650668_cap)
		for i := 0; i < capN; i++ {
			for j := 0; j < capN; j++ {
				*(*uint8)(unsafe.Pointer(g307TileCell(j, i))) = 0
			}
		}
		var v59 uint32
		C.g307_fread(unsafe.Pointer(&v59), 2)
		for uint16(v59) != 0xFFFF {
			k := uint16(v59)
			v48 := int((k >> 8) & 0x7F)
			v49 := int(k & 0x7F)
			if (k & 0x8000) != 0 {
				cell := g307TileCell(v48, v49)
				*(*uint8)(unsafe.Pointer(cell)) |= 0x1
				C.nox_xxx_tileReadOne_422A40(C.int(v62), (*C.uint8_t)(unsafe.Pointer(cell+4)))
			}
			if (k & 0x80) != 0 {
				cell := g307TileCell(v48, v49)
				*(*uint8)(unsafe.Pointer(cell)) |= 0x2
				C.nox_xxx_tileReadOne_422A40(C.int(v62), (*C.uint8_t)(unsafe.Pointer(cell+24)))
			}
			C.g307_fread(unsafe.Pointer(&v59), 2)
		}
		return 1
	}

	var v18 int32
	if a1 != 0 {
		C.sub_428170(unsafe.Pointer(uintptr(uint32(a1))), &v70)
		v60 = int32(v70.field_0) / 23
		v18 = int32(v70.field_8) / 23
		v64 = v18
		v63 = int32(v70.field_C) / 23
		v61 = int32(v70.field_4) / 23
		v66 = v18 - v60 + 1
		v67 = v63 - v61 + 1
	} else {
		capN := int(C.ptr_5D4594_2650668_cap)
		found := false
		for y := 0; y < capN && !found; y++ {
			for x := 0; x < capN; x++ {
				if *(*uint8)(unsafe.Pointer(g307TileCell(x, y))) != 0 {
					v61 = int32(y)
					found = true
					break
				}
			}
		}
		if !found {
			return 1
		}
		found = false
		for y := 127; y >= 0 && !found; y-- {
			for x := 0; x < capN; x++ {
				if *(*uint8)(unsafe.Pointer(g307TileCell(x, y))) != 0 {
					v63 = int32(y)
					found = true
					break
				}
			}
		}
		found = false
		for x := 0; x < capN && !found; x++ {
			for y := 0; y < capN; y++ {
				if *(*uint8)(unsafe.Pointer(g307TileCell(x, y))) != 0 {
					v60 = int32(x)
					found = true
					break
				}
			}
		}
		v18 = v64
		found = false
		for x := capN - 1; x >= 0 && !found; x-- {
			for y := 0; y < capN; y++ {
				if *(*uint8)(unsafe.Pointer(g307TileCell(x, y))) != 0 {
					v18 = int32(x)
					found = true
					break
				}
			}
		}
		v64 = v18
		v66 = v18 - v60 + 1
		v67 = v63 - v61 + 1
	}
	C.g307_fread(unsafe.Pointer(&v60), 4)
	C.g307_fread(unsafe.Pointer(&v61), 4)
	C.g307_fread(unsafe.Pointer(&v66), 4)
	C.g307_fread(unsafe.Pointer(&v67), 4)
	if a1 != 0 {
		var v69 C.int2
		for v33 := v61; v33 <= v63; v33++ {
			v36 := 23*v60 + 11
			for v65 := v60; v65 <= v64; v65++ {
				if ((uint8(v33) + uint8(v65)) & 1) == 0 {
					var v38 uintptr
					if (v33 & 1) != 0 {
						cell := g307TileCell(int((v36-34)/46), int(23*(v33+1)/46))
						if (*(*uint8)(unsafe.Pointer(cell)) & 1) != 0 {
							v38 = cell + 4
						}
					} else {
						cell := g307TileCell(int((v36-11)/46), int(23*v33/46))
						if (*(*uint8)(unsafe.Pointer(cell)) & 2) != 0 {
							v38 = cell + 24
						}
					}
					if v38 != 0 {
						v69.field_0 = C.int(v36)
						v69.field_4 = C.int(23*v33 + 34)
						if C.nox_xxx_wallMath_427F30(&v69, (*C.int)(unsafe.Pointer(uintptr(uint32(a1))))) != 0 {
							v68 := uint32(v33) | (uint32(uint8(v65)) << 8)
							C.g307_fread(unsafe.Pointer(&v68), 2)
							C.nox_xxx_tileReadOne_422A40(C.int(v62), (*C.uint8_t)(unsafe.Pointer(v38)))
						}
					}
				}
				v36 += 23
			}
		}
		var v59 uint32 = 0xFFFF
		C.g307_fread(unsafe.Pointer(&v59), 2)
		return 1
	}
	for v23 := v61; v23 <= v63; v23++ {
		for ii := v60; ii <= v18; ii++ {
			cell := g307TileCell(int(ii), int(v23))
			fl := *(*uint8)(unsafe.Pointer(cell))
			if (fl & 3) != 0 {
				hdr := uint32(v23) | (uint32(uint8(ii)) << 8)
				if (fl & 1) != 0 {
					hdr |= 0x8000
				}
				if (fl & 2) != 0 {
					hdr |= 0x80
				}
				C.g307_fread(unsafe.Pointer(&hdr), 2)
			}
			cell = g307TileCell(int(ii), int(v23))
			if (*(*uint8)(unsafe.Pointer(cell)) & 1) != 0 {
				C.nox_xxx_tileReadOne_422A40(C.int(v62), (*C.uint8_t)(unsafe.Pointer(cell+4)))
			}
			cell = g307TileCell(int(ii), int(v23))
			if (*(*uint8)(unsafe.Pointer(cell)) & 2) != 0 {
				C.nox_xxx_tileReadOne_422A40(C.int(v62), (*C.uint8_t)(unsafe.Pointer(cell+24)))
			}
		}
	}
	var v59 uint32 = 0xFFFF
	C.g307_fread(unsafe.Pointer(&v59), 2)
	return 1
}

//export nox_xxx_tile_422C10
func nox_xxx_tile_422C10(a1 C.int, a2 C.int) C.int {
	if int16(a1) < 3 {
		return 0
	}
	var v76, v77, v78, v79 int32
	var v80, v81 int32
	var v82 C.int2
	var v83 C.int4
	if C.nox_crypt_IsReadOnly() == 0 {
		if a2 != 0 {
			C.sub_428170(unsafe.Pointer(uintptr(uint32(a2))), &v83)
			v76 = int32(v83.field_0) / 23
			v80 = int32(v83.field_8) / 23
			v77 = int32(v83.field_4) / 23
			v81 = int32(v83.field_C) / 23
			v78 = v80 - v76 + 1
			v79 = v81 - v77 + 1
		} else {
			capN := int(C.ptr_5D4594_2650668_cap)
			found := false
			for y := 0; y < capN && !found; y++ {
				for x := 0; x < capN; x++ {
					if *(*uint8)(unsafe.Pointer(g307TileCell(x, y))) != 0 {
						v77 = int32(y)
						found = true
						break
					}
				}
			}
			if !found {
				return 1
			}
			found = false
			for y := 127; y >= 0 && !found; y-- {
				for x := 0; x < capN; x++ {
					if *(*uint8)(unsafe.Pointer(g307TileCell(x, y))) != 0 {
						v81 = int32(y)
						found = true
						break
					}
				}
			}
			found = false
			for x := 0; x < 128 && !found; x++ {
				for y := 0; y < capN; y++ {
					if *(*uint8)(unsafe.Pointer(g307TileCell(x, y))) != 0 {
						v76 = int32(x)
						found = true
						break
					}
				}
			}
			found = false
			for x := capN - 1; x >= 0 && !found; x-- {
				for y := 0; y < capN; y++ {
					if *(*uint8)(unsafe.Pointer(g307TileCell(x, y))) != 0 {
						v80 = int32(x)
						found = true
						break
					}
				}
			}
			v78 = v80 - v76 + 1
			v79 = v81 - v77 + 1
		}
		C.g307_fread(unsafe.Pointer(&v76), 4)
		C.g307_fread(unsafe.Pointer(&v77), 4)
		C.g307_fread(unsafe.Pointer(&v78), 4)
		C.g307_fread(unsafe.Pointer(&v79), 4)
		if a2 == 0 {
			for v28 := v77; v28 <= v81; v28++ {
				for v26 := v76; v26 <= v80; v26++ {
					cell := g307TileCell(int(v26), int(v28))
					C.g307_fread(unsafe.Pointer(cell), 1)
					fl := *(*uint8)(unsafe.Pointer(cell))
					if (fl & 1) != 0 {
						C.g307_fread(unsafe.Pointer(cell+4), 16)
						var cnt uint8
						for l := uintptr(*(*uint32)(unsafe.Pointer(cell + 20))); l != 0; l = uintptr(*(*uint32)(unsafe.Pointer(l + 16))) {
							cnt++
						}
						C.g307_fread(unsafe.Pointer(&cnt), 1)
						for m := uintptr(*(*uint32)(unsafe.Pointer(cell + 20))); m != 0; m = uintptr(*(*uint32)(unsafe.Pointer(m + 16))) {
							C.g307_fread(unsafe.Pointer(m), 16)
						}
					}
					if (fl & 2) != 0 {
						C.g307_fread(unsafe.Pointer(cell+24), 16)
						var cnt uint8
						for n := uintptr(*(*uint32)(unsafe.Pointer(cell + 40))); n != 0; n = uintptr(*(*uint32)(unsafe.Pointer(n + 16))) {
							cnt++
						}
						C.g307_fread(unsafe.Pointer(&cnt), 1)
						for ii := uintptr(*(*uint32)(unsafe.Pointer(cell + 40))); ii != 0; ii = uintptr(*(*uint32)(unsafe.Pointer(ii + 16))) {
							C.g307_fread(unsafe.Pointer(ii), 16)
						}
					}
				}
			}
			return 1
		}
		for v35 := v77; v35 <= v81; v35++ {
			v38 := 23*v76 + 11
			for v37 := v76; v37 <= v80; v37++ {
				wrote := false
				if ((uint8(v35) + uint8(v37)) & 1) == 0 {
					var v40 uintptr
					if (v35 & 1) != 0 {
						cell := g307TileCell(int((v38-34)/46), int(23*(v35+1)/46))
						if (*(*uint8)(unsafe.Pointer(cell)) & 1) != 0 {
							v40 = cell + 4
						}
					} else {
						cell := g307TileCell(int((v38-11)/46), int(23*v35/46))
						if (*(*uint8)(unsafe.Pointer(cell)) & 2) != 0 {
							v40 = cell + 24
						}
					}
					if v40 != 0 {
						v82.field_0 = C.int(v38)
						v82.field_4 = C.int(23*v35 + 34)
						if C.nox_xxx_wallMath_427F30(&v82, (*C.int)(unsafe.Pointer(uintptr(uint32(a2))))) != 0 {
							var one uint8 = 1
							C.g307_fread(unsafe.Pointer(&one), 1)
							C.g307_fread(unsafe.Pointer(v40), 16)
							var cnt uint8
							for jj := uintptr(*(*uint32)(unsafe.Pointer(v40 + 16))); jj != 0; jj = uintptr(*(*uint32)(unsafe.Pointer(jj + 16))) {
								cnt++
							}
							C.g307_fread(unsafe.Pointer(&cnt), 1)
							for kk := uintptr(*(*uint32)(unsafe.Pointer(v40 + 16))); kk != 0; kk = uintptr(*(*uint32)(unsafe.Pointer(kk + 16))) {
								C.g307_fread(unsafe.Pointer(kk), 16)
							}
							wrote = true
						}
					}
				}
				if !wrote {
					var zero uint8 = 0
					C.g307_fread(unsafe.Pointer(&zero), 1)
				}
				v38 += 23
			}
		}
		return 1
	}

	C.g307_fread(unsafe.Pointer(&v76), 4)
	C.g307_fread(unsafe.Pointer(&v77), 4)
	C.g307_fread(unsafe.Pointer(&v78), 4)
	C.g307_fread(unsafe.Pointer(&v79), 4)
	if a2 == 0 {
		capN := int(C.ptr_5D4594_2650668_cap)
		for ll := 0; ll < capN; ll++ {
			for mm := 0; mm < capN; mm++ {
				*(*uint8)(unsafe.Pointer(g307TileCell(mm, ll))) = 0
			}
		}
		for y := v77; y < v77+v79; y++ {
			for x := v76; x < v76+v78; x++ {
				cell := g307TileCell(int(x), int(y))
				C.g307_fread(unsafe.Pointer(cell), 1)
				if (*(*uint8)(unsafe.Pointer(cell)) & 1) != 0 {
					C.g307_fread(unsafe.Pointer(cell+4), 16)
					var cnt uint8
					C.g307_fread(unsafe.Pointer(&cnt), 1)
					if cnt != 0 {
						v62 := (*C.nox_tile_t)(unsafe.Pointer(cell + 4))
						for i := uint8(0); i < cnt; i++ {
							v63 := C.nox_xxx_tileListAddNewSubtile_422160(0, 0, 0, 0)
							C.g307_fread(unsafe.Pointer(v63), 16)
							v62.next = v63
							v62 = v63
						}
					} else {
						*(*uint32)(unsafe.Pointer(cell + 20)) = 0
					}
				}
				cell = g307TileCell(int(x), int(y))
				if (*(*uint8)(unsafe.Pointer(cell)) & 2) != 0 {
					C.g307_fread(unsafe.Pointer(cell+24), 16)
					var cnt uint8
					C.g307_fread(unsafe.Pointer(&cnt), 1)
					if cnt != 0 {
						v73 := (*C.nox_tile_t)(unsafe.Pointer(cell + 24))
						for i := uint8(0); i < cnt; i++ {
							v74 := C.nox_xxx_tileListAddNewSubtile_422160(0, 0, 0, 0)
							C.g307_fread(unsafe.Pointer(v74), 16)
							v73.next = v74
							v73 = v74
						}
					} else {
						*(*uint32)(unsafe.Pointer(cell + 40)) = 0
					}
				}
			}
		}
		return 1
	}
	C.sub_428170(unsafe.Pointer(uintptr(uint32(a2))), &v83)
	v76 = int32(v83.field_0) / 23
	v77 = int32(v83.field_4) / 23
	for v46 := v77; v46 < v77+v79; v46++ {
		v48 := 23 * v76
		for x := v76; x < v76+v78; x++ {
			var b uint8
			C.g307_fread(unsafe.Pointer(&b), 1)
			if b != 0 {
				var v52 uintptr
				if (v46 & 1) != 0 {
					v64 := (v48 - 23) / 46
					v66 := (v46 + 23) / 46
					if bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
						p := C.nox_xxx_tileAllocTileInCoordList_5040A0(C.int(v64), C.int(v66), C.float(math.Float32frombits(1)))
						v52 = uintptr(*(*uint32)(unsafe.Pointer(p)))
					} else {
						cell := g307TileCell(int(v64), int(v66))
						*(*uint8)(unsafe.Pointer(cell)) |= 1
						v52 = cell + 4
					}
				} else {
					v49 := v48 / 46
					v51 := v46 / 46
					if bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
						p := C.nox_xxx_tileAllocTileInCoordList_5040A0(C.int(v49), C.int(v51), C.float(math.Float32frombits(2)))
						v52 = uintptr(*(*uint32)(unsafe.Pointer(p)))
					} else {
						cell := g307TileCell(int(v49), int(v51))
						*(*uint8)(unsafe.Pointer(cell)) |= 2
						v52 = cell + 24
					}
				}
				C.g307_fread(unsafe.Pointer(v52), 16)
				var cnt uint8
				C.g307_fread(unsafe.Pointer(&cnt), 1)
				if cnt != 0 {
					v68 := (*C.nox_tile_t)(unsafe.Pointer(v52))
					for i := uint8(0); i < cnt; i++ {
						v69 := C.nox_xxx_tileListAddNewSubtile_422160(0, 0, 0, 0)
						C.g307_fread(unsafe.Pointer(v69), 16)
						v68.next = v69
						v68 = v69
					}
				} else {
					*(*uint32)(unsafe.Pointer(v52 + 16)) = 0
				}
			}
			v48 += 23
		}
	}
	return 1
}

//export set_bitmask_flags_from_plus_separated_names_423930
func set_bitmask_flags_from_plus_separated_names_423930(input *C.char, bitmask *C.uint32_t, allowed_names **C.char) {
	s := alloc.GoString((*byte)(unsafe.Pointer(input)))
	if strings.HasPrefix(s, "NULL") {
		return
	}
	for _, tok := range strings.FieldsFunc(s, func(r rune) bool { return r == '+' }) {
		cs, freeCS := alloc.CString(tok)
		C.set_one_bitmask_flag_by_name_4239C0((*C.char)(unsafe.Pointer(cs)), bitmask, allowed_names)
		freeCS()
	}
}

//export sub_425790
func sub_425790(a1 *C.int, a2 *C.uint32_t) C.int {
	var v2 C.int
	v3 := *(*int32)(unsafe.Add(unsafe.Pointer(a2), 8))
	v4 := C.nox_common_list_getNext_425940((*C.nox_list_item_t)(unsafe.Pointer(a1)))
	if v4 == nil {
		nox_common_list_append_4258E0((*C.nox_list_item_t)(unsafe.Pointer(a1)), (*C.nox_list_item_t)(unsafe.Pointer(a2)))
		return v2
	}
	for v3 > *(*int32)(unsafe.Add(unsafe.Pointer(v4), 8)) {
		v2++
		v4 = C.nox_common_list_getNext_425940(v4)
		if v4 == nil {
			nox_common_list_append_4258E0((*C.nox_list_item_t)(unsafe.Pointer(a1)), (*C.nox_list_item_t)(unsafe.Pointer(a2)))
			return v2
		}
	}
	nox_common_list_append_4258E0(v4, (*C.nox_list_item_t)(unsafe.Pointer(a2)))
	return v2
}

//export sub_4257F0
func sub_4257F0(a1 *C.int, a2 *C.uint32_t) {
	v2 := *(*int32)(unsafe.Add(unsafe.Pointer(a2), 8))
	v3 := C.nox_common_list_getNext_425940((*C.nox_list_item_t)(unsafe.Pointer(a1)))
	if v3 == nil {
		nox_common_list_append_4258E0((*C.nox_list_item_t)(unsafe.Pointer(a1)), (*C.nox_list_item_t)(unsafe.Pointer(a2)))
		return
	}
	for *(*int32)(unsafe.Add(unsafe.Pointer(v3), 8)) > v2 {
		v3 = C.nox_common_list_getNext_425940(v3)
		if v3 == nil {
			nox_common_list_append_4258E0((*C.nox_list_item_t)(unsafe.Pointer(a1)), (*C.nox_list_item_t)(unsafe.Pointer(a2)))
			return
		}
	}
	nox_common_list_append_4258E0(v3, (*C.nox_list_item_t)(unsafe.Pointer(a2)))
}

//export nox_common_list_append_4258E0
func nox_common_list_append_4258E0(list *C.nox_list_item_t, cur *C.nox_list_item_t) {
	if list == nil || cur == nil {
		C.abort()
	}
	it := list.field_1
	cur.field_0 = list
	cur.field_1 = it
	list.field_1 = cur
	if it != nil {
		it.field_0 = cur
	}
}

//export sub_425AD0
func sub_425AD0(a1 C.int, a2 *C.wchar2_t) *C.nox_player_team_t {
	if C.sub_425AA0(a1) != 0 {
		return nil
	}
	v2 := (*C.nox_player_team_t)(C.calloc(1, C.sizeof_nox_player_team_t))
	v2.id = a1
	C.nox_wcscpy(&v2.name[0], a2)
	v2.team = 0
	C.sub_425770(unsafe.Pointer(v2))
	C.nox_common_list_clear_425760(&v2.members)
	nox_common_list_append_4258E0((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 599460)), &v2.list)
	return v2
}

//export sub_425B30
func sub_425B30(a1 *C.nox_player_team_t, a2 C.int) {
	v2 := (*C.nox_player_team_member_t)(C.calloc(1, C.sizeof_nox_player_team_member_t))
	v2.player_ind = a2
	C.sub_425770(unsafe.Pointer(v2))
	nox_common_list_append_4258E0(&a1.members, &v2.list)
}

//export sub_425CA0
func sub_425CA0(a1 C.int, a2 C.int) *C.char {
	if !bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
		return nil
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		return (*C.char)(unsafe.Pointer(uintptr(1)))
	}
	if a1 == 0 {
		return nil
	}
	p1 := uintptr(uint32(a1))
	p2 := uintptr(uint32(a2))
	var v13 uint32
	if *(*int32)(unsafe.Pointer(p1 + 4648)) == -1 {
		v4 := uint32(C.dword_5d4594_608316)
		C.dword_5d4594_608316++
		v13 = v4
		v5 := uintptr(32 * v4)
		C.strcpy((*C.char)(memmap.PtrOff(0x5D4594, 600124+v5)), (*C.char)(unsafe.Pointer(p1+2096)))
		var v6 C.uint
		if *(*uint8)(unsafe.Pointer(p2 + 2064)) == 31 {
			v6 = C.nox_xxx_net_getIP_554200(0)
		} else {
			v6 = C.nox_xxx_net_getIP_554200(C.int(*(*uint8)(unsafe.Pointer(p1+2064))) + 1)
		}
		*memmap.PtrUint32(0x5D4594, 600136+v5) = bits.ReverseBytes32(uint32(v6))
		*memmap.PtrUint32(0x5D4594, 600140+v5) = *(*uint32)(unsafe.Pointer(p1 + 2068))
		*memmap.PtrUint8(0x5D4594, 600144+v5) = *(*uint8)(unsafe.Pointer(p1 + 2251))
		*(*uint32)(unsafe.Pointer(p1 + 4648)) = v13
	} else {
		v13 = *(*uint32)(unsafe.Pointer(p1 + 4648))
	}
	var v12 uint32
	if p2 != 0 {
		if *(*int32)(unsafe.Pointer(p2 + 4648)) == -1 {
			v8 := uint32(C.dword_5d4594_608316)
			C.dword_5d4594_608316++
			v12 = v8
			C.strcpy((*C.char)(memmap.PtrOff(0x5D4594, 600124+uintptr(32*v13))), (*C.char)(unsafe.Pointer(p2+2096)))
			if *(*uint8)(unsafe.Pointer(p2 + 2064)) == 31 {
				v7 := C.nox_xxx_net_getIP_554200(0)
				*memmap.PtrUint32(0x5D4594, 600136+uintptr(32*v13)) = bits.ReverseBytes32(uint32(v7))
			} else {
				v9 := C.nox_xxx_net_getIP_554200(C.int(*(*uint8)(unsafe.Pointer(p2+2064))) + 1)
				*memmap.PtrUint32(0x5D4594, 600136+uintptr(32*v12)) = bits.ReverseBytes32(uint32(v9))
			}
			v10 := uintptr(32 * v8)
			*memmap.PtrUint32(0x5D4594, 600140+v10) = *(*uint32)(unsafe.Pointer(p2 + 2068))
			*memmap.PtrUint8(0x5D4594, 600144+v10) = *(*uint8)(unsafe.Pointer(p2 + 2251))
			*(*uint32)(unsafe.Pointer(p2 + 4648)) = v8
		} else {
			v12 = *(*uint32)(unsafe.Pointer(p2 + 4648))
		}
	} else {
		v12 = 0xFF
	}
	v11 := uintptr(C.dword_5d4594_739392)
	*memmap.PtrUint8(0x5D4594, 608320+2*v11) = uint8(v13)
	*memmap.PtrUint8(0x5D4594, 608321+2*v11) = uint8(v12)
	C.dword_5d4594_739392++
	if uint32(C.dword_5d4594_608316) >= 0xFF {
		return nox_xxx_net_4263C0()
	}
	return (*C.char)(unsafe.Pointer(uintptr(C.dword_5d4594_608316)))
}

//export sub_425F10
func sub_425F10(pl *C.nox_playerInfo) {
	if !bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) || bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		return
	}
	if pl == nil {
		return
	}
	v2 := uintptr(unsafe.Pointer(pl))
	if *(*int32)(unsafe.Pointer(v2 + 4648)) != -1 {
		return
	}
	v4 := uint32(C.dword_5d4594_608316)
	C.dword_5d4594_608316++
	v6 := uintptr(32 * v4)
	C.strcpy((*C.char)(memmap.PtrOff(0x5D4594, 600124+v6)), (*C.char)(unsafe.Pointer(v2+2096)))
	if *(*uint8)(unsafe.Pointer(v2 + 2064)) == 31 {
		v8 := C.nox_xxx_net_getIP_554200(0)
		*memmap.PtrUint32(0x5D4594, 600136+v6) = bits.ReverseBytes32(uint32(v8))
		v9 := *(*uint32)(unsafe.Pointer(v2 + 3680))
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) || ((v9&1) != 0 && (v9&0x20) == 0) {
			*memmap.PtrUint8(0x5D4594, 600152+v6) = 0
		} else {
			*memmap.PtrUint8(0x5D4594, 600152+v6) = 1
		}
	} else {
		v10 := C.nox_xxx_net_getIP_554200(C.int(*(*uint8)(unsafe.Pointer(v2+2064))) + 1)
		*memmap.PtrUint32(0x5D4594, 600136+v6) = bits.ReverseBytes32(uint32(v10))
		v11 := *(*uint32)(unsafe.Pointer(v2 + 3680))
		if (v11&1) != 0 && (v11&0x20) == 0 {
			*memmap.PtrUint8(0x5D4594, 600152+v6) = 0
		} else {
			*memmap.PtrUint8(0x5D4594, 600152+v6) = 1
		}
	}
	*memmap.PtrUint32(0x5D4594, 600140+v6) = *(*uint32)(unsafe.Pointer(v2 + 2068))
	*memmap.PtrUint8(0x5D4594, 600144+v6) = *(*uint8)(unsafe.Pointer(v2 + 2251))
	*memmap.PtrUint32(0x5D4594, 600148+v6) = uint32(C.time(nil))
	*memmap.PtrUint8(0x5D4594, 600145+v6) = 1
	*(*uint32)(unsafe.Pointer(v2 + 4648)) = v4
}

//export nox_xxx_net_4263C0
func nox_xxx_net_4263C0() *C.char {
	if !bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
		return nil
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		return (*C.char)(unsafe.Pointer(uintptr(1)))
	}
	C.sub_4282F0(C.int(uintptr(memmap.PtrOff(0x5D4594, 599476))), C.int(uintptr(memmap.PtrOff(0x5D4594, 600124))), C.size_t(C.dword_5d4594_608316))
	C.sub_428540(C.int(uintptr(memmap.PtrOff(0x5D4594, 599476))), (*C.char)(memmap.PtrOff(0x5D4594, 608320)), C.int(C.dword_5d4594_739392))
	*memmap.PtrUint32(0x5D4594, 599504) = uint32(C.time(nil)) - uint32(C.dword_5d4594_600116)
	C.sub_428810(C.int(uintptr(memmap.PtrOff(0x5D4594, 599476))), 1)
	C.memset(memmap.PtrOff(0x5D4594, 600124), 0, 0x2000)
	C.memset(memmap.PtrOff(0x5D4594, 608320), 0, 0x20000)
	C.dword_5d4594_608316 = 0
	C.dword_5d4594_739392 = 0
	for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
		*(*int32)(unsafe.Add(unsafe.Pointer(i), 1162*4)) = -1
	}
	v2 := C.nox_common_playerInfoFromNum_417090(31)
	if v2 != nil {
		sub_425F10(v2)
	}
	for pl := C.nox_common_playerInfoGetFirst_416EA0(); pl != nil; pl = C.nox_common_playerInfoGetNext_416EE0(pl) {
		if *(*uint8)(unsafe.Add(unsafe.Pointer(pl), 2064)) != 31 {
			sub_425F10(pl)
		}
	}
	return nil
}

//export sub_4264D0
func sub_4264D0() C.int {
	if !bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) || bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
			*memmap.PtrUint32(0x5D4594, 739416) = uint32(C.time(nil)) - uint32(C.dword_5d4594_600116)
		}
	} else {
		for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
			C.sub_425E90(unsafe.Pointer(i), 1)
		}
		*memmap.PtrUint32(0x5D4594, 599504) = uint32(C.time(nil)) - uint32(C.dword_5d4594_600116)
	}
	if !bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		return C.sub_428810(C.int(uintptr(memmap.PtrOff(0x5D4594, 599476))), 2)
	}
	C.sub_4285C0((*C.int16_t)(memmap.PtrOff(0x5D4594, 739396)))
	return C.sub_428890((*C.int16_t)(memmap.PtrOff(0x5D4594, 739396)))
}

//export nox_xxx_comJournalEntryAdd_427500
func nox_xxx_comJournalEntryAdd_427500(a1p *C.nox_object_t, a2 *C.char, a3 C.short) {
	a1 := uintptr(unsafe.Pointer(a1p))
	v3 := uintptr(*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(a1 + 748))) + 276)))
	v4 := C.nox_xxx_journalEntryAdd_427490((*C.nox_playerInfo)(unsafe.Pointer(v3)), a2, a3)
	if v4 != nil {
		if *(*uint8)(unsafe.Pointer(v3 + 2064)) == 31 {
			C.nox_xxx_cliBuildJournalString_469BC0()
		} else {
			C.nox_xxx_netSendJournalAdd_4D9440(C.int(*(*uint8)(unsafe.Pointer(v3 + 2064))), v4)
		}
	}
}

//export nox_xxx_comJournalEntryRemove_427630
func nox_xxx_comJournalEntryRemove_427630(a1 C.int, a2 *C.char) {
	p := uintptr(uint32(a1))
	v2 := uintptr(*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 748))) + 276)))
	if C.nox_xxx_journalEntryRemove_427590((*C.nox_playerInfo)(unsafe.Pointer(v2)), a2) != 0 {
		if *(*uint8)(unsafe.Pointer(v2 + 2064)) == 31 {
			C.nox_xxx_cliBuildJournalString_469BC0()
		} else {
			C.nox_xxx_netSendJournalRemove_4D94A0(C.int(*(*uint8)(unsafe.Pointer(v2 + 2064))), a2)
		}
	}
}

//export nox_xxx_comRemoveEntryAll_427680
func nox_xxx_comRemoveEntryAll_427680(a1 *C.char) C.int {
	for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
		nox_xxx_comJournalEntryRemove_427630(C.int(uintptr(unsafe.Pointer(i))), a1)
	}
	return 0
}

//export sub_427DF0
func sub_427DF0(a1 C.int, a2 *C.int, a3 C.float) C.int {
	seg := (*[4]int32)(unsafe.Pointer(a2))
	pt := (*[2]int32)(unsafe.Pointer(uintptr(uint32(a1))))
	v16 := float32(seg[0])
	v17 := float32(seg[1])
	v8 := float32(float64(seg[2]) - float64(v16))
	v3 := float64(seg[3]) - float64(v17)
	v11 := float32(v3)
	v7 := float32(math.Sqrt(v3*float64(v11) + float64(v8)*float64(v8)))
	v14 := v8 / v7
	v4 := float64(v11) / float64(v7)
	v15 := float32(v4)
	v9 := float32(float64(pt[0]) - float64(v16))
	v12 := float32(float64(pt[1]) - float64(v17))
	if float32(math.Abs(float64(v9)*(-v4)+float64(v12)*float64(v14))) > float32(a3) {
		return 0
	}
	v6 := float64(v12)*float64(v15) + float64(v9)*float64(v14)
	v18 := float32(v6)
	if v6 > float64(v7) {
		return 0
	}
	if v18 < 0.0 {
		return 0
	}
	v10 := v18*v14 + v16
	v13 := v18*v15 + v17
	pt[0] = int32(v10)
	pt[1] = int32(v13)
	return 1
}
