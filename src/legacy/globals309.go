package legacy

/*
#include <math.h>
#include <stdlib.h>
#include <string.h>
#include "compat.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "GAME5_2.h"
#include "client__system__parsecmd.h"
#include "common__log.h"
#include "common__net_list.h"
#include "common__system__team.h"
#include "server__mapgen__generate__populate.h"
#include "server__system__server.h"
#include "client__gui__chathelp.h"
#include "client__gui__conntype.h"
#include "client__gui__servopts__guiserv.h"
#include "client__gui__window.h"
#include "client__drawable__update__cloud.h"
#include "client__drawable__update__dball.h"
#include "MixPatch.h"
#include "client__video__draw_common.h"
#include "common/fs/nox_fs.h"
#include "common__crypt.h"
#include "common__magic__speltree.h"
#include "defs.h"
#include "server__script__builtin.h"

extern uint32_t dword_5d4594_1549844;
extern uint32_t dword_5d4594_1550912;
extern uint32_t dword_5d4594_1550916;
extern uint32_t dword_5d4594_1556144;

static double g309_pow_ld(unsigned int a4, const void* ldptr) {
	return pow((double)a4, *(const long double*)ldptr);
}

*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export nox_xxx_mapgen_Doors_4D4790
func nox_xxx_mapgen_Doors_4D4790() *C.float {
	v1 := C.nox_xxx_mapGenGetTopRoom_521710()
	if v1 == nil {
		return nil
	}
	var v2 *C.nox_mapgen_room_t
	v3 := int32(0)
	v29 := int32(0)
	var v34, a2, v38, v39 C.float2
	var a1 C.int2
	var v36, v37 float32
	sArchedDoor, freeAD := alloc.CString("ArchedDoor")
	defer freeAD()
	sArchedHalfDoor, freeAHD := alloc.CString("ArchedHalfDoor")
	defer freeAHD()

	for v1 != nil {
		if v1.kind == 1 {
			C.nox_xxx_mapGenSetFlags_5235F0(C.char(int8(156 - 256)))
			for v4 := int32(0); v4 < 4; v4++ {
				if v1.links_cnt[v4] == 0 && int32(C.nox_xxx_mapGenRandFunc_526AC0(1, 100)) <= *memmap.PtrInt32(0x5D4594, 1549848) {
					switch v4 {
					case 0, 1:
						a1.field_0 = v1.grid_pos.field_0
						if v4 == 1 {
							a1.field_4 = v1.grid_pos.field_4 + v1.height
						} else {
							a1.field_4 = v1.grid_pos.field_4 - 1
						}
						for v31 := int32(0); v31 < int32(v1.width); v31++ {
							v17 := C.sub_521290(&a1)
							if v17 != nil && v17 == v2 && (uint8(v17.flags)&2) != 0 {
								v29++
							}
							if v17 != v2 || v31 == int32(v1.width)-1 {
								if v2 != nil && v29 >= 3 {
									v34.field_0 = C.float(float64((v3+v31)/2)*32.526913 + float64(v1.rect.field_0))
									if v4 == 1 {
										v34.field_4 = v1.rect.field_C
									} else {
										v34.field_4 = v1.rect.field_4
									}
									C.sub_527030(&v34)
									v34.field_0 = C.float(float64(v34.field_0) - 16.263456)
									if v29 < 4 {
										C.nox_xxx_mapGenGetObjID_527940((*C.char)(unsafe.Pointer(sArchedDoor)))
									} else {
										C.nox_xxx_mapGenGetObjID_527940((*C.char)(unsafe.Pointer(sArchedHalfDoor)))
									}
									v20 := C.nox_xxx_mapGenPlaceObj_5279B0(&v34)
									if v20 != nil {
										C.nox_xxx_mapGenOrientObj_527C60(C.int(uintptr(unsafe.Pointer(v20))), 5)
									}
									a2.field_0 = v34.field_0
									if v4 == 1 {
										a2.field_4 = C.float(float64(v34.field_4) - 32.526913)
									} else {
										a2.field_4 = v34.field_4
									}
									C.sub_521BC0(v1, &a2, 32.526913, 32.526913)
									if C.nox_xxx_mapGenCheckRoomType_5238F0(v2) != 0 {
										if v4 == 1 {
											a2.field_4 = C.float(float64(a2.field_4) + 32.526913)
										} else {
											a2.field_4 = C.float(float64(a2.field_4) - 32.526913)
										}
										C.sub_521BC0(v2, &a2, 32.526913, 32.526913)
									}
									v23 := float64(v34.field_0) + 16.263456
									if v29 < 4 {
										v37 = float32(v34.field_4)
									} else {
										v34.field_0 = C.float(v23 + 32.526913)
										C.sub_527030(&v34)
										v34.field_0 = C.float(float64(v34.field_0) + 16.263456)
										C.nox_xxx_mapGenGetObjID_527940((*C.char)(unsafe.Pointer(sArchedHalfDoor)))
										v24 := C.nox_xxx_mapGenPlaceObj_5279B0(&v34)
										if v24 != nil {
											C.nox_xxx_mapGenOrientObj_527C60(C.int(uintptr(unsafe.Pointer(v24))), 3)
										}
										v25 := float64(v34.field_0) - 32.526913
										v37 = float32(v34.field_4)
										v36 = float32(v25)
										a2.field_0 = C.float(v25)
										if v4 == 1 {
											a2.field_4 = C.float(float64(v34.field_4) - 32.526913)
										} else {
											a2.field_4 = v34.field_4
										}
										C.sub_521BC0(v1, &a2, 32.526913, 32.526913)
										if C.nox_xxx_mapGenCheckRoomType_5238F0(v2) != 0 {
											if v4 == 1 {
												a2.field_4 = C.float(float64(a2.field_4) + 32.526913)
											} else {
												a2.field_4 = C.float(float64(a2.field_4) - 32.526913)
											}
											C.sub_521BC0(v2, &a2, 32.526913, 32.526913)
										}
										v23 = float64(v36)
									}
									v39.field_0 = C.float(v23)
									v39.field_4 = C.float(float64(v37) - 32.526913)
									v38.field_0 = C.float(v23)
									v38.field_4 = C.float(float64(v37) + 32.526913)
									C.sub_522C80(&v39.field_0)
									C.sub_522C80(&v38.field_0)
									C.sub_51D3F0(&v39, &v38)
									C.sub_51D3F0(&v38, &v39)
									if v4 == 1 {
										C.sub_522CA0(v1, &v39.field_0)
										if v2.kind == 1 {
											C.sub_522CA0(v2, &v38.field_0)
										}
									} else {
										C.sub_522CA0(v1, &v38.field_0)
										if v2.kind == 1 {
											C.sub_522CA0(v2, &v39.field_0)
										}
									}
									C.sub_521900(v1, v2, C.int(v4))
									v28 := C.sub_523960(C.int(v4))
									C.sub_521900(v2, v1, v28)
								}
								v3 = v31
								v29 = 1
								v2 = v17
								if v17 != nil && v17.kind == 1 && v4 == 1 {
									v2 = nil
								}
							}
							a1.field_0++
						}
					case 2, 3:
						if v4 == 2 {
							a1.field_0 = v1.grid_pos.field_0 + v1.width
						} else {
							a1.field_0 = v1.grid_pos.field_0 - 1
						}
						a1.field_4 = v1.grid_pos.field_4
						for v30 := int32(0); v30 < int32(v1.height); v30++ {
							v5 := C.sub_521290(&a1)
							if v5 != nil && v5 == v2 && (uint8(v5.flags)&2) != 0 {
								v29++
							}
							if v5 != v2 || v30 == int32(v1.height)-1 {
								if v2 != nil && v29 >= 3 {
									if v4 == 2 {
										v34.field_0 = v1.rect.field_8
									} else {
										v34.field_0 = v1.rect.field_0
									}
									v34.field_4 = C.float(float64((v3+v30)/2)*32.526913 + float64(v1.rect.field_4))
									C.sub_527030(&v34)
									v34.field_4 = C.float(float64(v34.field_4) - 16.263456)
									if v29 < 4 {
										C.nox_xxx_mapGenGetObjID_527940((*C.char)(unsafe.Pointer(sArchedDoor)))
									} else {
										C.nox_xxx_mapGenGetObjID_527940((*C.char)(unsafe.Pointer(sArchedHalfDoor)))
									}
									v8 := C.nox_xxx_mapGenPlaceObj_5279B0(&v34)
									if v8 != nil {
										C.nox_xxx_mapGenOrientObj_527C60(C.int(uintptr(unsafe.Pointer(v8))), 7)
									}
									if v4 == 2 {
										a2.field_0 = C.float(float64(v34.field_0) - 32.526913)
									} else {
										a2.field_0 = v34.field_0
									}
									a2.field_4 = v34.field_4
									C.sub_521BC0(v1, &a2, 32.526913, 32.526913)
									if C.nox_xxx_mapGenCheckRoomType_5238F0(v2) != 0 {
										if v4 == 2 {
											a2.field_0 = C.float(float64(a2.field_0) + 32.526913)
										} else {
											a2.field_0 = C.float(float64(a2.field_0) - 32.526913)
										}
										C.sub_521BC0(v2, &a2, 32.526913, 32.526913)
									}
									var v15 float64
									if v29 < 4 {
										v15 = float64(v34.field_4) + 16.263456
										v36 = float32(v34.field_0)
									} else {
										v34.field_4 = C.float(float64(v34.field_4) + 16.263456 + 32.526913)
										C.sub_527030(&v34)
										v34.field_4 = C.float(float64(v34.field_4) + 16.263456)
										C.nox_xxx_mapGenGetObjID_527940((*C.char)(unsafe.Pointer(sArchedHalfDoor)))
										v11 := C.nox_xxx_mapGenPlaceObj_5279B0(&v34)
										if v11 != nil {
											C.nox_xxx_mapGenOrientObj_527C60(C.int(uintptr(unsafe.Pointer(v11))), 1)
										}
										v12 := float64(v34.field_4) - 32.526913
										v36 = float32(v34.field_0)
										v37 = float32(v12)
										if v4 == 2 {
											a2.field_0 = C.float(float64(v34.field_0) - 32.526913)
										} else {
											a2.field_0 = v34.field_0
										}
										a2.field_4 = C.float(v12)
										C.sub_521BC0(v1, &a2, 32.526913, 32.526913)
										if C.nox_xxx_mapGenCheckRoomType_5238F0(v2) != 0 {
											if v4 == 2 {
												a2.field_0 = C.float(float64(a2.field_0) + 32.526913)
											} else {
												a2.field_0 = C.float(float64(a2.field_0) - 32.526913)
											}
											C.sub_521BC0(v2, &a2, 32.526913, 32.526913)
										}
										v15 = float64(v37)
									}
									v39.field_0 = C.float(float64(v36) - 32.526913)
									v39.field_4 = C.float(v15)
									v38.field_0 = C.float(float64(v36) + 32.526913)
									v38.field_4 = C.float(v15)
									C.sub_522C80(&v39.field_0)
									C.sub_522C80(&v38.field_0)
									C.sub_51D3F0(&v39, &v38)
									C.sub_51D3F0(&v38, &v39)
									if v4 == 2 {
										C.sub_522CA0(v1, &v39.field_0)
										if v2.kind == 1 {
											C.sub_522CA0(v2, &v38.field_0)
										}
									} else {
										C.sub_522CA0(v1, &v38.field_0)
										if v2.kind == 1 {
											C.sub_522CA0(v2, &v39.field_0)
										}
									}
									C.sub_521900(v1, v2, C.int(v4))
									v16 := C.sub_523960(C.int(v4))
									C.sub_521900(v2, v1, v16)
								}
								v29 = 1
								v3 = v30
								v2 = v5
								if v5 != nil && v5.kind == 1 && v4 == 3 {
									v2 = nil
								}
							}
							a1.field_4++
						}
					}
				}
				v2 = nil
			}
			v2 = nil
		}
		v1 = C.sub_521720(v1)
	}
	return nil
}

//export nox_xxx_mapGenMkSmallRoom_4D4F40
func nox_xxx_mapGenMkSmallRoom_4D4F40(a1 *C.uint32_t) *C.nox_mapgen_room_t {
	C.dword_5d4594_1550912 = 0
	if *a1 != 1 {
		res := C.nox_xxx_mapGenPrepareRoom_521990(C.int(uintptr(unsafe.Pointer(a1))))
		C.dword_5d4594_1550916 = C.uint32_t(uintptr(unsafe.Pointer(res)))
		if res != nil {
			a1s := (*[20]int32)(unsafe.Pointer(a1))
			var v22 C.float2
			v22.field_0 = 0.0
			v22.field_4 = C.float(float64(a1s[17])*32.526913 - float64(res.size.field_4) + 97.580734)
			C.nox_xxx_mapGenSetRoomPos_521880(res, &v22)
			C.nox_xxx_mapGenAddNewRoom_521730(res)
			res.field_84 = (*C.nox_mapgen_room_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1550912)))
			C.dword_5d4594_1550912 = C.dword_5d4594_1550916
		}
		return res
	}
	var v1, v26 *C.nox_mapgen_room_t
	var v22, v28 C.float2
	var v30 [128]*C.nox_mapgen_room_t
	v24 := 0
	for kIdx := uintptr(0); kIdx < 4; kIdx++ {
		v27 := *memmap.PtrInt32(0x587000, 197924+4*kIdx)
		for v4 := 0; v4 < 10; v4++ {
			v6 := (*C.nox_mapgen_room_t)(C.calloc(1, C.sizeof_nox_mapgen_room_t))
			v30[v24] = v6
			if v6 == nil {
				return nil
			}
			v6.kind = C.uint32_t(v27)
			switch v27 {
			case 2:
				v22.field_4 = C.float(float64(v22.field_4) - 162.63457)
				v6.width = 4
				v6.height = 5
				C.sub_521900(v6, v1, 1)
				C.sub_521900(v1, v6, 0)
			case 3:
				if v1.kind == 4 {
					v22.field_0 = C.float(float64(v22.field_0) + 32.526913)
					v22.field_4 = C.float(float64(v22.field_4) + 130.10765)
				} else {
					v22.field_4 = C.float(float64(v22.field_4) + 162.63457)
				}
				v6.width = 4
				v6.height = 5
				C.sub_521900(v6, v1, 0)
				C.sub_521900(v1, v6, 1)
			case 4:
				if v1 != nil {
					v22.field_0 = C.float(float64(v22.field_0) + 162.63457)
					C.sub_521900(v6, v1, 3)
					C.sub_521900(v1, v6, 2)
				}
				v6.width = 5
				v6.height = 4
			case 5:
				if v1.kind == 3 {
					v22.field_4 = C.float(float64(v22.field_4) + 32.526913)
				}
				v22.field_0 = C.float(float64(v22.field_0) - 162.63457)
				v6.width = 5
				v6.height = 4
				C.sub_521900(v6, v1, 2)
				C.sub_521900(v1, v6, 3)
				if v4 == 5 {
					v26 = v6
				}
			}
			v28.field_0 = C.float(float64(v22.field_0) - 878.22662)
			v28.field_4 = C.float(float64(v22.field_4) - 878.22662)
			v6.size.field_0 = C.float(float64(v6.width) * 32.526913)
			v6.size.field_4 = C.float(float64(v6.height) * 32.526913)
			C.nox_xxx_mapGenSetRoomPos_521880(v6, &v28)
			C.nox_xxx_mapGenAddNewRoom_521730(v6)
			v1 = v6
			v24++
		}
	}
	v10 := v30[0]
	v12 := v30[v24-1]
	C.sub_521900(v12, v10, 2)
	C.sub_521900(v10, v12, 3)
	v14 := v26
	v22.field_0 = v26.pos.field_0
	v22.field_4 = v26.size.field_4 + v26.pos.field_4
	for v15 := 0; v15 < 8; v15++ {
		v16 := (*C.nox_mapgen_room_t)(C.calloc(1, C.sizeof_nox_mapgen_room_t))
		v30[v24] = v16
		if v16 == nil {
			return nil
		}
		v16.kind = 3
		v16.width = 4
		v16.height = 5
		C.sub_521900(v16, v14, 0)
		C.sub_521900(v14, v16, 1)
		v16.size.field_0 = C.float(float64(v16.width) * 32.526913)
		v16.size.field_4 = C.float(float64(v16.height) * 32.526913)
		C.nox_xxx_mapGenSetRoomPos_521880(v16, &v22)
		C.nox_xxx_mapGenAddNewRoom_521730(v16)
		v14 = v16
		v22.field_4 = C.float(float64(v22.field_4) + 162.63457)
		v24++
	}
	v18 := v24
	v19 := v18 / 5
	if v19 < 1 {
		v19 = 1
	}
	for v20 := int(C.nox_xxx_mapGenRandFunc_526AC0(0, C.int(v19))); v20 < v18; v20 += int(C.nox_xxx_mapGenRandFunc_526AC0(1, C.int(v19))) {
		v21 := v30[v20]
		v21.field_84 = (*C.nox_mapgen_room_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1550912)))
		C.dword_5d4594_1550912 = C.uint32_t(uintptr(unsafe.Pointer(v21)))
	}
	res := v30[v18-1]
	C.dword_5d4594_1550916 = C.uint32_t(uintptr(unsafe.Pointer(res)))
	return res
}

//export sub_4D52F0
func sub_4D52F0() {
	for v0 := (*C.nox_mapgen_room_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1550912))); v0 != nil; v0 = v0.field_84 {
		switch v0.kind {
		case 1:
			sub_4D5350(v0, 0, 0, 0, 0)
		case 2, 3:
			sub_4D5350(v0, 0, 0, v0.width, 0)
		case 4, 5:
			sub_4D5350(v0, 0, 0, v0.height, 0)
		}
	}
}

//export sub_4D5350
func sub_4D5350(a1 *C.nox_mapgen_room_t, a2, a3, a4, a5 C.int) C.int {
	v5 := a2 + 1
	if int32(v5) >= *memmap.PtrInt32(0x5D4594, 1549868) {
		return 0
	}
	C.nox_xxx_mapGenSetFlags_5235F0(C.char(int8(155 - 256)))
	if a1.kind == 1 {
		return nox_xxx_mapGenFillRoom_4D53B0(a1, v5, a3, a4, a5)
	}
	return sub_4D5630(a1, v5, a3, a4, a5)
}

//export nox_xxx_mapGenFillRoom_4D53B0
func nox_xxx_mapGenFillRoom_4D53B0(a1 *C.nox_mapgen_room_t, a2, a3, a4, a5 C.int) C.int {
	var dirs [4]C.int
	if C.sub_5218B0(a1, 0) == 0 {
		dirs[0] = 2
	}
	if C.sub_5218B0(a1, 1) == 0 {
		dirs[1] = 3
	}
	if C.sub_5218B0(a1, 2) == 0 {
		dirs[2] = 4
	}
	if C.sub_5218B0(a1, 3) == 0 {
		dirs[3] = 5
	}
	if dirs[0] == 0 && dirs[1] == 0 && dirs[2] == 0 && dirs[3] == 0 {
		return 1
	}
	v14 := int(C.nox_xxx_mapGenRandFunc_526AC0(0, 3))
	v34 := 0
	var a2a C.float2
	for {
		v15 := (v14 + 1) % 4
		v16 := dirs[v15]
		if v16 == 0 {
			v14 = v15
			continue
		}
		lo := *memmap.PtrUint32(0x5D4594, 1549808) - *memmap.PtrUint32(0x5D4594, 1549812)
		hi := *memmap.PtrUint32(0x5D4594, 1549812) + *memmap.PtrUint32(0x5D4594, 1549808)
		v17 := C.nox_xxx_mapGenRandFunc_526AC0(C.int(lo), C.int(hi))
		v18 := C.nox_xxx_mapGenMakeHall_523EC0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796))), v16, v17)
		if v18 == nil {
			return 0
		}
		switch v18.kind {
		case 2:
			a2a.field_0 = C.float(C.sub_521B00(a1, v18))
			a2a.field_4 = a1.pos.field_4 - v18.size.field_4
		case 3:
			a2a.field_0 = C.float(C.sub_521B00(a1, v18))
			a2a.field_4 = a1.size.field_4 + a1.pos.field_4
		case 4:
			a2a.field_0 = a1.size.field_0 + a1.pos.field_0
			a2a.field_4 = C.float(C.sub_521B30(a1, v18))
		case 5:
			a2a.field_0 = a1.pos.field_0 - v18.size.field_0
			a2a.field_4 = C.float(C.sub_521B30(a1, v18))
		}
		C.nox_xxx_mapGenSetRoomPos_521880(v18, &a2a)
		if C.sub_5217A0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796))), v18) == 0 {
			C.sub_521A10(v18)
		} else {
			v21 := C.sub_523920(C.int(v18.kind))
			v22 := C.sub_523960(v21)
			C.sub_521900(v18, a1, v22)
			v24 := C.sub_521200(v18)
			if v24 != nil {
				if C.nox_xxx_mapGenCheckRoomType_5238F0(v24) != 0 || (uint8(v24.flags)&2) != 0 || C.int(uintptr(unsafe.Pointer(v24))) == a5 ||
					int32(C.nox_xxx_mapGenRandFunc_526AC0(1, 100)) > int32(C.dword_5d4594_1549844) || C.sub_523A10(v18, v24) == 0 {
					C.sub_521A10(v18)
				} else {
					C.nox_xxx_mapGenAddNewRoom_521730(v18)
					v25 := C.sub_523920(C.int(v18.kind))
					C.sub_521A70(v18, v24, v25)
					v26 := C.sub_523920(C.int(v18.kind))
					C.sub_521900(a1, v18, v26)
				}
			} else {
				C.nox_xxx_mapGenAddNewRoom_521730(v18)
				if sub_4D5350(v18, a2, 1, v17, C.int(uintptr(unsafe.Pointer(a1)))) != 0 {
					v26 := C.sub_523920(C.int(v18.kind))
					C.sub_521900(a1, v18, v26)
				} else {
					C.sub_521760(v18)
					C.sub_521A10(v18)
				}
			}
		}
		v34++
		if v34 >= 8 {
			return 1
		}
		v14 = v15
	}
}

//export sub_4D5630
func sub_4D5630(a1 *C.nox_mapgen_room_t, a2, a3, a4, a5 C.int) C.int {
	v43 := C.int(0)
	v44 := C.int(0)
	var a2a C.float2
	var v45 C.int
	if int32(a3) >= *memmap.PtrInt32(0x5D4594, 1549816) {
		v45 = 1
	} else {
		v45 = C.sub_4D5D20(a1)
	}
	if int32(a3) >= *memmap.PtrInt32(0x5D4594, 1549816) || v45 == 1 {
		v7 := 0
		for {
			v8 := C.nox_xxx_mapGenPrepareRoom_521990(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796))))
			if v8 == nil {
				return 0
			}
			switch a1.kind {
			case 2:
				a2a.field_0 = C.float(C.sub_521B60(v8, a1))
				a2a.field_4 = a1.pos.field_4 - v8.size.field_4
			case 3:
				a2a.field_0 = C.float(C.sub_521B60(v8, a1))
				a2a.field_4 = a1.size.field_4 + a1.pos.field_4
			case 4:
				a2a.field_0 = a1.size.field_0 + a1.pos.field_0
				a2a.field_4 = C.float(C.sub_521B90(v8, a1))
			case 5:
				a2a.field_0 = a1.pos.field_0 - v8.size.field_0
				a2a.field_4 = C.float(C.sub_521B90(v8, a1))
			}
			C.nox_xxx_mapGenSetRoomPos_521880(v8, &a2a)
			if C.sub_521820(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796))), v8) == 0 {
				C.sub_521A10(v8)
				v7++
				if v7 < 10 {
					continue
				}
				return 0
			}
			C.nox_xxx_mapGenAddNewRoom_521730(v8)
			v11 := C.sub_523920(C.int(a1.kind))
			C.sub_521A70(a1, v8, v11)
			sub_4D5350(v8, a2, 0, 0, C.int(uintptr(unsafe.Pointer(v8))))
			return 1
		}
	}

	if v45 == 2 || v45 == 8 || v45 == 32 || v45 == 64 {
		v14 := C.nox_xxx_mapGenMakeHall_523EC0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796))), C.int(*memmap.PtrUint32(0x587000, 197812+4*uintptr(a1.kind))), a4)
		if v14 == nil {
			return 0
		}
		switch a1.kind {
		case 2:
			a2a.field_0 = a1.pos.field_0 - v14.size.field_0
			a2a.field_4 = a1.pos.field_4
		case 3:
			a2a.field_0 = a1.size.field_0 + a1.pos.field_0
			a2a.field_4 = a1.size.field_4 + a1.pos.field_4 - v14.size.field_4
		case 4:
			a2a.field_0 = a1.size.field_0 + a1.pos.field_0 - v14.size.field_0
			a2a.field_4 = a1.pos.field_4 - v14.size.field_4
		case 5:
			a2a.field_0 = a1.pos.field_0
			a2a.field_4 = a1.size.field_4 + a1.pos.field_4
		}
		C.nox_xxx_mapGenSetRoomPos_521880(v14, &a2a)
		v47 := C.sub_5239B0(C.int(a1.kind))
		C.sub_521900(v14, a1, v47)
		if C.sub_5217A0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796))), v14) == 0 {
			v43 = 0
			C.sub_521A10(v14)
			if v45 == 2 || v45 == 8 {
				return 0
			}
		} else {
			v18 := C.sub_521200(v14)
			v19 := false
			ok := true
			if v18 == nil {
				v43 = 1
			} else if v18.kind != 1 || (uint8(v18.flags)&2) != 0 || C.int(uintptr(unsafe.Pointer(v18))) == a5 ||
				int32(C.nox_xxx_mapGenRandFunc_526AC0(1, 100)) > int32(C.dword_5d4594_1549844) {
				v43 = 0
				ok = false
			} else {
				v43 = C.sub_523A10(v14, v18)
				v19 = true
				ok = v43 != 0
			}
			if !ok {
				C.sub_521A10(v14)
				if v45 == 2 || v45 == 8 {
					return 0
				}
			} else {
				C.nox_xxx_mapGenAddNewRoom_521730(v14)
				if !v19 {
					if sub_4D5350(v14, a2, a3+1, a4, a5) == 0 {
						C.sub_521760(v14)
						v43 = 0
						C.sub_521A10(v14)
						if v45 == 2 || v45 == 8 {
							return 0
						}
						goto tryRight
					}
				} else {
					v20 := C.sub_523920(C.int(v14.kind))
					C.sub_521A70(v14, v18, v20)
				}
				v21 := C.sub_523960(v47)
				C.sub_521900(a1, v14, v21)
			}
		}
	}

tryRight:
	if v45 == 4 || v45 == 16 || v45 == 32 || v45 == 64 {
		v22 := C.nox_xxx_mapGenMakeHall_523EC0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796))), C.int(*memmap.PtrUint32(0x587000, 197836+4*uintptr(a1.kind))), a4)
		if v22 == nil {
			return 0
		}
		switch a1.kind {
		case 2:
			a2a.field_0 = a1.size.field_0 + a1.pos.field_0
			a2a.field_4 = a1.pos.field_4
		case 3:
			a2a.field_0 = a1.pos.field_0 - v22.size.field_0
			a2a.field_4 = a1.size.field_4 + a1.pos.field_4 - v22.size.field_4
		case 4:
			a2a.field_0 = a1.size.field_0 + a1.pos.field_0 - v22.size.field_0
			a2a.field_4 = a1.size.field_4 + a1.pos.field_4
		case 5:
			a2a.field_0 = a1.pos.field_0
			a2a.field_4 = a1.pos.field_4 - v22.size.field_4
		}
		C.nox_xxx_mapGenSetRoomPos_521880(v22, &a2a)
		v48 := C.sub_523970(C.int(a1.kind))
		C.sub_521900(v22, a1, v48)
		if C.sub_5217A0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796))), v22) == 0 {
			v44 = 0
			C.sub_521A10(v22)
			if v45 == 4 || v45 == 16 {
				return 0
			}
		} else {
			v27 := C.sub_521200(v22)
			v28 := false
			ok := true
			if v27 == nil {
				v44 = 1
			} else if v27.kind != 1 || (uint8(v27.flags)&2) != 0 || C.int(uintptr(unsafe.Pointer(v27))) == a5 ||
				int32(C.nox_xxx_mapGenRandFunc_526AC0(1, 100)) > int32(C.dword_5d4594_1549844) {
				v44 = 0
				ok = false
			} else {
				v44 = C.sub_523A10(v22, v27)
				v28 = true
				ok = v44 != 0
			}
			if !ok {
				C.sub_521A10(v22)
				if v45 == 4 || v45 == 16 {
					return 0
				}
			} else {
				C.nox_xxx_mapGenAddNewRoom_521730(v22)
				if !v28 {
					if sub_4D5350(v22, a2, a3+1, a4, a5) == 0 {
						C.sub_521760(v22)
						v44 = 0
						C.sub_521A10(v22)
						if v45 == 4 || v45 == 16 {
							return 0
						}
						goto tryStraight
					}
				} else {
					v29 := C.sub_523920(C.int(v22.kind))
					C.sub_521A70(v22, v27, v29)
				}
				v30 := C.sub_523960(v48)
				C.sub_521900(a1, v22, v30)
			}
		}
	}

tryStraight:
	if v43 != 0 || v44 != 0 {
		if v45 != 32 && v45 != 8 && v45 != 16 {
			return 1
		}
		v32 := C.nox_xxx_mapGenMakeHall_523EC0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796))), C.int(a1.kind), a4)
		if v32 != nil {
			switch a1.kind {
			case 2:
				a2a.field_0 = a1.pos.field_0
				a2a.field_4 = a1.pos.field_4 - v32.size.field_4
			case 3:
				a2a.field_0 = a1.pos.field_0
				a2a.field_4 = a1.size.field_4 + a1.pos.field_4
			case 4:
				a2a.field_0 = a1.size.field_0 + a1.pos.field_0
				a2a.field_4 = a1.pos.field_4
			case 5:
				a2a.field_0 = a1.pos.field_0 - v32.size.field_0
				a2a.field_4 = a1.pos.field_4
			}
			C.nox_xxx_mapGenSetRoomPos_521880(v32, &a2a)
			v37 := C.sub_523920(C.int(a1.kind))
			v49 := C.sub_523960(v37)
			C.sub_521900(v32, a1, v49)
			if C.sub_5217A0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796))), v32) == 0 {
				C.sub_521A10(v32)
				return 1
			}
			v39 := C.sub_521200(v32)
			v40 := false
			if v39 != nil {
				if v39.kind == 1 && (uint8(v39.flags)&2) == 0 && C.int(uintptr(unsafe.Pointer(v39))) != a5 &&
					int32(C.nox_xxx_mapGenRandFunc_526AC0(1, 100)) <= int32(C.dword_5d4594_1549844) && C.sub_523A10(v32, v39) != 0 {
					v40 = true
				} else {
					C.sub_521A10(v32)
					return 1
				}
			}
			C.nox_xxx_mapGenAddNewRoom_521730(v32)
			if v40 {
				v41 := C.sub_523920(C.int(v32.kind))
				C.sub_521A70(v32, v39, v41)
				v42 := C.sub_523960(v49)
				C.sub_521900(a1, v32, v42)
				return 1
			}
			if sub_4D5350(v32, a2, a3+1, a4, a5) != 0 {
				v42 := C.sub_523960(v49)
				C.sub_521900(a1, v32, v42)
				return 1
			}
			C.sub_521760(v32)
			C.sub_521A10(v32)
			return 1
		}
	}
	return 0
}

//export nox_xxx_mapGenStartAlt_4D5F30
func nox_xxx_mapGenStartAlt_4D5F30() C.int {
	v0 := 100
	C.nox_xxx_setGameFlags_40A4D0(0x400000)
	C.memset(memmap.PtrOff(0x973F18, 2408), 0, 0x5B8)
	for {
		v1 := nox_xxx_mapGenStep_4D44E0()
		if v1 == 1 {
			break
		}
		if v1 != 0 {
			v0--
			if v0 != 0 {
				continue
			}
		}
		return 0
	}
	var fileName [1024]C.char
	var existingFileName [1024]C.char
	fmt1, free1 := alloc.CString("%s\\nc.obj")
	g309_sprintf_1(&fileName[0], (*C.char)(unsafe.Pointer(fmt1)), C.nox_fs_root())
	free1()
	fmt2, free2 := alloc.CString("%s\\blend.obj")
	g309_sprintf_1(&existingFileName[0], (*C.char)(unsafe.Pointer(fmt2)), C.nox_fs_root())
	free2()
	if !bool(C.nox_fs_remove(&fileName[0])) {
		return 0
	}
	if !bool(C.nox_fs_move(&existingFileName[0], &fileName[0])) {
		return 0
	}
	C.nox_xxx_mapGenMakeInfo_4D5DB0(memmap.PtrOff(0x973F18, 2408))
	C.nox_common_gameFlags_unset_40A540(0x400000)
	return 1
}

//export sub_4D6540
func sub_4D6540(a1 C.int) C.uint {
	v1 := C.nox_xxx_player_4E3CE0()
	v2 := C.nox_common_playerInfoFromNum_417090(a1)
	if v2 == nil {
		return 0
	}
	v3 := (*[1200]uint32)(unsafe.Pointer(v2))
	if v3[1198] == 0 {
		return 0
	}
	var res uint32
	if v1 == 1 {
		res = uint32(sub_4D66E0(C.uint(v3[1167]), C.uint(v3[1168]), C.uint(v3[1166]), C.uint(v3[1172])))
	} else {
		var v5, v11, v14 uint32
		v12 := uint32(1)
		v13 := float32(1.0)
		for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
			ip := uintptr(unsafe.Pointer(i))
			v7 := (*[1200]uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(ip + 748))) + 276)))))
			if v3[1198] != 0 {
				v8 := uint32(sub_4D66E0(C.uint(v7[1167]), C.uint(v7[1168]), 0, C.uint(v7[1172])))
				if v8 > v5 {
					v5 = v8
				}
				v11 += v7[1167]
				v12 = v7[1172]
				v14 += v7[1168]
			}
		}
		v9 := uint32(sub_4D66E0(C.uint(v11), C.uint(v14), 0, C.uint(v12)))
		if v5 > 0 {
			v13 = float32(float64(v9) / float64(v5))
		}
		v10 := float32(float64(uint32(sub_4D66E0(C.uint(v3[1167]), C.uint(v3[1168]), C.uint(v3[1166]), C.uint(v3[1172])))) * float64(v13))
		res = uint32(int32(v10))
	}
	if res > 0x3B9AC9FF {
		res = 999999999
	}
	return C.uint(res)
}

//export sub_4D66E0
func sub_4D66E0(a1, a2, a3, a4 C.uint) C.int {
	p := float32(C.g309_pow_ld(a4, memmap.PtrOff(0x581450, 10088)))
	v5 := float32(float64(p) * (float64(a1)*10.0 + float64(a2)*35.0 + float64(a3)*0.1))
	return C.int(int32(v5))
}

//export sub_4D6770
func sub_4D6770(a1 C.int) C.int {
	v1 := C.nox_common_playerInfoFromNum_417090(a1)
	v7, freeV7 := alloc.Make([]byte{}, 90)
	defer freeV7()
	v7[0] = 0xF0
	v7[1] = 12
	*(*uint16)(unsafe.Pointer(&v7[2])) = uint16(C.sub_4D7300())
	v2 := 0
	v4Off := 8
	for v3 := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); v3 != nil; v3 = C.nox_xxx_getNextPlayerUnit_4DA7F0(v3) {
		p := uintptr(unsafe.Pointer(v3))
		v5 := uintptr(*(*uint32)(unsafe.Pointer(p + 748)))
		pl := uintptr(*(*uint32)(unsafe.Pointer(v5 + 276)))
		if *(*uint32)(unsafe.Pointer(pl + 4792)) == 1 && v2 < 6 {
			*(*uint16)(unsafe.Pointer(&v7[v4Off-2])) = *(*uint16)(unsafe.Pointer(p + 36))
			*(*uint16)(unsafe.Pointer(&v7[v4Off])) = *(*uint16)(unsafe.Pointer(pl + 4668))
			*(*uint16)(unsafe.Pointer(&v7[v4Off+6])) = *(*uint16)(unsafe.Pointer(pl + 4664))
			*(*uint16)(unsafe.Pointer(&v7[v4Off+2])) = *(*uint16)(unsafe.Pointer(pl + 4672))
			*(*uint16)(unsafe.Pointer(&v7[v4Off+4])) = *(*uint16)(unsafe.Pointer(pl + 4680))
			*(*uint32)(unsafe.Pointer(&v7[v4Off+8])) = uint32(sub_4D6540(C.int(*(*uint8)(unsafe.Pointer(pl + 2064)))))
			v2++
			v4Off += 14
			*(*uint16)(unsafe.Pointer(&v7[4])) = *(*uint16)(unsafe.Add(unsafe.Pointer(v1), 2344*2))
		}
	}
	return C.nox_xxx_netSendPacket1_4E5390(a1, C.int(uintptr(unsafe.Pointer(&v7[0]))), 90, 0, 1)
}

//export sub_4D7150
func sub_4D7150() C.int {
	res := C.int(C.dword_5d4594_1556144)
	if C.dword_5d4594_1556144 != 0 && int32(C.gameFrame()) > int32(C.dword_5d4594_1556144) {
		for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
			p := uintptr(unsafe.Pointer(i))
			v2 := (*[80]uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 748)))))
			v3 := uintptr(v2[69])
			if (*(*uint8)(unsafe.Pointer(v3 + 3680))&1) == 1 && *(*uint32)(unsafe.Pointer(v3 + 4792)) == 1 && v2[78] == 0 && v2[79] == 0 && (*(*uint32)(unsafe.Pointer(v3 + 3680))&0x10) == 16 {
				C.sub_4DF3C0((*C.nox_playerInfo)(unsafe.Pointer(v3)))
				C.nox_xxx_playerLeaveObserver_0_4E6AA0((*C.nox_playerInfo)(unsafe.Pointer(v3)))
				C.nox_xxx_playerCameraUnlock_4E6040(i)
			}
		}
		return 0
	}
	return res
}

//export sub_4D7480
func sub_4D7480(a1p *C.nox_object_t) {
	a1 := uintptr(unsafe.Pointer(a1p))
	if a1 == 0 || (*(*uint8)(unsafe.Pointer(a1 + 8))&4) == 0 {
		return
	}
	v1 := uintptr(*(*uint32)(unsafe.Pointer(a1 + 748)))
	v2 := uintptr(*(*uint32)(unsafe.Pointer(v1 + 316)))
	if v2 == 0 {
		return
	}
	v3 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 700)))
	pos := (*C.float2)(unsafe.Pointer(v3 + 10*8))
	C.nox_xxx_playerLeaveObserver_0_4E6AA0((*C.nox_playerInfo)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v1 + 276))))))
	C.nox_xxx_playerCameraUnlock_4E6040(a1p)
	*(*uint32)(unsafe.Pointer(v1 + 316)) = 0
	C.nox_xxx_unitMove_4E7010(a1p, pos)
	C.nox_xxx_aud_501960(312, a1p, 2, C.int(*(*uint32)(unsafe.Pointer(a1 + 36))))
	C.nox_xxx_netSendPointFx_522FF0(C.char(int8(129-256)), pos)
}

//export sub_4D7520
func sub_4D7520(a1 C.int) C.char {
	p120 := memmap.PtrUint32(0x5D4594, 1556120)
	v1 := uint8(*p120)
	if *p120 != 1 || a1 != 0 {
		*p120 = uint32(a1)
		return C.char(v1)
	}
	for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
		p := uintptr(unsafe.Pointer(i))
		v3 := uintptr(*(*uint32)(unsafe.Pointer(p + 748)))
		if *(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v3 + 276))) + 4792)) != 0 && *(*uint32)(unsafe.Pointer(v3 + 316)) != 0 {
			sub_4D7480(i)
		}
	}
	v4 := C.nox_server_getFirstObject_4DA790()
	if v4 == nil {
		*p120 = uint32(a1)
		return 0
	}
	var ret uint8
	for v4 != nil {
		v5 := C.nox_server_getNextObject_4DA7A0(v4)
		p := uintptr(unsafe.Pointer(v4))
		ret = *(*uint8)(unsafe.Pointer(p + 8))
		if (ret&0x20) != 0 && (*(*uint8)(unsafe.Pointer(p + 12))&2) != 0 {
			ret = uint8(C.nox_xxx_objectSetOff_4E7600(v4))
		}
		v4 = v5
	}
	*p120 = 0
	return C.char(ret)
}

//export nox_server_checkWarpGate_4D7600
func nox_server_checkWarpGate_4D7600() {
	exp := int(C.nox_xxx_player_4E3CE0())
	if exp == 0 {
		return
	}
	if uint32(C.gameFrame())-*memmap.PtrUint32(0x5D4594, 1556108) < 30 {
		return
	}
	inGate := 0
	for unit := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); unit != nil; unit = C.nox_xxx_getNextPlayerUnit_4DA7F0(unit) {
		p := uintptr(unsafe.Pointer(unit))
		v3 := uintptr(*(*uint32)(unsafe.Pointer(p + 748)))
		if *(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v3 + 276))) + 4792)) != 0 && *(*uint32)(unsafe.Pointer(v3 + 316)) != 0 {
			inGate++
		}
	}
	if exp != inGate {
		return
	}
	if !bool(C.nox_server_questMaybeWarp_4E8F60()) {
		sSolo, freeSolo := alloc.CString("Gauntlet.c:WarpRestrictedSolo")
		defer freeSolo()
		sMulti, freeMulti := alloc.CString("Gauntlet.c:WarpRestrictedMulti")
		defer freeMulti()
		for unit := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); unit != nil; unit = C.nox_xxx_getNextPlayerUnit_4DA7F0(unit) {
			p := uintptr(unsafe.Pointer(unit))
			v5 := uintptr(*(*uint32)(unsafe.Pointer(p + 748)))
			if *(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v5 + 276))) + 4792)) != 0 && *(*uint32)(unsafe.Pointer(v5 + 316)) != 0 {
				sub_4D7480(unit)
				if exp <= 1 {
					C.nox_xxx_netPriMsgToPlayer_4DA2C0(unit, (*C.char)(unsafe.Pointer(sSolo)), 0)
				} else {
					C.nox_xxx_netPriMsgToPlayer_4DA2C0(unit, (*C.char)(unsafe.Pointer(sMulti)), 0)
				}
			}
		}
	}
}

func g309_sprintf_1(dst *C.char, fmt *C.char, a *C.char) {
	noxSprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a)
}
